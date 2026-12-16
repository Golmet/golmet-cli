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

// ---- soft-check D3 do locale declarado (DESIGN-GO-I18N-CONFIG §5) ----

// i18nLocaleCheck procura o check do locale declarado (item "i18n.locale";
// nil = não rodou — caso "sem declaração" não emite linha).
func i18nLocaleCheck(rep *Report) *Check {
	for i := range rep.Checks {
		if rep.Checks[i].Item == "i18n.locale" {
			return &rep.Checks[i]
		}
	}
	return nil
}

// declareWorkspaceLocale reescreve o golmet.yaml do workspace declarando
// i18n.locale (methodology: 1 preservado — o Run valida o formato antes dos
// checks de máquina).
func declareWorkspaceLocale(t *testing.T, ws, locale string) {
	t.Helper()
	data := "methodology: 1\ni18n:\n  locale: " + locale + "\n"
	if err := os.WriteFile(filepath.Join(ws, "golmet.yaml"), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDoctorI18nLocaleDeclaredWithoutCatalog(t *testing.T) {
	tmp := t.TempDir()
	ws := filepath.Join(tmp, "ws")
	copyDir(t, filepath.Join(testdata, "valid-workspace"), ws)
	declareWorkspaceLocale(t, ws, "es")

	// sem env (TestMain limpa) e sem config root: declarado, nenhum
	// catálogo em lugar nenhum → advisory D3 (warn, nunca fail)
	rep, err := Run(ws, Options{})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	c := i18nLocaleCheck(rep)
	if c == nil {
		t.Fatalf("check i18n.locale ausente: %+v", rep.Checks)
	}
	if c.Status != Warn {
		t.Errorf("i18n.locale = %s (%s), want warn (advisory D3 — soft)", c.Status, c.Detail)
	}
	if !strings.Contains(c.Detail, "declares `es`") || !strings.Contains(c.Detail, "no catalog was found") {
		t.Errorf("detail sem a mensagem D3 literal: %s", c.Detail)
	}
	if !strings.Contains(c.Fix, "GOLMET_EXTRA_LOCALES_DIR") {
		t.Errorf("fix sem a remediação de dir/pack: %s", c.Fix)
	}
	if rep.Fails != 0 {
		t.Errorf("advisory D3 gerou fail: %d", rep.Fails)
	}
	if rep.I18n != nil {
		t.Errorf("seção de dirs não deveria existir sem dir descoberto: %+v", rep.I18n)
	}
}

func TestDoctorI18nLocaleDeclaredHostile(t *testing.T) {
	tmp := t.TempDir()
	ws := filepath.Join(tmp, "ws")
	copyDir(t, filepath.Join(testdata, "valid-workspace"), ws)
	declareWorkspaceLocale(t, ws, "../evil")

	// nome fora do contrato do choke point → catálogo "próprio" não
	// existe → advisory verdadeiro ("declara ../evil"), sem panica
	rep, err := Run(ws, Options{})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	c := i18nLocaleCheck(rep)
	if c == nil || c.Status != Warn {
		t.Fatalf("i18n.locale = %+v, want warn", c)
	}
	if !strings.Contains(c.Detail, "../evil") {
		t.Errorf("detail deveria citar o valor declarado: %s", c.Detail)
	}
	if rep.Fails != 0 {
		t.Errorf("advisory hostil gerou fail: %d", rep.Fails)
	}
}

func TestDoctorI18nLocaleDeclaredWithCatalogViaEnv(t *testing.T) {
	tmp := t.TempDir()
	ws := filepath.Join(tmp, "ws")
	copyDir(t, filepath.Join(testdata, "valid-workspace"), ws)
	declareWorkspaceLocale(t, ws, "es")

	dir := filepath.Join(tmp, "locales")
	writeLocaleFixture(t, dir)
	t.Setenv(i18n.EnvExtraLocalesDir, dir)
	t.Setenv(i18n.EnvLocalesDir, "")

	rep, err := Run(ws, Options{})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	c := i18nLocaleCheck(rep)
	if c == nil || c.Status != OK {
		t.Fatalf("i18n.locale = %+v, want ok (declarado com catálogo no dir de env)", c)
	}
	if !strings.Contains(c.Detail, "declares `es`") || !strings.Contains(c.Detail, dir) {
		t.Errorf("detail sem o dir do catálogo: %s", c.Detail)
	}
	if c.Fix != "" {
		t.Errorf("ok não carrega hint: %+v", c)
	}
	// as linhas da seção de dirs continuam intactas ao lado do soft-check
	if d := i18nCheck(rep); d == nil {
		t.Errorf("linha de dirs (item i18n) sumiu com o soft-check presente: %+v", rep.Checks)
	}
	if rep.Fails != 0 {
		t.Errorf("gerou fail: %d", rep.Fails)
	}
}

func TestDoctorI18nLocaleDeclaredWithCatalogViaPackGlob(t *testing.T) {
	tmp := t.TempDir()
	ws := filepath.Join(tmp, "ws")
	copyDir(t, filepath.Join(testdata, "valid-workspace"), ws)
	declareWorkspaceLocale(t, ws, "ja")

	cliDir := filepath.Join(tmp, "cfg", "packs", "org-x", "i18n", "cli")
	writeLocaleFixture(t, cliDir)

	rep, err := Run(ws, Options{EngineConfigRoot: filepath.Join(tmp, "cfg")})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	c := i18nLocaleCheck(rep)
	if c == nil || c.Status != OK {
		t.Fatalf("i18n.locale = %+v, want ok (catálogo no pack glob)", c)
	}
	if !strings.Contains(c.Detail, "declares `ja`") || !strings.Contains(c.Detail, cliDir) {
		t.Errorf("detail sem o dir do pack: %s", c.Detail)
	}
}

func TestDoctorI18nLocaleDeclaredEmbeddedAndAlias(t *testing.T) {
	// pt-BR explícito, o alias curto "pt" e a variante com underscore
	// resolvem para o catálogo EMBARCADO — sem falso positivo do advisory;
	// "en" é a base. Todos → linha OK "(embedded)", nunca warn.
	for _, loc := range []string{"pt-BR", "pt", "PT_BR", "en"} {
		tmp := t.TempDir()
		ws := filepath.Join(tmp, "ws")
		copyDir(t, filepath.Join(testdata, "valid-workspace"), ws)
		declareWorkspaceLocale(t, ws, loc)

		rep, err := Run(ws, Options{})
		if err != nil {
			t.Fatalf("Run(%s): %v", loc, err)
		}
		c := i18nLocaleCheck(rep)
		if c == nil || c.Status != OK {
			t.Errorf("locale %s: want ok embarcado, got %+v", loc, c)
			continue
		}
		if !strings.Contains(c.Detail, "(embedded)") {
			t.Errorf("locale %s: detail sem o embarcado: %s", loc, c.Detail)
		}
	}
}

func TestDoctorI18nLocaleUndeclaredSilent(t *testing.T) {
	tmp := t.TempDir()
	ws := filepath.Join(tmp, "ws")
	copyDir(t, filepath.Join(testdata, "valid-workspace"), ws) // methodology: 1, sem i18n

	// sem dirs descobertos: nenhuma linha i18n* — byte-idêntico ao
	// comportamento anterior ao soft-check
	rep, err := Run(ws, Options{})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if c := i18nLocaleCheck(rep); c != nil {
		t.Errorf("sem declaração não pode ter linha i18n.locale: %+v", c)
	}
	if c := i18nCheck(rep); c != nil {
		t.Errorf("sem dirs, a seção i18n não roda (byte-idêntico): %+v", c)
	}
	if rep.I18n != nil {
		t.Errorf("seção i18n deveria ser nil: %+v", rep.I18n)
	}

	// com dir descoberto: a seção de dirs roda como antes, e NÃO surge
	// linha de locale declarado
	dir := filepath.Join(tmp, "locales")
	writeLocaleFixture(t, dir)
	t.Setenv(i18n.EnvExtraLocalesDir, dir)
	t.Setenv(i18n.EnvLocalesDir, "")
	rep2, err := Run(ws, Options{})
	if err != nil {
		t.Fatalf("Run 2: %v", err)
	}
	if c := i18nLocaleCheck(rep2); c != nil {
		t.Errorf("sem declaração não pode ter linha i18n.locale mesmo com dirs: %+v", c)
	}
	if d := i18nCheck(rep2); d == nil {
		t.Errorf("linha de dirs deveria continuar rodando: %+v", rep2.Checks)
	}
}

func TestDoctorI18nLocaleDeclaredInheritedFromOrg(t *testing.T) {
	// D1 walk-up: produto sem i18n.locale HERDA o default da org acima —
	// o advisory dispara contra o valor herdado, não contra o vizinho.
	tmp := t.TempDir()
	org := filepath.Join(tmp, "org")
	prod := filepath.Join(org, "prod")
	copyDir(t, filepath.Join(testdata, "valid-workspace"), prod)
	if err := os.WriteFile(filepath.Join(org, "golmet.yaml"),
		[]byte("methodology: 1\ni18n:\n  locale: es\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	rep, err := Run(prod, Options{})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	c := i18nLocaleCheck(rep)
	if c == nil || c.Status != Warn {
		t.Fatalf("i18n.locale = %+v, want warn contra o locale herdado da org", c)
	}
	if !strings.Contains(c.Detail, "declares `es`") {
		t.Errorf("detail deveria citar o locale herdado (es): %s", c.Detail)
	}
}

func TestI18nDeclaredCatalogOracle(t *testing.T) {
	tmp := t.TempDir()
	dirWithEs := filepath.Join(tmp, "locs")
	writeLocaleFixture(t, dirWithEs) // es rich + ja flat
	missing := filepath.Join(tmp, "nada")

	tests := []struct {
		declared  string
		dirs      []string
		available bool
		dir       string
	}{
		{"es", nil, false, ""},               // existe só em dir — sem dirs = indisponível
		{"es", []string{missing}, false, ""}, // dir inexistente → não conta
		{"es", []string{dirWithEs}, true, dirWithEs},
		{"ja", []string{dirWithEs}, true, dirWithEs},
		{"ja", nil, false, ""},
		{"pt-BR", nil, true, ""},                    // embarcado
		{"pt", nil, true, ""},                       // alias curto do render → pt-BR embarcado
		{"PT_BR", nil, true, ""},                    // variante com underscore
		{"en", nil, true, ""},                       // base
		{"../evil", []string{dirWithEs}, false, ""}, // hostil: choke point recusa
		{"", []string{dirWithEs}, false, ""},        // defensivo (vazio)
	}
	for _, tt := range tests {
		available, dir := i18nDeclaredCatalog(tt.declared, tt.dirs)
		if available != tt.available || dir != tt.dir {
			t.Errorf("i18nDeclaredCatalog(%q, %d dirs) = (%v, %q), want (%v, %q)",
				tt.declared, len(tt.dirs), available, dir, tt.available, tt.dir)
		}
	}
}

func TestDoctorI18nLocaleCheckSkipsEngineConfigContext(t *testing.T) {
	// workspaceRoot vazio = contexto engine-config (o config não é
	// workspace — não há golmet.yaml de workspace diagnosticado): o
	// soft-check do declarado não emite linha.
	rep := &Report{}
	rep.addI18nLocaleDeclaredCheck("", nil)
	if len(rep.Checks) != 0 {
		t.Errorf("contexto engine-config não pode emitir linha i18n.locale: %+v", rep.Checks)
	}
}
