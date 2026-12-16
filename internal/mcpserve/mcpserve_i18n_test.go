// Testes das tools gm_i18n_* — wrapper fino do engine i18n (ARCHITECTURE
// -I18N §9): os handlers chamam RunStatus/RunLint/RunDiff/Scaffold
// DIRETAMENTE (nunca shell out). Happy path contra dir sintético, recusa de
// overwrite sem confirm (espelho do --force-confirm), recusa de embedded,
// locale obrigatório no diff e resolução de dir (param > env > nada).
// Envs de descoberta limpas por teste — hermético, nunca o pack da máquina.
// TestMain pinna o locale EN: as asserções ancoram as mensagens do catálogo
// (o servidor de produção segue a cadeia de resolução normal).
package mcpserve

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Golmet/golmet-cli/internal/i18n"
)

func TestMain(m *testing.M) {
	i18n.SetLocale("en")
	os.Exit(m.Run())
}

// clearI18nDirEnv limpa as envs de dir de locales (t.Setenv restaura).
func clearI18nDirEnv(t *testing.T) {
	t.Helper()
	t.Setenv(i18n.EnvExtraLocalesDir, "")
	t.Setenv(i18n.EnvLocalesDir, "")
}

// i18nFixtureDir monta um dir de locales sintético: es legacy-flat com uma
// key válida (cobertura parcial → lint com finding de coverage).
func i18nFixtureDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "locales")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "es.yaml"),
		[]byte("lint.workspace_missing: \"workspace %q does not exist\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestGmI18nStatusAndLintViaMCP(t *testing.T) {
	clearI18nDirEnv(t)
	dir := i18nFixtureDir(t)
	cs := session(t, context.Background())

	_, out := callTool(t, cs, "gm_i18n_status", map[string]any{"dir": dir, "home": t.TempDir()})
	var st struct {
		Dir     string `json:"dir"`
		Locales []struct {
			Locale   string  `json:"locale"`
			Format   string  `json:"format"`
			Keys     int     `json:"keys"`
			Coverage float64 `json:"coverage"`
		} `json:"locales"`
	}
	if err := extractJSON(out, &st); err != nil {
		t.Fatalf("payload gm_i18n_status ilegível: %v — %s", err, out)
	}
	if st.Dir != dir {
		t.Errorf("dir = %q, want %q", st.Dir, dir)
	}
	found := false
	for _, l := range st.Locales {
		if l.Locale == "es" {
			found = true
			if l.Format != "legacy-flat" || l.Keys != 1 || l.Coverage >= 1 {
				t.Errorf("es = %+v, want legacy-flat/1 key/cobertura parcial", l)
			}
		}
	}
	if !found {
		t.Errorf("locale es ausente do status: %s", out)
	}

	// lint: cobertura parcial = error → ok=false com finding de coverage
	_, out = callTool(t, cs, "gm_i18n_lint", map[string]any{"dir": dir, "home": t.TempDir()})
	var rep struct {
		OK       bool `json:"ok"`
		Errors   int  `json:"errors"`
		Warnings int  `json:"warnings"`
		Findings []struct {
			Check    string `json:"check"`
			Severity string `json:"severity"`
			Locale   string `json:"locale"`
		} `json:"findings"`
	}
	if err := extractJSON(out, &rep); err != nil {
		t.Fatalf("payload gm_i18n_lint ilegível: %v — %s", err, out)
	}
	if rep.OK || rep.Errors < 1 {
		t.Fatalf("lint com cobertura parcial deveria ok=false: %+v — %s", rep, out)
	}
	hasCoverage := false
	for _, f := range rep.Findings {
		if f.Check == "coverage" && f.Locale == "es" && f.Severity == "error" {
			hasCoverage = true
		}
	}
	if !hasCoverage {
		t.Errorf("finding coverage/error ausente: %s", out)
	}

	// status filtrado por locale desconhecido → tool-error declarado
	res, _ := callTool(t, cs, "gm_i18n_status", map[string]any{"dir": dir, "locale": "xx"})
	if !res.IsError {
		t.Errorf("locale desconhecido deveria virar tool-error")
	}
}

