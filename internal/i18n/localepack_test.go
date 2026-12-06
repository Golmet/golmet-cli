// Testes do pacote de locale + lint + scaffold com catálogos SINTÉTICOS:
// descoberta dos dois formatos (legacy flat + rich), checks do lint
// (cobertura, placeholders ICU-aware, parse ICU, no-leak com severidade
// consultiva para marcadores ambíguos, glossário, overrides órfãs,
// staleness via manifest), scaffold (arquivos, manifest com source_hash,
// recusa sem confirm, preservação do glossário) e o fim-a-fim
// scaffold → lint limpo.
//
// O EN de teste é o REAL embarcado + 5 keys app.* injetadas (MERGE, não
// substituição — as mensagens do próprio engine continuam resolvendo via
// catálogo). Os locales de fixture são espelhos COMPLETOS do EN efetivo
// (writeFullLegacyLocale) com overrides pontuais.
package i18n

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// writeTestFile grava um arquivo no dir de teste (UTF-8, LF).
func writeTestFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatalf("gravar %s: %v", name, err)
	}
}

// syntheticKeys — as keys sintéticas injetadas no EN real (domínio app.*).
var syntheticKeys = map[string]string{
	"app.greeting":      "hello %s",
	"app.count_simple":  "%d file(s) processed",
	"app.count_icu":     "{count, plural, one {{count} file processed} other {{count} files processed}}",
	"app.count_icu_arg": "{count, plural, one {one archive for %s} other {%d archives for %s}}",
	"app.empty":         "plain text without verbs",
}

// syntheticEN MERGEIA as keys sintéticas no EN real (estado restaurado no
// cleanup) — as mensagens do engine (i18n.*) continuam resolvendo. Injeta
// no catálogo EFETIVO (render) E na REFERÊNCIA (freeze §6: os fixtures
// espelham enCatalog(), que lê a referência pura).
func syntheticEN(t *testing.T) {
	t.Helper()
	snapshot(t)
	load()
	en := enCatalog()
	for k, v := range syntheticKeys {
		en[k] = v
	}
	reference[BaseLocale] = en
	cat := make(map[string]string, len(en))
	for k, v := range catalogs[BaseLocale] {
		cat[k] = v
	}
	for k, v := range syntheticKeys {
		cat[k] = v
	}
	catalogs[BaseLocale] = cat
}

// writeFullLegacyLocale escreve <locale>.yaml com TODAS as keys do EN
// efetivo (valores EN) + overrides pontuais — espelho completo, pronto
// para lintar limpo.
func writeFullLegacyLocale(t *testing.T, dir, locale string, overrides map[string]string) {
	t.Helper()
	en := enCatalog()
	cat := make(map[string]string, len(en)+len(overrides))
	for k, v := range en {
		cat[k] = v
	}
	for k, v := range overrides {
		cat[k] = v
	}
	body, err := yaml.Marshal(cat)
	if err != nil {
		t.Fatalf("marshal fixture %s: %v", locale, err)
	}
	writeTestFile(t, dir, locale+".yaml", string(body))
}

// ---- descoberta ----

