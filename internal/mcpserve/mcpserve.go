// Package mcpserve implementa o `golmet mcp` — servidor MCP (stdio) que
// expõe o core do kit como tools para engines (DR-018). name golmet,
// versão do kit. Cada tool responde JSON estruturado; falhas de workspace
// viram tool-error; degradações (ex.: kit.jev offline) são payload
// declarado — nunca silenciosas.
package mcpserve

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/Golmet/golmet-cli/internal/core"
	"github.com/Golmet/golmet-cli/internal/core/clarity"
	"github.com/Golmet/golmet-cli/internal/core/doctor"
	"github.com/Golmet/golmet-cli/internal/core/eval"
	"github.com/Golmet/golmet-cli/internal/core/graph"
	"github.com/Golmet/golmet-cli/internal/core/indexstate"
	coreinstall "github.com/Golmet/golmet-cli/internal/core/install"
	"github.com/Golmet/golmet-cli/internal/core/jev"
	"github.com/Golmet/golmet-cli/internal/core/lint"
	"github.com/Golmet/golmet-cli/internal/core/next"
	"github.com/Golmet/golmet-cli/internal/core/pack"
	"github.com/Golmet/golmet-cli/internal/core/scan"
	"github.com/Golmet/golmet-cli/internal/core/source"
	"github.com/Golmet/golmet-cli/internal/core/status"
	"github.com/Golmet/golmet-cli/internal/core/upgrade"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ServerName identifica o servidor MCP.
const ServerName = "golmet"

// Caps de payload (P-06/T1 mcp-development — resposta com economia de
// contexto): listas potencialmente grandes vêm truncadas com os TOTAIS
// preservados nos campos *_total e a flag truncated declarada — nunca
// dump sem limite.
const (
	maxLintFindings   = 200
	maxValidateErrors = 100
	maxValidateWarns  = 100

	// gm_score_ambiguity: cap do input text contado em RUNES (não
	// bytes — PT acentuado tem runes multibyte); texto maior que isso
	// é documento, não requisito — tool-error acionável pedindo
	// dividir em requisitos menores.
	maxScoreTextRunes = 20_000
)

// boolPtr — as ToolAnnotations do SDK usam *bool para os hints cujo default
// da spec não é false (destructiveHint/openWorldHint); nil = campo omitido
// no JSON = default da spec. Honestidade: só explicitamos o que difere do
// default ou que precisa ficar explícito ao client.
func boolPtr(b bool) *bool { return &b }

// toolError — erro de execução da tool como CallToolResult.IsError com
// Content de texto acionável (P-05/T1 mcp-development): o model lê o texto
// e se auto-corrige na próxima tentativa; nunca erro de protocolo
// (JSON-RPC), que o model recupera pior. Retorno com out zero e error nil.
// O mecanismo fica EXPLÍCITO no contrato — independe do wrap que a versão
// do SDK faz de errors regulares.
func toolError(format string, args ...any) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf(format, args...)}},
	}
}

// NewServer monta o servidor com as tools registradas (exportado para
// os testes via transporte in-memory). Toda tool declara annotations
// honestas (A1/P-08/T1): hints de comportamento para o client — nunca
// garantia; autorização não se baseia nelas.
func NewServer() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    ServerName,
		Version: indexstate.KitVersion,
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_validate",
		Description: "Valida o workspace contra o FORMAT v1 (H1–H10/S1–S5) — JSON com ok, erros/avisos §11 e counts do inventário",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmValidate)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_doctor",
		Description: "Checklist de saúde do workspace e ambiente (S2/S3/S5, zona do kit, kit.jev/kit.graph) + estado do engine-config (customizações/não-reconstrutíveis/pessoal-por-design — param engine, default opencode) — sem smoke de rede",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmDoctor)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_next",
		Description: "Recomendação determinística da próxima ação sobre o workspace (prioridades p1..p9)",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmNext)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_jev_classify",
		Description: "Classificação calibrada via runtime Typesafe/Jev (kit.jev); sem key, devolve degradação estruturada offline",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(true)}, // rede: API Typesafe
	}, gmJevClassify)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_status",
		Description: "Dashboard do workspace: RNs, PENDs, CRs, features, specs e seu estado (read-only)",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmStatus)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_index",
		Description: "Recompõe o golmet.index.json a partir da prosa (D2: escritor único é o kit)",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(false), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmIndex)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_eval",
		Description: "Roda fixture(s) de eval e grava o relatório markdown em ~/.golmet/eval-reports — devolve checks + report_path. O relatório humano fica listável via gm_eval_reports (USE ESTA em vez de procurar EVAL_REPORT no filesystem)",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(false), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmEval)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_eval_reports",
		Description: "Resultado/relatório dos evals mais recentes do kit (o mais recente primeiro) — USE ESTA TOOL quando pedirem 'resultado do eval' ANTES de explorar o filesystem; devolve skill, fixture, data e o file do relatório humano (leia com file tools)",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmEvalReports)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_update",
		Description: "Atualiza o workflow FULL embarcado no engine; exige confirm=true e suporta dry_run",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(true), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_pack_update",
		Description: "Adiciona ou atualiza um pack no engine (arquétipos overlay e state — state preserva acumulação local com commit automático + rebase); exige confirm=true e suporta dry_run",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(true), IdempotentHint: false, OpenWorldHint: boolPtr(true)}, // fonte Git = mundo aberto
	}, gmPackUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_pack_list",
		Description: "Lista packs já sincronizados (overlay no cache; state packs aparecem com kind e caminho do working copy) sem escrever",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmPackList)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_pack_publish",
		Description: "Sobe a maturidade acumulada de um state pack para o repo da organização: commit do WIP no working copy + push origin <branch> (manual por design — o operador decide). Sem confirm=true devolve o PREVIEW da subida proposta (working copy, WIP, commit, push alvo) e nada aplica; exige confirm=true e suporta message",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(true), IdempotentHint: false, OpenWorldHint: boolPtr(true)}, // push origin
	}, gmPackPublish)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_upgrade",
		Description: "Self-update do binário golmet a partir da última release do GitHub — check=true read-only ({current, latest, has_update}); aplicar exige confirm=true (SHA-256 obrigatório do checksums.txt; rollback manual via <bin>.old)",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(true), IdempotentHint: false, OpenWorldHint: boolPtr(true)}, // download da release
	}, gmUpgrade)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_lint",
		Description: "Varredura estrutural determinística (L1 refs mortas, L3 órfãos, L4 manifest stale, L5 nomes fora do padrão, L6 componentes fantasmas, L7 estrutura canônica, L8 conformidade estrutural definitivo↔template, L9 schema do registry de stack-templates, L10 estado interno dos state packs, L11 diagramas Mermaid, L12 encoding e texto quebrado, L13 âncoras de idioma, L14 front matter YAML parseável) sobre o kit/config/packs — read-only, sem confirm; findings com severidade + remediação PT-BR",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmLint)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_graph",
		Description: "Grafo visual do ecossistema Golmet (ADR-019) — motor determinístico T1-T5: estrutura do workflow (T5), pack (T1+T2+T3), docs (T4) ou os 3 (default all; combinável com '+', ex. workflow+pack). Escreve graph.json + HTML self-contained + resumo MD no destino e devolve resumo (contagens por tipo, T1 stale, avisos, podado) + paths. Strict só no registry; read-only nas fontes; sem confirm",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(false), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmGraph)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_score_ambiguity",
		Description: "Ambiguity score + deterministic analysis for a gm-clarify requirement item (v2). Inputs (at least one): text — max 20000 runes, deterministic detectors (versioned PT-BR/EN weak-phrase lexicon with metric-anchor exception, EARS structural flags, singularity, verifiability anchor heuristic) + suggest_markings; markings — 1..10 replicated judges (majority per criterion, tie = fail-closed with divergent_criteria); legacy c1..c5 booleans = 1 judge, v1-compatible. With markings: v1 score block (rubric v1: weights 30/25/20/15/10, threshold 70 → rn_candidate | pend_followup) + judge aggregation. Optional compact=true is a DRY mode: returns only score/classification/action/divergent info (omits the criteria echo, hit/miss lists, missing_points, the deterministic/analysis blocks and suggest_markings) — token economy; full analysis lives in the default mode. Pure functions, no workspace, no confirm",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmScoreAmbiguity)

	return server
}

