// skeleton_tools.go — ciclo do server MCP padrão de state pack (skeleton
// versionado): scaffold cria, check diagnostica drift, upgrade propaga.
// MULTI-PACK é requisito de primeira classe: com N>1 state packs e o param
// pack omitido, as tools de ESCRITA devolvem tool-error listando {id: path}
// — o agente PERGUNTA ao operador (nunca assume por omissão); com 1 pack
// flui direto; o check (read-only) cobre TODOS por default. O upgrade
// regenera SOMENTE mcp/server.js + mcp/server.test.mjs — mcp/tools/** é
// intocado (tools do operador preservadas).
package mcpserve

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	coreinstall "github.com/Golmet/golmet-cli/internal/core/install"
	"github.com/Golmet/golmet-cli/internal/core/pack"
	"github.com/Golmet/golmet-cli/internal/i18n"
	"github.com/Golmet/golmet-cli/internal/mcpserve/skeleton"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// nodeMinMajor — mesma exigência do `pack mcp status/sync` (mcp_pack.go):
// o server do pack usa stdlib presente a partir do Node 20.
const nodeMinMajor = 20

// ---- params ----

type mcpScaffoldParams struct {
	Pack            string `json:"pack,omitempty" jsonschema:"id do state pack ou caminho do working copy; opcional quando a máquina tem um único state pack — com vários, a tool devolve a lista {id: path} e o agente PERGUNTA ao operador"`
	Domain          string `json:"domain" jsonschema:"domínio das tools do pack (lowercase, ex.: ocr) — ancora o padrão de nomes <domínio>_<tool>"`
	ToolName        string `json:"tool_name" jsonschema:"nome da tool de exemplo gerada em mcp/tools/ — deve casar com ^<domínio>_[a-z][a-z0-9_]*$"`
	ToolDescription string `json:"tool_description,omitempty" jsonschema:"description da tool de exemplo (default: descrição de exemplo do skeleton)"`
	Force           bool   `json:"force,omitempty" jsonschema:"gera mesmo com mcp/server.js existente (sobrescreve server.js e server.test.mjs; mcp/tools/** é sempre preservado)"`
	DryRun          bool   `json:"dry_run,omitempty" jsonschema:"devolve o preview {files, skeleton_version} SEM escrever nada"`
	Confirm         bool   `json:"confirm,omitempty" jsonschema:"deve ser true para autorizar a escrita; sem confirm com dry_run=true devolve o preview"`
	Home            string `json:"home,omitempty" jsonschema:"home do usuário (default: UserHomeDir)"`
}

type mcpCheckParams struct {
	Pack string `json:"pack,omitempty" jsonschema:"filtro opcional (id ou caminho do working copy); sem ele, verifica TODOS os state packs da máquina"`
	Home string `json:"home,omitempty" jsonschema:"home do usuário (default: UserHomeDir)"`
}

type mcpUpgradeParams struct {
	Pack    string `json:"pack,omitempty" jsonschema:"id do state pack ou caminho do working copy; opcional quando a máquina tem um único state pack — com vários, a tool devolve a lista {id: path} e o agente PERGUNTA ao operador"`
	DryRun  bool   `json:"dry_run,omitempty" jsonschema:"devolve o preview {files_replaced, tools_preserved} SEM escrever nada"`
	Confirm bool   `json:"confirm,omitempty" jsonschema:"deve ser true para autorizar a substituição; sem confirm com dry_run=true devolve o preview"`
	Force   bool   `json:"force,omitempty" jsonschema:"exigido para substituir server sem marker (custom — decisão humana)"`
	Home    string `json:"home,omitempty" jsonschema:"home do usuário (default: UserHomeDir)"`
}

// ---- outs ----

// mcpValidationStep — um passo da bateria pós-geração (node --check,
// node --test, smoke wire); detail vem truncado (saída de máquina).
type mcpValidationStep struct {
	Step   string `json:"step"` // node_check | node_test | wire_smoke
	OK     bool   `json:"ok"`
	Detail string `json:"detail,omitempty"`
}

type mcpSkeletonValidation struct {
	OK    bool                `json:"ok"`
	Steps []mcpValidationStep `json:"steps"`
}

