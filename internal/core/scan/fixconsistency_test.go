package scan

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Golmet/golmet-cli/internal/core"
)

// TestFindingsCarryFix — consistência de remediação (IMP-PLANO-6): todo
// finding `error`/`warning` do motor validate nasce com `fix` não-vazio e
// a severidade dentro do vocabulário canônico lowercase (IMP-PLANO-3).
// Corre sobre TODOS os fixtures do testdata (workspace válido + violações
// H1–H10/S1–S6 + novos fixtures caem aqui automaticamente ao nascer com
// golmet.yaml) — "nada cai em silêncio": apontar sem remediação = falha de
// CI. Findings `info` podem omitir o fix (nunca mudam veredito).
func TestFindingsCarryFix(t *testing.T) {
	entries, err := os.ReadDir(testdata)
	if err != nil {
		t.Fatalf("testdata ilegível: %v", err)
	}
	workspaces := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		ws := filepath.Join(testdata, e.Name())
		if _, statErr := os.Stat(filepath.Join(ws, "golmet.yaml")); statErr != nil {
			continue // não é workspace (fixture auxiliar)
		}
		workspaces++
		res, rerr := Run(ws, Options{})
		if rerr != nil {
			t.Fatalf("%s: Run: %v", e.Name(), rerr)
		}
		for _, f := range append(append([]core.GolmetError{}, res.Errors...), res.Warnings...) {
			if f.Severity != core.SeverityError && f.Severity != core.SeverityWarning {
				t.Errorf("%s: severidade %q fora do vocabulário canônico (error|warning) — regra %s", e.Name(), f.Severity, f.Rule)
			}
			if strings.TrimSpace(f.Fix) == "" {
				t.Errorf("%s: finding [%s] %s em %s nasceu com fix vazio", e.Name(), f.Severity, f.Rule, f.File)
			}
		}
	}
	if workspaces == 0 {
		t.Fatal("nenhum workspace com golmet.yaml no testdata — varredura não enxergou os fixtures")
	}

	// contexto container (C1) — construtor de findings fora da gramática
	// de produto; sintetiza a declaração quebrada (produto sem dir).
	cws := t.TempDir()
	os.WriteFile(filepath.Join(cws, "golmet.yaml"),
		[]byte("format: 1\ncontainer: true\nproducts: [fantasma]\n"), 0o644)
	res, rerr := Run(cws, Options{})
	if rerr != nil {
		t.Fatalf("container Run: %v", rerr)
	}
	c1 := 0
	for _, f := range res.Errors {
		if f.Severity != core.SeverityError {
			t.Errorf("container: severidade %q fora do vocabulário canônico", f.Severity)
		}
		if strings.TrimSpace(f.Fix) == "" {
			t.Errorf("container: finding [%s] %s nasceu com fix vazio", f.Severity, f.Rule)
		}
		if f.Rule == "C1" {
			c1++
		}
	}
	if c1 == 0 {
		t.Fatalf("container fixture deveria produzir C1 (produto declarado sem dir): %+v", res.Errors)
	}
}
