package rules

import (
	"github.com/Golmet/golmet-cli/internal/core"
	"github.com/Golmet/golmet-cli/internal/core/evidence"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// S4 — Evidência legada sem hash (METHODOLOGY §5/§9) — AVISO permanente
// até o refresh para a forma canônica [caminho:linha @hash].
func S4(ctx *Context) []core.GolmetError {
	var out []core.GolmetError
	for _, f := range ctx.EvidenceAll {
		if f.Kind != evidence.KindLegacy {
			continue
		}
		out = append(out, warn("S4", "Evidence", "", f.File, f.Line,
			i18n.T("rules.s4_msg", f.Ev.Path, f.Ev.Line),
			i18n.T("rules.s4_fix")))
	}
	return out
}