func TestDiscoverLocalesLegacyAndRich(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	writeTestFile(t, dir, "es.yaml", "app.greeting: hola %s\n") // legacy flat
	writeTestFile(t, dir, "fr.yaml", "app.greeting: bonjour %s\n")
	writeTestFile(t, dir, "fr.manifest.json", `{"locale":"fr","format":"rich","source_hash":"abc"}`)
	writeTestFile(t, dir, "fr.glossary.yaml", "file: fichier\n")
	writeTestFile(t, dir, "overrides.yaml", "app.greeting: salut %s\n")
	writeTestFile(t, dir, "xx.yaml", "key: [sem fechar\n")    // nome válido, YAML quebrado
	writeTestFile(t, dir, "it.glossary.yaml", "file: file\n") // glossário sem catálogo

	packs, err := DiscoverLocales(dir)
	if err != nil {
		t.Fatalf("DiscoverLocales: %v", err)
	}
	byLoc := map[string]LocalePack{}
	for _, lp := range packs {
		byLoc[lp.Locale] = lp
	}
	if len(byLoc) != 4 { // es, fr, it (só-glossário), xx (parse err)
		t.Fatalf("locales = %v", keysOfPacks(packs))
	}
	if byLoc["es"].Format != FormatLegacy {
		t.Errorf("es format = %s, want legacy-flat", byLoc["es"].Format)
	}
	if byLoc["fr"].Format != FormatRich {
		t.Errorf("fr format = %s, want rich", byLoc["fr"].Format)
	}
	if byLoc["fr"].Manifest == nil || byLoc["fr"].Manifest.SourceHash != "abc" {
		t.Errorf("fr manifest não carregado: %+v", byLoc["fr"].Manifest)
	}
	if byLoc["fr"].Glossary["file"] != "fichier" {
		t.Errorf("fr glossary = %+v", byLoc["fr"].Glossary)
	}
	if byLoc["fr"].Overrides["app.greeting"] != "salut %s" {
		t.Errorf("overrides compartilhado não carregado: %+v", byLoc["fr"].Overrides)
	}
	if byLoc["xx"].Format != FormatLegacy || byLoc["xx"].ParseErr == nil {
		t.Errorf("xx deveria existir com ParseErr (reportado, não skipado)")
	}
	if byLoc["it"].CatalogPath != "" {
		t.Errorf("glossário sem catálogo não deveria virar catálogo: %+v", byLoc["it"])
	}
}

func keysOfPacks(packs []LocalePack) []string {
	out := make([]string, 0, len(packs))
	for _, lp := range packs {
		out = append(out, lp.Locale)
	}
	return out
}

// ---- hashes ----

func TestCanonicalCatalogHashStable(t *testing.T) {
	a := map[string]string{"b": "2", "a": "1"}
	b := map[string]string{"a": "1", "b": "2"}
	if CanonicalCatalogHash(a) != CanonicalCatalogHash(b) {
		t.Errorf("hash dependente da ordem do map")
	}
	c := map[string]string{"a": "1", "b": "3"}
	if CanonicalCatalogHash(a) == CanonicalCatalogHash(c) {
		t.Errorf("hash igual para catálogos diferentes")
	}
	if ValueHash("x") == ValueHash("y") {
		t.Errorf("value hash colidiu")
	}
}

// ---- lint ----

func lintDir(t *testing.T, dir string) *Report {
	t.Helper()
	rep, err := RunLint(LintOptions{Dir: dir})
	if err != nil {
		t.Fatalf("RunLint: %v", err)
	}
	return rep
}

// TestLintCleanCompleteMirror — locale não-latino (de: no-leak skipado)
// espelhando o EN efetivo inteiro: lint SEM erros, cobertura 1.0,
// staleness unknown (legacy).
func TestLintCleanCompleteMirror(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	writeFullLegacyLocale(t, dir, "de", nil)
	rep := lintDir(t, dir)
	if rep.Errors != 0 {
		t.Fatalf("lint limpo com erros: %+v\n%s", rep.Findings, rep.Human())
	}
	if len(rep.Locales) != 1 || rep.Locales[0].Coverage != 1 {
		t.Fatalf("cobertura = %+v, want 1.0", rep.Locales)
	}
	if rep.Locales[0].Staleness != "unknown" {
		t.Errorf("legacy staleness = %s, want unknown", rep.Locales[0].Staleness)
	}
}

