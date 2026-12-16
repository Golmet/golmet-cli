// Testes do walk-up de workspace (DESIGN-GO-I18N-CONFIG §3-§4, D1/D2/D3):
// os 4 cenários D1 (standalone / herda da org / override do produto /
// container sem i18n), artifact_locale (D2 — resolvido, ausente = vazio,
// independente de SetLocale), D3 (locale inválido/sem catálogo → en
// silencioso, valores não-string ignorados por chave, yaml quebrado
// skipado), precedência (SetLocale > env > yaml > OS > en), byte-idêntico
// sem i18n, cache (Reload/SetBaseDir limpam; ResolveWorkspaceI18n sempre
// fresh) e o smoke do slice: workspace de org com i18n.locale: es +
// catálogo es mínimo → comando renderiza em espanhol.
package i18n

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeYAML grava um arquivo YAML (LF) no dir — golmet.yaml e catálogos
// de teste dos fixtures sintéticos.
func writeYAML(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatalf("gravar %s em %s: %v", name, dir, err)
	}
}

// mkdir subdirceta dir (fixture de produto dentro do container de org).
func mkdir(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	return dir
}

// As 3 formas reais de golmet.yaml verificadas (DESIGN §1): container de
// org, produto dentro da org e standalone — a forma de arquivo é a mesma
// (methodology: 1 + i18n opcional); o que muda é o CONTEXTO (ancestrais).
const (
	containerHead = "methodology: 1\ncontainer: true\nproducts: [FasTo, Groom]\n"
	productHead   = "methodology: 1\n"
)

// resetDefaultChain — estado para exercitar a cadeia default (explicit
// false, envs de locale/OS/extra limpos, base neutra). snapshot(t) restaura
// tudo no cleanup.
func resetDefaultChain(t *testing.T) {
	t.Helper()
	snapshot(t)
	clearLocaleEnv(t)
	clearExtraEnv(t)
	SetBaseDir(t.TempDir())
	mu.Lock()
	explicit = false
	mu.Unlock()
}

// ---- D1 — os 4 cenários do walk-up (valores DECLARADOS, sem catálogo) ----

func TestWalkUpStandaloneDeclared(t *testing.T) {
	ws := t.TempDir()
	writeYAML(t, ws, "golmet.yaml", productHead+"i18n:\n  locale: de\n")
	if w := ResolveWorkspaceI18n(ws); w != (WorkspaceI18n{Locale: "de"}) {
		t.Fatalf("standalone = %+v, want {de \"\" \"\"}", w)
	}
}

func TestWalkUpProductInheritsContainer(t *testing.T) {
	root := t.TempDir()
	writeYAML(t, root, "golmet.yaml", containerHead+"i18n:\n  locale: es\n")
	prod := filepath.Join(root, "Groom")
	mkdir(t, prod)
	writeYAML(t, prod, "golmet.yaml", productHead) // produto SEM key
	if w := ResolveWorkspaceI18n(prod); w != (WorkspaceI18n{Locale: "es"}) {
		t.Fatalf("produto = %+v, want herdar {es \"\" \"\"}", w)
	}
	if w := ResolveWorkspaceI18n(root); w != (WorkspaceI18n{Locale: "es"}) {
		t.Fatalf("container = %+v, want {es \"\" \"\"}", w)
	}
}

func TestWalkUpProductOverridesContainer(t *testing.T) {
	root := t.TempDir()
	writeYAML(t, root, "golmet.yaml", containerHead+"i18n:\n  locale: es\n")
	prod := filepath.Join(root, "Groom")
	mkdir(t, prod)
	writeYAML(t, prod, "golmet.yaml", productHead+"i18n:\n  locale: ja\n")
	if w := ResolveWorkspaceI18n(prod); w != (WorkspaceI18n{Locale: "ja"}) {
		t.Fatalf("produto = %+v, want override {ja \"\" \"\"}", w)
	}
	if w := ResolveWorkspaceI18n(root); w != (WorkspaceI18n{Locale: "es"}) {
		t.Fatalf("container = %+v, want {es \"\" \"\"}", w)
	}
}

