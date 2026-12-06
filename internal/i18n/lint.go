// `golmet i18n lint` — o ENGINE DEDICADO da decisão híbrida do lint
// (ARCHITECTURE-I18N §11): cobertura, paridade de placeholders fmt, parse
// ICU, no-leak pt (marcadores léxicos), shape de glossário e staleness
// (source_hash). Read-only, findings com severidade, JSON + human; exit
// code decidido no CLI (0 limpo / 1 findings / 2 uso).
//
// As dependências ICU/lexicais vivem isoladas aqui (icu.go + tabela de
// marcadores abaixo) — sem dependência externa, sem tocar os demais
// checks do `golmet lint` (L1..L13), que continuam intocados.
//
// Severidade — contrato F3-1:
//   - error (gate): cobertura faltante, paridade de placeholders, parse
//     ICU, shape de glossário, manifest divergente, override órfão,
//     marcador pt INEQUÍVOCO (não/você/os/as/…);
//   - warning (consultivo): keys extra, staleness (source_hash divergente)
//     e marcadores pt AMBÍGUOS de 1 letra (o/a — palavras legítimas em
//     es/it; AUDIT_ES: o detector mente para alvos latinos próximos do pt
//     — P4 — o finding pede auditoria humana, não bloqueia).
package i18n

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// LocaleStat — estado derivado de um locale (NUNCA versionado — computed,
// ARCHITECTURE §6). O JSON do status/diff/lint carrega as listas completas;
// os findings agregam com exemplos.
type LocaleStat struct {
	Locale      string         `json:"locale"`
	Format      string         `json:"format"` // embedded | legacy-flat | rich
	Keys        int            `json:"keys"`
	Covered     int            `json:"covered"`
	Coverage    float64        `json:"coverage"` // 0..1 vs EN
	Missing     []string       `json:"missing,omitempty"`
	Extra       []string       `json:"extra,omitempty"`
	Placeholder []string       `json:"placeholder_issues,omitempty"` // keys com verbos fmt divergentes
	ICU         []string       `json:"icu_issues,omitempty"`         // key (motivo)
	NoLeak      map[string]int `json:"no_leak,omitempty"`            // marcador → ocorrências
	Stale       []string       `json:"stale,omitempty"`              // keys com valor EN mudado pós-scaffold
	Staleness   string         `json:"staleness"`                    // ok | stale | unknown
	SourceHash  string         `json:"source_hash,omitempty"`
	CoreVersion string         `json:"core_version,omitempty"`
	Reviewed    *bool          `json:"reviewed,omitempty"`
	ParseErr    string         `json:"parse_error,omitempty"`
}

// Finding — apontamento do lint i18n (mesmo espírito do core/lint.Finding,
// com locale/key próprios do domínio).
type Finding struct {
	Check    string `json:"check"`    // coverage | placeholder | icu | no-leak | glossary | staleness | manifest | overrides
	Severity string `json:"severity"` // error | warning
	Locale   string `json:"locale"`
	Key      string `json:"key,omitempty"`
	Message  string `json:"message"`
	Fix      string `json:"fix"`
}

// Report do lint i18n — o CLI imprime Human(); --json codifica o struct.
type Report struct {
	Dir      string         `json:"dir"`
	Locales  []LocaleStat   `json:"locales"`
	Findings []Finding      `json:"findings"`
	Errors   int            `json:"errors"`
	Warnings int            `json:"warnings"`
	ByCheck  map[string]int `json:"by_check"`
}

// Severidades do lint i18n (strings do contrato; constantes locais do
// pacote — o i18n não importa o core para não criar ciclo).
const (
	SeverityError   = "error"
	SeverityWarning = "warning"
)

// LintOptions — dir é resolvido pelo CLI (flag --dir > env > packs do
// engine); locale vazio = todos os descobertos.
type LintOptions struct {
	Dir    string
	Locale string
}

// RunLint executa os checks sobre os pacotes do diretório. Dir obrigatório
// (o CLI resolve e reporta uso inválido com exit 2).
func RunLint(opts LintOptions) (*Report, error) {
	if strings.TrimSpace(opts.Dir) == "" {
		return nil, fmt.Errorf("%s", T("i18n.err.no_locales_dir"))
	}
	packs, err := DiscoverLocales(opts.Dir)
	if err != nil {
		return nil, err
	}
	en := enCatalog()
	want := ""
	if strings.TrimSpace(opts.Locale) != "" {
		want = externalLocaleName(opts.Locale)
	}
	rep := &Report{Dir: opts.Dir, ByCheck: map[string]int{}}
	for _, lp := range packs {
		if want != "" && lp.Locale != want {
			continue
		}
		rep.Locales = append(rep.Locales, statForLocale(&lp, en))
		emitFindings(rep, &lp, &rep.Locales[len(rep.Locales)-1])
	}
	sortFindings(rep.Findings)
	for _, f := range rep.Findings {
		if f.Severity == SeverityError {
			rep.Errors++
		} else {
			rep.Warnings++
		}
		rep.ByCheck[f.Check]++
	}
	return rep, nil
}

