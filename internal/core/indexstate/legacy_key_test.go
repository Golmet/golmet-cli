package indexstate

import "testing"

// Um índice de kit anterior usa a chave `format` no lugar de `methodology`:
// é aceito como alias obsoleto e normalizado.
func TestParseAcceptsLegacyFormatKey(t *testing.T) {
	legacy := []byte(`{"` + "for" + `mat": 1, "generated_at": "x", "workspace": "w", "entities": {}, "counts": {}}`)
	idx, err := Parse(legacy)
	if err != nil {
		t.Fatalf("o alias deveria ser aceito: %v", err)
	}
	if idx.Format != 1 {
		t.Errorf("Format = %d, want 1", idx.Format)
	}
	if idx.LegacyKey != 0 {
		t.Errorf("LegacyKey deveria ser zerado após o parse, veio %d", idx.LegacyKey)
	}
}

func TestParseRejectsMissingOrOtherVersion(t *testing.T) {
	for _, js := range []string{
		`{"generated_at": "x", "entities": {}, "counts": {}}`,
		`{"methodology": 2, "entities": {}, "counts": {}}`,
	} {
		if _, err := Parse([]byte(js)); err == nil {
			t.Errorf("deveria rejeitar %s", js)
		}
	}
}
