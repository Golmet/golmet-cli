package eval

import (
	"testing"

	"github.com/Golmet/golmet-cli/internal/i18n"
)

// TestCheckDetailsReflectOutcome - o detail do relatório deve refletir o
// resultado real: detail de sucesso quando o check passa, detail de falha
// quando falha. Regressão do bug em que o detail de falha hardcoded
// aparecia também em checks PASS (relatório contradizendo o status).
func TestCheckDetailsReflectOutcome(t *testing.T) {
	ws := t.TempDir()
	writeFixture(t, ws, "doc.md", "---\ntitulo: \"X: Y\"\n---\n\n## Seção Alvo\n\nalpha beta\n")

	// contains passando → detail de sucesso
	r := runOne(t, ws, Check{Type: "contains", Path: "doc.md", Pattern: "alpha beta"})
	if r.Status != StatusPass || r.Detail != i18n.T("eval.pattern_found", "alpha beta", "doc.md") {
		t.Errorf("contains pass = %+v", r)
	}
	// contains falhando → detail de falha (texto intacto)
	r = runOne(t, ws, Check{Type: "contains", Path: "doc.md", Pattern: "INEXISTENTE"})
	if r.Status != StatusFail || r.Detail != i18n.T("eval.pattern_not_found", "INEXISTENTE", "doc.md") {
		t.Errorf("contains fail = %+v", r)
	}
	// not_contains passando (padrão ausente) → detail de sucesso
	r = runOne(t, ws, Check{Type: "not_contains", Path: "doc.md", Pattern: "INEXISTENTE"})
	if r.Status != StatusPass || r.Detail != i18n.T("eval.pattern_forbidden_not_found", "doc.md") {
		t.Errorf("not_contains pass = %+v", r)
	}
	// not_contains falhando (padrão presente) → detail de falha
	r = runOne(t, ws, Check{Type: "not_contains", Path: "doc.md", Pattern: "alpha beta"})
	if r.Status != StatusFail || r.Detail != i18n.T("eval.pattern_forbidden_found", "alpha beta", "doc.md") {
		t.Errorf("not_contains fail = %+v", r)
	}
	// file_exists passando → detail de sucesso
	r = runOne(t, ws, Check{Type: "file_exists", Path: "doc.md"})
	if r.Status != StatusPass || r.Detail != i18n.T("eval.file_present", "doc.md") {
		t.Errorf("file_exists pass = %+v", r)
	}
	// section_exists passando → detail de sucesso
	r = runOne(t, ws, Check{Type: "section_exists", Path: "doc.md", Section: "## Seção Alvo"})
	if r.Status != StatusPass || r.Detail != i18n.T("eval.section_present", "## Seção Alvo", "doc.md") {
		t.Errorf("section_exists pass = %+v", r)
	}
	// section_order passando → detail de sucesso
	r = runOne(t, ws, Check{Type: "section_order", Path: "doc.md", Sections: []string{"## Seção Alvo"}})
	if r.Status != StatusPass || r.Detail != i18n.T("eval.sections_in_order", 1) {
		t.Errorf("section_order pass = %+v", r)
	}
	// no_todos passando → detail de sucesso
	r = runOne(t, ws, Check{Type: "no_todos", Path: "doc.md", Patterns: []string{"TODO", "FIXME"}})
	if r.Status != StatusPass || r.Detail != i18n.T("eval.no_markers_monitored", 2) {
		t.Errorf("no_todos pass = %+v", r)
	}
	// not_file_exists passando (arquivo ausente) → detail de sucesso
	r = runOne(t, ws, Check{Type: "not_file_exists", Path: "ausente.md"})
	if r.Status != StatusPass || r.Detail != i18n.T("eval.file_absent_correct", "ausente.md") {
		t.Errorf("not_file_exists pass = %+v", r)
	}
	// frontmatter_valid passando → detail de sucesso
	r = runOne(t, ws, Check{Type: "frontmatter_valid", Path: "doc.md"})
	if r.Status != StatusPass || r.Detail != i18n.T("eval.frontmatter_present") {
		t.Errorf("frontmatter_valid pass = %+v", r)
	}
}
