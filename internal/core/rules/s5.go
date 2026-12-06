package rules

import (
	"github.com/Golmet/golmet-cli/internal/core"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// S5 — Capacidade kit.jev/kit.graph declarada e ausente no ambiente
// (METHODOLOGY §9/§10, DR-015/016). v0 nunca detecta essas capacidades —
// emite AVISO com remediação.
func S5(ctx *Context) []core.GolmetError {
	skills := readSkills(ctx.Root)
	if len(skills) == 0 {
		return nil
	}
	var out []core.GolmetError
	for _, sk := range skills {
		for _, r := range sk.requires {
			var fix string
			switch r {
			case "kit.jev":
				fix = i18n.T("rules.s5_jev_fix")
			case "kit.graph":
				fix = i18n.T("rules.s5_graph_fix")
			default:
				continue
			}
			out = append(out, warn("S5", "Skill", sk.name, sk.file, 1,
				i18n.T("rules.s5_missing", r), fix))
		}
	}
	return out
}