func TestWalkUpContainerWithoutI18n(t *testing.T) {
	root := t.TempDir()
	writeYAML(t, root, "golmet.yaml", containerHead) // forma de hoje, sem i18n
	prod := filepath.Join(root, "Groom")
	mkdir(t, prod)
	if w := ResolveWorkspaceI18n(prod); w != (WorkspaceI18n{}) {
		t.Fatalf("produto sem yaml acima sem i18n = %+v, want vazia (OS/en)", w)
	}
	if w := ResolveWorkspaceI18n(root); w != (WorkspaceI18n{}) {
		t.Fatalf("container sem i18n = %+v, want vazia (OS/en)", w)
	}
}

// TestWalkUpAnchorsAtFirstLocale — o PRIMEIRO yaml com locale declarado
// (subindo) é a âncora: yamls ACIMA dela são invisíveis.
func TestWalkUpAnchorsAtFirstLocale(t *testing.T) {
	// (a) produto âncora: o es do container acima não é consultado
	root := t.TempDir()
	writeYAML(t, root, "golmet.yaml", containerHead+"i18n:\n  locale: es\n")
	prod := mkdir(t, filepath.Join(root, "Groom"))
	writeYAML(t, prod, "golmet.yaml", productHead+"i18n:\n  locale: ja\n")
	if w := ResolveWorkspaceI18n(prod); w != (WorkspaceI18n{Locale: "ja"}) {
		t.Fatalf("produto âncora = %+v, want {ja}", w)
	}

	// (b) container âncora entre produto e org: o es da org não vence
	root2 := t.TempDir()
	writeYAML(t, root2, "golmet.yaml", containerHead+"i18n:\n  locale: es\n")
	cont := mkdir(t, filepath.Join(root2, "FasTo"))
	writeYAML(t, cont, "golmet.yaml", containerHead+"i18n:\n  locale: ja\n")
	leaf := mkdir(t, filepath.Join(cont, "modulo"))
	if w := ResolveWorkspaceI18n(leaf); w != (WorkspaceI18n{Locale: "ja"}) {
		t.Fatalf("leaf sob container âncora = %+v, want {ja} (org es invisível)", w)
	}
}

// TestWalkUpArtifactAndSourceNearest — artifact_locale/source vencem por
// chave no declarado-mais-próximo até a âncora inclusive; chave ACIMA da
// âncora é invisível (produto que declara só artifact não é ignorado, e o
// locale continua herdando da org).
func TestWalkUpArtifactAndSourceNearest(t *testing.T) {
	root := t.TempDir()
	writeYAML(t, root, "golmet.yaml", containerHead+
		"i18n:\n  locale: es\n  artifact_locale: es\n  source: packs/org/i18n/cli\n")
	prod := mkdir(t, filepath.Join(root, "FasTo"))
	writeYAML(t, prod, "golmet.yaml", productHead+"i18n:\n  artifact_locale: pt-BR\n")
	if w := ResolveWorkspaceI18n(prod); w != (WorkspaceI18n{Locale: "es", ArtifactLocale: "pt-BR", Source: "packs/org/i18n/cli"}) {
		t.Fatalf("produto = %+v, want locale herda es + artifact prod + source org", w)
	}
	if w := ResolveWorkspaceI18n(root); w != (WorkspaceI18n{Locale: "es", ArtifactLocale: "es", Source: "packs/org/i18n/cli"}) {
		t.Fatalf("container = %+v, want tudo declarado nele", w)
	}

	// produto que ancora com só locale: source da org (acima) é invisível
	prod2 := mkdir(t, filepath.Join(root, "Groom"))
	writeYAML(t, prod2, "golmet.yaml", productHead+"i18n:\n  locale: ja\n")
	if w := ResolveWorkspaceI18n(prod2); w != (WorkspaceI18n{Locale: "ja"}) {
		t.Fatalf("produto âncora locale-only = %+v, want {ja} sem source da org", w)
	}
}

