// Package scaffold implementa o `golmet init` (METHODOLOGY §2/§3): esqueleto
// do workspace de produto (golmet.yaml, charter, entidades, zonas) ou
// container de organização (--org), com idempotência — arquivo existente
// não-vazio NUNCA é sobrescrito (avisa e pula). O kit é o único escritor
// do índice; o init cria o baseline vazio (primeira execução sem história
// — H6/H8 não disparam).
package scaffold

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/Golmet/golmet-cli/internal/core/container"
	"github.com/Golmet/golmet-cli/internal/core/frontmatter"
	"github.com/Golmet/golmet-cli/internal/core/indexstate"
	"github.com/Golmet/golmet-cli/internal/core/methodology"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// Options controla o init. Org e Into são exclusivos. CharterStatus é o
// status gravado no charter scaffoldado (default draft; confirmed é
// usado pelo `golmet adopt --apply --charter-status confirmed`).
type Options struct {
	Org           bool   // cria container de organização (container: true)
	Into          string // cria o produto dentro de um container existente
	CharterStatus string // draft (default) | confirmed (§7.1)
}

// userHomeDir injetável (testes) — a guarda do home não pode exigir o
// home real da máquina de teste.
var userHomeDir = os.UserHomeDir

// FileResult registra o destino de um arquivo do scaffold.
type FileResult struct {
	Path    string // relativo à raiz criada, separador '/'
	Created bool
	Skipped bool   // existia não-vazio — preservado (IMP-080)
	Note    string // motivo do skip (erro de escrita), exibido no CLI
}

// Report resume a execução do init.
type Report struct {
	Root              string // raiz absoluta do workspace/container
	Name              string
	Files             []FileResult
	Created, Skipped  int
	ContainerUpdated  bool   // products: do container ganhou o produto (--into)
	ContainerProducts string // lista products após a atualização (exibição)
	VersioningModel   string // o modelo do container (--into — M29: org-repo | produtos-repo)
	ProductZoneSaved  bool   // M29: org-repo → o produto nasce SEM .golmet/ própria (a zona do kit é a da ORG)
}

// Run executa o scaffold. baseDir é onde criar (cwd normalmente); name
// vazio usa o próprio baseDir como workspace (nome = base do caminho).
func Run(baseDir, name string, opt Options) (*Report, error) {
	if opt.Org && opt.Into != "" {
		return nil, errors.New(i18n.T("scaffold.flags_exclusive"))
	}
	base, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", i18n.T("scaffold.invalid_path"), err)
	}
	root := base
	var versioningModel string // M29 — o modelo do container (--into)
	var productZoneSaved bool  // M29 — org-repo → produto sem .golmet/ própria
	if opt.Into != "" {
		if name == "" {
			return nil, errors.New(i18n.T("scaffold.into_needs_name"))
		}
		containerDir, cerr := filepath.Abs(opt.Into)
		if cerr != nil {
			return nil, fmt.Errorf("%s: %w", i18n.T("scaffold.invalid_container"), cerr)
		}
		if st, serr := os.Stat(containerDir); serr != nil || !st.IsDir() {
			return nil, errors.New(i18n.T("scaffold.container_not_found", containerDir))
		}
		if err := requireContainer(containerDir); err != nil {
			return nil, err
		}
		// M29 — o modelo de versionamento do container manda: org-repo →
		// o produto nasce SEM .golmet/ própria (a zona do kit é a da ORG)
		// e SEM .gitignore próprio (o da raiz da org vale); produtos-repo
		// (o default retroativo) → como hoje.
		cfields, _, cerr := container.Config(containerDir)
		if cerr != nil {
			return nil, cerr
		}
		versioningModel = container.VersioningOf(cfields)
		productZoneSaved = versioningModel == container.VersioningOrgRepo
		root = filepath.Join(containerDir, name)
	} else if name != "" {
		root = filepath.Join(base, name)
	}
	if st, serr := os.Stat(root); serr == nil && !st.IsDir() {
		return nil, errors.New(i18n.T("scaffold.not_a_dir", root))
	}
	// M22 — guarda do caso real: o init NUNCA cria na RAIZ do HOME do
	// operador (o ~/.golmet/ é a instalação global do kit — tools, packs;
	// um workspace na raiz do home mistura estado do kit com o workspace e
	// quase apagou o codegraph). Subpastas do home são legítimas.
	if home, herr := userHomeDir(); herr == nil && sameDirPath(root, home) {
		return nil, errors.New(i18n.T("scaffold.home_guard", root))
	}
	wsName := filepath.Base(root)

	rep := &Report{Root: root, Name: wsName, VersioningModel: versioningModel, ProductZoneSaved: productZoneSaved}
	write := func(rel, content string) {
		fr := FileResult{Path: filepath.ToSlash(rel)}
		fail := func(note string) {
			fr.Skipped = true
			fr.Note = note
			rep.Files = append(rep.Files, fr)
			rep.Skipped++
		}
		target := filepath.Join(root, filepath.FromSlash(rel))
		if data, err := os.ReadFile(target); err == nil && len(data) > 0 {
			fr.Skipped = true // existente não-vazio — nunca sobrescreve (IMP-080)
			rep.Files = append(rep.Files, fr)
			rep.Skipped++
			return
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			fail(i18n.T("scaffold.mkdir_failed", err.Error()))
			return
		}
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			fail(i18n.T("scaffold.write_failed", err.Error()))
			return
		}
		fr.Created = true
		rep.Files = append(rep.Files, fr)
		rep.Created++
	}
	mkdir := func(rel string) {
		_ = os.MkdirAll(filepath.Join(root, filepath.FromSlash(rel)), 0o755)
	}

	if opt.Org {
		// M29 — o default do init --org é org-repo (a ORG é o repo — o
		// caso de org com repo próprio); o .gitignore da organização nasce com o
		// init (a zona de trabalho gitignored + SO/editor; a exceção da
		// zona de kit entra quando o update essencial roda na raiz)
		write("golmet.yaml", "methodology: 1\ncontainer: true\nversioning: org-repo\nproducts: []\n")
		write("CONSTITUTION.md", "# Constituição — "+wsName+"\n\nPrincípios da organização (edite este stub).\n")
		write("INDEX.md", "# Índice — "+wsName+"\n\nProjetos e documentos do container (edite este stub).\n")
		write(".gitignore", container.OrgGitignore())
		return rep, nil
	}

	charterStatus := opt.CharterStatus
	if charterStatus == "" {
		charterStatus = "draft"
	}
	write("golmet.yaml", "methodology: 1\n")
	write("PROJECT_CHARTER.md", charterTemplate(wsName, charterStatus))
	write("REQUIREMENTS.md", "# Requisitos — "+wsName+"\n")
	write("CHANGE_REQUESTS.md", "# Change Requests — "+wsName+"\n")
	write("DECISIONS.md", "# Decisões — "+wsName+"\n")
	write("reverse/CANDIDATES.md", "# Candidates — "+wsName+"\n")
	write("specs/README.md", "# specs — downstream técnico (DATA_MODEL, API_CONTRACTS, UI_SPEC…)\n")
	mkdir("analysis")
	mkdir("delivery")
	if !rep.ProductZoneSaved {
		// M29 — org-repo: SEM .golmet/ própria (a zona do kit é a da ORG —
		// o versionamento da org já cobre; o produto continua com o
		// golmet.index.json — o índice é do workspace, não da zona)
		mkdir(".golmet/skills")
		write(".golmet/manifest.json", manifestTemplate())
	}

	// baseline do índice (§8) — workspace vazio, sem história; charter
	// status alinhado ao template para o primeiro validate não reescrever
	// o baseline (mesmo estado semântico).
	baseline := indexstate.Build(wsName, indexstate.Snapshot{
		CharterFound:  true,
		CharterStatus: charterStatus,
	})
	if data, err := baseline.Marshal(); err == nil {
		write("golmet.index.json", string(data))
	}

	if opt.Into != "" {
		containerDir := filepath.Dir(root)
		products, err := addToContainer(containerDir, wsName)
		if err != nil {
			return rep, err
		}
		rep.ContainerUpdated = true
		rep.ContainerProducts = strings.Join(products, ", ")
	}
	return rep, nil
}

