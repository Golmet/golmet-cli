// Package clarity implementa o score de ambiguidade determinístico do
// fluxo gm-clarify: os pesos C1–C5 da rubrica v1 (fonte:
// skills/gm-clarify/SKILL.md, seção "Score de Ambiguidade") somados por
// função pura. O LLM julga os critérios; o kit garante a aritmética e o
// limiar >= 70 (RN candidato vs PEND com follow-up). A v2 adiciona a
// camada determinística de texto — weak phrases, estrutura EARS,
// singularidade e verificabilidade (P-03/P-04/P-05 da base T1
// requirements-ambiguity) — e a agregação de juízes replicados com
// empate fail-closed (P-08); ver detect.go.
package clarity

// Pesos da rubrica v1 (fonte: skills/gm-clarify/SKILL.md — tabela
// "Critérios e Pesos"; o teste de paridade trava o código na doc).
const (
	WeightC1 = 30 // regra de negócio explícita (condição E ação)
	WeightC2 = 25 // termos vagos definidos
	WeightC3 = 20 // casos de borda (ou claramente inaplicáveis)
	WeightC4 = 15 // ator/origem claro
	WeightC5 = 10 // sem conflito com existente
)

// Threshold é o limiar default da rubrica v1: score >= 70 → clear
// (rn_candidate); < 70 → ambiguous (pend_followup). A skill permite
// ajuste por projeto, mas a tool fixa o default — ajuste é decisão do
// fluxo, não da aritmética.
const Threshold = 70

// RubricVersion identifica a rubrica embutida no resultado.
const RubricVersion = "v1"

// Classificações e ações do gate do limiar.
const (
	ClassificationClear     = "clear"     // score >= Threshold
	ClassificationAmbiguous = "ambiguous" // score < Threshold
	ActionRNCandidate       = "rn_candidate"
	ActionPENDFollowup      = "pend_followup"
)

// Markings são as marcações dos 5 critérios (julgamento do LLM).
type Markings struct {
	C1, C2, C3, C4, C5 bool
}

// Criterion é uma linha do array criteria do resultado (ordem C1..C5).
type Criterion struct {
	ID     string `json:"id"`
	Met    bool   `json:"met"`
	Weight int    `json:"weight"`
}

// Result é o output tipado da tool gm_score_ambiguity.
type Result struct {
	Score          int         `json:"score"`          // 0–100
	Threshold      int         `json:"threshold"`      // 70 (rubrica v1)
	RubricVersion  string      `json:"rubric_version"` // "v1"
	Classification string      `json:"classification"` // clear | ambiguous
	Action         string      `json:"action"`         // rn_candidate | pend_followup
	Criteria       []Criterion `json:"criteria"`       // C1..C5 na ordem
	CriteriaHit    []string    `json:"criteria_hit"`   // ids atendidos
	CriteriaMiss   []string    `json:"criteria_miss"`  // ids não atendidos
	MissingPoints  int         `json:"missing_points"` // pontos que faltaram para 100
}

// Run soma os pesos dos critérios atendidos (rubrica v1) e aplica o
// limiar — função pura, sem workspace, sem I/O, sem estado.
func Run(m Markings) Result {
	res := Result{
		Threshold:     Threshold,
		RubricVersion: RubricVersion,
		Criteria:      make([]Criterion, 0, 5),
		CriteriaHit:   []string{},
		CriteriaMiss:  []string{},
	}
	for _, c := range []struct {
		id     string
		met    bool
		weight int
	}{
		{"C1", m.C1, WeightC1},
		{"C2", m.C2, WeightC2},
		{"C3", m.C3, WeightC3},
		{"C4", m.C4, WeightC4},
		{"C5", m.C5, WeightC5},
	} {
		res.Criteria = append(res.Criteria, Criterion{ID: c.id, Met: c.met, Weight: c.weight})
		if c.met {
			res.Score += c.weight
			res.CriteriaHit = append(res.CriteriaHit, c.id)
			continue
		}
		res.CriteriaMiss = append(res.CriteriaMiss, c.id)
		res.MissingPoints += c.weight
	}
	if res.Score >= Threshold {
		res.Classification = ClassificationClear
		res.Action = ActionRNCandidate
	} else {
		res.Classification = ClassificationAmbiguous
		res.Action = ActionPENDFollowup
	}
	return res
}