func TestLintCoverageMissingAndExtra(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	wantEN := len(enCatalog())
	writeTestFile(t, dir, "es.yaml", "app.greeting: hola %s\napp.extra_key: sobra\n")
	rep := lintDir(t, dir)
	if rep.Errors == 0 {
		t.Fatalf("cobertura faltante deveria ser error")
	}
	st := rep.Locales[0]
	if len(st.Missing) != wantEN-1 || len(st.Extra) != 1 || st.Extra[0] != "app.extra_key" {
		t.Fatalf("missing/extra = %d / %v", len(st.Missing), st.Extra)
	}
	if st.Covered != 1 || st.Coverage != 1.0/float64(wantEN) {
		t.Errorf("covered/coverage = %d/%v", st.Covered, st.Coverage)
	}
	var foundMissing, foundExtra bool
	for _, f := range rep.Findings {
		if f.Check == "coverage" && f.Severity == SeverityError {
			foundMissing = true
		}
		if f.Check == "coverage" && f.Severity == SeverityWarning {
			foundExtra = true
		}
	}
	if !foundMissing || !foundExtra {
		t.Errorf("findings de cobertura incompletos: %+v", rep.Findings)
	}
}

func TestLintPlaceholderParityICUAware(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	// o key ICU do EN migrado vs o valor LEGADO do locale ("(s)"): o slot
	// da contagem bate (bloco ≈ %d) — NÃO pode dar falso positivo...
	writeFullLegacyLocale(t, dir, "it", map[string]string{
		"app.greeting":  "ciao %s",
		"app.count_icu": "%d file elaborati", // legacy ainda sem ICU
	})
	rep := lintDir(t, dir)
	for _, f := range rep.Findings {
		if f.Check == "placeholder" {
			t.Errorf("paridade ICU-aware quebrou: %s", f.Message)
		}
	}
	// ...mas um verbo ausente SIM quebra
	writeFullLegacyLocale(t, dir, "it", map[string]string{
		"app.greeting": "ciao", // perdeu o %s
	})
	rep = lintDir(t, dir)
	found := false
	for _, f := range rep.Findings {
		if f.Check == "placeholder" && f.Severity == SeverityError {
			found = true
		}
	}
	if !found {
		t.Errorf("placeholder quebrado sem finding: %+v", rep.Findings)
	}
}

func TestLintICUParse(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	writeFullLegacyLocale(t, dir, "es", map[string]string{
		"app.count_icu": "{count, plural, one {sem other}}",
	})
	rep := lintDir(t, dir)
	found := false
	for _, f := range rep.Findings {
		if f.Check == "icu" && f.Severity == SeverityError {
			found = true
		}
	}
	if !found {
		t.Errorf("ICU malformado sem finding: %+v", rep.Findings)
	}
}

func TestLintNoLeakSeveritySplit(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	// es com marcadores pt: "não" (inequívoco → error), "o"/"a" (ambíguos
	// → warning consultivo); as demais keys espelham o EN
	writeTestFile(t, dir, "es.yaml", "app.greeting: hola %s, não debes\n"+
		"app.count_simple: uno o dos %d\n"+
		"app.count_icu: \"{count, plural, one {un {count} x} other {muchos {count} x}}\"\n"+
		"app.count_icu_arg: \"{count, plural, one {una %s} other {%d %s}}\"\n"+
		"app.empty: a casa\n")
	rep := lintDir(t, dir)
	if rep.Locales[0].NoLeak == nil {
		t.Fatalf("no_leak vazio: %+v", rep.Locales[0])
	}
	if rep.Locales[0].NoLeak["não"] != 1 {
		t.Errorf("marcador não contabilizado: %+v", rep.Locales[0].NoLeak)
	}
	var errSev, warnSev bool
	for _, f := range rep.Findings {
		if f.Check != "no-leak" {
			continue
		}
		if f.Key == "não" && f.Severity == SeverityError {
			errSev = true
		}
		if (f.Key == "o" || f.Key == "a") && f.Severity == SeverityWarning {
			warnSev = true
		}
	}
	if !errSev || !warnSev {
		t.Errorf("severidade do no-leak errada: %+v", rep.Findings)
	}
}

