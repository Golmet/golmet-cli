package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Container (M21): o índice é da gramática de workspace-produto — no
// container o comando deve ser no-op limpo (sem panic e sem a mensagem
// enganosa "índice já conforme", que saía antes do guarda: o scan nem
// escreve no container). Asserções ancoradas no catálogo EN (TestMain
// pina locale EN).
func TestIndexContainerNoOp(t *testing.T) {
	tmp := inTempDir(t)
	cfg := "methodology: 1\ncontainer: true\nproducts: [alfa]\n"
	if err := os.WriteFile(filepath.Join(tmp, "golmet.yaml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(tmp, "alfa"), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := runCmd(t, "index", tmp)
	if err != nil {
		t.Fatalf("container deveria ser no-op sem erro: %v — saída: %s", err, out)
	}
	if !strings.Contains(out, "container context") {
		t.Errorf("mensagem de container ausente na saída: %s", out)
	}
	// asserção negativa: a mensagem enganosa pré-fix ("índice já conforme",
	// que saía no caminho container) NÃO pode voltar
	if strings.Contains(out, "index already conforms") {
		t.Errorf("mensagem enganosa 'index already conforms' no container: %s", out)
	}
}