// ---- D3 — fail-open: quebrado/inválido nunca bloqueia ----

func TestWalkUpSkipsBrokenAndMissing(t *testing.T) {
	root := t.TempDir()
	writeYAML(t, root, "golmet.yaml", containerHead+"i18n:\n  locale: es\n")
	prod := mkdir(t, filepath.Join(root, "FasTo"))
	writeYAML(t, prod, "golmet.yaml", productHead+"i18n:\n  locale: [es\n") // yaml quebrado
	if w := ResolveWorkspaceI18n(prod); w != (WorkspaceI18n{Locale: "es"}) {
		t.Fatalf("yaml quebrado = %+v, want arquivo skipado e herdar {es}", w)
	}
	if w := ResolveWorkspaceI18n(t.TempDir()); w != (WorkspaceI18n{}) {
		t.Fatalf("sem yaml nenhum = %+v, want vazia", w)
	}
}

func TestWalkUpInvalidValuesIgnoredPerKey(t *testing.T) {
	root := t.TempDir()
	writeYAML(t, root, "golmet.yaml", containerHead+"i18n:\n  locale: es\n")
	prod := mkdir(t, filepath.Join(root, "FasTo"))
	writeYAML(t, prod, "golmet.yaml", productHead+
		"i18n:\n  locale: [es]\n  artifact_locale: 123\n  source: true\n")
	// não-strings ignorados POR CHAVE: produto não ancora, herda a org
	if w := ResolveWorkspaceI18n(prod); w != (WorkspaceI18n{Locale: "es"}) {
		t.Fatalf("valores não-string = %+v, want chave ignorada e herdar {es}", w)
	}

	// locale vazio = não declarado → herda
	prod2 := mkdir(t, filepath.Join(root, "Groom"))
	writeYAML(t, prod2, "golmet.yaml", productHead+"i18n:\n  locale: \"\"\n")
	if w := ResolveWorkspaceI18n(prod2); w != (WorkspaceI18n{Locale: "es"}) {
		t.Fatalf("locale vazio = %+v, want herdar {es}", w)
	}

	// string "123" (aspas) É declarada — raw passa; a normalização → en
	// acontece na cadeia Locale()
	prod3 := mkdir(t, filepath.Join(root, "GOLMET-CLI"))
	writeYAML(t, prod3, "golmet.yaml", productHead+"i18n:\n  locale: \"123\"\n")
	if w := ResolveWorkspaceI18n(prod3); w != (WorkspaceI18n{Locale: "123"}) {
		t.Fatalf("locale entre aspas = %+v, want raw \"123\"", w)
	}
}

// TestWalkUpFlowStyleTolerated — o loader lê yaml.v3 direto (mais tolerante
// que o subset normativo de escrita): mapa flow-style parseia igual.
func TestWalkUpFlowStyleTolerated(t *testing.T) {
	ws := t.TempDir()
	writeYAML(t, ws, "golmet.yaml", productHead+"i18n: {locale: it, artifact_locale: it}\n")
	if w := ResolveWorkspaceI18n(ws); w != (WorkspaceI18n{Locale: "it", ArtifactLocale: "it"}) {
		t.Fatalf("flow style = %+v, want {it it \"\"}", w)
	}
}

// ---- cadeia Locale(): yaml entra entre env e OS ----

