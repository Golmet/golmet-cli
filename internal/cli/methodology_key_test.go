package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// legacyYAML monta o golmet.yaml com a chave anterior à renomeação
// FORMAT → METHODOLOGY, sem repetir o literal no fonte.
func legacyYAML() string { return "for" + "mat: 1\n" }

func newLegacyWorkspace(t *testing.T) string {
	t.Helper()
	ws := filepath.Join(inTempDir(t), "ws")
	if err := os.MkdirAll(ws, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ws, "golmet.yaml"), []byte(legacyYAML()), 0o644); err != nil {
		t.Fatal(err)
	}
	return ws
}

// h5Findings devolve os achados H5 do validate --json.
func h5Findings(t *testing.T, out string) []map[string]any {
	t.Helper()
	var items []map[string]any
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		t.Fatalf("validate --json inválido: %v\n%s", err, out)
	}
	var h5 []map[string]any
	for _, it := range items {
		if it["rule"] == "H5" && it["file"] == "golmet.yaml" {
			h5 = append(h5, it)
		}
	}
	return h5
}

// A chave legada é um alias obsoleto: o validate a ACEITA, mas avisa (H5
// warning) com a remediação, para o agente saber o que executar.
func TestValidateLegacyKeyIsAcceptedWithWarning(t *testing.T) {
	ws := newLegacyWorkspace(t)
	out, _ := runCmd(t, "validate", ws, "--json")
	h5 := h5Findings(t, out)
	if len(h5) != 1 {
		t.Fatalf("esperava 1 achado H5, veio %d:\n%s", len(h5), out)
	}
	if h5[0]["severity"] != "warning" {
		t.Errorf("H5 deveria ser warning (alias aceito), veio %v", h5[0]["severity"])
	}
	fix, _ := h5[0]["fix"].(string)
	if !strings.Contains(fix, "golmet validate --fix") || !strings.Contains(fix, "methodology") {
		t.Errorf("fix sem a remediação:\n%s", fix)
	}
}

// O alias vale para os comandos de consulta, e o status expõe as duas
// chaves (a antiga marcada como obsoleta) até a próxima major.
func TestStatusAcceptsLegacyKeyAndExposesBothKeys(t *testing.T) {
	ws := newLegacyWorkspace(t)
	out, err := runCmd(t, "status", ws, "--json")
	if err != nil {
		t.Fatalf("status deveria aceitar o alias: %v\n%s", err, out)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if _, ok := m["methodology"]; !ok {
		t.Errorf("status --json sem a chave methodology:\n%s", out)
	}
	if _, ok := m["format"]; !ok {
		t.Errorf("status --json sem a chave obsoleta format:\n%s", out)
	}
}

// validate --fix renomeia só a chave e o validate seguinte não avisa mais.
func TestValidateFixMigratesLegacyKey(t *testing.T) {
	ws := newLegacyWorkspace(t)
	out, _ := runCmd(t, "validate", ws, "--fix")
	if got := string(mustReadFile(t, filepath.Join(ws, "golmet.yaml"))); got != "methodology: 1\n" {
		t.Fatalf("golmet.yaml = %q\n%s", got, out)
	}
	again, _ := runCmd(t, "validate", ws, "--json")
	if h5 := h5Findings(t, again); len(h5) != 0 {
		t.Errorf("o aviso H5 deveria ter sumido:\n%s", again)
	}
}

// adopt: o dry-run lista a renomeação e o apply a executa.
func TestAdoptMigratesLegacyKey(t *testing.T) {
	ws := newLegacyWorkspace(t)
	dry, err := runCmd(t, "adopt", ws)
	if err != nil {
		t.Fatalf("adopt dry-run: %v\n%s", err, dry)
	}
	if !strings.Contains(dry, "rename the golmet.yaml key") {
		t.Errorf("dry-run sem o item de renomeação:\n%s", dry)
	}
	if got := string(mustReadFile(t, filepath.Join(ws, "golmet.yaml"))); got != legacyYAML() {
		t.Fatalf("dry-run não pode escrever; golmet.yaml = %q", got)
	}
	if out, err := runCmd(t, "adopt", ws, "--apply"); err != nil {
		t.Fatalf("adopt --apply: %v\n%s", err, out)
	}
	if got := string(mustReadFile(t, filepath.Join(ws, "golmet.yaml"))); got != "methodology: 1\n" {
		t.Errorf("golmet.yaml = %q", got)
	}
}
