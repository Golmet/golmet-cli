package clarity

import "testing"

// allScoresPerCoveredCombination — as 32 combinações possíveis de
// marcações, geradas por bitmask: score = soma dos pesos atendidos,
// hit/miss particionam os 5 ids, missing_points = 100 - score e a
// classificação segue o limiar (>= 70 → clear/rn_candidate).
func TestRunAllCombinations(t *testing.T) {
	weights := [5]int{WeightC1, WeightC2, WeightC3, WeightC4, WeightC5}
	ids := [5]string{"C1", "C2", "C3", "C4", "C5"}
	for mask := 0; mask < 32; mask++ {
		m := Markings{
			C1: mask&1 != 0,
			C2: mask&2 != 0,
			C3: mask&4 != 0,
			C4: mask&8 != 0,
			C5: mask&16 != 0,
		}
		wantScore := 0
		for i, met := range [5]bool{m.C1, m.C2, m.C3, m.C4, m.C5} {
			if met {
				wantScore += weights[i]
			}
		}
		res := Run(m)
		if res.Score != wantScore {
			t.Errorf("mask %02d: score = %d, want %d", mask, res.Score, wantScore)
		}
		if res.Threshold != Threshold || res.RubricVersion != RubricVersion {
			t.Errorf("mask %02d: threshold/rubric inesperados: %+v", mask, res)
		}
		wantClass, wantAction := ClassificationClear, ActionRNCandidate
		if wantScore < Threshold {
			wantClass, wantAction = ClassificationAmbiguous, ActionPENDFollowup
		}
		if res.Classification != wantClass || res.Action != wantAction {
			t.Errorf("mask %02d: class/action = %s/%s, want %s/%s", mask,
				res.Classification, res.Action, wantClass, wantAction)
		}
		// criteria na ordem C1..C5 com os pesos da rubrica
		mets := [5]bool{m.C1, m.C2, m.C3, m.C4, m.C5}
		for i, c := range res.Criteria {
			if c.ID != ids[i] || c.Met != mets[i] || c.Weight != weights[i] {
				t.Errorf("mask %02d: criteria[%d] = %+v, want id %s met %v weight %d", mask, i, c, ids[i], mets[i], weights[i])
			}
		}
		// hit/miss consistentes com as marcações
		var wantHit, wantMiss []string
		for i := range ids {
			if mask&(1<<i) != 0 {
				wantHit = append(wantHit, ids[i])
			} else {
				wantMiss = append(wantMiss, ids[i])
			}
		}
		if wantHit == nil {
			wantHit = []string{}
		}
		if wantMiss == nil {
			wantMiss = []string{}
		}
		assertStrings(t, mask, "criteria_hit", res.CriteriaHit, wantHit)
		assertStrings(t, mask, "criteria_miss", res.CriteriaMiss, wantMiss)
		// missing_points = pontos que faltaram para 100
		if res.MissingPoints != 100-wantScore {
			t.Errorf("mask %02d: missing_points = %d, want %d", mask, res.MissingPoints, 100-wantScore)
		}
	}
}

func assertStrings(t *testing.T, mask int, field string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("mask %02d: %s = %v, want %v", mask, field, got, want)
		return
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("mask %02d: %s = %v, want %v", mask, field, got, want)
			return
		}
	}
}

// Boundary do limiar com scores alcançáveis (subconjuntos dos pesos
// 30/25/20/15/10): 70 exato → clear; 65 (maior < 70) → ambiguous.
// Exemplos literais da rubrica: C1+C2+C4 = 70 e C1+C3+C4+C5 = 75.
func TestRunThresholdBoundary(t *testing.T) {
	tests := []struct {
		name      string
		m         Markings
		score     int
		ambiguous bool
	}{
		{"all met = 100", Markings{true, true, true, true, true}, 100, false},
		{"all miss = 0", Markings{}, 0, true},
		{"C1+C2+C4 = 70 (exato, doc)", Markings{C1: true, C2: true, C4: true}, 70, false},
		{"C1+C3+C4+C5 = 75 (exemplo doc)", Markings{C1: true, C3: true, C4: true, C5: true}, 75, false},
		{"C1+C3+C4 = 65 (maior ambíguo)", Markings{C1: true, C3: true, C4: true}, 65, true},
		{"só C5 = 10", Markings{C5: true}, 10, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := Run(tt.m)
			if res.Score != tt.score {
				t.Fatalf("score = %d, want %d", res.Score, tt.score)
			}
			wantClass := ClassificationClear
			if tt.ambiguous {
				wantClass = ClassificationAmbiguous
			}
			if res.Classification != wantClass {
				t.Errorf("classification = %s, want %s", res.Classification, wantClass)
			}
		})
	}
}

// Pesos somam 100 — invariante da rubrica (missing_points = 100 - score
// só é correto se a soma dos pesos for 100).
func TestWeightsSumTo100(t *testing.T) {
	if sum := WeightC1 + WeightC2 + WeightC3 + WeightC4 + WeightC5; sum != 100 {
		t.Fatalf("soma dos pesos = %d, want 100", sum)
	}
}
