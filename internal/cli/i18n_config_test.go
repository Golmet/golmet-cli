// Testes do wiring CLI do `golmet i18n config` (DESIGN-GO-I18N-CONFIG §5-§6):
// gravação validada em standalone/produto/container sintéticos, recusa de
// seção existente sem --confirm (exit 2, yaml intocado), recusa de locale
// sem catálogo com remediação, --clear com confirm e no-op idempotente,
// preservação das keys vizinhas do yaml e das âncoras de walk-up. Locale
// fixado EN pelo TestMain do pacote; o dir de catálogos é SEMPRE isolado
// via GOLMET_EXTRA_LOCALES_DIR (o fallback de packs usa o home REAL via
// os.UserHomeDir — a env vence e mantém o teste hermético).
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Golmet/golmet-cli/internal/i18n"
)

// configWsBase fixa a âncora de walk-up do engine no ws do teste (o CLI
// passa Dir vazio — o sticky do engine resolveria o CWD do processo).
// Cleanup devolve o default (sticky).
func configWsBase(t *testing.T, ws string) {
	t.Helper()
	i18n.SetBaseDir(ws)
	t.Cleanup(func() { i18n.SetBaseDir("") })
}

// configLocaleDir — dir de catálogos isolado com es.yaml e ja.yaml; env
// GOLMET_EXTRA_LOCALES_DIR aponta pra ele (t.Setenv restaura).
func configLocaleDir(t *testing.T) string {
	t.Helper()
	loc := t.TempDir()
	if err := os.WriteFile(filepath.Join(loc, "es.yaml"),
		[]byte("lint.workspace_missing: \"workspace %q no existe\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(loc, "ja.yaml"),
		[]byte("lint.workspace_missing: \"workspace %q nao existe\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv(i18n.EnvExtraLocalesDir, loc)
	t.Setenv(i18n.EnvLocalesDir, "")
	return loc
}

func writeConfigYAML(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readConfigYAML(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestI18nConfigCmdWritesStandalone(t *testing.T) {
	ws := t.TempDir()
	configWsBase(t, ws)
	configLocaleDir(t)
	writeConfigYAML(t, filepath.Join(ws, "golmet.yaml"), "methodology: 1\nversioning: repo\n")

	out, err := runCmd(t, "i18n", "config", "--locale", "es")
	if err != nil {
		t.Fatalf("config: %v\n%s", err, out)
	}
	if !strings.Contains(out, "legacy-flat") || !strings.Contains(out, "es") {
		t.Errorf("saída sem o catálogo reportado: %s", out)
	}
	yml := readConfigYAML(t, filepath.Join(ws, "golmet.yaml"))
	for _, want := range []string{"methodology: 1", "versioning: repo", "i18n:", "locale: es"} {
		if !strings.Contains(yml, want) {
			t.Errorf("yaml perdeu %q:\n%s", want, yml)
		}
	}
}

func TestI18nConfigCmdRefusesExistingWithoutConfirm(t *testing.T) {
	ws := t.TempDir()
	configWsBase(t, ws)
	configLocaleDir(t)
	writeConfigYAML(t, filepath.Join(ws, "golmet.yaml"),
		"methodology: 1\ni18n:\n  locale: es\n  source: packs/org/i18n/cli\n")
	before := readConfigYAML(t, filepath.Join(ws, "golmet.yaml"))

	out, err := runCmd(t, "i18n", "config", "--locale", "ja")
	code, ok := ExitCodeOf(err)
	if !ok || code != 2 {
		t.Fatalf("recusa = %v, want exit 2", err)
	}
	if !strings.Contains(out, "--confirm") {
		t.Errorf("recusa deveria remediar com --confirm: %s", out)
	}
	if got := readConfigYAML(t, filepath.Join(ws, "golmet.yaml")); got != before {
		t.Errorf("recusa deveria deixar o yaml intocado:\nantes %s\ndepois %s", before, got)
	}

	// com confirm → merge preservando o que não muda
	out, err = runCmd(t, "i18n", "config", "--locale", "ja", "--confirm")
	if err != nil {
		t.Fatalf("confirm: %v\n%s", err, out)
	}
	yml := readConfigYAML(t, filepath.Join(ws, "golmet.yaml"))
	for _, want := range []string{"locale: ja", "source: packs/org/i18n/cli"} {
		if !strings.Contains(yml, want) {
			t.Errorf("merge perdeu %q:\n%s", want, yml)
		}
	}
	if !strings.Contains(out, "source") {
		t.Errorf("saída deveria listar o campo preservado: %s", out)
	}
}

func TestI18nConfigCmdRefusesCatalogMissing(t *testing.T) {
	ws := t.TempDir()
	configWsBase(t, ws)
	// env aponta para dir VAZIO (a env vence o fallback de packs do home real)
	t.Setenv(i18n.EnvExtraLocalesDir, t.TempDir())
	t.Setenv(i18n.EnvLocalesDir, "")
	writeConfigYAML(t, filepath.Join(ws, "golmet.yaml"), "methodology: 1\n")
	before := readConfigYAML(t, filepath.Join(ws, "golmet.yaml"))

	out, err := runCmd(t, "i18n", "config", "--locale", "it")
	code, ok := ExitCodeOf(err)
	if !ok || code != 2 {
		t.Fatalf("it sem catálogo = %v, want exit 2", err)
	}
	for _, want := range []string{"scaffold", "GOLMET_EXTRA_LOCALES_DIR"} {
		if !strings.Contains(out, want) {
			t.Errorf("remediação sem %q: %s", want, out)
		}
	}
	if got := readConfigYAML(t, filepath.Join(ws, "golmet.yaml")); got != before {
		t.Errorf("recusa deveria deixar o yaml intocado")
	}
}

func TestI18nConfigCmdClear(t *testing.T) {
	ws := t.TempDir()
	configWsBase(t, ws)
	configLocaleDir(t)
	writeConfigYAML(t, filepath.Join(ws, "golmet.yaml"),
		"methodology: 1\nversioning: repo\ni18n:\n  locale: es\n")
	before := readConfigYAML(t, filepath.Join(ws, "golmet.yaml"))

	// existente sem confirm → recusa citando --clear
	out, err := runCmd(t, "i18n", "config", "--clear")
	code, ok := ExitCodeOf(err)
	if !ok || code != 2 || !strings.Contains(out, "--clear") {
		t.Fatalf("clear sem confirm = %v (code %d)\n%s", err, code, out)
	}
	if got := readConfigYAML(t, filepath.Join(ws, "golmet.yaml")); got != before {
		t.Errorf("recusa de clear deveria deixar o yaml intocado")
	}

	// com confirm → remove só a seção
	out, err = runCmd(t, "i18n", "config", "--clear", "--confirm")
	if err != nil {
		t.Fatalf("clear confirm: %v\n%s", err, out)
	}
	yml := readConfigYAML(t, filepath.Join(ws, "golmet.yaml"))
	if strings.Contains(yml, "i18n") || !strings.Contains(yml, "versioning: repo") {
		t.Errorf("clear não cirúrgico:\n%s", yml)
	}

	// segunda vez = no-op idempotente (exit 0, "nothing to remove")
	out, err = runCmd(t, "i18n", "config", "--clear", "--confirm")
	if err != nil || !strings.Contains(out, "nothing to remove") {
		t.Fatalf("clear repetido = %v\n%s, want no-op exit 0", err, out)
	}
}

func TestI18nConfigCmdWritesProductOverrideContainerUntouched(t *testing.T) {
	root := t.TempDir()
	configLocaleDir(t)
	writeConfigYAML(t, filepath.Join(root, "golmet.yaml"),
		"methodology: 1\ncontainer: true\nproducts: [Groom]\ni18n:\n  locale: es\n")
	containerBefore := readConfigYAML(t, filepath.Join(root, "golmet.yaml"))
	prod := filepath.Join(root, "Groom")
	if err := os.MkdirAll(prod, 0o755); err != nil {
		t.Fatal(err)
	}
	writeConfigYAML(t, filepath.Join(prod, "golmet.yaml"), "methodology: 1\n")
	configWsBase(t, prod)

	if out, err := runCmd(t, "i18n", "config", "--locale", "ja"); err != nil {
		t.Fatalf("config produto: %v\n%s", err, out)
	}
	if yml := readConfigYAML(t, filepath.Join(prod, "golmet.yaml")); !strings.Contains(yml, "locale: ja") {
		t.Errorf("produto deveria ganhar o override:\n%s", yml)
	}
	if got := readConfigYAML(t, filepath.Join(root, "golmet.yaml")); got != containerBefore {
		t.Errorf("container alterado — âncora de escrita deveria ser o produto")
	}
}

func TestI18nConfigCmdRefusals(t *testing.T) {
	configLocaleDir(t)

	// sem yaml no walk-up → exit 2 com remediação golmet init
	empty := t.TempDir()
	configWsBase(t, empty)
	out, err := runCmd(t, "i18n", "config", "--locale", "es")
	code, ok := ExitCodeOf(err)
	if !ok || code != 2 || !strings.Contains(out, "golmet init") {
		t.Fatalf("sem yaml = %v (code %d)\n%s", err, code, out)
	}

	// sem flags → exit 2 (nada a fazer)
	ws := t.TempDir()
	configWsBase(t, ws)
	writeConfigYAML(t, filepath.Join(ws, "golmet.yaml"), "methodology: 1\n")
	if out, err = runCmd(t, "i18n", "config"); err == nil {
		t.Fatalf("sem flags deveria recusar: %s", out)
	}
	if code, ok = ExitCodeOf(err); !ok || code != 2 {
		t.Fatalf("sem flags = %v, want exit 2", err)
	}

	// código inválido passa pelo choke point do engine
	if out, err = runCmd(t, "i18n", "config", "--locale", "es!"); err == nil {
		t.Fatalf("locale inválido deveria recusar: %s", out)
	}
}

func TestI18nConfigCmdArtifactLocale(t *testing.T) {
	ws := t.TempDir()
	configWsBase(t, ws)
	configLocaleDir(t)
	writeConfigYAML(t, filepath.Join(ws, "golmet.yaml"), "methodology: 1\n")

	out, err := runCmd(t, "i18n", "config", "--artifact-locale", "pt-BR")
	if err != nil {
		t.Fatalf("artifact-locale: %v\n%s", err, out)
	}
	yml := readConfigYAML(t, filepath.Join(ws, "golmet.yaml"))
	if !strings.Contains(yml, "artifact_locale: pt-BR") || strings.Contains(yml, "\n  locale:") {
		t.Errorf("yaml = \n%s, want só artifact_locale", yml)
	}
}
