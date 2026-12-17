<p align="center"><a href="i18n-agents-and-language.md">English</a> | <a href="i18n-agents-and-language.pt-br.md">Português (Brasil)</a></p>

# Idioma na abordagem agêntica (agentes, subagentes e skills)

Além do CLI, o Golmet conversa com você por agentes (`gm-req`, `gm-doc`, `gm-dev`…), que delegam a subagentes e rodam skills. Este guia explica **como o idioma funciona aí**, o que é garantido, como configurar e o que fazer quando um agente "escorrega" para outro idioma. Para o CLI em si, veja [Usar e trocar de idioma](i18n-use-and-switch-language.pt-br.md).

## A ideia central

- As **skills, agents e subagents são escritos em inglês**, num único corpo. Nunca existe uma cópia traduzida: duas fontes de verdade foram testadas e reprovadas em experimento (o idioma vazava, e mais quanto mais distante do português: es ≈2×, de ≈7×, ja ≈7,5× mais células com vazamento).
- O idioma da **sua experiência** (conversa e documentos gerados) é garantido **no prompt**, com um pequeno reforço (~150 tokens), não traduzindo conteúdo.
- Resultado medido: com o corpo em inglês e os reforços R1 e R2, as 8 células de japonês do experimento 4 ficaram 100% no idioma alvo (40/40 turnos).

## Os dois idiomas independentes

| O que | Governa | De onde vem |
|---|---|---|
| **Conversa** | o que o agente e o CLI falam com você | `--locale` > `GOLMET_LOCALE` > `i18n.locale` no `golmet.yaml` > SO > `en` |
| **Documentos gerados (artefatos)** | `REQUIREMENTS`, specs, delivery, reverse, vistas do cliente | o idioma indicado no prompt da tarefa (`Artifact language = {idioma}`); o padrão do workspace é `i18n.artifact_locale` no `golmet.yaml`; sem nenhum dos dois, o agente usa o idioma da sessão |

Por padrão, os dois colapsam num valor. Caso típico de equipe: você conversa em português e o produto entrega documentos em japonês.

## Como configurar

```bash
golmet i18n config --locale pt-BR --artifact-locale ja
```

Isso grava `i18n.locale` (conversa) e `i18n.artifact_locale` (padrão dos artefatos) no `golmet.yaml`. O `artifact_locale` é o idioma padrão declarado para artefatos: a tool o descreve como o valor que semeia a linha `Artifact language` (R2) quando o delegador não especifica, e um idioma pedido na solicitação vence o padrão. Hoje o engine apenas grava e reporta esse valor; os agentes seguem a linha `Artifact language` do prompt e, na ausência dela, o idioma da sessão.

Também dá para pedir ao próprio agente: ele usa as tools MCP abaixo, com as mesmas validações do CLI.

| Tool MCP | Faz | Observação |
|---|---|---|
| `gm_i18n_status` | cobertura e fallback dos idiomas | leitura |
| `gm_i18n_lint` | valida catálogos | leitura |
| `gm_i18n_diff` | o que falta/mudou em um idioma (`locale` obrigatório) | leitura |
| `gm_i18n_scaffold` | cria o pacote de um idioma novo | `confirm=true` só para sobrescrever um idioma existente (os embarcados en e pt-BR são sempre recusados) |
| `gm_i18n_config` | grava o idioma no `golmet.yaml` | `confirm=true` só para sobrescrever uma seção `i18n` existente |

## O que os agentes fazem por você

Os agentes de desenvolvimento trazem a obrigação de **produzir todo artefato no idioma indicado no prompt da tarefa** (linha `Artifact language = {idioma}`); sem essa linha, usam o idioma da sessão. Nos executores (`gm-dev-backend`, `gm-dev-frontend`, `gm-dev-qa`, `gm-dev-reviewer`) a regra se chama "Artifact language"; no `gm-dev`, que delega a eles, chama-se "Artifact locale" e exige os reforços abaixo em todo prompt de executor. O `golmet lint`, no repositório do kit, tem o check **L14** (erro), que falha se o marcador for removido de qualquer um dos cinco — é o cinto de segurança contra uma refatoração apagar a regra sem ninguém perceber.

## Se você monta prompts ou subagentes (os reforços)

Ao delegar uma execução em idioma que não seja o padrão, o prompt do executor leva:

- **R1 — lembrete no fim:** a **última linha** do prompt, no idioma alvo: "responda sempre em {idioma}; os arquivos gravados também são 100% em {idioma}: títulos, seções, rótulos e conteúdo".
- **R2 — locale explícito:** no bloco de regras, antes do lembrete: `Artifact language = {idioma}`.
- **R4 — exemplo de prosa (opcional, recomendado):** um parágrafo-modelo no idioma alvo mais o alerta de determinantes (ex.: espanhol: «el/un/una/los/las — nunca o/a/os/as»). Obrigatório para línguas latinas próximas do português (es, it).

Regras:
- **Subagentes herdam os reforços.** Delegar sem R1/R2 foi a falha nº 1 medida: o subagente voltava a escrever em português.
- **Nunca edite o corpo de uma skill para mudar de idioma.** O reforço vive no prompt.
- Esses reforços estão descritos numa norma do pack da organização (`i18n-executor-prompts`), que é conhecimento interno da org, não parte do kit público.

## O que nunca muda de idioma

Comandos, flags, IDs (`RN-`, `CR-`, `ADR-`…), nomes de skills, agents e tools, caminhos de arquivo, nomes de tabela/coluna e códigos HTTP. Citá-los no original não é "deriva": é o esperado.

## Como criar um idioma com ajuda de IA

A skill `gm-i18n-locale` conduz o ciclo inteiro para um idioma da interface: `scaffold` → tradução chave a chave (preservando placeholders, sem traduzir flags e IDs, usando o glossário) → `lint` → gravação no pack. **Quem gera não é quem revisa**: um revisor distinto, de preferência nativo, marca `reviewed: true`. Passo a passo manual: [Criar um novo idioma](i18n-create-a-locale.pt-br.md).

## Limites conhecidos

- O detector automático de idioma **não distingue bem es/it de português**. "100% no detector" não prova nada nesses idiomas: a conferência usa marcadores léxicos e revisão humana.
- O reforço de idioma **não impede** um agente de inventar uma ferramenta que não existe; isso é tratado à parte.
- Um comando para gerar o bloco de reforços automaticamente (`golmet i18n block`) estava no desenho, mas **não existe**. Hoje o bloco é escrito no prompt.
- Artefatos antigos em português continuam válidos: os leitores aceitam o padrão antigo (pt) e o novo (en) sem "corrigir" o histórico.

## Problemas comuns

| Problema | Causa provável | Solução |
|---|---|---|
| Documentos saem em português apesar do `artifact_locale` | a tarefa foi delegada sem R1/R2, ou o `artifact_locale` não está no `golmet.yaml` do produto | confira com `golmet i18n status`; inclua `Artifact language = {idioma}` e o lembrete final no prompt |
| O agente responde em outro idioma que não o da conversa | `GOLMET_LOCALE` ou `--locale` sobrescrevendo o `golmet.yaml` | veja a ordem de precedência acima |
| Subagente responde em português | prompt sem os reforços | reforce R1+R2 no prompt de delegação |
| Em espanhol/italiano surgem "o/a/os/as" | vazamento de português | use R4 e revise por marcadores léxicos |
| `i18n config` recusa o idioma | sem catálogo disponível | instale o pack ou [crie o idioma](i18n-create-a-locale.pt-br.md) |
