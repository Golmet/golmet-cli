// Package adopt implementa `golmet adopt` — o papel do KIT no handshake
// de 7 passos da skill gm-adopt: (passo 1) dry-run com relatório de
// conformidade em leitura PURA, classificado em conforme / julgamento
// (gate humano) / kit-resolve (apply); (passo 4) apply = transform
// determinístico das escolhas DECLARADAS — cria golmet.yaml + índice +
// scaffold mínimo, repara o front matter do charter; (passo 5) validate
// tolerant interno com resumo no relatório (erros NÃO falham a adoção —
// são a worklist do passo 6). O kit NUNCA edita prosa além do prefixo de
// front matter do charter e NUNCA escolhe hash/estado sozinho — re-pin e
// desambiguação são julgamento do agente (passos 2/6).
package adopt

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/Golmet/golmet-cli/internal/adapters/fsutil"
	"github.com/Golmet/golmet-cli/internal/adapters/git"
	"github.com/Golmet/golmet-cli/internal/core"
	"github.com/Golmet/golmet-cli/internal/core/entities"
	"github.com/Golmet/golmet-cli/internal/core/evidence"
	"github.com/Golmet/golmet-cli/internal/core/frontmatter"
	"github.com/Golmet/golmet-cli/internal/core/methodology"
	"github.com/Golmet/golmet-cli/internal/core/scaffold"
	"github.com/Golmet/golmet-cli/internal/core/scan"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// Seções do relatório (passo 1 da skill: conforme / julgamento /
// kit-resolve; worklist = validate pós-apply, passo 6).
const (
	SectionConforme   = "conforme"
	SectionJulgment   = "julgamento"
	SectionKitResolve = "kit_resolve"
	SectionWorklist   = "worklist"
)

// Finding é um item do relatório com remediação §11-style.
type Finding struct {
	Item   string `json:"item"`
	Detail string `json:"detail,omitempty"`
	Fix    string `json:"fix,omitempty"`
	Rule   string `json:"rule,omitempty"`
}

// ValidateSummary é o resumo do validate tolerant interno (passo 5).
type ValidateSummary struct {
	Errors   []core.GolmetError `json:"errors"`
	Warnings []core.GolmetError `json:"warnings"`
	Counts   map[string]int     `json:"counts"`
}

// Report é o resultado completo do adopt (dry-run ou apply).
type Report struct {
	Workspace         string           `json:"workspace"`
	Mode              string           `json:"mode"` // dry-run | apply
	CharterStatus     string           `json:"charter_status"`
	KeepLegacyLayouts bool             `json:"keep_legacy_layouts"`
	Conforme          []Finding        `json:"conforme,omitempty"`
	Julgamento        []Finding        `json:"julgamento,omitempty"`
	KitResolve        []Finding        `json:"kit_resolve,omitempty"`
	Worklist          []Finding        `json:"worklist,omitempty"`
	Applied           []string         `json:"applied,omitempty"`
	Skipped           []string         `json:"skipped,omitempty"`
	Preserved         []string         `json:"preserved,omitempty"`     // layouts mantidos por escolha (DR)
	IndexWritten      bool             `json:"index_written,omitempty"` // índice (re)escrito pelo kit neste run
	Validate          *ValidateSummary `json:"validate,omitempty"`
}

// Options controla o comando. Apply=false = dry-run (safe default).
type Options struct {
	Apply             bool
	CharterStatus     string // draft (default) | confirmed (§7.1)
	KeepLegacyLayouts bool
}

// ValidateOptions valida as opções (erro = uso inválido, exit 2).
func (o *Options) Validate() error {
	if o.CharterStatus == "" {
		o.CharterStatus = "draft"
	}
	if o.CharterStatus != "draft" && o.CharterStatus != "confirmed" {
		return errors.New(i18n.T("adopt.invalid_charter_status", o.CharterStatus))
	}
	return nil
}

// inventário pré-Metodologia — espelha o parse do scan sem EXIGIR golmet.yaml
// (o caso típico do adopt é um workspace que ainda não adotou a Metodologia).
type inventory struct {
	root     string
	files    []fsutil.FileDoc
	charter  *entities.Charter
	rns      []entities.Section
	pends    []entities.Section
	crs      []entities.Section
	adrs     []entities.Section
	cands    []entities.Section
	features []entities.Feature
	specs    []entities.Spec
	evidence []evidence.Finding
	hasYaml  bool
}

