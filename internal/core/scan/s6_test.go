package scan

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// propFixture clona o workspace válido e deposita um PROPAGATION_STATUS.md
// com o conteúdo dado (path canônico quality/).
func propFixture(t *testing.T, content string) string {
	t.Helper()
	ws := t.TempDir()
	copyDir(t, filepath.Join(testdata, "valid-workspace"), ws)
	os.MkdirAll(filepath.Join(ws, "quality"), 0o755)
	os.WriteFile(filepath.Join(ws, "quality", "PROPAGATION_STATUS.md"), []byte(content), 0o644)
	return ws
}

// TestS6PropagationPending — IMP-PLANO-7: validate emite o warning padrão
// quando o módulo tem pendência de propagação registrada (hoje só
// aparecia se o guard rodasse explicitamente). Um finding por workspace,
// com fix apontando para o gm-cr-propagation-guard.
func TestS6PropagationPending(t *testing.T) {
	ws := propFixture(t, `---
project: MEUAPP
module: propagation-status
status: draft
---

# Propagation Status - MeuApp

> Atualizado em: 20/12/2026

## Pending

| RN | CR | Artefatos Stale | Detectado em |
|---|---|---|---|
| RN-001 | CR-007 | ARCHITECTURE, GLOSSARY | 15/12/2026 |
| RN-011 | CR-007 | ARCHITECTURE | 15/12/2026 |

## Resolved

| RN | CR | Artefato | Detectado em | Resolvido em |
|---|---|---|---|---|
| RN-001 | CR-006 | UI_SPEC | 10/12/2026 | 12/12/2026 |
`)
	res, err := Run(ws, Options{})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	var s6 []GolmetError
	for _, w := range res.Warnings {
		if w.Rule == "S6" {
			s6 = append(s6, w)
		}
	}
	if len(s6) != 1 {
		t.Fatalf("warnings S6 = %d, want 1 (exatamente um finding por workspace)", len(s6))
	}
	f := s6[0]
	if f.Entity != "Propagation" || f.Severity != severityWarning {
		t.Errorf("finding = %+v, want Entity Propagation / severity warning", f)
	}
	if f.File != "quality/PROPAGATION_STATUS.md" || f.Line == 0 {
		t.Errorf("file/line = %s:%d, want quality/PROPAGATION_STATUS.md com linha da 1ª pendente", f.File, f.Line)
	}
	if !strings.Contains(f.Message, "2") || !strings.Contains(f.Message, "CR-007") {
		t.Errorf("message = %q, want contagem 2 e o ID amostrado CR-007", f.Message)
	}
	if !strings.Contains(f.Fix, "gm-cr-propagation-guard") {
		t.Errorf("fix = %q, want a skill canônica gm-cr-propagation-guard", f.Fix)
	}
}

// TestS6ResolvedOnlySilent — seção Resolvidos não é pendência: zero ruído.
func TestS6ResolvedOnlySilent(t *testing.T) {
	ws := propFixture(t, `# Propagation Status

## Resolvidos

| RN | CR | Artefato | Detectado em | Resolvido em |
|---|---|---|---|---|
| RN-001 | CR-006 | UI_SPEC | 10/12/2026 | 12/12/2026 |
`)
	res, err := Run(ws, Options{})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	for _, w := range res.Warnings {
		if w.Rule == "S6" {
			t.Errorf("S6 disparou com só resolvidos: %+v", w)
		}
	}
}

// TestS6ResolvedAnchoredHeaderSilent — cabeçalho com âncora de resolvido
// ("Resolved pendings", "Pendências resolvidas") não abre seção pendente,
// mesmo contendo linhas com IDs (achado Baixo do review pré-PR).
func TestS6ResolvedAnchoredHeaderSilent(t *testing.T) {
	ws := propFixture(t, `# Propagation Status

## Resolved pendings

| RN | CR | Artefato | Detectado em | Resolvido em |
|---|---|---|---|---|
| RN-001 | CR-006 | UI_SPEC | 10/12/2026 | 12/12/2026 |

## Pendências resolvidas (sprint 49)

| RN-002 | CR-006 | API_CONTRACTS | 11/12/2026 | 13/12/2026 |
`)
	res, err := Run(ws, Options{})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	for _, w := range res.Warnings {
		if w.Rule == "S6" {
			t.Errorf("S6 disparou com headers ancorados em resolvido: %+v", w)
		}
	}
}

// TestS6AbsentFileSilent — sem PROPAGATION_STATUS.md = zero ruído.
func TestS6AbsentFileSilent(t *testing.T) {
	ws := t.TempDir()
	copyDir(t, filepath.Join(testdata, "valid-workspace"), ws)
	res, err := Run(ws, Options{})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	for _, w := range res.Warnings {
		if w.Rule == "S6" {
			t.Errorf("S6 disparou sem o arquivo: %+v", w)
		}
	}
}

// TestS6FallbackRootPath — layout pré-IMP-011 (arquivo na raiz) também ecoa.
func TestS6FallbackRootPath(t *testing.T) {
	ws := t.TempDir()
	copyDir(t, filepath.Join(testdata, "valid-workspace"), ws)
	os.WriteFile(filepath.Join(ws, "PROPAGATION_STATUS.md"), []byte(
		"# Propagation Status\n\n## Entradas pendentes\n\n| CR | RNs afetadas | Aprovado em | Downstream verificado | Status |\n|----|--------------|-------------|----------------------|--------|\n| CR-001 | RN-003 | 15/12/2026 | specs/UI_SPEC.md | pendente |\n"), 0o644)
	res, err := Run(ws, Options{})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	found := false
	for _, w := range res.Warnings {
		if w.Rule == "S6" {
			found = true
			if w.File != "PROPAGATION_STATUS.md" {
				t.Errorf("file = %q, want o fallback raiz", w.File)
			}
		}
	}
	if !found {
		t.Fatal("S6 não ecoou a pendência no layout raiz (fallback IMP-011)")
	}
}
