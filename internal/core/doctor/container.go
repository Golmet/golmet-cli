// Checklist do CONTAINER de organização (METHODOLOGY §2): hierarquia
// products ↔ disco, base canônica e artefatos org-level soltos. Substitui
// os checks de workspace-produto na raiz de um container (índice, scan de
// entidades, zona .golmet e capacidades vendored não se aplicam — o
// container não roda o pipeline de RNs); checks de AMBIENTE DE MÁQUINA
// (git, kit.jev, kit.graph, engine-config) continuam no Run.
package doctor

import (
	"context"
	"os"
	"strings"

	"github.com/Golmet/golmet-cli/internal/core/container"
	"github.com/Golmet/golmet-cli/internal/core/jev"
	"github.com/Golmet/golmet-cli/internal/core/rules"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// addMachineChecks — checks 6-9: ambiente de MÁQUINA (kit.jev, kit.graph,
// git, engine-config) — comum a workspace-produto e container (o container
// chama com skills nil: não há skills vendored na raiz dele). workspaceRoot
// é o workspace sendo diagnosticado (alimenta o soft-check D3 do
// i18n.locale declarado); vazio = contexto engine-config (não há workspace
// — o soft-check é pulado, os demais checks de máquina rodam).
func (r *Report) addMachineChecks(opt Options, gitOK bool, skills []rules.SkillInfo, workspaceRoot string) {
	// kit.jev — TYPESAFE_API_KEY: key presente → smoke POR DEFAULT (1
	// POST pequeno — o aprendizado REAL da sessão: "key presente" enganou
	// o operador por semanas com o endpoint errado; o doctor checa se o Jev
	// FUNCIONA, não só se a key existe). Resultado é ⚠️ NUNCA ❌ (health é
	// soft). --no-network pula o smoke (CI/offline); --network é alias de
	// compatibilidade (o smoke já é default — sem efeito extra).
	jevRequired := false
	for _, sk := range skills {
		if sk.RequiresKit("jev") {
			jevRequired = true
		}
	}
	key := os.Getenv("TYPESAFE_API_KEY")
	switch {
	case key == "" && jevRequired:
		r.add("kit.jev", Warn, i18n.T("doctor.kit_jev.missing_required"), i18n.T("doctor.kit_jev.missing_fix"))
	case key == "":
		r.add("kit.jev", OK, i18n.T("doctor.kit_jev.offline"), "")
	case opt.NoNetwork:
		r.add("kit.jev", OK, i18n.T("doctor.kit_jev.no_network"), i18n.T("doctor.kit_jev.check_key_fix"))
	default:
		switch s, smoke := jev.SmokeHealth(context.Background()); s {
		case jev.SmokeOK:
			r.add("kit.jev", OK, i18n.T("doctor.kit_jev.smoke_ok", smoke), "")
		case jev.SmokeRejected:
			r.add("kit.jev", Warn, i18n.T("doctor.kit_jev.smoke_rejected", smoke), i18n.T("doctor.kit_jev.rejected_fix"))
		default:
			r.add("kit.jev", Warn, i18n.T("doctor.kit_jev.smoke_unavailable", smoke), i18n.T("doctor.kit_jev.check_key_fix"))
		}
	}

	// kit.graph — binário DeusData em ~/.golmet/tools/codegraph/ (bloco 3 instala)
	graphRequired := false
	for _, sk := range skills {
		if sk.RequiresKit("graph") {
			graphRequired = true
		}
	}
	graphInstalled := detectCodeGraph()
	switch {
	case !graphInstalled && graphRequired:
		r.add("kit.graph", Warn, i18n.T("doctor.kit_graph.missing_required"), i18n.T("doctor.kit_graph.missing_fix"))
	case !graphInstalled:
		r.add("kit.graph", OK, i18n.T("doctor.kit_graph.not_installed"), "")
	default:
		r.add("kit.graph", OK, i18n.T("doctor.kit_graph.ok"), "")
	}

	// git disponível
	if gitOK {
		r.add("git", OK, i18n.T("doctor.git.ok"), "")
	} else {
		r.add("git", Warn, i18n.T("doctor.git.missing"), i18n.T("doctor.git.missing_fix"))
	}

	// seção i18n — dirs de locales descobertos (env + packs/*/i18n/cli do
	// engine): cobertura/staleness/keys/manifest por locale via o engine
	// `golmet i18n status` (mesmo binário). SOFT (§11): OK/Warn, nunca Fail —
	// o gate duro mora no `golmet i18n lint`. Sem dir descoberto, o check
	// não roda (máquina sem locales extras não ganha ruído).
	r.addI18nCheck(workspaceRoot, opt.EngineConfigRoot)

	// estado do engine-config — cache reconstrutível vs dado do usuário
	// (customização em gerido, sem proveniência, layer local removida).
	// Roda contra o CONFIG ROOT do engine, não contra o workspace; vazio =
	// check não roda (compatibilidade total com chamadas workspace-only).
	if opt.EngineConfigRoot != "" {
		r.runEngineConfig(opt.EngineConfigRoot)
	}
}

func (r *Report) runContainerChecks(root string, products []string) {
	st := container.Inspect(root, products)

	// zona de trabalho do kit (M19): `.golmet/` na raiz do container —
	// presente ou ausente, é ok (criada on demand pelo kit)
	if st.HasWorkZone {
		r.add("container-workzone", OK,
			i18n.T("doctor.container.workzone_ok"), "")
	} else {
		r.add("container-workzone", OK,
			i18n.T("doctor.container.workzone_missing"), "")
	}

	// products declarados vs disco — declarado ausente = fail (stale)
	switch {
	case len(st.MissingProducts) > 0:
		r.add("container-products", Fail,
			i18n.T("doctor.container.products_missing", strings.Join(st.MissingProducts, ", ")),
			i18n.T("doctor.container.products_missing_fix"))
	case len(products) == 0:
		r.add("container-products", OK,
			i18n.T("doctor.container.no_products"),
			i18n.T("doctor.container.no_products_fix"))
	default:
		r.add("container-products", OK,
			i18n.TPlural("doctor.container.products_ok", len(st.DeclaredPresent)), "")
	}

	// dirs legados na raiz (docs/, meetings/, migrations/ — não-canônicos
	// desde M18/M19) ganham mensagens próprias de migração; os demais são
	// tratados como produto não declarado
	var otherDirs []string
	for _, d := range st.UndeclaredDirs {
		switch d {
		case "docs":
			r.add("container-estrutura", Warn,
				i18n.T("doctor.container.docs_legacy"),
				i18n.T("doctor.container.docs_legacy_fix"))
		case "meetings", "migrations":
			r.add("container-workzone", Warn,
				i18n.T("doctor.container.legacy_dir", d),
				i18n.T("doctor.container.legacy_dir_fix", d))
		default:
			otherDirs = append(otherDirs, d)
		}
	}
	if len(otherDirs) > 0 {
		r.add("container-products", Warn,
			i18n.T("doctor.container.undeclared_dirs", strings.Join(otherDirs, ", ")),
			i18n.T("doctor.container.undeclared_dirs_fix"))
	}

	// base canônica ausente (INDEX.md é a navegação do container — IMP-012)
	if len(st.MissingCanonical) > 0 {
		r.add("container-estrutura", Warn,
			i18n.T("doctor.container.canonical_missing", strings.Join(st.MissingCanonical, ", ")),
			i18n.T("doctor.container.canonical_missing_fix"))
	}

	// artefatos org-level soltos na raiz
	if len(st.LooseMDs) > 0 {
		r.add("container-raiz", Warn,
			i18n.T("doctor.container.loose_md", strings.Join(st.LooseMDs, ", ")),
			i18n.T("doctor.container.loose_md_fix"))
	}
}
