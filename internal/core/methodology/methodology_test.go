package methodology

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Golmet/golmet-cli/internal/core/frontmatter"
)

func fields(t *testing.T, yaml string) map[string]frontmatter.Value {
	t.Helper()
	f, err := frontmatter.ParseBlock(yaml)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return f
}

// legacyKey monta o YAML com a chave antiga sem repetir o literal no fonte.
func legacyKey(v string) string { return LegacyKey + ": " + v + "\n" }

func TestRead(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		want State
		ver  string
	}{
		{"ok", "methodology: 1\n", OK, "1"},
		{"unsupported", "methodology: 2\n", Unsupported, "2"},
		{"legacy", legacyKey("1"), Legacy, "1"},
		{"legacy other version", legacyKey("2"), Unsupported, "2"},
		{"both prefers methodology", "methodology: 1\n" + legacyKey("1"), OK, "1"},
		{"missing", "container: true\n", Missing, ""},
	}
	for _, c := range cases {
		got := Read(fields(t, c.yaml))
		if got.State != c.want || got.Version != c.ver {
			t.Errorf("%s: got %+v, want state=%v version=%q", c.name, got, c.want, c.ver)
		}
	}
}

func TestAccepted(t *testing.T) {
	for st, want := range map[State]bool{OK: true, Legacy: true, Missing: false, Unsupported: false} {
		if got := (Result{State: st}).Accepted(); got != want {
			t.Errorf("Accepted(%v) = %v, want %v", st, got, want)
		}
	}
}

func TestMigrateYAML(t *testing.T) {
	src := "# header\n" + LegacyKey + ": 1   # versão\ncontainer: true\nformat_note: keep\n"
	out, changed := MigrateYAML(src)
	if !changed {
		t.Fatal("expected a change")
	}
	want := "# header\nmethodology: 1   # versão\ncontainer: true\nformat_note: keep\n"
	if out != want {
		t.Errorf("got %q want %q", out, want)
	}
	if _, again := MigrateYAML(out); again {
		t.Error("migration must be idempotent")
	}
	if _, ch := MigrateYAML("methodology: 1\n" + legacyKey("1")); ch {
		t.Error("must not migrate when methodology already exists")
	}
}

func TestMigrateFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "golmet.yaml")
	if err := os.WriteFile(p, []byte(legacyKey("1")), 0o644); err != nil {
		t.Fatal(err)
	}
	changed, err := MigrateFile(p)
	if err != nil || !changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	b, _ := os.ReadFile(p)
	if string(b) != "methodology: 1\n" {
		t.Errorf("got %q", b)
	}
}
