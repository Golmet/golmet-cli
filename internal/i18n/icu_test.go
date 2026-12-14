// Testes do subset ICU plural: parse (gramática, literais com chaves,
// malformados), seleção de categoria (tabela hardcoded: en/de/es one=1,
// pt one=0|1 com ressalva, ja other-only), exatos =N, substituição de
// {count}, verbos fmt com args restantes e o smoke de plural por locale
// (en/es one-other, ja other-only) sobre catálogos injetados.
package i18n

import (
	"strings"
	"testing"
)

// ---- parse / resolve ----

func TestResolvePluralSelection(t *testing.T) {
	v := "{count, plural, one {{count} arquivo} other {{count} arquivos}}"
	cases := []struct {
		locale string
		count  any
		want   string
	}{
		{"en", 1, "1 arquivo"},
		{"en", 2, "2 arquivos"},
		{"en", 0, "0 arquivos"}, // en: one só no 1
		{"de", 1, "1 arquivo"},
		{"de", 3, "3 arquivos"},
		{"es", 1, "1 arquivo"},
		{"es", 12, "12 arquivos"},
		{"pt-BR", 0, "0 arquivo"},   // pt: one cobre 0 e 1 (ressalva do one)
		{"pt-BR", 1, "1 arquivo"},   // pt: one cobre 0 e 1 (ressalva do one)
		{"pt-BR", 2, "2 arquivos"},  // pt: one cobre 0 e 1 (ressalva do one)
		{"ja", 1, "1 arquivos"},     // ja: other apenas
		{"ja", 99, "99 arquivos"},   // ja: other apenas
		{"fr", 1, "1 arquivo"},      // desconhecido → regra en
		{"zz", 5, "5 arquivos"},     // desconhecido → other
		{"en", 1.5, "1.5 arquivos"}, // fração → other
	}
	for _, tc := range cases {
		got := FormatPlural(v, tc.locale, tc.count, nil)
		if got != tc.want {
			t.Errorf("locale %s count %v = %q, want %q", tc.locale, tc.count, got, tc.want)
		}
	}
}

func TestResolvePluralExactMatches(t *testing.T) {
	v := "{count, plural, =0 {nada} one {um} other {muitos}}"
	cases := []struct {
		locale string
		count  any
		want   string
	}{
		{"en", 0, "nada"},
		{"pt-BR", 0, "nada"}, // exato vence a regra pt (0 → one)
		{"en", 1, "um"},
		{"en", 7, "muitos"},
	}
	for _, tc := range cases {
		if got := FormatPlural(v, tc.locale, tc.count, nil); got != tc.want {
			t.Errorf("locale %s count %v = %q, want %q", tc.locale, tc.count, got, tc.want)
		}
	}
}

func TestResolvePluralEmbeddedInProse(t *testing.T) {
	v := "kit %s - {count, plural, one {{count} skill instalada} other {{count} skills instaladas}} em %s"
	got := FormatPlural(v, "en", 1, []any{"v1.0", "/home"})
	if want := "kit v1.0 - 1 skill instalada em /home"; got != want {
		t.Errorf("1 = %q, want %q", got, want)
	}
	got = FormatPlural(v, "en", 3, []any{"v1.0", "/home"})
	if want := "kit v1.0 - 3 skills instaladas em /home"; got != want {
		t.Errorf("3 = %q, want %q", got, want)
	}
}

func TestResolvePluralLiteralBracesUntouched(t *testing.T) {
	// grupos de chaves que não abrem plural seguem verbatim (snippets)
	v := `uso: {"chave": "valor"} — {count, plural, one {1 item} other {# itens}}`
	v = strings.ReplaceAll(v, "# itens", "{count} itens")
	got := FormatPlural(v, "en", 2, nil)
	want := `uso: {"chave": "valor"} — 2 itens`
	if got != want {
		t.Errorf("= %q, want %q", got, want)
	}
	// chave avulsa sem fecho também não explode
	if got := FormatPlural("um { solto", "en", 1, nil); got != "um { solto" {
		t.Errorf("chave solta = %q", got)
	}
}

