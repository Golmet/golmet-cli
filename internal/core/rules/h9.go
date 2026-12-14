package rules

import (
	"strings"

	"github.com/Golmet/golmet-cli/internal/core"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// H9 — Spec stale DEVE carregar reason: CR-XXX (METHODOLOGY §7.7/§9).
func H9(ctx *Context) []core.GolmetError {
	var out []core.GolmetError
	for _, sp := range ctx.Specs {
		if sp.Dir == nil || strings.ToLower(sp.Dir.State) != "stale" {
			continue
		}
		if sp.Dir.Reason == "" || !strings.HasPrefix(sp.Dir.Reason, "CR-") {
			out = append(out, verr("H9", "Spec", sp.ID, sp.File, sp.Dir.Line,
				i18n.T("rules.h9_msg"),
				i18n.T("rules.h9_fix")))
		}
	}
	return out
}
