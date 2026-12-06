// engine.go — os 15 tipos de check, um método por tipo, semântica fiel
// ao runner de referência: contains/not_contains/section_exists = substring
// EXATA (não regex); paths de diretório (terminam em "/" ou existem como
// pasta) varrem *.md recursivo; mermaid_valid é heurístico (bloco fechado,
// keyword válida, chaves balanceadas exceto linhas de relacionamento com
// "--"); id_sequence usa o 1º capture group com dedupe por primeira
// aparição; expect: fail inverte o resultado (IMP-100 — evals negativos).
package eval

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/Golmet/golmet-cli/internal/i18n"
)

// targetInfo resolve o path do check contra o workspace.
type targetInfo struct {
	abs   string
	rel   string // como escrito no criteria (separador '/')
	isDir bool
}

func resolveTarget(workspace, rel string) targetInfo {
	abs := workspace
	if rel != "" {
		abs = filepath.Join(workspace, filepath.FromSlash(rel))
	}
	isDir := strings.HasSuffix(rel, "/") || strings.HasSuffix(rel, "\\")
	if !isDir {
		if st, err := os.Stat(abs); err == nil && st.IsDir() {
			isDir = true
		}
	}
	return targetInfo{abs: abs, rel: rel, isDir: isDir}
}

// readDoc lê o arquivo UTF-8 (nil se ausente — mesmo contrato do Read-Doc
// do runner de referência: contains em arquivo ausente = FAIL;
// not_contains em ausente = PASS).
func readDoc(p string) (string, bool) {
	data, err := os.ReadFile(p)
	if err != nil {
		return "", false
	}
	return strings.TrimPrefix(strings.ReplaceAll(string(data), "\r\n", "\n"), "\uFEFF"), true
}

// mdFiles lista os *.md recursivos de um diretório (ordem determinística).
func mdFiles(dir string) []string {
	var out []string
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if strings.EqualFold(filepath.Ext(p), ".md") {
			out = append(out, p)
		}
		return nil
	})
	return out
}

// concatDirDocs junta os *.md recursivos (cross_ref/contains em dir).
func concatDirDocs(dir string) string {
	var parts []string
	for _, f := range mdFiles(dir) {
		if d, ok := readDoc(f); ok {
			parts = append(parts, d)
		}
	}
	return strings.Join(parts, "\n")
}

