package i18n

import (
	"strings"
	"testing"
)

// TestFixKeysNonEmpty — consistência de remediação (IMP-PLANO-6): toda key
// de fix (`*_fix`) dos catálogos embutidos nasce NÃO-VAZIA nos dois
// locales. O campo fix é contrato §11 (remediação acionável — comando ou
// skill canônica): um finding error/warning com fix vazio = "nada cai em
// silêncio" quebrado. Falhar aqui = falha de CI, nunca um fix ausente em
// produção.
func TestFixKeysNonEmpty(t *testing.T) {
	load()
	for _, loc := range []string{"en", "pt-BR"} {
		cat := reference[loc]
		if cat == nil {
			t.Fatalf("catálogo %s ausente do embed", loc)
		}
		fixKeys := 0
		for k, v := range cat {
			if !strings.HasSuffix(k, "_fix") {
				continue
			}
			fixKeys++
			if strings.TrimSpace(v) == "" {
				t.Errorf("catálogo %s: key %s com valor vazio — fix é contrato (docs/reference/severity.md)", loc, k)
			}
		}
		if fixKeys == 0 {
			t.Errorf("catálogo %s sem nenhuma key *_fix — varredura não enxergou o domínio de fixes", loc)
		}
	}
}
