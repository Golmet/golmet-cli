<p align="center"><a href="../../README.md">English</a> | <a href="../../README.pt-br.md">Português (Brasil)</a></p>

# Referência de comandos (`golmet`)

> **Como esta referência é mantida:** MANUAL, sincronizada com o help do
> cobra (a fonte é `golmet <command> --help`). A geração automática da
> registry viria por cima de um comando extra que não existe no contrato
> de 20 commands - KISS: o doc é manual, o **lint L6 vigia os comandos
> `gm-*` citados** e o teste de sincronismo do repo quebra se um comando
> do binário sumir ou nascer sem estar nesta página
> (`internal/cli/docs_sync_test.go`). Para o contrato detalhado e vivo,
> rode `golmet <command> --help`.

## Duas interfaces, um kit

O mesmo kit roda por duas superfícies, por audiência:

| Superfície | Quem usa | O que roda |
| --- | --- | --- |
| **O CLI no seu terminal** | você (o operador humano) | todos os **20 comandos** abaixo - gestão direta |
| **As 23 tools MCP** (`golmet mcp` dentro do Opencode) | os agentes de IA na sessão | as `gm_*` - a interface nativa da IA (as tools de mutação exigem `confirm=true`) |
| O CLI via shell dentro da sessão | a IA, quando nenhuma tool cobre | os comandos sem equivalente MCP (`init`, `adopt`, `uninstall`, `upgrade`, `tools`) |

Nunca misture as audiências: quando o operador roda um comando, o CLI é a
superfície; quando a IA atua, as tools MCP são - os guardas de mutação
(confirm, dry-run) são aplicados no caminho da IA.