func TestResolvePluralMalformedDegradesVisibly(t *testing.T) {
	cases := []string{
		"{count, plural, nada {x} other {y}}",         // seletor desconhecido
		"{count, plural, one {a}, offset, other {b}}", // opções fora do subset
		"{count plural one {x} other {y}}",            // vírgulas faltando
		"{count, plural, one {não fecha}",             // ramo unterminado
	}
	for _, v := range cases {
		if got := FormatPlural(v, "en", 1, nil); got != v {
			t.Errorf("malformado %q devolveu %q, want o valor cru (degradação visível)", v, got)
		}
	}
}

func TestFormatPluralLegacyValuePrependsCount(t *testing.T) {
	// catálogo misto: valor legado "%d arquivo(s)" via TPlural ≡ T(key, n)
	if got := FormatPlural("%d arquivo(s)", "en", 3, nil); got != "3 arquivo(s)" {
		t.Errorf("legado = %q, want '3 arquivo(s)'", got)
	}
}

func TestValidateICU(t *testing.T) {
	for _, ok := range []string{
		"{count, plural, one {a} other {b}}",
		"antes {count, plural, =0 {vazio} one {a} other {b}} depois",
		"{count, plural, one {x {count} y} other {z}}",
	} {
		if err := ValidateICU(ok); err != nil {
			t.Errorf("ValidateICU(%q) = %v, want nil", ok, err)
		}
	}
	for _, bad := range []string{
		"{count, plural, one {sem other}}",
		"{count, plural, nada {x} other {y}}",
		"{count, plural, one {não fecha}",
	} {
		if err := ValidateICU(bad); err == nil {
			t.Errorf("ValidateICU(%q) = nil, want erro", bad)
		}
	}
	// sem expressão plural → conforme
	if err := ValidateICU("texto com %d e chaves {literais}"); err != nil {
		t.Errorf("ValidateICU literal = %v, want nil", err)
	}
}

// ---- TPlural sobre catálogos injetados (smoke do gate de plural) ----

// TestTPluralByLocale — gate 8 do F3-1: one/other para en e es, other-only
// para ja, resolvidos via lookup real (catálogo de teste injetado, estado
// restaurado no cleanup).
func TestTPluralByLocale(t *testing.T) {
	snapshot(t)
	load()
	catalogs = map[string]map[string]string{
		"en": {"test.files": "{count, plural, one {{count} file} other {{count} files}}"},
		"es": {"test.files": "{count, plural, one {{count} archivo} other {{count} archivos}}"},
		"ja": {"test.files": "{count, plural, other {{count} 件のファイル}}"},
	}

	SetLocale("en")
	if got := TPlural("test.files", 1); got != "1 file" {
		t.Errorf("en 1 = %q, want '1 file'", got)
	}
	if got := TPlural("test.files", 2); got != "2 files" {
		t.Errorf("en 2 = %q, want '2 files'", got)
	}
	SetLocale("es")
	if got := TPlural("test.files", 1); got != "1 archivo" {
		t.Errorf("es 1 = %q, want '1 archivo'", got)
	}
	if got := TPlural("test.files", 8); got != "8 archivos" {
		t.Errorf("es 8 = %q, want '8 archivos'", got)
	}
	SetLocale("ja")
	if got := TPlural("test.files", 1); got != "1 件のファイル" {
		t.Errorf("ja 1 = %q, want '1 件のファイル' (other-only)", got)
	}
	if got := TPlural("test.files", 5); got != "5 件のファイル" {
		t.Errorf("ja 5 = %q, want '5 件のファイル' (other-only)", got)
	}

	// key inexistente → marcador (contrato do T)
	SetLocale("en")
	if got := TPlural("test.nao.existe", 1); got != "??test.nao.existe??" {
		t.Errorf("marcador = %q", got)
	}
}