// Run serve o protocolo via stdio — processo long-running; nil no
// fechamento limpo.
func Run(ctx context.Context) error {
	return NewServer().Run(ctx, &mcp.StdioTransport{})
}

// ---- params ----

type wsParams struct {
	Workspace string `json:"workspace" jsonschema:"caminho do workspace (default: .)"`
}

// doctorParams — gm_doctor. Engine (default opencode) resolve a raiz do
// config do engine para o check de estado (cache reconstrutível vs dado do
// usuário + designações pessoal-por-design); home é injetável p/ testes
// (default UserHomeDir).
type doctorParams struct {
	Workspace string `json:"workspace" jsonschema:"caminho do workspace (default: .)"`
	Engine    string `json:"engine,omitempty" jsonschema:"engine para o check de engine-config: opencode | claude-code | cursor | gemini-cli | codex | copilot-cli (default: opencode; vscode-copilot é workspace-scoped — check não se aplica)"`
	Home      string `json:"home,omitempty" jsonschema:"home do usuário (default: UserHomeDir)"`
}

type classifyParams struct {
	Text      string `json:"text" jsonschema:"texto a classificar"`
	Questions string `json:"questions" jsonschema:"critérios TypeSafe (JSON string, formato questions do System One)"`
}

type updateParams struct {
	Home      string `json:"home,omitempty" jsonschema:"home do usuário (default: UserHomeDir)"`
	Workspace string `json:"workspace,omitempty" jsonschema:"workspace do kit (contexto da materialização em zona interna; default: .)"`
	Engine    string `json:"engine" jsonschema:"engine: opencode | claude-code (engines sem skills nativas recebem o FULL na zona .golmet/ do workspace)"`
	Force     bool   `json:"force,omitempty"`
	DryRun    bool   `json:"dry_run,omitempty"`
	Confirm   bool   `json:"confirm" jsonschema:"deve ser true para autorizar a operação"`
}

type packUpdateParams struct {
	Home    string `json:"home,omitempty" jsonschema:"home do usuário (default: UserHomeDir)"`
	Engine  string `json:"engine" jsonschema:"engine obrigatório: opencode | claude-code"`
	Source  string `json:"source" jsonschema:"fonte Git ou diretório local do pack"`
	Force   bool   `json:"force,omitempty"`
	DryRun  bool   `json:"dry_run,omitempty"`
	Confirm bool   `json:"confirm" jsonschema:"deve ser true para autorizar a operação"`
}

type packPublishParams struct {
	Message string `json:"message,omitempty" jsonschema:"mensagem do commit (default: maturidade via gm_pack_publish — o commit fica publish: <message>)"`
	Confirm bool   `json:"confirm,omitempty" jsonschema:"deve ser true para aplicar a subida; sem confirm, devolve o PREVIEW da subida proposta"`
	Pack    string `json:"pack,omitempty" jsonschema:"id do state pack ou caminho do working copy; opcional quando a máquina tem um único state pack"`
	Home    string `json:"home,omitempty" jsonschema:"home do usuário (default: UserHomeDir)"`
}

