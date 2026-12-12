// Resolução do locale/artifact_locale a partir do golmet.yaml do workspace
// (DESIGN-GO-I18N-CONFIG §2-§4 — decisões D1/D2/D3).
//
// D1 — walk-up com herança: a partir do dir base, sobe até a raiz
// procurando golmet.yaml. Regra única, sem modo especial para container:
// o PRIMEIRO yaml com i18n.locale declarado é a ÂNCORA do locale (produto
// faz override da org; produto sem locale herda a org; container sem
// locale → OS/en, comportamento atual). artifact_locale/source seguem a
// mesma herança por chave: o primeiro valor declarado mais próximo (até a
// âncora, inclusive) vence — produto que declara só artifact_locale não é
// ignorado, e o locale continua herdando da org.
//
// D2 — i18n.artifact_locale é o default de idioma de ARTEFATO do workspace
// (R2 semeia quando o delegador não especifica; o pedido vence o default).
// Exposto por ArtifactLocale() como valor RAW declarado, independente de
// SetLocale (dimensão distinta da de interface).
//
// D3 — fail-open, nunca bloqueia: arquivo ausente/ilegível/yaml quebrado =
// skip do arquivo (walk continua); valor não-string = chave ignorada (por
// chave); locale declarado sem catálogo = en silencioso (normalize).
//
// O parse da seção vive AQUI com yaml.v3 direto: o loader não pode
// importar internal/core/frontmatter (ciclo — frontmatter importa i18n
// para as mensagens de erro). A tolerância do loader é maior que o subset
// normativo de escrita (frontmatter rejeita array dentro de mapa com erro
// estruturado; aqui a chave não-string é só ignorada — leitura nunca
// bloqueia, escrita mantém o contrato §6.1).
//
// Cache: o caminho quente Locale()/T() resolve o workspace a cada render —
// a resolução fica cached por dir base (o disco não muda no meio de um run
// de CLI; Reload() e SetBaseDir limpam). ResolveWorkspaceI18n é a
// superfície SEM cache (sempre lê o disco) para o doctor/MCP da Wave 2,
// que gravam o yaml e precisam de leitura fresca no mesmo processo.
package i18n

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

// WorkspaceI18n — a seção i18n de um golmet.yaml com os valores DECLARADOS
// (raw, trimmed — sem normalização). A normalização para o render acontece
// na cadeia Locale(); o valor bruto é o que o doctor/MCP (Wave 2) precisam
// para o advisory D3 "declara X mas nenhum catálogo foi encontrado".
type WorkspaceI18n struct {
	Locale         string // i18n.locale declarado ("" = ausente)
	ArtifactLocale string // i18n.artifact_locale declarado ("" = ausente)
	Source         string // i18n.source declarado ("" = ausente; wiring de catálogos é Wave 2)
}

var (
	wsMu         sync.Mutex
	wsBase       string // SetBaseDir — raiz de busca explícita (abs)
	wsBaseSet    bool
	wsDefault    string // CWD sticky, capturado uma vez por processo
	wsDefaultSet bool
	wsCache      map[string]WorkspaceI18n // dir base → resolução (caminho quente Locale()/T())
)

// SetBaseDir define o dir base do walk-up de workspace (DESIGN §4: "o
// MCP/gm_i18n_* passam o workspace delas; CLI usa o CWD"). Normalizado para
// caminho absoluto; vazio reseta para o default (CWD sticky). Limpa o cache
// de resolução — mudar de base é mudar de contexto de workspace.
func SetBaseDir(dir string) {
	wsMu.Lock()
	defer wsMu.Unlock()
	dir = strings.TrimSpace(dir)
	if dir != "" {
		if abs, aerr := filepath.Abs(dir); aerr == nil {
			dir = abs
		}
		wsBase, wsBaseSet = dir, true
	} else {
		wsBase, wsBaseSet = "", false
	}
	wsCache = map[string]WorkspaceI18n{}
}

// InvalidateWorkspace limpa o cache de resolução de workspace (DESIGN-GO-I18N-CONFIG
// §6: consumidores long-running como o server MCP chamam após gravar o yaml do
// workspace - a cadeia Locale()/T() re-resolve no mesmo processo). Diferente de
// Reload, que re-parseia os catálogos embedados (chamador único por design - não
// à prova de T() concorrente). Seguro para chamadas concorrentes: wsMu protege
// o cache.
func InvalidateWorkspace() {
	wsMu.Lock()
	defer wsMu.Unlock()
	wsCache = map[string]WorkspaceI18n{}
}

