<p align="center"><a href="i18n-use-and-switch-language.md">English</a> | <a href="i18n-use-and-switch-language.pt-br.md">Português (Brasil)</a></p>

# Use Golmet in your language (and switch languages)

Golmet speaks your language: CLI messages, help and conversation come out in the language you choose. This guide shows how to list the available languages, how to switch (per command, per machine or per project) and how to tell which one is active.

Shipped in the binary: **English (`en`)** and **Brazilian Portuguese (`pt-BR`)**. Other languages (`es`, `de`, `ja`…) come from an installed pack or from a folder of yours. To create one, see [Create a new language](i18n-create-a-locale.md). Full reference: [`golmet i18n`](../reference/i18n.md).

## How Golmet picks the language

It uses the **first** one it finds:

| Priority | Source | Scope |
|---|---|---|
| 1 | `--locale <language>` | that command only |
| 2 | `GOLMET_LOCALE` environment variable | your machine/terminal |
| 3 | `i18n.locale` in `golmet.yaml` | the project or the organization |
| 4 | operating system language (`LC_ALL`/`LANG`) | your machine |
| 5 | `en` | final default |

A phrase that has no translation in the chosen language shows in English. It never crashes.

## Step by step

**1. See the available languages**

```bash
golmet i18n status
```

`embedded` = shipped in the binary; `rich` = loaded from a pack or folder.

**2. Switch for this command only**

```bash
golmet --locale pt-BR doctor
```

**3. Switch for the whole machine**

```powershell
# Windows (PowerShell)
setx GOLMET_LOCALE pt-BR        # new terminals
$env:GOLMET_LOCALE = "pt-BR"    # this terminal only
```

```bash
# macOS / Linux (put it in ~/.bashrc or ~/.zshrc to persist)
export GOLMET_LOCALE=pt-BR
```

**4. Pin it to a project or organization**

```bash
golmet i18n config --locale pt-BR
```

Writes `i18n.locale` to the nearest `golmet.yaml` and **validates first**: it only accepts a language that has an available catalog. In an organization (`container: true`) it becomes the default for every product; a product can set its own language and, without one, inherits the organization's.

| Option | What it does |
|---|---|
| `--artifact-locale <language>` | default language of generated documents, separate from the interface |
| `--source <folder>` | extra catalog folder (relative to the project) |
| `--confirm` | required to change an existing `i18n` section |
| `--clear` | removes the section and returns to automatic (requires `--confirm`) |

## Tips

- Interface language (`i18n.locale`) and document language (`--artifact-locale`) are independent.
- Through the agent (MCP): `gm_i18n_status`, `gm_i18n_lint`, `gm_i18n_diff`, `gm_i18n_scaffold` and `gm_i18n_config`. `scaffold` and `config` require `confirm=true`.
- Commands, flags, IDs and tool names are never translated.

## Common problems

| Problem | Cause | Fix |
|---|---|---|
| `i18n config` rejects the language | no catalog available | install the pack (`golmet pack update`) or [create the language](i18n-create-a-locale.md) |
| `i18n config` refuses to write | an `i18n` section already exists | repeat with `--confirm` |
| I changed the variable and nothing happened | `--locale` wins, or the terminal is old | open a new terminal; check aliases/scripts |
| The CLI is in Portuguese and I never set it | the OS is in pt-BR (priority 4) | set `GOLMET_LOCALE=en` |
| Some phrases show in English | partial translation | `golmet i18n diff <language>` |

## See also

- [Language in the agentic approach](i18n-agents-and-language.md): how language works for agents, subagents and generated documents.
