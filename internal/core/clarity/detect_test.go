package clarity

import (
	"encoding/json"
	"reflect"
	"testing"
)

// Âncora de métrica do P-03: "adequado" solto é flagged; com métrica
// anexa ("adequado: p95 < 200 ms") não é — a exceção vale em PT e EN.
func TestWeakPhraseMetricAnchor(t *testing.T) {
	// "adequado" solto → flagged, com evidência completa (P-07)
	d := AnalyzeText("O sistema deve exibir o resumo adequado ao perfil do usuário")
	if len(d.WeakPhrases) != 1 || d.WeakPhrases[0].Term != "adequado" {
		t.Fatalf("weak_phrases = %+v, want 1 ocorrência de 'adequado'", d.WeakPhrases)
	}
	w := d.WeakPhrases[0]
	if w.Occurrences != 1 || w.Excerpt == "" || w.FirstPosition < 0 {
		t.Errorf("evidência incompleta: %+v", w)
	}

	// âncora de métrica em PT → NÃO flagged
	d = AnalyzeText("O tempo de resposta adequado: p95 < 200 ms")
	if len(d.WeakPhrases) != 0 {
		t.Fatalf("termo ancorado em métrica não deveria ser flagged: %+v", d.WeakPhrases)
	}

	// âncora em EN → NÃO flagged
	d = AnalyzeText("The export shall be fast: < 200 ms")
	if len(d.WeakPhrases) != 0 {
		t.Fatalf("EN ancorado não deveria ser flagged: %+v", d.WeakPhrases)
	}

	// múltiplas ocorrências do mesmo termo consolidadas em 1 finding
	d = AnalyzeText("O resumo adequado deve usar o layout adequado disponível")
	if len(d.WeakPhrases) != 1 || d.WeakPhrases[0].Occurrences != 2 {
		t.Fatalf("ocorrências consolidadas: %+v", d.WeakPhrases)
	}
}

// Word boundary unicode: termo com acento casa (com case folding
// unicode) e NÃO casa dentro de palavra maior — PT e EN.
func TestWeakPhraseWordBoundary(t *testing.T) {
	// case folding unicode com acento
	d := AnalyzeText("O ganho MÁXIMO é definido pelo usuário")
	if len(d.WeakPhrases) != 1 || d.WeakPhrases[0].Term != "máximo" {
		t.Fatalf("MÁXIMO uppercase deveria casar (fold unicode): %+v", d.WeakPhrases)
	}

	// sufixo não casa: 'melhor' dentro de 'melhoria' → boundary bloqueia
	d = AnalyzeText("O pipeline precisa de melhoria no fluxo de revisão")
	if len(d.WeakPhrases) != 0 {
		t.Fatalf("'melhor' dentro de 'melhoria' não deveria casar: %+v", d.WeakPhrases)
	}

	// EN: 'fast' dentro de 'faster' → boundary bloqueia
	d = AnalyzeText("The pipeline will run faster after the fix")
	if len(d.WeakPhrases) != 0 {
		t.Fatalf("'fast' dentro de 'faster' não deveria casar: %+v", d.WeakPhrases)
	}

	// precedência do termo mais longo: 'aplicável' dentro de
	// 'quando aplicável' não gera finding extra
	d = AnalyzeText("O modo backup será usado quando aplicável")
	if len(d.WeakPhrases) != 1 || d.WeakPhrases[0].Term != "quando aplicável" {
		t.Fatalf("want só 'quando aplicável': %+v", d.WeakPhrases)
	}
}

// Estrutura EARS (P-04): sujeito + ação obrigatórios, condição e
// gatilho opcionais — casos positivos e negativos em PT e EN.
func TestEars(t *testing.T) {
	tests := []struct {
		name                        string
		text                        string
		subject, action, cond, trig bool
	}{
		{"PT completo", "Quando o upload falhar, o sistema deve registrar o erro no log", true, true, true, true},
		{"PT sem sujeito", "Registrar os erros do upload", false, false, false, false},
		{"PT sem ação", "Quando exigido, o sistema deve", true, false, true, true},
		{"EN completo", "When the upload fails, the system shall log the error", true, true, true, true},
		{"EN sem sujeito", "Logging of the upload errors", false, false, false, false},
		{"PT condição sem gatilho", "Se o usuário cancelar, o sistema deverá reverter o pagamento", true, true, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := AnalyzeText(tt.text).EARS
			if e.HasSubject != tt.subject || e.HasAction != tt.action ||
				e.HasCondition != tt.cond || e.HasTrigger != tt.trig {
				t.Fatalf("EARS = %+v, want subj/act/cond/trig = %v/%v/%v/%v",
					e, tt.subject, tt.action, tt.cond, tt.trig)
			}
			if want := tt.subject && tt.action; e.EarsOK != want {
				t.Errorf("ears_ok = %v, want %v", e.EarsOK, want)
			}
		})
	}
}