func TestGmI18nDiffViaMCP(t *testing.T) {
	clearI18nDirEnv(t)
	dir := i18nFixtureDir(t)
	cs := session(t, context.Background())

	_, out := callTool(t, cs, "gm_i18n_diff", map[string]any{"locale": "es", "dir": dir})
	var diff struct {
		Locale  string   `json:"locale"`
		Format  string   `json:"format"`
		Missing []string `json:"missing"`
		Orphan  []string `json:"orphan"`
	}
	if err := extractJSON(out, &diff); err != nil {
		t.Fatalf("payload gm_i18n_diff ilegível: %v — %s", err, out)
	}
	if diff.Locale != "es" || diff.Format != "legacy-flat" || len(diff.Missing) == 0 {
		t.Fatalf("diff inesperado: %+v — %s", diff, out)
	}

	// sem locale → tool-error. A property é required no schema da tool (o
	// SDK recusa antes do handler); com locale VAZIO o handler devolve a
	// mensagem canônica (defesa em profundidade).
	res, _ := callTool(t, cs, "gm_i18n_diff", map[string]any{"dir": dir})
	if !res.IsError {
		t.Fatalf("diff sem locale deveria virar tool-error (schema required)")
	}
	res, text := callTool(t, cs, "gm_i18n_diff", map[string]any{"locale": "", "dir": dir})
	if !res.IsError || !strings.Contains(text, "gm_i18n_diff requires the locale parameter") {
		t.Fatalf("locale obrigatório: isError=%v texto=%s", res.IsError, text)
	}

	// locale fora do dir → tool-error do engine (locale_not_found)
	res, _ = callTool(t, cs, "gm_i18n_diff", map[string]any{"locale": "xx", "dir": dir})
	if !res.IsError {
		t.Errorf("locale ausente do dir deveria virar tool-error")
	}
}

