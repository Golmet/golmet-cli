package core

import "testing"

// TestNormalizeSeverity — vocabulário canônico lowercase (IMP-PLANO-3):
// labels canônicos passam intactos; aliases legados (casing/curtos)
// normalizam; desconhecido = vazio (severidade nunca é inventada).
func TestNormalizeSeverity(t *testing.T) {
	cases := []struct {
		in   string
		want Severity
	}{
		{"error", SeverityError},
		{"warning", SeverityWarning},
		{"info", SeverityInfo},
		// casing legado (skills gm-decision-audit e similares)
		{"Error", SeverityError},
		{"WARNING", SeverityWarning},
		{"Info", SeverityInfo},
		// variantes curtas
		{"err", SeverityError},
		{"warn", SeverityWarning},
		{"  error  ", SeverityError}, // trim
		{"", ""},
		{"critical", ""},
		{"fatal", ""},
	}
	for _, c := range cases {
		if got := NormalizeSeverity(c.in); got != c.want {
			t.Errorf("NormalizeSeverity(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	// o vocabulário canônico é exatamente lowercase
	if SeverityError != "error" || SeverityWarning != "warning" || SeverityInfo != "info" {
		t.Errorf("constantes de severidade fora do vocabulário canônico lowercase")
	}
}
