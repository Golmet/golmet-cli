---
name: gm-stack-angular
description: >-
   Angular stack playbook for the dev executors (gm-dev-frontend). Build/verify commands (ng test builder-aware, ng lint), MFE structure with Webpack Module Federation, patterns (federated modules, shared components, HTTP services, guards), reactive validations and Karma/Jasmine spec conventions. Stack angular.json.
requires: [file, glob, grep, shell]
degrades: [edit, write, webfetch]
---

# gm-stack-angular — Angular/MFE Stack Playbook

Knowledge playbook for the workflow dev executors that implement code
in Angular MFE repos and derivatives. It contains the **how** of the stack — commands, structure and patterns.
The **what** (screen, flow, validations, RNs) comes from TASKS.md/UI_SPEC.md/
ACCEPTANCE_CRITERIA.md/REQUIREMENTS.md; repo-specific
conventions come from the repo's `AGENTS.md` (precedence over this playbook); the
project's **testing** conventions come from a dedicated skill (layer above this playbook).

## Scope

- **Applies to:** Angular frontend repos and MFEs of the ecosystem
  (Micro Frontends with Webpack Module Federation)
- **Source of truth for versions:** the repo's `package.json` (Angular,
  devDependencies) — not this playbook.

## Reads (upstream)

- The target repo's `AGENTS.md` — repo-specific conventions (precedence over this playbook)
- Repo source code (read-only) — `angular.json`, `package.json`, `webpack.config.js`, existing components/services/guards
- Module spec artifacts referenced by the task: TASKS.md, UI_SPEC.md, API_CONTRACTS.md, ACCEPTANCE_CRITERIA.md, REQUIREMENTS.md
- Skill `<project>-test-generator` — Karma/Jasmine spec conventions (layer above this playbook). **Project-local:** only exists in projects that provide it — if absent from the project, follow the repo's own spec conventions (existing specs + AGENTS.md)
- Current docs for the playbook's libs (syntax/API/config) — MCP context7 (`resolve-library-id` + `query-docs`) when available; this playbook defines the house pattern, not current syntax

## Generates (downstream)

- No module artifacts — this playbook only guides the implementation applied by the dev executors (`gm-dev-frontend`): Angular code, Karma/Jasmine specs and the task report

## Never edits

- Module spec artifacts (REQUIREMENTS.md, DATA_MODEL.md, API_CONTRACTS.md, UI_SPEC.md, ACCEPTANCE_CRITERIA.md, TASKS.md) — read-only
- The target repo's `AGENTS.md`
- Module Federation config (`webpack.config.js`) without flagging it in `decisions:` (see Pitfalls)

## Tools

- `kit.graph` capability (graph-first policy — METHODOLOGY §10/DR-020): with the graph available and the index fresh, map the repo through structured navigation (`get_architecture`, `search_graph`, `trace_path`) BEFORE grep/glob; grep/glob are reserved for literals and for what the graph cannot resolve. Stale index → re-index before use. No graph → `grep-fallback` degradation declared in the report.

- `file`/`glob`/`grep` — inspect the repo's source code and configs (read-only)
- `shell` — run `ng test`, `ng lint` and `npm install` (with ask)
- `skill` capability — load `<project>-test-generator` when the step involves specs (if it exists in the project; absent → repo conventions)

## Error mode

`warn` — repo without `angular.json`/`package.json` with Angular (e.g. a React repo): flag `needs-stack-playbook.` (stack unknown to this playbook), follow the repo's `AGENTS.md` conventions and end with guidance — do not apply Angular patterns by inference.

## Build and verification commands

**Tests — builder-aware (anti-hang rule):** before running tests, check the
project's test builder in `angular.json`
(`projects.<project>.architect.test.builder`):

| Builder in `angular.json` | Test command |
|---------------------------|--------------|
| `@angular-devkit/build-angular:karma` (Karma/Jasmine) | `ng test --watch=false --browsers=ChromeHeadless` — single-run, exits |
| `@angular/build:unit-test` (Vitest) | `ng test` — single-run and exits **by default**; Karma flags (`--watch=false`, `--browsers=ChromeHeadless`) **do not apply** |

Running flags that do not apply to the builder makes the command fail or hang
in watch — see the anti-hang rule in Step 7 of `gm-dev-frontend`.

| Action | Command |
|--------|---------|
| Single test | `ng test --include='**/<file>.spec.ts'` |
| Lint | `ng lint` (when the repo has ESLint config) |
| Production build | `ng build` (via CI — rare locally) |
| Dev server | `ng serve` (port per project — see `package.json`/`angular.json`) |

**Environment pre-check:** Node installed and `npm install` executed
(`node_modules` present). Without the environment, report `not-verified.` with
the reason — never skip tests silently.

## Visual verification (browser-in-the-loop)

The Angular "how" of Step 7.5 of `gm-dev-frontend`:

