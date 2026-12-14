// QA blocking finding B1 — guarda-hífen no matcher no-leak: o seed EN de
// cli.uninstall.flag_only embute o CSV de layer-IDs do uninstall
// (ferramental,estado,packs,pessoal,nao-geridos,engine) — IDs são
// IDENTIFICADORES de máquina (ValidLayerIDs/LayerNaoGeridos) e viajam
// verbatim para todo locale scaffoldado. O marcador stripped "nao"
// (§8b) casava DENTRO do identificador e o loop scaffold→translate→lint
// nunca passava. O guarda descarta casamentos com '-' adjacente
// (countMarkerMatches) — TODOS os testes abaixo falhariam antes do fix.
package i18n

import (
	"strings"
	"testing"
)

// shippedFlagOnlyValue — o valor REAL do catálogo EN embutido (não cópia
// literal: o teste segue o catálogo se o valor evoluir), com sanity de
// que contém o identificador que dispara o falso positivo.
func shippedFlagOnlyValue(t *testing.T) string {
	t.Helper()
	v, ok := enCatalog()["cli.uninstall.flag_only"]
	if !ok {
		t.Fatalf("cli.uninstall.flag_only ausente do EN embutido")
	}
	if !strings.Contains(v, "nao-geridos") {
		t.Fatalf("fixture inválida: valor EN sem o identificador nao-geridos: %q", v)
	}
	return v
}

// TestNoLeakHyphenGuardShippedFlagOnly — o valor REAL shippado (com o CSV
// de layer-IDs) produz ZERO casamentos aceitos do par "não"/"nao": a
// ocorrência dentro de "nao-geridos" é descartada. Integração: es
// scaffoldado espelhando o EN inteiro (cenário QA do pack) fica sem
// finding error es:não.
func TestNoLeakHyphenGuardShippedFlagOnly(t *testing.T) {
	v := shippedFlagOnlyValue(t)
	re := noLeakRe("não")
	reStripped := noLeakRe("nao")
	nv := stripInvisibles(v)
	if n := countMarkerMatches(re, nv) + countMarkerMatches(reStripped, nv); n != 0 {
		t.Errorf("identificador de máquina contado como vazamento (%d): %q", n, v)
	}

	syntheticEN(t)
	dir := t.TempDir()
	writeFullLegacyLocale(t, dir, "es", nil) // scaffold: es herda o valor EN verbatim
	rep := lintDir(t, dir)
	if rep.Locales[0].NoLeak["não"] != 0 {
		t.Errorf("scaffold es com leak fantasma do 'não': %+v", rep.Locales[0].NoLeak)
	}
	for _, f := range rep.Findings {
		if f.Check == "no-leak" && f.Key == "não" && f.Severity == SeverityError {
			t.Errorf("finding error es:não sobreviveu ao guarda: %+v", f)
		}
	}
}

// TestNoLeakHyphenGuardKeepsProse — prosa pt real continua FLAGADA com o
// guarda ativo: NFC ("não posso…"), forma stripped pura ("nao posso…") e
// o evade NFD do §8b ("nao"+U+0303) contam 1 cada.
func TestNoLeakHyphenGuardKeepsProse(t *testing.T) {
	re := noLeakRe("não")
	reStripped := noLeakRe("nao")
	if n := countMarkerMatches(re, "não posso continuar"); n != 1 {
		t.Errorf("prosa NFC não flagada (%d matches)", n)
	}
	if n := countMarkerMatches(reStripped, "nao posso continuar"); n != 1 {
		t.Errorf("prosa stripped não flagada (%d matches)", n)
	}
	nv := stripInvisibles("nao\u0303 posso continuar") // evade NFD do §8b
	if n := countMarkerMatches(reStripped, nv); n != 1 {
		t.Errorf("evade NFD parou de contar com o guarda (%d matches)", n)
	}

	syntheticEN(t)
	dir := t.TempDir()
	writeFullLegacyLocale(t, dir, "es", map[string]string{
		"app.greeting": "hola, não posso continuar %s",
	})
	rep := lintDir(t, dir)
	if rep.Locales[0].NoLeak["não"] != 1 {
		t.Errorf("vazamento real de prosa não contabilizado: %+v", rep.Locales[0].NoLeak)
	}
}

// TestNoLeakHyphenGuardIdentifierForms — o guarda fecha os DOIS lados e
// NÃO supera: "nao-geridos" isolado, "x-nao" (pré) e "nao-x" (pós) são
// limpos; o CSV exato do valor shippado é limpo; mas com espaço (prosa)
// o vazamento conta.
func TestNoLeakHyphenGuardIdentifierForms(t *testing.T) {
	reStripped := noLeakRe("nao")
	for _, clean := range []string{
		"nao-geridos",
		"x-nao",
		"nao-x",
		"-nao-",
		"(ferramental,estado,packs,pessoal,nao-geridos,engine)",
	} {
		if n := countMarkerMatches(reStripped, clean); n != 0 {
			t.Errorf("identificador %q contado como vazamento (%d matches)", clean, n)
		}
	}
	if n := countMarkerMatches(reStripped, "nao geridos"); n != 1 {
		t.Errorf("guarda superou: hífen ausente deveria contar (%d matches)", n)
	}
}

// TestNoLeakHyphenGuardMixedValue — valor que MISTURA identificador e
// prosa: "use nao-geridos; não remova" conta EXATAMENTE 1 (o da prosa) —
// o do identificador é descartado, o da prosa permanece.
func TestNoLeakHyphenGuardMixedValue(t *testing.T) {
	re := noLeakRe("não")
	reStripped := noLeakRe("nao")
	v := "use nao-geridos; não remova"
	if n := countMarkerMatches(re, v); n != 1 {
		t.Errorf("prosa do valor misto não contada (%d matches)", n)
	}
	if n := countMarkerMatches(reStripped, v); n != 0 {
		t.Errorf("identificador do valor misto contado (%d matches)", n)
	}

	syntheticEN(t)
	dir := t.TempDir()
	writeFullLegacyLocale(t, dir, "es", map[string]string{
		"app.greeting": v + " %s",
	})
	rep := lintDir(t, dir)
	if rep.Locales[0].NoLeak["não"] != 1 {
		t.Errorf("valor misto deveria flagar exatamente 1: %+v", rep.Locales[0].NoLeak)
	}
}