// wsBaseDir devolve o dir base atual: SetBaseDir explícito > CWD (sticky —
// capturado uma vez; o CLI não chdir e os consumidores MCP passam a base
// explicitamente). Falha de Getwd degrada para "." (o walk a partir de "."
// não encontra raiz acima e devolve config vazia — nunca erro).
func wsBaseDir() string {
	wsMu.Lock()
	defer wsMu.Unlock()
	if wsBaseSet {
		return wsBase
	}
	if !wsDefaultSet {
		if wd, err := os.Getwd(); err == nil {
			wsDefault = wd
		} else {
			wsDefault = "."
		}
		wsDefaultSet = true
	}
	return wsDefault
}

// resolveWorkspaceI18n — o walk-up D1. Ancora no PRIMEIRO golmet.yaml (subindo)
// com i18n.locale declarado; artifact_locale/source vencem por chave no
// declarado-mais-próximo até a âncora inclusive (chaves ACIMA da âncora são
// invisíveis — o yaml âncora é a configuração do workspace).
func resolveWorkspaceI18n(startDir string) WorkspaceI18n {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		dir = startDir
	}
	var out WorkspaceI18n
	for {
		if w, ok := readWorkspaceI18nFile(dir); ok {
			if out.Locale == "" && w.Locale != "" {
				out.Locale = w.Locale
			}
			if out.ArtifactLocale == "" && w.ArtifactLocale != "" {
				out.ArtifactLocale = w.ArtifactLocale
			}
			if out.Source == "" && w.Source != "" {
				out.Source = w.Source
			}
			if out.Locale != "" {
				break // âncora D1: primeiro yaml com locale declarado vence
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break // raiz (volume) — fim do walk
		}
		dir = parent
	}
	return out
}

// readWorkspaceI18nFile lê a seção i18n do golmet.yaml do dir. ok=false =
// arquivo ausente/ilegível/yaml quebrado/seção ausente ou não-mapa — o
// chamador segue o walk (fail-open D3). Valores não-string são ignorados
// POR CHAVE (assert de tipo sobre map[string]any): locale: [es], 123 ou
// true não ancoram nem quebram a herança; string vazia também não (""
// = não declarado). BOM é tolerado (mesmo tratamento do frontmatter).
func readWorkspaceI18nFile(dir string) (WorkspaceI18n, bool) {
	data, err := os.ReadFile(filepath.Join(dir, "golmet.yaml"))
	if err != nil {
		return WorkspaceI18n{}, false
	}
	var doc map[string]any
	if uerr := yaml.Unmarshal(bytes.TrimPrefix(data, []byte("\uFEFF")), &doc); uerr != nil || doc == nil {
		return WorkspaceI18n{}, false
	}
	sec, ok := doc["i18n"].(map[string]any)
	if !ok {
		return WorkspaceI18n{}, false
	}
	var w WorkspaceI18n
	if v, ok := sec["locale"].(string); ok {
		w.Locale = strings.TrimSpace(v)
	}
	if v, ok := sec["artifact_locale"].(string); ok {
		w.ArtifactLocale = strings.TrimSpace(v)
	}
	if v, ok := sec["source"].(string); ok {
		w.Source = strings.TrimSpace(v)
	}
	return w, true
}

// workspaceI18n — resolução do dir base atual COM cache por dir (o caminho
// quente Locale()/T() chama por render; sem cache, cada T() faria
// stat/read de até N dirs). Miss concorrente re-walka e grava o mesmo
// valor (idempotente, inofensivo). Disco mudou no meio do processo →
// Reload(); processo MCP que grava o yaml → ResolveWorkspaceI18n (fresh).
func workspaceI18n() WorkspaceI18n {
	dir := wsBaseDir()
	wsMu.Lock()
	if w, ok := wsCache[dir]; ok {
		wsMu.Unlock()
		return w
	}
	wsMu.Unlock()
	w := resolveWorkspaceI18n(dir)
	wsMu.Lock()
	if wsCache == nil {
		wsCache = map[string]WorkspaceI18n{}
	}
	wsCache[dir] = w
	wsMu.Unlock()
	return w
}

// ResolveWorkspaceI18n devolve a resolução walk-up a partir de startDir SEM
// cache (sempre lê o disco). Superfície para o doctor/MCP da Wave 2: o
// advisory D3 precisa do valor DECLARADO (mesmo desconhecido) e
// gm_i18n_config grava o yaml e valida com leitura fresca no mesmo processo.
func ResolveWorkspaceI18n(startDir string) WorkspaceI18n {
	return resolveWorkspaceI18n(startDir)
}

// ArtifactLocale devolve o i18n.artifact_locale resolvido do workspace
// (walk-up D1, mesmo cache do locale; "" = ausente — D2: o R2 só semeia
// quando declarado, e o pedido do delegador vence o default). Valor RAW
// declarado e INDEPENDENTE de SetLocale: é a dimensão de idioma de
// artefato, não a de interface.
func ArtifactLocale() string {
	return workspaceI18n().ArtifactLocale
}