20 commands, um binário. A tabela curta vive no
[README](../../README.pt-br.md#comandos); abaixo o contrato por comando
(flags, entradas/saídas, exit codes):

| Command | Contrato |
| --- | --- |
| `golmet validate [workspace]` | Valida o workspace contra o METHODOLOGY v1 (H1-H10 hard, S1-S5 soft). **Contexto-aware** (§2.3/§9): container → valida a DECLARAÇÃO da org (C1); workspace-produto → a gramática integral; sem `golmet.yaml` → erro claro com os caminhos de init. Flags: `--json` (§11) · `--tolerant`/`--strict` (H4/H7) · `--fix` (recompõe o índice pós-merge). Exit 0 conforme · 1 findings hard · 2 uso/config |
| `golmet init [produto]` | Wizard interativo sem flags (METHODOLOGY §2 - sempre confirma antes de criar; fail-closed em script); `--org` (container de org, declara `versioning: org-repo`, cria o `.gitignore` da org, registra no catálogo global) · `--into <container>` (respeita o modelo de versionamento) · `--yes` · `--plain`. Exit 0 criado/cancelado · 2 erro |
| `golmet install` | Onboarding em um comando: engine + skills `gm-*` + catálogo de MCPs + doctor (o wizard pergunta o perfil `essencial`/`completo` primeiro). Flags: `--engine <id>` (não-interativo exige) · `--profile essencial|completo` · `--mcp csv` · `--yes` · `--plain` · `--json` · `--force` · `--no-banner` |
| `golmet update` | Instala o subset MINIMUM embarcado na zona `.golmet/` do workspace (SHA-256 por skill, DR-008 preservando customizações). **FULL-aware**: com perfil FULL ativo num engine com skills nativas, a instalação MINIMUM é pulada como redundante (exit 0, zona intocada; a detecção lê só os config roots de engine). Flags: `--check` (read-only; com perfil FULL ativo e sem `--base` a zona `.golmet/skills` NÃO é gerida — faltantes/extras/modificados não são drift, os perfis FULL ativos são listados, `--json` traz `zone_managed:false` e o hint é `golmet update --full --engine <id>`) · `--check --full --engine <id>` (ensaio do update FULL pelo mesmo caminho do MCP `gm_update dry_run`: lista o que seria escrito e o que é preservado/conflito (DR-008), não escreve nada; exit 0 — `--check` nunca falha por drift; exige `--engine`; `--force` não tem efeito com `--check` — é ignorado em silêncio, o ensaio nunca escreve) · `--base` (força a instalação do MINIMUM mesmo com FULL ativo — coexistência/herança em org-repo; `--base` + `--full` = erro de uso). Nas raízes de org `org-repo`, acrescenta a exceção `!.golmet/skills/` ao `.gitignore` |
| `golmet status [workspace]` | Dashboard read-only dos estados das entidades (RN/PEND/CR/ADR/Feature/Task/Spec). **Contexto-aware** (§2.3): container → erro claro (product-scoped, exit 2 — o retrato da org fica no doctor); workspace-produto → dashboard completo. `--json` |
| `golmet next [workspace]` | Recomenda a próxima ação (prioridades p1..p9) a partir do estado real. **Contexto-aware** (§2.3): container → erro claro (product-scoped, exit 2); workspace-produto → recomendações. `--json` |
| `golmet doctor [workspace]` | Checks de saúde (S1-S5 + índice + manifest + capacidades + máquina) - contexto-aware: workspace-produto / container de org (checklist de hierarquia §2.3) / config root do engine (o estado INTEGRAL do config como corpo principal). Flags: `--engine <id>` (o check de engine-config) · `--network`/`--no-network` (o smoke do kit.jev é default com key) · `--json` |
| `golmet adopt [workspace]` | Adoção do METHODOLOGY v1 em workspace existente: dry-run classificado primeiro, depois `--apply` determinístico preservando layouts legados. Flags: `--apply` · `--charter-status draft|confirmed` · `--json` |
| `golmet eval` | Verificador determinístico de evals: pontua fixtures (`criteria.yaml`) contra o workspace; escreve o relatório markdown por fixture em `~/.golmet/eval-reports` (retenção de 50). `--json` |
| `golmet tools` | Instalação de ferramentas nativas do kit com verificação de supply-chain (SHA-256 + attestation): `tools install codegraph` (o grafo de código - DR-016) |
| `golmet mcp` | Serve o kit como servidor MCP over stdio - as 23 tools `gm_*` (ver [tools.md](tools.pt-br.md)). Sem flags |
| `golmet index [workspace]` | Recompõe o `golmet.index.json` a partir da prosa (a prosa é canônica; o índice é cache - pós-merge/corrupção). **Contexto-aware** (§2.3): container → no-op informativo (o índice é da gramática de workspace-produto; exit 0, nada é escrito) |
| `golmet pack add <repo>` | Packs L2: `pack add` (clone + overlay) · `pack update <repo>` (sync + overlay, engine obrigatório, nunca descarta acumulação) · `pack publish <origem>` (state packs: commit + push) · `pack list`. Flags por subcomando (ex.: `--engine`, `--yes`) |
| `golmet db drift [workspace]` | A camada de banco (`gm-dba`): compara as entidades do DATA_MODEL contra o snapshot de migrations - drift determinístico |
| `golmet template <alvo>` | Emite o template do kit direto do embed (`agents` → `client-profile` → `operator-profile`). `--out <path>` grava em arquivo. Templates são artefatos de construção: vivem no kit, NUNCA se instalam no config |
| `golmet uninstall` | Remove a estrutura global do Golmet por camadas, com descoberta dinâmica do estado real (manifest + personal.json + engine). Interativo; `--only <csv> --yes` para não-interativo · `--dry-run` · `--json`. O pack é DESELECIONADO por default (o repo remoto nunca é tocado) |
| `golmet upgrade` | Self-update do binário da última release GitHub (SHA-256 verificado). `--check` read-only · rollback via `<bin>.old` · o binário sob gestão npm → orienta `npm update -g golmet-cli` |
| `golmet graph` | O motor deterministico do grafo de conhecimento (T1-T5, ADR-019): grava `graph.json` + HTML self-contained + resumo MD; seletor `--what workflow|pack|docs|all` (combinavel com `+`); `--scope` (delta docs), `--max-nodes`, `--from-json` (grafo congelado), `--json`. Strict SO no registry (exit 1); T1-T4 ausente = aviso + grafo parcial; saida integral ou nada. Exit 0 ok - 1 strict de registry - 2 uso |
| `golmet lint` | Varredura estrutural determinística L1-L15 (+L7-size) sobre o kit/config/packs/workspace - findings com severidade + remediação PT-BR. Exit 0 limpo · 2 com findings · `--json`. A remediação cita o escritor canônico responsável |
| `golmet i18n lint|status|diff|scaffold|config` | A camada de catálogos de locale: `lint` checa todo locale de um dir contra o catálogo EN embarcado (cobertura, paridade de placeholders, parse ICU, marcadores de pt, glossário, staleness — exit 0 sem erros · 1 com erros · warnings são consultivos); `status [locale]` (cobertura %, fallback, staleness); `diff <locale>` (faltantes/stale/órfãs vs o core atual); `scaffold <locale>` (pacote rich de locale: todas as keys do EN como seed + manifest com source_hash + glossário + overrides; recusa sobrescrever sem `--force-confirm` e recusa os locales embarcados); `config` grava a seção de locale do workspace no `golmet.yaml` mais próximo (âncora walk-up), validando o catálogo antes de gravar). Flags: `--dir <path>` (default: `GOLMET_EXTRA_LOCALES_DIR`/`GOLMET_LOCALES_DIR`, depois os packs dos engines instalados) · `--locale <lc>` (lint) · `--json`. Ver [i18n.md](i18n.pt-br.md) |

## Convenções transversais

- **Exit codes**: 0 = ok/cancelado limpo · 1 = findings bloqueantes
  (validate/lint) · 2 = erro de uso/config.
- **`--json`** nos comandos de consulta - o contrato das tools MCP usa os
  mesmos payloads.
- **Wizards interativos** compartilham o padrão de cancelamento:
  ESC/CTRL+C = cancelado limpo (exit 0, nada modificado); a mensagem de
  script/CI só fora de TTY (METHODOLOGY §2).
