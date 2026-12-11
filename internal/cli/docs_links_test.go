// docs_links_test.go — a trava de regressão dos links RELATIVOS da doc
// pública: README*.md na raiz + docs/**/*.md. Cada `](path)` e
// `href="path"` relativo é resolvido a partir do arquivo que o contém
// (sem o #fragmento) e o destino precisa existir no repo. URLs externas
// (http/https/mailto), âncoras puras (#...) e o conteúdo de blocos
// cercados (```/~~~) e de code spans inline ficam fora — são exemplo, não
// navegação.
package cli

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var (
	mdLinkRe   = regexp.MustCompile(`\]\(\s*<?([^)\s>]+)>?(?:\s+"[^"]*")?\s*\)`)
	hrefRe     = regexp.MustCompile(`href="([^"]+)"`)
	codeSpanRe = regexp.MustCompile("`[^`]*`")
)

// docsLinkTargets extrai os alvos de link do conteúdo markdown, ignorando
// blocos cercados e code spans inline.
func docsLinkTargets(content string) []string {
	var targets []string
	inFence := false
	fence := ""
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if inFence {
			if strings.HasPrefix(trimmed, fence) {
				inFence = false
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = true
			fence = trimmed[:3]
			continue
		}
		line = codeSpanRe.ReplaceAllString(line, "")
		for _, m := range mdLinkRe.FindAllStringSubmatch(line, -1) {
			targets = append(targets, m[1])
		}
		for _, m := range hrefRe.FindAllStringSubmatch(line, -1) {
			targets = append(targets, m[1])
		}
	}
	return targets
}

// docsLinkIsLocal diz se o alvo é um caminho relativo verificável (não
// URL externa nem âncora pura) e devolve o caminho sem fragmento/query.
func docsLinkIsLocal(target string) (string, bool) {
	if target == "" || strings.HasPrefix(target, "#") {
		return "", false
	}
	lower := strings.ToLower(target)
	for _, scheme := range []string{"http://", "https://", "mailto:"} {
		if strings.HasPrefix(lower, scheme) {
			return "", false
		}
	}
	if i := strings.IndexAny(target, "#?"); i >= 0 {
		target = target[:i]
	}
	if target == "" {
		return "", false
	}
	if decoded, err := url.PathUnescape(target); err == nil {
		target = decoded
	}
	return target, true
}

func TestDocsLinkTargets(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    []string
	}{
		{"markdown link", "see [a](b.md) now", []string{"b.md"}},
		{"link with title", `[a](b.md "title")`, []string{"b.md"}},
		{"href", `<a href="x.pt-br.md">PT</a>`, []string{"x.pt-br.md"}},
		{"broken double paren", "[a]((b).pt-br.md)", []string{"(b"}},
		{"fenced block ignored", "```\n[a](nope.md)\n```\n[c](d.md)", []string{"d.md"}},
		{"tilde fence ignored", "~~~md\n[a](nope.md)\n~~~", nil},
		{"code span ignored", "`[a](nope.md)` and [c](d.md)", []string{"d.md"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := docsLinkTargets(tc.content)
			if strings.Join(got, "|") != strings.Join(tc.want, "|") {
				t.Errorf("docsLinkTargets(%q) = %v, want %v", tc.content, got, tc.want)
			}
		})
	}
}

func TestDocsLinkIsLocal(t *testing.T) {
	cases := []struct {
		target string
		want   string
		local  bool
	}{
		{"https://example.com/x.md", "", false},
		{"http://example.com", "", false},
		{"mailto:a@b.c", "", false},
		{"#section", "", false},
		{"overview.md#section", "overview.md", true},
		{"../README.md", "../README.md", true},
		{"a%20b.md", "a b.md", true},
	}
	for _, tc := range cases {
		t.Run(tc.target, func(t *testing.T) {
			got, local := docsLinkIsLocal(tc.target)
			if got != tc.want || local != tc.local {
				t.Errorf("docsLinkIsLocal(%q) = (%q, %v), want (%q, %v)", tc.target, got, local, tc.want, tc.local)
			}
		})
	}
}

// TestDocsRelativeLinksResolve falha listando arquivo → link quando um
// link relativo da doc pública aponta para um destino inexistente.
// docs/design/** entra na varredura: hoje não tem link quebrado, então não
// há motivo para exceção.
func TestDocsRelativeLinksResolve(t *testing.T) {
	root := filepath.Join("..", "..")
	var files []string
	readmes, err := filepath.Glob(filepath.Join(root, "README*.md"))
	if err != nil {
		t.Fatalf("glob README: %v", err)
	}
	files = append(files, readmes...)
	err = filepath.WalkDir(filepath.Join(root, "docs"), func(path string, d os.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("varredura de docs/: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("nenhum markdown encontrado — a raiz do repo foi resolvida errado")
	}
	sort.Strings(files)

	for _, file := range files {
		data, rerr := os.ReadFile(file)
		if rerr != nil {
			t.Fatalf("%s ilegível: %v", file, rerr)
		}
		rel, _ := filepath.Rel(root, file)
		for _, target := range docsLinkTargets(string(data)) {
			p, local := docsLinkIsLocal(target)
			if !local {
				continue
			}
			dest := filepath.Join(filepath.Dir(file), filepath.FromSlash(p))
			if _, serr := os.Stat(dest); serr != nil {
				t.Errorf("%s → %s: destino inexistente", filepath.ToSlash(rel), target)
			}
		}
	}
}
