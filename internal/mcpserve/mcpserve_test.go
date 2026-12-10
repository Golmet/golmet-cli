package mcpserve

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Golmet/golmet-cli/internal/core/indexstate"
	"github.com/Golmet/golmet-cli/internal/core/scaffold"
	"github.com/Golmet/golmet-cli/internal/core/update"
	"github.com/Golmet/golmet-cli/internal/core/upgrade"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// session conecta um client MCP de teste ao server via transporte
// in-memory (equivalente stdio do SDK).
func session(t *testing.T, ctx context.Context) *mcp.ClientSession {
	t.Helper()
	server := NewServer()
	ct, st := mcp.NewInMemoryTransports()
	if _, err := server.Connect(ctx, st, nil); err != nil {
		t.Fatalf("server.Connect: %v", err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "golmet-test", Version: "0"}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("client.Connect: %v", err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

// callTool executa a tool e devolve o resultado + o texto do conteúdo.
func callTool(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (*mcp.CallToolResult, string) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      name,
		Arguments: args,
	})
	if err != nil {
		t.Fatalf("CallTool %s: %v", name, err)
	}
	var sb strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			sb.WriteString(tc.Text)
		}
	}
	return res, sb.String()
}

func scaffoldWS(t *testing.T) string {
	t.Helper()
	ws := filepath.Join(t.TempDir(), "ws")
	if _, err := scaffold.Run(filepath.Dir(ws), filepath.Base(ws), scaffold.Options{}); err != nil {
		t.Fatalf("scaffold: %v", err)
	}
	return ws
}

func TestHandshakeAndServerInfo(t *testing.T) {
	cs := session(t, context.Background())
	ir := cs.InitializeResult()
	if ir == nil || ir.ServerInfo == nil {
		t.Fatalf("InitializeResult incompleto: %+v", ir)
	}
	if ir.ServerInfo.Name != ServerName {
		t.Errorf("server name = %q, want %q", ir.ServerInfo.Name, ServerName)
	}
	if ir.ServerInfo.Version != indexstate.KitVersion {
		t.Errorf("server version = %q, want %q", ir.ServerInfo.Version, indexstate.KitVersion)
	}
	// tools anunciadas
	lt, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	names := map[string]bool{}
	for _, tl := range lt.Tools {
		names[tl.Name] = true
	}
	for _, want := range []string{"gm_validate", "gm_doctor", "gm_next", "gm_jev_classify", "gm_update", "gm_pack_update", "gm_pack_list", "gm_eval_reports", "gm_upgrade", "gm_score_ambiguity"} {
		if !names[want] {
			t.Errorf("tool %s não anunciada (%v)", want, names)
		}
	}
}

func TestGmValidateViaMCP(t *testing.T) {
	ws := scaffoldWS(t)
	cs := session(t, context.Background())
	_, out := callTool(t, cs, "gm_validate", map[string]any{"workspace": ws})
	if !strings.Contains(out, `"ok":true`) {
		t.Errorf("workspace scaffoldado deveria validar ok: %s", out)
	}
	if !strings.Contains(out, `"counts"`) {
		t.Errorf("counts ausente do payload: %s", out)
	}

	// workspace com violação → ok false + erro §11
	bad := filepath.Join(t.TempDir(), "bad")
	os.MkdirAll(bad, 0o755)
	os.WriteFile(filepath.Join(bad, "golmet.yaml"), []byte("format: 1\n"), 0o644)
	os.WriteFile(filepath.Join(bad, "REQUIREMENTS.md"),
		[]byte("# R\n\n## RN-001 — X\n> estado: active\n"), 0o644)
	_, out2 := callTool(t, cs, "gm_validate", map[string]any{"workspace": bad})
	if !strings.Contains(out2, `"ok":false`) || !strings.Contains(out2, `"H4"`) {
		t.Errorf("violations deveria produzir ok=false com H4: %s", out2)
	}

	// workspace inexistente → tool-error (isError)
	res, _ := callTool(t, cs, "gm_validate", map[string]any{"workspace": filepath.Join(t.TempDir(), "nada")})
	if !res.IsError {
		t.Errorf("workspace inválido deveria virar tool-error")
	}
}

func TestGmDoctorAndNextViaMCP(t *testing.T) {
	ws := scaffoldWS(t)
	cs := session(t, context.Background())

	// home injetável (hermético — nunca varre o config REAL do operador)
	_, out := callTool(t, cs, "gm_doctor", map[string]any{"workspace": ws, "home": t.TempDir()})
	if !strings.Contains(out, `"checks"`) || !strings.Contains(out, `"golmet.yaml"`) {
		t.Errorf("gm_doctor payload inesperado: %s", out)
	}

	_, out2 := callTool(t, cs, "gm_next", map[string]any{"workspace": ws})
	if !strings.Contains(out2, "golmet update") {
		t.Errorf("gm_next deveria recomendar update em workspace sem skills: %s", out2)
	}
	// com skills instaladas → nada pendente
	if _, err := update.Install(ws); err != nil {
		t.Fatalf("update: %v", err)
	}
	_, out3 := callTool(t, cs, "gm_next", map[string]any{"workspace": ws})
	if !strings.Contains(out3, "nada pendente") {
		t.Errorf("gm_next pós-update deveria estar em dia: %s", out3)
	}
}

