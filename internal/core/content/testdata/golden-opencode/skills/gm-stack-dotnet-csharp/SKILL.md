---
name: gm-stack-dotnet-csharp
description: >-
   .NET C# stack playbook for the dev executors (gm-dev-backend). Build/test commands (dotnet CLI), Clean Architecture (Api/Application/Domain/Infrastructure), dominant patterns (MediatR CQRS, FluentValidation, EF Core, Result pattern), test conventions (xUnit, Moq, FluentAssertions) and pitfalls (DI lifecycle, async/await, nullable refs, EF tracking). Stack *.csproj/*.sln.
requires: [file, glob, grep, shell]
degrades: [edit, write, webfetch]
---

# gm-stack-dotnet-csharp — .NET C# Stack Playbook

Knowledge playbook for the workflow dev executors that implement
code in .NET C# repos (API backends). It contains the
**how** of the stack — commands, structure and patterns. The **what** (task,
contract, RNs) comes from TASKS.md/API_CONTRACTS.md/REQUIREMENTS.md;
repo-specific conventions come from the repo's `AGENTS.md` (precedence
over this playbook).

## Scope

- **Applies to:** .NET backend repos (C#, ASP.NET Core, EF Core)
- **Does not apply to:** frontend repos (Angular/React), simple consoles, pure class library projects
- **Layer above:** `gm-dev-backend` — loads this playbook when it detects `*.csproj` or `*.sln` in the target repo
- **Source of truth for versions:** the repo's `*.csproj` (not this playbook) — TargetFramework defines .NET 6/7/8/9

## Reads (upstream)

- The target repo's `AGENTS.md` — repo-specific conventions (precedence over this playbook)
- Repo source code (read-only) — `*.csproj`, `*.sln`, `Program.cs`, `appsettings.json`, `Directory.Build.props`, source code, existing tests
- Module spec artifacts referenced by the task: TASKS.md, API_CONTRACTS.md, ERROR_CATALOG.md, ACCEPTANCE_CRITERIA.md, REQUIREMENTS.md
- Current docs for the playbook's libs (syntax/API/config) — MCP context7 (`resolve-library-id` + `query-docs`) when available; this playbook defines the house pattern, not current syntax

## Generates (downstream)

- No module artifacts — this playbook only guides the implementation applied by the dev executors (`gm-dev-backend`): C# code, xUnit tests and the task report

## Never edits

- Module spec artifacts (REQUIREMENTS.md, DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, ACCEPTANCE_CRITERIA.md, COMPLIANCE.md, TASKS.md) — read-only
- The target repo's `AGENTS.md`

## Tools

- `kit.graph` capability (graph-first policy — METHODOLOGY §10/DR-020): with the graph available and the index fresh, map the repo through structured navigation (`get_architecture`, `search_graph`, `trace_path`) BEFORE grep/glob; grep/glob are reserved for literals and for what the graph cannot resolve. Stale index → re-index before use. No graph → `grep-fallback` degradation declared in the report.

- `file`/`glob`/`grep` — inspect source code, `*.csproj` and configs (read-only)
- `shell` — run `dotnet build`, `dotnet test`, `dotnet ef` and verify the SDK

## Error mode

`warn` — repo without `*.csproj`/`*.sln` (unknown stack): flag `needs-stack-playbook.`, follow the repo's `AGENTS.md` conventions and end with guidance — do not apply .NET patterns by inference. A .NET SDK diverging from the TargetFramework is not blocking: adjust the version and record it in the report.

## Build and verification commands

| Action | Command |
|--------|---------|
| Build + tests (standard verification) | `dotnet build && dotnet test && dotnet format --verify-no-changes` |
| Test by name/class | `dotnet test --filter "FullyQualifiedName~<TestName>"` |
| Format / verify formatting | `dotnet format` / `dotnet format --verify-no-changes` |
| Run (app) | `dotnet run --project <Project>.Api` |
| Coverage | `dotnet test /p:CollectCoverage=true` |
| Restore / clean | `dotnet restore` / `dotnet clean` |

### EF Core — Migrations

| Action | Command |
|--------|---------|
| Add migration | `dotnet ef migrations add <Name> --project <Project>.Infrastructure` |
| List / apply / remove | `dotnet ef migrations list` / `database update` / `migrations remove` |
| Migration SQL script | `dotnet ef migrations script --project <Project>.Infrastructure` |

**Environment pre-check:** confirm `dotnet --version` ≥ the `*.csproj` TargetFramework (e.g. .NET 8 for net8.0). A divergent SDK is a common pitfall — fix it before building.

**Migration convention (critical):**

- Always generate migrations with `dotnet ef migrations add` — never write them by hand.
  EF Core's discovery (`MigrationsAssembly.AddMigrationsFromAssembly`) filters by
  `[DbContext]` **before** any logging: a hand-written migration without the attributes is
  silently ignored (dead class — invisible to `Database.MigrateAsync()`,
  `dotnet ef migrations list` and the designer).
- Every hand-written migration NEEDS `[DbContext(typeof(<Context>))]` **and**
  `[Migration("<id>")]`. Without both, deploying to a new environment breaks
  (tables/columns applied only in the `__EFMigrationsHistory` history, with no source in the repo).
- Migrations in a **single folder** `Migrations/`, together with `*ModelSnapshot.cs` —
  never let two migration folders coexist.
- Before committing model changes: `dotnet ef migrations has-pending-model-changes`
  must answer "No changes".
- **Never** suppress `RelationalEventId.PendingModelChangesWarning` in DI —
  the warning exists to detect model ↔ snapshot drift.
- `dotnet watch` ignores changes without an IL delta: in a dev container, run
  `docker exec <container> dotnet build <project>.csproj` before restarting.

## Typical project structure (Clean Architecture)

```
<Repo>/
├── <Solution>.sln
├── Directory.Build.props              # nullable, implicit usings, treatments
├── <Project>.Api/                     # Presentation
│   ├── Program.cs                     # Entry point + DI composition
│   ├── Controllers/V1/ V2/            # Versioned REST ([ApiVersion])
│   ├── Middleware/                    # Exception, CorrelationId, Tenant
│   ├── Extensions/                    # DI extensions per layer
│   └── appsettings.json
├── <Project>.Application/             # Business (CQRS)
│   ├── DependencyInjection.cs
│   ├── Abstractions/                  # ICommand/IQuery, Result<T>, PagedResult
│   ├── Behaviors/                     # ValidationBehavior, LoggingBehavior
│   ├── Features/<Feature>/            # Command/Handler/Validator/Dto per feature
│   └── Mappings/                      # AutoMapper profiles
├── <Project>.Domain/                  # Primitives, Interfaces, Exceptions, Enums
├── <Project>.Infrastructure/          # Persistence (DbContext, Configurations), Observability
├── <Project>.UnitTests/               # Tests per feature (xUnit)
└── <Project>.IntegrationTests/        # Fixtures (if present)
```

## Dominant patterns

### CQRS with MediatR
- Commands (writes) and queries (reads) as `record ... : ICommand<T>/IQuery<T>`
- Handler `IRequestHandler<TCommand, Result<TDto>>`; persists via `IApplicationDbContext`
- Registration: `services.AddMediatR(cfg => cfg.RegisterServicesFromAssembly(...))` + validators per assembly

### Result Pattern (no exceptions for business logic)
- `Result`/`Result<T>` with `IsSuccess`/`Error(Code, Message)`; the controller returns
  `CreatedAtAction` or `BadRequest(result.Error)` — no throwing for the normal flow

### FluentValidation
- One validator per command/query (`AbstractValidator<T>`), registered via
  `AddValidatorsFromAssemblyContaining<>()`; triggered by the `ValidationBehavior`
  (MediatR pipeline — validation BEFORE logging in registration order)

### EF Core
- `IEntityTypeConfiguration<T>` per entity, applied via
  `ApplyConfigurationsFromAssembly` in `OnModelCreating`
- DbContext in Infrastructure with DI: `AddDbContext<AppDbContext>(o => o.UseSqlServer(...))`

### API Versioning + Middleware
- Controller: `[ApiController]`, `[ApiVersion("1.0")]`, route `v{version:apiVersion}/[controller]`
- Program.cs pipeline: correlation id → custom middleware → auth → controllers → health

### Layered DI
- Extension methods `AddApplicationServices`/`AddInfrastructureServices` — one per project

## Tests

- **Stack:** xUnit + Moq + FluentAssertions; naming `Method_Scenario_ExpectedResult`
  (e.g. `GetUser_WithValidId_ReturnsUser`); AAA with no logic in the test
- **Handler:** mock `IApplicationDbContext` (Moq), verify `Add`/`SaveChanges`;
  `[Theory]/[InlineData]` for contract error scenarios
- **Validator:** `TestValidate` + `ShouldHaveValidationErrorFor` (FluentValidation.TestExtensions)
- **Packages (UnitTests.csproj):** xunit, xunit.runner.visualstudio, Microsoft.NET.Test.Sdk,
  Moq, FluentAssertions, FluentValidation.TestExtensions

## Pitfalls

1. **DI lifecycle mismatch** — `AddSingleton` with a `Scoped` service (e.g. DbContext) breaks thread-safety; check the lifecycle per dependency
2. **Sync-over-async** — never `.Result`/`.Wait()`/`.GetAwaiter().GetResult()` in an async context (deadlock in ASP.NET Core)
3. **Nullable reference types** — `<Nullable>enable</Nullable>` in `Directory.Build.props`; `?` on optionals, `!` only when certain
4. **EF tracking** — `AsNoTracking()` on read queries; no lazy loading in APIs
5. **EF N+1** — `Include()`/`ThenInclude()` for eager loading
6. **Endpoint return** — `IActionResult` with explicit types; `TypedResults` in minimal APIs
7. **Inconsistent versioning** — `[ApiVersion]` + versioned route; do not mix versions in the same controller
8. **Secrets** — User Secrets in dev, Variable Groups in prod; never commit a real secret
9. **MediatR registration order** — behaviors run in registration order; validation before logging
10. **EF migration without snapshot** — `*ModelSnapshot.cs` updated before a new migration
11. **Tests without cleanup** — `IClassFixture<T>` for shared state; `IAsyncLifetime` for asynchronous cleanup
12. **Controller without `[ApiController]`** — automatic validation and `[FromBody]` stop working
13. **Orphan migrations in the history** — a migration in `__EFMigrationsHistory` with no source in the repo indicates an ignored/lost hand-written one; cross-check `dotnet ef migrations list` against the history before deploying to a new environment

## Quality Checks

### Automation

| Check | Command | What it verifies |
|-------|---------|------------------|
| Formatting | `dotnet format --verify-no-changes` | Style, spacing, arranging |
| Build warnings | `dotnet build -warnaserror` | compiler warnings |
| Lint (if enabled) | Roslyn analyzers via build | Code analysis rules |
| Tests | `dotnet test --verbosity normal` | Entire suite green |
| Coverage | `dotnet test /p:CollectCoverage=true` | Line/branch coverage |

### Stack standards

- **Naming:** `PascalCase` for classes/methods, `_camelCase` for private fields, `SCREAMING_SNAKE_CASE` for constants
- **Tests:** `Method_Scenario_ExpectedResult` (e.g. `GetUser_WithValidId_ReturnsUser`)
- **Structure:** Clean Architecture (Api → Application → Domain → Infrastructure)
- **DI:** Extension methods per layer (`AddApplicationServices`, `AddInfrastructureServices`)

### Limits

| Check | Limit | Severity |
|-------|-------|----------|
| Method | ≤ 30 lines | error |
| Class | ≤ 300 lines | error |
| Parameters | ≤ 4 | warning |
| Cyclomatic complexity | ≤ 10 | warning |
| Dependencies per class | ≤ 7 | warning |

## Algorithm

1. **Detect the stack:** confirm `*.csproj` or `*.sln` in the target repo. Without them → `warn` (see Error mode).
2. **Load conventions:** read the repo's `AGENTS.md` (precedence over this playbook) and check the TargetFramework in the `*.csproj`.
3. **Contextualize the task:** read the referenced spec artifacts (TASKS.md, API_CONTRACTS.md, ERROR_CATALOG.md) to know the **what**.
4. **Before coding — check whether the repo is empty:** call `gm-stack-boilerplate` to clone the curated boilerplate instead of a generic scaffold:
   - If the repo has fewer than 3 files (README, .gitignore, LICENSE only), it is empty → load `gm-stack-boilerplate` (or invoke it directly).
   - If the boilerplate is applied successfully, skip the manual scaffold (repos populated with .NET 10 + PostgreSQL + Docker + CI + Clean Architecture + MediatR + EF Core). Follow the boilerplate's patterns (structure, conventions, DI), which take precedence over the playbook.
   - If the boilerplate does not apply (stack without a template in the registry, repo already populated, or failure), proceed to step 5 normally.
5. **Apply to the implementation:** use this playbook's patterns (Clean Architecture, CQRS/MediatR, Result, FluentValidation, EF Core) when coding.
6. **Verify:** run `dotnet build && dotnet test && dotnet format --verify-no-changes` with the entire suite green.
7. **Report:** files touched, tests green, decisions made, RNs covered.

## Edge cases

- **Multi-solution repo (`.sln` in a subfolder):** use `dotnet build <path>/<Solution>.sln`; report if there are multiple `.sln` files without clarity on which to use
- **Project with Docker:** test the build inside the container if a `Dockerfile` exists — `docker build -f <Project>.Api/Dockerfile.dev .`
- **Project with integration tests:** use TestContainers or a separate test database; do not test against the dev database
- **API versioning:** if the project has no versioning configured, use `[ApiVersion("1.0")]` and document it as decided
- **EF Core without migrations:** if there is no `Migrations/` folder, create the `InitialCreate` migration before implementing
- **`.editorconfig` missing:** ask the operator about formatting conventions (tabs vs spaces, naming)
- **Legacy project (.NET Framework):** if `TargetFramework` is `net4*`, it is not .NET Core — report `needs-stack-playbook.`

## Commit format

```
feat(<module>): <short-description> — refs RN-XXX
```
