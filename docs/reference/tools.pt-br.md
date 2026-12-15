<p align="center"><a href="../../README.md">English</a> | <a href="../../README.pt-br.md">Português (Brasil)</a></p>

# MCP tools reference (`gm_*`)

> **Como esta referência é mantida:** sincronizada com o registro das tools
> (`internal/mcpserve/mcpserve.go`) — o guard de sincronismo do repo quebra
> sem atualizar esta página (um tool nasce/sumo sem estar aqui = falha de
> build). Os payload contracts são os mesmos shapes que os handlers
> devolvem (o param schema é declarado no registro da tool).

## Duas interfaces, um kit

Estas 23 tools são o **caminho da IA**: dentro do Opencode (com `golmet mcp`
registrado), os agentes atuam sobre o kit **por meio dessas tools** - os
guardas (confirm, dry-run) são aplicados nesse caminho. O **caminho humano**
é o CLI no terminal
([commands.pt-br.md](commands.pt-br.md)) - as mesmas operações, desenhadas
para gestão direta.

O servidor MCP (`golmet mcp`) expõe **23 tools** `gm_*` - o mesmo kit que as
skills agentic usam, direto pelo protocolo. Regra transversal de mutação: as
tools de MUTAÇÃO (`gm_update`, `gm_pack_update`, `gm_pack_publish`,
`gm_upgrade`) exigem `confirm=true` - sem o confirm elas falham com a
mensagem explícita ("exige confirm=true; nenhuma alteração foi aplicada") e
o preview lista sem aplicar.

