<p align="center">English | <a href="README.pt-br.md">Português (Brasil)</a></p>

<p align="center">
  <a href="https://github.com/Golmet">
    <img src="banner-golmet.png" alt="GOLMET — the stone guardian of your product's documented truth" width="640">
  </a>
</p>

<h1 align="center">golmet-cli</h1>

<p align="center">
  <a href="https://www.npmjs.com/package/golmet-cli"><img src="https://img.shields.io/npm/v/golmet-cli.svg" alt="npm version"></a>
  <a href="https://www.npmjs.com/package/golmet-cli"><img src="https://img.shields.io/npm/dw/golmet-cli.svg" alt="npm downloads"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="MIT License"></a>
</p>

## The problem Golmet solves

Every team knows the question. "Why did this feature ship like this?" And
almost nobody can answer it with confidence. Requirements live in a
document nobody re-reads. The spec is a diagram drawn once at the start
of the project and never updated again. The code ships however it can.

Ask again and the answer becomes a guess. "I think the analyst decided it
should be this way." Three months later, even the analyst doesn't
remember.

The lost requirement hurts. The lost trust hurts more. Each
disappointment drops the documentation one step lower, until the day
**nobody trusts it anymore**. It is always stale, always incomplete,
always somewhere else. So the team stops writing. And when a dev or the
analyst leaves, the knowledge of what they built leaves with them. The
why behind every decision was never in the document, only in their head.

Golmet attacks that cycle head on. It is a workflow in which the AI
writes code guided by written requirements. Each requirement becomes a
document that describes the expected behavior of the system. On every
validation, before any merge, Golmet **compares what the document
promises with what the code actually delivers**. When document and code
tell the same story, the validation confirms it. When the code stops
delivering something the document promises, Golmet points at the
divergence with the file and the line, instead of letting the error slip
through silently.

That is how documentation becomes the trustworthy part of the project
again. What it says, the system does. What the system does, the
documentation explains.

## What Golmet does, in practice

Golmet organizes everything in two levels, the **Organization** and the
project. The analyst opens the company folder and runs `golmet init`. The
**Organization** is born, the `golmet.yaml` that declares the products,
the constitution and the index. Inside it he creates the project of one
product, which is born with the right documents already in place. The
`PROJECT_CHARTER.md` states what the product is, and the `REQUIREMENTS.md`
holds the business rules, one per section, each with a state and an owner.

Not every project starts from zero. When the system already exists in
production, with history, the journey starts with **reverse
engineering**. GOLMET freezes the source and turns it into documented
truth, meaning models, contracts and business rules. Every claim carries
its file, its line and its hash. The kit then seeds a queue of candidates
and hands you a guided reading of the legacy, so you plan the new
workflow on documented truth instead of the model's memory. See [reverse
engineering](docs/concepts/reverse.md).

Then the daily cycle begins. The client asks for the feature "booking
with slot confirmation", and the requirement enters REQUIREMENTS as a
`## RN-001 — ...` section. Each rule carries **evidence**, which means
the file, the line and the hash of the code that implements it. From
there the technical spec descends into `specs/`, the task into
`delivery/`, and the code ships.

Before anything merges, someone runs `golmet validate`, and the kit runs
three checks. Does rule RN-001 point at code that exists? Does the hash
match the HEAD? Is the spec stale? Whatever diverged shows up and does
not merge.

When the project ends, what remains is not a forgotten Word file. It is
a **knowledge package** holding what the work produced. It keeps the
norms of how that organization works, the patterns its projects revealed
and the researched domain foundation. The next project starts with all
of it already loaded.

**AI runs through the whole cycle.** Golmet is not a lonely validator. It
ships with a workflow of `gm-*` skills your AI executes. The AI elicits
the requirements with you, writes the spec, writes the code with green
tests against the approved spec, and reviews the code against that same
spec. Documentation stops being the thing nobody has time for.

## The recommended mode

> **To get the most out of Golmet, use Organization + FULL profile + Opencode.**
> This is the tested path, and it is the one this guide follows. The
> Organization gives you the structure and the shared knowledge. The FULL
> profile installs the complete workflow into your engine, the tool where
> the AI skills run. Opencode is the engine where every capability of the
> kit runs without reduction. Other engines work too. With the essential
> profile, the kit lives versioned in the repo instead. Even so, this is
> the mode where nothing is missing. Details in
> [docs/recommended.md](docs/recommended.md).

