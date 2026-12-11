package mcpserve

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Golmet/golmet-cli/internal/i18n"
)

// ---- gm_pack_publish (tool 14 — M32) ----

// makeStatePackFixture — o sandbox git real: um origin bare + o working
// copy do state pack clonado dele (com pack.yaml kind: state + um WIP de
// maturidade). Devolve o caminho do working copy e do origin.
func makeStatePackFixture(t *testing.T, id string) (workCopy, origin string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git indisponível — os testes de publish são skipped")
	}
	base := t.TempDir()
	origin = filepath.Join(base, "origin.git")
	runGit := func(dir string, args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit(base, "init", "--bare", "-b", "main", origin)

	workCopy = filepath.Join(base, id)
	runGit(base, "clone", origin, workCopy)
	if err := os.WriteFile(filepath.Join(workCopy, "pack.yaml"),
		[]byte("id: "+id+"\nversion: 1.0.0\nname: Test pack\nkind: state\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(workCopy, "accumulation", "nuances"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workCopy, "accumulation", "nuances", "meuapp.md"),
		[]byte("nuance: o scheduler tem drift de 2s\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(workCopy, "add", "-A")
	runGit(workCopy, "-c", "user.email=kit@golmet.dev", "-c", "user.name=golmet", "commit", "-m", "pack inicial")
	// WIP de maturidade — o que a retrospective teria gravado
	if err := os.WriteFile(filepath.Join(workCopy, "accumulation", "nuances", "rn001.md"),
		[]byte("nuance: a janela de 15 minutos veio do dono do produto\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// o origin do working copy (o clone já fixa, mas explícito para clareza)
	runGit(workCopy, "remote", "set-url", "origin", origin)
	return workCopy, origin
}

// Sem confirm: PREVIEW como payload estruturado isError:false (A2 — é
// estado, não erro): requires_confirm + subida proposta + message acionável.
func TestGmPackPublishPreviewWithoutConfirm(t *testing.T) {
	workCopy, _ := makeStatePackFixture(t, "techminds")
	cs := session(t, context.Background())
	res, out := callTool(t, cs, "gm_pack_publish", map[string]any{
		"pack": workCopy,
	})
	if res.IsError {
		t.Fatalf("preview é estado, não erro (isError=false esperado): %s", out)
	}
	var payload struct {
		Tool            string `json:"tool"`
		RequiresConfirm bool   `json:"requires_confirm"`
		Message         string `json:"message"`
		Preview         struct {
			Dir      string   `json:"working_copy"`
			Branch   string   `json:"branch"`
			Origin   string   `json:"origin"`
			Commit   string   `json:"commit"`
			Push     string   `json:"push"`
			WIPFiles []string `json:"wip_files"`
		} `json:"preview"`
	}
	if err := extractJSON(out, &payload); err != nil {
		t.Fatalf("payload do preview ilegível: %v — %s", err, out)
	}
	if payload.Tool != "gm_pack_publish" || !payload.RequiresConfirm {
		t.Errorf("requires_confirm ausente: %+v", payload)
	}
	if payload.Message != i18n.T("mcp.publish.confirm_message") {
		t.Errorf("message acionável ausente: %q", payload.Message)
	}
	if payload.Preview.Dir != workCopy || payload.Preview.Branch != "main" {
		t.Errorf("preview diverge: %+v", payload.Preview)
	}
	if payload.Preview.Commit != "publish: "+i18n.T("mcp.publish.default_message") || payload.Preview.Push != "origin main" {
		t.Errorf("commit/push alvo divergem: %+v", payload.Preview)
	}
	if len(payload.Preview.WIPFiles) != 1 || !strings.Contains(payload.Preview.WIPFiles[0], "rn001.md") {
		t.Errorf("WIP ausente do preview: %+v", payload.Preview.WIPFiles)
	}
}

// Confirm=true: o publish executa o MESMO core do CLI (commit do WIP + push
// origin) — o retorno completo e o origin bare recebendo o commit.
func TestGmPackPublishAppliesWithConfirm(t *testing.T) {
	workCopy, origin := makeStatePackFixture(t, "techminds")
	cs := session(t, context.Background())
	res, out := callTool(t, cs, "gm_pack_publish", map[string]any{
		"pack": workCopy, "confirm": true,
	})
	if res.IsError {
		t.Fatalf("confirm deveria aplicar: %s", out)
	}
	for _, want := range []string{
		`"tool":"gm_pack_publish"`,
		`"pack":"techminds"`,
		`"branch":"main"`,
		`"committed":true`,
		`"pushed":true`,
		`"message":"` + i18n.T("mcp.publish.default_message") + `"`,
		"rn001.md",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("retorno sem %q:\n%s", want, out)
		}
	}
	// o origin bare recebeu o commit (o push real aconteceu no sandbox)
	cmd := exec.Command("git", "-C", origin, "rev-parse", "main")
	if b, err := cmd.CombinedOutput(); err != nil || strings.TrimSpace(string(b)) == "" {
		t.Errorf("o origin não recebeu o commit: %v\n%s", err, b)
	}
}

// Sem WIP: o confirm publica o estado commitado (idempotente — committed
// ausente, pushed true).
func TestGmPackPublishCleanIsIdempotent(t *testing.T) {
	workCopy, _ := makeStatePackFixture(t, "techminds")
	cs := session(t, context.Background())
	if _, out := callTool(t, cs, "gm_pack_publish", map[string]any{
		"pack": workCopy, "confirm": true,
	}); out == "" {
		t.Fatal("sanity: primeiro publish vazio")
	}
	res, out := callTool(t, cs, "gm_pack_publish", map[string]any{
		"pack": workCopy, "confirm": true,
	})
	if res.IsError {
		t.Fatalf("publish idempotente deveria passar: %s", out)
	}
	if !strings.Contains(out, `"pushed":true`) || strings.Contains(out, `"committed":true`) {
		t.Errorf("segundo publish = sem WIP (committed ausente, pushed true):\n%s", out)
	}
}

// N state packs sem o param pack: erro listando os id's.
func TestGmPackPublishMultiplePacksListsIds(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, ".config", "opencode", "packs")
	os.MkdirAll(filepath.Join(root, "pack-a"), 0o755)
	os.MkdirAll(filepath.Join(root, "pack-b"), 0o755)
	for _, id := range []string{"pack-a", "pack-b"} {
		dir := filepath.Join(root, id)
		os.WriteFile(filepath.Join(dir, "pack.yaml"),
			[]byte("id: "+id+"\nversion: 1.0.0\nname: "+id+"\nkind: state\n"), 0o644)
		os.MkdirAll(filepath.Join(dir, ".git"), 0o755)
	}
	cs := session(t, context.Background())
	res, out := callTool(t, cs, "gm_pack_publish", map[string]any{"home": home})
	if !res.IsError {
		t.Fatalf("2 packs sem o param deveria listar os id's: %s", out)
	}
	if !strings.Contains(out, i18n.T("mcp.publish.multiple_state_packs", 2, "pack-a, pack-b")) {
		t.Errorf("erro sem a lista de id's:\n%s", out)
	}
}

// Pack inexistente: erro claro com os id's instalados.
func TestGmPackPublishUnknownPack(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, ".config", "opencode", "packs")
	os.MkdirAll(filepath.Join(root, "techminds", ".git"), 0o755)
	os.WriteFile(filepath.Join(root, "techminds", "pack.yaml"),
		[]byte("id: techminds\nversion: 1.0.0\nname: Techminds\nkind: state\n"), 0o644)
	cs := session(t, context.Background())
	res, out := callTool(t, cs, "gm_pack_publish", map[string]any{
		"home": home, "pack": "inexistente",
	})
	if !res.IsError || !strings.Contains(out, i18n.T("mcp.publish.pack_not_found", "inexistente", "techminds")) ||
		!strings.Contains(out, "techminds") {
		t.Fatalf("erro de pack inexistente inesperado: %s", out)
	}
}
