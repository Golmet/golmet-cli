// Testes do wiring CLI do `golmet i18n`: subcomandos registrados, lint com
// exit 0/1 por severidade + JSON decodificável, scaffold com recusa sem
// --force-confirm (exit 2) e status/diff por args (exit 2 em locale
// desconhecido). O fixture é o PRÓPRIO scaffold sobre o EN real (o CLI
// roda com os catálogos embedados do processo). Estado de locale fixo em
// en para saída determinística.
package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Golmet/golmet-cli/internal/i18n"
)

// i18nScaffoldedDir scaffalda um locale num dir temporário (seed completo
// do EN real) e devolve o dir. Estado de locale fixado para determinismo.
func i18nScaffoldedDir(t *testing.T, locale string) string {
	t.Helper()
	i18n.SetLocale("en")
	dir := t.TempDir()
	if out, err := runCmd(t, "i18n", "scaffold", locale, "--dir", dir); err != nil {
		t.Fatalf("scaffold %s: %v\n%s", locale, err, out)
	}
	return dir
}

// dropCatalogKey remove uma key do catálogo seed (quebra a cobertura).
func dropCatalogKey(t *testing.T, dir, locale, key string) {
	t.Helper()
	p := filepath.Join(dir, locale+".yaml")
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")
	var kept []string
	for _, l := range lines {
		if strings.HasPrefix(l, key+":") {
			continue
		}
		kept = append(kept, l)
	}
	if err := os.WriteFile(p, []byte(strings.Join(kept, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestI18nCommandRegistered(t *testing.T) {
	root := newRootCmd()
	names := map[string]bool{}
	for _, c := range root.Commands() {
		names[c.Name()] = true
	}
	if !names["i18n"] {
		t.Fatalf("comando i18n ausente da raiz: %v", names)
	}
}

func TestI18nLintExitCodes(t *testing.T) {
	i18n.SetLocale("en")
	// scaffold fresco: cobertura 100% → sem ERROS (warnings consultivos
	// de seeds EN em locale latino podem existir; não travam)
	clean := i18nScaffoldedDir(t, "de")
	out, err := runCmd(t, "i18n", "lint", "--dir", clean)
	if err != nil {
		t.Fatalf("lint limpo: %v\n%s", err, out)
	}
	// key removida → cobertura faltante → exit 1
	dirty := i18nScaffoldedDir(t, "de")
	dropCatalogKey(t, dirty, "de", "lint.workspace_missing")
	_, err = runCmd(t, "i18n", "lint", "--dir", dirty)
	if err == nil {
		t.Fatalf("lint com cobertura faltante deveria exit 1")
	}
	if code, ok := ExitCodeOf(err); !ok || code != 1 {
		t.Errorf("exit code = %d (ok=%v), want 1", code, ok)
	}
}

func TestI18nLintJSON(t *testing.T) {
	i18n.SetLocale("en")
	dir := i18nScaffoldedDir(t, "de")
	dropCatalogKey(t, dir, "de", "lint.workspace_missing")
	out, err := runCmd(t, "i18n", "lint", "--dir", dir, "--json")
	if err == nil {
		t.Fatalf("lint sujo deveria exit 1")
	}
	var rep i18n.Report
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("JSON inválido: %v\n%s", err, out)
	}
	if rep.Errors == 0 || len(rep.Locales) != 1 || rep.Locales[0].Locale != "de" {
		t.Fatalf("report = %+v", rep)
	}
	found := false
	for _, m := range rep.Locales[0].Missing {
		if m == "lint.workspace_missing" {
			found = true
		}
	}
	if !found {
		t.Errorf("missing sem a key removida: %+v", rep.Locales[0].Missing)
	}
}

func TestI18nScaffoldSmokeAndRefusal(t *testing.T) {
	i18n.SetLocale("en")
	dir := t.TempDir()
	out, err := runCmd(t, "i18n", "scaffold", "fr", "--dir", dir)
	if err != nil {
		t.Fatalf("scaffold: %v\n%s", err, out)
	}
	for _, name := range []string{"fr.yaml", "fr.manifest.json", "fr.glossary.yaml", "overrides.yaml"} {
		if _, serr := os.Stat(filepath.Join(dir, name)); serr != nil {
			t.Errorf("arquivo ausente: %s", name)
		}
	}
	data, _ := os.ReadFile(filepath.Join(dir, "fr.manifest.json"))
	var mf i18n.Manifest
	if err := json.Unmarshal(data, &mf); err != nil {
		t.Fatalf("manifest inválido: %v", err)
	}
	if mf.SourceHash == "" {
		t.Errorf("manifest sem source_hash: %s", data)
	}
	// sem confirm → recusado, exit 2
	_, err = runCmd(t, "i18n", "scaffold", "fr", "--dir", dir)
	if err == nil {
		t.Fatalf("scaffold repetido deveria recusar")
	}
	if code, ok := ExitCodeOf(err); !ok || code != 2 {
		t.Errorf("exit code = %d (ok=%v), want 2", code, ok)
	}
	// com confirm → reescreve
	out, err = runCmd(t, "i18n", "scaffold", "fr", "--dir", dir, "--force-confirm")
	if err != nil {
		t.Fatalf("scaffold com confirm: %v\n%s", err, out)
	}
	if !strings.Contains(out, "fr") {
		t.Errorf("saída sem o locale:\n%s", out)
	}
}

func TestI18nStatusAndDiffSmoke(t *testing.T) {
	i18n.SetLocale("en")
	dir := i18nScaffoldedDir(t, "fr")
	// status do fr scaffoldado: cobertura 100% semeada, staleness ok
	out, err := runCmd(t, "i18n", "status", "fr", "--dir", dir, "--json")
	if err != nil {
		t.Fatalf("status: %v\n%s", err, out)
	}
	var rep i18n.StatusReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("status JSON inválido: %v\n%s", err, out)
	}
	if len(rep.Locales) != 1 || rep.Locales[0].Locale != "fr" {
		t.Fatalf("status = %+v", rep)
	}
	st := rep.Locales[0]
	if st.Format != "rich" || st.Coverage != 1 || st.Staleness != "ok" || len(st.Missing) != 0 {
		t.Fatalf("stat do fr = %+v (seed deve cobrir 100%% com staleness ok)", st)
	}
	// diff do fr: vazio (semeadura completa, hash atual)
	out, err = runCmd(t, "i18n", "diff", "fr", "--dir", dir, "--json")
	if err != nil {
		t.Fatalf("diff: %v\n%s", err, out)
	}
	var df i18n.DiffReport
	if err := json.Unmarshal([]byte(out), &df); err != nil {
		t.Fatalf("diff JSON inválido: %v\n%s", err, out)
	}
	if df.Locale != "fr" || len(df.Missing) != 0 || len(df.Orphan) != 0 || df.Staleness != "ok" {
		t.Fatalf("diff = %+v", df)
	}
	// diff pós-mutação do EN-seed: a key removida aparece como missing
	dropCatalogKey(t, dir, "fr", "lint.workspace_missing")
	out, err = runCmd(t, "i18n", "diff", "fr", "--dir", dir, "--json")
	if err != nil {
		t.Fatalf("diff 2: %v\n%s", err, out)
	}
	if err := json.Unmarshal([]byte(out), &df); err != nil {
		t.Fatalf("diff 2 JSON inválido: %v", err)
	}
	if len(df.Missing) != 1 || df.Missing[0] != "lint.workspace_missing" {
		t.Fatalf("diff 2 = %+v", df)
	}
	// locale inexistente → exit 2
	_, err = runCmd(t, "i18n", "diff", "xx", "--dir", dir)
	if code, ok := ExitCodeOf(err); !ok || code != 2 {
		t.Errorf("diff de locale inexistente: exit %d (ok=%v), want 2", code, ok)
	}
}

func TestI18nScaffoldEmbeddedRefused(t *testing.T) {
	i18n.SetLocale("en")
	dir := t.TempDir()
	for _, loc := range []string{"en", "pt-BR"} {
		_, err := runCmd(t, "i18n", "scaffold", loc, "--dir", dir)
		if err == nil {
			t.Errorf("scaffold de %s deveria recusar", loc)
			continue
		}
		if code, ok := ExitCodeOf(err); !ok || code != 2 {
			t.Errorf("scaffold de %s: exit %d (ok=%v), want 2", loc, code, ok)
		}
	}
}