func TestGmI18nScaffoldViaMCP(t *testing.T) {
	clearI18nDirEnv(t)
	dir := i18nFixtureDir(t)
	cs := session(t, context.Background())

	// locale novo: sucesso sem confirm (nada a sobrescrever)
	_, out := callTool(t, cs, "gm_i18n_scaffold", map[string]any{"locale": "de", "dir": dir, "home": t.TempDir()})
	var sc struct {
		Tool    string   `json:"tool"`
		Locale  string   `json:"locale"`
		Written []string `json:"written"`
		Keys    int      `json:"keys"`
	}
	if err := extractJSON(out, &sc); err != nil {
		t.Fatalf("payload gm_i18n_scaffold ilegível: %v — %s", err, out)
	}
	if sc.Tool != "gm_i18n_scaffold" || sc.Locale != "de" || sc.Keys == 0 {
		t.Fatalf("scaffold inesperado: %+v — %s", sc, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "de.yaml")); err != nil {
		t.Fatalf("de.yaml não escrito: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "de.manifest.json")); err != nil {
		t.Fatalf("manifest não escrito: %v", err)
	}

	// locale existente SEM confirm → tool-error com confirm=true na mensagem
	res, text := callTool(t, cs, "gm_i18n_scaffold", map[string]any{"locale": "de", "dir": dir})
	if !res.IsError || !strings.Contains(text, "confirm=true") {
		t.Fatalf("recusa de overwrite deveria citar confirm=true: isError=%v texto=%s", res.IsError, text)
	}

	// com confirm=true → sobrescreve (glossário/overrides preservados)
	_, out = callTool(t, cs, "gm_i18n_scaffold", map[string]any{"locale": "de", "dir": dir, "confirm": true})
	if err := extractJSON(out, &sc); err != nil || sc.Locale != "de" {
		t.Fatalf("scaffold com confirm falhou: %v — %s", err, out)
	}

	// embedded (pt-BR) recusado MESMO com confirm
	res, text = callTool(t, cs, "gm_i18n_scaffold", map[string]any{"locale": "pt-BR", "dir": dir, "confirm": true})
	if !res.IsError || !strings.Contains(text, "embedded") {
		t.Fatalf("embedded deveria ser recusado: isError=%v texto=%s", res.IsError, text)
	}

	// sem locale → tool-error
	res, _ = callTool(t, cs, "gm_i18n_scaffold", map[string]any{"dir": dir})
	if !res.IsError {
		t.Errorf("scaffold sem locale deveria virar tool-error")
	}
}

// resolveI18nDirMCP: param vence env; sem param e sem env, sem packs na
// home → "" (o engine decide o erro com a mensagem canônica).
func TestResolveI18nDirMCP(t *testing.T) {
	clearI18nDirEnv(t)
	dir := i18nFixtureDir(t)
	if got := resolveI18nDirMCP(dir, t.TempDir()); got != dir {
		t.Fatalf("param deveria vencer: got %q", got)
	}
	t.Setenv(i18n.EnvExtraLocalesDir, dir)
	if got := resolveI18nDirMCP("", t.TempDir()); got != dir {
		t.Fatalf("env deveria resolver: got %q", got)
	}
	t.Setenv(i18n.EnvExtraLocalesDir, "")
	if got := resolveI18nDirMCP("", t.TempDir()); got != "" {
		t.Fatalf("sem param/env/packs deveria ser vazio: got %q", got)
	}
}

// configWS escreve um golmet.yaml no ws e fixa a âncora de walk-up do
// engine nele (a tool passa dir base vazio — o sticky resolve). Cleanup
// devolve o default.
func configWS(t *testing.T, content string) string {
	t.Helper()
	ws := t.TempDir()
	if err := os.WriteFile(filepath.Join(ws, "golmet.yaml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	i18n.SetBaseDir(ws)
	t.Cleanup(func() { i18n.SetBaseDir("") })
	return ws
}

// TestGmI18nConfigViaMCP — a tool grava a seção i18n validada: happy path
// (payload com catálogo reportado + yaml no disco), recusa de overwrite
// sem confirm (confirm=true na mensagem), recusa de locale sem catálogo
// (remediação) e recusa de chamada vazia. clear é CLI-only — a tool não
// tem param de remoção.
func TestGmI18nConfigViaMCP(t *testing.T) {
	clearI18nDirEnv(t)
	dir := i18nFixtureDir(t) // es.yaml (1 key, legacy-flat)
	t.Setenv(i18n.EnvExtraLocalesDir, dir)
	cs := session(t, context.Background())

	// happy path: produto sem seção → grava sem confirm
	ws := configWS(t, "methodology: 1\n")
	_, out := callTool(t, cs, "gm_i18n_config", map[string]any{"locale": "es", "home": t.TempDir()})
	var rep struct {
		Tool      string  `json:"tool"`
		Confirmed bool    `json:"confirmed"`
		Path      string  `json:"path"`
		Locale    string  `json:"locale"`
		Format    string  `json:"format"`
		Keys      int     `json:"keys"`
		Coverage  float64 `json:"coverage"`
	}
	if err := extractJSON(out, &rep); err != nil {
		t.Fatalf("payload gm_i18n_config ilegível: %v — %s", err, out)
	}
	if rep.Tool != "gm_i18n_config" || rep.Locale != "es" || rep.Format != "legacy-flat" || rep.Keys != 1 {
		t.Fatalf("config inesperado: %+v — %s", rep, out)
	}
	data, rerr := os.ReadFile(filepath.Join(ws, "golmet.yaml"))
	if rerr != nil || !strings.Contains(string(data), "locale: es") {
		t.Fatalf("yaml não gravado: %v — %s", rerr, data)
	}

	// overwrite sem confirm → tool-error com confirm=true (a validação de
	// catálogo vem ANTES do gate: es tem catálogo, então o que recusa é a
	// seção existente)
	configWS(t, "methodology: 1\ni18n:\n  locale: es\n")
	res, text := callTool(t, cs, "gm_i18n_config", map[string]any{"locale": "es", "home": t.TempDir()})
	if !res.IsError || !strings.Contains(text, "confirm=true") {
		t.Fatalf("recusa de overwrite deveria citar confirm=true: isError=%v texto=%s", res.IsError, text)
	}

	// locale sem catálogo → tool-error com remediação
	res, text = callTool(t, cs, "gm_i18n_config", map[string]any{"locale": "it", "home": t.TempDir()})
	if !res.IsError || !strings.Contains(text, "scaffold") {
		t.Fatalf("it sem catálogo deveria recusar com remediação: isError=%v texto=%s", res.IsError, text)
	}

	// chamada vazia → tool-error canônico da tool
	res, text = callTool(t, cs, "gm_i18n_config", map[string]any{"home": t.TempDir()})
	if !res.IsError || !strings.Contains(text, "gm_i18n_config requires") {
		t.Fatalf("chamada vazia deveria recusar: isError=%v texto=%s", res.IsError, text)
	}

	// campo inválido passa pelo choke point do engine
	res, _ = callTool(t, cs, "gm_i18n_config", map[string]any{"locale": "es!", "home": t.TempDir()})
	if !res.IsError {
		t.Errorf("locale inválido deveria virar tool-error")
	}
}
