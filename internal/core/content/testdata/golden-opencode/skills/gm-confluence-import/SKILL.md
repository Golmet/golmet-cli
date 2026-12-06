---
name: gm-confluence-import
description: >-
   READ-ONLY import of Confluence pages as markdown snapshots with mandatory provenance (URL, space, page id, version) recorded in <Product>/import/confluence/ in the destination module of the docs workspace, via the Atlassian Remote MCP Server (read tools only). Non-negotiable boundaries: NEVER writes to reverse/ (evidence-governed) nor specs/ (avoids a 2nd source of truth — docs-in-repo is the long-term direction). EXPLICIT operator trigger — never called by other agents (transitory by design: candidate for removal when the migration to docs-in-repo completes). Inputs: page ids or Confluence space + destination module. Outputs: markdown snapshots + batch summary (count, pages, conflicts/errors). T1 foundation: mcp-atlassian. Use when the operator asks for "importar do confluence", "importar páginas do confluence", "snapshot de páginas do confluence" or "puxar páginas do confluence para o módulo".
requires: [file, write, glob, grep, ask, mcp]
degrades: [edit, shell]
---


# gm-confluence-import — Import READ-ONLY do Confluence como snapshots (IMP-007)

Importa páginas do Confluence como **snapshots markdown com proveniência
obrigatória** para `<Produto>/import/confluence/` no módulo de destino do
workspace de docs, via **Atlassian Remote MCP Server** (somente leitura).

**Isto é uma ponte TEMPORÁRIA de baixo risco** (IMP-007, aprovada pelo
operador em 17/11/2026): a direção de longo prazo é documentação baseada em
repositório (docs-em-repo). O Confluence é a fonte da ponte — os snapshots
são material de referência importado, NUNCA especificação.

## Gatilho e transitoriedade (inegociáveis)

- **Gatilho EXPLÍCITO do operador** — a skill nunca é chamada
  automaticamente e **nunca é invocada por outros agents** (nenhum
  orchestrator/primary a lista; sem aresta de delegação no registry.yaml).
- **Transitoriedade por design**: quando a migração para docs-em-repo
  completar, esta skill é candidata a REMOÇÃO — registrar IMP de remoção no
  gm-workflow-improver; os snapshots já importados permanecem como material
  de referência versionado no repo.

## Fronteiras inegociáveis

1. **NUNCA escreve em `reverse/`** — camada evidence-governed da engenharia
   reversa (gm-reverse-orchestrator); conteúdo do Confluence não é evidência
   de código.
2. **NUNCA escreve em `specs/`** — evita criar 2ª fonte de verdade; a
   especificação vive no repo e nas RNs.
3. **Único destino válido**: `<Produto>/import/confluence/` no módulo de
   destino — qualquer caminho fora disso é bloqueado (ver Passo 5).
4. **Somente leitura no Confluence** — nenhuma tool de escrita no fluxo
   (P-05 da fundação mcp-atlassian).
5. **Proveniência obrigatória** — snapshot sem URL, space, page id e versão
   é inválido e não é gravado (P-03).

## Diferenciação

| Skill | Faz | Direção |
|-------|-----|---------|
| `gm-confluence-import` (esta) | Snapshots markdown de páginas do Confluence em `<Produto>/import/confluence/` | Confluence → workspace (ponte read-only) |
| `gm-reverse` / `gm-reverse-orchestrator` | Extrai specs/evidências de CÓDIGO e banco para `reverse/` | Código → specs (evidence-governed) |
| `gm-ui-capture` | Golden master de UI runtime para `reverse/ui/` | Sistema runtime → reverse |
| `gm-mcp-confluence-setup` | Infraestrutura do MCP Atlassian (pré-requisito desta skill) | setup — sem import |

## Lê (upstream)

- `packs/<org>/domains/mcp-atlassian/KNOWLEDGE.md` — **fonte canônica**
  dos critérios (P-01..P-06, armadilhas, modelo pages/spaces, conversão
  storage→markdown)
- Pedido do operador: **page ids OU space (+ filtro CQL opcional) + módulo
  de destino** (`<Produto>`)
- Catálogo de tools MCP da sessão — schema autoritativo das tools de
  leitura (`read_confluence`, `search_confluence`)
- Estrutura do workspace de docs — glob dos produtos (`<Produto>/`) para
  resolver o módulo de destino

## Gera (downstream)

- `<Produto>/import/confluence/<pageId>-v<versao>-<slug>.md` — snapshot por
  página (front matter de proveniência + corpo markdown)
- `<Produto>/import/confluence/IMPORT_<AAAA-MM-DD-HHmmss>.md` — resumo do
  lote (quantidade solicitada/importada/skipped/com erro, tabela por
  página, conflitos, aviso de transitoriedade)

