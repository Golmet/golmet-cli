package i18n

import (
	"strings"
	"testing"
)

// T no EN canônico formata os placeholders em ordem.
func TestTENCanonical(t *testing.T) {
	got := T(EN, "mcp_pack_resolve_not_found", "x", "a, b")
	want := `state pack "x" not found — installed ids: a, b`
	if got != want {
		t.Errorf("T(en) = %q, want %q", got, want)
	}
	if !strings.Contains(T(EN, "mcp_pack_resolve_multiple", 2, "a; b"), "2 state packs installed") {
		t.Errorf("placeholder %%d não formatado: %q", T(EN, "mcp_pack_resolve_multiple", 2, "a; b"))
	}
}

// T no pt-BR mantém as MESMAS keys com placeholders preservados e em ordem.
func TestTPTBR(t *testing.T) {
	got := T(PTBR, "mcp_pack_resolve_not_found", "x", "a, b")
	want := `state pack "x" não encontrado — id's instalados: a, b`
	if got != want {
		t.Errorf("T(pt-BR) = %q, want %q", got, want)
	}
}

// Fallback: locale sem catálogo/sem key → EN → própria key (degradação
// visível, nunca pânico nem string vazia).
func TestTFallback(t *testing.T) {
	if got := T("de", "mcp_check_no_packs"); !strings.HasPrefix(got, "no state pack installed") {
		t.Errorf("locale desconhecido deveria cair no EN: %q", got)
	}
	if got := T(EN, "key_que_nao_existe"); got != "key_que_nao_existe" {
		t.Errorf("key desconhecida deveria voltar como key: %q", got)
	}
}

// Paridade EN ↔ pt-BR: todo key do canônico existe no secundário e vice-
// versa (sem key órfã nem faltante — o lint de cobertura do gm-i18n-locale
// em versão embutida).
func TestCatalogParity(t *testing.T) {
	en, pt := catalogs[EN], catalogs[PTBR]
	if len(en) == 0 || len(pt) == 0 {
		t.Fatalf("catálogos vazios: en=%d pt=%d", len(en), len(pt))
	}
	for k := range en {
		if _, ok := pt[k]; !ok {
			t.Errorf("key %q do EN sem tradução pt-BR", k)
		}
	}
	for k := range pt {
		if _, ok := en[k]; !ok {
			t.Errorf("key %q do pt-BR órfã (não existe no EN canônico)", k)
		}
	}
}

// Resolve: param > GOLMET_LANG > EN; variantes pt_BR normalizadas;
// desconhecido → EN.
func TestResolve(t *testing.T) {
	t.Setenv("GOLMET_LANG", "")
	if got := Resolve(""); got != EN {
		t.Errorf("default = %q, want en", got)
	}
	if got := Resolve("pt_BR"); got != PTBR {
		t.Errorf("pt_BR = %q, want pt-BR", got)
	}
	if got := Resolve("fr"); got != EN {
		t.Errorf("fr deveria cair no EN: %q", got)
	}
	t.Setenv("GOLMET_LANG", "pt-BR")
	if got := Resolve(""); got != PTBR {
		t.Errorf("env GOLMET_LANG=pt-BR = %q, want pt-BR", got)
	}
	if got := Resolve("en"); got != EN {
		t.Errorf("param explícito deve vencer o env: %q", got)
	}
}
