// Testes do i18n: cadeia de resolução de locale (env/OS/explicit/unknown),
// aliases, fallback de key ausente (marcador + TDefault), cadeia ativo → EN
// (catálogo de teste injetado), substituição de placeholders sobre valores
// reais, paridade DURA de keys (en == pt-BR; pack es/de/ja quando o dir
// existe via env — skip com graça sem pack) e locales extras de diretório
// externo (env/alias/ausente, override sobre embedados, skip de arquivo
// inválido, não-recursivo, .yml ignorado, Reload).
package i18n

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// snapshot guarda locale/catálogos/estado de workspace e restaura no
// cleanup — os testes mexem em estado de pacote (explicit/current/catalogs/
// wsBase/wsCache); sem isso a ordem de testes vazaria estado. Garante
// load() ANTES de capturar (senão o cleanup restauraria o map nil pré-parse
// sobre os catálogos reais).
func snapshot(t *testing.T) {
	t.Helper()
	load()
	mu.RLock()
	saveExplicit, saveCurrent := explicit, current
	mu.RUnlock()
	saveCatalogs := catalogs
	saveReference := reference
	wsMu.Lock()
	saveBase, saveBaseSet := wsBase, wsBaseSet
	saveDefault, saveDefaultSet := wsDefault, wsDefaultSet
	saveCache := wsCache
	wsMu.Unlock()
	t.Cleanup(func() {
		catalogs = saveCatalogs
		reference = saveReference
		wsMu.Lock()
		wsBase, wsBaseSet = saveBase, saveBaseSet
		wsDefault, wsDefaultSet = saveDefault, saveDefaultSet
		wsCache = saveCache
		wsMu.Unlock()
		mu.Lock()
		explicit, current = saveExplicit, saveCurrent
		mu.Unlock()
	})
}

// clearLocaleEnv limpa as fontes de resolução (t.Setenv restaura no cleanup).
func clearLocaleEnv(t *testing.T) {
	t.Helper()
	t.Setenv(EnvLocale, "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LANG", "")
}

// ---- cadeia de resolução ----

func TestLocaleResolutionChain(t *testing.T) {
	snapshot(t)
	clearLocaleEnv(t)
	// base neutra: o walk-up de workspace (golmet.yaml) não deve depender
	// dos ancestrais do CWD de teste — determinismo em qualquer máquina.
	SetBaseDir(t.TempDir())
	mu.Lock()
	explicit = false
	mu.Unlock()

	// default: sem env/OS → en
	if got := Locale(); got != "en" {
		t.Fatalf("default = %q, want en", got)
	}

	// env vence o default
	t.Setenv(EnvLocale, "pt-BR")
	if got := Locale(); got != "pt-BR" {
		t.Fatalf("env = %q, want pt-BR", got)
	}

	// env com valor desconhecido → en
	t.Setenv(EnvLocale, "fr-FR")
	if got := Locale(); got != "en" {
		t.Fatalf("env desconhecida = %q, want en", got)
	}

	// OS: LANG com prefixo de 2 letras (env ausente)
	t.Setenv(EnvLocale, "")
	t.Setenv("LANG", "pt_BR.UTF-8")
	if got := Locale(); got != "pt-BR" {
		t.Fatalf("LANG = %q, want pt-BR", got)
	}

	// LC_ALL tem precedência sobre LANG
	t.Setenv("LC_ALL", "pt_BR.UTF-8")
	t.Setenv("LANG", "en_US.UTF-8")
	if got := Locale(); got != "pt-BR" {
		t.Fatalf("LC_ALL = %q, want pt-BR", got)
	}

	// SetLocale explícito vence env/OS; aliases normalizam
	t.Setenv(EnvLocale, "pt-BR")
	SetLocale("pt_BR")
	if got := Locale(); got != "pt-BR" {
		t.Fatalf("alias pt_BR = %q, want pt-BR", got)
	}
	SetLocale("pt")
	if got := Locale(); got != "pt-BR" {
		t.Fatalf("alias pt = %q, want pt-BR", got)
	}
	SetLocale("fr")
	if got := Locale(); got != "en" {
		t.Fatalf("desconhecido = %q, want en", got)
	}
	SetLocale("en")
	if got := Locale(); got != "en" {
		t.Fatalf("en explícito = %q, want en", got)
	}
}