func TestLintNoLeakSkipsDeAndJa(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	writeFullLegacyLocale(t, dir, "de", map[string]string{
		"app.greeting": "hallo, não und os",
	})
	writeFullLegacyLocale(t, dir, "ja", map[string]string{
		"app.greeting": "こんにちは、 não",
	})
	rep := lintDir(t, dir)
	for _, f := range rep.Findings {
		if f.Check == "no-leak" {
			t.Errorf("de/ja estão fora da checagem no-leak: %+v", f)
		}
	}
}

// TestNoLeakUnicodeBoundary — a borda do marcador é de LETRA unicode
// (\p{L}): palavras do próprio es/it com acento antes do trecho
// ("diseños", "vacíos") NÃO casam os marcadores os/as — o \b ASCII do RE2
// as tratava como não-palavra e produzia falso positivo (bug visto no
// smoke do pack: "diseños" casava "os").
func TestNoLeakUnicodeBoundary(t *testing.T) {
	reOs := noLeakRe("os")
	reAs := noLeakRe("as")
	if reOs.MatchString("diseños y componentes") {
		t.Errorf("'os' casou dentro de 'diseños' (borda ASCII de volta)")
	}
	if reOs.MatchString("los archivos están aquí") {
		t.Errorf("'os' casou dentro de 'archivos'/'están'")
	}
	if reAs.MatchString("vacíos aquí") {
		t.Errorf("'as' casou com acento adjacente")
	}
	if !reOs.MatchString("hola, os archivos") {
		t.Errorf("vazamento real de 'os' não casou")
	}
	if !reAs.MatchString("as casas") {
		t.Errorf("vazamento real de 'as' não casou")
	}
	if !reOs.MatchString("os.") || !reOs.MatchString("os,") {
		t.Errorf("borda por pontuação não casou")
	}

	// integração: catálogo es legítimo não produz finding "os"
	syntheticEN(t)
	dir := t.TempDir()
	writeFullLegacyLocale(t, dir, "es", map[string]string{
		"app.greeting": "diseños y vacíos %s",
		"app.empty":    "los archivos están aquí",
	})
	rep := lintDir(t, dir)
	if rep.Locales[0].NoLeak["os"] != 0 {
		t.Errorf("'os' contabilizado em catálogo es legítimo: %+v", rep.Locales[0].NoLeak)
	}
}

func TestLintGlossaryAndOverrides(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	writeFullLegacyLocale(t, dir, "es", nil)
	writeTestFile(t, dir, "es.glossary.yaml", "archivo: \"\"\n")
	writeTestFile(t, dir, "overrides.yaml", "app.chave.fantasma: sobra\n")
	rep := lintDir(t, dir)
	var glossaryErr, overridesErr bool
	for _, f := range rep.Findings {
		if f.Check == "glossary" && f.Severity == SeverityError {
			glossaryErr = true
		}
		if f.Check == "overrides" && f.Severity == SeverityError {
			overridesErr = true
		}
	}
	if !glossaryErr || !overridesErr {
		t.Errorf("glossário/overrides sem findings: %+v", rep.Findings)
	}
}