func loadInventory(root string) (*inventory, error) {
	files, err := fsutil.Walk(root)
	if err != nil {
		return nil, errors.New(i18n.T("adopt.walk_failed", err.Error()))
	}
	inv := &inventory{root: root, files: files, hasYaml: fileExists(filepath.Join(root, "golmet.yaml"))}
	byRel := map[string]*fsutil.FileDoc{}
	for i := range files {
		byRel[files[i].Rel] = &files[i]
	}
	if d := byRel["PROJECT_CHARTER.md"]; d != nil {
		inv.charter = entities.ParseCharter(d, root)
	}
	parse := func(rel string, want func(id string, lvl int) bool) []entities.Section {
		d := byRel[rel]
		if d == nil {
			return nil
		}
		return entities.ParseSections(d.Rel, d.Plain, d.Lines, want)
	}
	inv.rns = parse("REQUIREMENTS.md", func(id string, lvl int) bool {
		return lvl == 2 && strings.HasPrefix(id, "RN-") && !entities.IsTaskID(id)
	})
	inv.pends = parse("REQUIREMENTS.md", func(id string, lvl int) bool {
		return lvl == 2 && strings.HasPrefix(id, "PEND-")
	})
	inv.crs = parse("CHANGE_REQUESTS.md", func(id string, lvl int) bool {
		return lvl == 2 && strings.HasPrefix(id, "CR-")
	})
	inv.adrs = parse("DECISIONS.md", func(id string, lvl int) bool {
		return lvl == 2 && strings.HasPrefix(id, "ADR-")
	})
	inv.cands = parse("reverse/CANDIDATES.md", func(id string, lvl int) bool {
		return lvl == 3 && strings.HasPrefix(id, "CAND-")
	})
	for i := range files {
		d := &files[i]
		if entities.IsFeatureFile(d.Rel) {
			inv.features = append(inv.features, *entities.ParseFeature(d))
		}
		if strings.HasPrefix(d.Rel, "analysis/") {
			if sp := entities.ParseSpec(d); sp.ID != "" {
				inv.specs = append(inv.specs, *sp)
			}
		}
		inv.evidence = append(inv.evidence, evidence.Scan(d.Rel, d.Plain)...)
	}
	return inv, nil
}

// Run executa o adopt: dry-run (leitura pura) ou apply (transform
// determinístico). Erro = uso/config (CLI exit 2); findings de validate
// NÃO são erro.
func Run(dir string, opt Options) (*Report, error) {
	if err := opt.Validate(); err != nil {
		return nil, err
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf(i18n.T("adopt.invalid_workspace"), err)
	}
	if st, serr := os.Stat(root); serr != nil || !st.IsDir() {
		return nil, errors.New(i18n.T("adopt.workspace_not_found", root))
	}
	inv, err := loadInventory(root)
	if err != nil {
		return nil, err
	}

	mode := "dry-run"
	if opt.Apply {
		mode = "apply"
	}
	rep := &Report{
		Workspace:         filepath.Base(root),
		Mode:              mode,
		CharterStatus:     opt.CharterStatus,
		KeepLegacyLayouts: opt.KeepLegacyLayouts,
	}

	rep.classify(inv, opt)

	if !opt.Apply {
		return rep, nil
	}

	// passo 4 — transform determinístico das escolhas DECLARADAS
	// 1. reparo mecânico do front matter do charter (nunca toca o corpo)
	if action, err := repairCharterFrontMatter(root, opt.CharterStatus); err != nil {
		return nil, err
	} else if action != "" {
		rep.Applied = append(rep.Applied, action)
	}
	// 1b. chave legada `format:` → `methodology:` (renomeação só da chave;
	//     o resto do golmet.yaml fica intacto — idempotente)
	if changed, merr := methodology.MigrateFile(filepath.Join(root, "golmet.yaml")); merr == nil && changed {
		rep.Applied = append(rep.Applied, i18n.T("adopt.methodology_key_migrated"))
	}
	// 2. scaffold mínimo / ensure idempotente do §2 (reuse integral do init)
	srep, err := scaffold.Run(root, "", scaffold.Options{CharterStatus: opt.CharterStatus})
	if err != nil {
		return nil, fmt.Errorf(i18n.T("adopt.scaffold_failed"), err)
	}
	for _, f := range srep.Files {
		if f.Skipped {
			rep.Skipped = append(rep.Skipped, f.Path)
			continue
		}
		rep.Applied = append(rep.Applied, f.Path)
	}
	// 3. layouts legados: normalização física não existe no v0 — o validate
	//    aceita ambas as formas; sem a flag fica pendente de decisão (gate)
	if opt.KeepLegacyLayouts {
		rep.Preserved = append(rep.Preserved, legacyLayoutNames(inv)...)
	}

	// passos 5+6 — validate tolerant interno + índice (D2: o kit é o único
	// escritor; ForceIndex recompõe ignorando divergências)
	res, serr := scan.Run(root, scan.Options{Tolerant: true, WriteIndex: true, ForceIndex: true})
	if serr != nil {
		return nil, fmt.Errorf(i18n.T("adopt.post_apply_validate_failed"), serr)
	}
	vs := &ValidateSummary{
		Errors:   res.Errors,
		Warnings: res.Warnings,
		Counts:   res.Counts,
	}
	for _, e := range res.Errors {
		rep.Worklist = append(rep.Worklist, Finding{
			Item:   i18n.T("adopt.finding_item", e.Entity, e.ID, e.File, fmt.Sprint(e.Line)),
			Detail: e.Message,
			Fix:    e.Fix,
			Rule:   e.Rule,
		})
	}
	for _, w := range res.Warnings {
		if w.Rule == "S2" || w.Rule == "H4" || w.Rule == "H7" {
			rep.Worklist = append(rep.Worklist, Finding{
				Item:   i18n.T("adopt.finding_item", w.Entity, w.ID, w.File, fmt.Sprint(w.Line)),
				Detail: w.Message,
				Fix:    w.Fix,
				Rule:   w.Rule,
			})
		}
	}
	rep.IndexWritten = res.IndexWritten
	rep.Validate = vs
	rep.Applied = append(rep.Applied, i18n.T("adopt.index_rebuilt"))
	return rep, nil
}

