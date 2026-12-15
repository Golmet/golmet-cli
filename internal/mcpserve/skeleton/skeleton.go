// Package skeleton — template VERSIONADO do server MCP padrão de state
// pack (skeleton v1, derivado do server endurecido da organização — bateria
// de wire 53 PASS — neutralizado para o core: zero identidade de cliente).
// Render gera os 3 arquivos da convenção (<pack>/mcp/server.js,
// server.test.mjs e tools/<nome>.js); o marker da 1ª linha permite ao
// gm_pack_mcp_check detectar drift e ao gm_pack_mcp_upgrade propagar a
// versão embutida SEM tocar em mcp/tools/** (tools do operador preservadas).
package skeleton

import (
	"embed"
	"encoding/json"
	"io/fs"
	"regexp"
	"strconv"
	"strings"

	"github.com/Golmet/golmet-cli/internal/core/content"
)

// SkeletonVersion — versão do skeleton embutido (o N do marker
// `gm-mcp-skeleton: vN`). Subir a versão = editar os templates e este
// constant juntos; gm_pack_mcp_check passa a reportar desatualizado.
const SkeletonVersion = "v1"

//go:embed template/server.js.tmpl
//go:embed template/tool_example.js.tmpl
//go:embed template/server_test.mjs.tmpl
var templateFS embed.FS

// Status é o resultado da comparação da versão do marker contra a embutida.
type Status string

const (
	StatusOK       Status = "ok"                     // marker == embutida
	StatusOutdated Status = "desatualizado"          // marker < embutida — upgrade proponível
	StatusNewer    Status = "mais-novo-que-embedded" // marker > embutida — JAMAIS sugerir downgrade
	StatusNoMarker Status = "sem-marker"             // server custom — upgrade só com force
)

// markerRe — o marker vive na PRIMEIRA linha do server gerado (contrato do
// template); o parse é deliberadamente restrito à 1ª linha: um server
// custom que apenas CITE o marker no meio do código não conta como gerado.
var markerRe = regexp.MustCompile(`gm-mcp-skeleton:\s*v(\d+)`)

// ParseMarker extrai a versão do marker da 1ª linha; ausente → (0, false).
func ParseMarker(data []byte) (int, bool) {
	line := data
	if i := strings.IndexByte(string(data), '\n'); i >= 0 {
		line = data[:i]
	}
	m := markerRe.FindStringSubmatch(strings.TrimRight(string(line), "\r"))
	if m == nil {
		return 0, false
	}
	v, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, false
	}
	return v, true
}

// EmbeddedVersion — o N do SkeletonVersion ("v1" → 1).
func EmbeddedVersion() int {
	v, err := strconv.Atoi(strings.TrimPrefix(SkeletonVersion, "v"))
	if err != nil {
		return 0
	}
	return v
}

// CompareSkeleton classifica a versão corrente do server contra a embutida.
// Versão mais nova que a embutida NUNCA vira sugestão de downgrade — é
// estado declarado (o pack está à frente do binário).
func CompareSkeleton(current int) Status {
	embedded := EmbeddedVersion()
	switch {
	case current == embedded:
		return StatusOK
	case current < embedded:
		return StatusOutdated
	default:
		return StatusNewer
	}
}

// CompareData — conveniência: lê o marker do conteúdo e classifica; sem
// marker → StatusNoMarker (server custom — upgrade só com force).
func CompareData(data []byte) Status {
	v, ok := ParseMarker(data)
	if !ok {
		return StatusNoMarker
	}
	return CompareSkeleton(v)
}

// RenderedFile é um arquivo renderizado (caminho relativo à raiz do pack).
type RenderedFile struct {
	Rel  string // slash canônico: mcp/server.js, mcp/server.test.mjs, mcp/tools/<nome>.js
	Data []byte // LF canônico, sem BOM (mesma normalização do materialize)
}

// jsStringLiteral — input do model vira um literal de string JS SEGURO:
// json.Marshal (escapa aspas duplas, backslash e caracteres de controle) e
// U+2028/U+2029 literais → escapes \u2028/\u2029 (JSON permite, JS-clássico
// não). Retorna COM as aspas duplas — o template NÃO as fornece. Um valor
// hostil sobrevive como DADO, nunca como código (defesa HIGH de injeção).
func jsStringLiteral(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		return `""`
	}
	out := strings.ReplaceAll(string(b), "\u2028", `\u2028`)
	return strings.ReplaceAll(out, "\u2029", `\u2029`)
}

// Render gera os 3 arquivos da convenção com os tokens substituídos por
// strings.Replacer (NUNCA text/template — as chaves {} do JS conflitam com
// a sintaxe de ação). tool_description vazio → default derivado do domínio.
// Segurança: os tokens alimentados por input do model
// (__TOOL_DOMAIN_JSON__/__TOOL_NAME_JSON__/__TOOL_DESCRIPTION_JSON__) são
// interpolados via jsStringLiteral e os templates NÃO fornecem aspas —
// interpolação crua em contexto de string JS = execução de código. O
// __PACK_ID__ é file-fed (não-model) e fica INERTE pela allowlist de id
// (pack.IDPattern validada no ParseSpec e re-checada nas tools).
func Render(packID, domain, toolName, toolDescription string) []RenderedFile {
	if strings.TrimSpace(toolDescription) == "" {
		toolDescription = "tool de exemplo do skeleton (read-only) — substitua pela tool real do domínio " + domain
	}
	repl := strings.NewReplacer(
		"__PACK_ID__", packID,
		"__TOOL_DOMAIN_JSON__", jsStringLiteral(domain),
		"__TOOL_NAME_JSON__", jsStringLiteral(toolName),
		"__TOOL_DESCRIPTION_JSON__", jsStringLiteral(toolDescription),
	)
	files := []struct{ tmpl, rel string }{
		{"template/server.js.tmpl", "mcp/server.js"},
		{"template/server_test.mjs.tmpl", "mcp/server.test.mjs"},
		{"template/tool_example.js.tmpl", "mcp/tools/" + toolName + ".js"},
	}
	out := make([]RenderedFile, 0, len(files))
	for _, f := range files {
		data, err := fs.ReadFile(templateFS, f.tmpl)
		if err != nil {
			// template embutido ilegível = erro de build do kit, não do caller
			panic("skeleton: template embutido ilegível " + f.tmpl + ": " + err.Error())
		}
		out = append(out, RenderedFile{
			Rel:  f.rel,
			Data: content.Normalize([]byte(repl.Replace(string(data)))),
		})
	}
	return out
}
