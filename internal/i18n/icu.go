// ICU plurals — subconjunto MÍNIMO e interno (SEM dependência externa).
//
// Sintaxe suportada (única construção): expressões plural de contagem,
// embutidas em qualquer lugar do valor do catálogo:
//
//	{count, plural, one {…} other {…}}
//
// Seletores aceitos: `one`, `other` e os demais nomes CLDR (`zero`, `two`,
// `few`, `many`) por completude gramatical — mas a RESOLUÇÃO só produz
// `one`/`other` para os locales embarcados (tabela pluralRules abaixo), e
// exatos `=N` (`=0 {…}`) têm precedência. Dentro do ramo escolhido:
//
//   - `{count}` é substituído pelo valor da contagem;
//   - verbos fmt (%s, %d, %q, …) consomem os args RESTANTES de TPlural
//     (a contagem nunca entra no Sprintf — quem imprime o número é {count}).
//
// FORA DE ESCOPO (documentado como subset): select, ordinal, offset,
// matcher de argumentos nomeados além de `count`, aninhamento de expressões
// plural. Chaves de texto com chaves literais que NÃO seguem a gramática
// `{count, plural, …}` passam verbatim (o parser conta o balanceamento e
// copia o grupo literal intacto — snippets de código em mensagens seguem
// funcionando). Uma expressão que COMEÇA como plural mas é malformada
// degrada visivelmente: TPlural devolve o valor cru (nunca panica).
//
// Categorias CLDR são HARDCODED para os locales servidos (sem tabela
// externa): en/de/es → one (inteiro 1)/other; ja → other apenas; pt →
// one/other com a ressalva do one (CLDR pt: i = 0..1, incluindo frações
// 0<x<1; aqui simplificado para inteiros 0 e 1 — frações caem em other).
// Locale desconhecido herda a regra en.
//
// Catálogos MISTOS continuam válidos: valores sem sintaxe plural consumidos
// via TPlural formatam no estilo legado com a contagem ANTEPOSTA aos args
// (TPlural("k", n) ≡ T("k", n) para "%d arquivo(s)") — a migração de keys
// "(s)" para ICU é incremental, key a key.
package i18n

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// pluralExprRe — o DIÁRIO DE BORDO do subset: esta expressão decide o que
// "parece plural" no valor (hasPluralExpr) e o parser exige exatamente
// essa cabeça. `{count}` dentro dos ramos é resolvido à parte.
var pluralExprRe = regexp.MustCompile(`\{\s*count\s*,\s*plural\s*,`)

// pluralCountRe — o placeholder {count} dentro do ramo escolhido.
var pluralCountRe = regexp.MustCompile(`\{\s*count\s*\}`)

// pluralSelectors — nomes de categoria aceitos na gramática (CLDR 6 +
// exatos =N). A resolução só emite one/other/=N para os locales servidos.
var pluralSelectors = map[string]bool{
	"one": true, "other": true, "zero": true, "two": true, "few": true, "many": true,
}

// pluralRules — categoria "one" por PREFIXO de locale (2 letras). Hardcoded
// por design (sem tabela CLDR externa); locale ausente → regra en.
// A ressalva do pt está no comentário do pacote (frações → other aqui).
var pluralRules = map[string]func(n float64, isInt bool) bool{
	"en": func(n float64, isInt bool) bool { return isInt && n == 1 },
	"de": func(n float64, isInt bool) bool { return isInt && n == 1 },
	"es": func(n float64, isInt bool) bool { return isInt && n == 1 },
	"pt": func(n float64, isInt bool) bool { return isInt && (n == 0 || n == 1) },
	"ja": func(float64, bool) bool { return false }, // ja: other apenas
}

// pluralBlock — uma expressão plural parseada: ramos por seletor na ordem
// do valor (a resolução consulta; a ordem não interfere).
type pluralBlock struct {
	branches []pluralBranch
}

type pluralBranch struct {
	selector string // "one" | "other" | "=0" | …
	text     string // texto do ramo (com {count} e verbos fmt ainda crus)
}

// hasPluralExpr — o valor contém a cabeça de uma expressão plural?
func hasPluralExpr(v string) bool { return pluralExprRe.MatchString(v) }

// TPlural resolve key com sintaxe plural ICU para o locale ativo:
// seleção de categoria por count (tabela pluralRules + exatos =N),
// substituição de {count} no ramo e formatação dos verbos fmt com os args
// restantes. Key ausente → marcador visível (como T). Valor sem sintaxe
// plural → formatação legado com count anteposto (≡ T(key, count, a...)).
func TPlural(key string, count any, a ...any) string {
	v, ok := lookup(key)
	if !ok {
		return "??" + key + "??"
	}
	return FormatPlural(v, Locale(), count, a)
}

