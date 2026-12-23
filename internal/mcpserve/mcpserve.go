// Package mcpserve implementa o `golmet mcp` — servidor MCP (stdio) que
// expõe o core do kit como tools para engines (DR-018). name golmet,
// versão do kit. Cada tool responde JSON estruturado; falhas de workspace
// viram tool-error; degradações (ex.: kit.jev offline) são payload
// declarado — nunca silenciosas.
package mcpserve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Golmet/golmet-cli/internal/core"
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
	"github.com/Golmet/golmet-cli/internal/i18n"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ServerName identifica o servidor MCP.
const ServerName = "golmet"

// Payload caps (P-06/T1 mcp-development - context-economical responses):
// potentially large lists come truncated with the TOTALS preserved in the
// *_total fields and the truncated flag declared - never an unbounded dump.
const (
	maxLintFindings   = 200
	maxValidateErrors = 100
	maxValidateWarns  = 100
)

// boolPtr - the SDK ToolAnnotations use *bool for the hints whose spec
// default is not false (destructiveHint/openWorldHint); nil = field omitted
// from the JSON = spec default. Honesty: we only make explicit what differs
// from the default or what must stay explicit to the client.
func boolPtr(b bool) *bool { return &b }

// toolError - tool execution error as CallToolResult.IsError with
// actionable text Content (P-05/T1 mcp-development): the model reads the
// text and self-corrects on the next attempt; never a protocol error
// (JSON-RPC), which the model recovers from worse. Return with zero out and
// nil error. The mechanism stays EXPLICIT in the contract - regardless of
// how the SDK version wraps regular errors.
func toolError(format string, args ...any) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf(format, args...)}},
	}
}