// Singularidade (P-05): 1 modal → singular; 2+ → possível
// não-singularidade, com os modais distintos na ordem da 1ª ocorrência.
func TestSingularity(t *testing.T) {
	s := AnalyzeText("O sistema deve exportar o relatório diário").Singularity
	if s.PossibleNonSingular || s.ModalCount != 1 || !reflect.DeepEqual(s.Modals, []string{"deve"}) {
		t.Fatalf("1 modal: %+v", s)
	}

	// mesmo termo 2x → count 2, lista distinta com 1
	s = AnalyzeText("O sistema deve exportar o relatório e o usuário deve receber a notificação").Singularity
	if !s.PossibleNonSingular || s.ModalCount != 2 || !reflect.DeepEqual(s.Modals, []string{"deve"}) {
		t.Fatalf("2x deve: %+v", s)
	}

	// modais distintos, ordem da 1ª ocorrência
	s = AnalyzeText("O usuário precisa confirmar e o sistema deverá registrar").Singularity
	if !s.PossibleNonSingular || s.ModalCount != 2 || !reflect.DeepEqual(s.Modals, []string{"precisa", "deverá"}) {
		t.Fatalf("distintos: %+v", s)
	}

	// zero modais
	s = AnalyzeText("Registrar os erros do upload").Singularity
	if s.PossibleNonSingular || s.ModalCount != 0 || len(s.Modals) != 0 {
		t.Fatalf("zero modais: %+v", s)
	}
}

// Agregação de juízes (P-08): maioria simples; empate → met=false +
// divergent=true (fail-closed — é um gate).
func TestAggregate(t *testing.T) {
	allTrue := Markings{true, true, true, true, true}
	allFalse := Markings{}

	// N=2 empate no C1 → fail-closed
	agg, combined := Aggregate([]Markings{
		{C1: true, C2: true, C3: true, C4: true, C5: true},
		{C1: false, C2: true, C3: true, C4: true, C5: true},
	})
	if agg.Judges != 2 || len(agg.PerCriterion) != 5 {
		t.Fatalf("aggregation shape: %+v", agg)
	}
	c1 := agg.PerCriterion[0]
	if c1.ID != "C1" || c1.Met || c1.VotesMet != 1 || c1.Judges != 2 || !c1.Divergent {
		t.Errorf("C1 empatado: %+v", c1)
	}
	if !reflect.DeepEqual(agg.DivergentCriteria, []string{"C1"}) {
		t.Errorf("divergent_criteria: %+v", agg.DivergentCriteria)
	}
	if combined.C1 {
		t.Errorf("empate deveria resolver false (fail-closed)")
	}
	if score := Run(combined).Score; score != 70 {
		t.Errorf("score do agregado = %d, want 70 (C1 fail-closed)", score)
	}

	// N=3 maioria 2-1 → met=true sem divergência
	agg, combined = Aggregate([]Markings{allTrue, allTrue, {}})
	c2 := agg.PerCriterion[1]
	if !c2.Met || c2.VotesMet != 2 || c2.Divergent || len(agg.DivergentCriteria) != 0 {
		t.Errorf("maioria 2-1: %+v / divergent %v", agg.PerCriterion, agg.DivergentCriteria)
	}
	if score := Run(combined).Score; score != 100 {
		t.Errorf("score = %d, want 100", score)
	}

	// N=3 unanimidade
	agg, _ = Aggregate([]Markings{allTrue, allTrue, allTrue})
	if agg.PerCriterion[4].VotesMet != 3 || agg.PerCriterion[4].Divergent {
		t.Errorf("unânime: %+v", agg.PerCriterion[4])
	}

	// N=3 split 2-1 no C5 → maioria contra: met=false sem divergent
	agg, combined = Aggregate([]Markings{allTrue, {C1: true}, {C1: true}})
	if combined.C5 {
		t.Errorf("C5 com 1/3 dos votos deveria resolver false")
	}
	if agg.PerCriterion[4].Met || agg.PerCriterion[4].Divergent || agg.PerCriterion[4].VotesMet != 1 {
		t.Errorf("split 2-1 no C5: %+v", agg.PerCriterion[4])
	}

	// N=2 divergência total → 5 critérios divergentes, score 0
	agg, combined = Aggregate([]Markings{allTrue, allFalse})
	if len(agg.DivergentCriteria) != 5 {
		t.Errorf("divergent_criteria = %v, want os 5", agg.DivergentCriteria)
	}
	if score := Run(combined).Score; score != 0 {
		t.Errorf("score com divergência total = %d, want 0", score)
	}
}

