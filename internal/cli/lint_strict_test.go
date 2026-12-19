package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Golmet/golmet-cli/internal/core"
)

// lintWarnOnlyWs — workspace com UM warning (L7-size: DECISIONS.md acima
// do limiar) e nenhum error. Home vazio → sem view de config do engine.
func lintWarnOnlyWs(t *testing.T) (string, string) {
	t.Helper()
	ws := t.TempDir()
	os.WriteFile(filepath.Join(ws, "DECISIONS.md"), []byte(strings.Repeat("linha\n", 801)), 0o644)
	return ws, t.TempDir()
}

// lintErrWs — home com manifest stale (L4 error): entrada apontando para
// arquivo que não existe. Mesma shape do fixture do TestL4ManifestStale.
func lintErrWs(t *testing.T) (string, string) {
	t.Helper()
	ws := t.TempDir()
	home := t.TempDir()
	cfg := filepath.Join(home, ".config", "opencode")
	os.MkdirAll(filepath.Join(cfg, ".golmet", "skills", "gm-a"), 0o755)
	os.WriteFile(filepath.Join(cfg, ".golmet", "skills", "gm-a", "SKILL.md"), []byte("ok\n"), 0o644)
	os.WriteFile(filepath.Join(cfg, ".golmet", "manifest.json"), []byte(
		`{"version":"1","updated_at":"2026-01-01T00:00:00Z","layers":{"core":{"source":"embedded"}},"files":[{"file":".golmet/skills/gm-a/SKILL.md","sha256":"x","layer":"core"},{"file":"rules/packs/org.md","sha256":"y","layer":"core"}]}`), 0o644)
	return ws, home
}

// TestLintExitTolerantDefaultStrict — IMP-PLANO-4a: warning NÃO bloqueia
// por default (tolerante — docs/reference/severity.md); --strict (opt-in)
// promove warning a bloqueante. Error bloqueia nos dois modos.
func TestLintExitTolerantDefaultStrict(t *testing.T) {
	ws, home := lintWarnOnlyWs(t)

	// default tolerante: warning → exit 0
	if _, err := runCmd(t, "lint", "--workspace", ws, "--home", home); err != nil {
		t.Fatalf("lint tolerante com só warning deveria sair 0: %v", err)
	}
	// --strict: warning → exit 2
	_, err := runCmd(t, "lint", "--workspace", ws, "--home", home, "--strict")
	if code, ok := ExitCodeOf(err); !ok || code != 2 {
		t.Errorf("lint --strict com warning deveria sair 2, veio %d (ok=%v)", code, ok)
	}

	// error → exit 2 nos dois modos
	ews, ehome := lintErrWs(t)
	_, err = runCmd(t, "lint", "--workspace", ews, "--home", ehome)
	if code, ok := ExitCodeOf(err); !ok || code != 2 {
		t.Errorf("lint com error deveria sair 2 (default), veio %d (ok=%v)", code, ok)
	}
	_, err = runCmd(t, "lint", "--workspace", ews, "--home", ehome, "--strict")
	if code, ok := ExitCodeOf(err); !ok || code != 2 {
		t.Errorf("lint --strict com error deveria sair 2, veio %d (ok=%v)", code, ok)
	}
}

// TestLintJSONEnvelope — IMP-PLANO-5: `lint --json` devolve o envelope
// versionado {report:{kind,version,scope,summary}, findings[]} (shape v1).
func TestLintJSONEnvelope(t *testing.T) {
	ws, home := lintWarnOnlyWs(t)
	out, err := runCmd(t, "lint", "--workspace", ws, "--home", home, "--json")
	if err != nil {
		t.Fatalf("lint --json: %v\n%s", err, out)
	}
	var env core.Envelope
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("lint --json não é o envelope v1: %v\n%s", err, out)
	}
	if env.Report.Kind != "lint" || env.Report.Version != core.ReportVersion {
		t.Errorf("report.kind/version = %q/%q, want lint/%s", env.Report.Kind, env.Report.Version, core.ReportVersion)
	}
	if wsAbs, aerr := filepath.Abs(ws); aerr == nil && env.Report.Scope != wsAbs {
		t.Errorf("report.scope = %q, want o workspace absoluto %q", env.Report.Scope, wsAbs)
	}
	if v, _ := env.Report.Summary["warnings"].(float64); v != 1 {
		t.Errorf("summary.warnings = %v, want 1", env.Report.Summary["warnings"])
	}
	findings, ok := env.Findings.([]any)
	if !ok || len(findings) != 1 {
		t.Fatalf("findings = %#v, want 1 finding L7-size", env.Findings)
	}
	f0, _ := findings[0].(map[string]any)
	if f0["check"] != "L7-size" || f0["severity"] != "warning" {
		t.Errorf("finding[0] = %v, want L7-size/warning", f0)
	}
	if fix, _ := f0["fix"].(string); strings.TrimSpace(fix) == "" {
		t.Errorf("finding[0].fix vazio — fix é contrato (IMP-PLANO-6)")
	}
}

// TestValidateJSONEnvelope — IMP-PLANO-5: `validate --json` devolve o
// envelope versionado com os findings achatados errors→warnings.
func TestValidateJSONEnvelope(t *testing.T) {
	ws := scaffoldWs(t)
	out, err := runCmd(t, "validate", ws, "--json", "--tolerant")
	if err != nil {
		t.Fatalf("validate --json: %v\n%s", err, out)
	}
	var env core.Envelope
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("validate --json não é o envelope v1: %v\n%s", err, out)
	}
	if env.Report.Kind != "validate" || env.Report.Version != core.ReportVersion {
		t.Errorf("report.kind/version = %q/%q, want validate/%s", env.Report.Kind, env.Report.Version, core.ReportVersion)
	}
	if env.Report.Scope != ws {
		t.Errorf("report.scope = %q, want %q (scan.Run absolutiza)", env.Report.Scope, ws)
	}
	if ctxv, _ := env.Report.Summary["context"].(string); ctxv != "workspace-produto" {
		t.Errorf("summary.context = %v, want workspace-produto", env.Report.Summary["context"])
	}
	if _, ok := env.Report.Summary["errors"]; !ok {
		t.Errorf("summary.errors ausente do envelope: %v", env.Report.Summary)
	}
	if env.Findings == nil {
		t.Errorf("findings deve ser array (vazio ok), veio null")
	}
}
