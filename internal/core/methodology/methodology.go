// Package methodology lê e migra a chave de versão da Metodologia no
// golmet.yaml (METHODOLOGY §3): `methodology: 1`. É o ÚNICO ponto do kit
// que interpreta essa chave — scan, doctor, status, scaffold e init a
// consomem daqui.
//
// A chave legada `format:` (nome da spec antes da renomeação FORMAT →
// METHODOLOGY) é um ALIAS OBSOLETO: continua aceita (State=Legacy,
// Accepted()==true) até a próxima major, e cada superfície emite um AVISO
// com a remediação (renomear a chave). A migração determinística
// (MigrateYAML / MigrateFile) a executa sem tocar no resto do arquivo.
package methodology

import (
	"os"
	"regexp"

	"github.com/Golmet/golmet-cli/internal/core/frontmatter"
)

const (
	// Key é a chave vigente da versão da Metodologia no golmet.yaml.
	Key = "methodology"
	// LegacyKey é o nome anterior da chave (spec FORMAT): alias obsoleto.
	LegacyKey = "format"
	// Supported é a versão da Metodologia que este kit implementa.
	Supported = "1"
)

// State classifica o que o golmet.yaml declara sobre a versão.
type State int

const (
	// Missing — nem `methodology` nem `format` declarados.
	Missing State = iota
	// Legacy — só a chave antiga `format: 1` está presente (alias obsoleto).
	Legacy
	// Unsupported — `methodology` declarado com versão que o kit não suporta.
	Unsupported
	// OK — `methodology: 1`.
	OK
)

// Result é o resultado de Read.
type Result struct {
	State   State
	Version string // valor declarado (vazio em Missing)
}

// Read interpreta os campos do golmet.yaml. `methodology` tem precedência;
// `format` sozinho é Legacy (nunca OK).
func Read(fields map[string]frontmatter.Value) Result {
	if v, ok := fields[Key]; ok && v.Str != "" {
		if v.Str == Supported {
			return Result{State: OK, Version: v.Str}
		}
		return Result{State: Unsupported, Version: v.Str}
	}
	if v, ok := fields[LegacyKey]; ok && v.Str != "" {
		if v.Str == Supported {
			return Result{State: Legacy, Version: v.Str}
		}
		return Result{State: Unsupported, Version: v.Str}
	}
	return Result{State: Missing}
}

// Accepted diz se o kit aceita a declaração: OK, ou Legacy (o alias
// obsoleto `format: 1`, aceito com aviso até a próxima major).
func (r Result) Accepted() bool { return r.State == OK || r.State == Legacy }

var (
	legacyLine = regexp.MustCompile(`(?m)^format(\s*:)`)
	newLine    = regexp.MustCompile(`(?m)^methodology\s*:`)
)

// MigrateYAML renomeia a chave de topo `format:` para `methodology:`,
// preservando valor, comentários e todo o resto do texto. Idempotente.
// Não migra se `methodology:` já existe (a chave nova vence; o resíduo
// `format:` fica para revisão humana).
func MigrateYAML(src string) (string, bool) {
	if !legacyLine.MatchString(src) || newLine.MatchString(src) {
		return src, false
	}
	return legacyLine.ReplaceAllString(src, Key+"$1"), true
}

// MigrateFile aplica MigrateYAML no arquivo e reescreve só se mudou.
func MigrateFile(path string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	out, changed := MigrateYAML(string(data))
	if !changed {
		return false, nil
	}
	return true, os.WriteFile(path, []byte(out), 0o644)
}