// ---- catálogos embedados ----

func TestEmbeddedCatalogsParse(t *testing.T) {
	load()
	if len(catalogs["en"]) == 0 {
		t.Fatalf("catálogo en vazio — embed/parse falhou")
	}
	if len(catalogs["pt-BR"]) == 0 {
		t.Fatalf("catálogo pt-BR vazio — embed/parse falhou")
	}
}

// TestCatalogParityHard — paridade DURA de keys (gate G3/G4 fechado):
// en == pt-BR (embarcados, sempre; falta/extra = falha). Quando um dir de
// locales externos está discoverable via env (GOLMET_EXTRA_LOCALES_DIR /
// GOLMET_LOCALES_DIR — a máquina do operador com o pack instalado), os
// locales de pack presentes entre es/de/ja também têm que bater com o EN;
// sem env/dir (CI sem pack) o bloco de pack é SKIPADO com graça.
func TestCatalogParityHard(t *testing.T) {
	// o dir de pack é capturado ANTES do clear (a fase embarcada limpa as
	// mesmas envs via t.Setenv)
	dir := ""
	for _, k := range []string{EnvExtraLocalesDir, EnvLocalesDir} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			dir = v
			break
		}
	}

	// en vs pt-BR sobre os catálogos EMBARCADOS (sem env de dir externo)
	snapshot(t)
	clearLocaleEnv(t)
	clearExtraEnv(t)
	Reload()
	assertSameKeySet(t, "en", "pt-BR")

	// pack dir discoverable via env → locales de pack == EN (hard)
	if dir == "" {
		t.Skip("sem dir de locales externos (env ausente) — paridade de pack es/de/ja é gate local, CI não tem pack")
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		t.Skipf("dir de locales externos inexistente (%s) — skip com graça", dir)
	}
	t.Setenv(EnvExtraLocalesDir, dir)
	t.Setenv(EnvLocalesDir, "")
	Reload()
	for _, loc := range []string{"es", "de", "ja"} {
		if _, ok := catalogs[loc]; !ok {
			continue // locale ausente do dir: não é falha
		}
		assertSameKeySet(t, "en", loc)
	}
}

// assertSameKeySet falha se a e b divergirem em key sets (ambas direções).
func assertSameKeySet(t *testing.T, a, b string) {
	t.Helper()
	var missingInB, extraInB []string
	for key := range catalogs[a] {
		if _, ok := catalogs[b][key]; !ok {
			missingInB = append(missingInB, key)
		}
	}
	for key := range catalogs[b] {
		if _, ok := catalogs[a][key]; !ok {
			extraInB = append(extraInB, key)
		}
	}
	if len(missingInB) > 0 {
		t.Errorf("paridade dura %s → %s quebrada: %d key(s) ausentes em %s: %v",
			a, b, len(missingInB), b, missingInB)
	}
	if len(extraInB) > 0 {
		t.Errorf("paridade dura %s → %s quebrada: %d key(s) extras em %s (sem base %s): %v",
			a, b, len(extraInB), b, a, extraInB)
	}
}

// ---- fallback ----

func TestFallbackMarkerAndTDefault(t *testing.T) {
	snapshot(t)
	load()
	if got := T("lint.definitely.not.a.key"); got != "??lint.definitely.not.a.key??" {
		t.Fatalf("T = %q, want marcador ??<key>??", got)
	}
	if got := TDefault("lint.definitely.not.a.key", "fallback %s", "x"); got != "fallback x" {
		t.Fatalf("TDefault com args = %q, want fallback formatado", got)
	}
	if got := TDefault("lint.definitely.not.a.key", "fallback"); got != "fallback" {
		t.Fatalf("TDefault sem args = %q, want fallback cru", got)
	}
}