type mcpScaffoldOut struct {
	Tool            string                 `json:"tool"`
	Pack            string                 `json:"pack,omitempty"`
	PackDir         string                 `json:"pack_dir,omitempty"`
	DryRun          bool                   `json:"dry_run,omitempty"`
	Files           []string               `json:"files,omitempty"`         // preview (dry_run)
	FilesWritten    []string               `json:"files_written,omitempty"` // aplicado
	SkeletonVersion string                 `json:"skeleton_version"`
	NodeVersion     string                 `json:"node_version,omitempty"`
	Validation      *mcpSkeletonValidation `json:"validation,omitempty"`
}

type mcpCheckPackStatus struct {
	Pack            string `json:"pack"`
	Status          string `json:"status"` // ok | desatualizado | mais-novo-que-embedded | sem-marker | server-ausente
	CurrentVersion  *int   `json:"current_version,omitempty"`
	EmbeddedVersion int    `json:"embedded_version"`
}

type mcpCheckOut struct {
	Tool            string               `json:"tool"`
	SkeletonVersion string               `json:"skeleton_version"`
	EmbeddedVersion int                  `json:"embedded_version"`
	Packs           []mcpCheckPackStatus `json:"packs"`
}

type mcpUpgradeOut struct {
	Tool           string                 `json:"tool"`
	Pack           string                 `json:"pack,omitempty"`
	PackDir        string                 `json:"pack_dir,omitempty"`
	DryRun         bool                   `json:"dry_run,omitempty"`
	OldVersion     string                 `json:"old_version,omitempty"` // vN | custom
	NewVersion     string                 `json:"new_version,omitempty"`
	FilesReplaced  []string               `json:"files_replaced,omitempty"`
	ToolsPreserved []string               `json:"tools_preserved,omitempty"`
	Validation     *mcpSkeletonValidation `json:"validation,omitempty"`
}

// ---- resolução multi-pack (mensagens i18n das tools de skeleton) ----

// resolveStatePackSkeleton — mesma semântica do resolveStatePack (compartilhado
// com o gm_pack_publish), com mensagens i18n próprias: 1 pack → direto;
// 0 → orientação; N → lista {id: path} para o agente PERGUNTAR ao operador
// (nunca assume por omissão).
func resolveStatePackSkeleton(packParam string, roots []string) (string, error) {
	if packParam == "" {
		packs, lerr := pack.ListState(roots)
		if lerr != nil {
			return "", lerr
		}
		switch len(packs) {
		case 1:
			return packs[0].Path, nil
		case 0:
			return "", errors.New(i18n.T("mcp.skeleton.pack_resolve_none"))
		default:
			return "", fmt.Errorf("%s", i18n.T("mcp.skeleton.pack_resolve_multiple", len(packs), idPathList(packs)))
		}
	}
	// caminho do working copy (com .git e kind state)
	if st, serr := os.Stat(packParam); serr == nil && st.IsDir() {
		if _, gerr := os.Lstat(filepath.Join(packParam, ".git")); gerr == nil {
			if dir, rerr := pack.ResolveStateDir(packParam, roots); rerr == nil {
				return dir, nil
			}
		}
	}
	// id: match no ListState
	packs, lerr := pack.ListState(roots)
	if lerr != nil {
		return "", lerr
	}
	for _, p := range packs {
		if strings.EqualFold(p.Spec.ID, packParam) {
			return p.Path, nil
		}
	}
	// pack.yaml PRESENTE mas inválido (ex.: sem id) merece erro específico —
	// o "not found" genérico esconde a causa real (o pack não entrou na
	// lista justamente por falhar o parse)
	if dir, reason, found := firstInvalidPackYAML(roots); found {
		return "", fmt.Errorf("%s", i18n.T("mcp.skeleton.pack_resolve_invalid_yaml", dir, reason))
	}
	return "", fmt.Errorf("%s", i18n.T("mcp.skeleton.pack_resolve_not_found", packParam, idPathList(packs)))
}

// firstInvalidPackYAML — o 1º dir (nas raízes packs/) cujo pack.yaml EXISTE
// mas falha o parse; o motivo vem do ParseSpec (ex.: "pack.yaml sem id").
func firstInvalidPackYAML(roots []string) (dir, reason string, found bool) {
	for _, root := range roots {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			cand := filepath.Join(root, e.Name())
			data, rerr := os.ReadFile(filepath.Join(cand, "pack.yaml"))
			if rerr != nil {
				continue // sem pack.yaml — não é candidato a pack
			}
			if _, perr := pack.ParseSpec(data); perr != nil {
				return cand, perr.Error(), true
			}
		}
	}
	return "", "", false
}

