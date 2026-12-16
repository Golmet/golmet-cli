// Testes do engine de escrita validada do locale do workspace
// (DESIGN-GO-I18N-CONFIG §5-§6): âncora de escrita POSICIONAL (produto se
// existir, senão container — diferente da âncora de leitura D1), validação
// de catálogo ANTES do gate de confirm (D3 na escrita: recusa, leitura é
// en silencioso), gate de idempotência (seção existente exige confirm,
// campos não gravados preservados), --clear (confirm obrigatório em seção
// existente, no-op idempotente em ausente), preservação cirúrgica do yaml
// (keys vizinhas + comentários) e os sentinels de recusa. Os caminhos
// end-to-end (exit codes, render human) ficam nos testes do CLI/MCP.
package i18n

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// configFixture — ws standalone com golmet.yaml + dir de catálogos com
// es.yaml (1 key) e ja.yaml. Devolve (ws, localesDir).
func configFixture(t *testing.T) (string, string) {
	t.Helper()
	ws := t.TempDir()
	writeYAML(t, ws, "golmet.yaml", productHead)
	loc := t.TempDir()
	writeYAML(t, loc, "es.yaml", "lint.workspace_missing: \"workspace %q no existe\"\n")
	writeYAML(t, loc, "ja.yaml", "lint.workspace_missing: \"workspace %q não existe\"\n")
	return ws, loc
}

