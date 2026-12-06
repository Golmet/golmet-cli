---
name: gm-mcp-confluence-setup
description: >-
   Official Atlassian MCP configuration wizard in OpenCode — REMOTE server (Streamable HTTP at https://mcp.atlassian.com/v2/mcp, v2 officially recommended; legacy v1 /v1/sse) with OAuth 2.1 browser (tokens outside the config — NEVER ask for the API token in chat), installation via CLI `opencode mcp add --global` (V2 format, preserves the existing config), sign-in via the TUI /mcps and a read-only smoke test (search_confluence with simple CQL or read_confluence of a known page). Exposes the Confluence tools (read_confluence, search_confluence, write_confluence) and the Jira tools. Idempotent, executed on demand; natural consumer: gm-confluence-import. Use when the user asks for "configurar MCP Confluence", "setup atlassian mcp", "mcp confluence", "conectar confluence ao opencode" or "configurar atlassian mcp".
requires: [file, edit, glob, grep, shell, ask]
---


# gm-mcp-confluence-setup — Wizard de configuração do MCP oficial da Atlassian

Integra o MCP **remoto oficial da Atlassian** (`https://mcp.atlassian.com/v2/mcp`,
Streamable HTTP) ao OpenCode com **OAuth 2.1 browser** — zero segredo
gerenciado pelo usuário. Dá ao workflow acesso de leitura/escrita ao
Confluence e ao Jira conforme as permissões do usuário autorizado.
Consumidor natural no workflow: `gm-confluence-import` (import READ-ONLY de
páginas como snapshots — IMP-007).

Fundação knowledge-first:
`packs/<org>/domains/mcp-atlassian/KNOWLEDGE.md` (v1.0.0) — leia antes
de operar; contém os princípios (P-01..P-06), armadilhas e o modelo de
dados da Confluence Cloud (pesquisado em 2026-11-17).

- Idempotente: pode ser reexecutado a qualquer momento — passos já
  satisfeitos são apenas confirmados.
- Escopo padrão: **GLOBAL** (`~/.config/opencode`), convenção das skills
  irmãs de MCP setup. Escopo projeto só sob pedido explícito.

## Por que remote OAuth (e não API token)

| Opção | Veredito | Motivo |
|-------|----------|--------|
| Remote `https://mcp.atlassian.com/v2/mcp` + OAuth 2.1 browser | ✅ **padrão** | Server oficial v2 (mais tools/produtos); tokens fora da config, refresh gerenciado pelo cliente MCP; ações respeitam os access controls do usuário |
| Bearer token OAuth 2.1 via header (cliente manual) | ❌ não padrão no OpenCode | Modo documentado para clientes manuais FORA do OpenCode; no OpenCode a auth é pelo /mcps — bearer exigiria segredo em config |
| API token Atlassian (email + token, Basic auth na REST API) | ❌ nunca | Segredo em disco/chat; viola P-01 da fundação mcp-atlassian |

## Lê (upstream)

- `packs/<org>/domains/mcp-atlassian/KNOWLEDGE.md` — base do domínio
  (versão >= 1.0.0)
- Saída de `opencode mcp list` — server `atlassian` já existe? Autenticado?
- `~/.config/opencode/opencode.jsonc` — entrada `mcp.servers.atlassian`
  (V2) e eventuais entradas legadas V1 flat (`mcp.<nome>`) para checar
  duplicidade

## Gera (downstream)

- Entrada `mcp.servers.atlassian` no opencode.jsonc global (via CLI
  `opencode mcp add` — preserva config existente)
- Credenciais OAuth gerenciadas pelo OpenCode (fora da config, sem arquivo
  escrito por esta skill)
- Seção `<!-- atlassian-mcp -->` no `AGENTS.md` do projeto (opcional —
  quando o projeto consome páginas do Confluence e quer documentar as
  tools de leitura)

## Nunca edita

- Código de aplicações
- Entradas `mcp` de outros servers (azure-devops, playwright, figma,
  postgres, sqlite, codebase-memory-mcp, hostinger, cloudflare) —
  adiciona/ajusta SOMENTE o bloco `atlassian`
- **NENHUM arquivo com token/credencial** — proibido escrever API token
  Atlassian ou credenciais OAuth em opencode.json(c), .env, docs, scripts,
  git. No modo remote não há token em disco; nunca imprimir, logar ou
  comitar credencial
- Config do OpenCode escrita à mão quando o CLI resolve — usar
  `opencode mcp add`, não editar `mcp.servers` manualmente

## 1. Pré-requisitos

- **OpenCode V2** (CLI `opencode mcp` disponível)
- **Conta Atlassian Cloud** com acesso ao site que hospeda o Confluence
  (o login OAuth é feito no browser — id.atlassian.com)
- **Rede** para `https://mcp.atlassian.com` e para o fluxo OAuth
- **Reinício do OpenCode** após instalar o server — config não é
  hot-reloaded

## 2. Verificar estado atual (idempotência)

```powershell
opencode mcp list
```

Interprete o estado:

| Estado | Ação |
|--------|------|
| `atlassian` não aparece | Instalar (Passo 3) |
| `⚠ atlassian  needs authentication` | Server instalado — pular para o Passo 4 (sign-in) |
| `✓ atlassian  connected` | Tudo pronto — rodar só o smoke test (Passo 5) para confirmar |

Checagem de duplicidade (V2 vs legado V1 no mesmo arquivo): se existir
`mcp.servers.atlassian` **E** `mcp.atlassian` no
`~/.config/opencode/opencode.jsonc`, manter UMA só (preferir a V2 do CLI) —
server duplicado deixa o estado ambíguo no `/mcps`.

## 3. Instalar o server (global — padrão)

```powershell
opencode mcp add atlassian --global --url https://mcp.atlassian.com/v2/mcp
```

- **v2 é a URL recomendada oficialmente para novos setups** — não usar
  `/v1/sse` em setup novo (P-01/AP-02 da fundação).
- Grava `mcp.servers.atlassian` no opencode.jsonc global (formato V2) e
  coexiste com entradas legadas V1 flat sem conflito.
- Timeout no add → verificar conectividade com `https://mcp.atlassian.com`
  antes de insistir.
- Escopo project-local (mesmo comando sem `--global`, na raiz do projeto)
  só se o operador pedir explicitamente.

## 4. Autenticação OAuth (sem token — nunca no chat)

1. **Confirme o estado esperado pós-add**: `opencode mcp list` mostra
   `⚠ atlassian  needs authentication` — normal, não é erro.
2. **Sign-in pelo TUI (interativo, na sessão do operador):**
   `/mcps` → selecionar `atlassian` → autorizar no browser (login
   id.atlassian.com; consent OAuth 2.1 da Atlassian).
3. **Estado final esperado**: `✓ atlassian  connected` no `/mcps` e no
   `opencode mcp list`.

> ⚠️ **NUNCA rodar `opencode mcp auth atlassian` via shell tool** — o link
> de autorização pode ficar oculto em output de background process e o
> fluxo OAuth não completa. Sempre instruir o `/mcps` interativo do TUI.

- Tokens ficam fora da config: o OpenCode armazena as credenciais e faz o
  refresh. Zero segredo em disco gerenciado pelo usuário.
- As ações do MCP respeitam os access controls do usuário autorizado —
  autorize com a conta que tem acesso ao Confluence alvo.
- Refazer login/trocar de conta: `opencode mcp logout atlassian` e repetir
  o sign-in pelo `/mcps`.

## 5. Smoke test (validação final — READ-ONLY)

Após **reiniciar o OpenCode** (tools `read_confluence`/`search_confluence`
no catálogo da sessão), UMA chamada de leitura — só reportar sucesso com:

- `search_confluence` com CQL simples e limit baixo:

  ```json
  { "cloudId": "<cloudId do site>", "query": "space = \"<SPACEKEY>\" order by lastmodified", "limit": 5 }
  ```

  **OU** `read_confluence` de uma página conhecida (page id do site).
  Esperado: conteúdo/resultado retornado = integração OK.

- O schema das tools na sessão é AUTORITATIVO — confira os parâmetros
  (`cloudId`, `query`, `limit`) no inputSchema antes de chamar (P-02 da
  fundação); a v2 pode expor mais tools que a v1.

Nunca usar tool de escrita (`write_confluence`, `manage_jira`,
`delete_jira`) no smoke test (P-05).

## 6. Relatar estado final

Checklist de fechamento do wizard:

- [ ] `mcp.servers.atlassian` no opencode.jsonc global — demais servers intactos
- [ ] Sem duplicidade V1/V2 do server `atlassian`
- [ ] `✓ atlassian  connected` (OAuth via /mcps)
- [ ] Smoke test read-only OK (search_confluence OU read_confluence)
- [ ] **Reinício do OpenCode pendente?** — config não é hot-reloaded
- [ ] (Opcional) seção `<!-- atlassian-mcp -->` no AGENTS.md do projeto que
      consome páginas do Confluence, listando as tools de leitura

## Tools disponíveis

| Ferramenta | Leitura | Uso |
|------------|---------|-----|
| `read_confluence` | ✅ | Lê página/space do Confluence — base do import read-only (gm-confluence-import) |
| `search_confluence` | ✅ | Busca CQL (query + limit) — resolução de lote por space |
| `write_confluence` | ❌ no workflow | Escrita — NÃO pertence ao fluxo de import (P-05) |

- Todas as tools exigem **cloudId**; spaces são referenciados por
  **spaceId numérico** (CQL aceita space key).
- O schema retornado pelo server é autoritativo — as shapes vêm daqui,
  nunca de memória. Ferramenta indisponível na sessão → caminho alternativo
  é completar o setup (Passo 3-4) e reiniciar; nunca chamar tool fora do
  catálogo.

## Troubleshooting

| Erro | Causa | Solução |
|------|-------|---------|
| `needs authentication` persistente | Fluxo OAuth não completado | Refazer sign-in via `/mcps`; se falhar, `opencode mcp logout atlassian` e logar de novo |
| Server duplicado/ambíguo no /mcps | Entrada V2 (`mcp.servers.atlassian`) E V1 flat (`mcp.atlassian`) no mesmo arquivo | Manter UMA só (preferir a V2) |
| Timeout no `mcp add` | Sem rota para o server | Verificar conectividade com `https://mcp.atlassian.com` (proxy corporativo → `HTTPS_PROXY`) |
| Tools `*_confluence` não aparecem | Sem reinício do OpenCode ou server desabilitado | Reiniciar o OpenCode; conferir `mcp.servers.atlassian` |
| 401/403 nas tools | Sessão OAuth expirada OU usuário sem acesso ao espaço/página (P-06 — estado legítimo) | Logout + sign-in; se persistir, a permissão é do usuário/space — não é falha de setup |
| Ferramenta retorna 404 de página | page id de outro site/cloudId | Conferir o cloudId do site alvo (múltiplos sites = múltiplos cloudIds) |

## Modo de erro

- **OAuth não completa (browser falha): ABORTAR e reportar** — nunca pedir
  para o operador COLAR token no chat com workaround; orientar logout +
  novo sign-in.
- **Operador tenta colar API token no chat/arquivo: recusar e orientar** —
  no modo remote não existe token a colar (P-01; AP-01 da fundação).
- **Server `atlassian` já existente:** idempotente — apenas validar estado
  (autenticação + smoke test); nunca duplicar a entrada.
- **opencode.jsonc corrompido (JSON inválido): abortar e reportar** — nunca
  reescrever o config por conta própria; pedir correção ao operador.
- Falha no smoke test: seguir a tabela de Troubleshooting; se persistir,
  reportar o erro exato (mensagem da tool).

## Casos de borda

- **Legado v1 (`/v1/sse`):** só em compatibilidade com cliente que não
  suporta v2 — setups novos usam `/v2/mcp` (recomendação oficial).
  Conexões v1 existentes passam a expor tools v2 automaticamente.
- **Bearer OAuth 2.1 (cliente manual):** modo documentado pela Atlassian
  para clientes FORA do OpenCode (header `Authorization`) — fora do escopo
  deste wizard; nunca introduzir bearer/token no opencode.jsonc.
- **Troca de conta/site Atlassian:** `opencode mcp logout atlassian` +
  novo sign-in com a conta do site alvo — não criar segunda entrada MCP;
  múltiplos sites = cloudIds distintos na mesma conexão.
- **Proxy corporativo:** o transporte remoto respeita `HTTPS_PROXY`;
  configurar env var de usuário se a rede exigir.
- **CI/automação sem browser:** fora de escopo deste wizard (OAuth precisa
  de browser).
- **MFA/política da org:** o consent pode exigir MFA/SSO da organização —
  passo do operador no browser; a skill apenas aguarda o estado
  `connected`.

## Formato de commit sugerido

`feat(skills): add gm-mcp-confluence-setup (MCP Atlassian remote OAuth 2.1)`