// Compat v1: 1 marcação (legado c1..c5 ou markings de 1 item) → JSON
// idêntico ao v1, sem nenhum bloco v2; só-texto → sem bloco de score.
func TestRunV2CompatV1(t *testing.T) {
	m := Markings{C1: true, C3: true, C4: true, C5: true} // 75/clear (exemplo da rubrica)
	out := RunV2("", []Markings{m})
	if out.Deterministic != nil || out.SuggestMarkings != nil || out.Aggregation != nil {
		t.Fatalf("blocos v2 deveriam estar ausentes: %+v", out)
	}
	v1, err := json.Marshal(Run(m))
	if err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(v1) {
		t.Errorf("JSON diverge do v1:\n got  %s\n want %s", got, v1)
	}

	// text + markings → os 3 blocos
	out = RunV2("O sistema deve exibir o resumo adequado", []Markings{m, m})
	if out.Deterministic == nil || out.SuggestMarkings == nil || out.Aggregation == nil {
		t.Fatalf("blocos v2 ausentes com text+markings: %+v", out)
	}
	if len(out.Deterministic.WeakPhrases) != 1 || out.Aggregation.Judges != 2 {
		t.Errorf("conteúdo dos blocos v2: %+v", out)
	}
	if out.Score == nil || *out.Score != 75 {
		t.Errorf("score/aggregation: %+v", out)
	}

	// só text → sem bloco de score, com deterministic + suggest
	out = RunV2("Registrar os erros do upload", nil)
	if out.Score != nil || out.Threshold != nil || out.RubricVersion != nil ||
		out.Classification != nil || out.Action != nil || out.Criteria != nil ||
		out.CriteriaHit != nil || out.CriteriaMiss != nil || out.MissingPoints != nil {
		t.Fatalf("bloco de score deveria estar ausente: %+v", out)
	}
	if out.Deterministic == nil || out.SuggestMarkings == nil {
		t.Fatalf("blocos deterministic/suggest ausentes: %+v", out)
	}
}

// suggest_markings — apenas derivações com evidência determinística:
// c2 ← weak phrase flagged; c4 ← has_subject=false; sem evidência →
// campos ausentes.
func TestSuggestMarkings(t *testing.T) {
	// weak phrase + sujeito ok → só c2=false
	sm := RunV2("O sistema deve registrar o log adequado ao evento", nil).SuggestMarkings
	if sm.C2 == nil || *sm.C2 || sm.C4 != nil {
		t.Fatalf("suggest = c2:%v c4:%v, want c2=false c4=ausente", sm.C2, sm.C4)
	}

	// sem weak phrase e sem sujeito → só c4=false
	sm = RunV2("Registrar os erros do upload", nil).SuggestMarkings
	if sm.C4 == nil || *sm.C4 || sm.C2 != nil {
		t.Fatalf("suggest = c2:%v c4:%v, want c2=ausente c4=false", sm.C2, sm.C4)
	}

	// ambos
	sm = RunV2("Exportar o relatório adequado", nil).SuggestMarkings
	if sm.C2 == nil || *sm.C2 || sm.C4 == nil || *sm.C4 {
		t.Fatalf("suggest = %v/%v, want false/false", sm.C2, sm.C4)
	}

	// texto limpo com sujeito → nenhum campo
	sm = RunV2("O sistema deve registrar os erros do upload", nil).SuggestMarkings
	if sm.C2 != nil || sm.C4 != nil {
		t.Fatalf("texto limpo não deveria sugerir: %+v", sm)
	}
}
