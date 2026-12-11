// i18n_test.go — seção i18n do doctor (ARCHITECTURE-I18N §9/§11): dirs
// descobertos via env e via o glob packs/*/i18n/cli do config root,
// cobertura/staleness/keys/manifest na seção estruturada, semântica SOFT
// (OK/Warn — nunca Fail) e compatibilidade sem dir (sem check, sem seção).
// O TestMain limpa as envs de descoberta: cada teste fixa o SEU dir
// sintético (hermético — nunca o pack real da máquina).
package doctor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Golmet/golmet-cli/internal/i18n"
)

// i18nCheck procura o check de item "i18n" (nil = check não rodou).
func i18nCheck(rep *Report) *Check {
	for i := range rep.Checks {
		if rep.Checks[i].Item == "i18n" {
			return &rep.Checks[i]
		}
	}
	return nil
}

// writeLocaleFixture monta um dir de locales sintético: es rich (manifest
// com source_hash divergente → staleness stale determinística) e ja flat
// (sem manifest → staleness unknown, manifest false).
func writeLocaleFixture(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("es.yaml", "lint.workspace_missing: \"workspace %q does not exist\"\n")
	write("es.manifest.json", `{"locale":"es","format":"rich","source_hash":"deadbeef"}`+"\n")
	write("ja.yaml", "ja.only.key: \"somente no ja\"\n")
}

func TestDoctorI18nSectionViaEnv(t *testing.T) {
	tmp := t.TempDir()
	ws := filepath.Join(tmp, "ws")
	copyDir(t, filepath.Join(testdata, "valid-workspace"), ws)

	dir := filepath.Join(tmp, "locales")
	writeLocaleFixture(t, dir)
	t.Setenv(i18n.EnvExtraLocalesDir, dir)
	t.Setenv(i18n.EnvLocalesDir, "")

	rep, err := Run(ws, Options{})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	// check presente e SOFT: warn (cobertura parcial + stale), nunca fail
	c := i18nCheck(rep)
	if c == nil {
		t.Fatalf("check i18n ausente: %+v", rep.Checks)
	}
	if c.Status != Warn {
		t.Errorf("i18n = %s (%s), want warn (soft — advisories)", c.Status, c.Detail)
	}
	if !strings.Contains(c.Detail, dir) || !strings.Contains(c.Detail, "2 locale(s)") {
		t.Errorf("detail sem dir/contagem: %s", c.Detail)
	}
	if !strings.Contains(c.Detail, "stale (es") {
		t.Errorf("detail sem o locale stale: %s", c.Detail)
	}
	if c.Fix == "" {
		t.Errorf("warn sem remediação: %+v", c)
	}

	// seção estruturada: cobertura/staleness/keys/manifest por locale
	if rep.I18n == nil || len(rep.I18n.Dirs) != 1 {
		t.Fatalf("seção i18n = %+v, want 1 dir", rep.I18n)
	}
	ls := rep.I18n.Dirs[0].Locales
	if len(ls) != 2 {
		t.Fatalf("locales da seção = %+v, want es+ja", ls)
	}
	byLocale := map[string]I18nLocaleStatus{}
	for _, l := range ls {
		byLocale[l.Locale] = l
	}
	es := byLocale["es"]
	if !es.Manifest || es.Staleness != "stale" || es.Format != "rich" {
		t.Errorf("es = %+v, want rich/manifest/stale", es)
	}
	ja := byLocale["ja"]
	if ja.Manifest || ja.Staleness != "unknown" || ja.Format != "legacy-flat" {
		t.Errorf("ja = %+v, want legacy-flat/sem manifest/staleness unknown", ja)
	}
	if es.Coverage <= ja.Coverage {
		t.Errorf("cobertura es (%v) deveria exceder ja (%v)", es.Coverage, ja.Coverage)
	}

	// nunca conta como falha do checklist
	if rep.Fails != 0 {
		t.Errorf("seção i18n soft gerou fail: %d (%+v)", rep.Fails, c)
	}
}

func TestDoctorI18nSectionViaPackGlob(t *testing.T) {
	tmp := t.TempDir()
	ws := filepath.Join(tmp, "ws")
	copyDir(t, filepath.Join(testdata, "valid-workspace"), ws)

	// packs/<org>/i18n/cli sob a raiz do config do engine (mesma rota do
	// resolveI18nDir do CLI — replicada no doctor por ciclo de import)
	cliDir := filepath.Join(tmp, "cfg", "packs", "org-x", "i18n", "cli")
	writeLocaleFixture(t, cliDir)

	rep, err := Run(ws, Options{EngineConfigRoot: filepath.Join(tmp, "cfg")})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	c := i18nCheck(rep)
	if c == nil {
		t.Fatalf("check i18n ausente com pack glob: %+v", rep.Checks)
	}
	if !strings.Contains(c.Detail, cliDir) {
		t.Errorf("detail deveria citar o dir do pack: %s", c.Detail)
	}
}

func TestDoctorI18nSectionAbsentWithoutDirs(t *testing.T) {
	tmp := t.TempDir()
	ws := filepath.Join(tmp, "ws")
	copyDir(t, filepath.Join(testdata, "valid-workspace"), ws)

	// sem env (TestMain limpa) e sem config root → check não roda: sem
	// linha "i18n" e sem seção (compatibilidade workspace-only)
	rep, err := Run(ws, Options{})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if c := i18nCheck(rep); c != nil {
		t.Errorf("check i18n deveria não rodar sem dir descoberto: %+v", c)
	}
	if rep.I18n != nil {
		t.Errorf("seção i18n deveria ser nil: %+v", rep.I18n)
	}

	// dir de env inexistente → descartado (mesmo silêncio)
	t.Setenv(i18n.EnvExtraLocalesDir, filepath.Join(tmp, "nao-existe"))
	rep2, err := Run(ws, Options{})
	if err != nil {
		t.Fatalf("Run 2: %v", err)
	}
	if c := i18nCheck(rep2); c != nil {
		t.Errorf("dir inexistente deveria ser descartado: %+v", c)
	}
}