## Getting started (5 minutes)

```bash
# install (npm — the primary channel; the launcher dispatches your
# platform's native binary)
npm install -g golmet-cli

# onboard: engine + skills + MCP catalog + doctor, one command
golmet install --engine opencode

# initialize (the wizard asks what to create)
golmet init

# the first commands, in order
golmet validate   # the workspace against METHODOLOGY v1 — exit ≠ 0 blocks CI
golmet lint       # the deterministic structural sweep (L1-L15)
golmet doctor     # environment health (S1–S5, machine checks)
golmet status     # the entity-state dashboard
```

> How you update depends on the channel you installed from. **Go/binary**
> installations use `golmet upgrade` for a self-update. npm installations
> use `npm update -g golmet-cli`.

## The documentation

The public docs are written as a **journey**, a path you follow in order.
Start at the first step and let each page set up the next.

| Doc                                                                | What                                                                                                                                                  |
| ------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| [docs/getting-started/](docs/getting-started/)                     | **Start here.** Why Golmet exists, and the journey through the Organization, the project, working with AI, the cycle of one feature and what remains at the end |
| [docs/concepts/overview.md](docs/concepts/overview.md)             | **What GOLMET delivers**, the full map in one page with everything layer by layer (the tutorials show the journey, this is the map)                     |
| [docs/concepts/artefatos.md](docs/concepts/artefatos.md)           | The artifact architecture, meaning what each document is for, what feeds it and what it feeds                                                                    |
| [docs/recommended.md](docs/recommended.md)                         | The recommended mode (Organization + FULL + Opencode), and what you lose without it                                                                  |
| [docs/concepts/](docs/concepts/)                                   | The concepts in depth, from organization and versioning to content layers, profile, knowledge and self-governing                                                |
| [docs/METHODOLOGY.md](docs/METHODOLOGY.md)                         | The normative spec (v1), the contract that every check enforces                                                                                           |
| [docs/reference/compatibility.md](docs/reference/compatibility.md) | The real MCP x engine compatibility matrix, verified cell by cell and locked by tests, with honest "unverified" marks                                       |
| [docs/reference/](docs/reference/)                                 | Reference for the 20 commands and the 23 MCP tools                                                                                                          |
| [docs/guides/](docs/guides/) | Task guides: use and switch the CLI language, and create a new locale, and language in the agentic approach |
| [docs/reference/lint.md](docs/reference/lint.md)                   | The lint layers in depth, with what each check (L1-L15) validates, why it exists, a finding example and the test that locks it                           |
| [CHANGELOG.md](CHANGELOG.md)                                       | Wave by wave, with the real-world motivation for each change                                                                                          || [LICENSE](LICENSE)                                                 | MIT                                                                                                                                                   |

After each release, the public site renders this documentation tree. The
repo is the source, and the site is a render of it.

## Uninstall

`golmet uninstall` removes the global Golmet structure layer by layer. It
reads the real state of your machine first, from the manifest, the
`personal.json` and the engine config. Everything comes selected by
default EXCEPT packs, and the pack's remote repository is never touched.
The flags are `--only <csv> --yes` for a non-interactive run, plus
`--dry-run` and `--json`.

## Development

The CLI is written in **Go 1.22+**, in the module
`github.com/Golmet/golmet-cli`. The only external dependency is
[spf13/cobra](https://github.com/spf13/cobra). **639 Go tests** (unit +
integration + binary e2e) back the current state.

```bash
go build ./...                    # build
go build -o golmet ./cmd/golmet   # local binary
go test ./...                     # tests
go vet ./... && gofmt -l .        # mandatory before committing
```

## Roadmap · Contributing · License

The milestone plan lives in [ROADMAP.md](ROADMAP.md), where F1 is this
release, F2 is the docs site and F3 is the contribute flow and workspace
migration. Contributing is covered in [CONTRIBUTING.md](CONTRIBUTING.md),
where table-driven tests and `gofmt` are mandatory. The license is
[MIT](LICENSE).
