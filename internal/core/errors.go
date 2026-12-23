// Package core define os tipos compartilhados do kit — em especial o
// erro estruturado consumível por agentes (METHODOLOGY v1 §11).
package core

import "strings"

// Severity classifica um finding: hard (bloqueia) ou soft (aviso).
// Vocabulário canônico lowercase (error|warning|info) — contrato completo
// em docs/reference/severity.md: `error` muda veredito em strict,
// `warning` é advisory + worklist, `info` nunca muda veredito.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

// severityAliases — labels legados aceitos por NormalizeSeverity por 1
// release (compatibilidade de consumers que filtram por label). O kit
// sempre EMITE lowercase; o alias cobre entrada de terceiros
// (casing legado tipo Error/Warning/Info cai no ToLower; variantes
// curtas err/warn/inf também são aceitas).
var severityAliases = map[string]Severity{
	"error":   SeverityError,
	"warning": SeverityWarning,
	"info":    SeverityInfo,
	"err":     SeverityError,
	"warn":    SeverityWarning,
	"inf":     SeverityInfo,
}

// NormalizeSeverity resolve um label de severidade (possivelmente legado
// ou fora do casing) para o vocabulário canônico lowercase. Desconhecido
// → "" (o caller decide o default) — nunca inventa severidade.
func NormalizeSeverity(s string) Severity {
	return severityAliases[strings.ToLower(strings.TrimSpace(s))]
}

// GolmetError é o erro estruturado do METHODOLOGY v1 §11. Os campos file,
// entity, id, rule, message e fix são o contrato §11; line e severity
// são extensões v0 (aditivas) para saída human e degradação --tolerant.
type GolmetError struct {
	File     string   `json:"file"`
	Line     int      `json:"line,omitempty"`
	Entity   string   `json:"entity"`
	ID       string   `json:"id,omitempty"`
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
	Fix      string   `json:"fix"`
}

// Error implementa error para uso incidental em logs.
func (e GolmetError) Error() string {
	loc := e.File
	if e.Line > 0 {
		loc += ":" + itoa(e.Line)
	}
	id := ""
	if e.ID != "" {
		id = " " + e.ID
	}
	return "[" + loc + "] " + e.Entity + id + " [" + e.Rule + "] " + e.Message
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
