// Testes do i18n: cadeia de resolução de locale (env/OS/explicit/unknown),
// aliases, fallback de key ausente (marcador + TDefault), cadeia ativo → EN
// (catálogo de teste injetado), substituição de placeholders sobre valores
// reais e paridade de keys pt-BR vs en (report-only).
package i18n

import (
	"testing"
)

// snapshot guarda locale/catálogos e restaura no cleanup — os testes mexem
// em estado de pacote (explicit/current/catalogs); sem isso a ordem de
// testes vazaria estado. Garante load() ANTES de capturar (senão o cleanup
// restauraria o map nil pré-parse sobre os catálogos reais).
func snapshot(t *testing.T) {
	t.Helper()
	load()
	mu.RLock()
	saveExplicit, saveCurrent := explicit, current
	mu.RUnlock()
	saveCatalogs := catalogs
	t.Cleanup(func() {
		catalogs = saveCatalogs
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

// TestCatalogParityReport — pt-BR sem keys ausentes relativas a en.
// REPORT-ONLY por design: registra as diferenças no log, não falha (a
// paridade dura é gate de fase posterior, G3/G4).
func TestCatalogParityReport(t *testing.T) {
	load()
	missing, extra := 0, 0
	for key := range catalogs["en"] {
		if _, ok := catalogs["pt-BR"][key]; !ok {
			missing++
			t.Logf("key ausente em pt-BR: %s", key)
		}
	}
	for key := range catalogs["pt-BR"] {
		if _, ok := catalogs["en"][key]; !ok {
			extra++
			t.Logf("key extra em pt-BR (sem base en): %s", key)
		}
	}
	t.Logf("paridade de catálogos: en=%d keys, pt-BR=%d keys, ausentes em pt-BR=%d, extras=%d",
		len(catalogs["en"]), len(catalogs["pt-BR"]), missing, extra)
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
