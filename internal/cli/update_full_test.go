// update_full_test.go — o golmet update BASE é FULL-aware: com perfil
// completo ativo num engine com skills nativas, o subset BASE é SKIPADO
// (redundante; zona e manifest intocados, exit 0) e o --check declara os
// perfis FULL detectados (full_profiles no JSON — backward compatible).
// --base força a instalação mesmo com FULL ativo; --base + --full = erro
// de uso. A detecção lê SOMENTE os config roots de engine — o manifest da
// zona .golmet/ do workspace é do BASE (scaffold grava version lá) e
// NUNCA prova FULL.
package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	coreinstall "github.com/Golmet/golmet-cli/internal/core/install"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// writeFullManifest grava um manifest de conteúdo FULL no config root do
// engine — a MESMA fonte que o materialize escreve (content.ReadContentManifest)
// e o mesmo caminho que DetectFullProfiles resolve (EngineConfigRootFor).
func writeFullManifest(t *testing.T, home, engineID, version string) {
	t.Helper()
	root, ok := coreinstall.EngineConfigRootFor(home, engineID)
	if !ok {
		t.Fatalf("engine %s sem config root", engineID)
	}
	dir := filepath.Join(root, ".golmet")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	data := `{"version":"` + version + `","updated_at":"2026-01-01T00:00:00Z","layers":{},"files":[]}`
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// FULL ativo sem --base → skip honesto: exit 0, zona intocada, mensagem
// com os caminhos de ação (--base / update --full --engine).
// pinPT — os testes deste arquivo ancoram as mensagens do catálogo PT-BR
// (os textos originais do código pré-migração i18n); o SetLocale é global e
// o pacote roda sequencial (sem t.Parallel) — seguro. Restore via cleanup
// para não vazar para testes que assumem outro locale.
func pinPT(t *testing.T) {
	t.Helper()
	i18n.SetLocale("pt-BR")
	t.Cleanup(func() { i18n.SetLocale(i18n.BaseLocale) })
}

func TestUpdateCmdFullActiveSkipsBaseInstall(t *testing.T) {
	pinPT(t)
	home := isolatedHome(t)
	ws := scaffoldWs(t)
	writeFullManifest(t, home, "opencode", "1.2.3")

	out, err := runCmd(t, "update", ws)
	if err != nil {
		t.Fatalf("update com FULL ativo deveria sair 0, veio err=%v\n%s", err, out)
	}
	if !strings.Contains(out, "perfil FULL ativo no engine opencode (kit 1.2.3)") {
		t.Errorf("mensagem do skip ausente:\n%s", out)
	}
	if !strings.Contains(out, "--base") || !strings.Contains(out, "golmet update --full --engine <id>") {
		t.Errorf("mensagem sem os caminhos de ação:\n%s", out)
	}
	if got := strings.Count(out, "use --base"); got != 1 {
		t.Errorf("hint de ação deveria aparecer UMA vez, veio %d:\n%s", got, out)
	}
	// zona intocada — nenhum SKILL.md instalado
	matches, _ := filepath.Glob(filepath.Join(ws, ".golmet", "skills", "*", "SKILL.md"))
	if len(matches) != 0 {
		t.Errorf("skip deveria deixar a zona intocada: %v", matches)
	}

	// --json: objeto estruturado do skip (não é um InstallReport)
	out2, err := runCmd(t, "update", ws, "--json")
	if err != nil {
		t.Fatalf("update --json: %v\n%s", err, out2)
	}
	var skip updateSkipReport
	if err := json.Unmarshal([]byte(out2), &skip); err != nil {
		t.Fatalf("json do skip ilegível: %v\n%s", err, out2)
	}
	if !skip.Skipped || skip.Reason == "" || len(skip.FullProfiles) != 1 ||
		skip.FullProfiles[0].Engine != "opencode" || skip.FullProfiles[0].KitVersion != "1.2.3" {
		t.Errorf("json do skip inesperado: %+v", skip)
	}
}

// FULL ausente → BASE instala como hoje (regressão) — e um manifest de
// conteúdo no WORKSPACE não prova FULL (a zona .golmet/ do workspace é do
// BASE: o scaffold já grava manifest com version lá).
func TestUpdateCmdWithoutFullInstallsAsToday(t *testing.T) {
	pinPT(t)
	_ = isolatedHome(t) // home isolado: a detecção nunca vê o config do operador
	ws := scaffoldWs(t)
	// o scaffold já cria .golmet/manifest.json com version — explicitamente
	// reforçado com um manifest de conteúdo no workspace: NÃO é FULL
	if err := os.WriteFile(filepath.Join(ws, ".golmet", "manifest.json"),
		[]byte(`{"version":"9.9.9","updated_at":"x","layers":{},"files":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := runCmd(t, "update", ws)
	if err != nil {
		t.Fatalf("update sem FULL: %v\n%s", err, out)
	}
	if !strings.Contains(out, "16 skill(es) instalada(s)") {
		t.Errorf("update sem FULL deveria instalar o subset BASE:\n%s", out)
	}
	if strings.Contains(out, "perfil FULL ativo") {
		t.Errorf("manifest do workspace não deveria provar FULL:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(ws, ".golmet", "skills", "gm-charter", "SKILL.md")); err != nil {
		t.Fatalf("gm-charter não instalada: %v", err)
	}

	// --check --json sem FULL: full_profiles AUSENTE (backward compat)
	out2, err := runCmd(t, "update", ws, "--check", "--json")
	if err != nil {
		t.Fatalf("update --check --json: %v\n%s", err, out2)
	}
	if strings.Contains(out2, "full_profiles") {
		t.Errorf("sem FULL o payload não deveria ter full_profiles:\n%s", out2)
	}
}

// FULL ativo + --base → instala mesmo assim (coexistência/herança em
// org-repo), com nota da override na saída.
func TestUpdateCmdBaseFlagOverridesFull(t *testing.T) {
	pinPT(t)
	home := isolatedHome(t)
	ws := scaffoldWs(t)
	writeFullManifest(t, home, "opencode", "1.2.3")

	out, err := runCmd(t, "update", ws, "--base")
	if err != nil {
		t.Fatalf("update --base com FULL ativo deveria instalar: %v\n%s", err, out)
	}
	if !strings.Contains(out, "16 skill(es) instalada(s)") {
		t.Errorf("--base deveria instalar o subset BASE:\n%s", out)
	}
	if !strings.Contains(out, "nota: --base") || !strings.Contains(out, "engine opencode") {
		t.Errorf("nota da override --base ausente:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(ws, ".golmet", "skills", "gm-charter", "SKILL.md")); err != nil {
		t.Fatalf("gm-charter não instalada: %v", err)
	}
}

// --check com FULL ativo → full_profiles populado (engine/versão/config
// root) e o report da zona permanece; no texto, linha "perfil FULL ativo:".
func TestUpdateCmdCheckReportsFullProfiles(t *testing.T) {
	pinPT(t)
	home := isolatedHome(t)
	ws := scaffoldWs(t)
	writeFullManifest(t, home, "claude-code", "2.0.0")

	out, err := runCmd(t, "update", ws, "--check", "--json")
	if err != nil {
		t.Fatalf("update --check --json: %v\n%s", err, out)
	}
	var rep struct {
		KitVersion   string `json:"kit_version"`
		NotInstalled bool   `json:"not_installed"`
		FullProfiles []struct {
			Engine     string `json:"engine"`
			KitVersion string `json:"kit_version"`
			ConfigRoot string `json:"config_root"`
		} `json:"full_profiles"`
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("json do check ilegível: %v\n%s", err, out)
	}
	if len(rep.FullProfiles) != 1 || rep.FullProfiles[0].Engine != "claude-code" ||
		rep.FullProfiles[0].KitVersion != "2.0.0" {
		t.Errorf("full_profiles inesperado: %+v", rep.FullProfiles)
	}
	if want := filepath.Join(home, ".claude"); rep.FullProfiles[0].ConfigRoot != want {
		t.Errorf("config_root = %q, want %q", rep.FullProfiles[0].ConfigRoot, want)
	}
	if !rep.NotInstalled {
		t.Errorf("o report da zona deveria permanecer como está: %+v", rep)
	}

	out2, err := runCmd(t, "update", ws, "--check")
	if err != nil {
		t.Fatalf("update --check: %v\n%s", err, out2)
	}
	if !strings.Contains(out2, "perfil FULL ativo: engine claude-code (kit 2.0.0)") {
		t.Errorf("linha do perfil FULL ausente do texto:\n%s", out2)
	}
	if !strings.Contains(out2, "zona .golmet/ sem skills instaladas") {
		t.Errorf("report da zona não deveria mudar:\n%s", out2)
	}
}

// --base + --full → erro de uso (mutuamente exclusivas; mensagem no
// stderr, exit 2).
func TestUpdateCmdBaseAndFullAreExclusive(t *testing.T) {
	pinPT(t)
	_ = isolatedHome(t)
	ws := scaffoldWs(t)
	out, err := runCmd(t, "update", ws, "--base", "--full", "--engine", "opencode")
	if err == nil {
		t.Fatal("--base --full deveria falhar")
	}
	if code, ok := ExitCodeOf(err); !ok || code != 2 {
		t.Errorf("--base --full deveria sair 2, veio %d (ok=%v)", code, ok)
	}
	if !strings.Contains(out, "mutuamente exclusivas") {
		t.Errorf("mensagem de uso ausente:\n%s", out)
	}
}

// --base + --check → erro de uso: --base não se aplica ao modo consulta
// (mesmo estilo das exclusões — mensagem no stderr, exit 2).
func TestUpdateCmdBaseAndCheckAreExclusive(t *testing.T) {
	pinPT(t)
	out, err := runCmd(t, "update", "--base", "--check")
	if err == nil {
		t.Fatal("--base --check deveria falhar")
	}
	if code, ok := ExitCodeOf(err); !ok || code != 2 {
		t.Errorf("--base --check deveria sair 2, veio %d (ok=%v)", code, ok)
	}
	if !strings.Contains(out, "--base não se aplica ao modo --check") {
		t.Errorf("mensagem de uso ausente:\n%s", out)
	}
}

// 2+ perfis FULL detectados → engines listados um por linha (com versão)
// e o hint de ação UMA única vez ao final (não repete por engine).
func TestUpdateCmdFullMultiEngineSingleHint(t *testing.T) {
	pinPT(t)
	home := isolatedHome(t)
	ws := scaffoldWs(t)
	writeFullManifest(t, home, "opencode", "1.0.0")
	writeFullManifest(t, home, "claude-code", "2.0.0")

	out, err := runCmd(t, "update", ws)
	if err != nil {
		t.Fatalf("update com 2 FULL ativos deveria sair 0, veio err=%v\n%s", err, out)
	}
	if !strings.Contains(out, "perfil FULL ativo no engine opencode (kit 1.0.0)") ||
		!strings.Contains(out, "perfil FULL ativo no engine claude-code (kit 2.0.0)") {
		t.Errorf("engines não listados um por linha:\n%s", out)
	}
	if got := strings.Count(out, "use --base"); got != 1 {
		t.Errorf("hint de ação deveria aparecer UMA vez, veio %d:\n%s", got, out)
	}
	if !strings.Contains(out, "golmet update --full --engine <id>") {
		t.Errorf("hint genérico com <id> ausente:\n%s", out)
	}
	// zona intocada
	matches, _ := filepath.Glob(filepath.Join(ws, ".golmet", "skills", "*", "SKILL.md"))
	if len(matches) != 0 {
		t.Errorf("skip deveria deixar a zona intocada: %v", matches)
	}
}
