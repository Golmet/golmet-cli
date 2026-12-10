// detect.go — camada determinística v2 da tool gm_score_ambiguity:
// materializa P-03 (léxico de weak phrases com âncora de métrica),
// P-04 (estrutura EARS), P-05 (singularidade + verificabilidade),
// P-07 (evidência: termo + posição + trecho) e P-08 (juízes
// replicados, empate fail-closed) da base T1 requirements-ambiguity
// v1.0.0. Funções puras: só regexp/unicode — sem NLP externo, sem
// workspace, sem I/O. Cada detector é heurística declarada: gera
// finding com evidência, nunca veredito.
package clarity

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// weakPhrases — léxico de weak phrases (P-03), versionado e expansível.
//
// EN: lista do P-03 da base T1 requirements-ambiguity v1.0.0 — fonte
// canônica NASA SATC ("Writing Effective Requirements Specifications",
// 1997) + INCOSE Guide for Writing Requirements v4 (regras R7/R8 —
// vague adjectives e escape clauses).
//
// PT-BR: derivação da org das listas EN — tradução dos
// termos canônicos + termos comuns de requisitos em PT-BR, com as
// inflexões de gênero/número dos adjetivos EXPLÍCITAS na lista
// (data-driven/greppable — sem regex de radical). Quantificadores
// permanecem no plural ("muito" solto geraria falso positivo massivo)
// e frases fixas seguem como estão. Expansão com evidência é backlog
// regular (base T1: vocabulário incompleto por idioma = severidade
// Low).
var weakPhrases = []string{
	// EN (NASA SATC + INCOSE GtWR v4 — lista do P-03 da base T1)
	"adequate", "appropriate", "applicable", "sufficient",
	"minimize", "maximize", "user-friendly", "fast", "reliable",
	"best", "superior", "and/or", "etc.", "but not limited to",
	"as appropriate", "where possible", "timely", "efficient",
	"state-of-the-art", "several", "many", "a few", "almost",
	"about", "approximate", "close to",
	// PT-BR (derivação org das listas EN + termos comuns de requisitos;
	// adjetivos com gênero/número explícitos)
	"adequado", "adequada", "adequados", "adequadas",
	"apropriado", "apropriada", "apropriados", "apropriadas",
	"aplicável", "aplicáveis", "suficiente", "suficientes", "minimizar",
	"maximizar", "máximo", "máxima", "máximos", "máximas",
	"mínimo", "mínima", "mínimos", "mínimas", "otimizar",
	"fácil", "fáceis", "fácil de usar", "fáceis de usar", "amigável",
	"amigáveis",
	"rápido", "rápida", "rápidos", "rápidas", "confiável",
	"confiáveis",
	"melhor", "melhores", "superior", "e/ou",
	"mas não limitado a", "quando aplicável", "se aplicável",
	"quando possível", "se possível", "onde aplicável", "onde possível",
	"quando necessário", "se necessário", "em tempo hábil",
	"tempestivo", "tempestiva", "tempestivos", "tempestivas",
	"pontual", "pontuais", "eficiente", "eficientes",
	"eficaz", "eficazes",
	"robusto", "robusta", "robustos", "robustas",
	"flexível", "flexíveis",
	// canônicos adicionais (tradução das listas EN NASA SATC/INCOSE GtWR v4)
	"estado da arte", "tecnologia de ponta", "de última geração",
	"ideal", "ideais", "significativo", "significativa", "significativos",
	"significativas", "significativamente", "substancial", "substanciais",
	"aceitável", "aceitáveis",
	// lacunas do léxico PT (varredura final): gaps nomeados na revisão
	// ("significativamente", "fácil"/"fáceis" solo — a frase fixa
	// "fácil de usar" segue reivindicando o span; femininos plurais dos
	// quantificadores) + plurais faltantes das famílias JÁ PRESENTES
	// (aplicáveis, amigáveis, confiáveis, aceitáveis, substanciais,
	// ideais, diversas) — mesma política data-driven, sem termo novo
	// solto inventado
	"diversos", "diversas", "muitos", "muitas", "alguns", "algumas",
	"poucos", "poucas", "quase",
	"aproximadamente", "aproximado", "aproximada", "aproximados",
	"aproximadas", "cerca de", "próximo de",
}

