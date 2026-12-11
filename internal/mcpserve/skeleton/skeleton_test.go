package skeleton

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// renderFix — render de referência dos testes (pack neutro, nunca o de
// uma organização real — neutralidade é gate do repo).
func renderFix(t *testing.T, packID, domain, toolName, desc string) []RenderedFile {
	t.Helper()
	files := Render(packID, domain, toolName, desc)
	if len(files) != 3 {
		t.Fatalf("Render devolveu %d arquivos, want 3", len(files))
	}
	return files
}

func byRel(t *testing.T, files []RenderedFile, rel string) RenderedFile {
	t.Helper()
	for _, f := range files {
		if f.Rel == rel {
			return f
		}
	}
	t.Fatalf("rel %s ausente do render", rel)
	return RenderedFile{}
}

// Render: 3 arquivos da convenção, tokens substituídos, marker na 1ª linha.
func TestRenderFilesAndTokens(t *testing.T) {
	files := renderFix(t, "meupack", "ocr", "ocr_image", "ecoa a mensagem")
	rels := []string{"mcp/server.js", "mcp/server.test.mjs", "mcp/tools/ocr_image.js"}
	for i, want := range rels {
		if files[i].Rel != want {
			t.Errorf("files[%d].Rel = %q, want %q", i, files[i].Rel, want)
		}
	}
	server := string(byRel(t, files, "mcp/server.js").Data)
	if !strings.HasPrefix(server, "// gm-mcp-skeleton: v1 (padrao estrutural MCP Golmet — regenerar via gm_pack_mcp_upgrade)\n") {
		t.Errorf("marker não é a 1ª linha do server:\n%.120s", server)
	}
	if !strings.Contains(server, `SERVER_INFO = { name: 'pack-meupack', version: packVersion() }`) {
		t.Errorf("SERVER_INFO com __PACK_ID__ não substituído")
	}
	if !strings.Contains(server, "[pack-meupack] tool com erro em") {
		t.Errorf("prefixo stderr [pack-<id>] ausente")
	}
	tool := string(byRel(t, files, "mcp/tools/ocr_image.js").Data)
	for _, want := range []string{`name: "ocr_image"`, `domain: "ocr"`, "echo: args.message", "readOnlyHint: true", "idempotentHint: true", "openWorldHint: false", "additionalProperties: false"} {
		if !strings.Contains(tool, want) {
			t.Errorf("tool de exemplo sem %q", want)
		}
	}
	test := string(byRel(t, files, "mcp/server.test.mjs").Data)
	if !strings.Contains(test, `'pack-meupack'`) {
		t.Errorf("server_test.mjs sem o nome pack-<id>")
	}
}

// Neutralização (gate do repo — TestNeutralidadeConteudoEmbarcado é o
// espelho no coredata): ZERO literal "techminds" (nem variando case) nos 3
// renderizados, e nenhum token residual "__...".
func TestRenderNeutralizacao(t *testing.T) {
	files := renderFix(t, "meupack", "dominio", "dominio_exemplo", "")
	for _, f := range files {
		lower := strings.ToLower(string(f.Data))
		if strings.Contains(lower, "techminds") {
			t.Errorf("%s contém literal de cliente (techminds)", f.Rel)
		}
		for _, tok := range []string{"__PACK_ID__", "__TOOL_DOMAIN_JSON__", "__TOOL_NAME_JSON__", "__TOOL_DESCRIPTION_JSON__"} {
			if strings.Contains(string(f.Data), tok) {
				t.Errorf("%s contém token residual %s", f.Rel, tok)
			}
		}
		if bytes.Contains(f.Data, []byte("\r")) {
			t.Errorf("%s com CR (EOL canônico do kit é LF)", f.Rel)
		}
	}
	// tool_description vazio → default derivado do domínio (não string vazia);
	// o token JSON fornece AS ASPAS — literal duplo no render
	tool := string(byRel(t, files, "mcp/tools/dominio_exemplo.js").Data)
	if !strings.Contains(tool, `description: "tool de exemplo do skeleton (read-only) — substitua pela tool real do domínio dominio"`) {
		t.Errorf("default de description ausente: %s", tool)
	}
}

// Render é determinístico: duas chamadas → bytes idênticos (o upgrade
// compara hash antes/depois de tools/ e o check compara versões — a saída
// estável é premissa).
func TestRenderDeterministico(t *testing.T) {
	a := Render("meupack", "ocr", "ocr_image", "desc")
	b := Render("meupack", "ocr", "ocr_image", "desc")
	for i := range a {
		if !bytes.Equal(a[i].Data, b[i].Data) {
			t.Errorf("render não determinístico em %s", a[i].Rel)
		}
	}
}

// jsStringLiteral: escapa aspas/backslash/controles (json.Marshal), U+2028/
// U+2029 viram escapes e o resultado vem COM as aspas duplas.
func TestJsStringLiteral(t *testing.T) {
	if got := jsStringLiteral("plain"); got != `"plain"` {
		t.Errorf("plain = %s, want %q", got, `"plain"`)
	}
	if got := jsStringLiteral(`a"b\c`); got != `"a\"b\\c"` {
		t.Errorf("aspas/backslash sem escape: %s", got)
	}
	if got := jsStringLiteral("a\u2028b\u2029c"); got != `"a\u2028b\u2029c"` {
		t.Errorf("U+2028/2029 sem escape: %s", got)
	}
	if got := jsStringLiteral("linha\nnova"); got != `"linha\nnova"` {
		t.Errorf("controle sem escape: %s", got)
	}
}

