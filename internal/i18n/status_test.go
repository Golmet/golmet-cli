// Testes do status/diff: linhas embarcadas primeiro (en, pt-BR), pacotes
// do dir depois; diff com missing/stale/orphan vs o EN efetivo; locale
// desconhecido → erro (o CLI mapeia para exit 2).
package i18n

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestStatusEmbeddedFirstAndDir(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	writeTestFile(t, dir, "es.yaml", "app.greeting: hola %s\n")
	rep, err := RunStatus(dir, "")
	if err != nil {
		t.Fatalf("RunStatus: %v", err)
	}
	if len(rep.Locales) != 3 {
		t.Fatalf("locales = %d, want 3 (en, pt-BR, es): %+v", len(rep.Locales), rep.Locales)
	}
	if rep.Locales[0].Locale != "en" || rep.Locales[0].Format != FormatEmbedded {
		t.Errorf("primeira linha = %+v, want en embedded", rep.Locales[0])
	}
	if rep.Locales[1].Locale != "pt-BR" {
		t.Errorf("segunda linha = %s, want pt-BR", rep.Locales[1].Locale)
	}
	if rep.Locales[2].Locale != "es" || rep.Locales[2].Coverage != 1.0/float64(len(enCatalog())) {
		t.Errorf("es = %+v", rep.Locales[2])
	}
	// human menciona os três
	h := rep.Human()
	if !strings.Contains(h, "en (embedded)") || !strings.Contains(h, "es (legacy-flat)") {
		t.Errorf("human incompleto:\n%s", h)
	}
}

func TestStatusSingleLocaleAndUnknown(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	writeTestFile(t, dir, "es.yaml", "app.greeting: hola %s\n")
	rep, err := RunStatus(dir, "es")
	if err != nil {
		t.Fatalf("RunStatus: %v", err)
	}
	if len(rep.Locales) != 1 || rep.Locales[0].Locale != "es" {
		t.Fatalf("filtro falhou: %+v", rep.Locales)
	}
	if _, err := RunStatus(dir, "fr"); err == nil {
		t.Errorf("locale desconhecido deveria falhar")
	}
}

func TestDiffMissingStaleOrphan(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	wantEN := len(enCatalog())
	writeTestFile(t, dir, "es.yaml", "app.greeting: hola %s\napp.orphan_key: sobra\n")
	rep, err := RunDiff(dir, "es")
	if err != nil {
		t.Fatalf("RunDiff: %v", err)
	}
	if rep.Locale != "es" || rep.Format != FormatLegacy {
		t.Fatalf("cabeçalho = %+v", rep)
	}
	// missing = EN keys fora do locale (orphan_key não é do EN)
	if len(rep.Missing) != wantEN-1 || len(rep.Orphan) != 1 || rep.Orphan[0] != "app.orphan_key" {
		t.Fatalf("missing/orphan = %d / %v", len(rep.Missing), rep.Orphan)
	}
	if rep.Staleness != "unknown" {
		t.Errorf("staleness = %s, want unknown (legacy)", rep.Staleness)
	}
	h := rep.Human()
	if !strings.Contains(h, "es") {
		t.Errorf("human sem o locale:\n%s", h)
	}
}

func TestDiffRichStaleKeys(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	writeTestFile(t, dir, "fr.yaml", "app.greeting: bonjour %s\napp.count_simple: x\napp.count_icu: x\napp.count_icu_arg: x\napp.empty: x\n")
	mf := Manifest{Locale: "fr", Format: "rich",
		SourceHash: "do-passado",
		KeyHashes:  map[string]string{"app.greeting": ValueHash("hello %s (velho)")}}
	data, _ := json.Marshal(mf)
	writeTestFile(t, dir, "fr.manifest.json", string(data))
	rep, err := RunDiff(dir, "fr")
	if err != nil {
		t.Fatalf("RunDiff: %v", err)
	}
	if rep.Staleness != "stale" || len(rep.Stale) != 1 || rep.Stale[0] != "app.greeting" {
		t.Fatalf("stale = %s / %v", rep.Staleness, rep.Stale)
	}
}

func TestDiffEmbeddedLocaleWithoutDir(t *testing.T) {
	// o dir de locales extras (env) conta como fonte: o cenário "sem dir"
	// exige a env limpa E o reload dos catálogos (a carga é cacheada em
	// sync.Once — sem reload, o env do processo da suíte vazaria aqui).
	t.Setenv(EnvExtraLocalesDir, "")
	t.Setenv(EnvLocalesDir, "")
	Reload()
	defer func() {
		os.Unsetenv(EnvExtraLocalesDir)
		os.Unsetenv(EnvLocalesDir)
		Reload()
	}()
	syntheticEN(t)
	rep, err := RunDiff("", "en")
	if err != nil {
		t.Fatalf("RunDiff(en) sem dir: %v", err)
	}
	if rep.Locale != "en" || len(rep.Missing) != 0 || len(rep.Orphan) != 0 {
		t.Fatalf("en contra si mesmo deveria ser vazio: %+v", rep)
	}
	// locale só-de-dir sem dir → erro claro
	if _, err := RunDiff("", "es"); err == nil {
		t.Errorf("diff de locale externo sem dir deveria falhar")
	}
}
