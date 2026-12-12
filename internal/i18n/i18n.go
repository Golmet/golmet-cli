// Package i18n fornece o catálogo de mensagens user-facing do golmet-cli:
// keys em dot-notation flat, base canônica EN embarcada (locales/en.yaml —
// fonte das keys) com pt-BR como locale secundário também embarcado
// (locales/pt-BR.yaml).
//
// Cadeia de resolução do locale: SetLocale explícito > env GOLMET_LOCALE >
// golmet.yaml (i18n.locale — walk-up com herança a partir do dir base,
// workspace.go, D1) > locale do OS (LC_ALL/LANG, prefixo de 2 letras) > en.
// Aliases normalizados (pt/pt-BR/pt_BR → pt-BR); desconhecido → en
// silencioso (D3 — nunca erro, nunca bloqueia).
//
// Fallback de key: locale ativo → EN (base canônica) → marcador visível
// "??<key>??" em T / fallback explícito em TDefault — nunca panica.
//
// Além do embed, locales EXTRAS podem vir de um diretório em runtime:
// env GOLMET_EXTRA_LOCALES_DIR (alias GOLMET_LOCALES_DIR — primeira
// não-vazia vence). Cada *.yaml do diretório (não-recursivo) tem
// nome-base lowercased = código do locale — ex.: es.yaml → es;
// pt-BR.yaml → override do pt-BR embedado; en.yaml → override da base
// EN no RENDER (por design). Valores externos vencem os embedados para o
// mesmo locale/key; keys ausentes caem na cadeia embedada (fallback EN).
// IMPORTANTE (freeze da referência): o override altera só o RENDER — a
// REFERÊNCIA dos checks (cobertura/paridade/staleness/seed do scaffold)
// é sempre o EN embedado PURO (enCatalog/localepack.go).
// Falha de leitura/parse de um arquivo = skip do arquivo (error mode
// continue — nunca panica, nunca bloqueia os demais locales).
//
// Os catálogos são parseados uma única vez (sync.Once) a partir do embed
// + diretório externo; falha de parse degrada para catálogo vazio
// (marcador), sem crash. Reload() re-executa a carga completa (testes e
// futuro reload de --locale).
package i18n

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

//go:embed locales/en.yaml locales/pt-BR.yaml locales/en/*.yaml locales/pt-BR/*.yaml
var localeFS embed.FS

// BaseLocale - base canônica do catálogo (fonte das keys e fallback final).
const BaseLocale = "en"

// EnvLocale - env var consultada na cadeia de resolução do locale.
const EnvLocale = "GOLMET_LOCALE"

// Diretório externo de locales extras (carregados em runtime sobre os
// embedados). Primeira env não-vazia vence; nenhuma definida = skip
// (sem erro).
const (
	EnvExtraLocalesDir = "GOLMET_EXTRA_LOCALES_DIR"
	EnvLocalesDir      = "GOLMET_LOCALES_DIR" // alias aceito
)

// baseFiles - catálogo base por locale (fonte das keys). Locale novo =
// nova linha + arquivo YAML base em locales/.
var baseFiles = map[string]string{
	"en":    "locales/en.yaml",
	"pt-BR": "locales/pt-BR.yaml",
}

var (
	loadOnce sync.Once
	// catalogs — locale normalizado → key → valor (flat dot-notation).
	// EFETIVO: embed + override externo via env (o que o RENDER serve).
	catalogs map[string]map[string]string
	// reference — o embedado PURO (sem o merge externo). É a REFERÊNCIA
	// dos checks de paridade (cobertura/staleness/seed do scaffold/
	// orphans de override): um en.yaml de pack altera o render (runtime,
	// por design do loader) mas NUNCA a base canônica contra a qual os
	// gates computam (freeze §6 — PR hostil de pack não substitui a
	// referência nem envenena o seed).
	reference map[string]map[string]string

	mu       sync.RWMutex
	explicit bool   // SetLocale já foi chamado? (env/OS só resolvem o default)
	current  string // locale ativo quando explicit
)

