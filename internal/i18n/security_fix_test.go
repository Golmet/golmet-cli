// Testes de REGRESSÃO das correções da wave de review/audit (PR #33):
//  1. verbSignature não trava com '{' não fechado (lint/status/diff/doctor
//     e as tools MCP gm_i18n_* penduravam para sempre);
//  2. ExternalLocaleName valida o código (choke point de traversal/injection
//     — `../evil`, `a/b`, `..`, `pt-BR!` recusados; fr/pt-PT/zh-Hans ok);
//  6. a REFERÊNCIA dos checks é o EN embedado PURO (freeze §6 — um en.yaml
//     hostil de pack altera o render, nunca a paridade/seed);
//  7. ReplaceAllLiteralString — count com `$` não vira group ref;
//
// 8a. render sem escapes ANSI/C0 (com \n preservado);
// 8b. no-leak fecha o evade NFD/zero-width;
// 9. hashEqual (guard de length + compare constante).
package i18n

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// assertCompletes roda fn com guard de tempo — o fracasso da correção é
// HANG (o teste falha em segundos com a causa, não no timeout da suíte).
func assertCompletes(t *testing.T, name string, fn func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatalf("%s TRAVOU — loop infinito com '{' não fechado (verbSignature)", name)
	}
}

// ---- §1 — verbSignature: '{' não fechado termina ----

func TestVerbSignatureUnterminatedBraceTerminates(t *testing.T) {
	// unidade: a assinatura termina e ignora o '{' solto
	assertCompletes(t, "verbSignature", func() {
		if got := verbSignature("texto { solto %s"); len(got) != 1 || got[0] != "s" {
			t.Errorf("verbSignature = %v, want [s]", got)
		}
		if got := verbSignature("{oops"); len(got) != 0 {
			t.Errorf("verbSignature({oops}) = %v, want []", got)
		}
	})
	// verbsMatch com hostil dos dois lados — termina e compara
	assertCompletes(t, "verbsMatch", func() {
		if !verbsMatch("a { b", "x { y") {
			t.Errorf("valores igualmente hostis deveriam casar (assinaturas vazias)")
		}
		if verbsMatch("ok %s", "quebrado {") {
			t.Errorf("assinaturas divergentes não deveriam casar")
		}
	})
}

func TestLintAndStatusTerminateOnUnterminatedBrace(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	// catálogo sintético com '{' não fechado (repro do audit: i18n
	// status/lint/diff + doctor + MCP gm_i18n_* penduravam para sempre)
	writeTestFile(t, dir, "es.yaml",
		"app.greeting: branco { solto %s\n"+
			"app.empty: \"outra {sem fecho\"\n")
	assertCompletes(t, "RunLint", func() {
		rep, err := RunLint(LintOptions{Dir: dir})
		if err != nil {
			t.Errorf("RunLint: %v", err)
			return
		}
		if len(rep.Locales) != 1 {
			t.Errorf("RunLint locales = %d, want 1 (o valor hostil não derruba o lint)", len(rep.Locales))
		}
	})
	assertCompletes(t, "RunStatus", func() {
		if _, err := RunStatus(dir, ""); err != nil {
			t.Errorf("RunStatus: %v", err)
		}
	})
	assertCompletes(t, "RunDiff", func() {
		if _, err := RunDiff(dir, "es"); err != nil {
			t.Errorf("RunDiff: %v", err)
		}
	})
}

// ---- §2 — ExternalLocaleName: choke point de traversal/injection ----

