// fullprofile_test.go — DetectFullProfiles: FULL ativo = manifest de
// conteúdo com Version no CONFIG ROOT do engine (a fonte que o materialize
// escreve). Manifest ausente/sem version = sem FULL; ilegível = erro
// fail-closed. A detecção nunca recebe o workspace — o manifest da zona
// .golmet/ do workspace é do subset minimum (update.Install/scaffold
// gravam version lá sem FULL nenhum; ler seria auto-detecção falsa).
package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectFullProfiles(t *testing.T) {
	home := t.TempDir()

	// home limpo → nenhum FULL (manifest ausente → nil, nil do leitor)
	ps, err := DetectFullProfiles(home)
	if err != nil {
		t.Fatalf("home limpo: %v", err)
	}
	if len(ps) != 0 {
		t.Errorf("home limpo deveria não ter FULL ativo: %+v", ps)
	}

	// manifest de conteúdo com Version no config root do opencode → detectado
	ocGolmet := filepath.Join(home, ".config", "opencode", ".golmet")
	if err := os.MkdirAll(ocGolmet, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ocGolmet, "manifest.json"),
		[]byte(`{"version":"1.0.0","updated_at":"2026-01-01T00:00:00Z","layers":{},"files":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	ps, err = DetectFullProfiles(home)
	if err != nil {
		t.Fatalf("com FULL no opencode: %v", err)
	}
	if len(ps) != 1 || ps[0].Engine != "opencode" || ps[0].KitVersion != "1.0.0" {
		t.Errorf("FULL do opencode não detectado: %+v", ps)
	}
	if want := filepath.Join(home, ".config", "opencode"); ps[0].ConfigRoot != want {
		t.Errorf("config root = %q, want %q", ps[0].ConfigRoot, want)
	}

	// manifest SEM version (scaffold vazio) → não é FULL
	claudeGolmet := filepath.Join(home, ".claude", ".golmet")
	if err := os.MkdirAll(claudeGolmet, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(claudeGolmet, "manifest.json"),
		[]byte(`{"version":"","updated_at":"x","layers":{},"files":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	ps, err = DetectFullProfiles(home)
	if err != nil {
		t.Fatalf("manifest sem version: %v", err)
	}
	if len(ps) != 1 || ps[0].Engine != "opencode" {
		t.Errorf("manifest sem version não deveria provar FULL: %+v", ps)
	}

	// manifest ILEGÍVEL → erro (fail-closed — o caller não adivinha)
	if err := os.WriteFile(filepath.Join(claudeGolmet, "manifest.json"),
		[]byte(`{ não sou json`), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = DetectFullProfiles(home)
	if err == nil {
		t.Errorf("manifest ilegível deveria falhar (fail-closed)")
	} else if !strings.Contains(err.Error(), "claude-code") {
		t.Errorf("erro sem o engine no contexto: %v", err)
	}
}
