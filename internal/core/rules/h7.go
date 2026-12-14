package rules

import (
	"github.com/Golmet/golmet-cli/internal/core"
	"github.com/Golmet/golmet-cli/internal/core/evidence"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// H7 — Toda evidência DEVE parsear; hash resolve em exatamente 1 repo
// do charter §1 (METHODOLOGY §5/§9). Com --tolerant degrada para aviso com
// worklist; sem git disponível degrada com aviso S-level.
func H7(ctx *Context) []core.GolmetError {
	var out []core.GolmetError
	emit := func(f evidence.Finding, hash, msg, fix string) {
		sev := core.SeverityError
		if ctx.Tolerant {
			sev = core.SeverityWarning
			msg += i18n.T("rules.h7_tolerant_suffix")
		}
		out = append(out, core.GolmetError{Rule: "H7", Entity: "Evidence", ID: hash,
			File: f.File, Line: f.Line, Severity: sev, Message: msg, Fix: fix})
	}
	for _, f := range ctx.EvidenceAll {
		switch f.Kind {
		case evidence.KindMalformed:
			emit(f, "",
				i18n.T("rules.h7_malformed", f.Ev.Path, f.Ev.Line, f.Ev.Hash),
				i18n.T("rules.h7_malformed_fix"))
		case evidence.KindCanonical:
			if ctx.Git == nil || !ctx.Git.Available() {
				emit(f, f.Ev.Hash,
					i18n.T("rules.h7_git_unavailable", f.Ev.Hash),
					i18n.T("rules.h7_git_unavailable_fix"))
				continue
			}
			n, _ := ctx.Resolver().Resolve(f.Ev.Hash)
			switch {
			case len(ctx.Repos) == 0:
				emit(f, f.Ev.Hash,
					i18n.T("rules.h7_no_repos", f.Ev.Hash),
					i18n.T("rules.h7_no_repos_fix"))
			case n == 0:
				emit(f, f.Ev.Hash,
					i18n.T("rules.h7_hash_unresolved", f.Ev.Hash),
					i18n.T("rules.h7_hash_unresolved_fix"))
			case n > 1:
				emit(f, f.Ev.Hash,
					i18n.T("rules.h7_hash_ambiguous", f.Ev.Hash),
					i18n.T("rules.h7_hash_ambiguous_fix"))
			}
		}
	}
	return out
}