func TestExternalLocaleNameValidation(t *testing.T) {
	valid := map[string]string{
		"fr": "fr", "ES": "es", " es ": "es", "pt_br": "pt-BR", "pt-BR": "pt-BR",
		"pt-PT": "pt-pt", "zh-Hans": "zh-hans", "es-419": "es-419",
	}
	for in, want := range valid {
		got, err := ExternalLocaleName(in)
		if err != nil {
			t.Errorf("ExternalLocaleName(%q) erro inesperado: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("ExternalLocaleName(%q) = %q, want %q", in, got, want)
		}
	}
	hostile := []string{
		"", "../evil", "..", ".", "a/b", `a\b`, "pt-BR!", "x", "toolongname",
		"-es", "es-", "es--", "es/../../pwn", "en yaml", "en\x1b]0;x\x07",
	}
	for _, in := range hostile {
		if got, err := ExternalLocaleName(in); err == nil {
			t.Errorf("ExternalLocaleName(%q) aceitou (%q) — choke point vazado", in, got)
		}
	}
}

func TestScaffoldRefusesTraversalAndInjection(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	parent := filepath.Dir(dir)
	for _, bad := range []string{"../evil", `..\evil`, "a/b", `a\b`, "..", "pt-BR!", ""} {
		rep, err := Scaffold(ScaffoldOptions{Dir: dir, Locale: bad})
		if err == nil {
			t.Fatalf("scaffold de %q deveria ser recusado (rep=%+v)", bad, rep)
		}
	}
	// NADA escrito fora de --dir (nem dentro — a recusa vem antes do fs)
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("scaffold hostil escreveu em --dir: %v", entries)
	}
	for _, n := range []string{"evil.yaml", "evil.manifest.json", "b.yaml", "b.manifest.json"} {
		if _, err := os.Stat(filepath.Join(parent, n)); err == nil {
			t.Errorf("scaffold hostil escreveu FORA de --dir: %s", n)
		}
	}
	// nomes válidos continuam aceitos
	for _, good := range []string{"fr", "pt-PT", "zh-Hans"} {
		d := t.TempDir()
		rep, err := Scaffold(ScaffoldOptions{Dir: d, Locale: good, CoreVersion: "test"})
		if err != nil {
			t.Errorf("scaffold de %q deveria funcionar: %v", good, err)
			continue
		}
		if _, serr := os.Stat(filepath.Join(d, rep.Locale+".yaml")); serr != nil {
			t.Errorf("catálogo de %q não escrito", good)
		}
	}
}

func TestI18nCommandsRefuseInvalidLocale(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	writeTestFile(t, dir, "es.yaml", "app.greeting: hola\n")
	if _, err := RunLint(LintOptions{Dir: dir, Locale: "../evil"}); err == nil {
		t.Errorf("RunLint deveria recusar locale inválido")
	}
	if _, err := RunStatus(dir, ".."); err == nil {
		t.Errorf("RunStatus deveria recusar locale inválido")
	}
	if _, err := RunDiff(dir, "a/b"); err == nil {
		t.Errorf("RunDiff deveria recusar locale inválido")
	}
}

func TestDiscoverySkipsInvalidLocaleNames(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	writeTestFile(t, dir, "bad!.yaml", "app.greeting: x\n")
	writeTestFile(t, dir, "toolongname.yaml", "app.greeting: x\n")
	writeTestFile(t, dir, "a.b.yaml", "app.greeting: x\n")
	packs, err := DiscoverLocales(dir)
	if err != nil {
		t.Fatalf("DiscoverLocales: %v", err)
	}
	if len(packs) != 0 {
		t.Errorf("nomes fora do contrato viraram pacotes: %v", keysOfPacks(packs))
	}
}

// ---- §2b — o loader skipa nomes hostis DURANTE o parse (sem deadlock) ----

// Reload roda dentro do sync.Once: um nome hostil encontrado aí não pode
// renderizar mensagem (T() → lookup → load() re-entraria no Once). O fix
// é o erro lazy (LocaleNameError); este teste trava o cenário.
func TestExtraLocalesLoaderSkipsHostileNames(t *testing.T) {
	snapshot(t)
	clearLocaleEnv(t)
	clearExtraEnv(t)
	dir := t.TempDir()
	writeLocale(t, dir, "es.yaml", "test.hola: hola\n")
	writeLocale(t, dir, "broken.yaml", "test.x: x\n") // nome fora do contrato
	writeLocale(t, dir, "a.b.yaml", "test.x: x\n")    // idem
	t.Setenv(EnvExtraLocalesDir, dir)
	done := make(chan struct{})
	go func() { defer close(done); Reload() }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Reload TRAVOU — T() re-entrante durante o parse (sync.Once)")
	}
	if _, ok := catalogs["broken"]; ok {
		t.Errorf("nome hostil virou locale")
	}
	if _, ok := catalogs["a.b"]; ok {
		t.Errorf("nome com ponto virou locale")
	}
	if catalogs["es"]["test.hola"] != "hola" {
		t.Errorf("locale válido do dir não carregou")
	}
}