// weakPhrasesSorted — termos por tamanho decrescente (empate mantém a
// ordem do léxico): o termo mais longo reivindica o span primeiro, e o
// match contido ("aplicável" dentro de "quando aplicável") é descartado.
var weakPhrasesSorted = func() []string {
	s := make([]string, len(weakPhrases))
	copy(s, weakPhrases)
	sort.SliceStable(s, func(i, j int) bool { return len(s[i]) > len(s[j]) })
	return s
}()

// weakPhraseRes — padrões pré-compilados (case-insensitive unicode).
var weakPhraseRes = func() map[string]*regexp.Regexp {
	m := make(map[string]*regexp.Regexp, len(weakPhrases))
	for _, t := range weakPhrases {
		m[t] = regexp.MustCompile(`(?i)` + regexp.QuoteMeta(t))
	}
	return m
}()

// verifiableTokens — âncoras de verificabilidade (P-05/ISO 29148 — a
// metade faltante da singularidade): tokens de referência/mensuração
// declarada; qualquer dígito (valor/unidade com número) completa como
// âncora de métrica na detecção. Termos explícitos na lista
// (data-driven — sem regex de radical); unidades sem número ficam fora
// (já cobertas pelo dígito quando acompanhadas de um). EN: mesmos
// papéis dos tokens PT (quantificador de valor, referência e
// mensuração declarada) na versão inglesa.
var verifiableTokens = []string{
	"no mínimo", "no máximo", "ao menos", "pelo menos", "conforme",
	"listado", "reportado", "registrado", "medido",
	// EN (ISO 29148 — quantificador de valor, referência e mensuração)
	"at least", "at most", "according to",
	"measured", "reported", "listed", "recorded",
}

// verifiableTokenRes — padrões pré-compilados (case-insensitive unicode).
var verifiableTokenRes = func() map[string]*regexp.Regexp {
	m := make(map[string]*regexp.Regexp, len(verifiableTokens))
	for _, t := range verifiableTokens {
		m[t] = regexp.MustCompile(`(?i)` + regexp.QuoteMeta(t))
	}
	return m
}()

// verifiableNote — nota declarada da heurística (P-07): a ausência de
// âncora NÃO prova inverificabilidade — finding informativo, nunca
// veredito (e fora da rubrica v1: sem peso, sem suggest_markings).
const verifiableNote = "heurística de âncoras — ausência de âncora não prova inverificabilidade"

// metricAnchor* — exceção de âncora de métrica do P-03, REFINADA: o
// dígito precisa QUALIFICAR o termo. Janela = mesma frase após o termo
// (para em .!?; seguido de espaço/fim — ';' corta como fim de oração;
// cap de 30 tokens) e a âncora é metricamente flavored: ":<>%" no
// token, número colado em unidade ("200ms", "12kg", "2.5kg") ou
// dígito puro adjacente a token de unidade ("200 ms", "± 1 m").
// Trade-off declarado: quantificação por substantivo de contagem
// ("máximo de 10 usuários") NÃO ancora — o finding segue advisory (o
// juiz vê o span e decide). Finding continua sujeito a revisão.
const (
	metricAnchorTokens    = 30
	metricAnchorChars     = ":<>%"
	metricAnchorStopRunes = ".!?;\n"
)

