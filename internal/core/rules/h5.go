package rules

import (
	"path/filepath"
	"strings"

	"github.com/Golmet/golmet-cli/internal/core"
	"github.com/Golmet/golmet-cli/internal/core/entities"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// H5 — Front matter obrigatório presente e parseável (METHODOLOGY §9):
// Charter e Feature. golmet.yaml é tratado no scan.Run (gate de config).

var charterStates = map[string]bool{"draft": true, "confirmed": true}

var featureStates = map[string]bool{
	"draft": true, "ready": true, "in_progress": true, "done": true, "cancelled": true,
}

func H5(ctx *Context) []core.GolmetError {
	var out []core.GolmetError
	if ctx.Charter == nil {
		out = append(out, verr("H5", "Charter", "", "PROJECT_CHARTER.md", 1,
			i18n.T("rules.h5_charter_missing"),
			i18n.T("rules.h5_charter_missing_fix")))
	} else {
		c := ctx.Charter
		switch {
		case c.FMError != nil:
			out = append(out, verr("H5", "Charter", "", c.File, 1,
				i18n.T("rules.h5_fm_unreadable", c.FMError.Error()),
				i18n.T("rules.h5_fm_unreadable_fix")))
		case !c.HasFM:
			out = append(out, verr("H5", "Charter", "", c.File, 1,
				i18n.T("rules.h5_fm_missing"),
				i18n.T("rules.h5_fm_missing_fix")))
		default:
			st := strings.ToLower(c.FM["status"].String())
			if !charterStates[st] {
				out = append(out, verr("H5", "Charter", "", c.File, 1,
					i18n.T("rules.h5_charter_bad_status", st),
					i18n.T("rules.h5_charter_bad_status_fix")))
			}
		}
	}
	for i := range ctx.Features {
		f := &ctx.Features[i]
		id := featureID(f)
		switch {
		case f.FMError != nil:
			out = append(out, verr("H5", "Feature", id, f.File, 1,
				i18n.T("rules.h5_fm_unreadable", f.FMError.Error()),
				i18n.T("rules.h5_fm_unreadable_fix")))
		case !f.HasFM:
			out = append(out, verr("H5", "Feature", id, f.File, 1,
				i18n.T("rules.h5_feature_fm_missing"),
				i18n.T("rules.h5_feature_fm_missing_fix")))
		default:
			st := strings.ToLower(f.FM["status"].String())
			if !featureStates[st] {
				out = append(out, verr("H5", "Feature", id, f.File, 1,
					i18n.T("rules.h5_feature_bad_status", st),
					i18n.T("rules.h5_feature_bad_status_fix")))
			}
			anchor := strings.TrimSpace(f.FM["anchor"].String())
			switch {
			case anchor == "":
				out = append(out, verr("H5", "Feature", id, f.File, 1,
					i18n.T("rules.h5_anchor_missing"),
					i18n.T("rules.h5_anchor_missing_fix")))
			case !strings.HasPrefix(anchor, "RN-") && !strings.HasPrefix(strings.ToUpper(anchor), "PEND-"):
				out = append(out, verr("H5", "Feature", id, f.File, 1,
					i18n.T("rules.h5_anchor_malformed", anchor),
					i18n.T("rules.h5_anchor_malformed_fix")))
			}
		}
	}
	return out
}

func featureID(f *entities.Feature) string {
	if a := strings.TrimSpace(f.FMString("anchor")); a != "" {
		return a
	}
	return filepath.Base(f.File)
}
