package rules

import (
	"strings"

	"github.com/Golmet/golmet-cli/internal/core"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// S1 — CR implemented com Spec stale = propagação devedora
// (METHODOLOGY §7.4/§9 — tolerada por prática, reportada como AVISO).
func S1(ctx *Context) []core.GolmetError {
	var staleFiles []string
	linked := map[string][]string{}
	for _, sp := range ctx.Specs {
		if sp.Dir == nil || strings.ToLower(sp.Dir.State) != "stale" {
			continue
		}
		staleFiles = append(staleFiles, sp.File)
		if sp.Dir.Reason != "" {
			linked[sp.Dir.Reason] = append(linked[sp.Dir.Reason], sp.File)
		}
	}
	if len(staleFiles) == 0 {
		return nil
	}
	var out []core.GolmetError
	for _, cr := range ctx.CRs {
		if stateOf(cr, "pending") != "implemented" {
			continue
		}
		msg := i18n.T("rules.s1_msg")
		if ls := linked[cr.ID]; len(ls) > 0 {
			msg += ": " + strings.Join(ls, ", ")
		} else {
			msg += i18n.T("rules.s1_stale_count", len(staleFiles))
		}
		out = append(out, warn("S1", "CR", cr.ID, cr.File, cr.Line, msg,
			i18n.T("rules.s1_fix")))
	}
	return out
}