// charterTemplate — §7.1: front matter com o status informado (draft |
// confirmed) + §1 com tabela de repos vazia.
func charterTemplate(name, status string) string {
	return "---\nstatus: " + status + "\n---\n" +
		"# Charter — " + name + "\n\n" +
		"## 1. Repos\n\n" +
		"| Repo | Branch | HEAD |\n" +
		"|---|---|---|\n"
}

func manifestTemplate() string {
	return "{\n  \"version\": \"" + indexstate.KitVersion + "\",\n  \"skills\": []\n}\n"
}

// requireContainer valida que dir é um container (golmet.yaml parseável,
// format suportado, container: true).
func requireContainer(dir string) error {
	cfgPath := filepath.Join(dir, "golmet.yaml")
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return errors.New(i18n.T("scaffold.container_no_yaml", dir))
	}
	fields, perr := frontmatter.ParseBlock(string(data))
	if perr != nil {
		return errors.New(i18n.T("scaffold.container_yaml_unreadable", cfgPath, perr))
	}
	switch mr := methodology.Read(fields); mr.State {
	case methodology.Missing:
		return errors.New(i18n.T("scaffold.container_no_format"))
	case methodology.Unsupported:
		return errors.New(i18n.T("scaffold.format_unsupported", mr.Version))
	}
	if cv := fields["container"]; cv.Str != "true" {
		return errors.New(i18n.T("scaffold.not_container", dir))
	}
	return nil
}

// sameDirPath compara dois caminhos com tolerância do SO (Windows é case-
// insensitive; o root resolvido e o home do operador podem diferir em
// case/barras).
func sameDirPath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// addToContainer acrescenta o produto à lista products: do container com
// cirurgia de linha (preserva o restante do arquivo — o único ponto onde
// o init edita arquivo existente).
var productsLineRe = regexp.MustCompile(`(?m)^products:.*$`)

func addToContainer(dir, name string) ([]string, error) {
	cfgPath := filepath.Join(dir, "golmet.yaml")
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil, errors.New(i18n.T("scaffold.container_no_yaml", dir))
	}
	fields, perr := frontmatter.ParseBlock(string(data))
	if perr != nil {
		return nil, errors.New(i18n.T("scaffold.container_yaml_unreadable_short", perr))
	}
	products := fields["products"].Arr
	for _, p := range products {
		if p == name {
			return products, nil // já registrado — idempotente
		}
	}
	products = append(products, name)
	line := "products: [" + strings.Join(products, ", ") + "]"
	content := string(data)
	if productsLineRe.MatchString(content) {
		content = productsLineRe.ReplaceAllString(content, line)
	} else {
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += line + "\n"
	}
	if err := os.WriteFile(cfgPath, []byte(content), 0o644); err != nil {
		return nil, fmt.Errorf("%s: %w", i18n.T("scaffold.products_update_failed"), err)
	}
	return products, nil
}