// NewServer builds the server with the registered tools (exported for the
// tests via the in-memory transport). Every tool declares honest
// annotations (A1/P-08/T1): behavior hints for the client - never a
// guarantee; authorization never relies on them.
func NewServer() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    ServerName,
		Version: indexstate.KitVersion,
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_validate",
		Description: "Validates the workspace against METHODOLOGY v1 (H1-H10/S1-S6) - JSON with ok, §11 errors/warnings, inventory counts and the versioned report envelope (docs/reference/severity.md; legacy fields kept)",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmValidate)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_doctor",
		Description: "Workspace and environment health checklist (S2/S3/S5, kit zone, kit.jev/kit.graph) + engine-config state (customizations/non-reconstructible/personal-by-design - engine param, default opencode) - no network smoke",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmDoctor)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_next",
		Description: "Deterministic next-action recommendation over the workspace (priorities p1..p9)",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmNext)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_jev_classify",
		Description: "Calibrated classification via the Typesafe/Jev runtime (kit.jev); without a key, returns a structured offline degradation",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(true)}, // network: Typesafe API
	}, gmJevClassify)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_status",
		Description: "Workspace dashboard: RNs, PENDs, CRs, features, specs and their state (read-only)",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmStatus)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_index",
		Description: "Rebuilds golmet.index.json from the prose (D2: the kit is the single writer)",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(false), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmIndex)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_eval",
		Description: "Runs eval fixture(s) and writes the markdown report to ~/.golmet/eval-reports - returns checks + report_path. The human report is listable via gm_eval_reports (USE THIS instead of searching EVAL_REPORT in the filesystem)",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(false), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmEval)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_eval_reports",
		Description: "Result/report of the kit's most recent evals (most recent first) - USE THIS TOOL when asked for the 'eval result' BEFORE exploring the filesystem; returns skill, fixture, date and the human report file (read it with file tools)",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmEvalReports)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_update",
		Description: "Updates the FULL workflow embedded in the engine; requires confirm=true and supports dry_run",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(true), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_pack_update",
		Description: "Adds or updates a pack in the engine (overlay and state archetypes - state preserves local accumulation with automatic commit + rebase); requires confirm=true and supports dry_run",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(true), IdempotentHint: false, OpenWorldHint: boolPtr(true)}, // Git source = open world
	}, gmPackUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_pack_list",
		Description: "Lists already synced packs (overlay in the cache; state packs appear with kind and working copy path) without writing",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmPackList)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_pack_publish",
		Description: "Publishes the accumulated maturity of a state pack to the organization repo: WIP commit in the working copy + push origin <branch> (manual by design - the operator decides). Without confirm=true returns the PREVIEW of the proposed push (working copy, WIP, commit, push target) and applies nothing; requires confirm=true and supports message",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(true), IdempotentHint: false, OpenWorldHint: boolPtr(true)}, // push origin
	}, gmPackPublish)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_upgrade",
		Description: "Self-update of the golmet binary from the latest GitHub release - check=true is read-only ({current, latest, has_update}); applying requires confirm=true (SHA-256 of checksums.txt mandatory; manual rollback via <bin>.old)",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(true), IdempotentHint: false, OpenWorldHint: boolPtr(true)}, // release download
	}, gmUpgrade)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_lint",
		Description: "Deterministic structural sweep (L1 dead refs, L3 orphans, L4 stale manifest, L5 non-standard names, L6 ghost components, L7 canonical structure, L8 final↔template structural conformance, L9 stack-templates registry schema, L10 state pack internal state, L11 Mermaid diagrams, L12 encoding and broken text, L13 language anchors, L14 i18n reinforcement of full agents, L15 parseable front matter YAML) over the kit/config/packs - read-only, no confirm; findings with severity + remediation pointers; ok=false only with errors (warnings are consultive - the CLI's blocking gate is lint --strict)",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmLint)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_graph",
		Description: "Visual graph of the Golmet ecosystem (ADR-019) - deterministic T1-T5 engine: workflow structure (T5), pack (T1+T2+T3), docs (T4) or all 3 (default all; combinable with '+', e.g. workflow+pack). Writes graph.json + self-contained HTML + MD summary to the destination and returns a summary (counts by type, T1 stale, warnings, pruned) + paths. Strict only on the registry; read-only on the sources; no confirm",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(false), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmGraph)

	// ---- skeleton versionado do MCP de state pack (ciclo criar/checar/
	// atualizar — MULTI-PACK de primeira classe: com N>1 e pack omitido, as
	// tools de escrita devolvem a lista {id: path} e o agente PERGUNTA ao
	// operador; com 1 pack, flui direto) ----
	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_pack_mcp_scaffold",
		Description: "Cria o esqueleto versionado do server MCP do state pack (mcp/server.js + server.test.mjs + 1 tool read-only de exemplo em mcp/tools/). Multi-pack: com N>1 state packs e pack omitido, devolve a lista {id: path} — PERGUNTE ao operador qual pack usar antes de escrever; com 1 pack, flui direto. Guardas: Node >= 20 no PATH; server existente ou tool de exemplo já existente exigem gm_pack_mcp_upgrade ou force=true; exige confirm=true (dry_run=true devolve o preview sem escrever). Roda node --check + node --test + smoke wire e inclui o resultado; falha de validação → rollback para o estado anterior (REVERTED). Id de pack hostil é recusado (allowlist) antes de qualquer render",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(true), IdempotentHint: false, OpenWorldHint: boolPtr(false)},
	}, gmPackMCPScaffold)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_pack_mcp_check",
		Description: "Drift do server MCP de cada state pack contra o skeleton embutido do kit (read-only): ok | desatualizado (upgrade proponível) | mais-novo-que-embedded (NUNCA sugerir downgrade) | sem-marker (custom — upgrade só com force) | server-ausente (sugere gm_pack_mcp_scaffold). Default: TODOS os state packs; param pack filtra um",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmPackMCPCheck)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_pack_mcp_upgrade",
		Description: "Propaga o skeleton embutido para o server MCP do state pack: regenera SOMENTE mcp/server.js + mcp/server.test.mjs — mcp/tools/** é intocado (tools do operador preservadas). Recusas: server mais novo que a versão embutida NUNCA é rebaixado (downgrade recusado incondicionalmente — force não bypassa); server sem marker (custom) exige force=true (decisão humana); sem nenhuma tool em mcp/tools/ recusa (registry ficaria vazio); server-ausente aponta gm_pack_mcp_scaffold. Validação pós-troca falhou → rollback para o estado anterior. Multi-pack: com N>1 e pack omitido, devolve a lista {id: path} — PERGUNTE ao operador. Exige confirm=true (dry_run=true devolve o preview); roda node --check + node --test + smoke wire pós-troca",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(true), IdempotentHint: false, OpenWorldHint: boolPtr(false)},
	}, gmPackMCPUpgrade)

	// ---- i18n (sistema rico da feat/i18n — canônico): status/lint/diff
	// read-only; scaffold com confirm gate e rollback de sobrescrita ----
	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_i18n_status",
		Description: "Read-only status of the locale catalogs: the embedded locales (en, pt-BR) plus every locale package discovered in the locales directory - format, key count, coverage vs EN, keys served by the EN fallback, staleness and manifest info. Optional locale filters the scope; optional dir overrides the default locales directory (env, then the installed packs).",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmI18nStatus)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_i18n_lint",
		Description: "Mechanical lint of the locale catalogs in a locales directory: coverage vs EN, placeholder parity, ICU plural parse, pt-leak lexical markers (latin-close locales), glossary shape and staleness. Returns findings with severity and counts; ok=false only on errors (warnings are advisory). Same engine as `golmet i18n lint` - results do not diverge.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmI18nLint)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_i18n_diff",
		Description: "Delta of ONE locale vs the current core catalog: missing keys (served by the EN fallback), stale keys (EN value changed after the scaffold) and orphan keys (no EN base). Requires locale; optional dir overrides the default locales directory.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmI18nDiff)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_i18n_scaffold",
		Description: "Scaffold the rich locale package for a NEW locale: <locale>.yaml seeded with every EN key (EN text as translation seed), <locale>.manifest.json (source_hash + per-key hashes, reviewed:false), empty glossary and overrides skeletons. Refuses an existing locale unless confirm=true; refuses the embedded locales (en, pt-BR). Optional dir overrides the default locales directory (env, then the installed packs).",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(true), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmI18nScaffold)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gm_i18n_config",
		Description: "Write the workspace locale into the i18n section of the closest golmet.yaml (the product yaml when it exists, otherwise the container - the same walk-up anchor as the resolution), validating BEFORE writing: the locale must have an available catalog (embedded en/pt-BR, an i18n.source directory or the env/packs locales dir) with at least one key; a catalog-less locale is refused with remediation (silent EN at read, refusal at write). An existing section refuses without confirm=true; fields not being set are preserved. CLI mirror: golmet i18n config.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(false), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	}, gmI18nConfig)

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
	ErrorsTotal   int                `json:"errors_total"`   // real total (the list comes capped)
	WarningsTotal int                `json:"warnings_total"` // real total (the list comes capped)
	Truncated     bool               `json:"truncated"`      // true = list(s) truncated at the cap
	Counts        map[string]int     `json:"counts"`
	// Report — envelope versionado (docs/reference/severity.md, shape v1),
	// campo ADITIVO: os campos legados acima permanecem (contrato com o
	// agente é estável); o envelope é a rota de migração para o shape
	// {report, findings} do CLI.
	Report core.ReportMeta `json:"report"`
}