| Action | How |
|--------|-----|
| Dev server | Prefer an already-running server; to start one, `ng serve` in the background via `Start-Process` (shell, ask) and wait for the port to respond — **~60s ceiling**: if it has not come up by then, kill the process (`Stop-Process`) and report `visual: not-verified (dev-server timeout)` (anti-hang rule) |
| Port | From `angular.json`/`package.json` (serve options) — MFE ports are fixed; never reuse another MFE's port |
| Shell vs remote | In an MFE, start the **shell** that composes the changed remote — the remote alone does not render the composed screen |
| Navigate/interact | `playwright_browser_navigate`, `_click`, `_type`, `_fill_form`, `_select_option` |
| Wait for render | `playwright_browser_wait_for` (the screen's key text) before the screenshot |
| Capture | `playwright_browser_take_screenshot` for each relevant state; `playwright_browser_console_messages` for runtime errors |

Without a dev server or MCP Playwright in the project → `visual: not-verified (reason)`
in the task report — explicit, not silent, degradation.

## Typical project structure (Angular MFE)

```
<repo>/
├── projects/ (or src/)               # one workspace per MFE or multi
│   ├── <mfe-shell>/                  # host (composition shell)
│   ├── <mfe-feature>/                # domain MFE (traceability, inventory...)
│   └── <shared-lib>/                 # shared library
├── webpack.config.js / webpack.*.js  # Module Federation config
└── angular.json                      # projects, builders, budgets
```

Inside an MFE:
```
<mfe-feature>/src/app/
├── modules/<module>/                # feature module
│   ├── components/                  # screen components
│   ├── services/                    # HTTP services (one per resource)
│   ├── guards/                      # route guards when applicable
│   ├── models/                      # interfaces/DTOs (mirror the API contract)
│   └── <module>.routing.module.ts
└── shared/ (or shared-lib)          # reusable components/pipes
```

## Dominant Angular patterns (e.g. project-local skill `<project>-test-generator` when present)

### MFE composition (Module Federation)
- Webpack Module Federation: the shell loads remotes by config; changes
  to the **federation config** (exposes/shared) are exceptional — flag
  in `decisions:` when the task requires it
- Ports per MFE are fixed in the configs — never reuse another MFE's port

### HTTP integration
- Services with `HttpClient`, one per API_CONTRACTS.md resource
- TypeScript models mirror the contract's DTOs (identical field
  names — do not "translate" the payload)
- Existing interceptors (auth, error) — use the repo's, do not create new ones

### Forms and validations
- Reactive Forms; validations **exactly as in UI_SPEC.md** (required
  fields, masks, limits)
- UI_SPEC conditional display rules → bindings in the template,
  never hardcoded logic in the component

### Styling
- SCSS per component + shared styles / repo design tokens
- Reuse components from `shared/` before creating new ones (grep usages
  before changing a shared component)

## Tests

- **Spec conventions:** follow the `<project>-test-generator` skill
  (TestBed, `jasmine.createSpyObj`, `HttpClientTestingController`,
  `ComponentFixture`) when it exists in the project — this playbook does not replace it; it is the generic layer. Without the project-local skill, mirror the conventions of the repo's existing specs
- Cover: initial render, UI_SPEC interactions, form validations,
  contract error scenarios
- `ng test` with the entire suite green — not just the new specs

## Pitfalls

1. **Changing a shared component** — impacts other federated MFEs;
   grep usages first and record the impact in the report
2. **Outdated Node/dependencies** — `ng test` failing due to a
   stale `node_modules`; `npm install` (via shell, ask) before concluding
   it is a bug
3. **Module Federation shared deps** — duplicated lib versions in the
   `shared` config break at runtime, not at build; flag changes
4. **Invented validation** — a mask/validation outside the UI_SPEC is
   `needs-spec.`, not self-initiated work
5. **Port conflict** — each MFE has its own port; check before
   `ng serve`
6. **`ng test` stuck in watch** — Karma flags do not apply to the
   Vitest builder (`@angular/build:unit-test`); check the builder in `angular.json`
   first (anti-hang rule); a command that never finishes → `not-verified (hang)`

## Algorithm

1. **Detect the stack:** confirm `angular.json` + `package.json` with Angular in the target repo. Without them → `warn` (see Error mode).
2. **Load conventions:** read the repo's `AGENTS.md` (precedence over this playbook) and, for specs, load `<project>-test-generator` (if it exists in the project; absent → the repo's own spec conventions).
3. **Contextualize the task:** read the referenced spec artifacts (TASKS.md, UI_SPEC.md, API_CONTRACTS.md) to know the **what**.
4. **Apply to the implementation:** use this playbook's commands, structure and patterns (MFE, HTTP services, Reactive Forms, SCSS) when coding.
5. **Verify:** run `ng test` builder-aware (table in "Build and verification commands") with the entire suite green and `ng lint`; a command that never finishes → abort and report `not-verified (hang)` (anti-hang rule); report `not-verified.`/`regressed.` as applicable.

## Edge cases

- **React repo (package.json with react, no angular.json):** this
  playbook does NOT apply — flag `needs-stack-playbook.` and follow
  the repo's AGENTS.md conventions
- **MFE without a local shell (integration only in an environment):** validate the
  component in isolation via tests; visual integration is left for acceptance
- **Legacy AngularJS in the workspace:** do not mix; flag in the report
- **Test failing due to a pre-existing cause:** report `regressed.` with the
  broken spec; fix it only if it is within the task's scope

## Commit format

```
feat(<module>): <short-description> — refs RN-XXX
```
