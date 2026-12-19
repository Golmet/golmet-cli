package lint

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestFindingsCarryFix — consistência de remediação (IMP-PLANO-6): todo
// finding `error`/`warning` do lint nasce com `fix` não-vazio e a
// severidade dentro do vocabulário canônico lowercase (IMP-PLANO-3).
// Corre o lint sobre o PRÓPRIO repo (kit mode — o mesmo sweep do CI) —
// "nada cai em silêncio": apontar sem remediação acionável = falha de CI.
func TestFindingsCarryFix(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatalf("raiz do repo: %v", err)
	}
	rep, rerr := Run(Options{Workspace: root, EngineID: "opencode", Home: t.TempDir()})
	if rerr != nil {
		t.Fatalf("Run: %v", rerr)
	}
	for _, f := range rep.Findings {
		if f.Severity != "error" && f.Severity != "warning" {
			t.Errorf("severidade %q fora do vocabulário canônico (error|warning) — check %s (%s)", f.Severity, f.Check, f.File)
		}
		if strings.TrimSpace(f.Fix) == "" {
			t.Errorf("finding [%s] %s em %s nasceu com fix vazio", f.Severity, f.Check, f.File)
		}
	}
}