func TestLocaleNameErrorLazyMessage(t *testing.T) {
	snapshot(t)
	load()
	_, err := ExternalLocaleName("../evil")
	if err == nil {
		t.Fatal("deveria recusar")
	}
	if !errors.Is(err, ErrInvalidLocale) {
		t.Errorf("erro sem o sentinel ErrInvalidLocale: %v", err)
	}
	if !strings.Contains(err.Error(), "../evil") {
		t.Errorf("mensagem de erro sem o valor recusado: %v", err)
	}
}

// ---- §6 — a referência é o EN embedado PURO (freeze) ----

func TestLintReferenceIgnoresExternalENOverride(t *testing.T) {
	snapshot(t)
	clearLocaleEnv(t)
	clearExtraEnv(t)
	// captura o valor EN embedado PURO de uma key REAL (a referência é
	// reconstruída pelo Reload a partir dos embedados — keys sintéticas
	// não sobrevivem)
	load()
	embeddedValue := reference[BaseLocale]["lint.workspace_missing"]
	if embeddedValue == "" {
		t.Fatalf("key real ausente do EN embedado")
	}

	envDir := t.TempDir()
	// pack hostil: altera valor EN E injeta key nova no render
	writeLocale(t, envDir, "en.yaml", "lint.workspace_missing: HIJACKED %s\nhostile.injected: x\n")
	t.Setenv(EnvExtraLocalesDir, envDir)
	t.Setenv(EnvLocalesDir, "")
	Reload()

	// render MUDA (loader intacto — comportamento de runtime preservado)
	SetLocale("en")
	if got := T("lint.workspace_missing", "x"); got != "HIJACKED x" {
		t.Fatalf("render deveria seguir o override (%q)", got)
	}

	// referência PURA: valor EN original, sem a key hostil
	ref := enCatalog()
	if _, ok := ref["hostile.injected"]; ok {
		t.Errorf("override externo VAZOU na referência (hostile.injected presente)")
	}
	if ref["lint.workspace_missing"] != embeddedValue {
		t.Errorf("referência hijacked: lint.workspace_missing = %q, want %q", ref["lint.workspace_missing"], embeddedValue)
	}

	// cobertura do lint computa contra o SET COMPLETO da referência
	packDir := t.TempDir()
	writeTestFile(t, packDir, "es.yaml", "lint.workspace_missing: hola %s\n")
	rep, err := RunLint(LintOptions{Dir: packDir})
	if err != nil {
		t.Fatalf("RunLint: %v", err)
	}
	st := rep.Locales[0]
	if want := len(ref) - 1; len(st.Missing) != want {
		t.Errorf("missing = %d, want %d (referência EN completa, sem a key hostil)", len(st.Missing), want)
	}
	for _, m := range st.Missing {
		if m == "hostile.injected" {
			t.Errorf("key hostil entrou na paridade como esperada")
		}
	}

	// seed do scaffold vem da referência pura (não do render hijacked)
	seedDir := t.TempDir()
	if _, err := Scaffold(ScaffoldOptions{Dir: seedDir, Locale: "de", CoreVersion: "test"}); err != nil {
		t.Fatalf("Scaffold: %v", err)
	}
	seed, perr := readCatalogFile(filepath.Join(seedDir, "de.yaml"))
	if perr != nil {
		t.Fatalf("seed ilegível: %v", perr)
	}
	if seed["lint.workspace_missing"] != embeddedValue {
		t.Errorf("seed hijacked: lint.workspace_missing = %q", seed["lint.workspace_missing"])
	}
	if _, ok := seed["hostile.injected"]; ok {
		t.Errorf("seed envenenado pela key hostil")
	}
}

// ---- §7 — {count} com `$` é substituição LITERAL ----

func TestPluralCountLiteralReplacement(t *testing.T) {
	// count não-numérico vira fmt.Sprint — "$0" NÃO pode virar group ref
	// (antes: ReplaceAllString expandia $0 = o match inteiro)
	if got := FormatPlural("{count, plural, other {got {count} now}}", "en", "$0", nil); got != "got $0 now" {
		t.Errorf("count com $ = %q, want %q (literal)", got, "got $0 now")
	}
}

