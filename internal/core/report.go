// Envelope versionado dos outputs JSON de validate/lint (contrato completo
// em docs/reference/severity.md — shape v1): um bloco report (kind, version,
// scope, summary) + findings[]. O envelope é a superfície versionada do CLI;
// os payloads MCP mantêm os campos legados e recebem o envelope como campo
// aditivo (deprecação documentada, nunca silenciosa).
package core

// ReportVersion — versão da shape do envelope {report, findings}. Mudança
// de campo removido/retipado = bump de major + nota de deprecação no
// contrato; mudança aditiva = bump de minor.
const ReportVersion = "1.0"

// ReportMeta — o bloco report do envelope. Summary é por-kind (validate:
// context/errors/warnings + contagens de entidades; lint:
// errors/warnings/by_check) — as keys de cada kind estão documentadas no
// contrato. map = marshal determinístico (keys ordenadas).
type ReportMeta struct {
	Kind    string         `json:"kind"`
	Version string         `json:"version"`
	Scope   string         `json:"scope"`
	Summary map[string]any `json:"summary"`
}

// NewReport compõe o bloco report com a versão corrente do contrato —
// o kind e o scope são do caller; a versão é sempre a const do kit.
func NewReport(kind, scope string, summary map[string]any) ReportMeta {
	if summary == nil {
		summary = map[string]any{}
	}
	return ReportMeta{Kind: kind, Version: ReportVersion, Scope: scope, Summary: summary}
}

// Envelope — a forma versionada dos outputs JSON de validate/lint.
// Findings é o slice tipado do motor (GolmetError p/ validate, lint.Finding
// p/ lint) — a severidade de cada finding segue o vocabulário canônico
// lowercase (error|warning|info).
type Envelope struct {
	Report   ReportMeta `json:"report"`
	Findings any        `json:"findings"`
}