func TestLintStalenessViaManifest(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	writeFullLegacyLocale(t, dir, "de", nil)
	stale := Manifest{
		Locale:      "de",
		Format:      "rich",
		SourceHash:  "hash-do-passado",
		CoreVersion: "dev",
		KeyHashes: map[string]string{
			"app.greeting": ValueHash("hello %s (old)"), // EN mudou → stale
		},
	}
	data, _ := json.Marshal(stale)
	writeTestFile(t, dir, "de.manifest.json", string(data))
	rep := lintDir(t, dir)
	st := rep.Locales[0]
	if st.Staleness != "stale" {
		t.Fatalf("staleness = %s, want stale", st.Staleness)
	}
	if len(st.Stale) != 1 || st.Stale[0] != "app.greeting" {
		t.Fatalf("stale keys = %v, want [app.greeting]", st.Stale)
	}
	if rep.Errors != 0 {
		t.Errorf("staleness deve ser warning consultivo: %+v", rep.Findings)
	}
	var staleFinding bool
	for _, f := range rep.Findings {
		if f.Check == "staleness" && f.Severity == SeverityWarning {
			staleFinding = true
		}
	}
	if !staleFinding {
		t.Errorf("staleness sem finding: %+v", rep.Findings)
	}
	// manifest com o hash ATUAL → ok (sem findings de staleness)
	mf := Manifest{Locale: "de", Format: "rich",
		SourceHash: CanonicalCatalogHash(enCatalog()),
		KeyHashes:  map[string]string{"app.greeting": ValueHash("hello %s")},
	}
	data, _ = json.Marshal(mf)
	writeTestFile(t, dir, "de.manifest.json", string(data))
	rep = lintDir(t, dir)
	if rep.Locales[0].Staleness != "ok" {
		t.Errorf("staleness = %s, want ok", rep.Locales[0].Staleness)
	}
	for _, f := range rep.Findings {
		if f.Check == "staleness" || f.Check == "manifest" {
			t.Errorf("manifest conforme com finding: %+v", f)
		}
	}
}

func TestLintManifestLocaleMismatch(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	writeFullLegacyLocale(t, dir, "es", nil)
	writeTestFile(t, dir, "es.manifest.json", `{"locale":"pt-br","format":"rich","source_hash":"x"}`)
	rep := lintDir(t, dir)
	found := false
	for _, f := range rep.Findings {
		if f.Check == "manifest" && f.Severity == SeverityError {
			found = true
		}
	}
	if !found {
		t.Errorf("manifest divergente sem finding: %+v", rep.Findings)
	}
}

func TestLintLocaleFilterAndHuman(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	writeTestFile(t, dir, "es.yaml", "app.greeting: hola\n")
	writeTestFile(t, dir, "it.yaml", "app.greeting: ciao\n")
	rep, err := RunLint(LintOptions{Dir: dir, Locale: "it"})
	if err != nil {
		t.Fatalf("RunLint: %v", err)
	}
	if len(rep.Locales) != 1 || rep.Locales[0].Locale != "it" {
		t.Fatalf("filtro --locale falhou: %+v", rep.Locales)
	}
	human := rep.Human()
	if !strings.Contains(human, "it") || strings.Contains(human, "es (") {
		t.Errorf("human deveria conter só o locale filtrado:\n%s", human)
	}
	if !strings.Contains(human, "i18n lint") {
		t.Errorf("human sem o cabeçalho:\n%s", human)
	}
}

// ---- scaffold ----