// parseCatalogs lê e parseia os YAML embedados: base por locale
// (baseFiles) + merge dos arquivos de domínio em locales/<locale>/*.yaml
// (um arquivo por domínio — batches paralelos escrevem arquivos disjuntos).
// Falha de leitura/parse = catálogo vazio para o locale (T cai no
// marcador/fallback - nunca panica).
func parseCatalogs() {
	catalogs = make(map[string]map[string]string, len(baseFiles))
	reference = make(map[string]map[string]string, len(baseFiles))
	for loc, file := range baseFiles {
		cat := map[string]string{}
		if data, err := localeFS.ReadFile(file); err == nil {
			var m map[string]string
			if uerr := yaml.Unmarshal(data, &m); uerr == nil && m != nil {
				cat = m
			}
		}
		// merge dos arquivos de domínio do locale (ex.: locales/en/doctor.yaml)
		if matches, gerr := fs.Glob(localeFS, "locales/"+loc+"/*.yaml"); gerr == nil {
			for _, mf := range matches {
				if mdata, merr := localeFS.ReadFile(mf); merr == nil {
					var mm map[string]string
					if muerr := yaml.Unmarshal(mdata, &mm); muerr == nil && mm != nil {
						for k, v := range mm {
							cat[k] = v
						}
					}
				}
			}
		}
		// cópia PRÉ-merge externo = referência congelada (§6)
		ref := make(map[string]string, len(cat))
		for k, v := range cat {
			ref[k] = v
		}
		reference[loc] = ref
		catalogs[loc] = cat
	}
	mergeExternalCatalogs()
}

// extraLocalesDir devolve o diretório externo de locales extras: primeira
// env não-vazia (EnvExtraLocalesDir → EnvLocalesDir alias); "" = sem
// diretório (skip, sem erro).
func extraLocalesDir() string {
	for _, k := range []string{EnvExtraLocalesDir, EnvLocalesDir} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}