// ---- verbos fmt (paridade de placeholders) ----

// verbRe — verbo fmt com flags/width/precision e arg index opcional:
// %[2]s, %-64s, %.3f… `%%` é literal e não entra na sequência. O token é
// comparado ENTRE lados com o MESMO extrator — consistência basta (não
// precisa ser semântica fmt exata).
var verbRe = regexp.MustCompile(`%%|%(-?\d+)?([+\-# 0]*)(\d+)?(\.\d+)?([a-zA-Z])`)

// verbSignature — a sequência de "slots de argumento" de um valor,
// ICU-AWARE (contrato §10 do pipeline agêntico: placeholders preservados):
// um bloco plural consome a CONTAGEM na posição em que está — o mesmo slot
// do %d legado — e os verbos fmt dos ramos entram na sequência na posição
// do bloco. Assim, a migração de "%d arquivo(s)" para
// "{count, plural, one {…} other {…}}" NÃO quebra a paridade contra
// catálogos ainda legados (o pack sincronizado continua batendo enquanto a
// re-sincronização não acontece).
func verbSignature(v string) []string {
	var toks []string
	i := 0
	for i < len(v) {
		if v[i] == '{' {
			consumed, block, isPlural, err := parsePluralExpr(v[i:])
			if err == nil && isPlural {
				toks = append(toks, "d") // o bloco consome a contagem (≈ %d legado)
				for _, br := range block.branches {
					toks = append(toks, rawVerbs(br.text)...)
				}
				i += consumed
				continue
			}
			if end := matchBrace(v[i:]); end >= 0 {
				// grupo literal (snippet) — verbos internos continuam contando
				toks = append(toks, rawVerbs(v[i+1:i+end])...)
				i += end + 1
				continue
			}
		}
		seg := v[i:]
		if next := strings.IndexByte(v[i:], '{'); next >= 0 {
			seg = v[i : i+next]
		}
		toks = append(toks, rawVerbs(seg)...)
		i += len(seg)
	}
	return toks
}

// rawVerbs — verbos fmt crus de um trecho sem blocos plural.
func rawVerbs(v string) []string {
	var out []string
	for _, m := range verbRe.FindAllStringSubmatch(v, -1) {
		if m[0] == "%%" {
			continue
		}
		seq := ""
		if m[1] != "" {
			seq += m[1] + "#"
		}
		out = append(out, seq+m[5])
	}
	return out
}

// verbsMatch — a assinatura de slots do locale preserva a do EN na MESMA
// ordem (contagem ICU conta como slot; verbos fmt em ordem).
func verbsMatch(enV, locV string) bool {
	en := verbSignature(enV)
	loc := verbSignature(locV)
	if len(en) != len(loc) {
		return false
	}
	for i := range en {
		if en[i] != loc[i] {
			return false
		}
	}
	return true
}

// ---- no-leak pt (marcadores léxicos — tabela ISOLADA, sem deps) ----

// noLeakMarkers — marcadores de vazamento pt em locales latinos próximos
// (es/it/fr/ro/ca). Case-sensitive, word boundary. Ambiguous=true = palavra
// legítima em outra língua plausível no valor (o/a são palavras de es/it;
// "as" também é palavra inglesa — seeds EN não traduzidas disparam) →
// severity warning consultivo; inequívocos → error (gate).
var noLeakMarkers = []struct {
	marker    string
	ambiguous bool
}{
	{"não", false},
	{"você", false},
	{"os", false},
	{"deve", false},
	{"arquivo", false},
	{"as", true},
	{"o", true},
	{"a", true},
}

// latinCloseLocales — prefixos de locale alvo da checagem no-leak (latinos
// próximos do pt; de/ja ficam FORA — distância linguística não produz o
// modo de falha, e o detector não se aplica a não-latinos).
var latinCloseLocales = map[string]bool{
	"es": true, "it": true, "fr": true, "ro": true, "ca": true,
}