// ---- §8a — render sem escapes ANSI/C0 (\n preservado) ----

func TestTSanitizesANSIAndControlChars(t *testing.T) {
	snapshot(t)
	load()
	catalogs = map[string]map[string]string{
		"en": {
			"app.hostile": "\x1b[31mred\x1b]0;title\x07\x1b[0m\x07bell\nkeep\ttab\x7fdel",
			"app.icu":     "{count, plural, other {\x1b[1m{count}\x1b[0m files}}",
		},
	}
	SetLocale("en")
	// CSI + OSC + BEL + DEL removidos; \n e \t PRESERVADOS
	if got, want := T("app.hostile"), "redbell\nkeep\ttabdel"; got != want {
		t.Errorf("T hostil = %q, want %q", got, want)
	}
	// o caminho ICU também sai limpo
	if got := FormatPlural("{count, plural, other {\x1b[1m{count}\x1b[0m files}}", "en", 3, nil); got != "3 files" {
		t.Errorf("FormatPlural hostil = %q, want %q", got, "3 files")
	}
	// TDefault compartilha o mesmo render
	if got := TDefault("app.nada", "fallback \x1b[4m%x\x1b[0m\x07\n", 0xff); got != "fallback ff\n" {
		t.Errorf("TDefault hostil = %q", got)
	}
}

// ---- §8b — no-leak: evade NFD/zero-width fechado ----

func TestNoLeakNFDAndZeroWidthEvasion(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	// "nao"+U+0303 (NFD decomposto) e "n<U+200B>ão" (zero-width dentro do
	// marcador): as duas formas de evade do audit TÊM que contar
	writeTestFile(t, dir, "es.yaml",
		"app.greeting: hola, nao\u0303 debes %s\n"+
			"app.empty: n\u200bão deve\n")
	rep := lintDir(t, dir)
	if rep.Locales[0].NoLeak["não"] != 2 {
		t.Errorf("evade NFD/zero-width não detectado: %+v", rep.Locales[0].NoLeak)
	}
	if rep.Locales[0].NoLeak["deve"] != 1 {
		t.Errorf("marcador 'deve' perdido: %+v", rep.Locales[0].NoLeak)
	}
	var found bool
	for _, f := range rep.Findings {
		if f.Check == "no-leak" && f.Key == "não" && f.Severity == SeverityError {
			found = true
		}
	}
	if !found {
		t.Errorf("finding error do 'não' ausente: %+v", rep.Findings)
	}
}

// ---- §9 — hashEqual: guard de length + comparação válida ----

func TestHashEqual(t *testing.T) {
	h := CanonicalCatalogHash(map[string]string{"a": "1"})
	if !hashEqual(h, h) {
		t.Errorf("hashes idênticos deveriam casar")
	}
	if hashEqual(h, "") || hashEqual("", h) {
		t.Errorf("length guard falhou")
	}
	if hashEqual(h, h[:len(h)-1]+"0") {
		t.Errorf("hashes diferentes casaram")
	}
}

// ---- manifest com locale hostil → finding, nunca crash ----

func TestManifestHostileLocaleMismatch(t *testing.T) {
	syntheticEN(t)
	dir := t.TempDir()
	writeFullLegacyLocale(t, dir, "es", nil)
	writeTestFile(t, dir, "es.manifest.json", `{"locale":"../evil","format":"rich","source_hash":"x"}`)
	rep := lintDir(t, dir)
	found := false
	for _, f := range rep.Findings {
		if f.Check == "manifest" && f.Severity == SeverityError {
			found = true
		}
	}
	if !found {
		t.Errorf("manifest com locale hostil sem finding: %+v", rep.Findings)
	}
}

// o manifest JSON do fixture acima decodifica? (guard do próprio teste)
func TestManifestDecodeTolerant(t *testing.T) {
	var mf Manifest
	if err := json.Unmarshal([]byte(`{"locale":"pt-br","format":"rich"}`), &mf); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if mf.Locale != "pt-br" {
		t.Errorf("locale = %q", mf.Locale)
	}
}
