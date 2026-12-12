package rules

import (
	"github.com/Golmet/golmet-cli/internal/core"
	"github.com/Golmet/golmet-cli/internal/core/evidence"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// H4 — RN active exige ≥1 evidência parseável na seção (METHODOLOGY §7.2/§9).
// Com --tolerant degrada para aviso com worklist.
func H4(ctx *Context) []core.GolmetError {
	var out []core.GolmetError
	for _, s := range ctx.RNs {
		if stateOf(s, "draft") != "active" {
			continue
		}
		has := false
		for _, f := range evidence.Scan(s.File, s.Lines) {
			if f.Kind == evidence.KindCanonical {
				has = true
				break
			}
		}
		if has {
			continue
		}
		sev := core.SeverityError
		suffix := ""
		if ctx.Tolerant {
			sev = core.SeverityWarning
			suffix = i18n.T("rules.tolerant_suffix")
		}
		out = append(out, core.GolmetError{Rule: "H4", Entity: "RN", ID: s.ID,
			File: s.File, Line: s.Line, Severity: sev,
			Message: i18n.T("rules.h4_no_evidence") + suffix,
			Fix:     i18n.T("rules.h4_fix")})
	}
	return out
}
