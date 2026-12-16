package frontmatter

import (
	"os"
	"strings"
	"testing"

	"github.com/Golmet/golmet-cli/internal/i18n"
)

// TestMain pinna o locale EN para o binário de teste: as asserções ancoram
// os outputs EN do catálogo (independente do LANG/GOLMET_LOCALE da máquina).
// O comportamento de produção segue a cadeia de resolução normal (env/OS).
func TestMain(m *testing.M) {
	i18n.SetLocale("en")
	os.Exit(m.Run())
}

func TestExtractValid(t *testing.T) {
	in := "---\nstatus: confirmed\nanchor: RN-001\nrequires: [file, ask, kit]\nquoted: \"draft 1\"\ncomments: draft # nota\n---\n# Corpo\n"
	doc, has, err := Extract(in)
	if err != nil || !has {
		t.Fatalf("Extract falhou: has=%v err=%v", has, err)
	}
	if got := doc.Fields["status"].Str; got != "confirmed" {
		t.Errorf("status = %q", got)
	}
	if got := doc.Fields["anchor"].Str; got != "RN-001" {
		t.Errorf("anchor = %q", got)
	}
	arr := doc.Fields["requires"]
	if !arr.IsArr || strings.Join(arr.Arr, ",") != "file,ask,kit" {
		t.Errorf("requires = %+v", arr)
	}
	if got := doc.Fields["quoted"].Str; got != "draft 1" {
		t.Errorf("quoted = %q", got)
	}
	if got := doc.Fields["comments"].Str; got != "draft" {
		t.Errorf("comentário não ignorado: %q", got)
	}
	if !strings.HasPrefix(doc.Body, "# Corpo") {
		t.Errorf("body = %q", doc.Body)
	}
	if doc.KeyLines["status"] != 2 {
		t.Errorf("KeyLines[status] = %d", doc.KeyLines["status"])
	}
}

func TestExtractMapOneLevel(t *testing.T) {
	in := "---\ndegrades:\n  ask: chat-stop\nname: gm-x\n---\n"
	doc, has, err := Extract(in)
	if err != nil || !has {
		t.Fatalf("Extract falhou: %v", err)
	}
	m := doc.Fields["degrades"]
	if !m.IsMap || m.Map["ask"] != "chat-stop" {
		t.Errorf("degrades = %+v", m)
	}
}

func TestNoFrontMatter(t *testing.T) {
	_, has, err := Extract("# só corpo\n")
	if has || err != nil {
		t.Errorf("has=%v err=%v", has, err)
	}
}

func TestExtractErrors(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"sem fechamento", "---\nstatus: draft\n", "closing delimiter"},
		{"multiline |", "---\nstatus: |\n  draft\n---\n", "multiline"},
		{"multiline >", "---\ndescription: >\n  texto\n---\n", "multiline"},
		{"anchor &", "---\nstatus: &x draft\n---\n", "anchor"},
		{"alias *", "---\nstatus: *x\n---\n", "alias"},
		{"tag !!", "---\nstatus: !!str draft\n---\n", "tag"},
		{"aspas abertas", "---\nstatus: \"draft\n---\n", "unclosed quotes"},
		{"array aberto", "---\ntags: [a, b\n---\n", "not closed"},
		{"aninhamento 2 níveis", "---\na:\n  b:\n    c: 1\n---\n", "1 level"},
		{"chave duplicada", "---\nstatus: draft\nstatus: done\n---\n", "duplicate key"},
		{"linha sem chave", "---\nsó texto\n---\n", "key: value"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, has, err := Extract(tc.in)
			if !has {
				t.Fatalf("esperava FM detectado")
			}
			if err == nil {
				t.Fatalf("esperava erro, veio nil")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("erro %q não contém %q", err.Error(), tc.want)
			}
		})
	}
}

func TestParseBlock(t *testing.T) {
	fields, err := ParseBlock("methodology: 1\ncontainer: false\nproducts: [A, B]\n# comentário solto\n")
	if err != nil {
		t.Fatalf("ParseBlock: %v", err)
	}
	if fields["methodology"].Str != "1" {
		t.Errorf("methodology = %q", fields["methodology"].Str)
	}
	if !fields["products"].IsArr || len(fields["products"].Arr) != 2 {
		t.Errorf("products = %+v", fields["products"])
	}
}

// TestParseBlockI18nSectionAdditive — a seção i18n: (DESIGN-GO-I18N-CONFIG
// §1) é aditiva ao subset §6.1 e parseia nos 3 contextos reais de
// golmet.yaml (container de org, produto na org, standalone) como mapa de
// 1 nível em Value.Map — sem tocar nos campos existentes. golmet.yaml SEM
// i18n mantém o field set byte-idêntico (comportamento atual).
func TestParseBlockI18nSectionAdditive(t *testing.T) {
	// container de org com i18n
	fields, err := ParseBlock("methodology: 1\ncontainer: true\nproducts: [FasTo, Groom]\n" +
		"i18n:\n  locale: es\n  artifact_locale: es\n")
	if err != nil {
		t.Fatalf("container com i18n: %v", err)
	}
	if fields["container"].Str != "true" || len(fields["products"].Arr) != 2 {
		t.Errorf("campos existentes alterados: container=%q products=%+v",
			fields["container"].Str, fields["products"])
	}
	i18n, ok := fields["i18n"]
	if !ok || !i18n.IsMap {
		t.Fatalf("i18n = %+v, want mapa", fields["i18n"])
	}
	if i18n.Map["locale"] != "es" || i18n.Map["artifact_locale"] != "es" {
		t.Errorf("i18n.Map = %+v, want locale/artifact_locale es", i18n.Map)
	}

	// standalone com source opcional
	fields, err = ParseBlock("methodology: 1\ni18n:\n  locale: it\n  source: packs/org/i18n/cli\n")
	if err != nil {
		t.Fatalf("standalone com i18n: %v", err)
	}
	if got := fields["i18n"].Map; got["locale"] != "it" || got["source"] != "packs/org/i18n/cli" {
		t.Errorf("standalone i18n.Map = %+v", got)
	}

	// sem i18n: field set byte-idêntico ao de hoje
	fields, err = ParseBlock("methodology: 1\ncontainer: true\nproducts: [A]\n")
	if err != nil {
		t.Fatalf("sem i18n: %v", err)
	}
	if _, ok := fields["i18n"]; ok {
		t.Errorf("field i18n fantasma num yaml sem i18n")
	}
	if fields["methodology"].Str != "1" || fields["container"].Str != "true" {
		t.Errorf("campos base alterados: %+v", fields)
	}
}