// classify produz o relatório de conformidade do passo 1 — leitura pura.
func (rep *Report) classify(inv *inventory, opt Options) {
	// charter (§7.1)
	switch {
	case inv.charter == nil:
		rep.KitResolve = append(rep.KitResolve, Finding{
			Item:   i18n.T("adopt.item_create_charter"),
			Detail: i18n.T("adopt.charter_missing_detail", opt.CharterStatus),
			Fix:    i18n.T("adopt.charter_missing_fix"),
		})
	case inv.charter.FMError != nil:
		rep.Julgamento = append(rep.Julgamento, Finding{
			Item:   i18n.T("adopt.charter_fm_unreadable"),
			Detail: inv.charter.FMError.Error(),
			Fix:    i18n.T("adopt.charter_fm_unreadable_fix"),
			Rule:   "H5",
		})
	case !inv.charter.HasFM:
		rep.KitResolve = append(rep.KitResolve, Finding{
			Item:   i18n.T("adopt.item_prefix_charter_fm"),
			Detail: i18n.T("adopt.charter_no_fm_detail", opt.CharterStatus),
		})
	case valueOf(inv.charter.FM, "status") == "":
		rep.KitResolve = append(rep.KitResolve, Finding{
			Item:   i18n.T("adopt.item_add_charter_status"),
			Detail: i18n.T("adopt.charter_fm_no_status_detail", opt.CharterStatus),
		})
	default:
		st := valueOf(inv.charter.FM, "status")
		if st == "draft" || st == "confirmed" {
			rep.Conforme = append(rep.Conforme, Finding{
				Item:   i18n.T("adopt.item_charter_status", st),
				Detail: mapBool(st == "draft", i18n.T("adopt.charter_draft_detail"), i18n.T("adopt.charter_confirmed_detail")),
			})
		} else {
			rep.Julgamento = append(rep.Julgamento, Finding{
				Item: i18n.T("adopt.charter_status_unknown", st),
				Fix:  i18n.T("adopt.charter_status_unknown_fix"),
				Rule: "H6",
			})
		}
	}

	// golmet.yaml com a chave legada `format:` — o apply renomeia (kit resolve)
	if inv.hasYaml {
		if data, err := os.ReadFile(filepath.Join(inv.root, "golmet.yaml")); err == nil {
			if fields, perr := frontmatter.ParseBlock(string(data)); perr == nil &&
				methodology.Read(fields).State == methodology.Legacy {
				rep.KitResolve = append(rep.KitResolve, Finding{
					Item:   i18n.T("adopt.item_migrate_methodology_key"),
					Detail: i18n.T("adopt.methodology_key_detail"),
					Fix:    i18n.T("adopt.methodology_key_fix"),
					Rule:   "H5",
				})
			}
		}
	}

	// estrutura METHODOLOGY §2 faltante — kit resolve no apply
	for _, m := range missingSection2(inv.root) {
		rep.KitResolve = append(rep.KitResolve, Finding{
			Item:   i18n.T("adopt.item_create", m),
			Detail: i18n.T("adopt.section2_missing_detail"),
		})
	}

	// evidências sem hash — re-pin é JULGAMENTO do agente (kit nunca escolhe hash)
	for _, f := range inv.evidence {
		if f.Kind != evidence.KindLegacy {
			continue
		}
		rep.Julgamento = append(rep.Julgamento, Finding{
			Item:   i18n.T("adopt.evidence_no_hash_item", f.Ev.Path, f.Ev.Line, f.File, f.Line),
			Detail: i18n.T("adopt.evidence_no_hash_detail"),
			Fix:    i18n.T("adopt.evidence_no_hash_fix"),
			Rule:   "S4",
		})
	}

	// RNs active sem evidência parseável — H4 na mira
	for _, rn := range inv.rns {
		if entities.StateOf(rn, entities.Default("RN")) != "active" {
			continue
		}
		has := false
		for _, f := range evidence.Scan(rn.File, rn.Lines) {
			if f.Kind == evidence.KindCanonical {
				has = true
				break
			}
		}
		if has {
			continue
		}
		rep.Julgamento = append(rep.Julgamento, Finding{
			Item:   i18n.T("adopt.rn_active_no_evidence_item", rn.ID, rn.File, rn.Line),
			Detail: i18n.T("adopt.rn_active_no_evidence_detail"),
			Fix:    i18n.T("adopt.rn_active_no_evidence_fix"),
			Rule:   "H4",
		})
	}

	// IDs duplicados — desambiguação é do agente (H2)
	dups := duplicateIDs(inv)
	for _, d := range dups {
		rep.Julgamento = append(rep.Julgamento, Finding{
			Item:   i18n.T("adopt.dup_id_item", d.id, strings.Join(d.files, ", ")),
			Detail: i18n.T("adopt.dup_id_detail"),
			Fix:    i18n.T("adopt.dup_id_fix"),
			Rule:   "H2",
		})
	}

	// evidência com hash fora do charter §1 (H7 na mira) — requer git + repos
	rep.classifyEvidenceRepos(inv)

	// variantes legadas de layout
	for _, l := range legacyLayouts(inv.root, inv.files) {
		if opt.KeepLegacyLayouts {
			rep.Conforme = append(rep.Conforme, Finding{
				Item:   i18n.T("adopt.layout_kept_item", l.desc),
				Detail: l.fix,
			})
		} else {
			rep.Julgamento = append(rep.Julgamento, Finding{
				Item:   i18n.T("adopt.legacy_layout_item", l.desc),
				Detail: i18n.T("adopt.legacy_layout_detail"),
				Fix:    i18n.T("adopt.legacy_layout_fix", l.fix),
			})
		}
	}
}