// metricUnits — unidades reconhecidas pela âncora de métrica refinada
// (lowercase, sem pontuação — o token é trimado antes da consulta).
// Lista declarada e expansível (mesma política do léxico: base T1,
// severidade Low para vocabulário incompleto).
var metricUnits = map[string]bool{
	"ms": true, "s": true, "min": true, "h": true, "%": true,
	"m": true, "km": true, "cm": true, "mm": true,
	"kg": true, "g": true, "mg": true, "px": true, "pt": true,
	"byte": true, "bytes": true, "kb": true, "mb": true, "gb": true, "tb": true,
	"r$": true, "us$": true, "$": true, "reais": true, "centavos": true,
	"hora": true, "horas": true, "dia": true, "dias": true,
	"semana": true, "semanas": true, "mês": true, "meses": true,
	"ano": true, "anos": true, "segundo": true, "segundos": true,
	"minuto": true, "minutos": true, "°c": true,
}

// Detectores EARS (P-04) — flags estruturais por padrão declarado. No
// padrão EARS, pré-condição e gatilho são OPCIONAIS; sujeito e ação
// são obrigatórios (ears_ok = has_subject && has_action).
var (
	// modalRe — verbos modais PT/EN considerados (base da singularidade
	// e do has_action; heurística declarada). Plurais PT incluídos
	// ("deverão", "devem", "serão", "têm que", "precisam") — EARS
	// (has_subject/has_action) e a singularidade funcionam para sujeito
	// plural ("os usuários devem..."). Alternativas do MAIS LONGO para
	// o mais curto: sem o \b do regex (que é ASCII — quebra em
	// "deverá"), o filtro de boundary fica no wordBounded e o match
	// precisa engolir a palavra inteira antes do filtro (prefixo —
	// "deve" em "devem"/"deverão", "precisa" em "precisam" — só casaria
	// primeiro se vier antes e seria descartado pelo boundary).
	modalRe = regexp.MustCompile(`(?i)(precisam|deverão|tem que|têm que|precisa|deverá|devem|serão|shall|deve|será|will)`)

	// earsSubjectRe — sujeito antes do modal: artigo (o/a/os/as/the)
	// + nominal (até 4 palavras) + modal + boundary (classe unicode —
	// só MatchString, o consumo do caractere de borda é inofensivo).
	// Mesma alternância longest-first do modalRe (plurais incluídos).
	earsSubjectRe = regexp.MustCompile(`(?i)\b(o|a|os|as|the)\s+\S+(?:\s+\S+){0,4}\s+(?:precisam|deverão|tem que|têm que|precisa|deverá|devem|serão|shall|deve|será|will)(?:[^\p{L}\p{N}]|$)`)

	// earsConditionRe / earsTriggerRe — marcadores declarados
	// (word boundary + espaço seguinte; termos sem acento final, o \b
	// ASCII é suficiente na borda inicial).
	earsConditionRe = regexp.MustCompile(`(?i)\b(se|quando|enquanto|caso|if|when|while)\s`)
	earsTriggerRe   = regexp.MustCompile(`(?i)\b(quando|when)\s`)

	// wordRe — qualquer letra unicode (detecta prosseguimento lexical
	// após o modal).
	wordRe = regexp.MustCompile(`\p{L}`)
)