## Nunca edita

- `reverse/**` e `specs/**` do módulo — bloqueio absoluto (fronteiras 1 e 2)
- Qualquer caminho fora de `<Produto>/import/confluence/` do módulo destino
- O próprio Confluence — nenhuma tool de escrita (`write_confluence`,
  `manage_jira`, `delete_jira`) no fluxo
- Componentes do workflow (registry, agents, skills) e código de aplicações
- Snapshots já gravados — re-import de mesma versão NÃO sobrescreve
  (idempotência por page id + versão); versão nova cria snapshot novo

## Tools disponíveis

- Tools MCP de leitura do Confluence (`read_confluence`, `search_confluence`)
  — **guard de disponibilidade**: confirme no catálogo da sessão (P-02);
  indisponíveis → ABORTA apontando `gm-mcp-confluence-setup` (pré-requisito;
  nunca pedir token no chat como workaround — P-01)
- `glob` / `grep` (resolver produto/destino; checar snapshots existentes)
- `file` / `write` (restritos a `<Produto>/import/confluence/**`)
- `ask` (módulo ambíguo, teto de space, decisões de lote)

> **Escopo de tools:** toda tool citada tem guard de disponibilidade com
> caminho alternativo — a skill nunca direciona para uma call indisponível.

## Modo de erro

- **`continue` no lote** — falha de página (permissão P-06, 404, conteúdo
  vazio) NÃO bloqueia o lote: registra no resumo e segue para a próxima.
- **`strict` nas fronteiras** — pedido que resulte em escrita fora de
  `<Produto>/import/confluence/` (inclusive reverse/ e specs/) ABORTA o
  item com explicação; insistência do operador = abortar o lote inteiro e
  citar esta seção.
- **Sem MCP configurado: ABORTA** — instruía `gm-mcp-confluence-setup`;
  nunca pedir API token no chat (P-01).

## Algoritmo

### Passo 1 — Validar gatilho e entrada

1. Confirme que o pedido é EXPLÍCITO do operador nesta sessão (nunca por
   outro agent; sem auto-trigger).
2. Colete os inputs: (a) lista de page ids **OU** space key (+ filtro CQL
   opcional) e (b) módulo de destino `<Produto>`.
3. Resolva `<Produto>` com glob no workspace de docs (diretórios de
   produto). Ambíguo/inexistente → `ask` com os candidatos detectados.
   Nunca assuma destino por omissão.

### Passo 2 — Verificar MCP (guard de disponibilidade)

1. Confirme no catálogo da sessão as tools de leitura
   (`read_confluence`/`search_confluence`) e leia o inputSchema delas
   (autoritativo — P-02).
2. Ausentes → ABORTA com instrução: rodar `gm-mcp-confluence-setup`
   (server `atlassian` + OAuth + reinício do engine). Nada é gravado.

### Passo 3 — Resolver o lote de páginas

1. **Por page ids**: leia cada página diretamente (Passo 4).
2. **Por space**: `search_confluence` com CQL
   `space = "<SPACEKEY>"` (+ filtro do operador), `limit` explícito.
   Space inteiro SEM teto aprovado → `ask` um teto (ex: N páginas mais
   recentes por `order by lastmodified`); pagina os resultados até o teto.
   Nunca importar space inteiro sem teto aprovado.

### Passo 4 — Ler e converter cada página

Para cada página do lote:

1. Leia com `read_confluence` (page id + cloudId do site).
2. **Corpo**: se a tool retorna markdown, use como corpo. Se retorna
   storage (XHTML): converta HTML→markdown (pandoc `html→gfm` se
   disponível — verifique; indisponível → preserve o HTML em bloco
   ```` ```html ```` dentro do markdown com nota de conversão).
3. **Macros/elementos não representáveis** (ex: `ac:structured-macro`,
   expand, embeds): preserve em bloco marcado
   (`<!-- confluence-macro: <nome> -->` + conteúdo bruto) com linha de
   aviso — **nunca descarte silenciosamente** (P-04).
4. **Proveniência** (obrigatória — P-03): URL canônica
   (`https://<site>.atlassian.net/wiki/spaces/<SPACEKEY>/pages/<pageId>/...`),
   space key/spaceId, page id, título, `version.number`,
   `version.createdAt`.
5. Falha de leitura (permissão/404) → status `erro` no resumo (P-06 — sem
   loop de retentativa) e siga.

### Passo 5 — Guardas de escrita (fronteiras)

1. Resolva o caminho absoluto: `<workspace>/<Produto>/import/confluence/`.
2. Valide: o caminho resolvido ESTÁ sob `import/confluence/` do produto e
   NÃO contém segmento `reverse` ou `specs` em nenhuma parte. Violação →
   ABORTA o item (Modo de erro — strict).
3. Crie `<Produto>/import/confluence/` se ausente (é o único diretório que
   esta skill pode criar).

### Passo 6 — Idempotência

1. `glob` de `<Produto>/import/confluence/<pageId>-v*.md`.
2. Mesmo `pageId` + mesma `versao` já existe → **skip** (registre no
   resumo; NÃO sobrescreve).
3. Mesmo `pageId`, versão MAIS NOVA → snapshot novo `-v<N>` (o anterior
   permanece; registre no resumo como `atualizado`).

### Passo 7 — Gravar snapshot

Escreva `<pageId>-v<versao>-<slug-do-titulo>.md` com o template abaixo.
Front matter incompleto → NÃO grave (P-03; trate como erro no resumo).

### Passo 8 — Resumo do lote

Grave `IMPORT_<AAAA-MM-DD-HHmmss>.md` (template abaixo): quantidades,
tabela por página (id, título, versão, status, motivo), conflitos (título
alterado, permissão negada, macro preservada), e o **aviso de transitoriedade**
— fonte temporária; docs-em-repo é a verdade de longo prazo. Reporte o
resumo ao operador no chat.

## Template de saída — snapshot (`<pageId>-v<versao>-<slug>.md`)

```markdown
---
proveniencia:
  fonte: confluence
  url: https://<site>.atlassian.net/wiki/spaces/<SPACEKEY>/pages/<pageId>/<Titulo>
  site: <site>.atlassian.net
  space: <SPACEKEY>
  page_id: "<pageId>"
  titulo: <título da página>
  versao: <version.number>
  versao_criada_em: <version.createdAt ISO-8601>
  importado_em: <AAAA-MM-DDTHH:mm:ssZ>
  import_por: gm-confluence-import (IMP-007)
status: current
---

# <Título>

<corpo markdown convertido>

<!-- notas de conversão (se houver): macros preservadas abaixo — não
representáveis em markdown (fundação mcp-atlassian P-04) -->
```

## Template de saída — resumo do lote (`IMPORT_<AAAA-MM-DD-HHmmss>.md`)

```markdown
# Import Confluence — <Produto> — <AAAA-MM-DD HH:mm:ss>

> ⚠️ **Ponte temporária (IMP-007)**: snapshots do Confluence são material de
> referência importado — a verdade de longo prazo é a documentação no repo
> (docs-em-repo). Nenhum snapshot é especificação.

- **Solicitado**: N páginas (page ids | space <SPACEKEY> + filtro)
- **Importadas**: N · **Skipped** (já existia id+versão): N · **Erros**: N

| Page id | Título | Versão | Status | Motivo |
|---------|--------|--------|--------|--------|
| <id> | <título> | v<n> | importada | — |
| <id> | <título> | v<n> | skipped | snapshot v<n> já existia |
| <id> | <título> | v<n> | erro | permissão negada (P-06) |

## Conflitos/observações
- <título alterado · macro preservada em bloco · space sem teto aprovado · ...>
```

## Formato de commit

```
chore(import): snapshot confluence <Produto> (<N> páginas)
```

## Casos de Borda

- **Módulo destino ambíguo/inexistente**: `ask` com os produtos detectados
  por glob — nunca assumir por omissão.
- **Página inacessível ao usuário autorizado (P-06)**: estado legítimo —
  status `erro` no resumo, sem loop de retentativa.
- **Space inteiro sem teto**: exigir teto aprovado via `ask` antes de
  paginar — nunca importar sem limite explícito.
- **Tool retorna ADF (`atlas_doc_format`)**: JSON proprietário — converter
  com marcação de conversão aproximada e nota no resumo; se não confiável,
  preserve o JSON em bloco com aviso (P-04).
- **pandoc indisponível**: preserve o HTML/storage em bloco ```` ```html ````
  com nota de conversão — nunca falhar o lote por falta de ferramenta local.
- **Múltiplos sites Atlassian**: confirme o cloudId do site alvo com o
  operador; anote o site na proveniência.
- **Página deletada na fonte após import anterior**: o snapshot existente
  permanece; novo read falha com status `erro` (404) no resumo — snapshot
  nunca é apagado por esta skill.
- **Re-import com versão mais nova**: snapshot `-v<N+1>` novo; anterior
  preservado; resumo marca `atualizado`.
- **Operador pede escrever em specs/reverse**: recuse citando as Fronteiras
  inegociáveis; alternativa válida: snapshot em `import/confluence/` +
  sugestão de promoção manual do conteúdo por RN/CR no fluxo normal.
- **Migração para docs-em-repo completada**: registrar IMP de remoção desta
  skill no gm-workflow-improver (transitoriedade por design).
