package clarity

// Paridade rubrica↔código: a tabela "Critérios e Pesos" e o limiar
// default da skill gm-clarify são a fonte da rubrica v1 — este teste
// quebra se pesos/limiar do pacote divergirem da doc (padrão docs-sync:
// a doc anda com o código, não atrás).
//
// Fonte canônica: skills/gm-clarify/SKILL.md (a cópia em
// internal/core/content/testdata/golden-opencode/ é fixture congelada do
// content-sync, não fonte da rubrica — o sync de conteúdo já a trava
// contra a fonte).

import (
	"os"
	"regexp"
	"strconv"
	"testing"
)

const rubricSkillPath = "../../../skills/gm-clarify/SKILL.md"

// Linha da tabela da rubrica: | C1 | <critério> | <peso> | <o que avalia> |
// (as tabelas de checkpoint do template têm "C1 — <nome>" na 1ª célula e
// NÃO casam — o match fica restrito à tabela "Critérios e Pesos").
var rubricRowRe = regexp.MustCompile(`(?m)^\|\s*(C[1-5])\s*\|[^|]*\|\s*(\d+)\s*\|`)

var rubricThresholdRe = regexp.MustCompile(`Limiar default:\s*(\d+)`)

func TestRubricParity(t *testing.T) {
	data, err := os.ReadFile(rubricSkillPath)
	if err != nil {
		t.Fatalf("skill da rubrica ilegível (%s): %v", rubricSkillPath, err)
	}
	content := string(data)

	// pesos: exatamente C1..C5, cada critério 1x na tabela
	seen := map[string]int{}
	for _, m := range rubricRowRe.FindAllStringSubmatch(content, -1) {
		w, cerr := strconv.Atoi(m[2])
		if cerr != nil {
			t.Fatalf("peso não numérico na rubrica (%q): %v", m[0], cerr)
		}
		if prev, dup := seen[m[1]]; dup {
			t.Errorf("critério %s duplicado na tabela da rubrica (peso %d e %d)", m[1], prev, w)
		}
		seen[m[1]] = w
	}
	want := map[string]int{"C1": WeightC1, "C2": WeightC2, "C3": WeightC3, "C4": WeightC4, "C5": WeightC5}
	for id, w := range want {
		got, ok := seen[id]
		if !ok {
			t.Errorf("critério %s ausente da tabela 'Critérios e Pesos' da skill — a doc da rubrica ficou para trás", id)
			continue
		}
		if got != w {
			t.Errorf("peso de %s na doc = %d, no código = %d — rubrica v1 divergiu da implementação", id, got, w)
		}
	}
	if len(seen) != len(want) {
		t.Errorf("tabela da rubrica lista %d critérios, want 5: %v", len(seen), seen)
	}

	// limiar default da doc = constante do pacote
	m := rubricThresholdRe.FindStringSubmatch(content)
	if m == nil {
		t.Fatalf("'Limiar default' não encontrado na skill da rubrica (%s)", rubricSkillPath)
	}
	docThreshold, cerr := strconv.Atoi(m[1])
	if cerr != nil {
		t.Fatalf("limiar não numérico na doc (%q): %v", m[1], cerr)
	}
	if docThreshold != Threshold {
		t.Errorf("limiar default na doc = %d, no código = %d — rubrica v1 divergiu da implementação", docThreshold, Threshold)
	}

	// invariante: os pesos da doc somam 100 (base do missing_points)
	total := 0
	for _, w := range seen {
		total += w
	}
	if total != 100 {
		t.Errorf("soma dos pesos da doc = %d, want 100", total)
	}
}
