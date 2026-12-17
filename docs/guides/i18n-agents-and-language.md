<p align="center"><a href="i18n-agents-and-language.md">English</a> | <a href="i18n-agents-and-language.pt-br.md">Português (Brasil)</a></p>

# Language in the agentic approach (agents, subagents and skills)

Besides the CLI, Golmet talks to you through agents (`gm-req`, `gm-doc`, `gm-dev`…), which delegate to subagents and run skills. This guide explains **how language works there**, what is guaranteed, how to configure it and what to do when an agent "slips" into another language. For the CLI itself, see [Use and switch language](i18n-use-and-switch-language.md).

## The core idea

- **Skills, agents and subagents are written in English**, in a single body. There is never a translated copy: two sources of truth were tested and failed in experiment (the language leaked, more so the further from Portuguese: es ≈2×, de ≈7×, ja ≈7.5× more cells with leakage).
- The language of **your experience** (conversation and generated documents) is guaranteed **in the prompt**, with a small reinforcement (~150 tokens), not by translating content.
- Measured result: with the English body and reinforcements R1 and R2, the 8 Japanese cells of experiment 4 were 100% in the target language (40/40 turns).

## The two independent languages

| What | Governs | Where it comes from |
|---|---|---|
| **Conversation** | what the agent and CLI say to you | `--locale` > `GOLMET_LOCALE` > `i18n.locale` in `golmet.yaml` > OS > `en` |
| **Generated documents (artifacts)** | `REQUIREMENTS`, specs, delivery, reverse, client views | the language stated in the task prompt (`Artifact language = {language}`); the workspace default is `i18n.artifact_locale` in `golmet.yaml`; without either, the agent uses the session language |

By default, both collapse to one value. Typical team case: you talk in Portuguese and the product ships documents in Japanese.

## How to configure

```bash
golmet i18n config --locale pt-BR --artifact-locale ja
```

This writes `i18n.locale` (conversation) and `i18n.artifact_locale` (default for artifacts) to `golmet.yaml`. `artifact_locale` is the declared default language for artifacts: the tool describes it as the value the `Artifact language` line (R2) is seeded with when the delegator does not specify one, and a language stated in the request wins over the default. Today the engine only records and reports this value; the agents follow the `Artifact language` line in the prompt and fall back to the session language when it is absent.

You can also ask the agent itself: it uses the MCP tools below, with the same validations as the CLI.

| MCP tool | Does | Note |
|---|---|---|
| `gm_i18n_status` | coverage and fallback of the languages | read-only |
| `gm_i18n_lint` | validates catalogs | read-only |
| `gm_i18n_diff` | what is missing/changed in a language (`locale` required) | read-only |
| `gm_i18n_scaffold` | creates the package for a new language | `confirm=true` only to overwrite an existing language (the embedded en and pt-BR are always refused) |
| `gm_i18n_config` | writes the language to `golmet.yaml` | `confirm=true` only to overwrite an existing `i18n` section |

## What agents do for you

The development agents carry the obligation to **produce every artifact in the language given in the task prompt** (line `Artifact language = {language}`); without that line they use the session language. In the executors (`gm-dev-backend`, `gm-dev-frontend`, `gm-dev-qa`, `gm-dev-reviewer`) the rule is titled "Artifact language"; in `gm-dev`, which delegates to them, it is titled "Artifact locale" and requires the reinforcements below in every executor prompt. `golmet lint`, in the kit repository, has the **L14** check (error), which fails if the marker is removed from any of the five — a safety belt against a refactor silently dropping the rule.

## If you build prompts or subagents (the reinforcements)

When delegating an execution in a non-default language, the executor's prompt carries:

- **R1 — closing reminder:** the **last line** of the prompt, in the target language: "always answer in {language}; files written are also 100% in {language}: titles, sections, labels and content".
- **R2 — explicit locale:** in the rules block, before the reminder: `Artifact language = {language}`.
- **R4 — prose example (optional, recommended):** a model paragraph in the target language plus the determiner warning (e.g. Spanish: «el/un/una/los/las — never o/a/os/as»). Required for Latin languages close to Portuguese (es, it).

Rules:
- **Subagents inherit the reinforcements.** Delegating without R1/R2 was the number-one measured failure: the subagent went back to writing in Portuguese.
- **Never edit a skill body to change language.** The reinforcement lives in the prompt.
- These reinforcements are described in a rule of the organization's pack (`i18n-executor-prompts`), which is the org's internal knowledge, not part of the public kit.

## What never changes language

Commands, flags, IDs (`RN-`, `CR-`, `ADR-`…), names of skills, agents and tools, file paths, table/column names and HTTP codes. Quoting them in the original is not "drift": it is expected.

## Creating a language with AI help

The `gm-i18n-locale` skill drives the whole cycle for an interface language: `scaffold` → key-by-key translation (preserving placeholders, not translating flags and IDs, using the glossary) → `lint` → writing into the pack. **Whoever generates is not whoever reviews**: a distinct reviewer, ideally a native speaker, sets `reviewed: true`. Manual walkthrough: [Create a new language](i18n-create-a-locale.md).

## Known limits

- The automatic language detector **does not tell es/it from Portuguese well**. "100% on the detector" proves nothing in those languages: checking uses lexical markers and human review.
- The language reinforcement **does not stop** an agent from inventing a tool that doesn't exist; that is handled separately.
- A command to generate the reinforcement block automatically (`golmet i18n block`) was in the design but **does not exist**. Today the block is written into the prompt.
- Old Portuguese artifacts remain valid: readers accept the old (pt) and new (en) pattern without "fixing" history.

## Common problems

| Problem | Likely cause | Fix |
|---|---|---|
| Documents come out in Portuguese despite `artifact_locale` | task delegated without R1/R2, or `artifact_locale` is not in the product's `golmet.yaml` | check with `golmet i18n status`; add `Artifact language = {language}` and the closing reminder to the prompt |
| The agent answers in a language other than the conversation's | `GOLMET_LOCALE` or `--locale` overriding `golmet.yaml` | see the precedence order above |
| A subagent answers in Portuguese | prompt without the reinforcements | add R1+R2 to the delegation prompt |
| Spanish/Italian shows "o/a/os/as" | Portuguese leakage | use R4 and review by lexical markers |
| `i18n config` rejects the language | no catalog available | install the pack or [create the language](i18n-create-a-locale.md) |