// noLeakRe monta o regexp de um marcador com borda de LETRA UNICODE
// (classe \p{L} via alternância — RE2 não tem lookaround): \b do RE2 é
// ASCII-only e trata ñ/í/ã como não-palavra, o que produzia falso
// positivo em palavras do próprio es/it ("diseños", "vacíos" casavam o
// marcador "os"/"as"). Com a borda Unicode, só vazamento real casa.
func noLeakRe(marker string) *regexp.Regexp {
	return regexp.MustCompile(`(?:^|[^\p{L}])` + regexp.QuoteMeta(marker) + `(?:[^\p{L}]|$)`)
}

// ---- emissão de findings ----

func emitFindings(rep *Report, lp *LocalePack, st *LocaleStat) {
	// parse do catálogo quebrou → finding único e segue
	if lp.ParseErr != nil {
		rep.add(Finding{Check: "coverage", Severity: SeverityError, Locale: st.Locale,
			Message: T("i18n.find.catalog_unreadable", st.Locale, lp.ParseErr.Error()),
			Fix:     T("i18n.fix.catalog_unreadable")})
		return
	}
	emitCoverage(rep, st)
	emitPlaceholder(rep, st)
	emitICU(rep, st)
	emitNoLeak(rep, lp, st)
	emitGlossary(rep, lp, st)
	emitOverrides(rep, lp, st)
	emitStaleness(rep, lp, st)
}

func emitCoverage(rep *Report, st *LocaleStat) {
	if len(st.Missing) > 0 {
		rep.add(Finding{Check: "coverage", Severity: SeverityError, Locale: st.Locale,
			Message: T("i18n.find.coverage_missing", st.Locale, len(st.Missing), examples(st.Missing, 10)),
			Fix:     T("i18n.fix.coverage", st.Locale)})
	}
	if len(st.Extra) > 0 {
		rep.add(Finding{Check: "coverage", Severity: SeverityWarning, Locale: st.Locale,
			Message: T("i18n.find.coverage_extra", st.Locale, len(st.Extra), examples(st.Extra, 10)),
			Fix:     T("i18n.fix.coverage_extra")})
	}
}

func emitPlaceholder(rep *Report, st *LocaleStat) {
	if len(st.Placeholder) > 0 {
		rep.add(Finding{Check: "placeholder", Severity: SeverityError, Locale: st.Locale,
			Message: T("i18n.find.placeholder", st.Locale, len(st.Placeholder), examples(st.Placeholder, 10)),
			Fix:     T("i18n.fix.placeholder")})
	}
}

func emitICU(rep *Report, st *LocaleStat) {
	if len(st.ICU) > 0 {
		rep.add(Finding{Check: "icu", Severity: SeverityError, Locale: st.Locale,
			Message: T("i18n.find.icu", st.Locale, len(st.ICU), examples(st.ICU, 5)),
			Fix:     T("i18n.fix.icu")})
	}
}

func emitNoLeak(rep *Report, lp *LocalePack, st *LocaleStat) {
	prefix := localePrefix(st.Locale)
	if prefix == "pt" || !latinCloseLocales[prefix] {
		return // fonte pt e não-latinos: fora da checagem
	}
	st.NoLeak = map[string]int{}
	for _, mk := range noLeakMarkers {
		re := noLeakRe(mk.marker)
		count := 0
		var ex []string
		for k, v := range lp.Catalog {
			if n := len(re.FindAllString(v, -1)); n > 0 {
				count += n
				if len(ex) < 5 {
					ex = append(ex, k)
				}
			}
		}
		if count == 0 {
			continue
		}
		st.NoLeak[mk.marker] = count
		sev := SeverityError
		if mk.ambiguous {
			sev = SeverityWarning
		}
		rep.add(Finding{Check: "no-leak", Severity: sev, Locale: st.Locale, Key: mk.marker,
			Message: T("i18n.find.no_leak", mk.marker, count, st.Locale, strings.Join(ex, ", ")),
			Fix:     T("i18n.fix.no_leak")})
	}
}

func emitGlossary(rep *Report, lp *LocalePack, st *LocaleStat) {
	if lp.GlossaryPath == "" {
		return
	}
	if lp.GlossaryErr != nil {
		rep.add(Finding{Check: "glossary", Severity: SeverityError, Locale: st.Locale,
			Message: T("i18n.find.glossary_unreadable", st.Locale, lp.GlossaryErr.Error()),
			Fix:     T("i18n.fix.glossary_shape")})
		return
	}
	for term, tr := range lp.Glossary {
		if strings.TrimSpace(term) == "" || strings.TrimSpace(tr) == "" {
			rep.add(Finding{Check: "glossary", Severity: SeverityError, Locale: st.Locale, Key: term,
				Message: T("i18n.find.glossary_pair", st.Locale, term),
				Fix:     T("i18n.fix.glossary_shape")})
		}
	}
}