// localeNameRe — contrato do código de locale externo: base de 2-3 letras
// ASCII + subtags opcionais (letras/números após hífen). O nome vira
// CAMINHO DE ARQUIVO (<locale>.yaml no --dir) e cabeçalho do catálogo —
// `/`, `\`, `..`, pontuação e vazios são recusados ANTES (choke point de
// traversal/injection: CLI e MCP passam por aqui).
var localeNameRe = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z0-9]+)*$`)

// localeKey — normalização SEM validação (chaves internas de map; entrada
// já canônica ou uso de lookup): lowercased, `_` → `-`, pt-br → pt-BR.
func localeKey(base string) string {
	l := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(base, "_", "-")))
	if l == "pt-br" {
		return "pt-BR"
	}
	return l
}

// ErrInvalidLocale — sentinel do choke point (errors.Is).
var ErrInvalidLocale = errors.New("invalid locale code")

// LocaleNameError — código de locale recusado pelo choke point. O render
// da mensagem é LAZY (no .Error()): durante o parse dos catálogos o
// arquivo de nome hostil é apenas SKIPADO — chamar T() ali re-entraria no
// sync.Once do load (deadlock clássico). Quem imprime o erro (CLI/MCP)
// roda sempre pós-load e recebe a mensagem localizada.
type LocaleNameError struct{ Raw string }

func (e *LocaleNameError) Error() string { return T("i18n.err.invalid_locale", e.Raw) }
func (e *LocaleNameError) Unwrap() error { return ErrInvalidLocale }

// ExternalLocaleName — o nome canônico do locale externo COM VALIDAÇÃO
// ( choke point do engine; espelhos mcpserve/core-lint foram consumidos
// aqui). Normaliza (lowercase, `_`→`-`, pt-br→pt-BR) e EXIGE que o
// resultado case localeNameRe — erro explícito (nunca silencioso) para
// `../evil`, `a/b`, `..`, `pt-BR!` e vazios. Ex.: fr, pt-PT, zh-Hans ok.
func ExternalLocaleName(base string) (string, error) {
	l := localeKey(base)
	if !localeNameRe.MatchString(l) {
		return "", &LocaleNameError{Raw: base}
	}
	return l, nil
}

// mergeExternalCatalogs carrega *.yaml do diretório externo (não-recursivo):
// nome-base do arquivo = código do locale (es.yaml → es; pt-BR.yaml →
// override do pt-BR embedado; en.yaml → override da base EN — por design).
// Valores externos vencem os embedados para o mesmo locale/key. Dir
// inexistente/ilegível = no-op; falha de leitura/parse de um arquivo = skip
// do arquivo (nunca panica, nunca bloqueia os demais locales).
func mergeExternalCatalogs() {
	dir := extraLocalesDir()
	if dir == "" {
		return
	}
	entries, err := os.ReadDir(dir) // dir inexistente → no-op
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".yaml") {
			continue
		}
		loc, lerr := ExternalLocaleName(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())))
		if lerr != nil {
			continue // nome fora do contrato: arquivo skipado (mesmo error-mode de parse)
		}
		data, rerr := os.ReadFile(filepath.Join(dir, e.Name()))
		if rerr != nil {
			continue
		}
		var m map[string]string
		if uerr := yaml.Unmarshal(data, &m); uerr != nil || m == nil {
			continue
		}
		cat, ok := catalogs[loc]
		if !ok {
			cat = map[string]string{}
			catalogs[loc] = cat
		}
		for k, v := range m {
			cat[k] = v
		}
	}
}

// load garante o parse único dos catálogos.
func load() { loadOnce.Do(parseCatalogs) }

// Reload força a recarga completa dos catálogos (embed + diretório externo
// via env) e limpa o cache de resolução de workspace (o disco pode ter
// mudado — o walk-up re-resolve). Para testes e futuro reload de locale em
// runtime; chamador único por design (startup CLI / testes — não à prova
// de T() concorrente).
func Reload() {
	wsMu.Lock()
	wsCache = map[string]WorkspaceI18n{}
	wsMu.Unlock()
	loadOnce = sync.Once{}
	load()
}

// CanonicalLocale devolve a forma canônica de l como CHAVE de catálogo
// (mesma normalização do normalize: trim, lowercase, `_` → `-`, alias
// pt/pt-br → pt-BR) SEM o fallback en. É a chave contra a qual "este locale
// tem catálogo próprio?" deve ser consultada — o doctor (D3, advisory de
// locale declarado sem catálogo) precisa distinguir "desconhecido cai em en
// silencioso" (normalize, render) da chave crua que o catálogo teria.
func CanonicalLocale(l string) string {
	l = strings.ToLower(strings.TrimSpace(strings.ReplaceAll(l, "_", "-")))
	if l == "pt" || l == "pt-br" {
		return "pt-BR"
	}
	return l
}

// normalize mapeia variantes de locale para os suportados: pt/pt-BR/pt_BR →
// pt-BR (alias do CanonicalLocale); locale presente no catálogo (embedado
// ou externo) → sua chave canônica; qualquer outra variante desconhecida →
// en (base canônica).
func normalize(l string) string {
	l = CanonicalLocale(l)
	if _, ok := catalogs[l]; ok {
		return l
	}
	return BaseLocale
}

// resolveDefault — locale sem SetLocale explícito: env GOLMET_LOCALE >
// golmet.yaml (i18n.locale via walk-up do workspace — workspace.go; D1:
// primeiro yaml com locale declarado vence, produto herda a org) >
// OS (LC_ALL tem precedência sobre LANG; prefixo de 2 letras) > en.
// Locale desconhecido — na env OU no yaml — → en silencioso (D3).
func resolveDefault() string {
	if v := strings.TrimSpace(os.Getenv(EnvLocale)); v != "" {
		return normalize(v)
	}
	if w := workspaceI18n(); w.Locale != "" {
		return normalize(w.Locale)
	}
	for _, k := range []string{"LC_ALL", "LANG"} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			if len(v) > 2 {
				v = v[:2]
			}
			return normalize(v)
		}
	}
	return BaseLocale
}

// SetLocale fixa o locale ativo (normalizado; desconhecido → en). Depois da
// primeira chamada, env/OS deixam de ser consultados até novo SetLocale.
func SetLocale(l string) {
	load()
	mu.Lock()
	defer mu.Unlock()
	explicit = true
	current = normalize(l)
}

// Locale devolve o locale ativo normalizado: SetLocale explícito > env
// GOLMET_LOCALE > golmet.yaml (i18n.locale, walk-up — workspace.go) >
// OS (LC_ALL/LANG) > en. O lock é solto antes de resolveDefault: a
// resolução pode ler o disco (walk-up) e não deve segurar o RLock; a
// janela de corrida com SetLocale é a mesma já aceita da leitura de env.
func Locale() string {
	load()
	mu.RLock()
	if explicit {
		l := current
		mu.RUnlock()
		return l
	}
	mu.RUnlock()
	return resolveDefault()
}

// T resolve key no catálogo do locale ativo com fallback EN; key ausente em
// ambos → marcador visível "??<key>??" (nunca panica). Com args, aplica
// fmt.Sprintf sobre o valor do catálogo; sem args, o valor volta cru
// ('%' literal não vira verbo).
func T(key string, a ...any) string {
	v, ok := lookup(key)
	if !ok {
		return "??" + key + "??"
	}
	return format(v, a)
}

// TDefault idem T, usando fallback (formatado com os mesmos args) no lugar
// do marcador quando a key não existe nem no locale ativo nem no EN.
func TDefault(key, fallback string, a ...any) string {
	v, ok := lookup(key)
	if !ok {
		v = fallback
	}
	return format(v, a)
}

// lookup — locale ativo → EN (base canônica). ok=false = key inexistente.
func lookup(key string) (string, bool) {
	load()
	loc := Locale()
	if loc != BaseLocale {
		if v, ok := catalogs[loc][key]; ok {
			return v, true
		}
	}
	if v, ok := catalogs[BaseLocale][key]; ok {
		return v, true
	}
	return "", false
}

// format — fmt.Sprintf apenas quando há args (valor sem args volta cru).
// A SAÍDA passa por sanitizeOutput (§ render humano sem escapes).
func format(v string, a []any) string {
	if len(a) == 0 {
		return sanitizeOutput(v)
	}
	return sanitizeOutput(fmt.Sprintf(v, a...))
}

// ansiRe — sequências de escape ANSI: CSI (\x1b[ … byte final @-~) e OSC
// (\x1b] … BEL ou ST, terminador opcional = consome até o fim). Valor
// hostil de catálogo não controla o terminal do operador.
var ansiRe = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)?`)

// needsSanitize — guard barato: há ESC, C0 fora de \n\r\t ou DEL?
func needsSanitize(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\n' || c == '\r' || c == '\t' {
			continue
		}
		if c < 0x20 || c == 0x7f {
			return true
		}
	}
	return false
}

// sanitizeOutput — o render (T/TDefault/FormatPlural) sai SEM escapes ANSI
// (CSI/OSC) e SEM controles C0/DEL, PRESERVANDO \n \r \t (catálogos
// legítimos têm quebra de linha e tabulação). Degradação visível e
// inofensiva: o texto continua, o controle some.
func sanitizeOutput(s string) string {
	if !needsSanitize(s) {
		return s
	}
	s = ansiRe.ReplaceAllLiteralString(s, "")
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if (r < 0x20 && r != '\n' && r != '\r' && r != '\t') || r == 0x7f {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
