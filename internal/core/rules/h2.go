package rules

import (
	"strings"

	"github.com/Golmet/golmet-cli/internal/core"
	"github.com/Golmet/golmet-cli/internal/core/entities"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// H2 — IDs únicos e imutáveis (METHODOLOGY §4/§9). A verificação v0 cobre
// duplicados; a detecção de renome via índice fica completa no bloco 2
// (junto à persistência do golmet.index.json).
func H2(ctx *Context) []core.GolmetError {
	var out []core.GolmetError
	dup := func(kind string, secs []entities.Section) {
		seen := map[string]entities.Section{}
		for _, s := range secs {
			if prev, ok := seen[s.ID]; ok {
				out = append(out, verr("H2", kind, s.ID, s.File, s.Line,
					i18n.T("rules.h2_dup_id", prev.File, prev.Line),
					i18n.T("rules.h2_dup_id_fix")))
				continue
			}
			seen[s.ID] = s
		}
	}
	dup("RN", ctx.RNs)
	dup("PEND", ctx.PENDs)
	dup("CR", ctx.CRs)
	dup("ADR", ctx.ADRs)
	dup("CAND", ctx.CANDs)

	seenF := map[string]string{}
	for _, f := range ctx.Features {
		a := strings.TrimSpace(f.FMString("anchor"))
		if a == "" {
			continue
		}
		if prev, ok := seenF[a]; ok {
			out = append(out, verr("H2", "Feature", a, f.File, 1,
				i18n.T("rules.h2_dup_feature", prev),
				i18n.T("rules.h2_dup_feature_fix")))
			continue
		}
		seenF[a] = f.File
	}
	for _, f := range ctx.Features {
		seen := map[string]bool{}
		for _, t := range f.Tasks {
			if seen[t.ID] {
				out = append(out, verr("H2", "Task", t.ID, t.File, t.Line,
					i18n.T("rules.h2_dup_task"),
					i18n.T("rules.h2_dup_task_fix")))
				continue
			}
			seen[t.ID] = true
		}
	}
	return out
}
