// Package next implementa o `golmet next` — recomendação determinística
// da próxima ação sobre o workspace (METHODOLOGY §7/§8/§9). Consulta pura:
// lê prosa + índice + manifest e produz lista ORDENADA por prioridade
// (p1 = mais urgente); nunca escreve.
package next

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Golmet/golmet-cli/internal/adapters/fsutil"
	"github.com/Golmet/golmet-cli/internal/core/entities"
	"github.com/Golmet/golmet-cli/internal/core/scan"
	"github.com/Golmet/golmet-cli/internal/core/update"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// Recommendation é uma ação sugerida, com a regra que a ancora.
type Recommendation struct {
	Priority int    `json:"priority"`
	Action   string `json:"action"`
	Reason   string `json:"reason"`
	Rule     string `json:"rule,omitempty"`
}

// Report agrega as recomendações ordenadas.
type Report struct {
	Workspace       string           `json:"workspace"`
	Recommendations []Recommendation `json:"recommendations"`
}

// Prioridades (menor = mais urgente) — fonte única para o CLI e o MCP.
const (
	PValidationError = 1  // erros hard de validate bloqueiam
	PCharter         = 2  // charter ausente — nada parte sem ele
	PUpdate          = 3  // subset minimum não instalado (gm-*)
	PIndexStale      = 4  // prosa mudou após a última validação boa
	PPendOpen        = 5  // PENDs abertas esperam decisão/promoção
	PCRNotDone       = 6  // CRs pending/approved aguardam propagação
	PSpecStale       = 7  // specs stale (S1 — propagação devedora)
	PFeatureTask     = 8  // feature in_progress com tasks pendentes
	PFeatureReady    = 9  // feature ready não iniciada
	PAllDone         = 99 // nada pendente
)