func TestWorkspaceChainPrecedence(t *testing.T) {
	resetDefaultChain(t)
	Reload() // só embedados (en, pt-BR) — pt-BR não precisa de dir externo

	ws := t.TempDir()
	writeYAML(t, ws, "golmet.yaml", productHead+"i18n:\n  locale: pt-BR\n")
	SetBaseDir(ws)

	// yaml vence OS
	t.Setenv("LANG", "en_US.UTF-8")
	if got := Locale(); got != "pt-BR" {
		t.Fatalf("yaml vs OS = %q, want pt-BR", got)
	}
	// env vence yaml
	t.Setenv(EnvLocale, "en")
	if got := Locale(); got != "en" {
		t.Fatalf("env vs yaml = %q, want en", got)
	}
	// SetLocale vence env
	t.Setenv(EnvLocale, "pt-BR")
	SetLocale("en")
	if got := Locale(); got != "en" {
		t.Fatalf("SetLocale vs env = %q, want en", got)
	}

	// sem yaml declarado: OS intacta — cadeia byte-idêntica à de hoje
	SetBaseDir(t.TempDir())
	mu.Lock()
	explicit = false
	mu.Unlock()
	t.Setenv(EnvLocale, "")
	t.Setenv("LANG", "pt_BR.UTF-8")
	if got := Locale(); got != "pt-BR" {
		t.Fatalf("OS sem yaml = %q, want pt-BR (comportamento atual preservado)", got)
	}
}

// TestWorkspaceLocaleD3SilentEN — locale declarado sem catálogo → en
// silencioso (nunca erro); env inválida ocupa o slot (yaml nem é
// consultado).
func TestWorkspaceLocaleD3SilentEN(t *testing.T) {
	resetDefaultChain(t)
	Reload() // só embedados: de e xx-YY não têm catálogo

	ws := t.TempDir()
	writeYAML(t, ws, "golmet.yaml", productHead+"i18n:\n  locale: de\n")
	SetBaseDir(ws)
	if got := Locale(); got != "en" {
		t.Fatalf("de sem catálogo = %q, want en silencioso", got)
	}

	writeYAML(t, ws, "golmet.yaml", productHead+"i18n:\n  locale: xx-YY\n")
	Reload() // cache de workspace: o disco mudou
	if got := Locale(); got != "en" {
		t.Fatalf("xx-YY sem catálogo = %q, want en silencioso", got)
	}

	// env inválida + yaml es COM catálogo: env ocupa o slot, yaml invisível
	loc := t.TempDir()
	writeYAML(t, loc, "es.yaml", "test.es: hola\n")
	t.Setenv(EnvExtraLocalesDir, loc)
	Reload()
	writeYAML(t, ws, "golmet.yaml", productHead+"i18n:\n  locale: es\n")
	t.Setenv(EnvLocale, "xx")
	if got := Locale(); got != "en" {
		t.Fatalf("env inválida vs yaml = %q, want en (slot da env)", got)
	}
	t.Setenv(EnvLocale, "")
	if got := Locale(); got != "es" {
		t.Fatalf("yaml es com catálogo = %q, want es", got)
	}
}

// ---- cache da resolução (estrutura escolhida) ----

func TestWorkspaceCacheReloadAndSetBaseDir(t *testing.T) {
	snapshot(t)
	clearLocaleEnv(t)
	loc := t.TempDir()
	writeYAML(t, loc, "es.yaml", "test.es: hola\n")
	writeYAML(t, loc, "ja.yaml", "test.ja: ola-ja\n")
	t.Setenv(EnvExtraLocalesDir, loc)
	Reload()

	ws := t.TempDir()
	writeYAML(t, ws, "golmet.yaml", productHead+"i18n:\n  locale: es\n")
	SetBaseDir(ws)
	mu.Lock()
	explicit = false
	mu.Unlock()
	if got := Locale(); got != "es" {
		t.Fatalf("primeira resolução = %q, want es", got)
	}

	// disco mudou: o caminho quente serve o cache até Reload (run de CLI)
	writeYAML(t, ws, "golmet.yaml", productHead+"i18n:\n  locale: ja\n")
	if got := Locale(); got != "es" {
		t.Fatalf("cache = %q, want es stale por design", got)
	}
	Reload()
	if got := Locale(); got != "ja" {
		t.Fatalf("pós-Reload = %q, want ja (cache limpo)", got)
	}

	// SetBaseDir limpa o cache: nova base sem yaml → en
	SetBaseDir(t.TempDir())
	if got := Locale(); got != "en" {
		t.Fatalf("base sem yaml = %q, want en", got)
	}
	SetBaseDir(ws)
	if got := Locale(); got != "ja" {
		t.Fatalf("base restaurada = %q, want ja re-resolvido", got)
	}
}

