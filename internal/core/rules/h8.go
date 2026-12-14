package rules

import (
	"github.com/Golmet/golmet-cli/internal/core"
	"github.com/Golmet/golmet-cli/internal/core/indexstate"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// H8 — ADR aceito é imutável: hash de seção ≠ índice = erro (§7.8/§9).
// Requer golmet.index.json com secao_hash gravada (sem índice, o v0 pula).
// Hash = SHA-256 das linhas originais da seção (RawLines) — normalização
// canônica em indexstate.SectionHash, a MESMA que o writer do índice usa.
func H8(ctx *Context) []core.GolmetError {
	if ctx.Index == nil {
		return nil
	}
	var out []core.GolmetError
	for _, s := range ctx.ADRs {
		st := stateOf(s, "proposed")
		if st != "accepted" && st != "superseded" {
			continue
		}
		stored := ctx.Index.SecaoHashOf("adr", s.ID)
		if stored == "" {
			continue
		}
		cur := indexstate.SectionHash(s.RawLines)
		if cur != stored {
			out = append(out, verr("H8", "ADR", s.ID, s.File, s.Line,
				i18n.T("rules.h8_msg"),
				i18n.T("rules.h8_fix")))
		}
	}
	return out
}
