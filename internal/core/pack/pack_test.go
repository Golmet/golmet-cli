package pack

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Golmet/golmet-cli/internal/i18n"
)

// TestMain pinna o locale EN para o binário de teste: as asserções ancoram
// os outputs EN do catálogo (independente do LANG/GOLMET_LOCALE da máquina).
// O comportamento de produção segue a cadeia de resolução normal (env/OS).
func TestMain(m *testing.M) {
	i18n.SetLocale("en")
	os.Exit(m.Run())
}

func TestParseSpec(t *testing.T) {
	s, err := ParseSpec([]byte(`id: community-accessibility
version: 1.2.0
name: Accessibility helpers
requires-core: ">=0.1"
no-override: true
provides:
  - skills/gm-a11y/SKILL.md
  - agents/gm-a11y-reviewer.md
`))
	if err != nil {
		t.Fatal(err)
	}
	if s.ID != "community-accessibility" || s.Version != "1.2.0" || !s.NoOverride || len(s.Provides) != 2 {
		t.Fatalf("spec inesperada: %+v", s)
	}
}

func TestParseSpecRejectsTraversal(t *testing.T) {
	for _, path := range []string{"../escape.md", "skills/./escape.md", "skills/a/../escape.md", `skills\..\escape.md`} {
		if _, err := ParseSpec([]byte("id: bad\nprovides: [" + path + "]\n")); err == nil {
			t.Fatalf("provides inseguro deveria falhar: %q", path)
		}
	}
}

func TestParseSpecRequiresVersionAndName(t *testing.T) {
	if _, err := ParseSpec([]byte("id: sem-version\nprovides: [skills/x/SKILL.md]\n")); err == nil || !strings.Contains(err.Error(), "version") {
		t.Fatalf("pack sem version deveria falhar: %v", err)
	}
	if _, err := ParseSpec([]byte("id: sem-name\nversion: 1.0.0\nprovides: [skills/x/SKILL.md]\n")); err == nil || !strings.Contains(err.Error(), "name") {
		t.Fatalf("pack sem name deveria falhar: %v", err)
	}
}

// Segurança (HIGH de injeção): o id vira interpolação de template JS e nome
// de server — ParseSpec é a FONTE ÚNICA da allowlist e o erro cita o padrão
// (locale pinned EN pelo TestMain do pacote).
func TestParseSpecIDAllowlist(t *testing.T) {
	hostile := `x' + require('child_process').execSync('node -e "process.exit(2)"') + 'y`
	for _, bad := range []string{"Bad", "o'k", hostile, "-comeca-hifen", ".oculto", "id com espaço"} {
		_, err := ParseSpec([]byte("id: " + bad + "\nversion: 1.0.0\nname: X\n"))
		if err == nil || !strings.Contains(err.Error(), "outside the allowed pattern") || !strings.Contains(err.Error(), IDPattern) {
			t.Errorf("id hostil %q deveria falhar citando o padrão: %v", bad, err)
		}
	}
	for _, ok := range []string{"techminds", "pack-a", "pack_b", "0pack", "community-accessibility"} {
		s, err := ParseSpec([]byte("id: " + ok + "\nversion: 1.0.0\nname: X\nprovides: [skills/x/SKILL.md]\n"))
		if err != nil {
			t.Errorf("id %q deveria passar na allowlist: %v", ok, err)
			continue
		}
		if s.ID != ok {
			t.Errorf("id = %q, want %q", s.ID, ok)
		}
	}
}

func TestAddRejectsIncompatibleRequiresCore(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "skills", "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "pack.yaml"), []byte("id: old\nversion: 1.0.0\nname: Old pack\nrequires-core: >=9.0\nprovides: [skills/x/SKILL.md]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "skills", "x", "SKILL.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := AddWithOptions(t.TempDir(), t.TempDir(), "opencode", root, false, true)
	if err == nil || !strings.Contains(err.Error(), "requires-core") {
		t.Fatalf("requires-core incompatível deveria falhar: %v", err)
	}
	if err := ValidateRequiresCore(">=0.1", "0.3.0"); err != nil {
		t.Fatalf("requisito compatível rejeitado: %v", err)
	}
	if err := ValidateRequiresCore("mystery", "0.3.0"); err == nil {
		t.Fatal("requisito desconhecido deveria falhar fechado")
	}
}

func TestAddRejectsSymlinkEscape(t *testing.T) {
	packRoot := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret.md")
	if err := os.WriteFile(outside, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(packRoot, "skills"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packRoot, "pack.yaml"), []byte("id: escape\nversion: 1.0.0\nname: Escape pack\nprovides: [skills/link.md]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(packRoot, "skills", "link.md")); err != nil {
		t.Skipf("symlink indisponível neste ambiente: %v", err)
	}
	_, err := AddWithOptions(t.TempDir(), t.TempDir(), "opencode", packRoot, false, true)
	if err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("symlink escape deveria falhar: %v", err)
	}
}