type packListParams struct {
	Home string `json:"home,omitempty" jsonschema:"home do usuário (default: UserHomeDir)"`
}

// upgradeParams — gm_upgrade. check=true read-only ({current, latest,
// has_update}); aplicar exige confirm=true (padrão gm_update — sem
// confirm e sem check é erro). Home é reservado: o upgrade opera sobre o
// binário corrente do processo (os.Executable), não sobre a home.
type upgradeParams struct {
	Confirm bool   `json:"confirm,omitempty" jsonschema:"deve ser true para autorizar a substituição do binário"`
	Check   bool   `json:"check,omitempty" jsonschema:"read-only: reporta versão local vs latest sem baixar nada"`
	Home    string `json:"home,omitempty" jsonschema:"reservado — o upgrade opera sobre o binário corrente do processo"`
}

// lintParams — gm_lint. Read-only (sem confirm — lint não muta); padrões
// iguais aos do CLI: workspace "." e engine opencode; home injetável.
type lintParams struct {
	Workspace string `json:"workspace,omitempty" jsonschema:"dir alvo da varredura (default: .; kit repo para os checks L1/L5/L6/L7 de kit)"`
	Engine    string `json:"engine,omitempty" jsonschema:"engine para resolver o config root (default: opencode)"`
	Home      string `json:"home,omitempty" jsonschema:"home do usuário (default: UserHomeDir)"`
}

// ---- handlers ----

type validateOut struct {
	OK            bool               `json:"ok"`
	Context       string             `json:"context,omitempty"` // "container" | "workspace-produto" (§9 — M21)
	Errors        []core.GolmetError `json:"errors"`
	Warnings      []core.GolmetError `json:"warnings"`
	ErrorsTotal   int                `json:"errors_total"`   // total real (a lista vem capped)
	WarningsTotal int                `json:"warnings_total"` // total real (a lista vem capped)
	Truncated     bool               `json:"truncated"`      // true = lista(s) truncada(s) no cap
	Counts        map[string]int     `json:"counts"`
}

func gmValidate(ctx context.Context, req *mcp.CallToolRequest, in wsParams) (*mcp.CallToolResult, validateOut, error) {
	ws := defaultWS(in.Workspace)
	res, err := scan.Run(ws, scan.Options{})
	if err != nil {
		return nil, validateOut{}, err
	}
	// A3 (P-06/T1): caps de payload — a lista vem truncada, o total real
	// fica preservado e a flag truncated declara o corte.
	errorsTotal := len(res.Errors)
	warningsTotal := len(res.Warnings)
	truncated := errorsTotal > maxValidateErrors || warningsTotal > maxValidateWarns
	errors := res.Errors
	warnings := res.Warnings
	if len(errors) > maxValidateErrors {
		errors = errors[:maxValidateErrors]
	}
	if len(warnings) > maxValidateWarns {
		warnings = warnings[:maxValidateWarns]
	}
	out := validateOut{
		OK:            errorsTotal == 0,
		Context:       res.Context,
		Errors:        errors,
		Warnings:      warnings,
		ErrorsTotal:   errorsTotal,
		WarningsTotal: warningsTotal,
		Truncated:     truncated,
		Counts:        res.Counts,
	}
	if out.Errors == nil {
		out.Errors = []core.GolmetError{}
	}
	if out.Warnings == nil {
		out.Warnings = []core.GolmetError{}
	}
	return nil, out, nil
}

func gmDoctor(ctx context.Context, req *mcp.CallToolRequest, in doctorParams) (*mcp.CallToolResult, any, error) {
	ws := defaultWS(in.Workspace)
	opt := doctor.Options{}
	engine := in.Engine
	if engine == "" {
		engine = "opencode"
	}
	if home, herr := mcpHome(in.Home); herr == nil {
		if root, applies := coreinstall.EngineConfigRootFor(home, engine); applies {
			opt.EngineConfigRoot = root
		}
	} // home indisponível → check não roda (payload sem a seção engine_config)
	rep, err := doctor.Run(ws, opt)
	if err != nil {
		// workspace inválido: o checklist já coletado volta como payload
		if rep != nil {
			return nil, rep, nil
		}
		return nil, nil, err
	}
	return nil, rep, nil
}

func gmNext(ctx context.Context, req *mcp.CallToolRequest, in wsParams) (*mcp.CallToolResult, any, error) {
	ws := defaultWS(in.Workspace)
	rep, err := next.Run(ws)
	if err != nil {
		return nil, nil, err
	}
	return nil, rep, nil
}

type classifyOut struct {
	Offline bool   `json:"offline"`
	Reason  string `json:"reason,omitempty"`
	Status  int    `json:"status,omitempty"`
	Result  any    `json:"result,omitempty"` // resposta decodificada do runtime Jev
}

func gmJevClassify(ctx context.Context, req *mcp.CallToolRequest, in classifyParams) (*mcp.CallToolResult, classifyOut, error) {
	resp := jev.Classify(ctx, in.Text, in.Questions)
	out := classifyOut{
		Offline: resp.Offline,
		Reason:  resp.Reason,
		Status:  resp.Status,
	}
	if len(resp.Raw) > 0 {
		if err := json.Unmarshal(resp.Raw, &out.Result); err != nil {
			out.Result = string(resp.Raw) // resposta não-JSON: declarada como string
		}
	}
	return nil, out, nil
}

func defaultWS(ws string) string {
	if ws == "" {
		return "."
	}
	return ws
}

// ---- gm_status ----

type statusParams struct {
	Workspace string `json:"workspace" jsonschema:"caminho do workspace (default: .)"`
}

