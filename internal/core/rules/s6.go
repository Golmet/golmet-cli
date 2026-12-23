package rules

import (
	"regexp"
	"strings"

	"github.com/Golmet/golmet-cli/internal/adapters/fsutil"
	"github.com/Golmet/golmet-cli/internal/core"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// Padrões do PROPAGATION_STATUS.md — cabeçalho de seção pendente
// ("## Pendentes", "## Entradas pendentes", ...) e IDs nas linhas da
// tabela. Parse tolerante: o formato da tabela varia entre módulos
// (colunas diferentes), o sinal é a linha com CR-/RN- dentro da seção
// pendente. Lê o Plain (fences blankados) — tabelas de exemplo em code
// blocks não viram falso positivo.
var (
	s6PendingHead  = regexp.MustCompile(`(?i)^#{1,6}\s+.*\bpend`)
	s6ResolvedHead = regexp.MustCompile(`(?i)\b(resolv|conclu|done)`)
	s6RowIDs       = regexp.MustCompile(`(?:CR|RN)-\d{3}`)
	s6RowSep       = regexp.MustCompile(`^:?-{2,}`)
)

// s6PropFiles — onde o PROPAGATION_STATUS.md vive (canônico primeiro,
// fallback raiz — mesma resolução IMP-011 do guard).
var s6PropFiles = []string{"quality/PROPAGATION_STATUS.md", "PROPAGATION_STATUS.md"}

// s6SampleMax — IDs amostrados na mensagem (o finding é um por workspace;
// a mensagem amostra, o guard reconcilia tudo).
const s6SampleMax = 5

// S6 — PROPAGATION_STATUS.md com entradas de propagação pendentes
// (METHODOLOGY §9 soft): a pendência já está registrada (pelo
// gm-cr-propagation-guard) e o validate a ecoa como worklist — hoje só
// aparecia se o guard rodasse explicitamente. Um finding por workspace
// (nada de ruído por RN); sem o arquivo ou sem pendentes = zero ruído.
func S6(ctx *Context) []core.GolmetError {
	file := s6FindPropFile(ctx)
	if file == nil {
		return nil
	}
	rows, firstLine, sample := s6ScanPending(file)
	if rows == 0 {
		return nil
	}
	msg := i18n.T("rules.s6_msg", rows) + ": " + strings.Join(sample, ", ")
	return []core.GolmetError{warn("S6", "Propagation", "", file.Rel, firstLine, msg,
		i18n.T("rules.s6_fix"))}
}

// s6FindPropFile localiza o PROPAGATION_STATUS.md (canônico primeiro,
// fallback raiz — mesma resolução IMP-011 do guard).
func s6FindPropFile(ctx *Context) *fsutil.FileDoc {
	for _, cand := range s6PropFiles {
		for i := range ctx.Files {
			if ctx.Files[i].Rel == cand {
				return &ctx.Files[i]
			}
		}
	}
	return nil
}

// s6ScanPending varre o Plain (fences blankados — tabelas de exemplo em
// code blocks não viram falso positivo) contando as linhas pendentes.
// Formato tolerante: a tabela varia entre módulos (colunas diferentes); o
// sinal é a linha com CR-/RN- dentro da seção de cabeçalho pendente.
func s6ScanPending(file *fsutil.FileDoc) (rows, firstLine int, sample []string) {
	inPending := false
	seen := map[string]bool{}
	for i, line := range file.Plain {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			// novo cabeçalho: entra/exita da seção pendente — header com
			// âncora de resolvido ("## Pendências resolvidas",
			// "## Resolved pendings") não abre seção pendente
			inPending = s6PendingHead.MatchString(trimmed) && !s6ResolvedHead.MatchString(trimmed)
			continue
		}
		if !inPending || !strings.HasPrefix(trimmed, "|") {
			continue
		}
		if s6RowSep.MatchString(strings.Trim(trimmed, "|")) {
			continue // linha separadora |---|---|
		}
		ids := s6RowIDs.FindAllString(trimmed, -1)
		if len(ids) == 0 {
			continue
		}
		rows++
		if firstLine == 0 {
			firstLine = i + 1
		}
		for _, id := range ids {
			if !seen[id] && len(sample) < s6SampleMax {
				seen[id] = true
				sample = append(sample, id)
			}
		}
	}
	return rows, firstLine, sample
}
