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

	// REFINAMENTO da âncora (janela = mesma frase, âncora qualifica o
	// termo): dígito de substantivo de contagem NÃO suprime
	d = AnalyzeText("Se o usuário solicitar exportação, o sistema deve gerar um CSV adequado com os dados necessários no mínimo em 3 formatos.")
	if len(d.WeakPhrases) != 1 || d.WeakPhrases[0].Term != "adequado" {
		t.Fatalf("dígito de contagem ('3 formatos') não deveria ancorar 'adequado': %+v", d.WeakPhrases)
	}

	// quantificação imediata ancora: "no mínimo" seguido do valor
	// ("em 3" a 2 tokens) suprime o termo quantificador; o termo distante
	// ("adequada") continua flagged
	d = AnalyzeText("Exportação adequada com no mínimo em 3 formatos aceitos")
	if len(d.WeakPhrases) != 1 || d.WeakPhrases[0].Term != "adequada" {
		t.Fatalf("quantificação imediata deveria ancorar só o quantificador: %+v", d.WeakPhrases)
	}

	// dígito adjacente a unidade SUPRIME ("1 m")
	d = AnalyzeText("Tolerância de tamanho adequado: 12 +/- 1 m")
	if len(d.WeakPhrases) != 0 {
		t.Fatalf("âncora de unidade ('1 m') deveria suprimir: %+v", d.WeakPhrases)
	}

	// dígito colado em unidade SUPRIME ("200ms")
	d = AnalyzeText("Resposta adequada em até 200ms sob carga")
	if len(d.WeakPhrases) != 0 {
		t.Fatalf("âncora composta ('200ms') deveria suprimir: %+v", d.WeakPhrases)
	}

	// fim de frase corta a janela: dígito da frase seguinte não ancora
	d = AnalyzeText("Resumo adequado. Depois, 3 itens entram na lista.")
	if len(d.WeakPhrases) != 1 || d.WeakPhrases[0].Term != "adequado" {
		t.Fatalf("dígito da frase seguinte não deveria ancorar: %+v", d.WeakPhrases)
	}

	// trade-off documentado: quantificação por substantivo de contagem
	// ("10 usuários") não ancora — finding advisory, o juiz decide
	d = AnalyzeText("O máximo deve ser 10 usuários por sala")
	if len(d.WeakPhrases) != 1 || d.WeakPhrases[0].Term != "máximo" {
		t.Fatalf("trade-off de contagem ('10 usuários'): %+v", d.WeakPhrases)
	}

	// ponto decimal não corta a frase — caso SEM ":" na janela (o ":"
	// inicial ancoraria e mascararia o decimal): "200.5 ms" ancora por
	// dígito decimal adjacente a unidade
	d = AnalyzeText("Latência adequada em até 200.5 ms sob carga")
	if len(d.WeakPhrases) != 0 {
		t.Fatalf("decimal adjacente a unidade deveria suprimir: %+v", d.WeakPhrases)
	}

	// regressão rune/byte: acentos ENTRE o termo e a âncora — o recorte
	// da janela é rune-safe e a âncora "200 ms" (mesma frase) sobrevive
	// (com corte byte/rune quebrado, "ms" virava "m" e o teste falharia)
	d = AnalyzeText("O formato adequado na operação de exportação em até 200 ms. Depois outra coisa.")
	if len(d.WeakPhrases) != 0 {
		t.Fatalf("acento antes do fim da frase quebrou a janela (rune/byte): %+v", d.WeakPhrases)
	}
	// guarda secundária: variante com vírgula antes do termo
	d = AnalyzeText("Na operação de exportação, o formato adequado em até 200 ms. Depois outra coisa.")
	if len(d.WeakPhrases) != 0 {
		t.Fatalf("guarda: variante com vírgula deveria suprimir: %+v", d.WeakPhrases)
	}

	// regressão rune/byte inversa: acento no rest (janela UTF-8 válida)
	// + dígito na frase SEGUINTE continua sem ancorar
	d = AnalyzeText("Exportação adequada à operação seguinte. Depois, 3 itens entram.")
	if len(d.WeakPhrases) != 1 || d.WeakPhrases[0].Term != "adequada" {
		t.Fatalf("dígito da frase seguinte (janela com acento) não deveria ancorar: %+v", d.WeakPhrases)
	}

	// unidade avulsa sem dígito não ancora ("m" e "s" soltos)
	d = AnalyzeText("Interface adequada (ver detalhe em m e s)")
	if len(d.WeakPhrases) != 1 || d.WeakPhrases[0].Term != "adequada" {
		t.Fatalf("unidade avulsa sem dígito não deveria ancorar: %+v", d.WeakPhrases)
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

// Verificabilidade (P-05/ISO 29148 — a metade faltante): âncoras de
// verificação (dígito = métrica/valor; tokens de referência/
// mensuração) → ok=true; sem âncora → ok=false com a nota declarando a
// heurística. Finding informativo — não altera score nem
// suggest_markings.
func TestVerifiable(t *testing.T) {
	// dígito → ok com âncora "dígito" (PT)
	v := AnalyzeText("O sistema deve responder em até 200 ms").Verifiable
	if !v.OK || !reflect.DeepEqual(v.Anchors, []string{"dígito"}) || v.Note == "" {
		t.Fatalf("dígito PT: %+v", v)
	}

	// dígito (EN) — o léxico de tokens é PT, o dígito cobre EN
	v = AnalyzeText("The system shall respond within 200 ms").Verifiable
	if !v.OK || !reflect.DeepEqual(v.Anchors, []string{"dígito"}) {
		t.Fatalf("dígito EN: %+v", v)
	}

	// token de referência ("conforme tabela X") → ok
	v = AnalyzeText("O layout da tela deve seguir conforme tabela X do design").Verifiable
	if !v.OK || !reflect.DeepEqual(v.Anchors, []string{"conforme"}) {
		t.Fatalf("conforme: %+v", v)
	}

	// token composto com case folding unicode
	v = AnalyzeText("O sistema deve registrar NO MÍNIMO um backup diário").Verifiable
	if !v.OK || !reflect.DeepEqual(v.Anchors, []string{"no mínimo"}) {
		t.Fatalf("NO MÍNIMO: %+v", v)
	}

	// sem âncora → ok=false, anchors vazio (não null), note presente
	v = AnalyzeText("O sistema deve ser amigável").Verifiable
	if v.OK || len(v.Anchors) != 0 || v.Note != verifiableNote {
		t.Fatalf("sem âncora: %+v", v)
	}

	// word boundary unicode: falso 'medido' dentro de palavra não conta
	v = AnalyzeText("O tempo será remedido depois").Verifiable
	if v.OK || len(v.Anchors) != 0 {
		t.Fatalf("'medido' dentro de 'remedido' deveria ser bloqueado: %+v", v)
	}

	// âncoras distintas na ordem da 1ª ocorrência (token antes do dígito)
	v = AnalyzeText("Relatório conforme anexo com no mínimo 2 colunas").Verifiable
	if !v.OK || !reflect.DeepEqual(v.Anchors, []string{"conforme", "no mínimo", "dígito"}) {
		t.Fatalf("ordem das âncoras: %+v", v)
	}

	// informativo: verifiable não vira sugestão nem altera o score da rubrica
	// (texto sem weak phrase e sem âncora → suggest_markings vazio)
	out := RunV2("O relatório deve ser muito claro", nil)
	if out.SuggestMarkings.C2 != nil || out.SuggestMarkings.C4 != nil {
		t.Errorf("verifiable sem âncora não deveria sugerir nada: %+v", out.SuggestMarkings)
	}
}

// Léxico PT v2 — inflexões de gênero/número dos adjetivos e termos
// canônicos adicionais: flagged com word boundary; âncora de métrica
// continua exceção; quantificadores ficam no plural ("muito" solto não
// é termo — falso positivo massivo).
func TestWeakPhrasesPTInflections(t *testing.T) {
	// feminino e plural flagged
	for _, term := range []string{"adequada", "flexíveis", "eficazes", "melhores", "pontuais"} {
		d := AnalyzeText("O sistema deve manter a resposta " + term)
		found := false
		for _, w := range d.WeakPhrases {
			if w.Term == term {
				found = true
			}
		}
		if !found {
			t.Errorf("%q deveria ser flagged (inflexão): %+v", term, d.WeakPhrases)
		}
	}

	// âncora de métrica continua exceção para as inflexões
	d := AnalyzeText("A taxa de erro adequada: < 15% do total")
	if len(d.WeakPhrases) != 0 {
		t.Errorf("'adequada' ancorado em métrica não deveria ser flagged: %+v", d.WeakPhrases)
	}

	// "muito" solto não é termo (quantificadores ficam no plural)
	d = AnalyzeText("O relatório deve ser muito claro")
	if len(d.WeakPhrases) != 0 {
		t.Errorf("'muito' solto não deveria ser flagged: %+v", d.WeakPhrases)
	}

	// word boundary preservado com o léxico expandido: 'melhor' dentro
	// de 'melhoria' (e o novo 'melhores') não casam
	d = AnalyzeText("O pipeline precisa de melhoria no fluxo de revisão")
	if len(d.WeakPhrases) != 0 {
		t.Errorf("'melhor'/'melhores' não deveriam casar em 'melhoria': %+v", d.WeakPhrases)
	}

	// canônicos adicionais flagged (frases e termos novos)
	for _, tc := range []struct {
		text, term string
	}{
		{"O sistema deve usar tecnologia de ponta", "tecnologia de ponta"},
		{"O sistema deve ter hardware de última geração", "de última geração"},
		{"O sistema deve oferecer experiência ideal", "ideal"},
		{"O sistema deve gerar ganho significativo", "significativo"},
		{"O sistema deve ter desempenho substancial", "substancial"},
		{"O sistema deve produzir resultado aceitável", "aceitável"},
	} {
		d := AnalyzeText(tc.text)
		found := false
		for _, w := range d.WeakPhrases {
			if w.Term == tc.term {
				found = true
			}
		}
		if !found {
			t.Errorf("%q deveria ser flagged (canônico): %+v", tc.term, d.WeakPhrases)
		}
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

	// Empates/maiorias com N maior (par > 2 e ímpar): a fórmula de
	// maioria estrita (votes*2 > n) generaliza — empate exato
	// (votes*2 == n) vira fail-closed em qualquer N par.
	mkJudges := func(n, k int) []Markings {
		ms := make([]Markings, 0, n)
		for i := 0; i < n; i++ {
			if i < k {
				ms = append(ms, Markings{C1: true})
			} else {
				ms = append(ms, Markings{})
			}
		}
		return ms
	}
	for _, tc := range []struct {
		n, votesMet         int
		wantMet, wantDiverg bool
	}{
		{4, 2, false, true}, // 2-2 → empate fail-closed
		{4, 3, true, false}, // 3-1 → maioria a favor
		{5, 3, true, false}, // 3-2 → maioria a favor
		{6, 3, false, true}, // 3-3 → empate fail-closed
		{7, 4, true, false}, // 4-3 → maioria a favor
	} {
		agg, combined := Aggregate(mkJudges(tc.n, tc.votesMet))
		c1 := agg.PerCriterion[0]
		if c1.Met != tc.wantMet || c1.Divergent != tc.wantDiverg ||
			c1.VotesMet != tc.votesMet || c1.Judges != tc.n {
			t.Errorf("N=%d votos %d-%d: C1 = %+v, want met=%v divergent=%v",
				tc.n, tc.votesMet, tc.n-tc.votesMet, c1, tc.wantMet, tc.wantDiverg)
		}
		if combined.C1 != tc.wantMet {
			t.Errorf("N=%d: combined C1 = %v, want %v (fail-closed no empate)", tc.n, combined.C1, tc.wantMet)
		}
		if agg.Judges != tc.n || len(agg.PerCriterion) != 5 {
			t.Errorf("N=%d: shape da agregação: %+v", tc.n, agg)
		}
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

// Decimal com unidade colada ancora (varredura final): o token começa
// com PARTE NUMÉRICA (dígitos + ponto interior) e o restante é unidade
// da tabela ("2.5kg", "200.5ms"); sufixo não-unidade ("3formatos") não
// ancora; inteiro colado ("12kg") continua ancorando.
func TestWeakPhraseDecimalGluedUnit(t *testing.T) {
	// decimal colado em unidade SUPRIME ("2.5kg")
	d := AnalyzeText("Peso adequado em até 2.5kg sob carga")
	if len(d.WeakPhrases) != 0 {
		t.Fatalf("decimal colado em unidade ('2.5kg') deveria suprimir: %+v", d.WeakPhrases)
	}

	// decimal colado em unidade SUPRIME ("200.5ms"), sem ':' na janela
	// (a ':' inicial ancoraria e mascararia o caso)
	d = AnalyzeText("Resposta adequada em até 200.5ms sob carga")
	if len(d.WeakPhrases) != 0 {
		t.Fatalf("decimal colado em unidade ('200.5ms') deveria suprimir: %+v", d.WeakPhrases)
	}

	// sufixo não é unidade → NÃO ancora ("3formatos")
	d = AnalyzeText("Relatório adequado com 3formatos gerados")
	if len(d.WeakPhrases) != 1 || d.WeakPhrases[0].Term != "adequado" {
		t.Fatalf("sufixo não-unidade ('3formatos') não deveria ancorar: %+v", d.WeakPhrases)
	}

	// inteiro colado continua ancorando ("12kg")
	d = AnalyzeText("Carga adequada em até 12kg sob teste")
	if len(d.WeakPhrases) != 0 {
		t.Fatalf("inteiro colado ('12kg') deveria continuar suprimindo: %+v", d.WeakPhrases)
	}
}

// Lacunas do léxico PT (varredura final): gaps nomeados na revisão
// ("significativamente", "fácil"/"fáceis" solo, femininos plurais dos
// quantificadores) + plurais faltantes das famílias já presentes — cada
// um flagged; a frase fixa "fácil de usar" segue reivindicando o span
// sobre "fácil" solo.
func TestWeakPhrasesPTLexGaps(t *testing.T) {
	for _, tc := range []struct {
		text, term string
	}{
		{"O sistema deve melhorar significativamente o desempenho", "significativamente"},
		{"O sistema deve ser fácil de operar", "fácil"},
		{"O sistema deve oferecer tarefas fáceis de configurar", "fáceis"},
		{"O sistema deve processar muitas solicitações por vez", "muitas"},
		{"O relatório deve conter algumas seções opcionais", "algumas"},
		{"O processo deve falhar poucas vezes ao mês", "poucas"},
		{"O sistema deve atender diversas regiões ao mesmo tempo", "diversas"},
		{"O sistema deve aceitar formatos aplicáveis ao contrato", "aplicáveis"},
		{"O sistema deve ter interfaces amigáveis ao operador", "amigáveis"},
		{"O backup deve ser mantido por períodos confiáveis", "confiáveis"},
		{"O sistema deve gerar saídas aceitáveis ao auditor", "aceitáveis"},
		{"O sistema deve ter margens substanciais de folga", "substanciais"},
		{"O sistema deve cobrir os cenários ideais do fluxo", "ideais"},
	} {
		d := AnalyzeText(tc.text)
		found := false
		for _, w := range d.WeakPhrases {
			if w.Term == tc.term {
				found = true
			}
		}
		if !found {
			t.Errorf("%q deveria ser flagged (gap do léxico PT): %+v", tc.term, d.WeakPhrases)
		}
	}

	// span claiming: "fácil" solo NÃO é flagged dentro da frase fixa
	// "fácil de usar" — o termo mais longo reivindica o span
	d := AnalyzeText("O sistema deve ser fácil de usar")
	if len(d.WeakPhrases) != 1 || d.WeakPhrases[0].Term != "fácil de usar" {
		t.Fatalf("span claiming 'fácil de usar': %+v", d.WeakPhrases)
	}
}

// Modais plurais PT (varredura final): EARS (sujeito + ação) e a
// singularidade funcionam para sujeito plural — "devem", "precisam",
// "têm que", "deverão" e "serão" contam como modais.
func TestEarsPluralModals(t *testing.T) {
	// sujeito plural com "devem" → has_subject/has_action/ears_ok true
	text := "Os usuários devem receber o e-mail adequado quando o envio falhar"
	e := AnalyzeText(text).EARS
	if !e.HasSubject || !e.HasAction || !e.EarsOK || !e.HasCondition {
		t.Fatalf("plural 'devem': %+v", e)
	}

	// singularidade conta o modal plural (1 modal → singular)
	s := AnalyzeText("Os usuários devem receber o e-mail adequado").Singularity
	if s.PossibleNonSingular || s.ModalCount != 1 || !reflect.DeepEqual(s.Modals, []string{"devem"}) {
		t.Fatalf("singularidade 'devem': %+v", s)
	}

	// plural + singular no mesmo requisito → possível não-singularidade
	text = "As filiais precisam atualizar o cadastro e o sistema deve confirmar"
	s = AnalyzeText(text).Singularity
	if !s.PossibleNonSingular || s.ModalCount != 2 || !reflect.DeepEqual(s.Modals, []string{"precisam", "deve"}) {
		t.Fatalf("plural + singular: %+v", s)
	}
	if !AnalyzeText(text).EARS.HasSubject {
		t.Errorf("sujeito plural com 'precisam' deveria casar: %+v", AnalyzeText(text).EARS)
	}

	// "têm que", "deverão" e "serão" com sujeito plural
	e = AnalyzeText("Os operadores têm que registrar o log de acesso").EARS
	if !e.HasSubject || !e.HasAction || !e.EarsOK {
		t.Fatalf("'têm que': %+v", e)
	}
	e = AnalyzeText("As filiais deverão sincronizar o catálogo diariamente").EARS
	if !e.HasSubject || !e.HasAction || !e.EarsOK {
		t.Fatalf("'deverão': %+v", e)
	}
	e = AnalyzeText("Os relatórios serão exportados pelo scheduler").EARS
	if !e.HasSubject || !e.HasAction || !e.EarsOK {
		t.Fatalf("'serão': %+v", e)
	}
}

// Âncoras de verificabilidade em EN (varredura final): quantificador de
// valor, referência e mensuração declarada em inglês — mesma semântica
// dos tokens PT; o dígito continua cobrindo valor/unidade sem token.
func TestVerifiableENAnchors(t *testing.T) {
	// "at least" + dígito, na ordem da 1ª ocorrência
	v := AnalyzeText("The response time shall be at least 200 ms").Verifiable
	if !v.OK || !reflect.DeepEqual(v.Anchors, []string{"at least", "dígito"}) {
		t.Fatalf("'at least': %+v", v)
	}

	// "at most"
	v = AnalyzeText("The payload shall be at most 10 kb").Verifiable
	if !v.OK || !reflect.DeepEqual(v.Anchors, []string{"at most", "dígito"}) {
		t.Fatalf("'at most': %+v", v)
	}

	// referência + mensuração EN sem dígito → ok por token (ordem da
	// 1ª ocorrência)
	v = AnalyzeText("The error rate is measured according to the baseline").Verifiable
	if !v.OK || !reflect.DeepEqual(v.Anchors, []string{"measured", "according to"}) {
		t.Fatalf("'measured'/'according to': %+v", v)
	}

	v = AnalyzeText("The exported rows shall be the ones reported and listed").Verifiable
	if !v.OK || !reflect.DeepEqual(v.Anchors, []string{"reported", "listed"}) {
		t.Fatalf("'reported'/'listed': %+v", v)
	}

	v = AnalyzeText("All changes are recorded in the audit log").Verifiable
	if !v.OK || !reflect.DeepEqual(v.Anchors, []string{"recorded"}) {
		t.Fatalf("'recorded': %+v", v)
	}

	// EN só com dígito → âncora "dígito" (o léxico de tokens não é
	// pré-requisito para ok)
	v = AnalyzeText("The system shall respond within 300 ms").Verifiable
	if !v.OK || !reflect.DeepEqual(v.Anchors, []string{"dígito"}) {
		t.Fatalf("dígito EN: %+v", v)
	}

	// word boundary: 'listed' dentro de palavra não conta
	v = AnalyzeText("The results are prelisted in memory").Verifiable
	if v.OK || len(v.Anchors) != 0 {
		t.Fatalf("'listed' dentro de 'prelisted' deveria ser bloqueado: %+v", v)
	}
}

// ';' como fim de frase na janela de âncora de métrica (varredura
// final): ';' seguido de espaço/fim corta — o dígito da oração
// seguinte não ancora o termo da oração anterior; ';' colado em letra
// não corta (mesma regra de .!?).
func TestSentenceWindowSemicolon(t *testing.T) {
	d := AnalyzeText("Fila adequada; depois, 3 itens são processados.")
	if len(d.WeakPhrases) != 1 || d.WeakPhrases[0].Term != "adequada" {
		t.Fatalf("';' deveria cortar a janela (dígito da oração seguinte não ancora): %+v", d.WeakPhrases)
	}

	// ';' colado em letra não corta — a métrica da mesma sequência
	// continua ancorando
	d = AnalyzeText("Resumo adequado;3 itens entram depois")
	if len(d.WeakPhrases) != 0 {
		t.Fatalf("';' sem espaço não deveria cortar a janela: %+v", d.WeakPhrases)
	}
}