func gmStatus(ctx context.Context, req *mcp.CallToolRequest, in statusParams) (*mcp.CallToolResult, any, error) {
	ws := defaultWS(in.Workspace)
	rep, err := status.Run(ws, status.Options{})
	if err != nil {
		if rep != nil {
			return nil, rep, nil
		}
		return nil, nil, err
	}
	return nil, rep, nil
}

// ---- gm_index ----

type indexParams struct {
	Workspace string `json:"workspace" jsonschema:"caminho do workspace (default: .)"`
}

func gmIndex(ctx context.Context, req *mcp.CallToolRequest, in indexParams) (*mcp.CallToolResult, any, error) {
	ws := defaultWS(in.Workspace)
	res, err := scan.Run(ws, scan.Options{WriteIndex: true, ForceIndex: true})
	if err != nil {
		return nil, nil, err
	}
	// Container (M21): o scan não escreve no container e o payload de
	// sucesso {index_written:false} sem contexto enganava o agente
	// consumidor (silencioso — sem panic, por isso ficou de fora da
	// leva inicial) — mesmo erro acionável que o CLI devolve.
	if res.Context == scan.ContextContainer {
		return nil, nil, fmt.Errorf("contexto container em %s — 'gm_index' não se aplica ao container (o índice é da gramática de workspace-produto); rode em um workspace de produto", res.Workspace)
	}
	return nil, map[string]any{
		"index_written": res.IndexWritten,
		"counts":        res.Counts,
		"errors":        len(res.Errors),
	}, nil
}

// ---- gm_eval / gm_eval_reports ----

type evalParams struct {
	Home       string `json:"home,omitempty" jsonschema:"home do usuário (default: UserHomeDir)"`
	FixtureDir string `json:"fixture_dir" jsonschema:"caminho da fixture (criteria.yaml + input/)"`
	Workspace  string `json:"workspace" jsonschema:"caminho do workspace com os artefatos produzidos"`
}

type evalOut struct {
	Pass       int                `json:"pass"`
	Fail       int                `json:"fail"`
	Warn       int                `json:"warn"`
	Skip       int                `json:"skip"`
	Checks     []eval.CheckResult `json:"checks"`
	ReportPath string             `json:"report_path,omitempty"` // relatório gravado em ~/.golmet/eval-reports
}

func gmEval(ctx context.Context, req *mcp.CallToolRequest, in evalParams) (*mcp.CallToolResult, evalOut, error) {
	res, err := eval.RunFixture(in.FixtureDir, in.Workspace)
	if err != nil {
		return nil, evalOut{}, err
	}
	home, herr := mcpHome(in.Home)
	if herr != nil {
		return nil, evalOut{}, herr
	}
	skill, fixture := eval.SkillFixture(in.FixtureDir)
	reportPath, werr := eval.WriteReport(skill, fixture, in.Workspace, res, eval.ReportDirDefault(home))
	if werr != nil {
		return nil, evalOut{}, werr
	}
	out := evalOut{
		Pass:   res.Passed,
		Fail:   res.Failed,
		Warn:   res.Warned,
		Skip:   res.Skipped,
		Checks: res.Checks,
		// o runtime nunca gerencia a pasta: recebe o path e lê o arquivo
		// quando quiser o relatório humano
		ReportPath: reportPath,
	}
	return nil, out, nil
}

type evalReportsParams struct {
	Home string `json:"home,omitempty" jsonschema:"home do usuário (default: UserHomeDir)"`
}

type evalReportsOut struct {
	Tool    string             `json:"tool"`
	Reports []eval.ReportEntry `json:"reports"`
}

func gmEvalReports(ctx context.Context, req *mcp.CallToolRequest, in evalReportsParams) (*mcp.CallToolResult, evalReportsOut, error) {
	home, err := mcpHome(in.Home)
	if err != nil {
		return nil, evalReportsOut{}, err
	}
	reports, err := eval.ListReports(eval.ReportDirDefault(home))
	if err != nil {
		return nil, evalReportsOut{}, err
	}
	return nil, evalReportsOut{Tool: "gm_eval_reports", Reports: reports}, nil
}

type mutationOut struct {
	Tool         string     `json:"tool"`
	DryRun       bool       `json:"dry_run"`
	Confirmed    bool       `json:"confirmed"`
	Engine       string     `json:"engine"`
	Origin       string     `json:"origin"`
	Zone         string     `json:"zone,omitempty"` // destino do FULL: engine-config | workspace-zone
	Source       string     `json:"source,omitempty"`
	SHA          string     `json:"sha,omitempty"`
	Pack         *pack.Spec `json:"pack,omitempty"`
	Written      []string   `json:"written"`
	Preserved    []string   `json:"preserved"`
	Conflicts    []string   `json:"conflicts"`
	CacheCloned  bool       `json:"cache_cloned,omitempty"`
	CacheUpdated bool       `json:"cache_updated,omitempty"`
	CacheWarning string     `json:"cache_warning,omitempty"`
}

type packListOut struct {
	Tool  string         `json:"tool"`
	Home  string         `json:"home"`
	Packs []pack.Summary `json:"packs"`
}