// idPathList — a lista {id: path} exigida no erro multi-pack.
func idPathList(packs []pack.Summary) string {
	parts := make([]string, 0, len(packs))
	for _, p := range packs {
		parts = append(parts, p.Spec.ID+": "+p.Path)
	}
	return strings.Join(parts, "; ")
}

// packIDFor — o id do pack.yaml do working copy (SERVER_INFO do server é
// pack-<id>; mesma convenção do registro no engine).
func packIDFor(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "pack.yaml"))
	if err != nil {
		return "", err
	}
	spec, err := pack.ParseSpec(data)
	if err != nil {
		return "", err
	}
	return spec.ID, nil
}

// ---- node e validação pós-geração ----

// nodeVersionReport — presença + versão do node no PATH (o PATH é o ponto
// de injeção dos testes: PATH sem node → ausente).
func nodeVersionReport() (version string, major int, present bool) {
	bin, err := exec.LookPath("node")
	if err != nil {
		return "", 0, false
	}
	out, err := exec.Command(bin, "--version").Output()
	if err != nil {
		return "", 0, false
	}
	version = strings.TrimSpace(string(out))
	return version, parseNodeMajor(version), true
}

// parseNodeMajor — "v22.14.0"/"22.14.0"/"22" → major; ilegível → 0.
func parseNodeMajor(raw string) int {
	raw = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "v"))
	major, _, _ := strings.Cut(raw, ".")
	n := 0
	for _, r := range major {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
	}
	return n
}

// capDetail — saída de máquina truncada (o diagnóstico útil está no tail).
func capDetail(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return "…" + s[len(s)-n:]
}