// FIX 2 (HIGH): description hostil do model NÃO vira código — o render
// produz string segura (sem breakout), `node --check` PASSA no arquivo
// gerado e a description sobrevive como DADO (round-trip do literal).
func TestRenderHostileDescription(t *testing.T) {
	hostile := `x', domain: (require('child_process').execSync('node -e "process.exit(2)"')), foo: 'y`
	files := Render("meupack", "ocr", "ocr_image", hostile)
	data := byRel(t, files, "mcp/tools/ocr_image.js").Data
	tool := string(data)

	// sem execução crua: a dupla aspa interna está ESCAPADA — a sequência
	// crua `e "process.exit` (fecharia a string e viraria código) não existe
	if strings.Contains(tool, `e "process.exit(2)"`) {
		t.Errorf("breakout: aspa crua no render:\n%s", tool)
	}
	if !strings.Contains(tool, `\"process.exit(2)\"`) {
		t.Errorf("description não foi embutida como literal escapado:\n%s", tool)
	}

	// sintaxe JS válida (o node --check do guard real passaria)
	check := func() bool {
		bin, err := exec.LookPath("node")
		if err != nil {
			return false
		}
		dst := filepath.Join(t.TempDir(), "ocr_image.js")
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			t.Fatal(err)
		}
		return exec.Command(bin, "--check", dst).Run() == nil
	}
	if !check() {
		t.Errorf("node --check do render hostil falhou (JS inválido):\n%s", tool)
	}

	// sobrevive como DADO: o literal JSON embutido decodifica para a
	// description original (round-trip)
	re := regexp.MustCompile(`description: (("(?:[^"\\]|\\.)*"))`)
	m := re.FindStringSubmatch(tool)
	if m == nil {
		t.Fatalf("literal da description não encontrado:\n%s", tool)
	}
	var got string
	if err := json.Unmarshal([]byte(m[1]), &got); err != nil {
		t.Fatalf("literal não é JSON válido: %v", err)
	}
	if got != hostile {
		t.Errorf("description alterada no round-trip:\n got %q\nwant %q", got, hostile)
	}
}

// Parse do marker: v1/v99 presentes; spacing variado casa; ausente → false.
func TestParseMarker(t *testing.T) {
	cases := []struct {
		name string
		line string
		want int
		ok   bool
	}{
		{"v1", "// gm-mcp-skeleton: v1 (padrao estrutural MCP Golmet — regenerar via gm_pack_mcp_upgrade)\nresto", 1, true},
		{"v99", "// gm-mcp-skeleton: v99 (x)\nresto", 99, true},
		{"spacing", "// gm-mcp-skeleton:   v7\nresto", 7, true},
		{"marker fora da 1ª linha", "// server custom\ncode(); // gm-mcp-skeleton: v1\n", 0, false},
		{"sem marker", "// server MCP custom do operador\nconst x = 1;\n", 0, false},
	}
	for _, tc := range cases {
		got, ok := ParseMarker([]byte(tc.line))
		if ok != tc.ok || got != tc.want {
			t.Errorf("%s: ParseMarker = (%d,%v), want (%d,%v)", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

// CompareSkeleton: ok / desatualizado / mais-novo-que-embedded (jamais
// downgrade) / sem-marker via CompareData.
func TestCompareSkeleton(t *testing.T) {
	embedded := EmbeddedVersion()
	if embedded != 1 {
		t.Fatalf("EmbeddedVersion = %d, want 1 (skeleton v1)", embedded)
	}
	if got := CompareSkeleton(embedded); got != StatusOK {
		t.Errorf("mesma versão = %q, want ok", got)
	}
	if got := CompareSkeleton(embedded - 1); got != StatusOutdated {
		t.Errorf("versão menor = %q, want desatualizado", got)
	}
	if got := CompareSkeleton(99); got != StatusNewer {
		t.Errorf("v99 = %q, want mais-novo-que-embedded (NUNCA sugerir downgrade)", got)
	}
	if got := CompareData([]byte("// server custom sem marker\n")); got != StatusNoMarker {
		t.Errorf("sem marker = %q, want sem-marker", got)
	}
	if got := CompareData([]byte("// gm-mcp-skeleton: v99\n")); got != StatusNewer {
		t.Errorf("CompareData v99 = %q, want mais-novo-que-embedded", got)
	}
	if got := string(StatusOK); got != "ok" {
		t.Errorf("StatusOK = %q, want ok (valor do contrato do check)", got)
	}
	if got := string(StatusOutdated); got != "desatualizado" {
		t.Errorf("StatusOutdated = %q, want desatualizado", got)
	}
	if got := string(StatusNewer); got != "mais-novo-que-embedded" {
		t.Errorf("StatusNewer = %q, want mais-novo-que-embedded", got)
	}
	if got := string(StatusNoMarker); got != "sem-marker" {
		t.Errorf("StatusNoMarker = %q, want sem-marker", got)
	}
}