// Run executa o diagnóstico. Erro = workspace inválido (CLI exit 2).
func Run(dir string) (*Report, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", i18n.T("next.workspace_invalid"), err)
	}
	if st, serr := os.Stat(root); serr != nil || !st.IsDir() {
		return nil, errors.New(i18n.T("next.workspace_not_found", root))
	}
	res, err := scan.Run(dir, scan.Options{})
	if err != nil {
		return nil, err
	}
	// Container (M21): o scan devolve Index/Inventory nil por design (a
	// gramática de workspace-produto não roda no container) — sem este
	// guarda o acesso a inv.PENDs abaixo panica (nil dereference).
	if res.Context == scan.ContextContainer {
		return nil, fmt.Errorf("contexto container em %s — 'golmet next' é product-scoped: rode em um workspace de produto (o retrato da org fica no 'golmet doctor')", root)
	}
	rep := &Report{Workspace: filepath.Base(root)}

	// p1 — erros hard de validate (bloqueiam CI/done)
	for _, e := range res.Errors {
		rep.Recommendations = append(rep.Recommendations, Recommendation{
			Priority: PValidationError,
			Action:   i18n.T("next.fix_validation", e.Rule),
			Reason:   e.Message,
			Rule:     e.Rule,
		})
	}

	inv := res.Inventory
	// p2 — charter ausente
	if inv == nil || inv.Charter == nil {
		rep.Recommendations = append(rep.Recommendations, Recommendation{
			Priority: PCharter,
			Action:   i18n.T("next.create_charter"),
			Reason:   i18n.T("next.charter_missing"),
			Rule:     "H5",
		})
	}

	// p3 — subset minimum não instalado
	mf, merr := update.ParseManifest(root)
	if merr != nil || mf == nil || len(mf.Skills) == 0 {
		rep.Recommendations = append(rep.Recommendations, Recommendation{
			Priority: PUpdate,
			Action:   i18n.T("next.run_update"),
			Reason:   i18n.T("next.skills_missing"),
		})
	}

	// p4 — índice stale (ausente, ilegível, ou prosa mais nova que a
	// última validação boa — generated_at vem do ARQUIVO, não do rebuild)
	idxFile := filepath.Join(root, "golmet.index.json")
	if idxData, idxErr := os.ReadFile(idxFile); idxErr != nil {
		rep.Recommendations = append(rep.Recommendations, Recommendation{
			Priority: PIndexStale,
			Action:   i18n.T("next.validate_create_index"),
			Reason:   i18n.T("next.index_missing"),
			Rule:     "§8",
		})
	} else if gen := indexGeneratedAt(idxData); gen == "" {
		rep.Recommendations = append(rep.Recommendations, Recommendation{
			Priority: PIndexStale,
			Action:   i18n.T("next.rebuild_index"),
			Reason:   i18n.T("next.index_unreadable"),
			Rule:     "§8",
		})
	} else if t, terr := time.Parse(time.RFC3339, gen); terr == nil {
		if newest, nerr := fsutil.NewestMDMod(root); nerr == nil && newest.Sub(t) > 2*time.Second {
			rep.Recommendations = append(rep.Recommendations, Recommendation{
				Priority: PIndexStale,
				Action:   i18n.T("next.validate_reconcile"),
				Reason:   i18n.T("next.prose_newer", gen),
				Rule:     "§8",
			})
		}
	}

	// p5 — PENDs abertas
	for _, p := range inv.PENDs {
		if entities.StateOf(p, entities.Default("PEND")) != "open" {
			continue
		}
		rep.Recommendations = append(rep.Recommendations, Recommendation{
			Priority: PPendOpen,
			Action:   i18n.T("next.decide_pend", p.ID),
			Reason:   i18n.T("next.pend_open", p.Title),
			Rule:     "H1",
		})
	}

	// p6 — CRs pending/approved não-implementados
	for _, cr := range inv.CRs {
		est := entities.StateOf(cr, entities.Default("CR"))
		if est != "pending" && est != "approved" {
			continue
		}
		rep.Recommendations = append(rep.Recommendations, Recommendation{
			Priority: PCRNotDone,
			Action:   i18n.T("next.propagate_cr", cr.ID, est),
			Reason:   i18n.T("next.cr_not_implemented", cr.Title),
		})
	}

	// p7 — specs stale (propagação devedora)
	for _, sp := range inv.Specs {
		est := entities.Default("Spec")
		if sp.Dir != nil {
			est = strings.ToLower(sp.Dir.State)
		}
		if est != "stale" {
			continue
		}
		reason := sp.Dir.Reason
		rep.Recommendations = append(rep.Recommendations, Recommendation{
			Priority: PSpecStale,
			Action:   i18n.T("next.update_spec", sp.ID, sp.File),
			Reason:   i18n.T("next.spec_stale") + mapBool(reason != "", i18n.T("next.spec_reason", reason), ""),
			Rule:     "S1",
		})
	}

	// p8 — features in_progress com tasks pendentes
	for i := range inv.Features {
		f := &inv.Features[i]
		if strings.ToLower(strings.TrimSpace(f.FMString("status"))) != "in_progress" {
			continue
		}
		var pend []string
		for _, t := range f.Tasks {
			if entities.StateOf(t, entities.Default("Task")) != "done" {
				pend = append(pend, t.ID)
			}
		}
		if len(pend) == 0 {
			continue
		}
		rep.Recommendations = append(rep.Recommendations, Recommendation{
			Priority: PFeatureTask,
			Action:   i18n.T("next.work_task", pend[0], strings.Join(pend[1:], ", "), entities.FeatureKey(f)),
			Reason:   i18n.T("next.pending_tasks_reason", len(pend)),
		})
	}

	// p9 — features ready não iniciadas
	for i := range inv.Features {
		f := &inv.Features[i]
		if strings.ToLower(strings.TrimSpace(f.FMString("status"))) != "ready" {
			continue
		}
		rep.Recommendations = append(rep.Recommendations, Recommendation{
			Priority: PFeatureReady,
			Action:   i18n.T("next.start_feature", entities.FeatureKey(f)),
			Reason:   i18n.T("next.feature_ready"),
		})
	}

	sort.SliceStable(rep.Recommendations, func(i, j int) bool {
		return rep.Recommendations[i].Priority < rep.Recommendations[j].Priority
	})
	if len(rep.Recommendations) == 0 {
		rep.Recommendations = append(rep.Recommendations, Recommendation{
			Priority: PAllDone,
			Action:   i18n.T("next.all_done"),
			Reason:   i18n.T("next.all_done_reason"),
		})
	}
	return rep, nil
}

// indexGeneratedAt lê o generated_at do arquivo de índice ("" = ilegível).
func indexGeneratedAt(data []byte) string {
	var probe struct {
		GeneratedAt string `json:"generated_at"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return ""
	}
	return probe.GeneratedAt
}

func mapBool(cond bool, ifTrue, ifFalse string) string {
	if cond {
		return ifTrue
	}
	return ifFalse
}

// Human renderiza as recomendações (CLI sem --json).
func (r *Report) Human() string {
	var b strings.Builder
	b.WriteString(i18n.T("next.human_header", r.Workspace))
	for _, rec := range r.Recommendations {
		fmt.Fprintf(&b, "p%-2d %s\n     %s\n", rec.Priority, rec.Action, rec.Reason)
		if rec.Rule != "" {
			b.WriteString(i18n.T("next.human_rule", rec.Rule))
		}
	}
	return b.String()
}