func TestResolveWorkspaceI18nAlwaysFresh(t *testing.T) {
	ws := t.TempDir()
	writeYAML(t, ws, "golmet.yaml", productHead+"i18n:\n  locale: es\n")
	if w := ResolveWorkspaceI18n(ws); w.Locale != "es" {
		t.Fatalf("fresh 1 = %+v, want es", w)
	}
	writeYAML(t, ws, "golmet.yaml", productHead+"i18n:\n  locale: ja\n")
	if w := ResolveWorkspaceI18n(ws); w.Locale != "ja" {
		t.Fatalf("fresh 2 = %+v, want ja SEM Reload (contrato doctor/MCP)", w)
	}
}

// ---- D2 — artifact_locale ----

func TestArtifactLocale(t *testing.T) {
	resetDefaultChain(t)
	ws := t.TempDir()
	writeYAML(t, ws, "golmet.yaml", productHead+"i18n:\n  locale: es\n  artifact_locale: es\n")
	SetBaseDir(ws)
	if got := ArtifactLocale(); got != "es" {
		t.Fatalf("ArtifactLocale = %q, want es", got)
	}
	// independente de SetLocale: dimensão de artefato, não de interface
	SetLocale("en")
	if got := ArtifactLocale(); got != "es" {
		t.Fatalf("ArtifactLocale pós-SetLocale = %q, want es", got)
	}
	// ausente = vazio — R2 só semeia quando declarado (D2)
	SetBaseDir(t.TempDir())
	if got := ArtifactLocale(); got != "" {
		t.Fatalf("ArtifactLocale ausente = %q, want \"\"", got)
	}
}

// ---- smoke do slice (integração in-process) ----

// TestIntegrationWorkspaceSpanishRender — workspace de org (container form)
// com i18n.locale: es + catálogo es mínimo no dir externo: produto sem
// i18n herda es, Locale() resolve es e um comando (i18n status) renderiza
// o header em espanhol; key fora do es.yaml cai no EN embedado (fallback
// ativo → EN intacto).
func TestIntegrationWorkspaceSpanishRender(t *testing.T) {
	snapshot(t)
	clearLocaleEnv(t)
	loc := t.TempDir()
	writeYAML(t, loc, "es.yaml",
		"lint.workspace_missing: \"workspace %q no existe\"\n"+
			"i18n.status.human_header_embedded: \"i18n status - catalogos embebidos (es)\"\n")
	t.Setenv(EnvExtraLocalesDir, loc)
	Reload()

	root := t.TempDir()
	writeYAML(t, root, "golmet.yaml", containerHead+"i18n:\n  locale: es\n")
	prod := mkdir(t, filepath.Join(root, "Groom"))
	writeYAML(t, prod, "golmet.yaml", productHead)
	SetBaseDir(prod)
	mu.Lock()
	explicit = false
	mu.Unlock()

	if got := Locale(); got != "es" {
		t.Fatalf("Locale() = %q, want es (walk-up herda da org)", got)
	}
	if got := T("lint.workspace_missing", "/w"); got != `workspace "/w" no existe` {
		t.Fatalf("render es = %q, want tradução do es.yaml", got)
	}
	// comando: golmet i18n status → header em espanhol
	rep, err := RunStatus("", "")
	if err != nil {
		t.Fatalf("RunStatus: %v", err)
	}
	if h := rep.Human(); !strings.Contains(h, "catalogos embebidos (es)") {
		t.Fatalf("status não renderizou em es: %q", h)
	}
	// key fora do es.yaml → fallback EN (cadeia ativo → EN intacta)
	if got := T("lint.human_summary", 2, 1); got != "\n2 error(s), 1 warning(s) — lint finished\n" {
		t.Fatalf("fallback EN = %q", got)
	}
}