func gmUpdate(ctx context.Context, req *mcp.CallToolRequest, in updateParams) (*mcp.CallToolResult, mutationOut, error) {
	if !in.Confirm {
		// A2: erro de validação é tool-error (isError) — não erro de protocolo
		return toolError("gm_update exige confirm=true; nenhuma alteração foi aplicada"), mutationOut{}, nil
	}
	home, err := mcpHome(in.Home)
	if err != nil {
		return nil, mutationOut{}, err
	}
	if in.Engine == "" {
		return toolError("gm_update exige engine (o perfil completo exige skills nativas — compatíveis: opencode, claude-code)"), mutationOut{}, nil
	}
	// fail-closed: o perfil completo exige engine com skills nativas — o
	// tool não degrada silenciosamente para a zona do workspace
	if !coreinstall.EngineSupportsCompleto(in.Engine, home) {
		return toolError("o perfil completo exige engine com skills nativas — compatíveis: %s; para %s, use o perfil essencial",
			strings.Join(coreinstall.CompatibleEngineIDs(home), ", "), in.Engine), mutationOut{}, nil
	}
	out := mutationOut{
		Tool: "gm_update", DryRun: in.DryRun, Confirmed: in.Confirm,
		Engine: in.Engine, Origin: "embedded", Written: []string{}, Preserved: []string{}, Conflicts: []string{},
	}
	rep, place, err := coreinstall.MaterializeFullWithOptions(home, in.Engine, defaultWS(in.Workspace), in.Force, in.DryRun)
	if err != nil {
		return nil, mutationOut{}, err
	}
	out.Written, out.Preserved, out.Conflicts = nonNilList(rep.Written), nonNilList(rep.Preserved), nonNilList(rep.Conflicts)
	if place != nil {
		out.Zone = place.Zone
	}
	return nil, out, nil
}

func gmPackUpdate(ctx context.Context, req *mcp.CallToolRequest, in packUpdateParams) (*mcp.CallToolResult, mutationOut, error) {
	if !in.Confirm {
		// A2: gates de validação como tool-error (isError) — texto acionável
		return toolError("gm_pack_update exige confirm=true; nenhuma alteração foi aplicada"), mutationOut{}, nil
	}
	if in.Source == "" {
		return toolError("gm_pack_update exige source"), mutationOut{}, nil
	}
	home, err := mcpHome(in.Home)
	if err != nil {
		return nil, mutationOut{}, err
	}
	if in.Engine == "" {
		return toolError("gm_pack_update exige engine (opencode ou claude-code)"), mutationOut{}, nil
	}
	adapter, ok := coreinstall.LookupEngine(in.Engine)
	if !ok || adapter.SkillsDir(home) == "" {
		return toolError("engine %q não possui suporte de conteúdo", in.Engine), mutationOut{}, nil
	}
	rep, err := pack.AddWithOptions(home, filepath.Dir(adapter.SkillsDir(home)), in.Engine, in.Source, in.Force, in.DryRun)
	if err != nil {
		return nil, mutationOut{}, err
	}
	out := mutationOut{
		Tool: "gm_pack_update", DryRun: in.DryRun, Confirmed: in.Confirm,
		Engine: in.Engine, Origin: "pack", Pack: &rep.Spec,
		Source: rep.Sync.Source, SHA: rep.Sync.SHA,
		Written: nonNilList(rep.Written), Preserved: nonNilList(rep.Preserved), Conflicts: nonNilList(rep.Conflicts),
		CacheCloned: rep.Sync.Cloned, CacheUpdated: rep.Sync.Updated,
		CacheWarning: rep.Sync.CacheWarning,
	}
	return nil, out, nil
}

func gmPackList(ctx context.Context, req *mcp.CallToolRequest, in packListParams) (*mcp.CallToolResult, packListOut, error) {
	home, err := mcpHome(in.Home)
	if err != nil {
		return nil, packListOut{}, err
	}
	packs, err := pack.List(home)
	if err != nil {
		return nil, packListOut{}, err
	}
	return nil, packListOut{Tool: "gm_pack_list", Home: home, Packs: packs}, nil
}

// ---- gm_pack_publish (tool 14 — M32) ----

// packPublishOut é o retorno do publish via MCP (o mesmo shape do
// PublishReport do core + o message efetivo e os arquivos do WIP). No
// preview (sem confirm), RequiresConfirm/Preview/Message carregam o estado
// da subida proposta — payload estruturado isError:false (é estado, não erro).
type packPublishOut struct {
	Tool            string              `json:"tool"`
	RequiresConfirm bool                `json:"requires_confirm,omitempty"`
	Preview         *packPublishPreview `json:"preview,omitempty"`
	Pack            string              `json:"pack,omitempty"`
	Branch          string              `json:"branch,omitempty"`
	Committed       bool                `json:"committed,omitempty"`
	Pushed          bool                `json:"pushed,omitempty"`
	SHA             string              `json:"sha,omitempty"`
	Files           []string            `json:"files,omitempty"`
	Message         string              `json:"message"`
	Dir             string              `json:"dir,omitempty"`
}

// packPublishPreview — o estado da subida proposta, mostrado ANTES do
// confirm (o origin vem redigido).
type packPublishPreview struct {
	Dir      string   `json:"working_copy"`
	Branch   string   `json:"branch"`
	Origin   string   `json:"origin"`
	Commit   string   `json:"commit"`
	Push     string   `json:"push"`
	WIPFiles []string `json:"wip_files"`
	WIPNote  string   `json:"wip_note,omitempty"` // preenchido quando o working copy está limpo
}

// packRootsForEnginesMCP — as raízes packs/ de cada engine com config
// global (a mesma semântica do packRootsForEngines do CLI — fonte única
// impossível: cli importa mcpserve).
func packRootsForEnginesMCP(home string) []string {
	var roots []string
	seen := map[string]bool{}
	for _, id := range coreinstall.Engines() {
		root, ok := coreinstall.EngineConfigRootFor(home, id)
		if !ok {
			continue
		}
		packsRoot := filepath.Join(root, "packs")
		if !seen[packsRoot] {
			seen[packsRoot] = true
			roots = append(roots, packsRoot)
		}
	}
	return roots
}

