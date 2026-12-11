package scan

import (
	"os"
	"testing"

	"github.com/Golmet/golmet-cli/internal/core"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// TestMain pinna o locale EN para o binário de teste: as asserções ancoram
// os outputs EN do catálogo (independente do LANG/GOLMET_LOCALE da máquina).
// O comportamento de produção segue a cadeia de resolução normal (env/OS).
func TestMain(m *testing.M) {
	i18n.SetLocale("en")
	os.Exit(m.Run())
}

type Severity = core.Severity
type GolmetError = core.GolmetError

const (
	severityError   = core.SeverityError
	severityWarning = core.SeverityWarning
)

func summary(xs []core.GolmetError) []string {
	var out []string
	for _, e := range xs {
		out = append(out, e.Rule+"@"+e.File+":"+itoa(e.Line))
	}
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