// FormatPlural resolve os blocos plural de v para locale/count. Sem blocos
// plural → formatação legado com a contagem ANTEPOSTA aos args — apenas
// quando o valor consome verbos fmt (valor sem verbo volta cru: a contagem
// seria um EXTRA fantasma do Sprintf). Malformado → v cru (degradação
// visível e honesta — nunca panica).
func FormatPlural(v, locale string, count any, a []any) string {
	if !hasPluralExpr(v) {
		if len(rawVerbs(v)) == 0 {
			return sanitizeOutput(v)
		}
		return format(v, append([]any{count}, a...))
	}
	out, err := resolvePlural(v, locale, count)
	if err != nil {
		return sanitizeOutput(v)
	}
	if len(a) > 0 {
		return sanitizeOutput(fmt.Sprintf(out, a...))
	}
	return sanitizeOutput(out)
}

// ValidateICU valida TODAS as expressões plural de um valor (uso do lint —
// check "icu"): gramática bem-formada, seletores conhecidos e ramo `other`
// presente em cada bloco. nil = valor conforme o subset.
func ValidateICU(v string) error {
	_, err := validatePlural(v)
	return err
}

// resolvePlural percorre v: texto literal copiado (grupos de chaves não
// plural viram verbatim), expressões plural resolvidas pela categoria do
// count no locale.
func resolvePlural(v, locale string, count any) (string, error) {
	var b strings.Builder
	i := 0
	for i < len(v) {
		if v[i] != '{' {
			b.WriteByte(v[i])
			i++
			continue
		}
		consumed, block, isPlural, err := parsePluralExpr(v[i:])
		if err != nil {
			return "", err
		}
		if !isPlural {
			// grupo literal (ex.: snippet de código) — copia verbatim,
			// saltando o grupo balanceado inteiro.
			end := matchBrace(v[i:])
			if end < 0 {
				b.WriteByte(v[i])
				i++
				continue
			}
			b.WriteString(v[i : i+end+1])
			i += end + 1
			continue
		}
		branch, ok := selectBranch(block, locale, count)
		if !ok {
			return "", fmt.Errorf("icu: no branch for count %v in locale %s", count, locale)
		}
		b.WriteString(pluralCountRe.ReplaceAllLiteralString(branch.text, countString(count)))
		i += consumed
	}
	return b.String(), nil
}

// validatePlural — mesmo caminho do parser, sem resolver: valida gramática,
// seletores e presença de `other` em cada bloco.
func validatePlural(v string) ([]pluralBlock, error) {
	var blocks []pluralBlock
	i := 0
	for i < len(v) {
		if v[i] != '{' {
			i++
			continue
		}
		consumed, block, isPlural, err := parsePluralExpr(v[i:])
		if err != nil {
			return nil, err
		}
		if !isPlural {
			end := matchBrace(v[i:])
			if end < 0 {
				i++
				continue
			}
			i += end + 1
			continue
		}
		if !block.hasSelector("other") {
			return nil, fmt.Errorf("icu: plural block without `other` branch")
		}
		blocks = append(blocks, *block)
		i += consumed
	}
	return blocks, nil
}

// parsePluralExpr tenta parsear UMA expressão plural no início de s
// (s[0] == '{'). Devolve:
//
//	consumed — bytes consumidos quando isPlural (ou do offset seguro p/
//	           continuar o scan quando literal);
//	block    — o bloco parseado (nil quando literal);
//	isPlural — s segue a gramática {count, plural, …}?
//	err      — malformada (parece plural e quebra no meio).
//
// Texto com chaves que NÃO abre plural (ex.: "{x}") é literal: o caller
// copia o grupo balanceado via matchBrace.
func parsePluralExpr(s string) (consumed int, block *pluralBlock, isPlural bool, err error) {
	if s[0] != '{' {
		return 0, nil, false, nil
	}
	i := 1
	skipWS(s, &i)
	arg, next := readIdent(s, i)
	if arg != "count" {
		return 0, nil, false, nil
	}
	i = next
	skipWS(s, &i)
	if i >= len(s) || s[i] != ',' {
		return 0, nil, false, fmt.Errorf("icu: expected ',' after plural argument")
	}
	i++
	skipWS(s, &i)
	kind, next := readIdent(s, i)
	if kind == "" {
		return 0, nil, false, fmt.Errorf("icu: expected plural kind")
	}
	if kind != "plural" {
		// select/ordinal e afins: fora do subset — tratado como literal
		// (sem erro; o texto segue verbatim).
		return 0, nil, false, nil
	}
	i = next
	skipWS(s, &i)
	if i >= len(s) || s[i] != ',' {
		return 0, nil, false, fmt.Errorf("icu: expected ',' before plural branches")
	}
	i++

	block = &pluralBlock{}
	for {
		skipWS(s, &i)
		if i >= len(s) {
			return 0, nil, false, fmt.Errorf("icu: unterminated plural expression")
		}
		selector, next := readSelector(s, i)
		if selector == "" {
			return 0, nil, false, fmt.Errorf("icu: expected selector (one/other/=N) at byte %d", i)
		}
		if !isSelectorValid(selector) {
			return 0, nil, false, fmt.Errorf("icu: unknown selector %q", selector)
		}
		i = next
		skipWS(s, &i)
		if i >= len(s) || s[i] != '{' {
			return 0, nil, false, fmt.Errorf("icu: expected '{' after selector %s", selector)
		}
		end := matchBrace(s[i:])
		if end < 0 {
			return 0, nil, false, fmt.Errorf("icu: unterminated branch for selector %s", selector)
		}
		block.branches = append(block.branches, pluralBranch{
			selector: selector,
			text:     s[i+1 : i+end],
		})
		i += end + 1
		skipWS(s, &i)
		if i >= len(s) {
			return 0, nil, false, fmt.Errorf("icu: unterminated plural expression")
		}
		switch s[i] {
		case '}': // fim da expressão
			return i + 1, block, true, nil
		case ',': // offset/other options — fora do subset
			return 0, nil, false, fmt.Errorf("icu: plural options beyond the subset (offset?) are not supported")
		default:
			continue // próximo seletor
		}
	}
}