func gmValidate(ctx context.Context, req *mcp.CallToolRequest, in wsParams) (*mcp.CallToolResult, validateOut, error) {
	ws := defaultWS(in.Workspace)
	res, err := scan.Run(ws, scan.Options{})
	if err != nil {
		return nil, validateOut{}, err
	}
	// A3 (P-06/T1): payload caps - the list comes truncated, the real total
	// stays preserved and the truncated flag declares the cut.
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
	summary := map[string]any{
		"context":        res.Context,
		"errors":         errorsTotal,
		"warnings":       warningsTotal,
		"errors_total":   errorsTotal,
		"warnings_total": warningsTotal,
		"truncated":      truncated,
	}
	for k, v := range res.Counts {
		summary[k] = v
	}
	out.Report = core.NewReport("validate", res.Workspace, summary)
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
		return nil, nil, errors.New(i18n.T("mcp.gm_index.container_noop", res.Workspace))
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
		// A2: a validation error is a tool-error (isError) - not a protocol error
		return toolError("%s", i18n.T("mcp.gm_update.confirm_required")), mutationOut{}, nil
	}
	home, err := mcpHome(in.Home)
	if err != nil {
		return nil, mutationOut{}, err
	}
	if in.Engine == "" {
		return toolError("%s", i18n.T("mcp.gm_update.engine_required")), mutationOut{}, nil
	}
	// fail-closed: o perfil completo exige engine com skills nativas — o
	// tool não degrada silenciosamente para a zona do workspace
	if !coreinstall.EngineSupportsCompleto(in.Engine, home) {
		return toolError("%s", i18n.T("mcp.gm_update.engine_unsupported",
			strings.Join(coreinstall.CompatibleEngineIDs(home), ", "), in.Engine)), mutationOut{}, nil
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
		// A2: validation gates as tool-error (isError) - actionable text
		return toolError("%s", i18n.T("mcp.gm_pack_update.confirm_required")), mutationOut{}, nil
	}
	if in.Source == "" {
		return toolError("%s", i18n.T("mcp.gm_pack_update.source_required")), mutationOut{}, nil
	}
	home, err := mcpHome(in.Home)
	if err != nil {
		return nil, mutationOut{}, err
	}
	if in.Engine == "" {
		return toolError("%s", i18n.T("mcp.gm_pack_update.engine_required")), mutationOut{}, nil
	}
	adapter, ok := coreinstall.LookupEngine(in.Engine)
	if !ok || adapter.SkillsDir(home) == "" {
		return toolError("%s", i18n.T("mcp.gm_pack_update.engine_no_content", in.Engine)), mutationOut{}, nil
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
// PublishReport do core + o message efetivo e os arquivos do WIP).
// In the preview (no confirm), RequiresConfirm/Preview/Message carry the
// state of the proposed push - structured payload isError:false (it is
// state, not an error).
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

// packPublishPreview - the state of the proposed push, shown BEFORE the
// confirm (the origin comes redacted).
type packPublishPreview struct {
	Dir      string   `json:"working_copy"`
	Branch   string   `json:"branch"`
	Origin   string   `json:"origin"`
	Commit   string   `json:"commit"`
	Push     string   `json:"push"`
	WIPFiles []string `json:"wip_files"`
	WIPNote  string   `json:"wip_note,omitempty"` // filled when the working copy is clean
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
			return "", fmt.Errorf("%s", i18n.T("mcp.publish.no_state_packs"))
		default:
			ids := make([]string, 0, len(packs))
			for _, p := range packs {
				ids = append(ids, p.Spec.ID)
			}
			return "", fmt.Errorf("%s", i18n.T("mcp.publish.multiple_state_packs", len(packs), strings.Join(ids, ", ")))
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
	return "", fmt.Errorf("%s", i18n.T("mcp.publish.pack_not_found", packParam, strings.Join(ids, ", ")))
}

func gmPackPublish(ctx context.Context, req *mcp.CallToolRequest, in packPublishParams) (*mcp.CallToolResult, packPublishOut, error) {
	home, err := mcpHome(in.Home)
	if err != nil {
		return nil, packPublishOut{}, err
	}
	roots := packRootsForEnginesMCP(home)
	dir, err := resolveStatePack(in.Pack, roots)
	if err != nil {
		// A2: pack resolution (0/N installed, not found) = actionable
		// tool-error - the payload lists the ids and says what to do
		return toolError("%s", err.Error()), packPublishOut{}, nil
	}
	message := in.Message
	if strings.TrimSpace(message) == "" {
		message = i18n.T("mcp.publish.default_message")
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
		// A2: the preview of the proposed push is STATE, not an error -
		// structured payload isError:false so the IA decides and asks for
		// the confirm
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
			preview.WIPNote = i18n.T("mcp.publish.wip_note")
		}
		return nil, packPublishOut{
			Tool:            "gm_pack_publish",
			RequiresConfirm: true,
			Preview:         &preview,
			Message:         i18n.T("mcp.publish.confirm_message"),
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
		// A2: gate without confirm/check = actionable tool-error (isError)
		return toolError("%s", i18n.T("mcp.gm_upgrade.confirm_required")), upgradeOut{}, nil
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
	// A3 (P-06/T1): findings cap - the list comes truncated, the real total
	// stays preserved (rep.Errors/rep.Warnings are already total counts) and
	// the truncated flag declares the cut.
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
		OK:            rep.Errors == 0, // warnings são consultivos (tolerante — mesmo default do CLI; --strict é concern de exit code)
		Errors:        rep.Errors,
		Warnings:      rep.Warnings,
		ByCheck:       rep.ByCheck,
		Findings:      findings,
		FindingsTotal: findingsTotal,
		Truncated:     truncated,
	}
	summary := map[string]any{
		"errors":   rep.Errors,
		"warnings": rep.Warnings,
		"by_check": rep.ByCheck,
	}
	if rep.ConfigRoot != "" {
		summary["config_root"] = rep.ConfigRoot
	}
	out.Report = core.NewReport("lint", rep.Workspace, summary)
	return nil, out, nil
}

// lintOut - gm_lint payload (counts + findings capped with total).
// Report = envelope versionado aditivo (docs/reference/severity.md) — os
// campos legados permanecem; OK = 0 errors (warnings consultivos).
type lintOut struct {
	Workspace     string          `json:"workspace"`
	ConfigRoot    string          `json:"config_root,omitempty"`
	KitMode       bool            `json:"kit_mode"`
	OK            bool            `json:"ok"`
	Errors        int             `json:"errors"`
	Warnings      int             `json:"warnings"`
	ByCheck       map[string]int  `json:"by_check"`
	Findings      []lint.Finding  `json:"findings"`
	FindingsTotal int             `json:"findings_total"` // real total (the list comes capped)
	Truncated     bool            `json:"truncated"`      // true = findings truncated at the cap
	Report        core.ReportMeta `json:"report"`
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

// ---- gm_i18n_status / gm_i18n_lint / gm_i18n_diff / gm_i18n_scaffold ----
// Wrapper fino dos subcomandos `golmet i18n` (ARCHITECTURE-I18N §9): os
// handlers chamam as funções do engine internal/i18n DIRETAMENTE (nunca
// shell out) — mesmo binário nas duas superfícies, resultados não divergem.

// i18nReadParams — gm_i18n_status / gm_i18n_lint. Locale opcional limita o
// escopo; dir opcional resolve pela mesma cadeia do CLI (param > env >
// packs do engine, via resolveI18nDirMCP); home injetável p/ testes.
type i18nReadParams struct {
	Locale string `json:"locale,omitempty" jsonschema:"lint/report a single locale (default: all discovered)"`
	Dir    string `json:"dir,omitempty" jsonschema:"locales directory (default: GOLMET_EXTRA_LOCALES_DIR / GOLMET_LOCALES_DIR, then packs/*/i18n/cli of the installed engines)"`
	Home   string `json:"home,omitempty" jsonschema:"home do usuário (default: UserHomeDir)"`
}

// i18nDiffParams — gm_i18n_diff. Locale OBRIGATÓRIO (o delta é de UM
// locale contra o core atual).
type i18nDiffParams struct {
	Locale string `json:"locale" jsonschema:"locale to diff against the current core (e.g. es, ja, pt-BR)"`
	Dir    string `json:"dir,omitempty" jsonschema:"locales directory (default: env, then the installed packs)"`
	Home   string `json:"home,omitempty" jsonschema:"home do usuário (default: UserHomeDir)"`
}

// i18nScaffoldParams — gm_i18n_scaffold. confirm=true é o que autoriza a
// sobrescrita de um locale existente (espelho do --force-confirm do CLI;
// sem dry-run — o CLI cobre). Embedded locales (en, pt-BR) são recusados
// pelo engine, com ou sem confirm.
type i18nScaffoldParams struct {
	Locale  string `json:"locale" jsonschema:"new locale code (e.g. es, ja, de — never en/pt-BR)"`
	Dir     string `json:"dir,omitempty" jsonschema:"target directory (default: env, then the installed packs)"`
	Confirm bool   `json:"confirm,omitempty" jsonschema:"must be true to overwrite an existing locale (glossary and overrides are preserved)"`
	Home    string `json:"home,omitempty" jsonschema:"home do usuário (default: UserHomeDir)"`
}

// resolveI18nDirMCP — a MESMA cadeia do CLI (flag --dir > env
// GOLMET_EXTRA_LOCALES_DIR/GOLMET_LOCALES_DIR > o primeiro i18n/cli dos
// packs instalados nos engines). Replicada (cli importa mcpserve — fonte
// única impossível, mesmo padrão do packRootsForEnginesMCP).
func resolveI18nDirMCP(paramDir, home string) string {
	if strings.TrimSpace(paramDir) != "" {
		return paramDir
	}
	for _, k := range []string{i18n.EnvExtraLocalesDir, i18n.EnvLocalesDir} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	if home == "" {
		return ""
	}
	for _, engine := range coreinstall.Engines() {
		root, ok := coreinstall.EngineConfigRootFor(home, engine)
		if !ok {
			continue
		}
		matches, _ := filepath.Glob(filepath.Join(root, "packs", "*", "i18n", "cli"))
		for _, m := range matches {
			if fi, serr := os.Stat(m); serr == nil && fi.IsDir() {
				return m
			}
		}
	}
	return ""
}

func gmI18nStatus(ctx context.Context, req *mcp.CallToolRequest, in i18nReadParams) (*mcp.CallToolResult, any, error) {
	home := ""
	if in.Home != "" {
		home = in.Home
	} else if h, herr := mcpHome(""); herr == nil {
		home = h
	}
	rep, err := i18n.RunStatus(resolveI18nDirMCP(in.Dir, home), in.Locale)
	if err != nil {
		return nil, nil, err
	}
	return nil, rep, nil
}

// i18nLintOut — payload do gm_i18n_lint (o Report do engine + ok estilo
// gm_lint: ok=false só com errors — warnings são consultivos).
type i18nLintOut struct {
	OK       bool              `json:"ok"`
	Dir      string            `json:"dir"`
	Locales  []i18n.LocaleStat `json:"locales"`
	Findings []i18n.Finding    `json:"findings"`
	Errors   int               `json:"errors"`
	Warnings int               `json:"warnings"`
	ByCheck  map[string]int    `json:"by_check"`
}

func gmI18nLint(ctx context.Context, req *mcp.CallToolRequest, in i18nReadParams) (*mcp.CallToolResult, i18nLintOut, error) {
	home := ""
	if in.Home != "" {
		home = in.Home
	} else if h, herr := mcpHome(""); herr == nil {
		home = h
	}
	rep, err := i18n.RunLint(i18n.LintOptions{Dir: resolveI18nDirMCP(in.Dir, home), Locale: in.Locale})
	if err != nil {
		return nil, i18nLintOut{}, err
	}
	if rep.Findings == nil {
		rep.Findings = []i18n.Finding{}
	}
	if rep.Locales == nil {
		rep.Locales = []i18n.LocaleStat{}
	}
	return nil, i18nLintOut{
		OK:       rep.Errors == 0,
		Dir:      rep.Dir,
		Locales:  rep.Locales,
		Findings: rep.Findings,
		Errors:   rep.Errors,
		Warnings: rep.Warnings,
		ByCheck:  rep.ByCheck,
	}, nil
}

func gmI18nDiff(ctx context.Context, req *mcp.CallToolRequest, in i18nDiffParams) (*mcp.CallToolResult, any, error) {
	if strings.TrimSpace(in.Locale) == "" {
		// A2: gate de validação como tool-error (isError) — mecanismo
		// EXPLÍCITO no contrato, não dependente do wrap do SDK
		return toolError("%s", i18n.T("i18n.err.mcp.locale_required", "gm_i18n_diff")), nil, nil
	}
	home := ""
	if in.Home != "" {
		home = in.Home
	} else if h, herr := mcpHome(""); herr == nil {
		home = h
	}
	rep, err := i18n.RunDiff(resolveI18nDirMCP(in.Dir, home), in.Locale)
	if err != nil {
		return nil, nil, err
	}
	return nil, rep, nil
}

// i18nScaffoldOut — payload do gm_i18n_scaffold (o ScaffoldReport do
// engine + tool/confirmed, padrão das tools de mutação).
type i18nScaffoldOut struct {
	Tool      string   `json:"tool"`
	Confirmed bool     `json:"confirmed"`
	Locale    string   `json:"locale"`
	Dir       string   `json:"dir"`
	Format    string   `json:"format"`
	Written   []string `json:"written"`
	Skipped   []string `json:"skipped,omitempty"`
	Keys      int      `json:"keys"`
}

func gmI18nScaffold(ctx context.Context, req *mcp.CallToolRequest, in i18nScaffoldParams) (*mcp.CallToolResult, i18nScaffoldOut, error) {
	if strings.TrimSpace(in.Locale) == "" {
		// A2: gate locale_required como tool-error (padrão toolError())
		return toolError("%s", i18n.T("i18n.err.mcp.locale_required", "gm_i18n_scaffold")), i18nScaffoldOut{}, nil
	}
	home := ""
	if in.Home != "" {
		home = in.Home
	} else if h, herr := mcpHome(""); herr == nil {
		home = h
	}
	dir := resolveI18nDirMCP(in.Dir, home)
	rep, err := i18n.Scaffold(i18n.ScaffoldOptions{Dir: dir, Locale: in.Locale, Force: in.Confirm, CoreVersion: indexstate.KitVersion})
	if err != nil {
		// a recusa de overwrite ganha mensagem PRÓPRIA da tool (confirm=true
		// em vez do --force-confirm do CLI) como tool-error (A2); erros do
		// embedded/EN vazio seguem como vieram (o engine é a fonte da verdade).
		if errors.Is(err, i18n.ErrLocaleExists) {
			return toolError("%s", i18n.T("i18n.err.mcp.exists_confirm", canonicalLocale(in.Locale), dir)), i18nScaffoldOut{}, nil
		}
		return nil, i18nScaffoldOut{}, err
	}
	if rep.Written == nil {
		rep.Written = []string{}
	}
	return nil, i18nScaffoldOut{
		Tool:      "gm_i18n_scaffold",
		Confirmed: in.Confirm,
		Locale:    rep.Locale,
		Dir:       rep.Dir,
		Format:    rep.Format,
		Written:   rep.Written,
		Skipped:   rep.Skipped,
		Keys:      rep.Keys,
	}, nil
}

// canonicalLocale — o nome canônico do locale param via o choke point do
// engine (i18n.ExternalLocaleName — §5 DRY). Uso: mensagem de erro de
// overwrite; nome inválido → o valor cru mesmo (só render de mensagem).
func canonicalLocale(locale string) string {
	if l, err := i18n.ExternalLocaleName(locale); err == nil {
		return l
	}
	return locale
}

// i18nConfigParams — gm_i18n_config. confirm=true é o que autoriza a
// sobrescrita de uma seção i18n existente (espelho do --confirm do CLI;
// campos não passados são preservados). clear é CLI-only (--clear) — pela
// tool o operador apaga a seção editando o yaml (a tool não tem param pra
// remover). A âncora de escrita é o dir base atual (a sessão ancora o
// workspace root — ARCHITECTURE-I18N §141).
type i18nConfigParams struct {
	Locale         string `json:"locale,omitempty" jsonschema:"interface locale to write (i18n.locale - validated against the available catalogs, e.g. es, ja, pt-BR)"`
	ArtifactLocale string `json:"artifact_locale,omitempty" jsonschema:"default artifact language (i18n.artifact_locale - R2 seeds it when the delegator does not specify)"`
	Source         string `json:"source,omitempty" jsonschema:"catalogs directory beyond auto-discovered packs (i18n.source, relative to the workspace)"`
	Confirm        bool   `json:"confirm,omitempty" jsonschema:"must be true when the workspace yaml already declares an i18n section (fields not being set are preserved)"`
	Home           string `json:"home,omitempty" jsonschema:"home do usuário (default: UserHomeDir)"`
}

// i18nConfigOut — payload do gm_i18n_config (o ConfigReport do engine +
// tool/confirmed, padrão das tools de mutação).
type i18nConfigOut struct {
	Tool           string   `json:"tool"`
	Confirmed      bool     `json:"confirmed"`
	Path           string   `json:"path"`
	Cleared        bool     `json:"cleared,omitempty"`
	Absent         bool     `json:"absent,omitempty"`
	Locale         string   `json:"locale,omitempty"`
	ArtifactLocale string   `json:"artifact_locale,omitempty"`
	Source         string   `json:"source,omitempty"`
	Preserved      []string `json:"preserved,omitempty"`
	Format         string   `json:"format,omitempty"`
	Keys           int      `json:"keys,omitempty"`
	Coverage       float64  `json:"coverage,omitempty"`
}

func gmI18nConfig(ctx context.Context, req *mcp.CallToolRequest, in i18nConfigParams) (*mcp.CallToolResult, i18nConfigOut, error) {
	if strings.TrimSpace(in.Locale) == "" && strings.TrimSpace(in.ArtifactLocale) == "" && strings.TrimSpace(in.Source) == "" {
		return nil, i18nConfigOut{}, fmt.Errorf("%s", i18n.T("i18n.err.mcp.config_required", "gm_i18n_config"))
	}
	home := ""
	if in.Home != "" {
		home = in.Home
	} else if h, herr := mcpHome(""); herr == nil {
		home = h
	}
	rep, err := i18n.Config(i18n.ConfigOptions{
		Dir:            "", // dir base atual — sessão ancora workspace root
		Locale:         in.Locale,
		ArtifactLocale: in.ArtifactLocale,
		Source:         in.Source,
		Confirm:        in.Confirm,
		LocalesDir:     resolveI18nDirMCP("", home),
	})
	if err != nil {
		// a recusa de overwrite ganha mensagem PRÓPRIA da tool (confirm=true
		// em vez do --confirm do CLI); as demais recusas seguem como vieram
		// (o engine é a fonte da verdade).
		if errors.Is(err, i18n.ErrConfigSection) {
			return nil, i18nConfigOut{}, fmt.Errorf("%s", i18n.T("i18n.err.mcp.config_exists_confirm"))
		}
		return nil, i18nConfigOut{}, err
	}
	// processo long-running: o yaml mudou — o cache de workspace do engine
	// precisa limpar para a cadeia Locale()/T() re-resolver no mesmo server.
	i18n.InvalidateWorkspace()
	if rep.Preserved == nil {
		rep.Preserved = []string{}
	}
	return nil, i18nConfigOut{
		Tool:           "gm_i18n_config",
		Confirmed:      in.Confirm,
		Path:           rep.Path,
		Cleared:        rep.Cleared,
		Absent:         rep.Absent,
		Locale:         rep.Locale,
		ArtifactLocale: rep.ArtifactLocale,
		Source:         rep.Source,
		Preserved:      rep.Preserved,
		Format:         rep.Format,
		Keys:           rep.Keys,
		Coverage:       rep.Coverage,
	}, nil
}
