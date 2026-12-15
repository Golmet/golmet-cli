---
name: gm-pack-mcp-upgrade
description: >-
   Ciclo criar/checar/atualizar o server MCP padrão de state packs a partir do skeleton versionado embutido no kit: check apresenta o drift por pack, scaffold cria o esqueleto (server + testes de wire + tool de exemplo) e upgrade propaga a versão regenerando SOMENTE server.js/server.test.mjs (mcp/tools/** do operador intocado). MULTI-PACK de primeira classe: com N>1 packs e o pack omitido, as tools devolvem a lista {id: path} e a skill PERGUNTA ao operador qual(is) pack(s) tratar — um confirm POR pack; server mais novo que o binário nunca vira downgrade; server custom só com force (decisão humana); não registra no engine nem publica o pack.
requires: [file, glob, grep, ask, shell]
---

# gm-pack-mcp-upgrade — ciclo do server MCP versionado do state pack

Cria, checa e atualiza o server MCP padrão de um state pack (skeleton
versionado do kit — `gm_pack_mcp_scaffold` → `gm_pack_mcp_check` →
`gm_pack_mcp_upgrade`). MULTI-PACK é requisito de primeira classe: o
operador pode ter N packs — NUNCA assuma por omissão. Com N>1 e o pack
omitido, a tool devolve a lista `{id: path}` e VOCÊ PERGUNTA ao operador
qual pack usar antes de qualquer escrita; com 1 pack, flui direto.

## Lê (upstream)

- `<pack>/mcp/server.js` — 1ª linha com o marker `gm-mcp-skeleton: vN`
  (ausente = server custom do operador — upgrade só com force, decisão
  humana)
- Skeleton embutido no binário (`internal/mcpserve/skeleton`, versão do
  marker `vN` reportada pelo check)
- `<pack>/mcp/tools/**` — tools do operador; o upgrade NUNCA toca aqui
- Estado do node (`node -v` ≥ 20) — guardas das tools de escrita

## Gera (downstream)

- `gm_pack_mcp_check` (read-only, default TODOS os state packs): status por
  pack — `ok` | `desatualizado` (upgrade proponível) |
  `mais-novo-que-embedded` (NUNCA sugerir downgrade — o pack está à frente
  do binário) | `sem-marker` (custom) | `server-ausente` (sugere scaffold)
- `gm_pack_mcp_scaffold` (com confirm): `mcp/server.js` + `mcp/server.test.mjs`
  + 1 tool read-only de exemplo em `mcp/tools/` - roda `node --check` +
  `node --test` + smoke wire e devolve o resultado; server OU a própria tool
  de exemplo já existentes exigem `force=true` (falha de validação →
  rollback para o estado anterior)
- `gm_pack_mcp_upgrade` (com confirm): regenera SOMENTE `mcp/server.js` +
  `mcp/server.test.mjs` do template atual - `mcp/tools/**` intocado;
  `dry_run=true` devolve o preview `{files_replaced, tools_preserved}`

## Nunca edita

- `mcp/tools/**` do operador - o upgrade NUNCA toca (só substitui os 2
  arquivos do skeleton; prove por hash quando auditor); o scaffold só
  (re)gera a PRÓPRIA tool de exemplo nomeada no `tool_name` - sem force ela
  é recusada se já existe; as demais tools do operador ficam intocadas
- Server custom (sem marker) sem `force=true` explícito do operador - a
  substituição de server custom é decisão humana (e marker mais novo que a
  versão embutida é downgrade - recusado incondicionalmente)
- O registro no engine - quem registra é o pipeline nativo (`golmet pack mcp
  sync`), não esta skill
- Repos/remotes do pack - esta skill não publica nem versiona nada

## Tools

- `gm_pack_mcp_check`: **sempre o 1º passo** — apresenta o drift por pack
  antes de qualquer pergunta
- `gm_pack_mcp_scaffold`/`gm_pack_mcp_upgrade`: **confirm por pack** — um
  confirm explícito do operador POR pack afetado (N>1 = N confirms);
  `dry_run=true` antes do confirm é o caminho padrão
- `file`/`glob`/`grep`: **allow** — ler `mcp/` do working copy para auditoria
- `ask`: **allow** — qual(is) pack(s) e confirmações (agrupadas por pack)

## Modo de erro

- **N>1 state packs e pack omitido** → a tool devolve a lista `{id: path}`;
  PERGUNTE ao operador e refaça com o param `pack` preenchido.
- **0 state packs** → orientação da tool (`golmet pack add <fonte> --engine
  <id>`); não tente scaffoldar pack inexistente.
- **Node ausente ou < 20** → tool-error com orientação de instalação;
  não contorne a guarda.
- **server-ausente no upgrade** → rode o `gm_pack_mcp_scaffold` primeiro
  (o upgrade não inventa server).
- **Falha de validação pós-escrita** (`node --check`/`node --test`/smoke) →
  o payload traz o finding; corrija o step reportado e re rode o check —
  não re rode o upgrade às cegas.

## Workflow

1. **Check:** rode `gm_pack_mcp_check` (sem filtro — todos os packs) e
   apresente o drift: pack, status, versão atual vs embutida.
2. **Pergunte ao operador qual(is) pack(s) tratar** — nunca assume; N>1 =
   um confirm POR pack na sequência. `mais-novo-que-embedded` → reporte e
   NÃO oferte upgrade (downgrade não existe nesta skill).
3. **Por pack escolhido:**
   - `server-ausente` ou operador quer criar → `gm_pack_mcp_scaffold`
     (domain/tool_name do domínio do pack; valide o padrão
     `<domínio>_<tool>`), `dry_run=true` → confirm → conferir
     `validation.ok`.
   - `desatualizado` ou `sem-marker` (com force autorizado) →
     `gm_pack_mcp_upgrade` com `dry_run=true` (mostre `files_replaced` e
     `tools_preserved`) → confirm → conferir `validation.ok` e que as
     tools preservadas batem com o antes.
4. **Re-valida:** rode `gm_pack_mcp_check` no(s) pack(s) afetado(s) —
   status `ok` esperado.
5. **Relatório:** por pack — old→new version, arquivos substituídos, tools
   preservadas, resultado da bateria (check/test/wire) e pendências (ex.:
   `golmet pack mcp sync` para registrar no engine — fora do escopo aqui).

## Formato de commit

```
feat(pack): skeleton MCP do pack <id> (v1) — server + testes de wire
```

## Casos de borda

- **Pack com server mais novo que o binário** (`v99`) → reporte o estado;
  upgrade aqui rebaixaria a versão — só prossiga se o operador insistir
  explicitamente (e registre a decisão).
- **Operador recusa o confirm** → encerre o passo com o preview exposto e
  nada aplicado (dry_run é seguro por natureza).
- **Falha de smoke em CI do pack** → o skeleton gravou e a bateria falhou:
  o finding do payload é o diagnóstico; corrija antes de registrar no engine.
- **Diversos packs no mesmo estado** → ainda assim UM confirm por pack
  (decisão por working copy, nunca em lote).