// TestFallbackChainActiveToEnglish — key ausente no locale ativo cai no
// valor EN (catálogo de teste injetado; estado restaurado no cleanup).
func TestFallbackChainActiveToEnglish(t *testing.T) {
	snapshot(t)
	load()
	catalogs = map[string]map[string]string{
		"en":    {"test.only_en": "english %s"},
		"pt-BR": {"test.only_pt": "português"},
	}
	mu.Lock()
	explicit, current = true, "pt-BR"
	mu.Unlock()

	if got := T("test.only_pt"); got != "português" {
		t.Fatalf("locale ativo = %q, want 'português'", got)
	}
	if got := T("test.only_en", "x"); got != "english x" {
		t.Fatalf("fallback EN = %q, want 'english x'", got)
	}
	if got := T("test.absent"); got != "??test.absent??" {
		t.Fatalf("marcador = %q", got)
	}
}

// ---- placeholders ----

func TestPlaceholderSubstitution(t *testing.T) {
	snapshot(t)
	load()

	SetLocale("en")
	if got := T("lint.workspace_missing", "/tmp/ws"); got != `workspace "/tmp/ws" does not exist` {
		t.Fatalf("en = %q", got)
	}
	if got := T("lint.human_summary", 2, 1); got != "\n2 error(s), 1 warning(s) — lint finished\n" {
		t.Fatalf("summary en = %q", got)
	}

	SetLocale("pt-BR")
	if got := T("lint.workspace_missing", "dir"); got != `workspace "dir" não existe` {
		t.Fatalf("pt = %q", got)
	}
	if got := T("lint.human_summary", 2, 1); got != "\n2 error(s), 1 warning(s) — lint concluído\n" {
		t.Fatalf("summary pt = %q", got)
	}

	// valor sem args volta cru mesmo contendo '%' literal
	SetLocale("en")
	want := catalogs["en"]["lint.l5_kebab_fix"]
	if got := T("lint.l5_kebab_fix"); got != want {
		t.Fatalf("valor cru = %q, want %q", got, want)
	}
}

// ---- locales extras (diretório externo) ----

// clearExtraEnv limpa as envs do diretório externo (t.Setenv restaura no
// cleanup).
func clearExtraEnv(t *testing.T) {
	t.Helper()
	t.Setenv(EnvExtraLocalesDir, "")
	t.Setenv(EnvLocalesDir, "")
}

// writeLocale grava um arquivo YAML num diretório de locales de teste.
func writeLocale(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatalf("gravar %s: %v", name, err)
	}
}

// onlyEmbedded falha se houver locale além dos embedados (en, pt-BR).
func onlyEmbedded(t *testing.T) {
	t.Helper()
	if len(catalogs) != len(baseFiles) {
		t.Fatalf("catálogos = %v, want só os embedados (en, pt-BR)", keysOf(catalogs))
	}
}