// wordBounded — word boundary unicode manual: o \b do regexp do Go é
// ASCII (word chars = [0-9A-Za-z_]) e falha em palavras terminadas com
// acento (ex.: "deverá" nunca casaria com \bdeverá\b). A rune adjacente
// ao match não pode ser letra/dígito unicode.
func wordBounded(text string, s, e int) bool {
	if s > 0 {
		if r, _ := utf8.DecodeLastRuneInString(text[:s]); unicode.IsLetter(r) || unicode.IsDigit(r) {
			return false
		}
	}
	if e < len(text) {
		if r, _ := utf8.DecodeRuneInString(text[e:]); unicode.IsLetter(r) || unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// modalMatches — ocorrências de modais com word boundary unicode.
func modalMatches(text string) [][]int {
	var out [][]int
	for _, loc := range modalRe.FindAllStringIndex(text, -1) {
		if wordBounded(text, loc[0], loc[1]) {
			out = append(out, loc)
		}
	}
	return out
}

// ---- tipos do output v2 ----

// WeakPhrase é uma ocorrência consolidada de weak phrase (P-03) com
// evidência citável (P-07).
type WeakPhrase struct {
	Term          string `json:"term"`
	Occurrences   int    `json:"occurrences"`
	FirstPosition int    `json:"first_position"` // índice de rune da 1ª ocorrência
	Excerpt       string `json:"excerpt"`        // trecho citado (evidência)
}

// EARS são os flags estruturais do padrão EARS (P-04).
type EARS struct {
	HasSubject   bool `json:"has_subject"`
	HasAction    bool `json:"has_action"`
	HasCondition bool `json:"has_condition"`
	HasTrigger   bool `json:"has_trigger"`
	EarsOK       bool `json:"ears_ok"` // has_subject && has_action
}

// Singularity é a checagem de singularidade (P-05): > 1 modal no
// requisito → possível não-singularidade (heurística declarada).
type Singularity struct {
	PossibleNonSingular bool     `json:"possible_non_singular"`
	ModalCount          int      `json:"modal_count"`
	Modals              []string `json:"modals"` // distintos, ordem da 1ª ocorrência
}

// Verifiable é a checagem de verificabilidade (P-05/ISO 29148 — a
// metade faltante da singularidade): âncoras de verificação no texto
// (qualquer dígito = métrica/valor; tokens de referência/mensuração
// declarada). ok = existe ao menos 1 âncora. Heurística declarada — a
// ausência de âncora não prova inverificabilidade; finding
// informativo, não é critério da rubrica v1 e não entra em
// suggest_markings.
type Verifiable struct {
	OK      bool     `json:"ok"`
	Anchors []string `json:"anchors"` // distintos, ordem da 1ª ocorrência
	Note    string   `json:"note"`    // heurística declarada
}

// Deterministic é o bloco dos detectores determinísticos (presente
// quando há text). Sem score — a pontuação fica no bloco da rubrica.
type Deterministic struct {
	WeakPhrases []WeakPhrase `json:"weak_phrases"`
	EARS        EARS         `json:"ears"`
	Singularity Singularity  `json:"singularity"`
	Verifiable  Verifiable   `json:"verifiable"`
}

// SuggestMarkings sugere marcações APENAS com evidência determinística
// — sugestão, nunca decisão: o juiz (LLM/humano) decide. Campos
// ausentes = sem evidência para a derivação.
type SuggestMarkings struct {
	C2 *bool `json:"c2,omitempty"` // false quando há weak phrase flagged
	C4 *bool `json:"c4,omitempty"` // false quando has_subject = false
}

// JudgeMarkings é o set completo de 1 juiz (item do array markings).
// Campos sem omitempty → required no schema do item gerado pelo SDK:
// set incompleto vira tool-error na validação do input.
type JudgeMarkings struct {
	C1 bool `json:"c1" jsonschema:"C1 met: explicit business rule (describes condition AND action, not just the what)"`
	C2 bool `json:"c2" jsonschema:"C2 met: vague terms defined (no vague term without metric, condition or reference)"`
	C3 bool `json:"c3" jsonschema:"C3 met: edge cases covered or clearly not applicable (empty, duplicate, out of range, null)"`
	C4 bool `json:"c4" jsonschema:"C4 met: clear actor/origin (who performs the action and/or where the data comes from)"`
	C5 bool `json:"c5" jsonschema:"C5 met: no conflict with existing requirements/checkpoints"`
}

// CriterionAggregate é a linha por critério da agregação de juízes
// (P-08).
type CriterionAggregate struct {
	ID        string `json:"id"`
	Met       bool   `json:"met"`
	VotesMet  int    `json:"votes_met"`
	Judges    int    `json:"judges"`
	Divergent bool   `json:"divergent"`
}

// Aggregation é o julgamento replicado (P-08): maioria simples por
// critério; empate → met=false + divergent=true (fail-closed — é um
// gate).
type Aggregation struct {
	Judges            int                  `json:"judges"`
	PerCriterion      []CriterionAggregate `json:"per_criterion,omitempty"`
	DivergentCriteria []string             `json:"divergent_criteria"`
}

// Output é o resultado v2 da tool gm_score_ambiguity: blocos
// deterministic + suggest_markings (quando há text), bloco de score da
// rubrica v1 (quando há marcações) e agregação de juízes (quando
// N >= 2). Os campos de score são ponteiros: o bloco some (omitempty)
// quando só text — e zeros legítimos do bloco (score 0 no all-miss,
// listas vazias) persistem quando o bloco existe (compat v1 byte a
// byte).
type Output struct {
	Deterministic   *Deterministic   `json:"deterministic,omitempty"`
	SuggestMarkings *SuggestMarkings `json:"suggest_markings,omitempty"`
	Aggregation     *Aggregation     `json:"aggregation,omitempty"`

	Score          *int        `json:"score,omitempty"`
	Threshold      *int        `json:"threshold,omitempty"`
	RubricVersion  *string     `json:"rubric_version,omitempty"`
	Classification *string     `json:"classification,omitempty"`
	Action         *string     `json:"action,omitempty"`
	Criteria       []Criterion `json:"criteria,omitempty"`
	CriteriaHit    []string    `json:"criteria_hit,omitempty"`
	CriteriaMiss   []string    `json:"criteria_miss,omitempty"`
	MissingPoints  *int        `json:"missing_points,omitempty"`
}

// RunV2 — entrada v2 da tool: text → detectores + sugestões;
// marcações → aritmética v1 (N=1, compat) + agregação por maioria
// (N >= 2, empate fail-closed). Função pura; a validação de
// cardinalidade do input (nenhum input, > 10 juízes, set legado
// incompleto) é do handler MCP.
func RunV2(text string, markings []Markings) Output {
	var out Output
	if strings.TrimSpace(text) != "" {
		d := AnalyzeText(text)
		out.Deterministic = &d
		out.SuggestMarkings = suggest(d)
	}
	if len(markings) == 0 {
		return out
	}
	judged := markings[0]
	if len(markings) > 1 {
		agg, m := Aggregate(markings)
		out.Aggregation = &agg
		judged = m
	}
	res := Run(judged)
	out.Score, out.Threshold = &res.Score, &res.Threshold
	out.RubricVersion = &res.RubricVersion
	out.Classification, out.Action = &res.Classification, &res.Action
	out.Criteria, out.CriteriaHit, out.CriteriaMiss = res.Criteria, res.CriteriaHit, res.CriteriaMiss
	out.MissingPoints = &res.MissingPoints
	return out
}

// suggest — apenas derivações suportadas por evidência determinística:
// c2 ← weak phrase flagged; c4 ← ausência de sujeito EARS. SUGESTÃO —
// o juiz decide; a tool nunca marca sozinha (P-10: caminho de correção
// sem veredito).
func suggest(d Deterministic) *SuggestMarkings {
	s := SuggestMarkings{}
	if len(d.WeakPhrases) > 0 {
		f := false
		s.C2 = &f
	}
	if !d.EARS.HasSubject {
		f := false
		s.C4 = &f
	}
	return &s
}

// Aggregate combina N sets de juízes por maioria simples por critério.
// Empate (votos*2 == N) resolve para met=false com divergent=true —
// fail-closed: é um gate (P-08; AP-05 — juiz único decide gate sensível).
func Aggregate(markings []Markings) (Aggregation, Markings) {
	n := len(markings)
	agg := Aggregation{
		Judges:            n,
		PerCriterion:      make([]CriterionAggregate, 0, 5),
		DivergentCriteria: []string{},
	}
	var combined Markings
	for _, c := range []struct {
		id    string
		votes func(m Markings) bool
		set   func(m *Markings, v bool)
	}{
		{"C1", func(m Markings) bool { return m.C1 }, func(m *Markings, v bool) { m.C1 = v }},
		{"C2", func(m Markings) bool { return m.C2 }, func(m *Markings, v bool) { m.C2 = v }},
		{"C3", func(m Markings) bool { return m.C3 }, func(m *Markings, v bool) { m.C3 = v }},
		{"C4", func(m Markings) bool { return m.C4 }, func(m *Markings, v bool) { m.C4 = v }},
		{"C5", func(m Markings) bool { return m.C5 }, func(m *Markings, v bool) { m.C5 = v }},
	} {
		votes := 0
		for _, m := range markings {
			if c.votes(m) {
				votes++
			}
		}
		tie := votes*2 == n
		met := votes*2 > n
		c.set(&combined, met)
		agg.PerCriterion = append(agg.PerCriterion, CriterionAggregate{
			ID: c.id, Met: met, VotesMet: votes, Judges: n, Divergent: tie,
		})
		if tie {
			agg.DivergentCriteria = append(agg.DivergentCriteria, c.id)
		}
	}
	return agg, combined
}

// AnalyzeText roda os detectores determinísticos sobre o texto do
// requisito: weak phrases com âncora de métrica (P-03), estrutura EARS
// (P-04), singularidade de modais e verificabilidade por âncoras
// (P-05). Heurísticas declaradas — o resultado é finding com evidência
// (P-07), não veredito.
func AnalyzeText(text string) Deterministic {
	return Deterministic{
		WeakPhrases: detectWeakPhrases(text),
		EARS:        detectEars(text),
		Singularity: detectSingularity(text),
		Verifiable:  detectVerifiable(text),
	}
}

// detectWeakPhrases — ocorrências consolidadas por termo (múltiplas
// ocorrências viram 1 finding com contagem), word boundary unicode,
// precedência do termo mais longo e exceção de âncora de métrica
// (P-03).
func detectWeakPhrases(text string) []WeakPhrase {
	type acc struct {
		count   int
		first   int
		excerpt string
	}
	found := map[string]*acc{}
	var claimed [][2]int // spans reivindicados por termos mais longos
	overlaps := func(s, e int) bool {
		for _, sp := range claimed {
			if s < sp[1] && sp[0] < e {
				return true
			}
		}
		return false
	}

	for _, term := range weakPhrasesSorted {
		for _, loc := range weakPhraseRes[term].FindAllStringIndex(text, -1) {
			s, e := loc[0], loc[1]
			// word boundary unicode: rune adjacente não pode ser letra/dígito
			if !wordBounded(text, s, e) {
				continue
			}
			// span já reivindicado por um termo mais longo → descarta
			if overlaps(s, e) {
				continue
			}
			// âncora de métrica/condição anexa → não é ocorrência de vagueza
			if metricAnchored(text[e:]) {
				continue
			}
			claimed = append(claimed, [2]int{s, e})
			a := found[term]
			if a == nil {
				a = &acc{first: utf8.RuneCountInString(text[:s]), excerpt: excerptAround(text, s, e)}
				found[term] = a
			}
			a.count++
		}
	}

	out := make([]WeakPhrase, 0, len(found))
	for _, term := range weakPhrasesSorted {
		if a, ok := found[term]; ok {
			out = append(out, WeakPhrase{
				Term: term, Occurrences: a.count,
				FirstPosition: a.first, Excerpt: a.excerpt,
			})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].FirstPosition < out[j].FirstPosition })
	return out
}

// metricAnchored — âncora de métrica REFINADA (exceção declarada do
// P-03): janela = mesma frase após o termo; ancora quando o token tem
// ":<>%", é dígito+unidade colados ("200ms") ou dígito puro adjacente
// a token de unidade ("200 ms"). Dígito de substantivo de contagem
// ("3 formatos") não ancora — trade-off documentado no consts acima.
func metricAnchored(rest string) bool {
	tokens := strings.Fields(sentenceWindow(rest))
	if len(tokens) > metricAnchorTokens {
		tokens = tokens[:metricAnchorTokens]
	}
	trimSet := ".,;:!?()[]{}\"'—–"
	for i, raw := range tokens {
		if strings.ContainsAny(raw, metricAnchorChars) {
			return true
		}
		trimmed := strings.ToLower(strings.Trim(raw, trimSet))
		if trimmed == "" {
			continue
		}
		// quantificação imediata: número (dígito ou decimal) nos 2
		// tokens seguintes ao termo ancora ("no mínimo em 3",
		// "máximo de 10") — o termo quantificador é o próprio
		// qualificador do valor
		if i < 2 && numericToken(trimmed) {
			return true
		}
		if digitUnitAnchor(trimmed, prevTrimmed(tokens, i, trimSet), nextTrimmed(tokens, i, trimSet)) {
			return true
		}
	}
	return false
}

// sentenceWindow — recorta no fim da frase (.!? seguido de espaço ou
// fim do texto) para a âncora não pular de oração; ponto decimal
// ("200.5") não corta — o dígito seguinte não é espaço. Recorte
// rune-safe: índice de rune não é offset de byte (string(runes[:i]),
// espelha excerptAround).
func sentenceWindow(rest string) string {
	runes := []rune(rest)
	for i, r := range runes {
		if strings.ContainsRune(metricAnchorStopRunes, r) {
			if i+1 >= len(runes) {
				return string(runes[:i])
			}
			if unicode.IsSpace(runes[i+1]) {
				return string(runes[:i])
			}
		}
	}
	return rest
}

// prevTrimmed/nextTrimmed — vizinho do token i já trimado e em
// minúsculas (para a consulta à tabela de unidades).
func prevTrimmed(tokens []string, i int, trimSet string) string {
	if i == 0 {
		return ""
	}
	return strings.ToLower(strings.Trim(tokens[i-1], trimSet))
}

func nextTrimmed(tokens []string, i int, trimSet string) string {
	if i+1 >= len(tokens) {
		return ""
	}
	return strings.ToLower(strings.Trim(tokens[i+1], trimSet))
}

// digitUnitAnchor — dígito puro ou decimal adjacente a unidade
// ("200 ms", "200.5 ms", "1 m") ou número com unidade colada
// ("200ms", "12kg", "2.5kg", "200.5ms"): o restante do token após a
// PARTE NUMÉRICA (dígitos com no máximo um ponto interior — a
// gramática do numericToken aplicada ao prefixo, via numericPrefix)
// precisa ser exatamente uma unidade da tabela. Unidade AVULSA sem
// dígito não ancora ("ms" solto, "(m)") — o contrato exige dígito no
// token ou no vizinho consultado.
func digitUnitAnchor(trimmed, prev, next string) bool {
	if numericToken(trimmed) {
		// número puro (inteiro ou decimal): ancora pelo vizinho de unidade
		return metricUnits[prev] || metricUnits[next]
	}
	if n := numericPrefix(trimmed); n > 0 && n < len(trimmed) {
		// número com sufixo colado: ancora só quando o restante é
		// unidade ("12kg", "2.5kg", "200.5ms") — "3formatos" não ancora
		return metricUnits[trimmed[n:]]
	}
	// sem parte numérica no início do token: unidade avulsa não ancora
	return false
}

// numericPrefix — comprimento do maior prefixo numérico de s (dígitos
// com no máximo um ponto interior — mesma gramática do numericToken);
// 0 quando o token não começa com número.
func numericPrefix(s string) int {
	dot, n := false, 0
	for _, r := range s {
		if unicode.IsDigit(r) {
			n++
			continue
		}
		if r == '.' && !dot && n > 0 {
			dot = true
			n++
			continue
		}
		break
	}
	return n
}

// numericToken — dígito puro ou decimal com um ponto interior
// ("200", "200.5"); usado pela âncora adjacente e pela quantificação
// imediata.
func numericToken(s string) bool {
	if s == "" {
		return false
	}
	dot := false
	for _, r := range s {
		if unicode.IsDigit(r) {
			continue
		}
		if r == '.' && !dot {
			dot = true
			continue
		}
		return false
	}
	return true
}

// excerptAround — janela de contexto ao redor do match (evidência
// P-07), ajustada às fronteiras de rune.
func excerptAround(text string, s, e int) string {
	const window = 30
	start := s - window
	if start < 0 {
		start = 0
	} else {
		for start > 0 && !utf8.RuneStart(text[start]) {
			start--
		}
	}
	end := e + window
	if end > len(text) {
		end = len(text)
	} else {
		for end < len(text) && !utf8.RuneStart(text[end]) {
			end++
		}
	}
	return strings.TrimSpace(text[start:end])
}

// detectEars — flags estruturais do padrão EARS (P-04): sujeito antes
// do modal e ação depois do modal são obrigatórios; condição e gatilho
// são opcionais (detecção apenas informativa).
func detectEars(text string) EARS {
	e := EARS{
		HasSubject:   earsSubjectRe.MatchString(text),
		HasCondition: earsConditionRe.MatchString(text),
		HasTrigger:   earsTriggerRe.MatchString(text),
	}
	// has_action: palavra após o modal (a 1ª com prosseguimento lexical decide)
	for _, loc := range modalMatches(text) {
		if wordRe.MatchString(text[loc[1]:]) {
			e.HasAction = true
			break
		}
	}
	e.EarsOK = e.HasSubject && e.HasAction
	return e
}

// detectSingularity — contagem de modais do requisito (P-05): mais de
// 1 → possível não-singularidade; modais distintos na ordem da 1ª
// ocorrência.
func detectSingularity(text string) Singularity {
	matches := modalMatches(text)
	distinct := make([]string, 0, len(matches))
	seen := map[string]bool{}
	for _, loc := range matches {
		m := strings.ToLower(text[loc[0]:loc[1]])
		if !seen[m] {
			seen[m] = true
			distinct = append(distinct, m)
		}
	}
	return Singularity{
		PossibleNonSingular: len(matches) > 1,
		ModalCount:          len(matches),
		Modals:              distinct,
	}
}

// detectVerifiable — âncoras de verificabilidade do texto (P-05/ISO
// 29148): qualquer dígito (métrica/valor — cobre unidades com número)
// ou token de referência/mensuração declarada, com word boundary
// unicode e case folding; âncoras distintas na ordem da 1ª ocorrência.
// Heurística declarada na note — ok=false não prova inverificabilidade.
func detectVerifiable(text string) Verifiable {
	type hit struct {
		pos  int
		name string
	}
	var hits []hit
	if idx := strings.IndexFunc(text, unicode.IsDigit); idx >= 0 {
		hits = append(hits, hit{pos: idx, name: "dígito"})
	}
	for _, tok := range verifiableTokens {
		for _, loc := range verifiableTokenRes[tok].FindAllStringIndex(text, -1) {
			if wordBounded(text, loc[0], loc[1]) {
				hits = append(hits, hit{pos: loc[0], name: tok})
			}
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].pos < hits[j].pos })
	anchors := make([]string, 0, len(hits))
	seen := map[string]bool{}
	for _, h := range hits {
		if !seen[h.name] {
			seen[h.name] = true
			anchors = append(anchors, h.name)
		}
	}
	return Verifiable{OK: len(anchors) > 0, Anchors: anchors, Note: verifiableNote}
}