// classifyEvidenceRepos verifica H7 na mira: hash que não resolve em
// exatamente 1 repo do charter §1 (requer git; sem git, adiada com nota).
func (rep *Report) classifyEvidenceRepos(inv *inventory) {
	g := git.New()
	if !g.Available() {
		if len(inv.evidence) > 0 {
			rep.Worklist = append(rep.Worklist, Finding{
				Item:   i18n.T("adopt.h7_deferred_item"),
				Detail: i18n.T("adopt.h7_deferred_detail"),
			})
		}
		return
	}
	if inv.charter == nil || len(inv.charter.Repos) == 0 {
		return // sem charter/repos, H7 não é aplicável ainda (finding de charter cobre)
	}
	for _, f := range inv.evidence {
		if f.Kind != evidence.KindCanonical {
			continue
		}
		n := 0
		seen := map[string]bool{}
		for _, rp := range inv.charter.Repos {
			if seen[rp.Abs] {
				continue
			}
			seen[rp.Abs] = true
			if g.HasObject(rp.Abs, f.Ev.Hash) {
				n++
			}
		}
		if n == 1 {
			continue
		}
		detail := i18n.T("adopt.h7_hash_not_found")
		if n > 1 {
			detail = i18n.T("adopt.h7_hash_ambiguous")
		}
		rep.Julgamento = append(rep.Julgamento, Finding{
			Item:   i18n.T("adopt.evidence_item", f.Ev.Path, f.Ev.Line, f.Ev.Hash, f.File, f.Line),
			Detail: detail,
			Fix:    i18n.T("adopt.h7_fix"),
			Rule:   "H7",
		})
	}
}

