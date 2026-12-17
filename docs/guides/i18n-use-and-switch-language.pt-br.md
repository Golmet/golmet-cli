<p align="center"><a href="i18n-use-and-switch-language.md">English</a> | <a href="i18n-use-and-switch-language.pt-br.md">Português (Brasil)</a></p>

# Usar o Golmet no seu idioma (e trocar de idioma)

O Golmet fala o seu idioma: mensagens, ajuda e conversa do CLI saem no idioma escolhido. Este guia mostra como ver os idiomas disponíveis, como trocar (por comando, pela máquina ou por projeto) e como saber qual está valendo.

Vêm no binário: **inglês (`en`)** e **português do Brasil (`pt-BR`)**. Outros idiomas (`es`, `de`, `ja`…) vêm de um pack instalado ou de uma pasta sua. Para criar um, veja [Criar um novo idioma](i18n-create-a-locale.pt-br.md). Referência completa: [`golmet i18n`](../reference/i18n.pt-br.md).

## Como o Golmet decide o idioma

Usa o **primeiro** que encontrar:

| Prioridade | Fonte | Escopo |
|---|---|---|
| 1 | `--locale <idioma>` | só aquele comando |
| 2 | variável `GOLMET_LOCALE` | sua máquina/terminal |
| 3 | `i18n.locale` no `golmet.yaml` | o projeto ou a organização |
| 4 | idioma do sistema operacional (`LC_ALL`/`LANG`) | sua máquina |
| 5 | `en` | padrão final |

Frase sem tradução no idioma escolhido aparece em inglês. Nunca quebra.

## Passo a passo

**1. Ver os idiomas disponíveis**

```bash
golmet i18n status
```

`embedded` = vem no binário; `rich` = veio de um pack ou pasta.

**2. Trocar só neste comando**

```bash
golmet --locale pt-BR doctor
```

**3. Trocar na máquina inteira**

```powershell
# Windows (PowerShell)
setx GOLMET_LOCALE pt-BR        # novos terminais
$env:GOLMET_LOCALE = "pt-BR"    # só este terminal
```

```bash
# macOS / Linux (ponha no ~/.bashrc ou ~/.zshrc para fixar)
export GOLMET_LOCALE=pt-BR
```

**4. Fixar em um projeto ou organização**

```bash
golmet i18n config --locale pt-BR
```

Grava `i18n.locale` no `golmet.yaml` mais próximo e **valida antes**: só aceita idioma com catálogo disponível. Em uma organização (`container: true`) vira o padrão de todos os produtos; um produto pode ter o seu próprio idioma e, sem ele, herda o da organização.

| Opção | Para que serve |
|---|---|
| `--artifact-locale <idioma>` | idioma padrão dos documentos gerados, separado da interface |
| `--source <pasta>` | pasta extra de catálogos (relativa ao projeto) |
| `--confirm` | necessário para alterar uma seção `i18n` existente |
| `--clear` | remove a seção e volta ao automático (exige `--confirm`) |

## Dicas

- Idioma da interface (`i18n.locale`) e dos documentos (`--artifact-locale`) são independentes.
- Pelo agente (MCP): `gm_i18n_status`, `gm_i18n_lint`, `gm_i18n_diff`, `gm_i18n_scaffold` e `gm_i18n_config`. `scaffold` e `config` exigem `confirm=true`.
- Comandos, flags, IDs e nomes de tools nunca são traduzidos.

## Problemas comuns

| Problema | Causa | Solução |
|---|---|---|
| `i18n config` recusa o idioma | sem catálogo disponível | instale o pack (`golmet pack update`) ou [crie o idioma](i18n-create-a-locale.pt-br.md) |
| `i18n config` recusa gravar | já existe seção `i18n` | repita com `--confirm` |
| Troquei a variável e nada mudou | `--locale` tem prioridade, ou o terminal é antigo | abra um novo terminal; confira aliases/scripts |
| O CLI está em português sem eu configurar | o SO está em pt-BR (prioridade 4) | defina `GOLMET_LOCALE=en` |
| Algumas frases saem em inglês | tradução parcial | `golmet i18n diff <idioma>` |

## Veja também

- [Idioma na abordagem agêntica](i18n-agents-and-language.pt-br.md): como o idioma funciona para agentes, subagentes e documentos gerados.