// param engine do gm_doctor resolve a raiz do config via o mesmo helper do
// CLI — arquivos sem proveniência no manifest aparecem como não-
// reconstrutíveis na seção engine_config do payload.
// gm_upgrade: sem confirm e sem check é erro (padrão gm_update); check
// read-only devolve {current, latest, has_update} sem baixar nada (a
// API do GitHub é injetada via upgrade.DefaultAPIBase → httptest).
func TestGmUpgradeViaMCP(t *testing.T) {
	cs := session(t, context.Background())

	// sem confirm e sem check → tool-error com a mensagem canônica
	res, text := callTool(t, cs, "gm_upgrade", map[string]any{})
	if !res.IsError || !strings.Contains(text, "gm_upgrade exige confirm=true; nenhuma alteração foi aplicada") {
		t.Fatalf("gate de confirm ausente/mensagem errada: isError=%v texto=%s", res.IsError, text)
	}

	// check read-only contra release fake (v9.9.9) — sem tocar em nada
	release := map[string]any{
		"tag_name": "v9.9.9",
		"assets":   []map[string]string{},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(release)
	}))
	t.Cleanup(srv.Close)
	prevAPI := upgrade.DefaultAPIBase
	upgrade.DefaultAPIBase = srv.URL
	t.Cleanup(func() { upgrade.DefaultAPIBase = prevAPI })

	_, out := callTool(t, cs, "gm_upgrade", map[string]any{"check": true})
	if !strings.Contains(out, `"has_update":true`) || !strings.Contains(out, `"latest":"v9.9.9"`) || !strings.Contains(out, `"applied":false`) {
		t.Errorf("check gm_upgrade payload inesperado: %s", out)
	}
}