// selectBranch — exatos =N primeiro; senão a categoria do locale; `other`
// é o fecho obrigatório (validado no parse/validate).
func selectBranch(b *pluralBlock, locale string, count any) (pluralBranch, bool) {
	if n, isInt := asCount(count); isInt {
		exact := "=" + strconv.FormatInt(int64(n), 10)
		for _, br := range b.branches {
			if br.selector == exact {
				return br, true
			}
		}
	}
	cat := pluralCategory(locale, count)
	for _, br := range b.branches {
		if br.selector == cat {
			return br, true
		}
	}
	for _, br := range b.branches {
		if br.selector == "other" {
			return br, true
		}
	}
	return pluralBranch{}, false
}

// pluralCategory — tabela hardcoded (ver pluralRules): prefixo do locale →
// one/other. Desconhecido → en.
func pluralCategory(locale string, count any) string {
	rule, ok := pluralRules[localePrefix(locale)]
	if !ok {
		rule = pluralRules["en"]
	}
	n, isInt := asCount(count)
	if rule(n, isInt) {
		return "one"
	}
	return "other"
}

// localePrefix — "pt-BR" → "pt" (o prefixo de 2 letras é a chave da tabela).
func localePrefix(locale string) string {
	l := strings.ToLower(strings.TrimSpace(locale))
	if len(l) > 2 {
		l = l[:2]
	}
	return l
}

// asCount normaliza a contagem: numéricos Go (inteiros e floats) →
// (valor, é-integral). Não numérico → (0, false) — cai em other.
func asCount(c any) (float64, bool) {
	switch v := c.(type) {
	case int:
		return float64(v), true
	case int8:
		return float64(v), true
	case int16:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint8:
		return float64(v), true
	case uint16:
		return float64(v), true
	case uint32:
		return float64(v), true
	case uint64:
		return float64(v), true
	case float32:
		f := float64(v)
		return f, f == math.Trunc(f)
	case float64:
		return v, v == math.Trunc(v)
	default:
		return 0, false
	}
}

// countString — representação textual do {count} no ramo.
func countString(c any) string {
	if n, ok := asCount(c); ok && n == math.Trunc(n) {
		return strconv.FormatInt(int64(n), 10)
	}
	return fmt.Sprint(c)
}

// isSelectorValid — nome CLDR ou exato =N.
func isSelectorValid(s string) bool {
	if strings.HasPrefix(s, "=") {
		_, err := strconv.Atoi(s[1:])
		return err == nil
	}
	return pluralSelectors[s]
}

// skipWS avança i sobre espaços.
func skipWS(s string, i *int) {
	for *i < len(s) && (s[*i] == ' ' || s[*i] == '\t' || s[*i] == '\n' || s[*i] == '\r') {
		*i++
	}
}

// readIdent lê [A-Za-z_][A-Za-z0-9_]* a partir de i.
func readIdent(s string, i int) (string, int) {
	start := i
	if i >= len(s) || !isIdentStart(s[i]) {
		return "", i
	}
	i++
	for i < len(s) && (isIdentStart(s[i]) || s[i] >= '0' && s[i] <= '9') {
		i++
	}
	return s[start:i], i
}

func isIdentStart(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// readSelector lê um seletor: `=N` ou ident.
func readSelector(s string, i int) (string, int) {
	if i < len(s) && s[i] == '=' {
		j := i + 1
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j > i+1 {
			return s[i:j], j
		}
		return "", i
	}
	return readIdent(s, i)
}

// matchBrace — índice do '}' que fecha o '{' em s[0], contando
// aninhamento; -1 sem fecho.
func matchBrace(s string) int {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// hasSelector consulta direta (usada pelo validate).
func (b *pluralBlock) hasSelector(sel string) bool {
	for _, br := range b.branches {
		if br.selector == sel {
			return true
		}
	}
	return false
}
