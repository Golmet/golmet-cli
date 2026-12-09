// Pins de regressão do gm-dev-waves: as strings que as fixtures de eval
// (e o overlay engine-side) casam literalmente. O golden protege contra
// mudança acidental, mas um refresh manual de golden poderia derrubá-las
// sem ruído — este teste assera a PRESENÇA no corpo renderizado,
// independente do golden.
package content

import (
	"io/fs"
	"strings"
	"testing"
)

func TestGMDevWavesRegressionStrings(t *testing.T) {
	regData, err := fs.ReadFile(coreFS(t), "registry.yaml")
	if err != nil {
		t.Fatalf("registry.yaml ilegível: %v", err)
	}
	reg := ParseRegistry(string(regData))
	rendered, missing := Render(coreFS(t), reg, "opencode")
	if len(missing) != 0 {
		t.Fatalf("itens sem corpo: %v", missing)
	}

	var body string
	found := false
	for _, r := range rendered {
		if r.Rel == "skills/gm-dev-waves/SKILL.md" {
			body, found = r.Content, true
			break
		}
	}
	if !found {
		t.Fatalf("gm-dev-waves não renderizado (esperado skills/gm-dev-waves/SKILL.md)")
	}

	pins := []string{
		"Bolt 0 — verified skeleton",
		"end-to-end SMOKE",
		"review-each-task",
		"continue-waves",
		"bolt 0:",
		"IMP-015",
	}
	for _, pin := range pins {
		if !strings.Contains(body, pin) {
			t.Errorf("string de regressão ausente no corpo renderizado do gm-dev-waves: %q", pin)
		}
	}
}