// validateSkeleton — a bateria pós-geração: node --check (sintaxe),
// node --test (wire do server), smoke wire (initialize + tools/list + call
// inválido via spawn real). Falha de um step NÃO interrompe os demais — o
// payload traz os findings completos.
func validateSkeleton(dir, serverName string) *mcpSkeletonValidation {
	v := &mcpSkeletonValidation{OK: true, Steps: []mcpValidationStep{}}

	// 1) sintaxe
	out, err := runNode(dir, 30*time.Second, "--check", "mcp/server.js")
	step := mcpValidationStep{Step: "node_check"}
	if err != nil {
		step.Detail = capDetail(out+" "+errString(err), 500)
		v.OK = false
	} else {
		step.OK = true
		step.Detail = "node --check ok"
	}
	v.Steps = append(v.Steps, step)

	// 2) bateria wire (node:test)
	out, err = runNode(dir, 120*time.Second, "--test", "mcp/server.test.mjs")
	step = mcpValidationStep{Step: "node_test"}
	if err != nil {
		step.Detail = capDetail(out+" "+errString(err), 500)
		v.OK = false
	} else {
		step.OK = true
		step.Detail = capDetail(out, 200)
	}
	v.Steps = append(v.Steps, step)

	// 3) smoke wire (spawn real: initialize + tools/list + call inválido)
	step = wireSmoke(dir, serverName, 30*time.Second)
	if !step.OK {
		v.OK = false
	}
	v.Steps = append(v.Steps, step)

	return v
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// validateSkeletonFn — ponto de injeção dos testes: o guard de node roda
// ANTES da escrita, então PATH sem node não força falha pós-escrita; o
// teste do rollback sobrescreve esta função (padrão dos pontos de injeção
// do core/install).
var validateSkeletonFn = validateSkeleton

// runNode executa `node <args...>` em dir e devolve a saída combinada.
func runNode(dir string, timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", args...)
	cmd.Dir = dir
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	if ctx.Err() != nil {
		return buf.String(), fmt.Errorf("timeout (%v)", timeout)
	}
	return buf.String(), err
}

// smokeMessages — as 3 mensagens NDJSON do smoke (call inválido = tool
// desconhecida — isError no result, nunca erro de protocolo).
var smokeMessages = []string{
	`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"gm-skeleton-smoke","version":"0"}}}`,
	`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`,
	`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"tool_que_nao_existe","arguments":{}}}`,
}

// wireSmoke spawna o server gerado e fala o protocolo REAL: initialize
// (serverInfo = pack-<id>), tools/list (≥1 tool) e call inválido (isError).
func wireSmoke(dir, serverName string, timeout time.Duration) mcpValidationStep {
	step := mcpValidationStep{Step: "wire_smoke"}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", filepath.Join("mcp", "server.js"))
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		step.Detail = errString(err)
		return step
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		step.Detail = errString(err)
		return step
	}
	if err := cmd.Start(); err != nil {
		step.Detail = errString(err)
		return step
	}
	defer func() {
		cancel() // mata o server residual
		_ = cmd.Wait()
	}()

	lines := make(chan string, 16)
	go func() {
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	go func() {
		for _, m := range smokeMessages {
			if _, werr := io.WriteString(stdin, m+"\n"); werr != nil {
				break // EPIPE se o server sair antes — o diagnóstico vem do read
			}
		}
		_ = stdin.Close() // rl close → o server sai
	}()

	var got []string
	timedOut := false
	for len(got) < 3 {
		select {
		case l, ok := <-lines:
			if !ok {
				goto read // server saiu antes das 3 respostas
			}
			if strings.TrimSpace(l) != "" {
				got = append(got, l)
			}
		case <-ctx.Done():
			timedOut = true
			goto read
		}
	}
read:
	if timedOut {
		step.Detail = fmt.Sprintf("timeout após %d resposta(s); stderr: %s", len(got), capDetail(stderr.String(), 300))
		return step
	}
	if len(got) < 3 {
		step.Detail = fmt.Sprintf("server respondeu %d/3; stderr: %s", len(got), capDetail(stderr.String(), 300))
		return step
	}

	// initialize → serverInfo.name = pack-<id>
	var initResp struct {
		Result struct {
			ServerInfo struct {
				Name string `json:"name"`
			} `json:"serverInfo"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(got[0]), &initResp); err != nil || initResp.Result.ServerInfo.Name != serverName {
		step.Detail = fmt.Sprintf("initialize inesperado (serverInfo.name=%q, want %q)", initResp.Result.ServerInfo.Name, serverName)
		return step
	}
	// tools/list → ≥1 tool
	var listResp struct {
		Result struct {
			Tools []json.RawMessage `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(got[1]), &listResp); err != nil || len(listResp.Result.Tools) == 0 {
		step.Detail = fmt.Sprintf("tools/list inesperado (%d tools, err=%v)", len(listResp.Result.Tools), err)
		return step
	}
	// call inválido → isError no result
	var callResp struct {
		Result struct {
			IsError bool `json:"isError"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(got[2]), &callResp); err != nil || !callResp.Result.IsError {
		step.Detail = "call inválido não veio como isError no result"
		return step
	}
	step.OK = true
	step.Detail = fmt.Sprintf("initialize ok (%s), tools/list com %d tool(s), call inválido → isError", serverName, len(listResp.Result.Tools))
	return step
}

// ---- helpers compartilhados ----

// listToolsPreserved — os arquivos sob <pack>/mcp/tools (slash, ordenados).
// O upgrade NUNCA toca neste conjunto (prova por hash nos testes).
func listToolsPreserved(dir string) []string {
	root := filepath.Join(dir, "mcp", "tools")
	var out []string
	entries, err := os.ReadDir(root)
	if err != nil {
		return []string{}
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		out = append(out, "mcp/tools/"+e.Name())
	}
	sort.Strings(out)
	if out == nil {
		return []string{}
	}
	return out
}

// countJSTools — quantas tools .js o registry do server carregaria (o
// registry dinâmico só carrega *.js da raiz de tools/).
func countJSTools(files []string) int {
	n := 0
	for _, f := range files {
		if strings.HasSuffix(f, ".js") {
			n++
		}
	}
	return n
}

// previousFile — o estado pré-escrita de um arquivo do skeleton (o
// server.test.mjs pode NÃO existir num pack custom — rollback remove).
type previousFile struct {
	data    []byte
	existed bool
}

// snapshotFiles — captura o estado pré-escrita dos arquivos alvo (paridade
// scaffold/upgrade: o upgrade passa os 2 arquivos do skeleton, o scaffold
// os 3 do Render; inexistente → existed=false e o restore remove).
func snapshotFiles(dir string, rels []string) map[string]previousFile {
	snap := make(map[string]previousFile, len(rels))
	for _, rel := range rels {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		snap[rel] = previousFile{data: data, existed: err == nil}
	}
	return snap
}

// writeFileAtomic — grava via arquivo temporário NO MESMO DIRETÓRIO +
// os.Rename: o rename substitui a ENTRADA do diretório (não segue symlink
// no destino — TOCTOU/symlink: um server.js symlinkado é substituído por
// arquivo regular e o alvo EXTERNO não é tocado) e é atômico no mesmo
// volume. Usado por writeSkeletonFiles e restoreFiles.
func writeFileAtomic(dir, rel string, data []byte) error {
	dst := filepath.Join(dir, filepath.FromSlash(rel))
	tmp, err := os.CreateTemp(filepath.Dir(dst), filepath.Base(dst)+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		if tmpName != "" {
			_ = os.Remove(tmpName) // best-effort: após rename bem-sucedido não existe
		}
	}()
	if _, werr := tmp.Write(data); werr != nil {
		_ = tmp.Close()
		return werr
	}
	if cerr := tmp.Close(); cerr != nil {
		return cerr
	}
	if cerr := os.Chmod(tmpName, 0o644); cerr != nil {
		return cerr
	}
	if rerr := os.Rename(tmpName, dst); rerr != nil {
		return rerr
	}
	tmpName = "" // sucesso — nada a limpar
	return nil
}

// restoreFiles — rollback: devolve cada arquivo ao estado do snapshot
// (inexistente antes → removido do disco; os.Remove não segue symlink —
// remove a entrada). Escrita atômica via writeFileAtomic.
func restoreFiles(dir string, snap map[string]previousFile) error {
	for rel, prev := range snap {
		dst := filepath.Join(dir, filepath.FromSlash(rel))
		if !prev.existed {
			if err := os.Remove(dst); err != nil && !os.IsNotExist(err) {
				return err
			}
			continue
		}
		if err := writeFileAtomic(dir, rel, prev.data); err != nil {
			return err
		}
	}
	return nil
}

// validateSkeletonPackID — defesa em profundidade (HIGH de injeção): o id
// alimenta interpolação de template JS (`pack-<id>` em SERVER_INFO/stderr)
// e nome de server — re-valida a allowlist ANTES de qualquer Render (a tool
// não confia no ParseSpec sozinho: o parse pode evoluir, a tool não).
func validateSkeletonPackID(id string) error {
	if pack.ValidID(id) {
		return nil
	}
	return fmt.Errorf("%s", i18n.T("mcp.skeleton.pack_id_invalid", id, pack.IDPattern))
}

// writeSkeletonFiles grava os arquivos renderizados (cria mcp/tools) —
// escrita ATÔMICA via writeFileAtomic (symlink no destino é substituído
// como entrada, nunca seguido — TOCTOU).
func writeSkeletonFiles(dir string, files []skeleton.RenderedFile) ([]string, error) {
	if err := os.MkdirAll(filepath.Join(dir, "mcp", "tools"), 0o755); err != nil {
		return nil, err
	}
	written := make([]string, 0, len(files))
	for _, f := range files {
		if err := writeFileAtomic(dir, f.Rel, f.Data); err != nil {
			return nil, err
		}
		written = append(written, f.Rel)
	}
	return written, nil
}

// ---- gm_pack_mcp_scaffold ----

// domínio e sufixo de tool_name: lowercase, começando com letra.
var (
	domainRe   = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	toolSuffix = `[a-z][a-z0-9_]*`
)

func gmPackMCPScaffold(ctx context.Context, req *mcp.CallToolRequest, in mcpScaffoldParams) (*mcp.CallToolResult, mcpScaffoldOut, error) {
	home, err := mcpHome(in.Home)
	if err != nil {
		return nil, mcpScaffoldOut{}, err
	}
	roots := packRootsForEnginesMCP(home)
	dir, rerr := resolveStatePackSkeleton(in.Pack, roots)
	if rerr != nil {
		// multi-pack 0/N e não encontrado = tool-error acionável (N lista {id: path})
		return toolError("%s", rerr.Error()), mcpScaffoldOut{}, nil
	}
	packID, perr := packIDFor(dir)
	if perr != nil {
		return nil, mcpScaffoldOut{}, perr
	}

	// defesa em profundidade (HIGH): o id alimenta interpolação de template
	// JS e nome de server — re-valida a allowlist ANTES de qualquer Render
	// (a tool não confia no ParseSpec sozinho)
	if terr := validateSkeletonPackID(packID); terr != nil {
		return toolError("%s", terr.Error()), mcpScaffoldOut{}, nil
	}

	// validação de domain/tool_name — tool_name deve casar ^<domain>_[a-z][a-z0-9_]*$
	domain := strings.TrimSpace(in.Domain)
	if !domainRe.MatchString(domain) {
		return toolError("%s", i18n.T("mcp.scaffold.domain_invalid", in.Domain)), mcpScaffoldOut{}, nil
	}
	expected := "^" + regexp.QuoteMeta(domain) + "_" + toolSuffix + "$"
	if !regexp.MustCompile(expected).MatchString(in.ToolName) {
		return toolError("%s", i18n.T("mcp.scaffold.tool_name_invalid", in.ToolName, expected)), mcpScaffoldOut{}, nil
	}

	// guardas de existência ANTES do node (checks de fs são baratos e o
	// erro acionável independe do runtime)
	serverPath := filepath.Join(dir, "mcp", "server.js")
	if !in.Force {
		if _, serr := os.Stat(serverPath); serr == nil {
			return toolError("%s", i18n.T("mcp.scaffold.server_exists", packID)), mcpScaffoldOut{}, nil
		}
	}
	// guarda: a tool de exemplo já existe → recusa sem force (o force
	// sobrescreve — e o rollback da validação restaura o arquivo anterior)
	toolRel := "mcp/tools/" + in.ToolName + ".js"
	if !in.Force {
		if _, terr := os.Stat(filepath.Join(dir, filepath.FromSlash(toolRel))); terr == nil {
			return toolError("%s", i18n.T("mcp.scaffold.tool_exists", toolRel)), mcpScaffoldOut{}, nil
		}
	}

	// guarda node ≥ 20 (o server precisa de Node para rodar e ser validado)
	nodeVersion, nodeMajor, nodePresent := nodeVersionReport()
	if !nodePresent {
		return toolError("%s", i18n.T("mcp.scaffold.node_missing")), mcpScaffoldOut{}, nil
	}
	if nodeMajor < nodeMinMajor {
		return toolError("%s", i18n.T("mcp.scaffold.node_old", nodeVersion, nodeMajor)), mcpScaffoldOut{}, nil
	}

	// guarda confirm (dry_run é o preview honesto)
	if !in.Confirm && !in.DryRun {
		return toolError("%s", i18n.T("mcp.scaffold.confirm_required")), mcpScaffoldOut{}, nil
	}

	rendered := skeleton.Render(packID, domain, in.ToolName, in.ToolDescription)
	rels := make([]string, 0, len(rendered))
	for _, f := range rendered {
		rels = append(rels, f.Rel)
	}

	if in.DryRun {
		return nil, mcpScaffoldOut{
			Tool: "gm_pack_mcp_scaffold", Pack: packID, PackDir: dir,
			DryRun: in.DryRun, Files: rels, SkeletonVersion: skeleton.SkeletonVersion,
			NodeVersion: nodeVersion,
		}, nil
	}

	// snapshot para o rollback (paridade com o upgrade): os 3 arquivos alvo
	// no estado anterior (inexistente → o restore remove)
	snap := snapshotFiles(dir, rels)

	written, werr := writeSkeletonFiles(dir, rendered)
	if werr != nil {
		return nil, mcpScaffoldOut{}, werr
	}
	validation := validateSkeletonFn(dir, "pack-"+packID)
	out := mcpScaffoldOut{
		Tool: "gm_pack_mcp_scaffold", Pack: packID, PackDir: dir,
		FilesWritten: written, SkeletonVersion: skeleton.SkeletonVersion,
		NodeVersion: nodeVersion, Validation: validation,
	}
	if !validation.OK {
		// rollback (paridade com o upgrade): restaura os 3 arquivos ao
		// snapshot (inexistente antes → removido) e declara a reversão
		if rerr := restoreFiles(dir, snap); rerr != nil {
			return nil, mcpScaffoldOut{}, rerr
		}
		return toolError("%s", i18n.T("mcp.scaffold.reverted", validationSummary(validation))), out, nil
	}
	return nil, out, nil
}

// validationSummary — o finding dos steps reprovados (payload do tool-error).
func validationSummary(v *mcpSkeletonValidation) string {
	var parts []string
	for _, s := range v.Steps {
		if !s.OK {
			parts = append(parts, s.Step+": "+s.Detail)
		}
	}
	if len(parts) == 0 {
		return "(sem detalhe)"
	}
	return strings.Join(parts, " | ")
}

// ---- gm_pack_mcp_check ----

func gmPackMCPCheck(ctx context.Context, req *mcp.CallToolRequest, in mcpCheckParams) (*mcp.CallToolResult, mcpCheckOut, error) {
	home, err := mcpHome(in.Home)
	if err != nil {
		return nil, mcpCheckOut{}, err
	}
	roots := packRootsForEnginesMCP(home)

	// alvos: o pack pedido (filtro) ou TODOS os state packs (default —
	// check é read-only, cobrir tudo é o comportamento útil)
	type target struct{ id, dir string }
	var targets []target
	if in.Pack != "" {
		dir, rerr := resolveStatePackSkeleton(in.Pack, roots)
		if rerr != nil {
			return toolError("%s", rerr.Error()), mcpCheckOut{}, nil
		}
		id, perr := packIDFor(dir)
		if perr != nil {
			return nil, mcpCheckOut{}, perr
		}
		targets = []target{{id, dir}}
	} else {
		packs, lerr := pack.ListState(roots)
		if lerr != nil {
			return nil, mcpCheckOut{}, lerr
		}
		if len(packs) == 0 {
			return toolError("%s", i18n.T("mcp.check.no_packs")), mcpCheckOut{}, nil
		}
		for _, p := range packs {
			targets = append(targets, target{p.Spec.ID, p.Path})
		}
	}

	statuses := make([]mcpCheckPackStatus, 0, len(targets))
	for _, t := range targets {
		st := mcpCheckPackStatus{
			Pack:            t.id,
			EmbeddedVersion: skeleton.EmbeddedVersion(),
		}
		data, rerr := os.ReadFile(filepath.Join(t.dir, "mcp", "server.js"))
		if rerr != nil {
			// server-ausente → sugere scaffold (mesmo estado do pack mcp status)
			st.Status = coreinstall.PackMCPStateServerAusente
			statuses = append(statuses, st)
			continue
		}
		cur, found := skeleton.ParseMarker(data)
		if !found {
			st.Status = string(skeleton.StatusNoMarker) // custom — upgrade só com force
			statuses = append(statuses, st)
			continue
		}
		st.Status = string(skeleton.CompareSkeleton(cur))
		st.CurrentVersion = &cur
		statuses = append(statuses, st)
	}

	return nil, mcpCheckOut{
		Tool:            "gm_pack_mcp_check",
		SkeletonVersion: skeleton.SkeletonVersion,
		EmbeddedVersion: skeleton.EmbeddedVersion(),
		Packs:           statuses,
	}, nil
}

// ---- gm_pack_mcp_upgrade ----

func gmPackMCPUpgrade(ctx context.Context, req *mcp.CallToolRequest, in mcpUpgradeParams) (*mcp.CallToolResult, mcpUpgradeOut, error) {
	home, err := mcpHome(in.Home)
	if err != nil {
		return nil, mcpUpgradeOut{}, err
	}
	roots := packRootsForEnginesMCP(home)
	dir, rerr := resolveStatePackSkeleton(in.Pack, roots)
	if rerr != nil {
		return toolError("%s", rerr.Error()), mcpUpgradeOut{}, nil
	}
	packID, perr := packIDFor(dir)
	if perr != nil {
		return nil, mcpUpgradeOut{}, perr
	}
	// defesa em profundidade (HIGH): mesma allowlist do scaffold — o id
	// alimenta interpolação de template JS; re-checa antes de qualquer Render
	if terr := validateSkeletonPackID(packID); terr != nil {
		return toolError("%s", terr.Error()), mcpUpgradeOut{}, nil
	}
	serverPath := filepath.Join(dir, "mcp", "server.js")
	current, rerr := os.ReadFile(serverPath)
	if rerr != nil {
		// server-ausente → aponta o scaffold (o upgrade não inventa server)
		return toolError("%s", i18n.T("mcp.upgrade.server_missing", packID)), mcpUpgradeOut{}, nil
	}
	oldVersion := "custom"
	if v, found := skeleton.ParseMarker(current); found {
		oldVersion = "v" + fmt.Sprint(v)
		// guarda de NÃO-DOWNGRADE — INCONDICIONAL (force não bypassa: o
		// operador pediu "nunca downgrade"; v99 → v1 passava silencioso
		// antes desta guarda). force continua servindo só ao caso custom.
		if v > skeleton.EmbeddedVersion() {
			return toolError("%s", i18n.T("mcp.upgrade.downgrade_refused", oldVersion, skeleton.SkeletonVersion)), mcpUpgradeOut{}, nil
		}
	} else if !in.Force {
		// server custom (sem marker) = decisão humana — nunca sobrescrever sem force
		return toolError("%s", i18n.T("mcp.upgrade.custom_requires_force", packID)), mcpUpgradeOut{}, nil
	}

	// guarda de registry não-vazio (pré-escrita): sem NENHUMA tool em
	// mcp/tools/ o server novo subiria com registry vazio — o caminho para
	// um server novo é o scaffold, não o upgrade
	toolsPreserved := listToolsPreserved(dir)
	if countJSTools(toolsPreserved) == 0 {
		return toolError("%s", i18n.T("mcp.upgrade.no_tools")), mcpUpgradeOut{}, nil
	}

	// node ≥ 20 antes da escrita destrutiva (a bateria pós-troca exige Node)
	nodeVersion, nodeMajor, nodePresent := nodeVersionReport()
	if !nodePresent {
		return toolError("%s", i18n.T("mcp.scaffold.node_missing")), mcpUpgradeOut{}, nil
	}
	if nodeMajor < nodeMinMajor {
		return toolError("%s", i18n.T("mcp.scaffold.node_old", nodeVersion, nodeMajor)), mcpUpgradeOut{}, nil
	}

	if !in.Confirm && !in.DryRun {
		return toolError("%s", i18n.T("mcp.upgrade.confirm_required")), mcpUpgradeOut{}, nil
	}

	filesReplaced := []string{"mcp/server.js", "mcp/server.test.mjs"}

	if in.DryRun {
		return nil, mcpUpgradeOut{
			Tool: "gm_pack_mcp_upgrade", Pack: packID, PackDir: dir,
			DryRun: in.DryRun, OldVersion: oldVersion,
			NewVersion: skeleton.SkeletonVersion,
			// preview: os 2 arquivos que SERÃO substituídos; tools/ fica de fora
			FilesReplaced: filesReplaced, ToolsPreserved: toolsPreserved,
		}, nil
	}

	// snapshot para o rollback: o estado anterior FUNCIONAVA — a troca que
	// quebrar a validação não pode persistir
	snap := snapshotFiles(dir, filesReplaced)

	// regenera SOMENTE server.js + server.test.mjs — mcp/tools/** intocado.
	// O domain/toolName da tool de exemplo só existem no 3º arquivo do
	// Render, que o upgrade descarta.
	rendered := skeleton.Render(packID, "", "", "")
	var toWrite []skeleton.RenderedFile
	for _, f := range rendered {
		if f.Rel == "mcp/server.js" || f.Rel == "mcp/server.test.mjs" {
			toWrite = append(toWrite, f)
		}
	}
	if _, werr := writeSkeletonFiles(dir, toWrite); werr != nil {
		return nil, mcpUpgradeOut{}, werr
	}

	validation := validateSkeletonFn(dir, "pack-"+packID)
	out := mcpUpgradeOut{
		Tool: "gm_pack_mcp_upgrade", Pack: packID, PackDir: dir,
		OldVersion: oldVersion, NewVersion: skeleton.SkeletonVersion,
		FilesReplaced: filesReplaced, ToolsPreserved: toolsPreserved,
		Validation: validation,
	}
	if !validation.OK {
		// rollback: restaura os 2 arquivos ao snapshot (inexistente antes →
		// removido) e declara a reversão no tool-error
		if rerr := restoreFiles(dir, snap); rerr != nil {
			return nil, mcpUpgradeOut{}, rerr
		}
		return toolError("%s", i18n.T("mcp.upgrade.reverted", validationSummary(validation))), out, nil
	}
	return nil, out, nil
}