// resolveStatePack — o param pack (id ou caminho do working copy):
// caminho existente com pack.yaml kind state → ele mesmo; id → match no
// ListState; vazio → 1 state pack na máquina = direto, N = erro listando os
// id's, 0 = erro claro.
func resolveStatePack(packParam string, roots []string) (dir string, err error) {
	if packParam == "" {
		packs, lerr := pack.ListState(roots)
		if lerr != nil {
			return "", lerr
		}
		switch len(packs) {
		case 1:
			return packs[0].Path, nil
		case 0:
			return "", fmt.Errorf("nenhum state pack instalado nesta máquina — rode 'golmet pack add <fonte> --engine <id>' ou informe o caminho do working copy")
		default:
			ids := make([]string, 0, len(packs))
			for _, p := range packs {
				ids = append(ids, p.Spec.ID)
			}
			return "", fmt.Errorf("%d state packs instalados — informe o param pack (id's: %s)", len(packs), strings.Join(ids, ", "))
		}
	}
	// caminho do working copy
	if st, serr := os.Stat(packParam); serr == nil && st.IsDir() {
		if _, gerr := os.Lstat(filepath.Join(packParam, ".git")); gerr == nil {
			if dir, rerr := pack.ResolveStateDir(packParam, roots); rerr == nil {
				return dir, nil
			}
		}
	}
	// id: match no ListState
	packs, lerr := pack.ListState(roots)
	if lerr != nil {
		return "", lerr
	}
	for _, p := range packs {
		if strings.EqualFold(p.Spec.ID, packParam) {
			return p.Path, nil
		}
	}
	ids := make([]string, 0, len(packs))
	for _, p := range packs {
		ids = append(ids, p.Spec.ID)
	}
	return "", fmt.Errorf("state pack %q não encontrado — id's instalados: %s", packParam, strings.Join(ids, ", "))
}

func gmPackPublish(ctx context.Context, req *mcp.CallToolRequest, in packPublishParams) (*mcp.CallToolResult, packPublishOut, error) {
	home, err := mcpHome(in.Home)
	if err != nil {
		return nil, packPublishOut{}, err
	}
	roots := packRootsForEnginesMCP(home)
	dir, err := resolveStatePack(in.Pack, roots)
	if err != nil {
		// A2: resolução de pack (0/N instalados, não encontrado) = tool-error
		// acionável — o payload lista os id's e diz o que fazer
		return toolError("%s", err.Error()), packPublishOut{}, nil
	}
	message := in.Message
	if strings.TrimSpace(message) == "" {
		message = "maturidade via gm_pack_publish"
	}
	branch, berr := source.CurrentBranch(dir)
	if berr != nil {
		return nil, packPublishOut{}, berr
	}
	origin, oerr := source.Origin(dir)
	if oerr != nil {
		return nil, packPublishOut{}, oerr
	}
	wip, werr := source.WIPFiles(dir)
	if werr != nil {
		return nil, packPublishOut{}, werr
	}

	if !in.Confirm {
		// A2: o preview da subida proposta é ESTADO, não erro — payload
		// estruturado isError:false para a IA decidir e pedir o confirm
		preview := packPublishPreview{
			Dir:      dir,
			Branch:   branch,
			Origin:   source.Redact(origin),
			Commit:   "publish: " + message,
			Push:     "origin " + branch,
			WIPFiles: wip,
		}
		if preview.WIPFiles == nil {
			preview.WIPFiles = []string{}
		}
		if len(wip) == 0 {
			preview.WIPNote = "nada a publicar — o working copy está limpo (o publish republica o estado commitado)"
		}
		return nil, packPublishOut{
			Tool:            "gm_pack_publish",
			RequiresConfirm: true,
			Preview:         &preview,
			Message:         "confirme com confirm=true para publicar",
		}, nil
	}

	rep, perr := pack.PublishState(dir, message, roots)
	if perr != nil {
		return nil, packPublishOut{}, perr
	}
	return nil, packPublishOut{
		Tool: "gm_pack_publish", Pack: rep.Pack, Branch: rep.Branch,
		Committed: rep.Committed, Pushed: rep.Pushed, SHA: rep.SHA,
		Files: wip, Message: message, Dir: rep.Dir,
	}, nil
}

// ---- gm_upgrade ----

type upgradeOut struct {
	Tool       string              `json:"tool"`
	Check      upgrade.CheckResult `json:"check"`
	Applied    bool                `json:"applied"`
	BinPath    string              `json:"bin_path,omitempty"`
	BackupPath string              `json:"backup_path,omitempty"`
}

func gmUpgrade(ctx context.Context, req *mcp.CallToolRequest, in upgradeParams) (*mcp.CallToolResult, upgradeOut, error) {
	if !in.Confirm && !in.Check {
		// A2: gate sem confirm/sem check = tool-error (isError) acionável
		return toolError("gm_upgrade exige confirm=true; nenhuma alteração foi aplicada"), upgradeOut{}, nil
	}
	res, err := upgrade.Run(ctx, upgrade.Options{CheckOnly: in.Check}, upgrade.BinaryVersion)
	if err != nil {
		return nil, upgradeOut{}, err
	}
	out := upgradeOut{
		Tool:       "gm_upgrade",
		Check:      res.Check,
		Applied:    res.Applied,
		BinPath:    res.BinPath,
		BackupPath: res.BackupPath,
	}
	return nil, out, nil
}