| Tool | Escopo | Contrato |
| --- | --- | --- |
| `gm_validate` | workspace | O payload do `golmet validate` (erros/avisos §11 + contadores + o contexto: container/workspace-produto). Parâmetros: `workspace`, `home`. Read-only |
| `gm_doctor` | workspace + engine | O checklist de saúde + a seção `engine_config` (o estado classificado do config). Parâmetros: `workspace`, `engine` (default opencode), `home`. Read-only |
| `gm_graph` | base de conhecimento (T1-T5) | O payload do `golmet graph` - grafo de conhecimento deterministico (workflow/pack/docs via `what`, combinavel com `+`). Parametros: `workspace`, `projects_root`, `scope`, `out`, `max_nodes`, `from_json`, `what`. Read-only nas fontes; grava os 3 artefatos no destino |
| `gm_lint` | kit/config/packs/workspace | A varredura L1-L15 - findings com severidade + remediação. Parâmetros: `workspace`, `engine`, `home`. Read-only (nunca confirm) |
| `gm_status` | workspace | O dashboard de estados das entidades. Parâmetro: `workspace`. Read-only. Container → erro claro (product-scoped, exit 2) |
| `gm_next` | workspace | A próxima ação recomendada (p1..p9). Parâmetro: `workspace`. Read-only. Container → erro claro (product-scoped, exit 2) |
| `gm_index` | workspace | Recompõe o `golmet.index.json`. Parâmetro: `workspace`. ESCRITA (o índice é kit-gerido). Container → erro claro (product-scoped — o índice é da gramática de workspace-produto) |
| `gm_eval` | skill/fixture | O eval determinístico de uma fixture (`criteria.yaml`). Parâmetros: `fixture_dir`, `workspace`, `home`. Read-only |
| `gm_eval_reports` | evals | Lista os relatórios de eval mais recentes (`~/.golmet/eval-reports`). Read-only |
| `gm_jev_classify` | texto | O classificador Jev (TypeSafe System One) - respostas tipadas com probabilidades calibradas. Parâmetros: `text`, `questions` (JSON). Degradável: sem key/endpoint, erro claro |
| `gm_update` | engine/config | Materializa o conteúdo do kit (essencial/completo + packs). Parâmetros: `home`, `workspace`, `engine`, `force`, `dry_run`, `confirm`. **Mutação - exige `confirm=true`** |
| `gm_pack_update` | pack | Sync + overlay do pack (nunca descarta acumulação). Parâmetros: `source`, `engine`, `confirm`, `dry_run`, `force`, `home`. **Mutação - exige `confirm=true`** |
| `gm_pack_list` | packs | O inventário dos packs instalados (id, kind overlay/state). Read-only |
| `gm_pack_publish` | pack | Sobe a maturidade acumulada do state pack para o repo da organização (o commit do WIP + o push — manual por design, o SEU confirm aplica). Parâmetros: `message`, `confirm`, `pack`, `home`. **Mutação - exige `confirm=true`** (sem confirm: o PREVIEW da subida proposta) |
| `gm_upgrade` | binário | O self-update do binário do kit: `check=true` read-only → `confirm=true` aplica. **Mutação - exige `confirm=true`** (o binário sob gestão npm → orienta `npm update -g golmet-cli`) |
| `gm_i18n_status` | pacotes de locale | O payload do `golmet i18n status` - cobertura, keys em fallback, staleness por locale (embarcados + dir). Parâmetros: `dir`, `locale`, `home`. Read-only |
| `gm_i18n_lint` | pacotes de locale | O gate do `golmet i18n lint` - cobertura, paridade de placeholders, parse ICU, no-leak, glossário, overrides, staleness. Parâmetros: `dir`, `locale`, `home`. Read-only |
| `gm_i18n_diff` | pacote de locale | O payload do `golmet i18n diff` - keys faltantes / stale / órfãs vs o catálogo EN atual. Parâmetros: `locale`, `dir`, `home`. Read-only |
| `gm_i18n_scaffold` | pacote de locale | Escreve o pacote rich de locale (`<locale>.yaml` + manifest + glossário + overrides compartilhado). Parâmetros: `locale`, `dir`, `confirm`, `home`. **Mutação - exige `confirm=true` para sobrescrever pacote existente** |
| `gm_i18n_config` | workspace | Grava a config de locale do workspace - a seção `i18n` no `golmet.yaml` mais próximo (âncora walk-up), validando o catálogo do locale antes de gravar (recusa com remediação). Parâmetros: `locale`, `artifact_locale`, `source`, `confirm`, `home`. **Mutação - exige `confirm=true` para sobrescrever seção existente** |
| `gm_pack_mcp_scaffold` | pack (mcp/) | Cria o esqueleto versionado do server MCP do state pack (`mcp/server.js` + `mcp/server.test.mjs` + 1 tool read-only de exemplo em `mcp/tools/`); roda `node --check` + `node --test` + smoke wire e devolve o resultado. Guardas: server existente OU tool de exemplo já existente exigem `force=true` (as DEMAIS tools do operador ficam intocadas; validação falhou → rollback para o estado anterior); id de pack hostil é recusado (allowlist) antes de qualquer render. Multi-pack: com N>1 packs e `pack` omitido, devolve a lista `{id: path}` - PERGUNTE ao operador. Parâmetros: `pack`, `domain`, `tool_name`, `tool_description`, `force`, `dry_run`, `confirm`, `home`. **Mutação - exige `confirm=true`** (sem confirm com `dry_run=true`: o preview) |
| `gm_pack_mcp_check` | pack (mcp/) | Drift do server MCP de cada state pack contra o skeleton embutido: `ok` \| `desatualizado` \| `mais-novo-que-embedded` (nunca sugerir downgrade) \| `sem-marker` (custom) \| `server-ausente` (sugere scaffold). Default: TODOS os state packs; `pack` filtra um. Parâmetros: `pack`, `home`. Read-only |
| `gm_pack_mcp_upgrade` | pack (mcp/) | Propaga o skeleton embutido regenerando SOMENTE `mcp/server.js` + `mcp/server.test.mjs` - `mcp/tools/**` intocado (tools do operador preservadas). Recusas: server mais novo que a versão embutida NUNCA é rebaixado (downgrade recusado incondicionalmente - force não bypassa); server custom (sem marker) exige `force=true`; sem nenhuma tool em `mcp/tools/` recusa (registry ficaria vazio); validação pós-troca falhou → rollback para o estado anterior. Multi-pack: com N>1 e `pack` omitido, devolve a lista `{id: path}` - PERGUNTE ao operador. Parâmetros: `pack`, `dry_run`, `confirm`, `force`, `home`. **Mutação - exige `confirm=true`** |

> **Nota de migração (allowlist de id)**: ids de pack devem casar `^[a-z0-9][a-z0-9_-]+$` (mín 2 chars) - packs legados com id fora do padrão deixam de carregar no ListState (corrija o pack.yaml ou re-id o pack).

## Convenções transversais

- **Read-only vs mutação**: as tools read-only nunca pedem confirm; as
  tools de MUTAÇÃO sempre (o padrão das 4 listadas).
- **Contexto-aware**: `gm_validate`/`gm_doctor` resolvem o contexto
  (container/workspace-produto/engine-config) pelo dir dado.
- **Degradação**: `gm_jev_classify` degrada com erro claro sem key/endpoint
  (nunca fallback silencioso).
