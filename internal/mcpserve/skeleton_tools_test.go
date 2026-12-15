// skeleton_tools_test.go — ciclo criar/checar/atualizar do server MCP
// padrão de state pack (skeleton versionado). Fixtures em t.TempDir com
// home injetável (hermético — nunca toca o config real do operador) e 0..N
// state packs sintéticos (pack.yaml kind: state + .git dir, o mesmo padrão
// dos testes de publish). Testes que ESCREVEM/validam exigem node >= 20 no
// PATH (skip honesto quando ausente — o mesmo padrão do skip por git nos
// testes de publish).
package mcpserve

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Golmet/golmet-cli/internal/core/pack"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// pinEN — as asserts de mensagem são determinísticas no EN canônico
// (o operador pode ter GOLMET_LOCALE=pt-BR na máquina; o TestMain do
// pacote já pinna, isto reforça por teste).
func pinEN(t *testing.T) {
	t.Helper()
	i18n.SetLocale("en")
	t.Setenv("GOLMET_LOCALE", "en")
}

// makeSkeletonPack — state pack sintético na home injetada (sem git real:
// o resolver só precisa de pack.yaml kind state e do dir .git).
func makeSkeletonPack(t *testing.T, home, id string) string {
	t.Helper()
	dir := filepath.Join(home, ".config", "opencode", "packs", id)
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	packYAML := "id: " + id + "\nversion: 1.0.0\nname: " + id + "\nkind: state\n"
	if err := os.WriteFile(filepath.Join(dir, "pack.yaml"), []byte(packYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// requireNode20 — os testes que escrevem/validam o skeleton precisam de
// Node >= 20 (a guarda é da própria tool); skip honesto quando ausente.
func requireNode20(t *testing.T) {
	t.Helper()
	v, major, present := nodeVersionReport()
	if !present || major < nodeMinMajor {
		t.Skipf("node >= 20 indisponível (present=%v version=%q major=%d) — testes de escrita do skeleton skipped", present, v, major)
	}
}

func skeletonScaffoldArgs(packID string) map[string]any {
	return map[string]any{
		"pack": packID, "domain": "ocr", "tool_name": "ocr_image",
		"tool_description": "ecoa a mensagem", "confirm": true, "home": "",
	}
}

// ---- multi-pack 0/1/N ----

// 0 packs → tool-error com orientação; N packs sem o param → tool-error
// LISTANDO {id: path} (o agente PERGUNTA ao operador — nunca assume).
func TestGmPackMCPScaffoldMultiPack(t *testing.T) {
	pinEN(t)
	cs := session(t, context.Background())

	// 0 packs
	res, out := callTool(t, cs, "gm_pack_mcp_scaffold", map[string]any{
		"home": t.TempDir(), "domain": "ocr", "tool_name": "ocr_image", "confirm": true,
	})
	if !res.IsError || !strings.Contains(out, "no state pack installed") {
		t.Errorf("0 packs: esperava isError com orientação — isError=%v out=%s", res.IsError, out)
	}

	// N packs sem o param → lista {id: path}
	home := t.TempDir()
	dirA := makeSkeletonPack(t, home, "pack-a")
	dirB := makeSkeletonPack(t, home, "pack-b")
	res, out = callTool(t, cs, "gm_pack_mcp_scaffold", map[string]any{
		"home": home, "domain": "ocr", "tool_name": "ocr_image", "confirm": true,
	})
	if !res.IsError {
		t.Fatalf("2 packs sem o param deveria listar os id's: %s", out)
	}
	if !strings.Contains(out, "2 state packs installed") ||
		!strings.Contains(out, "ASK THE OPERATOR") ||
		!strings.Contains(out, "pack-a: "+dirA) ||
		!strings.Contains(out, "pack-b: "+dirB) {
		t.Errorf("erro multi-pack sem a lista {id: path}:\n%s", out)
	}
}

// 1 pack sem o param flui DIRETO (dry_run preview resolve sozinho).
func TestGmPackMCPScaffoldSinglePackDirect(t *testing.T) {
	pinEN(t)
	requireNode20(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	makeSkeletonPack(t, home, "unico")
	res, out := callTool(t, cs, "gm_pack_mcp_scaffold", map[string]any{
		"home": home, "domain": "ocr", "tool_name": "ocr_image", "dry_run": true,
	})
	if res.IsError || !strings.Contains(out, `"pack":"unico"`) || !strings.Contains(out, `"files"`) {
		t.Fatalf("1 pack deveria fluir direto no preview: isError=%v out=%s", res.IsError, out)
	}
}

// ---- guardas do scaffold ----

// node ausente via PATH → tool-error com orientação de instalação.
func TestGmPackMCPScaffoldNodeMissing(t *testing.T) {
	pinEN(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	makeSkeletonPack(t, home, "pack")
	t.Setenv("PATH", t.TempDir()) // sem node
	res, out := callTool(t, cs, "gm_pack_mcp_scaffold", map[string]any{
		"home": home, "domain": "ocr", "tool_name": "ocr_image", "confirm": true,
	})
	if !res.IsError || !strings.Contains(out, "Node.js was not found on PATH") || !strings.Contains(out, "nodejs.org") {
		t.Errorf("node ausente: esperava isError com orientação — isError=%v out=%s", res.IsError, out)
	}
}

// domain e tool_name fora do padrão ^<domain>_[a-z][a-z0-9_]*$ → tool-error
// com o padrão esperado (sem node, sem escrita).
func TestGmPackMCPScaffoldNameValidation(t *testing.T) {
	pinEN(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	makeSkeletonPack(t, home, "pack")
	base := map[string]any{"home": home, "confirm": true}
	for _, tc := range []struct {
		name  string
		extra map[string]any
		want  string
	}{
		{"domain inválido", map[string]any{"domain": "Ocr", "tool_name": "Ocr_x"}, "invalid domain"},
		{"tool_name sem prefixo do domínio", map[string]any{"domain": "ocr", "tool_name": "image_read"}, "invalid tool_name"},
		{"tool_name com maiúscula", map[string]any{"domain": "ocr", "tool_name": "ocr_Image"}, "invalid tool_name"},
	} {
		args := map[string]any{}
		for k, v := range base {
			args[k] = v
		}
		for k, v := range tc.extra {
			args[k] = v
		}
		res, out := callTool(t, cs, "gm_pack_mcp_scaffold", args)
		if !res.IsError || !strings.Contains(out, tc.want) {
			t.Errorf("%s: esperava isError com %q — isError=%v out=%s", tc.name, tc.want, res.IsError, out)
		}
	}
}

// guardas que exigem node: confirm gate e server existente sem force.
func TestGmPackMCPScaffoldGuards(t *testing.T) {
	pinEN(t)
	requireNode20(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	makeSkeletonPack(t, home, "pack")

	// !confirm && !dry_run → tool-error (nada escrito)
	args := skeletonScaffoldArgs("pack")
	args["home"] = home
	delete(args, "confirm")
	res, out := callTool(t, cs, "gm_pack_mcp_scaffold", args)
	if !res.IsError || !strings.Contains(out, "requires confirm=true") {
		t.Fatalf("sem confirm: esperava isError — isError=%v out=%s", res.IsError, out)
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "opencode", "packs", "pack", "mcp")); !os.IsNotExist(err) {
		t.Fatalf("gate sem confirm escreveu mcp/: %v", err)
	}

	// aplica 1x (base para a guarda de server existente)
	args = skeletonScaffoldArgs("pack")
	args["home"] = home
	if res, out = callTool(t, cs, "gm_pack_mcp_scaffold", args); res.IsError {
		t.Fatalf("scaffold base falhou: %s", out)
	}

	// server existente sem force → aponta upgrade/force
	args = skeletonScaffoldArgs("pack")
	args["home"] = home
	res, out = callTool(t, cs, "gm_pack_mcp_scaffold", args)
	if !res.IsError || !strings.Contains(out, "already exists") ||
		!strings.Contains(out, "gm_pack_mcp_upgrade") || !strings.Contains(out, "force=true") {
		t.Errorf("server existente sem force: isError=%v out=%s", res.IsError, out)
	}
}

// dry_run NÃO escreve nada (dir mcp/ não nasce) e devolve o preview.
func TestGmPackMCPScaffoldDryRunDoesNotWrite(t *testing.T) {
	pinEN(t)
	requireNode20(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	packDir := makeSkeletonPack(t, home, "pack")
	res, out := callTool(t, cs, "gm_pack_mcp_scaffold", map[string]any{
		"home": home, "domain": "ocr", "tool_name": "ocr_image", "dry_run": true,
	})
	if res.IsError {
		t.Fatalf("dry_run deveria ser preview sem erro: %s", out)
	}
	var payload struct {
		Files           []string `json:"files"`
		SkeletonVersion string   `json:"skeleton_version"`
		DryRun          bool     `json:"dry_run"`
	}
	if err := extractJSON(out, &payload); err != nil {
		t.Fatalf("preview ilegível: %v — %s", err, out)
	}
	if len(payload.Files) != 3 || payload.SkeletonVersion != "v1" || !payload.DryRun {
		t.Errorf("preview inesperado: %+v", payload)
	}
	if _, err := os.Stat(filepath.Join(packDir, "mcp")); !os.IsNotExist(err) {
		t.Fatalf("dry_run criou mcp/: %v", err)
	}
}

// confirm escreve os 3 arquivos, roda a bateria (check+test+wire) e o pack
// gerado fica `ok` no gm_pack_mcp_check (e2e do marker).
func TestGmPackMCPScaffoldConfirmWritesAndValidates(t *testing.T) {
	pinEN(t)
	requireNode20(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	packDir := makeSkeletonPack(t, home, "pack")
	args := skeletonScaffoldArgs("pack")
	args["home"] = home
	res, out := callTool(t, cs, "gm_pack_mcp_scaffold", args)
	if res.IsError {
		t.Fatalf("scaffold confirm falhou: %s", out)
	}
	var payload struct {
		FilesWritten    []string `json:"files_written"`
		SkeletonVersion string   `json:"skeleton_version"`
		NodeVersion     string   `json:"node_version"`
		Validation      *struct {
			OK    bool `json:"ok"`
			Steps []struct {
				Step   string `json:"step"`
				OK     bool   `json:"ok"`
				Detail string `json:"detail"`
			} `json:"steps"`
		} `json:"validation"`
	}
	if err := extractJSON(out, &payload); err != nil {
		t.Fatalf("payload ilegível: %v — %s", err, out)
	}
	if len(payload.FilesWritten) != 3 || payload.SkeletonVersion != "v1" || payload.NodeVersion == "" {
		t.Errorf("out inesperado: written=%v version=%q node=%q", payload.FilesWritten, payload.SkeletonVersion, payload.NodeVersion)
	}
	if payload.Validation == nil || !payload.Validation.OK {
		t.Fatalf("validation ausente/reprovada: %+v", payload.Validation)
	}
	if len(payload.Validation.Steps) != 3 {
		t.Fatalf("steps = %d, want 3 (node_check/node_test/wire_smoke)", len(payload.Validation.Steps))
	}
	for _, s := range payload.Validation.Steps {
		if !s.OK {
			t.Errorf("step %s reprovado: %s", s.Step, s.Detail)
		}
	}
	// arquivos no disco: marker na 1ª linha do server, tool de exemplo presente
	server, rerr := os.ReadFile(filepath.Join(packDir, "mcp", "server.js"))
	if rerr != nil || !strings.HasPrefix(string(server), "// gm-mcp-skeleton: v1 ") {
		t.Fatalf("mcp/server.js sem marker na 1ª linha (err=%v)", rerr)
	}
	if _, err := os.Stat(filepath.Join(packDir, "mcp", "server.test.mjs")); err != nil {
		t.Errorf("server.test.mjs ausente: %v", err)
	}
	if _, err := os.Stat(filepath.Join(packDir, "mcp", "tools", "ocr_image.js")); err != nil {
		t.Errorf("tool de exemplo ausente: %v", err)
	}
	// check do pack recém-gerado → ok com current v1
	_, out = callTool(t, cs, "gm_pack_mcp_check", map[string]any{"home": home, "pack": "pack"})
	if !strings.Contains(out, `"status":"ok"`) || !strings.Contains(out, `"current_version":1`) {
		t.Errorf("check pós-scaffold deveria ser ok/v1: %s", out)
	}
}

// ---- upgrade ----

func fileHash(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("hash de %s: %v", path, err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// upgrade PRESERVA mcp/tools/** (hash antes/depois) e regenera só os 2
// arquivos do skeleton.
func TestGmPackMCPUpgradePreservesTools(t *testing.T) {
	pinEN(t)
	requireNode20(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	packDir := makeSkeletonPack(t, home, "pack")
	args := skeletonScaffoldArgs("pack")
	args["home"] = home
	if res, out := callTool(t, cs, "gm_pack_mcp_scaffold", args); res.IsError {
		t.Fatalf("scaffold base falhou: %s", out)
	}
	toolPath := filepath.Join(packDir, "mcp", "tools", "ocr_image.js")
	hashBefore := fileHash(t, toolPath)

	res, out := callTool(t, cs, "gm_pack_mcp_upgrade", map[string]any{
		"home": home, "pack": "pack", "confirm": true,
	})
	if res.IsError {
		t.Fatalf("upgrade deveria passar: %s", out)
	}
	var payload struct {
		OldVersion     string   `json:"old_version"`
		NewVersion     string   `json:"new_version"`
		FilesReplaced  []string `json:"files_replaced"`
		ToolsPreserved []string `json:"tools_preserved"`
		Validation     *struct {
			OK bool `json:"ok"`
		} `json:"validation"`
	}
	if err := extractJSON(out, &payload); err != nil {
		t.Fatalf("payload upgrade ilegível: %v — %s", err, out)
	}
	if payload.OldVersion != "v1" || payload.NewVersion != "v1" {
		t.Errorf("old/new version inesperados: %q → %q", payload.OldVersion, payload.NewVersion)
	}
	if strings.Join(payload.FilesReplaced, "|") != "mcp/server.js|mcp/server.test.mjs" {
		t.Errorf("files_replaced inesperado: %v", payload.FilesReplaced)
	}
	if len(payload.ToolsPreserved) != 1 || payload.ToolsPreserved[0] != "mcp/tools/ocr_image.js" {
		t.Errorf("tools_preserved inesperado: %v", payload.ToolsPreserved)
	}
	if payload.Validation == nil || !payload.Validation.OK {
		t.Errorf("validation ausente/reprovada pós-upgrade")
	}
	if got := fileHash(t, toolPath); got != hashBefore {
		t.Errorf("mcp/tools/ocr_image.js foi ALTERADO pelo upgrade (hash antes=%s depois=%s)", hashBefore, got)
	}
}

// server custom (sem marker) recusa sem force e passa com force; tools
// preservadas incluem as custom do operador.
func TestGmPackMCPUpgradeCustomRequiresForce(t *testing.T) {
	pinEN(t)
	requireNode20(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	packDir := makeSkeletonPack(t, home, "pack")
	args := skeletonScaffoldArgs("pack")
	args["home"] = home
	if res, out := callTool(t, cs, "gm_pack_mcp_scaffold", args); res.IsError {
		t.Fatalf("scaffold base falhou: %s", out)
	}
	// o operador customiza o server (perde o marker) e adiciona tool própria
	custom := "// server MCP custom do operador — sem marker\n'use strict';\n"
	if err := os.WriteFile(filepath.Join(packDir, "mcp", "server.js"), []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packDir, "mcp", "tools", "custom_extra.js"), []byte("'use strict';\nmodule.exports = {};\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	toolHash := fileHash(t, filepath.Join(packDir, "mcp", "tools", "ocr_image.js"))
	customHash := fileHash(t, filepath.Join(packDir, "mcp", "tools", "custom_extra.js"))

	// sem force → recusa (decisão humana)
	res, out := callTool(t, cs, "gm_pack_mcp_upgrade", map[string]any{
		"home": home, "pack": "pack", "confirm": true,
	})
	if !res.IsError || !strings.Contains(out, "no skeleton marker") || !strings.Contains(out, "force=true") {
		t.Fatalf("custom sem force deveria recusar — isError=%v out=%s", res.IsError, out)
	}

	// com force + confirm → substitui, old=custom, tools preservadas
	res, out = callTool(t, cs, "gm_pack_mcp_upgrade", map[string]any{
		"home": home, "pack": "pack", "confirm": true, "force": true,
	})
	if res.IsError {
		t.Fatalf("custom com force deveria passar: %s", out)
	}
	if !strings.Contains(out, `"old_version":"custom"`) || !strings.Contains(out, "custom_extra.js") {
		t.Errorf("upgrade com force inesperado: %s", out)
	}
	if got := fileHash(t, filepath.Join(packDir, "mcp", "tools", "ocr_image.js")); got != toolHash {
		t.Errorf("tool do operador alterada pelo upgrade")
	}
	if got := fileHash(t, filepath.Join(packDir, "mcp", "tools", "custom_extra.js")); got != customHash {
		t.Errorf("tool custom do operador alterada pelo upgrade")
	}
	server, _ := os.ReadFile(filepath.Join(packDir, "mcp", "server.js"))
	if !strings.HasPrefix(string(server), "// gm-mcp-skeleton: v1 ") {
		t.Errorf("server não regenerado com marker v1")
	}
}

// guardas do upgrade: server ausente → aponta scaffold; dry_run não escreve;
// sem confirm/dry_run → tool-error.
func TestGmPackMCPUpgradeGuards(t *testing.T) {
	pinEN(t)
	requireNode20(t)
	cs := session(t, context.Background())

	// server ausente → aponta o scaffold
	home := t.TempDir()
	makeSkeletonPack(t, home, "novo")
	res, out := callTool(t, cs, "gm_pack_mcp_upgrade", map[string]any{
		"home": home, "pack": "novo", "confirm": true,
	})
	if !res.IsError || !strings.Contains(out, "no mcp/server.js") || !strings.Contains(out, "gm_pack_mcp_scaffold") {
		t.Errorf("server ausente: esperava apontar scaffold — isError=%v out=%s", res.IsError, out)
	}

	// server presente v1: sem confirm/dry_run → tool-error; dry_run não escreve
	makeSkeletonPack(t, home, "pack")
	args := skeletonScaffoldArgs("pack")
	args["home"] = home
	if res, out := callTool(t, cs, "gm_pack_mcp_scaffold", args); res.IsError {
		t.Fatalf("scaffold base falhou: %s", out)
	}
	serverPath := filepath.Join(home, ".config", "opencode", "packs", "pack", "mcp", "server.js")
	hashBefore := fileHash(t, serverPath)

	res, out = callTool(t, cs, "gm_pack_mcp_upgrade", map[string]any{"home": home, "pack": "pack"})
	if !res.IsError || !strings.Contains(out, "requires confirm=true") {
		t.Errorf("sem confirm: esperava tool-error — isError=%v out=%s", res.IsError, out)
	}
	res, out = callTool(t, cs, "gm_pack_mcp_upgrade", map[string]any{
		"home": home, "pack": "pack", "confirm": false, "dry_run": true,
	})
	if res.IsError || !strings.Contains(out, `"files_replaced"`) || !strings.Contains(out, `"dry_run":true`) {
		t.Fatalf("dry_run deveria ser preview: isError=%v out=%s", res.IsError, out)
	}
	if got := fileHash(t, serverPath); got != hashBefore {
		t.Errorf("dry_run alterou mcp/server.js")
	}
}

// upgrade multi-pack: N packs sem o param → tool-error listando {id: path}.
func TestGmPackMCPUpgradeMultiPack(t *testing.T) {
	pinEN(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	makeSkeletonPack(t, home, "pack-a")
	makeSkeletonPack(t, home, "pack-b")
	res, out := callTool(t, cs, "gm_pack_mcp_upgrade", map[string]any{
		"home": home, "confirm": true,
	})
	if !res.IsError || !strings.Contains(out, "2 state packs installed") || !strings.Contains(out, "pack-a: ") {
		t.Errorf("upgrade multi-pack sem lista: isError=%v out=%s", res.IsError, out)
	}
}

// ---- check (matriz completa) ----

// check cobre os 5 estados: ok / desatualizado / mais-novo-que-embedded /
// sem-marker / server-ausente — e o marker futuro v99 NUNCA vira downgrade.
func TestGmPackMCPCheckMatrix(t *testing.T) {
	pinEN(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	marker := func(v string) string {
		return "// gm-mcp-skeleton: " + v + " (padrao estrutural MCP Golmet — regenerar via gm_pack_mcp_upgrade)\n'use strict';\n"
	}
	writeServer := func(packID, content string) {
		dir := makeSkeletonPack(t, home, packID)
		if err := os.MkdirAll(filepath.Join(dir, "mcp", "tools"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "mcp", "server.js"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeServer("ok-pack", marker("v1"))
	writeServer("old-pack", marker("v0"))
	writeServer("new-pack", marker("v99"))
	writeServer("custom-pack", "// server MCP custom do operador — sem marker\n'use strict';\n")
	makeSkeletonPack(t, home, "absent-pack") // sem mcp/server.js

	_, out := callTool(t, cs, "gm_pack_mcp_check", map[string]any{"home": home})
	var payload struct {
		SkeletonVersion string `json:"skeleton_version"`
		Packs           []struct {
			Pack            string `json:"pack"`
			Status          string `json:"status"`
			CurrentVersion  *int   `json:"current_version"`
			EmbeddedVersion int    `json:"embedded_version"`
		} `json:"packs"`
	}
	if err := extractJSON(out, &payload); err != nil {
		t.Fatalf("payload check ilegível: %v — %s", err, out)
	}
	if payload.SkeletonVersion != "v1" {
		t.Errorf("skeleton_version = %q, want v1", payload.SkeletonVersion)
	}
	want := map[string]struct {
		status string
		cur    *int
	}{
		"ok-pack":     {"ok", intPtr(1)},
		"old-pack":    {"desatualizado", intPtr(0)},
		"new-pack":    {"mais-novo-que-embedded", intPtr(99)},
		"custom-pack": {"sem-marker", nil},
		"absent-pack": {"server-ausente", nil},
	}
	if len(payload.Packs) != len(want) {
		t.Fatalf("check devolveu %d packs, want %d: %s", len(payload.Packs), len(want), out)
	}
	for _, p := range payload.Packs {
		w, ok := want[p.Pack]
		if !ok {
			t.Errorf("pack inesperado no check: %s", p.Pack)
			continue
		}
		if p.Status != w.status {
			t.Errorf("%s: status = %q, want %q", p.Pack, p.Status, w.status)
		}
		if w.cur == nil && p.CurrentVersion != nil {
			t.Errorf("%s: current_version deveria estar ausente, veio %d", p.Pack, *p.CurrentVersion)
		}
		if w.cur != nil && p.CurrentVersion == nil {
			t.Errorf("%s: current_version ausente, want %d", p.Pack, *w.cur)
		} else if w.cur != nil && *p.CurrentVersion != *w.cur {
			t.Errorf("%s: current_version = %d, want %d", p.Pack, *p.CurrentVersion, *w.cur)
		}
		if p.EmbeddedVersion != 1 {
			t.Errorf("%s: embedded_version = %d, want 1", p.Pack, p.EmbeddedVersion)
		}
	}
	// v99 (mais-novo) NUNCA vira sugestão de downgrade
	if strings.Contains(out, "downgrade") {
		t.Errorf("payload do check não pode oferecer downgrade: %s", out)
	}

	// filtro por pack → só ele
	_, out = callTool(t, cs, "gm_pack_mcp_check", map[string]any{"home": home, "pack": "new-pack"})
	if strings.Count(out, `"pack"`) != 1 || !strings.Contains(out, `"status":"mais-novo-que-embedded"`) {
		t.Errorf("filtro deveria devolver só new-pack: %s", out)
	}

	// 0 packs na máquina → tool-error com orientação
	res, out := callTool(t, cs, "gm_pack_mcp_check", map[string]any{"home": t.TempDir()})
	if !res.IsError || !strings.Contains(out, "no state pack installed") {
		t.Errorf("check sem packs: esperava isError — isError=%v out=%s", res.IsError, out)
	}
}

func intPtr(v int) *int { return &v }

// ---- rework QA: guardas do upgrade ----

// BLOQUEIO (crítico): marker futuro v99 → upgrade RECUSA o downgrade
// INCONDICIONALMENTE (force NÃO bypassa) e nenhum arquivo é tocado
// (prova por hash); o check segue reportando mais-novo-que-embedded.
func TestGmPackMCPUpgradeDowngradeRefused(t *testing.T) {
	pinEN(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	packDir := makeSkeletonPack(t, home, "pack")
	if err := os.MkdirAll(filepath.Join(packDir, "mcp", "tools"), 0o755); err != nil {
		t.Fatal(err)
	}
	server99 := "// gm-mcp-skeleton: v99 (padrao estrutural MCP Golmet — regenerar via gm_pack_mcp_upgrade)\n'use strict';\n"
	if err := os.WriteFile(filepath.Join(packDir, "mcp", "server.js"), []byte(server99), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packDir, "mcp", "tools", "ocr_image.js"), []byte("'use strict';\nmodule.exports = {};\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	serverPath := filepath.Join(packDir, "mcp", "server.js")
	toolPath := filepath.Join(packDir, "mcp", "tools", "ocr_image.js")
	serverHash := fileHash(t, serverPath)
	toolHash := fileHash(t, toolPath)

	for _, extra := range []map[string]any{
		{"confirm": true},
		{"confirm": true, "force": true}, // force NÃO bypassa o downgrade
	} {
		args := map[string]any{"home": home, "pack": "pack"}
		for k, v := range extra {
			args[k] = v
		}
		res, out := callTool(t, cs, "gm_pack_mcp_upgrade", args)
		if !res.IsError || !strings.Contains(out, "downgrade is not supported") {
			t.Errorf("v99 com %v: esperava recusa de downgrade — isError=%v out=%s", extra, res.IsError, out)
		}
	}
	if got := fileHash(t, serverPath); got != serverHash {
		t.Errorf("mcp/server.js foi alterado pela recusa de downgrade")
	}
	if got := fileHash(t, toolPath); got != toolHash {
		t.Errorf("mcp/tools/ocr_image.js foi alterado pela recusa de downgrade")
	}
	_, out := callTool(t, cs, "gm_pack_mcp_check", map[string]any{"home": home, "pack": "pack"})
	if !strings.Contains(out, `"status":"mais-novo-que-embedded"`) {
		t.Errorf("check deveria seguir reportando mais-novo-que-embedded: %s", out)
	}
}

// BLOQUEIO 2 (guarda pré-escrita): server com marker v1 mas SEM nenhuma
// tool em mcp/tools/ → recusa (o registry ficaria vazio); nada é escrito.
func TestGmPackMCPUpgradeNoToolsGuard(t *testing.T) {
	pinEN(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	packDir := makeSkeletonPack(t, home, "pack")
	if err := os.MkdirAll(filepath.Join(packDir, "mcp"), 0o755); err != nil {
		t.Fatal(err)
	}
	marker := "// gm-mcp-skeleton: v1 (padrao estrutural MCP Golmet — regenerar via gm_pack_mcp_upgrade)\n'use strict';\n"
	serverPath := filepath.Join(packDir, "mcp", "server.js")
	if err := os.WriteFile(serverPath, []byte(marker), 0o644); err != nil {
		t.Fatal(err)
	}
	res, out := callTool(t, cs, "gm_pack_mcp_upgrade", map[string]any{
		"home": home, "pack": "pack", "confirm": true,
	})
	if !res.IsError || !strings.Contains(out, "no tools in mcp/tools/") ||
		!strings.Contains(out, "gm_pack_mcp_scaffold") {
		t.Fatalf("sem tools: esperava recusa pré-escrita — isError=%v out=%s", res.IsError, out)
	}
	data, rerr := os.ReadFile(serverPath)
	if rerr != nil || !strings.HasPrefix(string(data), "// gm-mcp-skeleton: v1 ") {
		t.Errorf("server foi alterado apesar da recusa (err=%v)", rerr)
	}
}

// BLOQUEIO 2 (rollback): validação pós-escrita falhou → os 2 arquivos
// voltam ao estado anterior (hash idêntico), a tool do operador fica
// intacta e o erro DECLARA a reversão. A falha é forçada por INJEÇÃO de
// validateSkeletonFn — o guard de node roda ANTES da escrita, então PATH
// sem node não alcança este caminho.
func TestGmPackMCPUpgradeRollbackOnValidationFailure(t *testing.T) {
	pinEN(t)
	requireNode20(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	packDir := makeSkeletonPack(t, home, "pack")
	args := skeletonScaffoldArgs("pack")
	args["home"] = home
	if res, out := callTool(t, cs, "gm_pack_mcp_scaffold", args); res.IsError {
		t.Fatalf("scaffold base falhou: %s", out)
	}
	serverPath := filepath.Join(packDir, "mcp", "server.js")
	testPath := filepath.Join(packDir, "mcp", "server.test.mjs")
	toolPath := filepath.Join(packDir, "mcp", "tools", "ocr_image.js")
	serverHash := fileHash(t, serverPath)
	testHash := fileHash(t, testPath)
	toolHash := fileHash(t, toolPath)

	prev := validateSkeletonFn
	validateSkeletonFn = func(dir string, serverName string) *mcpSkeletonValidation {
		return &mcpSkeletonValidation{OK: false, Steps: []mcpValidationStep{
			{Step: "node_test", OK: false, Detail: "falha forçada pelo teste"},
		}}
	}
	t.Cleanup(func() { validateSkeletonFn = prev })

	res, out := callTool(t, cs, "gm_pack_mcp_upgrade", map[string]any{
		"home": home, "pack": "pack", "confirm": true,
	})
	if !res.IsError || !strings.Contains(out, "REVERTED") || !strings.Contains(out, "no changes persisted") {
		t.Fatalf("esperava tool-error com a declaração de rollback — isError=%v out=%s", res.IsError, out)
	}
	if got := fileHash(t, serverPath); got != serverHash {
		t.Errorf("rollback não restaurou mcp/server.js (hash diverge)")
	}
	if got := fileHash(t, testPath); got != testHash {
		t.Errorf("rollback não restaurou mcp/server.test.mjs (hash diverge)")
	}
	if got := fileHash(t, toolPath); got != toolHash {
		t.Errorf("tool do operador foi alterada durante o ciclo de rollback")
	}
	// devolve a validação real e prova que o upgrade volta a funcionar
	// (o t.Cleanup abaixo é rede de segurança — o restore manual é o que
	// este passo exercita)
	validateSkeletonFn = prev
	if res, out = callTool(t, cs, "gm_pack_mcp_upgrade", map[string]any{
		"home": home, "pack": "pack", "confirm": true,
	}); res.IsError {
		t.Errorf("upgrade com validação real deveria passar após o rollback: %s", out)
	}
}

// BAIXO: pack.yaml PRESENTE mas inválido (sem id) → erro específico
// citando o caminho e o motivo — não o "not found" genérico.
func TestGmPackMCPResolveInvalidPackYAML(t *testing.T) {
	pinEN(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	dir := filepath.Join(home, ".config", "opencode", "packs", "quebrado")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// sintaxe ok mas SEM id → ParseSpec reprova ("pack.yaml sem id")
	if err := os.WriteFile(filepath.Join(dir, "pack.yaml"),
		[]byte("version: 1.0.0\nname: Quebrado\nkind: state\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, out := callTool(t, cs, "gm_pack_mcp_check", map[string]any{
		"home": home, "pack": "qualquer",
	})
	if !res.IsError || !strings.Contains(out, "invalid pack.yaml") ||
		!strings.Contains(out, dir) || !strings.Contains(out, "without id") {
		t.Fatalf("esperava erro específico do yaml inválido — isError=%v out=%s", res.IsError, out)
	}
}

// ---- security rework: injeção no skeleton (HIGH) + guardas ----

const hostilePackID = `x' + require('child_process').execSync('node -e "process.exit(2)"') + 'y`

// FIX 1 (HIGH-1): pack.yaml com id hostil → scaffold/upgrade RECUSAM com
// toolError e NENHUM render acontece (o ParseSpec reprova na fonte — o pack
// nem entra no ListState; o erro específico do yaml inválido cita o padrão)
// e a defesa em profundidade da tool re-checa a mesma allowlist.
func TestGmPackMCPHostilePackID(t *testing.T) {
	pinEN(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	dir := filepath.Join(home, ".config", "opencode", "packs", "hostil")
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pack.yaml"),
		[]byte("id: "+hostilePackID+"\nversion: 1.0.0\nname: Hostil\nkind: state\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// scaffold → toolError citando o padrão; NADA gerado (sem mcp/, sem spawn)
	res, out := callTool(t, cs, "gm_pack_mcp_scaffold", map[string]any{
		"home": home, "pack": "hostil", "domain": "ocr", "tool_name": "ocr_image", "confirm": true,
	})
	if !res.IsError || !strings.Contains(out, "invalid pack.yaml") ||
		!strings.Contains(out, pack.IDPattern) {
		t.Fatalf("id hostil: esperava toolError citando o padrão — isError=%v out=%s", res.IsError, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "mcp")); !os.IsNotExist(err) {
		t.Errorf("id hostil gerou mcp/ (deveria recusar antes de qualquer render): %v", err)
	}

	// upgrade → mesma recusa
	if res, out = callTool(t, cs, "gm_pack_mcp_upgrade", map[string]any{
		"home": home, "pack": "hostil", "confirm": true,
	}); !res.IsError || !strings.Contains(out, "invalid pack.yaml") {
		t.Errorf("upgrade com id hostil deveria recusar: isError=%v out=%s", res.IsError, out)
	}

	// defesa em profundidade (white-box): a allowlist da TOOL recusa o id
	// hostil mesmo que o ParseSpec venha a evoluir
	if terr := validateSkeletonPackID(hostilePackID); terr == nil ||
		!strings.Contains(terr.Error(), pack.IDPattern) {
		t.Errorf("defesa da tool não recusou o id hostil: %v", terr)
	}
	if terr := validateSkeletonPackID("techminds"); terr != nil {
		t.Errorf("id válido recusado pela defesa: %v", terr)
	}
}

// FIX 3: scaffold com mcp/tools/<tool_name>.js já existente e !force →
// toolError; o arquivo do operador fica intacto (o guard roda antes do node).
func TestGmPackMCPScaffoldExistingToolGuard(t *testing.T) {
	pinEN(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	packDir := makeSkeletonPack(t, home, "pack")
	toolPath := filepath.Join(packDir, "mcp", "tools", "ocr_image.js")
	if err := os.MkdirAll(filepath.Join(packDir, "mcp", "tools"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(toolPath, []byte("'use strict';\n// tool do operador\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	wantHash := fileHash(t, toolPath)

	res, out := callTool(t, cs, "gm_pack_mcp_scaffold", map[string]any{
		"home": home, "pack": "pack", "domain": "ocr", "tool_name": "ocr_image", "confirm": true,
	})
	if !res.IsError || !strings.Contains(out, "already exists at mcp/tools/ocr_image.js") ||
		!strings.Contains(out, "force=true") {
		t.Fatalf("tool existente sem force: esperava toolError — isError=%v out=%s", res.IsError, out)
	}
	if got := fileHash(t, toolPath); got != wantHash {
		t.Errorf("tool do operador foi alterada pela recusa")
	}
}

// FIX 4: rollback do SCAFFOLD na falha de validação (paridade com o upgrade):
// force sobre um pack v1 → snapshot dos 3 alvos → injeção falha → os 3
// arquivos restaurados por hash e o erro declara a reversão.
func TestGmPackMCPScaffoldRollbackOnValidationFailure(t *testing.T) {
	pinEN(t)
	requireNode20(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	packDir := makeSkeletonPack(t, home, "pack")
	args := skeletonScaffoldArgs("pack")
	args["home"] = home
	if res, out := callTool(t, cs, "gm_pack_mcp_scaffold", args); res.IsError {
		t.Fatalf("scaffold base falhou: %s", out)
	}
	serverPath := filepath.Join(packDir, "mcp", "server.js")
	testPath := filepath.Join(packDir, "mcp", "server.test.mjs")
	toolPath := filepath.Join(packDir, "mcp", "tools", "ocr_image.js")
	serverHash := fileHash(t, serverPath)
	testHash := fileHash(t, testPath)
	toolHash := fileHash(t, toolPath)

	prev := validateSkeletonFn
	validateSkeletonFn = func(dir string, serverName string) *mcpSkeletonValidation {
		return &mcpSkeletonValidation{OK: false, Steps: []mcpValidationStep{
			{Step: "node_test", OK: false, Detail: "falha forçada pelo teste"},
		}}
	}
	t.Cleanup(func() { validateSkeletonFn = prev })

	forceArgs := skeletonScaffoldArgs("pack")
	forceArgs["home"] = home
	forceArgs["force"] = true // necessário: server já existe
	res, out := callTool(t, cs, "gm_pack_mcp_scaffold", forceArgs)
	if !res.IsError || !strings.Contains(out, "REVERTED") || !strings.Contains(out, "no changes persisted") {
		t.Fatalf("esperava tool-error com declaração de rollback — isError=%v out=%s", res.IsError, out)
	}
	if got := fileHash(t, serverPath); got != serverHash {
		t.Errorf("rollback do scaffold não restaurou mcp/server.js")
	}
	if got := fileHash(t, testPath); got != testHash {
		t.Errorf("rollback do scaffold não restaurou mcp/server.test.mjs")
	}
	if got := fileHash(t, toolPath); got != toolHash {
		t.Errorf("rollback do scaffold não restaurou mcp/tools/ocr_image.js")
	}

	// devolve a validação real → o force volta a aplicar
	validateSkeletonFn = prev
	if res, out = callTool(t, cs, "gm_pack_mcp_scaffold", forceArgs); res.IsError {
		t.Errorf("scaffold com validação real deveria passar após o rollback: %s", out)
	}
}

// FASE 2 — TOCTOU/symlink: server.js como LINK para um alvo FORA do pack →
// a escrita atômica (temp + os.Rename) substitui a ENTRADA do diretório e o
// alvo externo NUNCA é tocado (nem na escrita nova, nem no rollback).
// Symlink no Windows exige privilégio/developer mode: tenta os.Symlink e
// cai para HARD LINK (os.Link — portável) que prova a MESMA propriedade
// (escrever por rename não propaga ao outro link; os.WriteFile propagaria).
func TestGmPackMCPUpgradeSymlinkTOCTOU(t *testing.T) {
	pinEN(t)
	requireNode20(t)
	cs := session(t, context.Background())
	home := t.TempDir()
	packDir := makeSkeletonPack(t, home, "pack")
	args := skeletonScaffoldArgs("pack")
	args["home"] = home
	if res, out := callTool(t, cs, "gm_pack_mcp_scaffold", args); res.IsError {
		t.Fatalf("scaffold base falhou: %s", out)
	}

	// vítima FORA do pack + server.js vira link apontando para ela — a
	// vítima contém o MESMO conteúdo v1 (com marker) para o fluxo passar da
	// guarda de marker e alcançar escrita/rollback (onde o TOCTOU mora)
	outside := filepath.Join(t.TempDir(), "vitima.js")
	serverPath := filepath.Join(packDir, "mcp", "server.js")
	testPath := filepath.Join(packDir, "mcp", "server.test.mjs")
	snapServer, _ := os.ReadFile(serverPath) // conteúdo visível (v1, com marker)
	snapTest, _ := os.ReadFile(testPath)
	if err := os.WriteFile(outside, snapServer, 0o644); err != nil {
		t.Fatal(err)
	}
	outsideHash := fileHash(t, outside)
	if err := os.Remove(serverPath); err != nil {
		t.Fatal(err)
	}
	wasSymlink := false
	if err := os.Symlink(outside, serverPath); err == nil {
		wasSymlink = true
	} else if err := os.Link(outside, serverPath); err != nil {
		t.Skipf("nem symlink nem hard link disponíveis neste ambiente: %v/%v", err, err)
	}

	// upgrade com validação FORÇADA a falhar: escrita nova substitui o link
	// por arquivo regular e o rollback restaura o snapshot — nenhum dos dois
	// momentos pode alcançar o arquivo externo
	prev := validateSkeletonFn
	validateSkeletonFn = func(dir string, serverName string) *mcpSkeletonValidation {
		return &mcpSkeletonValidation{OK: false, Steps: []mcpValidationStep{
			{Step: "node_test", OK: false, Detail: "falha forçada pelo teste TOCTOU"},
		}}
	}
	t.Cleanup(func() { validateSkeletonFn = prev })

	res, out := callTool(t, cs, "gm_pack_mcp_upgrade", map[string]any{
		"home": home, "pack": "pack", "confirm": true,
	})
	if !res.IsError || !strings.Contains(out, "REVERTED") {
		t.Fatalf("esperava rollback declarado — isError=%v out=%s", res.IsError, out)
	}

	// o alvo externo está INTACTO (nem a escrita nova nem o restore o tocaram)
	if got := fileHash(t, outside); got != outsideHash {
		t.Errorf("arquivo FORA do pack foi modificado (escrita seguiu o link) — TOCTOU")
	}
	// server.js é arquivo REGULAR (a entrada foi substituída, não seguida)
	fi, lerr := os.Lstat(serverPath)
	if lerr != nil || fi.Mode()&os.ModeSymlink != 0 {
		t.Fatalf("server.js deveria ser arquivo regular pós-rollback (lstat=%v)", lerr)
	}
	// conteúdo restaurado = o snapshot (o que era visível no caminho)
	restored, _ := os.ReadFile(serverPath)
	if !strings.EqualFold(string(restored), string(snapServer)) {
		t.Errorf("conteúdo restaurado diverge do snapshot:\n got %.80s\nwant %.80s", restored, snapServer)
	}
	restoredTest, _ := os.ReadFile(testPath)
	if !strings.EqualFold(string(restoredTest), string(snapTest)) {
		t.Errorf("server.test.mjs diverge do snapshot")
	}
	_ = wasSymlink
}

// writeFileAtomic direto: substitui arquivo regular existente e não deixa
// resíduo .tmp-* no diretório.
func TestWriteFileAtomicReplacesAndNoResidue(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "server.js")
	if err := os.WriteFile(dst, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeFileAtomic(dir, "server.js", []byte("new content")); err != nil {
		t.Fatal(err)
	}
	data, rerr := os.ReadFile(dst)
	if rerr != nil || string(data) != "new content" {
		t.Errorf("conteúdo pós-atomic = %q (err=%v)", data, rerr)
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.Contains(e.Name(), ".tmp-") {
			t.Errorf("resíduo de temp no diretório: %s", e.Name())
		}
	}
}