func TestGmDoctorEngineConfigViaMCP(t *testing.T) {
	ws := scaffoldWS(t)
	cs := session(t, context.Background())

	home := t.TempDir()
	cfgRoot := filepath.Join(home, ".config", "opencode")
	plugins := filepath.Join(cfgRoot, "plugins")
	if err := os.MkdirAll(plugins, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.js", "b.js", "c.js"} {
		if err := os.WriteFile(filepath.Join(plugins, name), []byte("plugin\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	_, out := callTool(t, cs, "gm_doctor", map[string]any{"workspace": ws, "home": home})
	if !strings.Contains(out, `"engine_config"`) {
		t.Fatalf("seção engine_config ausente do payload: %s", out)
	}
	if !strings.Contains(out, `plugins`) || !strings.Contains(out, `"untracked"`) {
		t.Errorf("plugins não apareceu como não-reconstrutível: %s", out)
	}
}

func TestGmJevClassifyViaMCP(t *testing.T) {
	// sem key → degradação estruturada offline
	t.Setenv("TYPESAFE_API_KEY", "")
	cs := session(t, context.Background())
	_, out := callTool(t, cs, "gm_jev_classify", map[string]any{"text": "x", "questions": "{}"})
	if !strings.Contains(out, `"offline":true`) || !strings.Contains(out, "TYPESAFE_API_KEY") {
		t.Errorf("sem key deveria degradar estruturado: %s", out)
	}

	// com key + mock da API Typesafe
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"resposta":"confirmada","p":0.83}`))
	}))
	defer srv.Close()
	t.Setenv("TYPESAFE_API_KEY", "test-key")
	t.Setenv("TYPESAFE_API_URL", srv.URL)
	_, out2 := callTool(t, cs, "gm_jev_classify", map[string]any{"text": "corpo RN-001", "questions": `{"confirmada":"crit"}`})
	if !strings.Contains(out2, `"offline":false`) || !strings.Contains(out2, "confirmada") {
		t.Errorf("mock deveria responder online: %s", out2)
	}
}

func TestGmUpdateConfirmationAndDryRunViaMCP(t *testing.T) {
	home := t.TempDir()
	cs := session(t, context.Background())

	res, out := callTool(t, cs, "gm_update", map[string]any{
		"home": home, "engine": "opencode",
	})
	if !res.IsError {
		t.Fatalf("confirmação ausente deveria falhar claramente: error=%v out=%s", res.IsError, out)
	}
	res, out = callTool(t, cs, "gm_update", map[string]any{
		"home": home, "engine": "opencode", "confirm": false,
	})
	if !res.IsError || !strings.Contains(out, "confirm=true") {
		t.Fatalf("confirm=false deveria falhar claramente: error=%v out=%s", res.IsError, out)
	}
	res, out = callTool(t, cs, "gm_update", map[string]any{
		"home": home, "engine": "opencode", "confirm": true, "dry_run": true,
	})
	if res.IsError || !strings.Contains(out, `"dry_run":true`) || !strings.Contains(out, `"written"`) {
		t.Fatalf("dry-run inesperado: error=%v out=%s", res.IsError, out)
	}
	if _, err := os.Stat(filepath.Join(home, ".config")); !os.IsNotExist(err) {
		t.Fatalf("dry-run criou runtime: %v", err)
	}

	res, out = callTool(t, cs, "gm_update", map[string]any{
		"home": home, "engine": "opencode", "confirm": true,
	})
	if res.IsError || !strings.Contains(out, `"origin":"embedded"`) {
		t.Fatalf("FULL embarcado inesperado: error=%v out=%s", res.IsError, out)
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "opencode", "skills", "gm-reverse", "SKILL.md")); err != nil {
		t.Fatalf("FULL não materializado: %v", err)
	}
}

// fail-closed: gm_update com engine sem skills nativas = erro no payload
// citando os compatíveis — sem degradação silenciosa para a zona.
func TestGmUpdateWeakEngineErrors(t *testing.T) {
	home := t.TempDir()
	cs := session(t, context.Background())
	res, out := callTool(t, cs, "gm_update", map[string]any{
		"home": home, "engine": "cursor", "confirm": true,
	})
	if !res.IsError {
		t.Fatalf("gm_update em engine sem skills nativas deveria falhar: out=%s", out)
	}
	if !strings.Contains(out, "perfil completo exige engine com skills nativas") ||
		!strings.Contains(out, "opencode") || !strings.Contains(out, "essencial") {
		t.Errorf("mensagem de erro incompleta: %s", out)
	}
	if _, err := os.Stat(filepath.Join(home, ".golmet")); !os.IsNotExist(err) {
		t.Errorf("gm_update inválido escreveu na zona: %v", err)
	}
}

func TestGmUpdateEmbeddedAndPackViaMCP(t *testing.T) {
	home := t.TempDir()

	cs := session(t, context.Background())
	_, out := callTool(t, cs, "gm_update", map[string]any{
		"home": home, "engine": "opencode",
		"confirm": true, "dry_run": true,
	})
	if !strings.Contains(out, `"origin":"embedded"`) {
		t.Fatalf("gm_update dry-run inesperado: %s", out)
	}
	if _, err := os.Stat(filepath.Join(home, ".golmet")); !os.IsNotExist(err) {
		t.Fatalf("gm_update dry-run criou cache/runtime: %v", err)
	}

	packDir := filepath.Join(t.TempDir(), "pack")
	if err := os.MkdirAll(filepath.Join(packDir, "skills", "gm-local"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packDir, "pack.yaml"), []byte("id: local-pack\nversion: 1.0.0\nname: Local pack\nprovides:\n  - skills/gm-local/SKILL.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packDir, "skills", "gm-local", "SKILL.md"), []byte("local pack\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, out = callTool(t, cs, "gm_pack_update", map[string]any{
		"home": home, "engine": "opencode", "source": packDir,
		"confirm": true, "dry_run": true,
	})
	if !strings.Contains(out, `"tool":"gm_pack_update"`) || !strings.Contains(out, `"dry_run":true`) {
		t.Fatalf("pack dry-run inesperado: %s", out)
	}
	if _, err := os.Stat(filepath.Join(home, ".config")); !os.IsNotExist(err) {
		t.Fatalf("pack dry-run criou runtime: %v", err)
	}

	_, out = callTool(t, cs, "gm_pack_update", map[string]any{
		"home": home, "engine": "opencode", "source": packDir, "confirm": true,
	})
	if !strings.Contains(out, `"id":"local-pack"`) {
		t.Fatalf("pack aplicado inesperadamente: %s", out)
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "opencode", "skills", "gm-local", "SKILL.md")); err != nil {
		t.Fatalf("pack não materializado: %v", err)
	}
}

func TestGmPackListViaMCP(t *testing.T) {
	cs := session(t, context.Background())
	_, out := callTool(t, cs, "gm_pack_list", map[string]any{"home": t.TempDir()})
	if !strings.Contains(out, `"tool":"gm_pack_list"`) || !strings.Contains(out, `"packs":[]`) {
		t.Fatalf("lista de packs inesperada: %s", out)
	}
}

// gm_eval grava o relatório canônico na home injetada e devolve
// report_path existente; gm_eval_reports lista o relatório gravado com
// skill/fixture parseados. A home real nunca é tocada (home injetável).
func TestGmEvalReportAndReportsList(t *testing.T) {
	home := t.TempDir()
	base := t.TempDir()
	fx := filepath.Join(base, "fx", "gm-datamodel", "fixture-001")
	ws := filepath.Join(base, "ws")
	os.MkdirAll(fx, 0o755)
	os.MkdirAll(filepath.Join(ws, "specs"), 0o755)
	os.WriteFile(filepath.Join(fx, "criteria.yaml"),
		[]byte("checks:\n  - type: file_exists\n    path: \"specs/DATA_MODEL.md\"\n"), 0o644)
	os.WriteFile(filepath.Join(ws, "specs", "DATA_MODEL.md"), []byte("# DM\nPRODUTOR\n"), 0o644)

	cs := session(t, context.Background())
	res, out := callTool(t, cs, "gm_eval", map[string]any{
		"home": home, "fixture_dir": fx, "workspace": ws,
	})
	if res.IsError || !strings.Contains(out, `"report_path"`) {
		t.Fatalf("gm_eval sem report_path: error=%v out=%s", res.IsError, out)
	}
	var payload struct {
		Pass       int    `json:"pass"`
		ReportPath string `json:"report_path"`
	}
	if err := extractJSON(out, &payload); err != nil {
		t.Fatalf("payload gm_eval inválido: %v\n%s", err, out)
	}
	if payload.Pass != 1 {
		t.Errorf("pass = %d, want 1", payload.Pass)
	}
	if st, err := os.Stat(payload.ReportPath); err != nil || st.IsDir() {
		t.Fatalf("report_path inexistente: %v (%s)", err, payload.ReportPath)
	}
	if !strings.Contains(filepath.Base(payload.ReportPath), "eval-gm-datamodel-fixture-001-") {
		t.Errorf("nome fora do padrão: %s", payload.ReportPath)
	}

	// gm_eval_reports lista o relatório gravado
	_, out2 := callTool(t, cs, "gm_eval_reports", map[string]any{"home": home})
	if !strings.Contains(out2, `"tool":"gm_eval_reports"`) ||
		!strings.Contains(out2, `"skill":"gm-datamodel"`) ||
		!strings.Contains(out2, `"fixture":"fixture-001"`) ||
		!strings.Contains(out2, `"modified"`) {
		t.Fatalf("lista de relatórios inesperada: %s", out2)
	}
	var list struct {
		Reports []struct {
			File    string `json:"file"`
			Skill   string `json:"skill"`
			Fixture string `json:"fixture"`
		} `json:"reports"`
	}
	if err := extractJSON(out2, &list); err != nil {
		t.Fatalf("payload gm_eval_reports inválido: %v\n%s", err, out2)
	}
	if len(list.Reports) != 1 || list.Reports[0].File != payload.ReportPath {
		t.Errorf("relatório listado diverge: %+v (want %s)", list.Reports, payload.ReportPath)
	}

	// home sem relatórios → lista vazia (não erro)
	_, out3 := callTool(t, cs, "gm_eval_reports", map[string]any{"home": t.TempDir()})
	if !strings.Contains(out3, `"reports":[]`) {
		t.Errorf("home vazia deveria listar []: %s", out3)
	}
}

// extractJSON decodifica o primeiro valor JSON do conteúdo da tool.
func extractJSON(text string, v any) error {
	dec := json.NewDecoder(strings.NewReader(text))
	return dec.Decode(v)
}

// A1 (P-08/T1): TODA tool declara annotations honestas — o teste itera as
// tools anunciadas e falha se alguma vier SEM annotations ou divergir dos
// hints esperados. Hints são descrição de comportamento para o client;
// nunca autorização (untrusted por spec).
func TestToolsHaveAnnotations(t *testing.T) {
	cs := session(t, context.Background())
	lt, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	deref := func(b *bool) bool {
		if b == nil {
			return true // nil = omitido = default da spec (true)
		}
		return *b
	}
	equalPtr := func(a, b *bool) bool {
		if a == nil || b == nil {
			return a == b
		}
		return *a == *b
	}
	expect := map[string]*mcp.ToolAnnotations{
		"gm_validate":        {ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
		"gm_doctor":          {ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
		"gm_next":            {ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
		"gm_jev_classify":    {ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(true)}, // rede
		"gm_status":          {ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
		"gm_index":           {ReadOnlyHint: false, DestructiveHint: boolPtr(false), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
		"gm_eval":            {ReadOnlyHint: false, DestructiveHint: boolPtr(false), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
		"gm_eval_reports":    {ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
		"gm_update":          {ReadOnlyHint: false, DestructiveHint: boolPtr(true), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
		"gm_pack_update":     {ReadOnlyHint: false, DestructiveHint: boolPtr(true), IdempotentHint: false, OpenWorldHint: boolPtr(true)}, // fonte Git
		"gm_pack_list":       {ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
		"gm_pack_publish":    {ReadOnlyHint: false, DestructiveHint: boolPtr(true), IdempotentHint: false, OpenWorldHint: boolPtr(true)}, // push
		"gm_upgrade":         {ReadOnlyHint: false, DestructiveHint: boolPtr(true), IdempotentHint: false, OpenWorldHint: boolPtr(true)}, // release do GitHub
		"gm_lint":            {ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
		"gm_graph":           {ReadOnlyHint: false, DestructiveHint: boolPtr(false), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
		"gm_score_ambiguity": {ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}
	if len(lt.Tools) != len(expect) {
		t.Errorf("tools anunciadas = %d, want %d — tool nova exige annotations aqui", len(lt.Tools), len(expect))
	}
	for _, tl := range lt.Tools {
		want, ok := expect[tl.Name]
		if !ok {
			t.Errorf("tool %s sem expectativa de annotations — atualize TestToolsHaveAnnotations", tl.Name)
			continue
		}
		if tl.Annotations == nil {
			t.Errorf("tool %s SEM annotations", tl.Name)
			continue
		}
		got := tl.Annotations
		if got.ReadOnlyHint != want.ReadOnlyHint || got.IdempotentHint != want.IdempotentHint ||
			!equalPtr(got.DestructiveHint, want.DestructiveHint) || !equalPtr(got.OpenWorldHint, want.OpenWorldHint) {
			t.Errorf("annotations de %s divergem: got {ro=%v destr=%v idem=%v open=%v} want {ro=%v destr=%v idem=%v open=%v}",
				tl.Name, got.ReadOnlyHint, deref(got.DestructiveHint), got.IdempotentHint, deref(got.OpenWorldHint),
				want.ReadOnlyHint, deref(want.DestructiveHint), want.IdempotentHint, deref(want.OpenWorldHint))
		}
	}
}

// A2: gates de validação do gm_pack_update viram tool-error (isError) com
// texto acionável — nunca erro de protocolo (o model se auto-corrige).
// Args required AUSENTES nem chegam ao handler: o schema do SDK rejeita
// antes, também como isError — as duas camadas são tool-error.
func TestGmPackUpdateGatesAreToolErrors(t *testing.T) {
	cs := session(t, context.Background())
	for _, tc := range []struct {
		name string
		args map[string]any
		want string
	}{
		{"confirm=false", map[string]any{"home": t.TempDir(), "engine": "opencode", "source": "x", "confirm": false}, "exige confirm=true"},
		{"source vazio", map[string]any{"home": t.TempDir(), "engine": "opencode", "source": "", "confirm": true}, "exige source"},
		{"engine vazio", map[string]any{"home": t.TempDir(), "source": "x", "confirm": true, "engine": ""}, "exige engine"},
		{"arg required ausente (schema do SDK)", map[string]any{"confirm": true}, "validating"},
	} {
		res, out := callTool(t, cs, "gm_pack_update", tc.args)
		if !res.IsError || !strings.Contains(out, tc.want) {
			t.Errorf("%s: esperava isError com %q — isError=%v out=%s", tc.name, tc.want, res.IsError, out)
		}
	}
}

// A2: a resolução de state pack (0/N instalados, não encontrado) é
// tool-error com a lista de id's — não erro de protocolo.
func TestGmPackPublishResolveIsToolError(t *testing.T) {
	home := t.TempDir()
	cs := session(t, context.Background())
	// 0 packs instalados
	res, out := callTool(t, cs, "gm_pack_publish", map[string]any{"home": home})
	if !res.IsError || !strings.Contains(out, "nenhum state pack instalado") {
		t.Errorf("0 packs: esperava isError acionável — isError=%v out=%s", res.IsError, out)
	}
}

// A3 (P-06/T1): caps de payload — gm_lint trunca findings no cap 200 com
// findings_total preservado e truncated declarada.
func TestGmLintPayloadCaps(t *testing.T) {
	cs := session(t, context.Background())

	ws := t.TempDir()
	os.MkdirAll(filepath.Join(ws, "coredata", "sources"), 0o755)
	os.WriteFile(filepath.Join(ws, "coredata", "registry.yaml"),
		[]byte("version: pilot-1\nitems:\n  - id: gm-a\n    kind: skill\n    body: sources/gm-a.md\n"), 0o644)
	var refs strings.Builder
	for i := 0; i < 210; i++ {
		fmt.Fprintf(&refs, "- [morto](sub/morta-%03d.md) — ref morta L1\n", i)
	}
	os.WriteFile(filepath.Join(ws, "coredata", "sources", "gm-a.md"), []byte(refs.String()), 0o644)

	_, out := callTool(t, cs, "gm_lint", map[string]any{"workspace": ws, "home": t.TempDir()})
	var rep struct {
		FindingsTotal int        `json:"findings_total"`
		Truncated     bool       `json:"truncated"`
		Findings      []struct{} `json:"findings"`
	}
	if err := extractJSON(out, &rep); err != nil {
		t.Fatalf("payload gm_lint ilegível: %v — %s", err, out)
	}
	if rep.FindingsTotal < 210 || !rep.Truncated || len(rep.Findings) != 200 {
		t.Errorf("cap do lint: total=%d truncated=%v len=%d (want >=210/true/200)", rep.FindingsTotal, rep.Truncated, len(rep.Findings))
	}
}

// A3 (P-06/T1): gm_validate trunca errors/warnings no cap 100 com totais
// preservados e truncated declarada.
func TestGmValidatePayloadCaps(t *testing.T) {
	cs := session(t, context.Background())
	bad := filepath.Join(t.TempDir(), "bad")
	os.MkdirAll(bad, 0o755)
	os.WriteFile(filepath.Join(bad, "golmet.yaml"), []byte("format: 1\n"), 0o644)
	var sb strings.Builder
	sb.WriteString("# R\n")
	for i := 1; i <= 120; i++ {
		fmt.Fprintf(&sb, "## RN-%03d — Título %03d\n> estado: active\n", i, i)
	}
	os.WriteFile(filepath.Join(bad, "REQUIREMENTS.md"), []byte(sb.String()), 0o644)

	_, out := callTool(t, cs, "gm_validate", map[string]any{"workspace": bad})
	var rep struct {
		OK            bool       `json:"ok"`
		ErrorsTotal   int        `json:"errors_total"`
		WarningsTotal int        `json:"warnings_total"`
		Truncated     bool       `json:"truncated"`
		Errors        []struct{} `json:"errors"`
		Warnings      []struct{} `json:"warnings"`
	}
	if err := extractJSON(out, &rep); err != nil {
		t.Fatalf("payload gm_validate ilegível: %v — %s", err, out)
	}
	if rep.OK || rep.ErrorsTotal < 101 || !rep.Truncated || len(rep.Errors) != 100 {
		t.Errorf("cap do validate: ok=%v errors_total=%d truncated=%v len(errors)=%d (want false/>=101/true/100)",
			rep.OK, rep.ErrorsTotal, rep.Truncated, len(rep.Errors))
	}
}

// Container (M21): o gm_index não panicava (lia só campos que o early-return
// do scan preenche), mas devolvia sucesso silencioso {index_written:false}
// sem contexto — enganoso para o agente consumidor. Agora: tool-error com a
// mesma mensagem acionável do CLI.
func TestGmIndexContainerToolError(t *testing.T) {
	root := t.TempDir()
	cfg := "format: 1\ncontainer: true\nproducts: [alfa]\n"
	if err := os.WriteFile(filepath.Join(root, "golmet.yaml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "alfa"), 0o755); err != nil {
		t.Fatal(err)
	}
	cs := session(t, context.Background())
	res, out := callTool(t, cs, "gm_index", map[string]any{"workspace": root})
	if !res.IsError {
		t.Fatalf("gm_index em container deveria virar tool-error (payload silencioso enganava): out=%s", out)
	}
	if !strings.Contains(out, "contexto container") || !strings.Contains(out, "não se aplica ao container") {
		t.Errorf("mensagem sem o contexto acionável: %s", out)
	}
}

// gm_score_ambiguity — aritmética pura da rubrica v1 (pesos 30/25/20/15/10,
// limiar 70). Casos: all-met, all-miss, mixes documentados da rubrica
// (C1+C2+C4=70 exato → clear; C1+C3+C4+C5=75 → clear) e os erros de
// input (legado parcial, não-booleano, campo extra). Na v2 os campos
// c1..c5 são opcionais no schema (podem conviver com text/markings), então
// o legado parcial é validado no handler (set incompleto → IsError);
// não-booleano e campo extra continuam sendo barrados pelo schema do SDK.
func TestGmScoreAmbiguityViaMCP(t *testing.T) {
	cs := session(t, context.Background())

	type scoreOut struct {
		Score          int    `json:"score"`
		Threshold      int    `json:"threshold"`
		RubricVersion  string `json:"rubric_version"`
		Classification string `json:"classification"`
		Action         string `json:"action"`
		Criteria       []struct {
			ID     string `json:"id"`
			Met    bool   `json:"met"`
			Weight int    `json:"weight"`
		} `json:"criteria"`
		CriteriaHit   []string `json:"criteria_hit"`
		CriteriaMiss  []string `json:"criteria_miss"`
		MissingPoints int      `json:"missing_points"`
	}

	assert := func(t *testing.T, text string, wantScore int, wantClass, wantAction string, wantHit, wantMiss []string) {
		t.Helper()
		var out scoreOut
		if err := extractJSON(text, &out); err != nil {
			t.Fatalf("payload inválido: %v\n%s", err, text)
		}
		if out.Score != wantScore || out.Classification != wantClass || out.Action != wantAction {
			t.Fatalf("score/class/action = %d/%s/%s, want %d/%s/%s", out.Score, out.Classification, out.Action, wantScore, wantClass, wantAction)
		}
		if out.Threshold != 70 || out.RubricVersion != "v1" {
			t.Errorf("threshold/rubric_version = %d/%s, want 70/v1", out.Threshold, out.RubricVersion)
		}
		if strings.Join(out.CriteriaHit, ",") != strings.Join(wantHit, ",") ||
			strings.Join(out.CriteriaMiss, ",") != strings.Join(wantMiss, ",") {
			t.Errorf("hit/miss = %v/%v, want %v/%v", out.CriteriaHit, out.CriteriaMiss, wantHit, wantMiss)
		}
		if out.MissingPoints != 100-wantScore {
			t.Errorf("missing_points = %d, want %d", out.MissingPoints, 100-wantScore)
		}
		if len(out.Criteria) != 5 || out.Criteria[0].ID != "C1" || out.Criteria[4].ID != "C5" {
			t.Errorf("criteria fora da ordem C1..C5: %+v", out.Criteria)
		}
	}

	// all-met → 100/clear/rn_candidate
	_, out := callTool(t, cs, "gm_score_ambiguity", map[string]any{
		"c1": true, "c2": true, "c3": true, "c4": true, "c5": true,
	})
	assert(t, out, 100, "clear", "rn_candidate", []string{"C1", "C2", "C3", "C4", "C5"}, []string{})

	// all-miss → 0/ambiguous/pend_followup
	_, out = callTool(t, cs, "gm_score_ambiguity", map[string]any{
		"c1": false, "c2": false, "c3": false, "c4": false, "c5": false,
	})
	assert(t, out, 0, "ambiguous", "pend_followup", []string{}, []string{"C1", "C2", "C3", "C4", "C5"})

	// mix conhecido (exemplo literal da rubrica): C1+C3+C4+C5 = 75 → clear
	_, out = callTool(t, cs, "gm_score_ambiguity", map[string]any{
		"c1": true, "c2": false, "c3": true, "c4": true, "c5": true,
	})
	assert(t, out, 75, "clear", "rn_candidate", []string{"C1", "C3", "C4", "C5"}, []string{"C2"})

	// boundary do limiar: C1+C2+C4 = 70 exato → clear
	_, out = callTool(t, cs, "gm_score_ambiguity", map[string]any{
		"c1": true, "c2": true, "c3": false, "c4": true, "c5": false,
	})
	assert(t, out, 70, "clear", "rn_candidate", []string{"C1", "C2", "C4"}, []string{"C3", "C5"})

	// legado parcial (c5 ausente) → tool-error: com os campos opcionais
	// no schema (v2), o set legado incompleto é validado no handler
	res, outErr := callTool(t, cs, "gm_score_ambiguity", map[string]any{
		"c1": true, "c2": true, "c3": true, "c4": true,
	})
	if !res.IsError {
		t.Errorf("campo c5 ausente deveria virar tool-error: %s", outErr)
	}
	if !strings.Contains(outErr, "incompleto") {
		t.Errorf("tool-error sem mensagem de set incompleto: %s", outErr)
	}

	// campo não-booleano → tool-error
	res, outErr = callTool(t, cs, "gm_score_ambiguity", map[string]any{
		"c1": "sim", "c2": true, "c3": true, "c4": true, "c5": true,
	})
	if !res.IsError || !strings.Contains(outErr, "validating") {
		t.Errorf("c1 não-booleano deveria virar tool-error de validação: isError=%v %s", res.IsError, outErr)
	}

	// campo extra → tool-error (additionalProperties: false)
	res, outErr = callTool(t, cs, "gm_score_ambiguity", map[string]any{
		"c1": true, "c2": true, "c3": true, "c4": true, "c5": true, "c6": true,
	})
	if !res.IsError || !strings.Contains(outErr, "validating") {
		t.Errorf("campo extra c6 deveria virar tool-error de validação: isError=%v %s", res.IsError, outErr)
	}
}

// gm_score_ambiguity v2 — só-texto (sem bloco de score, com
// deterministic + suggest_markings), texto+markings (blocos combinados
// com aggregation), N=2 empate (divergent_criteria + fail-closed no
// score), validações de input (set incompleto do markings via schema do
// SDK, legado parcial, nenhum input, > 10 juízes) e legado compat v1.
func TestGmScoreAmbiguityV2ViaMCP(t *testing.T) {
	cs := session(t, context.Background())

	// só text → deterministic + suggest, SEM bloco de score
	_, out := callTool(t, cs, "gm_score_ambiguity", map[string]any{
		"text": "O sistema deve exibir o resumo adequado ao perfil",
	})
	for _, absent := range []string{`"score"`, `"classification"`, `"aggregation"`, `"threshold"`} {
		if strings.Contains(out, absent) {
			t.Errorf("só-texto não deveria ter %s: %s", absent, out)
		}
	}
	for _, want := range []string{`"deterministic"`, `"weak_phrases"`, `"adequado"`, `"ears_ok"`, `"suggest_markings"`, `"c2":false`} {
		if !strings.Contains(out, want) {
			t.Errorf("payload só-texto sem %s: %s", want, out)
		}
	}

	// text + markings (N=2 unânime) → blocos combinados + aggregation
	_, out = callTool(t, cs, "gm_score_ambiguity", map[string]any{
		"text": "O sistema deve exibir o resumo adequado",
		"markings": []map[string]bool{
			{"c1": true, "c2": false, "c3": true, "c4": true, "c5": true},
			{"c1": true, "c2": false, "c3": true, "c4": true, "c5": true},
		},
	})
	if !strings.Contains(out, `"score":75`) || !strings.Contains(out, `"aggregation"`) || !strings.Contains(out, `"deterministic"`) {
		t.Errorf("blocos combinados ausentes: %s", out)
	}
	if !strings.Contains(out, `"judges":2`) || strings.Contains(out, `"divergent":true`) {
		t.Errorf("aggregation inesperada: %s", out)
	}

	// N=2 empate no C1 → divergent_criteria + fail-closed (score 70)
	_, out = callTool(t, cs, "gm_score_ambiguity", map[string]any{
		"markings": []map[string]bool{
			{"c1": true, "c2": true, "c3": true, "c4": true, "c5": true},
			{"c1": false, "c2": true, "c3": true, "c4": true, "c5": true},
		},
	})
	if !strings.Contains(out, `"divergent_criteria":["C1"]`) {
		t.Errorf("empate deveria marcar C1 divergente: %s", out)
	}
	if !strings.Contains(out, `"score":70`) {
		t.Errorf("empate fail-closed deveria tirar os 30 do C1 (score 70): %s", out)
	}

	// markings com set incompleto → tool-error (validação do schema do SDK)
	res, outErr := callTool(t, cs, "gm_score_ambiguity", map[string]any{
		"markings": []map[string]bool{{"c1": true}},
	})
	if !res.IsError {
		t.Errorf("set incompleto no markings deveria virar tool-error: %s", outErr)
	}

	// legado parcial (só c1..c4) → tool-error claro do handler
	res, outErr = callTool(t, cs, "gm_score_ambiguity", map[string]any{
		"c1": true, "c2": true, "c3": true, "c4": true,
	})
	if !res.IsError || !strings.Contains(outErr, "incompleto") {
		t.Errorf("legado parcial deveria virar tool-error 'incompleto': isError=%v %s", res.IsError, outErr)
	}

	// nenhum input → tool-error
	res, outErr = callTool(t, cs, "gm_score_ambiguity", map[string]any{})
	if !res.IsError {
		t.Errorf("nenhum input deveria virar tool-error: %s", outErr)
	}

	// > 10 juízes → tool-error
	judges := make([]map[string]bool, 11)
	for i := range judges {
		judges[i] = map[string]bool{"c1": true, "c2": true, "c3": true, "c4": true, "c5": true}
	}
	res, outErr = callTool(t, cs, "gm_score_ambiguity", map[string]any{"markings": judges})
	if !res.IsError || !strings.Contains(outErr, "10") {
		t.Errorf("11 juízes deveria virar tool-error: isError=%v %s", res.IsError, outErr)
	}

	// legado compat: c1..c5 diretos → v1 inalterado (75/clear, sem blocos v2)
	_, out = callTool(t, cs, "gm_score_ambiguity", map[string]any{
		"c1": true, "c2": false, "c3": true, "c4": true, "c5": true,
	})
	if !strings.Contains(out, `"score":75`) || strings.Contains(out, `"aggregation"`) || strings.Contains(out, `"deterministic"`) {
		t.Errorf("legado divergiu do v1: %s", out)
	}
}

// gm_score_ambiguity — cap do input text contado em RUNES (não bytes —
// PT acentuado): exatamente no cap passa; 1 rune a mais → tool-error
// acionável citando o cap e pedindo dividir o requisito.
func TestGmScoreAmbiguityTextCapViaMCP(t *testing.T) {
	cs := session(t, context.Background())

	// exatamente 20000 runes ASCII → ok
	_, out := callTool(t, cs, "gm_score_ambiguity", map[string]any{
		"text": strings.Repeat("a", maxScoreTextRunes),
	})
	if strings.Contains(out, "excede") {
		t.Errorf("texto no cap não deveria ser rejeitado: %s", out)
	}

	// 20001 runes → tool-error com o cap e a orientação
	res, outErr := callTool(t, cs, "gm_score_ambiguity", map[string]any{
		"text": strings.Repeat("a", maxScoreTextRunes+1),
	})
	if !res.IsError || !strings.Contains(outErr, "20000") || !strings.Contains(outErr, "divida em requisitos menores") {
		t.Errorf("texto acima do cap deveria virar tool-error acionável: isError=%v %s", res.IsError, outErr)
	}

	// contagem em RUNES: 20000 runes multibyte (â = 2 bytes) → ok
	_, out = callTool(t, cs, "gm_score_ambiguity", map[string]any{
		"text": strings.Repeat("â", maxScoreTextRunes),
	})
	if strings.Contains(out, "excede") {
		t.Errorf("20000 runes multibyte não deveria ser rejeitado (cap é em runes): %s", out)
	}
}

// gm_score_ambiguity — modo compacto: compact=true omite o eco
// criteria[] e missing_points (derivável de criteria_miss) e mantém
// score/threshold/rubric_version/classification/action/criteria_hit/
// criteria_miss + deterministic e aggregation (o bloco deterministic
// nunca é omitido — é o valor da tool). compact=false/ausente é
// byte-a-byte idêntico ao comportamento sem o flag.
func TestGmScoreAmbiguityCompactViaMCP(t *testing.T) {
	cs := session(t, context.Background())
	base := map[string]any{
		"text": "O sistema deve exibir o resumo adequado",
		"markings": []map[string]bool{
			{"c1": true, "c2": false, "c3": true, "c4": true, "c5": true},
			{"c1": true, "c2": false, "c3": true, "c4": true, "c5": true},
		},
	}
	withFlag := func(v bool) map[string]any {
		in := map[string]any{"compact": v}
		for k, val := range base {
			in[k] = val
		}
		return in
	}

	// compact=true (text + markings N=2) → modo SECO: aggregation
	// presente (judges/divergent, sem per_criterion) + criteria/
	// missing_points/hit/miss/deterministic/suggest_markings ausentes
	_, out := callTool(t, cs, "gm_score_ambiguity", withFlag(true))
	var payload map[string]json.RawMessage
	if err := extractJSON(out, &payload); err != nil {
		t.Fatalf("payload inválido: %v\n%s", err, out)
	}
	for _, absent := range []string{"criteria", "missing_points", "criteria_hit",
		"criteria_miss", "deterministic", "suggest_markings", "per_criterion"} {
		if strings.Contains(out, `"`) && strings.Contains(out, `"`+absent+`"`) {
			t.Errorf("compact=true deveria omitir %q: %s", absent, out)
		}
	}
	for _, want := range []string{"score", "threshold", "rubric_version", "classification",
		"action", "aggregation"} {
		if _, ok := payload[want]; !ok {
			t.Errorf("compact=true deveria manter %q: %s", want, out)
		}
	}
	if !strings.Contains(out, `"judges":2`) {
		t.Errorf("aggregation deveria permanecer no compacto: %s", out)
	}
	if strings.Contains(string(payload["aggregation"]), "per_criterion") {
		t.Errorf("aggregation no compacto não deveria trazer per_criterion: %s", string(payload["aggregation"]))
	}

	// modo normal (compact=false) mantém deterministic, suggest_markings,
	// criteria[] e hit/miss (verificado no payload full abaixo)

	// compat: compact=false e compact ausente → byte-a-byte idênticos
	// entre si e com o eco criteria[]/missing_points presente
	_, outFalse := callTool(t, cs, "gm_score_ambiguity", withFlag(false))
	_, outAbsent := callTool(t, cs, "gm_score_ambiguity", base)
	if outFalse != outAbsent {
		t.Errorf("compact=false divergiu do default (ausente):\n false  %s\n absent %s", outFalse, outAbsent)
	}
	var full map[string]json.RawMessage
	if err := extractJSON(outAbsent, &full); err != nil {
		t.Fatalf("payload inválido: %v\n%s", err, outAbsent)
	}
	for _, want := range []string{"criteria", "missing_points", "deterministic",
		"suggest_markings", "criteria_hit", "criteria_miss"} {
		if _, ok := full[want]; !ok {
			t.Errorf("default deveria manter %q: %s", want, outAbsent)
		}
	}
	if len(full) == len(payload) {
		t.Errorf("compact deveria ter menos chaves que o default (%d): %s", len(full), out)
	}
}