// legacyLayout detecta as variantes de layout pré-METHODOLOGY (heurística do
// dry-run — cada uma com sugestão de normalização).
type legacyLayout struct {
	desc, fix string
}

func legacyLayouts(root string, files []fsutil.FileDoc) []legacyLayout {
	var out []legacyLayout
	seen := map[string]bool{}
	add := func(desc, fix string) {
		if !seen[desc] {
			seen[desc] = true
			out = append(out, legacyLayout{desc: desc, fix: fix})
		}
	}
	// 1. feature em pasta própria: delivery/<grupo>/<RN-NNN …>/ com ≥2
	//    arquivos cujo nome começa com RN-NNN (análise + feature juntas)
	perDir := map[string][]string{}
	for _, d := range files {
		if !strings.HasPrefix(d.Rel, "delivery/") {
			continue
		}
		base := filepath.Base(d.Rel)
		if !rxFileRN.MatchString(base) {
			continue
		}
		dir := path.Dir(d.Rel) // separador '/' — convenção de rel do kit
		perDir[dir] = append(perDir[dir], base)
	}
	var dirs []string
	for dir := range perDir {
		if dir == "delivery" {
			continue // flat na raiz — variante distinta (item 4)
		}
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)
	for _, dir := range dirs {
		fs2 := perDir[dir]
		if len(fs2) >= 2 {
			add(i18n.T("adopt.layout_dir_own", dir, len(fs2)),
				i18n.T("adopt.layout_dir_own_fix", dir))
		}
	}
	// 2. estrutura docs/projects/
	if dirExists(filepath.Join(root, "docs", "projects")) {
		add(i18n.T("adopt.layout_docs_projects"),
			i18n.T("adopt.layout_docs_projects_fix"))
	}
	// 3. TASKS*.md / TASKS.md em qualquer lugar
	for _, d := range files {
		if rxTasks.MatchString(filepath.Base(d.Rel)) {
			add(i18n.T("adopt.layout_tasks_file", d.Rel),
				i18n.T("adopt.layout_tasks_file_fix"))
		}
	}
	// 4. RN-*.md flat na raiz do delivery (sem grupo)
	for _, d := range files {
		if filepath.Dir(d.Rel) == "delivery" && rxFileRN.MatchString(filepath.Base(d.Rel)) {
			add(i18n.T("adopt.layout_flat_rn", d.Rel),
				i18n.T("adopt.layout_flat_rn_fix", filepath.Base(d.Rel)))
		}
	}
	return out
}

// legacyLayoutNames resume as variantes detectadas (para o Preserved do apply).
func legacyLayoutNames(inv *inventory) []string {
	var out []string
	for _, l := range legacyLayouts(inv.root, inv.files) {
		out = append(out, l.desc)
	}
	return out
}

// duplicateIDs lista IDs repetidos em qualquer namespace (H2 na mira) —
// desambiguação é do agente; o kit só reporta.
type dupID struct {
	id    string
	files []string
}

func duplicateIDs(inv *inventory) []dupID {
	type occurrence struct {
		file string
	}
	byID := map[string][]occurrence{}
	register := func(secs []entities.Section) {
		for _, s := range secs {
			byID[s.ID] = append(byID[s.ID], occurrence{file: s.File})
		}
	}
	register(inv.rns)
	register(inv.pends)
	register(inv.crs)
	register(inv.adrs)
	register(inv.cands)
	var out []dupID
	for id, occs := range byID {
		if len(occs) < 2 {
			continue
		}
		seen := map[string]bool{}
		var fs2 []string
		for _, o := range occs {
			if !seen[o.file] {
				seen[o.file] = true
				fs2 = append(fs2, o.file)
			}
		}
		sort.Strings(fs2)
		out = append(out, dupID{id: id, files: fs2})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].id < out[j].id })
	return out
}