func emitOverrides(rep *Report, lp *LocalePack, st *LocaleStat) {
	if lp.OverridesPath == "" {
		return
	}
	if lp.OverridesErr != nil {
		rep.add(Finding{Check: "overrides", Severity: SeverityError, Locale: st.Locale,
			Message: T("i18n.find.overrides_unreadable", lp.OverridesErr.Error()),
			Fix:     T("i18n.fix.overrides")})
		return
	}
	en := enCatalog()
	var orphans []string
	for k := range lp.Overrides {
		if _, ok := en[k]; !ok {
			orphans = append(orphans, k)
		}
	}
	if len(orphans) > 0 {
		sort.Strings(orphans)
		rep.add(Finding{Check: "overrides", Severity: SeverityError, Locale: st.Locale,
			Message: T("i18n.find.overrides_orphan", len(orphans), examples(orphans, 10)),
			Fix:     T("i18n.fix.overrides")})
	}
}

func emitStaleness(rep *Report, lp *LocalePack, st *LocaleStat) {
	if lp.ManifestPath == "" {
		return // legacy-flat: staleness unknown, sem finding (contrato F3-1)
	}
	if lp.ManifestErr != nil {
		rep.add(Finding{Check: "manifest", Severity: SeverityError, Locale: st.Locale,
			Message: T("i18n.find.manifest_unreadable", st.Locale, lp.ManifestErr.Error()),
			Fix:     T("i18n.fix.manifest")})
		return
	}
	mf := lp.Manifest
	if mf.Locale != "" && externalLocaleName(mf.Locale) != st.Locale {
		rep.add(Finding{Check: "manifest", Severity: SeverityError, Locale: st.Locale,
			Message: T("i18n.find.manifest_mismatch", mf.Locale, st.Locale),
			Fix:     T("i18n.fix.manifest")})
	}
	if mf.SourceHash == "" {
		rep.add(Finding{Check: "staleness", Severity: SeverityWarning, Locale: st.Locale,
			Message: T("i18n.find.staleness_unknown", st.Locale),
			Fix:     T("i18n.fix.staleness_rescaffold")})
		return
	}
	if st.Staleness == "stale" {
		rep.add(Finding{Check: "staleness", Severity: SeverityWarning, Locale: st.Locale,
			Message: T("i18n.find.staleness_stale", st.Locale, len(st.Stale), examples(st.Stale, 10)),
			Fix:     T("i18n.fix.staleness_stale")})
	}
}

// examples — primeiros n itens (lista ordenada upstream) para a mensagem
// agregada; a lista completa mora no LocaleStat.
func examples(list []string, n int) string {
	if len(list) > n {
		return strings.Join(append(append([]string{}, list[:n]...), "…"), ", ")
	}
	return strings.Join(list, ", ")
}

// add acumula um finding com o severidade contabilizado depois.
func (r *Report) add(f Finding) { r.Findings = append(r.Findings, f) }

// sortFindings — ordem estável: locale, check, key.
func sortFindings(fs []Finding) {
	sort.Slice(fs, func(i, j int) bool {
		if fs[i].Locale != fs[j].Locale {
			return fs[i].Locale < fs[j].Locale
		}
		if fs[i].Check != fs[j].Check {
			return fs[i].Check < fs[j].Check
		}
		return fs[i].Key < fs[j].Key
	})
}

// Human — render textual do Report (o JSON é o próprio Report). Labels via
// catálogo i18n (domínio i18n.*); glifos são locale-neutros.
func (r *Report) Human() string {
	var b strings.Builder
	b.WriteString(T("i18n.lint.human_header", r.Dir))
	for _, st := range r.Locales {
		b.WriteString(T("i18n.lint.human_locale", st.Locale, st.Format, st.Keys, st.Coverage*100, st.Staleness))
	}
	b.WriteString("\n")
	for _, f := range r.Findings {
		icon := "❌"
		if f.Severity == SeverityWarning {
			icon = "⚠️ "
		}
		loc := f.Locale
		if f.Key != "" {
			loc = f.Locale + ":" + f.Key
		}
		b.WriteString(T("i18n.lint.human_finding", icon, f.Check, loc, f.Message))
		if f.Fix != "" {
			b.WriteString(T("i18n.lint.human_fix", f.Fix))
		}
	}
	b.WriteString(T("i18n.lint.human_summary", r.Errors, r.Warnings))
	return b.String()
}