func keysOf(m map[string]map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// TestExtraLocalesLoadFallbackAndSkip — es.yaml carrega como locale `es`
// (2 keys), key ausente cai no EN embedado, desconhecida → marcador;
// broken.yaml (YAML inválido) é skipado sem quebrar os demais; subdiretório
// não é escaneado (não-recursivo) e .yml é ignorado (só *.yaml).
func TestExtraLocalesLoadFallbackAndSkip(t *testing.T) {
	snapshot(t)
	clearLocaleEnv(t)
	clearExtraEnv(t)

	dir := t.TempDir()
	writeLocale(t, dir, "es.yaml", "test.hola: hola\ntest.chau: chau %s\n")
	writeLocale(t, dir, "broken.yaml", "key: [sem fechar\n")
	writeLocale(t, dir, "fr.yml", "test.fr: non\n") // extensão errada
	if err := os.MkdirAll(filepath.Join(dir, "nested"), 0o755); err != nil {
		t.Fatalf("mkdir nested: %v", err)
	}
	writeLocale(t, filepath.Join(dir, "nested"), "xx.yaml", "test.xx: nope\n")

	t.Setenv(EnvExtraLocalesDir, dir)
	Reload()

	SetLocale("es")
	if got := T("test.hola"); got != "hola" {
		t.Fatalf("es = %q, want hola", got)
	}
	if got := T("test.chau", "mundo"); got != "chau mundo" {
		t.Fatalf("es com args = %q, want 'chau mundo'", got)
	}
	// key ausente no es → fallback EN embedado
	if got := T("lint.workspace_missing", "/w"); got != `workspace "/w" does not exist` {
		t.Fatalf("fallback EN = %q", got)
	}
	// key inexistente em todo lugar → marcador
	if got := T("test.inexistente"); got != "??test.inexistente??" {
		t.Fatalf("marcador = %q", got)
	}
	// broken.yaml skipado: locale não existe, demais intactos
	if _, ok := catalogs["broken"]; ok {
		t.Fatalf("YAML inválido virou locale — devia ser skipado")
	}
	if _, ok := catalogs["xx"]; ok {
		t.Fatalf("subdiretório escaneado — carga é não-recursiva")
	}
	if _, ok := catalogs["fr"]; ok {
		t.Fatalf(".yml carregado — só *.yaml")
	}
}

// TestExtraLocalesOverrideEmbedded — pt-BR.yaml externo override o valor
// embedado da key; demais keys continuam embedadas. en.yaml também merge
// (override da base EN — por design).
func TestExtraLocalesOverrideEmbedded(t *testing.T) {
	snapshot(t)
	clearLocaleEnv(t)
	clearExtraEnv(t)

	dir := t.TempDir()
	writeLocale(t, dir, "pt-BR.yaml", `lint.workspace_missing: override pt %s`+"\n")
	writeLocale(t, dir, "en.yaml", `lint.workspace_missing: override en %s`+"\n")

	t.Setenv(EnvExtraLocalesDir, dir)
	Reload()

	SetLocale("pt-BR")
	if got := T("lint.workspace_missing", "x"); got != "override pt x" {
		t.Fatalf("override pt = %q, want 'override pt x'", got)
	}
	// key não-overridada continua embedada
	if got := T("lint.human_summary", 2, 1); got != "\n2 error(s), 1 warning(s) — lint concluído\n" {
		t.Fatalf("pt embedado = %q", got)
	}
	SetLocale("en")
	if got := T("lint.workspace_missing", "x"); got != "override en x" {
		t.Fatalf("override en = %q, want 'override en x'", got)
	}
}

// TestExtraLocalesNoopWithoutEnv — sem env ou com dir inexistente → no-op
// (só locales embedados, sem erro).
func TestExtraLocalesNoopWithoutEnv(t *testing.T) {
	snapshot(t)
	clearLocaleEnv(t)
	clearExtraEnv(t)
	Reload()
	onlyEmbedded(t)

	// dir inexistente → também no-op
	t.Setenv(EnvExtraLocalesDir, filepath.Join(t.TempDir(), "nao-existe"))
	Reload()
	onlyEmbedded(t)
}

// TestExtraLocalesDirPrecedence — GOLMET_EXTRA_LOCALES_DIR vence o alias
// GOLMET_LOCALES_DIR quando ambas definidas.
func TestExtraLocalesDirPrecedence(t *testing.T) {
	snapshot(t)
	clearLocaleEnv(t)
	clearExtraEnv(t)

	dir1, dir2 := t.TempDir(), t.TempDir()
	writeLocale(t, dir1, "es.yaml", "test.es: uno\n")
	writeLocale(t, dir2, "ja.yaml", "test.ja: ichi\n")

	t.Setenv(EnvExtraLocalesDir, dir1)
	t.Setenv(EnvLocalesDir, dir2)
	Reload()

	if _, ok := catalogs["es"]; !ok {
		t.Fatalf("locale do GOLMET_EXTRA_LOCALES_DIR não carregado")
	}
	if _, ok := catalogs["ja"]; ok {
		t.Fatalf("alias GOLMET_LOCALES_DIR venceu — devia perder")
	}
}

// TestLocaleResolutionChain acima depende disto: com catálogos embedados
// restaurados, unknown → en continua válido mesmo após Reload nos testes
// de extras (garantia explícita).
func TestNormalizeUnknownAfterReload(t *testing.T) {
	snapshot(t)
	clearLocaleEnv(t)
	clearExtraEnv(t)
	Reload()
	SetLocale("fr")
	if got := Locale(); got != "en" {
		t.Fatalf("desconhecido após Reload = %q, want en", got)
	}
}
