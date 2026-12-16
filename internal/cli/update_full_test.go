// update_full_test.go — o golmet update (subset minimum) é FULL-aware: com
// perfil completo ativo num engine com skills nativas, o subset minimum é
// SKIPADO (redundante; zona e manifest intocados, exit 0) e o --check
// declara os perfis FULL detectados (full_profiles no JSON — backward
// compatible). --base força a instalação mesmo com FULL ativo; --base +
// --full = erro de uso. A detecção lê SOMENTE os config roots de engine —
// o manifest da zona .golmet/ do workspace é do subset minimum (scaffold
// grava version lá) e NUNCA prova FULL.
//
// Integração (merge origin/main → feat/i18n): asserções ancoradas nas
// strings EN do catálogo i18n (TestMain pina locale EN — precedente do
// lint); as strings PT-BR originais do PR #38 viram keys cli.update.*
// espelhadas en+pt-BR.
package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	coreinstall "github.com/Golmet/golmet-cli/internal/core/install"
)

// writeFullManifest grava um manifest de conteúdo FULL no config root do
// engine — a MESMA fonte que o materialize escreve (content.ReadContentManifest)
// e o mesmo caminho que DetectFullProfiles resolve (EngineConfigRootFor).
func writeFullManifest(t *testing.T, home, engineID, version string) {
	t.Helper()
	root, ok := coreinstall.EngineConfigRootFor(home, engineID)
	if !ok {
		t.Fatalf("engine %s sem config root", engineID)
	}
	dir := filepath.Join(root, ".golmet")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	data := `{"version":"` + version + `","updated_at":"2026-01-01T00:00:00Z","layers":{},"files":[]}`
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// FULL ativo sem --base → skip honesto: exit 0, zona intocada, mensagem
// com os caminhos de ação (--base / update --full --engine).
func TestUpdateCmdFullActiveSkipsBaseInstall(t *testing.T) {
	home := isolatedHome(t)
	ws := scaffoldWs(t)
	writeFullManifest(t, home, "opencode", "1.2.3")

	out, err := runCmd(t, "update", ws)
	if err != nil {
		t.Fatalf("update com FULL ativo deveria sair 0, veio err=%v\n%s", err, out)
	}
	if !strings.Contains(out, "active FULL profile on engine opencode (kit 1.2.3)") {
		t.Errorf("mensagem do skip ausente:\n%s", out)
	}
	if !strings.Contains(out, "--base") || !strings.Contains(out, "golmet update --full --engine <id>") {
		t.Errorf("mensagem sem os caminhos de ação:\n%s", out)
	}
	if got := strings.Count(out, "use --base"); got != 1 {
		t.Errorf("hint de ação deveria aparecer UMA vez, veio %d:\n%s", got, out)
	}
	// zona intocada — nenhum SKILL.md instalado
	matches, _ := filepath.Glob(filepath.Join(ws, ".golmet", "skills", "*", "SKILL.md"))
	if len(matches) != 0 {
		t.Errorf("skip deveria deixar a zona intocada: %v", matches)
	}

	// --json: objeto estruturado do skip (não é um InstallReport)
	out2, err := runCmd(t, "update", ws, "--json")
	if err != nil {
		t.Fatalf("update --json: %v\n%s", err, out2)
	}
	var skip updateSkipReport
	if err := json.Unmarshal([]byte(out2), &skip); err != nil {
		t.Fatalf("json do skip ilegível: %v\n%s", err, out2)
	}
	if !skip.Skipped || skip.Reason == "" || len(skip.FullProfiles) != 1 ||
		skip.FullProfiles[0].Engine != "opencode" || skip.FullProfiles[0].KitVersion != "1.2.3" {
		t.Errorf("json do skip inesperado: %+v", skip)
	}
}

// FULL ausente → subset minimum instala como hoje (regressão) — e um
// manifest de conteúdo no WORKSPACE não prova FULL (a zona .golmet/ do
// workspace é do subset minimum: o scaffold já grava manifest com version lá).
func TestUpdateCmdWithoutFullInstallsAsToday(t *testing.T) {
	_ = isolatedHome(t) // home isolado: a detecção nunca vê o config do operador
	ws := scaffoldWs(t)
	// o scaffold já cria .golmet/manifest.json com version — explicitamente
	// reforçado com um manifest de conteúdo no workspace: NÃO é FULL
	if err := os.WriteFile(filepath.Join(ws, ".golmet", "manifest.json"),
		[]byte(`{"version":"9.9.9","updated_at":"x","layers":{},"files":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := runCmd(t, "update", ws)
	if err != nil {
		t.Fatalf("update sem FULL: %v\n%s", err, out)
	}
	if !strings.Contains(out, "16 skill(s) installed") {
		t.Errorf("update sem FULL deveria instalar o subset minimum:\n%s", out)
	}
	if strings.Contains(out, "active FULL profile") {
		t.Errorf("manifest do workspace não deveria provar FULL:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(ws, ".golmet", "skills", "gm-charter", "SKILL.md")); err != nil {
		t.Fatalf("gm-charter não instalada: %v", err)
	}

	// --check --json sem FULL: full_profiles AUSENTE (backward compat)
	out2, err := runCmd(t, "update", ws, "--check", "--json")
	if err != nil {
		t.Fatalf("update --check --json: %v\n%s", err, out2)
	}
	if strings.Contains(out2, "full_profiles") {
		t.Errorf("sem FULL o payload não deveria ter full_profiles:\n%s", out2)
	}
}

// FULL ativo + --base → instala mesmo assim (coexistência/herança em
// org-repo), com nota da override na saída.
func TestUpdateCmdBaseFlagOverridesFull(t *testing.T) {
	home := isolatedHome(t)
	ws := scaffoldWs(t)
	writeFullManifest(t, home, "opencode", "1.2.3")

	out, err := runCmd(t, "update", ws, "--base")
	if err != nil {
		t.Fatalf("update --base com FULL ativo deveria instalar: %v\n%s", err, out)
	}
	if !strings.Contains(out, "16 skill(s) installed") {
		t.Errorf("--base deveria instalar o subset minimum:\n%s", out)
	}
	if !strings.Contains(out, "note: --base") || !strings.Contains(out, "engine opencode") {
		t.Errorf("nota da override --base ausente:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(ws, ".golmet", "skills", "gm-charter", "SKILL.md")); err != nil {
		t.Fatalf("gm-charter não instalada: %v", err)
	}
}

// --check com FULL ativo → full_profiles populado (engine/versão/config
// root) e o report da zona permanece; no texto, linha "active FULL
// profile:" (catálogo EN — TestMain pina locale).
func TestUpdateCmdCheckReportsFullProfiles(t *testing.T) {
	home := isolatedHome(t)
	ws := scaffoldWs(t)
	writeFullManifest(t, home, "claude-code", "2.0.0")

	out, err := runCmd(t, "update", ws, "--check", "--json")
	if err != nil {
		t.Fatalf("update --check --json: %v\n%s", err, out)
	}
	var rep struct {
		KitVersion   string `json:"kit_version"`
		NotInstalled bool   `json:"not_installed"`
		FullProfiles []struct {
			Engine     string `json:"engine"`
			KitVersion string `json:"kit_version"`
			ConfigRoot string `json:"config_root"`
		} `json:"full_profiles"`
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("json do check ilegível: %v\n%s", err, out)
	}
	if len(rep.FullProfiles) != 1 || rep.FullProfiles[0].Engine != "claude-code" ||
		rep.FullProfiles[0].KitVersion != "2.0.0" {
		t.Errorf("full_profiles inesperado: %+v", rep.FullProfiles)
	}
	if want := filepath.Join(home, ".claude"); rep.FullProfiles[0].ConfigRoot != want {
		t.Errorf("config_root = %q, want %q", rep.FullProfiles[0].ConfigRoot, want)
	}
	if !rep.NotInstalled {
		t.Errorf("not_installed continua refletindo a zona: %+v", rep)
	}
	if strings.Contains(out, "faltantes") || !strings.Contains(out, `"zone_managed": false`) {
		t.Errorf("com FULL: sem faltantes e com zone_managed:false:\n%s", out)
	}

	out2, err := runCmd(t, "update", ws, "--check")
	if err != nil {
		t.Fatalf("update --check: %v\n%s", err, out2)
	}
	if !strings.Contains(out2, "active FULL profile: engine claude-code (kit 2.0.0)") {
		t.Errorf("linha do perfil FULL ausente do texto:\n%s", out2)
	}
	if !strings.Contains(out2, "minimum subset not managed: active FULL profile") {
		t.Errorf("linha de contexto da zona não gerida ausente:\n%s", out2)
	}
	if !strings.Contains(out2, "golmet update --full --engine <id>") {
		t.Errorf("hint do update --full ausente:\n%s", out2)
	}
	if strings.Contains(out2, "fix: run 'golmet update'") || strings.Contains(out2, "missing: ") {
		t.Errorf("zona não gerida não deveria virar drift:\n%s", out2)
	}
}

// --check sem FULL continua listando faltantes (regressão do caminho antigo)
// e sem zone_managed no JSON.
func TestUpdateCmdCheckWithoutFullListsMissing(t *testing.T) {
	_ = isolatedHome(t)
	ws := scaffoldWs(t)
	// instala o subset, remove uma skill do disco → faltante
	if _, err := runCmd(t, "update", ws); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(ws, ".golmet", "skills", "gm-charter")); err != nil {
		t.Fatal(err)
	}
	out, err := runCmd(t, "update", ws, "--check")
	if err != nil {
		t.Fatalf("update --check: %v\n%s", err, out)
	}
	if !strings.Contains(out, "missing: gm-charter") || !strings.Contains(out, "fix: run 'golmet update'") {
		t.Errorf("faltante deveria ser listado como drift:\n%s", out)
	}
	if strings.Contains(out, "not managed") {
		t.Errorf("sem FULL a zona é gerida:\n%s", out)
	}
	j, err := runCmd(t, "update", ws, "--check", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(j, "zone_managed") || !strings.Contains(j, "gm-charter") {
		t.Errorf("json sem FULL deve manter o schema antigo:\n%s", j)
	}
}

// snapshotTree devolve caminho→conteúdo de todos os arquivos sob root.
func snapshotTree(t *testing.T, root string) map[string]string {
	t.Helper()
	m := map[string]string{}
	_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			b, _ := os.ReadFile(p)
			m[p] = string(b)
		}
		return nil
	})
	return m
}

// --check --full --engine: ensaio — NADA escrito (árvore idêntica), lista o
// que seria escrito; após um update --full real, o ensaio mostra 0 a
// escrever e preserva customização local como conflito (DR-008).
func TestUpdateCmdCheckFullDryRunWritesNothing(t *testing.T) {
	home := isolatedHome(t)
	ws := scaffoldWs(t)
	before := snapshotTree(t, home)
	wsBefore := snapshotTree(t, ws)

	out, err := runCmd(t, "update", ws, "--check", "--full", "--engine", "claude-code")
	if err != nil {
		t.Fatalf("--check --full: %v\n%s", err, out)
	}
	if !strings.Contains(out, "dry-run FULL claude-code") || !strings.Contains(out, "would write:") ||
		!strings.Contains(out, "nothing was written") {
		t.Errorf("plano do ensaio ausente:\n%s", out)
	}
	if after := snapshotTree(t, home); !reflect.DeepEqual(after, before) {
		t.Errorf("ensaio alterou o home (conteúdo/arquivos): %d -> %d arquivos", len(before), len(after))
	}
	if after := snapshotTree(t, ws); !reflect.DeepEqual(after, wsBefore) {
		t.Errorf("ensaio alterou o workspace (conteúdo/arquivos): %d -> %d arquivos", len(wsBefore), len(after))
	}

	j, err := runCmd(t, "update", ws, "--check", "--full", "--engine", "claude-code", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var rep struct {
		DryRun  bool     `json:"dry_run"`
		Engine  string   `json:"engine"`
		Written []string `json:"written"`
	}
	if err := json.Unmarshal([]byte(j), &rep); err != nil {
		t.Fatalf("json ilegível: %v\n%s", err, j)
	}
	if !rep.DryRun || rep.Engine != "claude-code" || len(rep.Written) == 0 {
		t.Errorf("json do ensaio inesperado: %+v", rep)
	}

	// update --full real, depois customiza um arquivo → ensaio preserva
	if _, err := runCmd(t, "update", ws, "--full", "--engine", "claude-code"); err != nil {
		t.Fatal(err)
	}
	root, _ := coreinstall.EngineConfigRootFor(home, "claude-code")
	custom := ""
	for p := range snapshotTree(t, filepath.Join(root, "skills")) {
		custom = p
		break
	}
	if custom == "" {
		t.Fatal("nenhuma skill materializada")
	}
	if err := os.WriteFile(custom, []byte("customizado localmente\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mid := snapshotTree(t, home)
	out2, err := runCmd(t, "update", ws, "--check", "--full", "--engine", "claude-code")
	if err != nil {
		t.Fatalf("ensaio pós-materialize: %v\n%s", err, out2)
	}
	if !strings.Contains(out2, "0 file(s) would be written") || !strings.Contains(out2, "conflict preserved") {
		t.Errorf("esperava 0 a escrever e conflito preservado:\n%s", out2)
	}
	after := snapshotTree(t, home)
	for p, c := range mid {
		if after[p] != c {
			t.Errorf("ensaio alterou %s", p)
		}
	}
	if len(after) != len(mid) {
		t.Errorf("ensaio criou/removeu arquivos: %d -> %d", len(mid), len(after))
	}
}

// --check --full sem --engine → erro full_needs_engine (mesma validação do --full).
func TestUpdateCmdCheckFullNeedsEngine(t *testing.T) {
	_ = isolatedHome(t)
	ws := scaffoldWs(t)
	out, err := runCmd(t, "update", ws, "--check", "--full")
	if err == nil {
		t.Fatalf("--check --full sem --engine deveria falhar:\n%s", out)
	}
	if !strings.Contains(err.Error()+out, "--full requires --engine") {
		t.Errorf("erro full_needs_engine ausente: %v\n%s", err, out)
	}
}

// --base + --full → erro de uso (mutuamente exclusivas; mensagem no
// stderr, exit 2).
func TestUpdateCmdBaseAndFullAreExclusive(t *testing.T) {
	_ = isolatedHome(t)
	ws := scaffoldWs(t)
	out, err := runCmd(t, "update", ws, "--base", "--full", "--engine", "opencode")
	if err == nil {
		t.Fatal("--base --full deveria falhar")
	}
	if code, ok := ExitCodeOf(err); !ok || code != 2 {
		t.Errorf("--base --full deveria sair 2, veio %d (ok=%v)", code, ok)
	}
	if !strings.Contains(out, "mutually exclusive") {
		t.Errorf("mensagem de uso ausente:\n%s", out)
	}
}

// --base + --check → erro de uso: --base não se aplica ao modo consulta
// (mesmo estilo das exclusões — mensagem no stderr, exit 2).
func TestUpdateCmdBaseAndCheckAreExclusive(t *testing.T) {
	out, err := runCmd(t, "update", "--base", "--check")
	if err == nil {
		t.Fatal("--base --check deveria falhar")
	}
	if code, ok := ExitCodeOf(err); !ok || code != 2 {
		t.Errorf("--base --check deveria sair 2, veio %d (ok=%v)", code, ok)
	}
	if !strings.Contains(out, "--base does not apply to --check mode") {
		t.Errorf("mensagem de uso ausente:\n%s", out)
	}
}

// 2+ perfis FULL detectados → engines listados um por linha (com versão)
// e o hint de ação UMA única vez ao final (não repete por engine).
func TestUpdateCmdFullMultiEngineSingleHint(t *testing.T) {
	home := isolatedHome(t)
	ws := scaffoldWs(t)
	writeFullManifest(t, home, "opencode", "1.0.0")
	writeFullManifest(t, home, "claude-code", "2.0.0")

	out, err := runCmd(t, "update", ws)
	if err != nil {
		t.Fatalf("update com 2 FULL ativos deveria sair 0, veio err=%v\n%s", err, out)
	}
	if !strings.Contains(out, "active FULL profile on engine opencode (kit 1.0.0)") ||
		!strings.Contains(out, "active FULL profile on engine claude-code (kit 2.0.0)") {
		t.Errorf("engines não listados um por linha:\n%s", out)
	}
	if got := strings.Count(out, "use --base"); got != 1 {
		t.Errorf("hint de ação deveria aparecer UMA vez, veio %d:\n%s", got, out)
	}
	if !strings.Contains(out, "golmet update --full --engine <id>") {
		t.Errorf("hint genérico com <id> ausente:\n%s", out)
	}
	// zona intocada
	matches, _ := filepath.Glob(filepath.Join(ws, ".golmet", "skills", "*", "SKILL.md"))
	if len(matches) != 0 {
		t.Errorf("skip deveria deixar a zona intocada: %v", matches)
	}
}