// numList extrai os números do 1º capture group na ordem de primeira
// aparição, com dedupe (Get-NumList do runner).
func numList(text, pattern string) []int {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil
	}
	var out []int
	seen := map[int]bool{}
	for _, m := range re.FindAllStringSubmatch(text, -1) {
		if len(m) < 2 {
			continue
		}
		v, perr := strconv.Atoi(m[1])
		if perr != nil {
			continue
		}
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// countLines conta as linhas do arquivo (0 se ausente).
func countLines(p string) int {
	d, ok := readDoc(p)
	if !ok {
		return 0
	}
	return len(strings.Split(strings.TrimRight(d, "\n"), "\n"))
}

// checkOutcome é o resultado bruto de um check antes do expect:fail.
type checkOutcome struct {
	ok     bool
	detail string
	fix    string
}

// runCheck avalia um check. Skipped = tipo desconhecido.
func runCheck(workspace, fixtureDir string, chk *Check) (status, detail, fix string) {
	var oc checkOutcome
	skipped := false
	switch chk.Type {
	case "file_exists":
		tg := resolveTarget(workspace, chk.Path)
		oc = checkFileExists(tg)
	case "not_file_exists":
		tg := resolveTarget(workspace, chk.Path)
		oc = checkNotFileExists(tg)
	case "dir_has_files":
		tg := resolveTarget(workspace, chk.Path)
		oc = checkDirHasFiles(tg)
	case "frontmatter_valid":
		tg := resolveTarget(workspace, chk.Path)
		oc = checkFrontmatterValid(tg)
	case "contains":
		tg := resolveTarget(workspace, chk.Path)
		oc = checkContains(tg, chk.Pattern)
	case "not_contains":
		tg := resolveTarget(workspace, chk.Path)
		oc = checkNotContains(tg, chk.Pattern)
	case "no_todos":
		tg := resolveTarget(workspace, chk.Path)
		oc = checkNoTodos(tg, chk.Patterns)
	case "section_exists":
		tg := resolveTarget(workspace, chk.Path)
		oc = checkSectionExists(tg, chk.Section)
	case "section_order":
		tg := resolveTarget(workspace, chk.Path)
		oc = checkSectionOrder(tg, chk.Sections)
	case "line_count_range":
		tg := resolveTarget(workspace, chk.Path)
		oc = checkLineCountRange(tg, *chk.Min, *chk.Max)
	case "id_sequence":
		tg := resolveTarget(workspace, chk.Path)
		oc = checkIDSequence(tg, chk.Pattern, allowGaps(chk))
	case "cross_ref":
		tg := resolveTarget(workspace, chk.Path)
		oc = checkCrossRef(workspace, tg, chk.Pattern, chk.Sources)
	case "mermaid_valid":
		tg := resolveTarget(workspace, chk.Path)
		oc = checkMermaidValid(tg)
	case "table_has_columns":
		tg := resolveTarget(workspace, chk.Path)
		oc = checkTableHasColumns(tg, chk.Columns)
	case "reference_match":
		oc = checkReferenceMatch(workspace, fixtureDir, chk)
	default:
		skipped = true
	}
	if skipped {
		return StatusSkipped, i18n.T("eval.unknown_type", chk.Type), ""
	}
	if chk.Expect == "fail" {
		// IMP-100 — eval negativo: o check DEVE falhar; PASS = runner não
		// discriminou = FAIL do eval
		if oc.ok {
			return StatusFail, i18n.T("eval.expect_fail_not_discriminated"), ""
		}
		return StatusPass, i18n.T("eval.expect_fail_caught", oc.detail), ""
	}
	if oc.ok {
		return StatusPass, oc.detail, ""
	}
	if chk.Severity == SeverityWarning {
		return StatusWarn, oc.detail, oc.fix
	}
	return StatusFail, oc.detail, oc.fix
}

// allowGaps — default FALSE (exige +1 consecutivo); true = só ascendente.
func allowGaps(chk *Check) bool {
	return chk.AllowGaps != nil && *chk.AllowGaps
}

// ---- checks ----

func checkFileExists(tg targetInfo) checkOutcome {
	_, err := os.Stat(tg.abs)
	if err != nil {
		return checkOutcome{ok: false, detail: i18n.T("eval.file_missing", tg.rel),
			fix: i18n.T("eval.file_missing_fix", tg.rel)}
	}
	return checkOutcome{ok: true, detail: i18n.T("eval.file_present", tg.rel)}
}

func checkNotFileExists(tg targetInfo) checkOutcome {
	_, err := os.Stat(tg.abs)
	if os.IsNotExist(err) {
		return checkOutcome{ok: true, detail: i18n.T("eval.file_absent_correct", tg.rel)}
	}
	return checkOutcome{ok: false, detail: i18n.T("eval.file_unexpected", tg.rel),
		fix: i18n.T("eval.file_unexpected_fix", tg.rel)}
}

func checkDirHasFiles(tg targetInfo) checkOutcome {
	entries, err := os.ReadDir(tg.abs)
	if err != nil {
		return checkOutcome{ok: false, detail: i18n.T("eval.dir_missing", tg.rel),
			fix: i18n.T("eval.dir_missing_fix", tg.rel)}
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() {
			n++
		}
	}
	return checkOutcome{ok: n >= 1, detail: i18n.T("eval.dir_files_count", n),
		fix: i18n.T("eval.dir_has_files_fix", tg.rel)}
}

func checkFrontmatterValid(tg targetInfo) checkOutcome {
	doc, ok := readDoc(tg.abs)
	if !ok {
		return checkOutcome{ok: false, detail: i18n.T("eval.file_missing", tg.rel),
			fix: i18n.T("eval.frontmatter_missing_fix", tg.rel)}
	}
	valid := strings.HasPrefix(doc, "---\n") || strings.HasPrefix(doc, "---\r\n")
	if valid {
		return checkOutcome{ok: true, detail: i18n.T("eval.frontmatter_present")}
	}
	return checkOutcome{ok: false, detail: i18n.T("eval.frontmatter_missing"),
		fix: i18n.T("eval.frontmatter_prefix_fix", tg.rel)}
}

func checkContains(tg targetInfo, pattern string) checkOutcome {
	var doc string
	var ok bool
	if tg.isDir {
		doc = concatDirDocs(tg.abs)
		ok = true
	} else {
		doc, ok = readDoc(tg.abs)
	}
	found := ok && strings.Contains(doc, pattern)
	if found {
		return checkOutcome{ok: true, detail: i18n.T("eval.pattern_found", pattern, tg.rel)}
	}
	return checkOutcome{ok: false, detail: i18n.T("eval.pattern_not_found", pattern, tg.rel),
		fix: i18n.T("eval.pattern_not_found_fix", pattern, tg.rel)}
}

func checkNotContains(tg targetInfo, pattern string) checkOutcome {
	var doc string
	var ok bool
	if tg.isDir {
		doc = concatDirDocs(tg.abs)
		ok = true
	} else {
		doc, ok = readDoc(tg.abs)
	}
	found := ok && strings.Contains(doc, pattern)
	if !found {
		return checkOutcome{ok: true, detail: i18n.T("eval.pattern_forbidden_not_found", tg.rel)}
	}
	return checkOutcome{ok: false, detail: i18n.T("eval.pattern_forbidden_found", pattern, tg.rel),
		fix: i18n.T("eval.pattern_forbidden_found_fix", pattern, tg.rel)}
}

func checkNoTodos(tg targetInfo, patterns []string) checkOutcome {
	doc, _ := readDoc(tg.abs)
	var hits []string
	for _, p := range patterns {
		if strings.Contains(doc, p) {
			hits = append(hits, p)
		}
	}
	if len(hits) == 0 {
		return checkOutcome{ok: true, detail: i18n.T("eval.no_markers_monitored", len(patterns))}
	}
	return checkOutcome{ok: false, detail: i18n.T("eval.todo_markers_found", strings.Join(hits, ",")),
		fix: i18n.T("eval.todo_markers_found_fix", strings.Join(hits, ", "))}
}

func checkSectionExists(tg targetInfo, section string) checkOutcome {
	doc, ok := readDoc(tg.abs)
	found := ok && strings.Contains(doc, section)
	if found {
		return checkOutcome{ok: true, detail: i18n.T("eval.section_present", section, tg.rel)}
	}
	return checkOutcome{ok: false, detail: i18n.T("eval.section_missing", section, tg.rel),
		fix: i18n.T("eval.section_missing_fix", section, tg.rel)}
}

func checkSectionOrder(tg targetInfo, sections []string) checkOutcome {
	doc, ok := readDoc(tg.abs)
	if !ok {
		return checkOutcome{ok: false, detail: i18n.T("eval.file_missing", tg.rel), fix: i18n.T("eval.generate_file", tg.rel)}
	}
	var idxs []int
	var missing []string
	for _, s := range sections {
		i := strings.Index(doc, s)
		if i < 0 {
			missing = append(missing, s)
			continue
		}
		idxs = append(idxs, i)
	}
	ordered := true
	for i := 1; i < len(idxs); i++ {
		if idxs[i] <= idxs[i-1] {
			ordered = false
		}
	}
	if len(missing) > 0 {
		return checkOutcome{ok: false, detail: i18n.T("eval.sections_missing", strings.Join(missing, "; ")),
			fix: i18n.T("eval.sections_missing_fix", tg.rel)}
	}
	if ordered {
		return checkOutcome{ok: true, detail: i18n.T("eval.sections_in_order", len(sections))}
	}
	return checkOutcome{ok: false, detail: i18n.T("eval.sections_out_of_order"),
		fix: i18n.T("eval.sections_out_of_order_fix", tg.rel)}
}

func checkLineCountRange(tg targetInfo, min, max int) checkOutcome {
	total := 0
	if tg.isDir {
		for _, f := range mdFiles(tg.abs) {
			total += countLines(f)
		}
	} else {
		total = countLines(tg.abs)
	}
	ok := total >= min && total <= max
	return checkOutcome{ok: ok, detail: i18n.T("eval.line_count_detail", total, min, max),
		fix: mapBool(!ok && total < min, i18n.T("eval.content_truncated_fix", tg.rel),
			i18n.T("eval.content_inflated_fix", tg.rel))}
}

func checkIDSequence(tg targetInfo, pattern string, gaps bool) checkOutcome {
	doc, ok := readDoc(tg.abs)
	if !ok {
		return checkOutcome{ok: false, detail: i18n.T("eval.file_missing", tg.rel), fix: i18n.T("eval.generate_file", tg.rel)}
	}
	ids := numList(doc, pattern)
	asc := true
	for i := 1; i < len(ids); i++ {
		if ids[i] < ids[i-1] {
			asc = false
		}
	}
	if !gaps {
		for i := 1; i < len(ids); i++ {
			if ids[i] != ids[i-1]+1 {
				asc = false
			}
		}
	}
	var ss []string
	for _, v := range ids {
		ss = append(ss, strconv.Itoa(v))
	}
	return checkOutcome{ok: asc, detail: i18n.T("eval.id_first_appearance", strings.Join(ss, "->")),
		fix: i18n.T("eval.id_sequence_fix", tg.rel)}
}

func checkCrossRef(workspace string, tg targetInfo, pattern string, sources []string) checkOutcome {
	var doc string
	if tg.isDir {
		doc = concatDirDocs(tg.abs)
	} else {
		doc, _ = readDoc(tg.abs)
	}
	ids := numList(doc, pattern)
	var srcIDs []int
	for _, s := range sources {
		sd, ok := readDoc(filepath.Join(workspace, filepath.FromSlash(s)))
		if ok {
			srcIDs = append(srcIDs, numList(sd, pattern)...)
		}
	}
	srcSet := map[int]bool{}
	for _, v := range srcIDs {
		srcSet[v] = true
	}
	var hallucinated []int
	for _, v := range ids {
		if !srcSet[v] {
			hallucinated = append(hallucinated, v)
		}
	}
	if len(hallucinated) > 0 {
		var ss []string
		for _, v := range hallucinated {
			ss = append(ss, strconv.Itoa(v))
		}
		return checkOutcome{ok: false, detail: i18n.T("eval.hallucinated_ids", strings.Join(ss, ",")),
			fix: i18n.T("eval.hallucinated_ids_fix", tg.rel)}
	}
	return checkOutcome{ok: true}
}

// mermaidTypes — keywords válidas na 1ª linha do bloco.
var mermaidTypes = []string{
	"erDiagram", "flowchart", "graph", "sequenceDiagram", "classDiagram",
	"stateDiagram", "gantt", "pie", "mindmap", "timeline", "journey", "gitGraph",
}

// checkMermaidValid — HEURÍSTICO (documentado): ≥1 bloco ```mermaid;
// corpo não-vazio; 1ª linha começa com keyword válida; chaves {} e []
// balanceadas EXCETO em linhas de relacionamento (contêm "--").
func checkMermaidValid(tg targetInfo) checkOutcome {
	doc, ok := readDoc(tg.abs)
	if !ok {
		return checkOutcome{ok: false, detail: i18n.T("eval.file_missing", tg.rel), fix: i18n.T("eval.generate_file", tg.rel)}
	}
	blocks := mermaidBlockRe.FindAllStringSubmatch(doc, -1)
	if len(blocks) == 0 {
		return checkOutcome{ok: false, detail: i18n.T("eval.mermaid_no_block", tg.rel),
			fix: i18n.T("eval.mermaid_no_block_fix", tg.rel)}
	}
	for _, b := range blocks {
		body := strings.TrimLeft(b[1], " \t")
		if body == "" {
			return checkOutcome{ok: false, detail: i18n.T("eval.mermaid_empty_block", tg.rel),
				fix: i18n.T("eval.mermaid_empty_block_fix", tg.rel)}
		}
		first := strings.Split(body, "\n")[0]
		first = strings.TrimSpace(first)
		validType := false
		for _, t := range mermaidTypes {
			if strings.HasPrefix(first, t) {
				validType = true
				break
			}
		}
		if !validType {
			return checkOutcome{ok: false, detail: i18n.T("eval.mermaid_invalid_type", first),
				fix: i18n.T("eval.mermaid_invalid_type_fix", tg.rel)}
		}
		var code []string
		for _, line := range strings.Split(body, "\n") {
			if !strings.Contains(line, "--") {
				code = append(code, line)
			}
		}
		codeStr := strings.Join(code, "\n")
		if strings.Count(codeStr, "{") != strings.Count(codeStr, "}") ||
			strings.Count(codeStr, "[") != strings.Count(codeStr, "]") {
			return checkOutcome{ok: false, detail: i18n.T("eval.mermaid_unbalanced"),
				fix: i18n.T("eval.mermaid_unbalanced_fix", tg.rel)}
		}
	}
	return checkOutcome{ok: true}
}

var mermaidBlockRe = regexp.MustCompile(`(?s)` + "```mermaid\\s*\\r?\\n(.*?)```")

func checkTableHasColumns(tg targetInfo, columns []string) checkOutcome {
	doc, ok := readDoc(tg.abs)
	if !ok {
		return checkOutcome{ok: false, detail: i18n.T("eval.file_missing", tg.rel), fix: i18n.T("eval.generate_file", tg.rel)}
	}
	for _, line := range strings.Split(doc, "\n") {
		trimmed := strings.TrimLeft(line, " \t")
		if !strings.HasPrefix(trimmed, "|") {
			continue
		}
		all := true
		for _, col := range columns {
			if !strings.Contains(line, col) {
				all = false
				break
			}
		}
		if all {
			return checkOutcome{ok: true}
		}
	}
	return checkOutcome{ok: false, detail: i18n.T("eval.table_columns_missing", columns, tg.rel),
		fix: i18n.T("eval.table_columns_missing_fix", tg.rel)}
}

// checkReferenceMatch — comparação linha a linha após normalização
// (datas/horas → placeholders, trailing spaces, blank lines colapsadas).
// Ordem do runner de referência: expected é relativo à FIXTURE (baseline
// congelado); ausente → fallback para o path do check no workspace
// (baseline-mode); se NEHUM existir → FAIL "baseline ausente".
func checkReferenceMatch(workspace, fixtureDir string, chk *Check) checkOutcome {
	expPath := filepath.Join(fixtureDir, filepath.FromSlash(chk.Expected))
	if _, err := os.Stat(expPath); err != nil {
		expPath = filepath.Join(workspace, filepath.FromSlash(chk.Path))
		if _, err := os.Stat(expPath); err != nil {
			return checkOutcome{ok: false, detail: i18n.T("eval.baseline_missing", chk.Expected),
				fix: i18n.T("eval.baseline_missing_fix", chk.Expected)}
		}
	}
	expDoc, ok := readDoc(expPath)
	if !ok {
		expDoc = "" // arquivo presente mas ilegível: compara vazio (fiel ao Read-Doc)
	}
	doc, _ := readDoc(filepath.Join(workspace, filepath.FromSlash(chk.Path)))
	return checkOutcome{ok: normalizeDoc(doc) == normalizeDoc(expDoc),
		detail: i18n.T("eval.output_diverges"),
		fix:    i18n.T("eval.output_diverges_fix", path.Join("output-expected", filepath.Base(chk.Expected)))}
}

var (
	rxDateISO  = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
	rxDateBR   = regexp.MustCompile(`\d{2}/\d{2}/\d{4}`)
	rxTime     = regexp.MustCompile(`\d{2}:\d{2}`)
	rxTrailing = regexp.MustCompile(`[ \t]+$`)
)

// normalizeDoc — mesma normalização do runner (datas ISO/BR → <DATE>,
// hh:mm → <TIME>, trailing spaces, blank lines colapsadas em 1, join \n).
func normalizeDoc(s string) string {
	s = rxDateISO.ReplaceAllString(s, "<DATE>")
	s = rxDateBR.ReplaceAllString(s, "<DATE>")
	s = rxTime.ReplaceAllString(s, "<TIME>")
	lines := strings.Split(s, "\n")
	var out []string
	blank := false
	for _, l := range lines {
		l = rxTrailing.ReplaceAllString(l, "")
		if strings.TrimSpace(l) == "" {
			if !blank {
				out = append(out, l)
			}
			blank = true
			continue
		}
		out = append(out, l)
		blank = false
	}
	return strings.Join(out, "\n")
}

func mapBool(cond bool, ifTrue, ifFalse string) string {
	if cond {
		return ifTrue
	}
	return ifFalse
}