// gmLint — varredura estrutural determinística (read-only, sem confirm).
// Workspace inválido vira tool-error; findings são payload normal (o CLI
// interpreta exit 2 — na tool, ok=false com contagens).
func gmLint(ctx context.Context, req *mcp.CallToolRequest, in lintParams) (*mcp.CallToolResult, lintOut, error) {
	engine := in.Engine
	if engine == "" {
		engine = "opencode"
	}
	home := ""
	if in.Home != "" {
		home = in.Home
	} else if h, herr := mcpHome(""); herr == nil {
		home = h
	}
	rep, err := lint.Run(lint.Options{Workspace: in.Workspace, EngineID: engine, Home: home})
	if err != nil {
		return nil, lintOut{}, err
	}
	// A3 (P-06/T1): cap de findings — a lista vem truncada, o total real
	// fica preservado (rep.Errors/rep.Warnings já são contagens totais) e
	// a flag truncated declara o corte.
	findingsTotal := len(rep.Findings)
	truncated := findingsTotal > maxLintFindings
	findings := rep.Findings
	if truncated {
		findings = findings[:maxLintFindings]
	}
	if findings == nil {
		findings = []lint.Finding{}
	}
	out := lintOut{
		Workspace:     rep.Workspace,
		ConfigRoot:    rep.ConfigRoot,
		KitMode:       rep.KitMode,
		OK:            rep.Errors == 0 && rep.Warnings == 0,
		Errors:        rep.Errors,
		Warnings:      rep.Warnings,
		ByCheck:       rep.ByCheck,
		Findings:      findings,
		FindingsTotal: findingsTotal,
		Truncated:     truncated,
	}
	return nil, out, nil
}

// lintOut — payload do gm_lint (contagens + findings capped com total).
type lintOut struct {
	Workspace     string         `json:"workspace"`
	ConfigRoot    string         `json:"config_root,omitempty"`
	KitMode       bool           `json:"kit_mode"`
	OK            bool           `json:"ok"`
	Errors        int            `json:"errors"`
	Warnings      int            `json:"warnings"`
	ByCheck       map[string]int `json:"by_check"`
	Findings      []lint.Finding `json:"findings"`
	FindingsTotal int            `json:"findings_total"` // total real (a lista vem capped)
	Truncated     bool           `json:"truncated"`      // true = findings truncado no cap
}

// gm_graph — grafo visual do ecossistema Golmet (ADR-019): wrapper fino do
// motor determinístico T1-T5 (mesmo padrão de gm_validate/gm_doctor).
// Read-only nas fontes; SEM confirm (grava apenas os 3 artefatos no destino).
type graphParams struct {
	Workspace    string `json:"workspace,omitempty" jsonschema:"workspace de contexto (default: .; default do out = <workspace>/knowledge-graph)"`
	ProjectsRoot string `json:"projects_root,omitempty" jsonschema:"raiz dos módulos de produto (T4/docs; sem ela, docs é pulado com aviso)"`
	Scope        string `json:"scope,omitempty" jsonschema:"delta: restringe docs (T4) ao módulo nomeado"`
	Out          string `json:"out,omitempty" jsonschema:"diretório de saída (default: <workspace>/knowledge-graph)"`
	MaxNodes     int    `json:"max_nodes,omitempty" jsonschema:"teto de nós (default 3500; poda determinística RN/PEND do global primeiro)"`
	FromJSON     string `json:"from_json,omitempty" jsonschema:"regenera os artefatos de um graph.json congelado (sem re-parseio)"`
	What         string `json:"what,omitempty" jsonschema:"seletor de conteúdo: workflow|pack|docs|all — combinável com '+' (default all)"`
}

type graphOut struct {
	OK        bool            `json:"ok"`
	Modo      string          `json:"modo"`
	Escopo    string          `json:"escopo"`
	What      string          `json:"what"`
	Pack      string          `json:"pack,omitempty"`
	Nodes     int             `json:"nodes"`
	Edges     int             `json:"edges"`
	PorTipo   map[string]int  `json:"por_tipo"`
	StaleT1   []string        `json:"stale_t1"`
	Avisos    []string        `json:"avisos"`
	Podado    any             `json:"podado,omitempty"`
	Artefatos graph.Artefatos `json:"artefatos"`
	Summary   string          `json:"summary"`
}

func gmGraph(ctx context.Context, req *mcp.CallToolRequest, in graphParams) (*mcp.CallToolResult, graphOut, error) {
	ws := defaultWS(in.Workspace)
	opt := graph.Options{
		WorkspaceHint: ws,
		ProjectsRoot:  in.ProjectsRoot,
		Scope:         in.Scope,
		Out:           in.Out,
		MaxNodes:      in.MaxNodes,
		FromJSON:      in.FromJSON,
		What:          in.What,
	}
	sum, err := graph.Run(opt)
	if err != nil {
		return nil, graphOut{}, err // strict (registry) e args inválidos = tool-error
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("OK: %d nós · %d arestas · %s\n", sum.Nodes, sum.Edges, sum.OutDir))
	b.WriteString("Por tipo: " + mustJSONSummary(sum.PorTipo) + "\n")
	stale := sum.StaleT1
	if len(stale) == 0 {
		stale = []string{"nenhuma"}
	}
	b.WriteString("T1 stale: " + strings.Join(stale, ", ") + "\n")
	if len(sum.Avisos) > 0 {
		b.WriteString(fmt.Sprintf("Avisos: %d\n", len(sum.Avisos)))
		for i, a := range sum.Avisos {
			if i >= 15 {
				break
			}
			b.WriteString("  - " + a + "\n")
		}
	} else {
		b.WriteString("Avisos: 0\n")
	}
	out := graphOut{
		OK:        sum.OK,
		Modo:      sum.Modo,
		Escopo:    sum.Escopo,
		What:      sum.What,
		Pack:      sum.Pack,
		Nodes:     sum.Nodes,
		Edges:     sum.Edges,
		PorTipo:   sum.PorTipo,
		StaleT1:   sum.StaleT1,
		Avisos:    sum.Avisos,
		Podado:    sum.Podado,
		Artefatos: sum.Artefatos,
		Summary:   strings.TrimRight(b.String(), "\n"),
	}
	if out.PorTipo == nil {
		out.PorTipo = map[string]int{}
	}
	if out.StaleT1 == nil {
		out.StaleT1 = []string{}
	}
	if out.Avisos == nil {
		out.Avisos = []string{}
	}
	return nil, out, nil
}