// repairCharterFrontMatter aplica o transform mecânico do item 3: prefixa
// o bloco --- … --- ou insere a chave status — NUNCA altera o corpo.
// Retorna a ação aplicada ("" = nada a fazer).
func repairCharterFrontMatter(root, status string) (string, error) {
	path := filepath.Join(root, "PROJECT_CHARTER.md")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil // scaffold cria
		}
		return "", fmt.Errorf(i18n.T("adopt.charter_unreadable"), err)
	}
	doc, has, perr := frontmatter.Extract(string(data))
	if perr != nil {
		// prosa ilegível não é mexida pelo kit (julgamento — reportada no
		// classify); aqui apenas não reparamos
		return "", nil
	}
	eol := "\n"
	if strings.Contains(string(data), "\r\n") {
		eol = "\r\n"
	}
	if !has {
		prefixed := "---" + eol + "status: " + status + eol + "---" + eol + string(data)
		if err := os.WriteFile(path, []byte(prefixed), 0o644); err != nil {
			return "", fmt.Errorf(i18n.T("adopt.prefix_fm_failed"), err)
		}
		return i18n.T("adopt.applied_prefix_fm", status), nil
	}
	if _, ok := doc.Fields["status"]; ok {
		return "", nil // status presente — nada a fazer (transição é gate §7.1)
	}
	lines := strings.Split(string(data), eol)
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return "", nil // defensivo — Extract já validou
	}
	out := []string{lines[0], "status: " + status}
	out = append(out, lines[1:]...)
	if err := os.WriteFile(path, []byte(strings.Join(out, eol)), 0o644); err != nil {
		return "", fmt.Errorf(i18n.T("adopt.insert_status_failed"), err)
	}
	return i18n.T("adopt.applied_insert_status", status), nil
}

// missingSection2 devolve os itens do layout §2 ausentes no workspace.
func missingSection2(root string) []string {
	var out []string
	if !fileExists(filepath.Join(root, "golmet.yaml")) {
		out = append(out, "golmet.yaml")
	}
	if !dirExists(filepath.Join(root, "analysis")) {
		out = append(out, "analysis/")
	}
	if !dirExists(filepath.Join(root, "delivery")) {
		out = append(out, "delivery/")
	}
	if !fileExists(filepath.Join(root, "reverse", "CANDIDATES.md")) {
		out = append(out, "reverse/CANDIDATES.md")
	}
	if !dirExists(filepath.Join(root, "specs")) {
		out = append(out, "specs/")
	}
	if !dirExists(filepath.Join(root, ".golmet")) {
		out = append(out, ".golmet/")
	}
	return out
}

// Human renderiza o relatório no padrão do kit.
func (r *Report) Human() string {
	var b strings.Builder
	mode := r.Mode
	if mode == "dry-run" {
		mode += i18n.T("adopt.human_dry_run_suffix")
	}
	fmt.Fprint(&b, i18n.T("adopt.human_header", r.Workspace, mode))

	section := func(title string, items []Finding) {
		if len(items) == 0 {
			return
		}
		fmt.Fprintf(&b, "\n%s (%d):\n", title, len(items))
		for _, f := range items {
			fmt.Fprintf(&b, "  - %s\n", f.Item)
			if f.Detail != "" {
				fmt.Fprintf(&b, "      %s\n", f.Detail)
			}
			if f.Fix != "" {
				fmt.Fprint(&b, i18n.T("adopt.human_fix", f.Fix))
			}
			if f.Rule != "" {
				fmt.Fprint(&b, i18n.T("adopt.human_rule", f.Rule))
			}
		}
	}
	section(i18n.T("adopt.human_section_conforme"), r.Conforme)
	section(i18n.T("adopt.human_section_julgamento"), r.Julgamento)
	section(i18n.T("adopt.human_section_kit_resolve"), r.KitResolve)
	section(i18n.T("adopt.human_section_worklist"), r.Worklist)

	if r.Mode == "apply" {
		fmt.Fprintf(&b, i18n.T("adopt.human_apply_summary"), len(r.Applied), len(r.Skipped))
		for _, p := range r.Preserved {
			fmt.Fprint(&b, i18n.T("adopt.human_preserved_line", p))
		}
		if r.Validate != nil {
			fmt.Fprintf(&b, i18n.T("adopt.human_validate_summary"), len(r.Validate.Errors), len(r.Validate.Warnings))
		}
	} else if len(r.KitResolve) > 0 {
		fmt.Fprintf(&b, i18n.T("adopt.human_next_step"), r.CharterStatus)
	}
	return b.String()
}

// ---- helpers ----

func valueOf(fm map[string]frontmatter.Value, key string) string {
	if fm == nil {
		return ""
	}
	return fm[key].String()
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func dirExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

func mapBool(cond bool, ifTrue, ifFalse string) string {
	if cond {
		return ifTrue
	}
	return ifFalse
}

var (
	rxFileRN = regexp.MustCompile(`^RN-\d{1,4}`)
	rxTasks  = regexp.MustCompile(`^TASKS.*\.md$`)
)