// readBytes para o byte-check das recusas (arquivo intocado).
func readBytes(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// ---- escrita validada — caminho feliz ----

func TestConfigStandaloneWriteValidated(t *testing.T) {
	ws, loc := configFixture(t)
	rep, err := Config(ConfigOptions{Dir: ws, Locale: "es", LocalesDir: loc})
	if err != nil {
		t.Fatalf("Config: %v", err)
	}
	if rep.Path != filepath.Join(ws, "golmet.yaml") {
		t.Errorf("path = %q, want o yaml do ws", rep.Path)
	}
	if rep.Locale != "es" || rep.Format != FormatLegacy || rep.Keys != 1 || rep.Coverage <= 0 {
		t.Errorf("report = %+v, want es/legacy-flat/1 key/cobertura parcial", rep)
	}
	// read-back pela superfície fresh (o contrato do doctor/MCP)
	if w := ResolveWorkspaceI18n(ws); w.Locale != "es" {
		t.Errorf("read-back = %+v, want locale es", w)
	}
}

func TestConfigEmbeddedAcceptedWithoutDir(t *testing.T) {
	ws, _ := configFixture(t)
	rep, err := Config(ConfigOptions{Dir: ws, Locale: "pt-BR", LocalesDir: ""})
	if err != nil {
		t.Fatalf("pt-BR embedded deveria aceitar sem dir: %v", err)
	}
	if rep.Format != FormatEmbedded || rep.Coverage != 1 {
		t.Errorf("report = %+v, want embedded/cobertura 1", rep)
	}
}

func TestConfigSourceDirValidatesCatalog(t *testing.T) {
	ws, _ := configFixture(t)
	// catálogo ja mora no dir de source sendo gravado (monorepo) — sem env
	srcDir := filepath.Join(ws, "catalogs", "cli")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeYAML(t, srcDir, "ja.yaml", "lint.workspace_missing: x\n")
	rep, err := Config(ConfigOptions{Dir: ws, Locale: "ja", Source: "catalogs/cli", LocalesDir: ""})
	if err != nil {
		t.Fatalf("source dir deveria validar o catálogo: %v", err)
	}
	if rep.Source != "catalogs/cli" || rep.Format != FormatLegacy {
		t.Errorf("report = %+v, want source gravada + legacy-flat", rep)
	}
}

func TestConfigArtifactLocaleOnlySkipsCatalogGate(t *testing.T) {
	ws, _ := configFixture(t)
	// artifact_locale é dimensão de ARTEFATO (D2) — qualquer código de
	// formato válido é legítimo, sem gate de catálogo. O choke point
	// normaliza subtags para lowercase (contrato do loader — pt-BR é caso
	// especial), então xx-YY grava como xx-yy.
	rep, err := Config(ConfigOptions{Dir: ws, ArtifactLocale: "xx-YY"})
	if err != nil {
		t.Fatalf("artifact_locale sem catálogo deveria gravar: %v", err)
	}
	if rep.ArtifactLocale != "xx-yy" || rep.Locale != "" || rep.Format != "" {
		t.Errorf("report = %+v, want só artifact_locale normalizado (sem catálogo reportado)", rep)
	}
	// formato inválido continua recusado pelo choke point
	if _, err := Config(ConfigOptions{Dir: ws, ArtifactLocale: "es!"}); !errors.Is(err, ErrInvalidLocale) {
		t.Errorf("artifact_locale inválido = %v, want ErrInvalidLocale", err)
	}
}

// ---- âncora de escrita: POSICIONAL (produto > container) ----

func TestConfigWritesClosestYamlProductOverride(t *testing.T) {
	root := t.TempDir()
	writeYAML(t, root, "golmet.yaml", containerHead+"i18n:\n  locale: es\n")
	containerBytes := readBytes(t, filepath.Join(root, "golmet.yaml"))
	_, loc := configFixture(t)
	prod := mkdir(t, filepath.Join(root, "Groom"))
	writeYAML(t, prod, "golmet.yaml", productHead) // produto SEM seção

	// produto sem seção → grava SEM confirm NO PRODUTO (override pontual)
	if _, err := Config(ConfigOptions{Dir: prod, Locale: "es", LocalesDir: loc}); err != nil {
		t.Fatalf("Config produto: %v", err)
	}
	if w := ResolveWorkspaceI18n(prod); w.Locale != "es" {
		t.Errorf("produto = %+v, want override es no produto", w)
	}
	if got := readBytes(t, filepath.Join(root, "golmet.yaml")); string(got) != string(containerBytes) {
		t.Errorf("container alterado — a âncora de escrita deveria ser o produto")
	}
}

func TestConfigWalksUpToContainerWithoutProductYaml(t *testing.T) {
	root := t.TempDir()
	writeYAML(t, root, "golmet.yaml", containerHead)
	_, loc := configFixture(t)
	leaf := mkdir(t, filepath.Join(root, "FasTo", "modulo"))
	if _, err := Config(ConfigOptions{Dir: leaf, Locale: "es", LocalesDir: loc}); err != nil {
		t.Fatalf("Config leaf: %v", err)
	}
	if w := ResolveWorkspaceI18n(leaf); w.Locale != "es" {
		t.Errorf("leaf = %+v, want container acima gravado (default da org)", w)
	}
}

func TestFindWorkspaceYamlPositional(t *testing.T) {
	if _, ok := findWorkspaceYaml(t.TempDir()); ok {
		t.Errorf("dir sem yaml nenhum deveria devolver ok=false")
	}
	root := t.TempDir()
	writeYAML(t, root, "golmet.yaml", containerHead)
	leaf := mkdir(t, filepath.Join(root, "a", "b"))
	p, ok := findWorkspaceYaml(leaf)
	if !ok || p != filepath.Join(root, "golmet.yaml") {
		t.Errorf("walk-up = %q,%v, want o yaml do root", p, ok)
	}
	// yaml quebrado/sem seção NÃO pula: o mais próximo é a âncora
	inner := mkdir(t, filepath.Join(root, "broke"))
	writeYAML(t, inner, "golmet.yaml", "i18n: [quebrado\n")
	if p, ok := findWorkspaceYaml(inner); !ok || p != filepath.Join(inner, "golmet.yaml") {
		t.Errorf("yaml quebrado deveria ancorar nele mesmo: %q,%v", p, ok)
	}
}

// ---- validação de catálogo antes do confirm (D3 na escrita) ----

func TestConfigRefusesCatalogMissingBeforeConfirm(t *testing.T) {
	ws, loc := configFixture(t)
	// seção jÁ existe (o gate de confirm dispararia) — a recusa de catálogo
	// vem ANTES: it não tem catálogo em lugar nenhum
	writeYAML(t, ws, "golmet.yaml", productHead+"i18n:\n  locale: es\n")
	before := readBytes(t, filepath.Join(ws, "golmet.yaml"))
	_, err := Config(ConfigOptions{Dir: ws, Locale: "it", LocalesDir: loc})
	if !errors.Is(err, ErrConfigCatalog) {
		t.Fatalf("it sem catálogo = %v, want ErrConfigCatalog", err)
	}
	msg := err.Error()
	for _, want := range []string{"scaffold", "GOLMET_EXTRA_LOCALES_DIR", "it"} {
		if !strings.Contains(msg, want) {
			t.Errorf("remediação sem %q: %s", want, msg)
		}
	}
	if got := readBytes(t, filepath.Join(ws, "golmet.yaml")); string(got) != string(before) {
		t.Errorf("recusa deveria deixar o yaml intocado")
	}
}

func TestConfigRefusesEmptyCatalog(t *testing.T) {
	ws, _ := configFixture(t)
	loc := t.TempDir()
	writeYAML(t, loc, "it.yaml", "{}\n") // descoberto, 0 keys
	_, err := Config(ConfigOptions{Dir: ws, Locale: "it", LocalesDir: loc})
	if !errors.Is(err, ErrConfigCatalog) || !strings.Contains(err.Error(), "0 keys") {
		t.Fatalf("catálogo vazio = %v, want recusa de cobertura 0", err)
	}
}

func TestConfigNormalizesLocaleCode(t *testing.T) {
	ws, _ := configFixture(t)
	rep, err := Config(ConfigOptions{Dir: ws, Locale: "PT_BR"})
	if err != nil {
		t.Fatalf("PT_BR: %v", err)
	}
	if rep.Locale != "pt-BR" {
		t.Errorf("locale = %q, want pt-BR normalizado", rep.Locale)
	}
}

// ---- gate de idempotência: seção existente exige confirm ----

func TestConfigRefusesExistingSectionWithoutConfirm(t *testing.T) {
	ws, loc := configFixture(t)
	writeYAML(t, ws, "golmet.yaml", productHead+"i18n:\n  locale: es\n")
	before := readBytes(t, filepath.Join(ws, "golmet.yaml"))
	_, err := Config(ConfigOptions{Dir: ws, Locale: "ja", LocalesDir: loc}) // ja TEM catálogo
	if !errors.Is(err, ErrConfigSection) || !strings.Contains(err.Error(), "--confirm") {
		t.Fatalf("overwrite sem confirm = %v, want ErrConfigSection com --confirm", err)
	}
	if got := readBytes(t, filepath.Join(ws, "golmet.yaml")); string(got) != string(before) {
		t.Errorf("recusa de overwrite deveria deixar o yaml intocado")
	}
}

func TestConfigConfirmPreservesUnsetAndUnknownFields(t *testing.T) {
	ws, loc := configFixture(t)
	writeYAML(t, ws, "golmet.yaml", productHead+
		"i18n:\n  locale: es\n  source: packs/org/i18n/cli\n  future_field: keepme\n")
	rep, err := Config(ConfigOptions{Dir: ws, Locale: "ja", Confirm: true, LocalesDir: loc})
	if err != nil {
		t.Fatalf("confirm overwrite: %v", err)
	}
	if len(rep.Preserved) != 2 {
		t.Errorf("preserved = %v, want source + future_field", rep.Preserved)
	}
	w := ResolveWorkspaceI18n(ws)
	if w.Locale != "ja" || w.Source != "packs/org/i18n/cli" {
		t.Errorf("read-back = %+v, want ja + source preservada", w)
	}
	data := readBytes(t, filepath.Join(ws, "golmet.yaml"))
	if !strings.Contains(string(data), "future_field: keepme") {
		t.Errorf("field futuro deveria ficar intocado: %s", data)
	}
}

// ---- --clear ----

func TestConfigClearRequiresConfirmOnExisting(t *testing.T) {
	ws, _ := configFixture(t)
	writeYAML(t, ws, "golmet.yaml", productHead+"i18n:\n  locale: es\n")
	before := readBytes(t, filepath.Join(ws, "golmet.yaml"))
	_, err := Config(ConfigOptions{Dir: ws, Clear: true})
	if !errors.Is(err, ErrConfigSection) || !strings.Contains(err.Error(), "--clear") {
		t.Fatalf("clear sem confirm = %v, want ErrConfigSection citando --clear", err)
	}
	if got := readBytes(t, filepath.Join(ws, "golmet.yaml")); string(got) != string(before) {
		t.Errorf("recusa de clear deveria deixar o yaml intocado")
	}
}

func TestConfigClearRemovesSectionIdempotently(t *testing.T) {
	ws, _ := configFixture(t)
	writeYAML(t, ws, "golmet.yaml", productHead+"versioning: repo\ni18n:\n  locale: es\n")
	rep, err := Config(ConfigOptions{Dir: ws, Clear: true, Confirm: true})
	if err != nil || !rep.Cleared {
		t.Fatalf("clear = %v, %+v, want Cleared", err, rep)
	}
	if w := ResolveWorkspaceI18n(ws); w != (WorkspaceI18n{}) {
		t.Errorf("pós-clear = %+v, want seção removida", w)
	}
	data := string(readBytes(t, filepath.Join(ws, "golmet.yaml")))
	if !strings.Contains(data, "versioning: repo") || strings.Contains(data, "i18n") {
		t.Errorf("clear não cirúrgico: %s", data)
	}
	// segundo clear = no-op idempotente (Absent)
	rep2, err := Config(ConfigOptions{Dir: ws, Clear: true, Confirm: true})
	if err != nil || !rep2.Absent {
		t.Fatalf("clear repetido = %v, %+v, want Absent", err, rep2)
	}
}

// ---- recusas estruturais ----

func TestConfigRefusalsNothingNoYamlBroken(t *testing.T) {
	ws, _ := configFixture(t)
	if _, err := Config(ConfigOptions{Dir: ws}); !errors.Is(err, ErrConfigNothing) {
		t.Errorf("sem flags = %v, want ErrConfigNothing", err)
	}
	empty := t.TempDir()
	_, err := Config(ConfigOptions{Dir: empty, Locale: "es"})
	if !errors.Is(err, ErrConfigNoYaml) || !strings.Contains(err.Error(), "golmet init") {
		t.Errorf("sem yaml = %v, want ErrConfigNoYaml com remediação golmet init", err)
	}
	broken := t.TempDir()
	writeYAML(t, broken, "golmet.yaml", "i18n: [quebrado\n")
	if _, err := Config(ConfigOptions{Dir: broken, Locale: "es"}); !errors.Is(err, ErrConfigYamlBad) {
		t.Errorf("yaml quebrado = %v, want ErrConfigYamlBad", err)
	}
	scalar := t.TempDir()
	writeYAML(t, scalar, "golmet.yaml", "apenas-um-escalar\n")
	if _, err := Config(ConfigOptions{Dir: scalar, Locale: "es"}); !errors.Is(err, ErrConfigYamlBad) {
		t.Errorf("yaml não-mapping = %v, want ErrConfigYamlBad", err)
	}
}

// ---- preservação cirúrgica: comentários, flow style e vizinhos ----

func TestConfigPreservesCommentsAndNeighbors(t *testing.T) {
	ws, loc := configFixture(t)
	head := "methodology: 1\ncontainer: true\n# a lista de products é canônica da org\nproducts: [FasTo, Groom]\n"
	writeYAML(t, ws, "golmet.yaml", head)
	if _, err := Config(ConfigOptions{Dir: ws, Locale: "es", LocalesDir: loc}); err != nil {
		t.Fatalf("Config: %v", err)
	}
	out := string(readBytes(t, filepath.Join(ws, "golmet.yaml")))
	for _, want := range []string{
		"methodology: 1", "container: true",
		"# a lista de products é canônica da org", "products: [FasTo, Groom]",
		"i18n:", "locale: es",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("round-trip perdeu %q:\n%s", want, out)
		}
	}
	// parsed: as keys vizinhas valem o mesmo antes/depois
	var doc map[string]any
	if err := yaml.Unmarshal(readBytes(t, filepath.Join(ws, "golmet.yaml")), &doc); err != nil {
		t.Fatalf("yaml pós-write ilegível: %v", err)
	}
	if doc["container"] != true {
		t.Errorf("container = %v, want true (tipo preservado)", doc["container"])
	}
	// sem BOM, LF
	if strings.HasPrefix(out, "\uFEFF") {
		t.Errorf("saída com BOM — padrão do kit é UTF-8 sem BOM")
	}
	if strings.Contains(out, "\r") {
		t.Errorf("saída com CR — padrão do kit é LF")
	}
}

func TestConfigEmptyDocumentAnchors(t *testing.T) {
	ws, loc := configFixture(t)
	writeYAML(t, ws, "golmet.yaml", "") // documento vazio
	rep, err := Config(ConfigOptions{Dir: ws, Locale: "es", LocalesDir: loc})
	if err != nil {
		t.Fatalf("documento vazio deveria virar mapping novo: %v", err)
	}
	if rep.Locale != "es" {
		t.Errorf("report = %+v, want es", rep)
	}
}