func mustJSONSummary(m map[string]int) string {
	b, _ := json.Marshal(m)
	return string(b)
}

// ---- gm_score_ambiguity ----

// scoreAmbiguityParams — input v2 da tool (todos opcionais; ao menos
// um presente — validado no handler). text: detectores determinísticos
// (P-03/P-04/P-05); markings: 1..10 juízes replicados, cada item com o
// set completo c1..c5 (required no schema do item — validação do SDK);
// c1..c5 legados = 1 juiz (compat v1). Campos *bool com omitempty:
// ausente ≠ false — o set legado exige os 5 presentes. Sem override de
// pesos/threshold (YAGNI).
type scoreAmbiguityParams struct {
	Text     string                  `json:"text,omitempty" jsonschema:"texto do requisito (PT-BR/EN) para os detectores determinísticos: weak phrases com âncora de métrica (P-03), estrutura EARS (P-04), singularidade de modais e verificabilidade por âncoras (P-05); cap de 20000 runes — divida requisitos maiores"`
	Markings []clarity.JudgeMarkings `json:"markings,omitempty" jsonschema:"1..10 juízes replicados (P-08); cada item exige o set completo c1..c5"`
	Compact  bool                    `json:"compact,omitempty" jsonschema:"dry mode: omit the criteria echo, hit/miss lists and the deterministic/analysis blocks — returns only score/classification/action/divergent info (token economy)"`
	C1       *bool                   `json:"c1,omitempty" jsonschema:"C1 met: explicit business rule (describes condition AND action, not just the what)"`
	C2       *bool                   `json:"c2,omitempty" jsonschema:"C2 met: vague terms defined (no fast/suitable/automatically without metric, condition or reference)"`
	C3       *bool                   `json:"c3,omitempty" jsonschema:"C3 met: edge cases covered or clearly not applicable (empty, duplicate, out of range, null)"`
	C4       *bool                   `json:"c4,omitempty" jsonschema:"C4 met: clear actor/origin (who performs the action and/or where the data comes from is identified)"`
	C5       *bool                   `json:"c5,omitempty" jsonschema:"C5 met: no conflict with existing REQUIREMENTS.md/checkpoints (conflict already tracked as an open PEND is not penalized again)"`
}

// gmScoreAmbiguity — wrapper fino do clarity.RunV2 (funções puras: sem
// workspace, sem I/O, sem estado). Validações de cardinalidade do input
// (nenhum input, set legado incompleto, > 10 juízes) viram tool-error.
func gmScoreAmbiguity(ctx context.Context, req *mcp.CallToolRequest, in scoreAmbiguityParams) (*mcp.CallToolResult, clarity.Output, error) {
	legacy := 0
	for _, p := range []*bool{in.C1, in.C2, in.C3, in.C4, in.C5} {
		if p != nil {
			legacy++
		}
	}
	if strings.TrimSpace(in.Text) == "" && len(in.Markings) == 0 && legacy == 0 {
		return nil, clarity.Output{}, fmt.Errorf("gm_score_ambiguity exige ao menos um input: text (detectores determinísticos), markings (juízes replicados) ou c1..c5 (legado)")
	}
	if runes := utf8.RuneCountInString(in.Text); runes > maxScoreTextRunes {
		return nil, clarity.Output{}, fmt.Errorf("texto excede o cap de %d caracteres (%d recebidos) — divida em requisitos menores", maxScoreTextRunes, runes)
	}
	if legacy > 0 && legacy < 5 {
		return nil, clarity.Output{}, fmt.Errorf("set legado c1..c5 incompleto (%d/5 campos): informe os 5 campos ou use markings", legacy)
	}
	markings := make([]clarity.Markings, 0, len(in.Markings)+1)
	for _, j := range in.Markings {
		markings = append(markings, clarity.Markings{C1: j.C1, C2: j.C2, C3: j.C3, C4: j.C4, C5: j.C5})
	}
	if legacy == 5 {
		markings = append(markings, clarity.Markings{C1: *in.C1, C2: *in.C2, C3: *in.C3, C4: *in.C4, C5: *in.C5})
	}
	if len(markings) > 10 {
		return nil, clarity.Output{}, fmt.Errorf("máximo de 10 juízes (markings + legado c1..c5); recebidos %d", len(markings))
	}
	out := clarity.RunV2(in.Text, markings)
	if in.Compact {
		// modo compacto SECO (decisão do operador 10/12/2026 — medição
		// A/B: a tool custou ~47% mais tokens na rodada): devolve o
		// essencial — score/threshold/rubric_version/classification/
		// action/divergent_criteria/aggregation.judges. Omite o eco
		// criteria[], hit/miss, missing_points, o bloco deterministic
		// completo e suggest_markings (a análise com evidência citada
		// fica para o modo normal).
		out.Criteria, out.MissingPoints = nil, nil
		out.CriteriaHit, out.CriteriaMiss = nil, nil
		out.Deterministic, out.SuggestMarkings = nil, nil
		if out.Aggregation != nil {
			out.Aggregation.PerCriterion = nil
		}
	}
	return nil, out, nil
}

func mcpHome(home string) (string, error) {
	if home != "" {
		return home, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("sem UserHomeDir: %w", err)
	}
	return home, nil
}

func nonNilList(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