func TestScaffoldRichPackage(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	rep, err := Scaffold(ScaffoldOptions{Dir: dir, Locale: "fr", CoreVersion: "test-1"})
	if err != nil {
		t.Fatalf("Scaffold: %v", err)
	}
	if rep.Locale != "fr" || rep.Keys != len(enCatalog()) {
		t.Fatalf("report = %+v (want keys = %d)", rep, len(enCatalog()))
	}
	for _, name := range []string{"fr.yaml", "fr.manifest.json", "fr.glossary.yaml", "overrides.yaml"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("arquivo ausente: %s", name)
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "fr.manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var mf Manifest
	if err := json.Unmarshal(data, &mf); err != nil {
		t.Fatalf("manifest inválido: %v", err)
	}
	if mf.SourceHash == "" || mf.SourceHash != CanonicalCatalogHash(enCatalog()) {
		t.Errorf("source_hash = %q", mf.SourceHash)
	}
	if mf.Reviewed || mf.Coverage != 1 || mf.Locale != "fr" || mf.CoreVersion != "test-1" {
		t.Errorf("manifest = %+v", mf)
	}
	if len(mf.KeyHashes) != len(enCatalog()) || mf.KeyHashes["app.greeting"] != ValueHash("hello %s") {
		t.Errorf("key_hashes incompletos (%d)", len(mf.KeyHashes))
	}
	// seed = texto EN (o catálogo tem TODAS as keys com o valor EN)
	cat, perr := readCatalogFile(filepath.Join(dir, "fr.yaml"))
	if perr != nil {
		t.Fatalf("catálogo seed ilegível: %v", perr)
	}
	for k, want := range enCatalog() {
		if cat[k] != want {
			t.Errorf("seed de %s = %q, want %q", k, cat[k], want)
		}
	}
	// UTF-8 sem BOM, LF
	raw, _ := os.ReadFile(filepath.Join(dir, "fr.yaml"))
	if strings.HasPrefix(string(raw), "\xef\xbb\xbf") {
		t.Errorf("catálogo com BOM")
	}
	if strings.Contains(string(raw), "\r\n") {
		t.Errorf("catálogo com CRLF — contrato é LF")
	}
}

func TestScaffoldRefusesOverwriteWithoutConfirm(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	if _, err := Scaffold(ScaffoldOptions{Dir: dir, Locale: "fr"}); err != nil {
		t.Fatalf("primeiro scaffold: %v", err)
	}
	// traduzo o glossário e o catálogo para testar a preservação
	writeTestFile(t, dir, "fr.glossary.yaml", "file: fichier\n")
	writeTestFile(t, dir, "fr.yaml", "app.greeting: TRADUZIDO\n")

	if _, err := Scaffold(ScaffoldOptions{Dir: dir, Locale: "fr"}); err == nil {
		t.Fatalf("scaffold repetido sem confirm deveria recusar")
	}
	// com confirm: catálogo volta ao seed, glossário PRESERVADO
	rep, err := Scaffold(ScaffoldOptions{Dir: dir, Locale: "fr", Force: true})
	if err != nil {
		t.Fatalf("scaffold com confirm: %v", err)
	}
	if len(rep.Skipped) == 0 {
		t.Errorf("glossário deveria entrar em skipped: %+v", rep)
	}
	gl, _ := readCatalogFile(filepath.Join(dir, "fr.glossary.yaml"))
	if gl["file"] != "fichier" {
		t.Errorf("glossário humano sobrescrito: %+v", gl)
	}
	cat, _ := readCatalogFile(filepath.Join(dir, "fr.yaml"))
	if cat["app.greeting"] != "hello %s" {
		t.Errorf("catálogo não voltou ao seed: %q", cat["app.greeting"])
	}
}

func TestScaffoldRefusesEmbeddedLocales(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	for _, loc := range []string{"en", "pt-BR", "pt_br", "es"} {
		wantRefuse := loc == "en" || loc == "pt-BR" || loc == "pt_br"
		_, err := Scaffold(ScaffoldOptions{Dir: dir, Locale: loc})
		if wantRefuse && err == nil {
			t.Errorf("scaffold de %s deveria recusar (embarcado)", loc)
		}
		if !wantRefuse && err != nil {
			t.Errorf("scaffold de %s deveria FUNCIONAR (locale comum): %v", loc, err)
		}
	}
}

// ---- fim-a-fim: scaffold → lint limpo ----

func TestScaffoldThenLintClean(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	if _, err := Scaffold(ScaffoldOptions{Dir: dir, Locale: "de"}); err != nil {
		t.Fatalf("Scaffold: %v", err)
	}
	rep := lintDir(t, dir)
	if rep.Errors != 0 {
		t.Fatalf("scaffold fresco deveria lintar sem ERROS (warnings consultivos ok): %+v", rep.Findings)
	}
	st := rep.Locales[0]
	if st.Format != FormatRich || st.Staleness != "ok" || st.Coverage != 1 {
		t.Errorf("stat = %+v", st)
	}
}
