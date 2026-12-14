---
name: gm-stack-rust
description: >-
   Rust stack playbook for the dev executors (gm-dev-backend in CORE repos). Build/verify commands (cargo build/test/clippy/fmt), project structure, dominant patterns (actix-web, tokio, serde, sqlx, clap), test conventions (unit, integration, bench, doc-tests) and pitfalls (borrow checker, async, lifetimes, FFI). Stack Cargo.toml.
requires: [file, glob, grep, shell]
degrades: [edit, write, webfetch]
---

# gm-stack-rust — Rust Stack Playbook

Knowledge playbook for the workflow dev executors that implement
code in Rust repos (CORE projects). It contains the **how** of the stack —
commands, structure and patterns. The **what** (task, contract, RNs) comes from
TASKS.md/API_CONTRACTS.md/REQUIREMENTS.md; repo-specific
conventions come from the repo's `AGENTS.md` (precedence over this playbook).

## Scope

- **Applies to:** Rust CORE repos (Cargo.toml)
- **Does not apply to:** repos that mix Rust with another primary stack (e.g. Rust FFI in a C# project)
- **Layer above:** `gm-dev-backend` — loads this playbook when it detects `Cargo.toml` in the target repo

## Reads (upstream)

- The target repo's `AGENTS.md` — repo-specific conventions (precedence over this playbook)
- `Cargo.toml` (and `[workspace]`, when present) — edition, `rust-version`, dependencies and features
- Repo source code (read-only) — `src/`, `tests/`, `benches/`, `migrations/`
- Module spec artifacts referenced by the task: TASKS.md, API_CONTRACTS.md, ERROR_CATALOG.md, ACCEPTANCE_CRITERIA.md, REQUIREMENTS.md
- Current docs for the playbook's libs (syntax/API/config) — MCP context7 (`resolve-library-id` + `query-docs`) when available; this playbook defines the house pattern, not current syntax

## Generates (downstream)

- No module artifacts — this playbook only guides the implementation applied by the dev executors (`gm-dev-backend`): Rust code, tests (unit/integration/doc-tests) and the task report

## Never edits

- Module spec artifacts (REQUIREMENTS.md, DECISIONS.md, DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, ACCEPTANCE_CRITERIA.md, COMPLIANCE.md, TASKS.md) — read-only (except what the living docs explicitly authorize)
- The target repo's `AGENTS.md`
- Third-party CI scripts/pipelines (`.github/workflows` and similar from other repos or unrelated to the task)

## Commands

| Goal | Command |
|------|---------|
| Build | `cargo build` |
| Release build | `cargo build --release` |
| Test everything | `cargo test` |
| Run unit tests | `cargo test --lib` |
| Run integration tests | `cargo test --test <name>` |
| Lint | `cargo clippy -- -D warnings` |
| Formatting check | `cargo fmt --check` |
| Format | `cargo fmt` |
| Benchmarks | `cargo bench` |
| Documentation | `cargo doc --open` |
| Verify (build+test+lint) | `cargo clippy -- -D warnings && cargo test && cargo fmt --check` |
| Check without producing a binary | `cargo check` |
| Update dependencies | `cargo update` |
| Security audit | `cargo audit` (if the tool is installed) |

**Environment pre-check:** confirm `rustc --version` ≥ the `rust-version` in
Cargo.toml (or the `edition`). A wrong toolchain is a common
pitfall — fix it with `rustup override set <toolchain>`.

## Typical project structure

```
<repo>
├── Cargo.toml
├── Cargo.lock
├── src/
│   ├── main.rs              # main binary (or lib.rs for a library)
│   ├── lib.rs               # library root (when the crate is a lib)
│   ├── config.rs            # configuration (env, args, files)
│   ├── domain/              # domain models, structs, enums
│   │   ├── mod.rs
│   │   ├── <entity>.rs
│   │   └── value_objects.rs
│   ├── infra/               # infrastructure adapters (DB, HTTP, queue)
│   │   ├── mod.rs
│   │   ├── db/              # sqlx queries, migrations, repos
│   │   ├── http/            # actix-web handlers, external client
│   │   └── queue/           # message broker
│   ├── application/         # use cases, services, orchestration
│   │   ├── mod.rs
│   │   └── <use_case>.rs
│   └── error.rs             # global error types (thiserror)
├── tests/                   # integration tests
│   └── <mod>_test.rs
├── benches/                 # benchmarks (criterion)
│   └── <mod>_bench.rs
└── migrations/              # sqlx migrations (if applicable)
    └── <YYYYMMDD>_<desc>.sql
```

> **Legitimate alternative — feature-based layout:** Rust CLIs and engines
> often organize `src/` by feature (e.g. `src/ingest/`,
> `src/extract/`, `src/graph/`, `src/rag/`) instead of the
> domain/infra/application layers — which make sense for web
> services (actix). Follow the repo's existing layout; the repo's `AGENTS.md` has
> precedence over this playbook.

## Dominant patterns

### Web framework (actix-web)
- HTTP server with `HttpServer`, `App`, `scope` for versioning
- Handlers as async functions that return `HttpResponse` or `impl Responder`
- Extractors: `Json<T>`, `Path<T>`, `Query<T>`, `State<AppState>`
- Error handling: implement actix-web's `ResponseError` on domain errors
- Middleware: `Logger`, `Compress`, CORS via `actix-cors`

### Async runtime (tokio)
- `#[tokio::main]` on the entry point, `tokio::spawn` for concurrent tasks
- `tokio::sync` for channels (`mpsc`, `oneshot`, `watch`) and locks (`Mutex`, `RwLock`)
- Avoid `std::sync::Mutex` in an async context — prefer `tokio::sync::Mutex`
- Streams: `tokio_stream`, `futures::StreamExt` for reactive processing

### Serialization (serde)
- `#[derive(Serialize, Deserialize)]` on all DTOs
- `#[serde(rename_all = "camelCase")]` for a JSON API
- `#[serde(skip_serializing_if = "Option::is_none")]` on optional fields
- `#[serde(default)]` for fields with a default value
- Validate input DTOs with the `validator` crate or `#[serde(deserialize_with)]`

### Database (sqlx)
- `sqlx::query_as!` for queries with compile-time checks (requires the migration at runtime)
- `sqlx::FromRow` to map results into structs
- Connection pool: `PgPool` or `SqlitePool` configured at startup
- Migrations: versioned SQL in `migrations/`, run via `sqlx migrate run`
- Transactions: `pool.begin().await` + `tx.commit()` / `tx.rollback()`

### Graph database (neo4rs)
- `Graph::new(uri, user, password).await` at startup — the driver manages the pool
- Versioned schema: a dedicated function that applies versioned Cypher (e.g. `apply_migrations(graph, dir, repo)`) — the analog of sqlx migrations
- Queries: params via `query().param()` — **never** interpolate strings into Cypher (injection)
- Integration tests require a real Neo4j (docker) — the unit suite (`cargo test --lib`) is the minimum green

### CLI (clap)
- `#[derive(Parser)]` for the args struct
- Subcommands with `#[derive(Subcommand)]`
- Automatic `--help`, `--version` from Cargo.toml
- Environment variables as fallback for args not provided

### Error handling (thiserror + anyhow)
- Domain errors: enum with `#[derive(thiserror::Error)]`
- Infrastructure errors: `anyhow::Result<T>` with `.context()` for wrapping
- `From<infra_error> for domain_error` conversion at the boundaries

## Tests

- **Unit:** `#[cfg(test)] mod tests { ... }` in the same file or in `tests/`
- **Integration:** files in `tests/` (each one is a separate crate)
- **Doc-tests:** ```rust in doc comments (run with `cargo test`)
- **Mocks:** the `mockall` crate for traits, or manual mock structs
- **Database:** the sqlx `query!` macro requires a real DB; use `sqlx::test` or a Docker container
- **Benchmarks:** the `criterion` crate in `benches/`
- **Coverage:** `tarpaulin` (`cargo tarpaulin`) for the coverage report

**Full verification:** `cargo clippy -- -D warnings && cargo test && cargo fmt --check` — the entire suite must pass, not just the new tests.

**With integration dependent on an external DB:** `cargo test --lib` is the
minimum green suite (unit); integration tests become a separate gate, run
with the DB up (docker compose). Never use a broken integration gate as an
excuse to skip verification.

## Pitfalls

1. **Wrong toolchain** — `rustc --version` differs from the `edition` in Cargo.toml
2. **async trait without `#[async_trait]`** — traits with async methods need the `async-trait` crate (or nightly `impl Trait` notation)
3. **Synchronous `Mutex` in an async context** — `std::sync::Mutex` blocks the thread; use `tokio::sync::Mutex`
4. **Poorly resolved lifetime** — returning references from functions that create data? return `String` or `Arc<T>` instead of `&str`
5. **`cargo test` compiles everything** — unlike `mvn test`, which only compiles tests, `cargo test` recompiles the whole crate
6. **sqlx `query!` requires the DB at build time** — `DATABASE_URL` must be set even for `cargo build` if sqlx macros are present
7. **Overflow in release** — debug has overflow checks, release does not; use `.checked_add()`, `.saturating_sub()`
8. **FFI with C** — `#[no_mangle]`, `extern "C"`, `unsafe`, CString without memory leaks
9. **WASM target** — `wasm-pack build`, no std IO, `wasm-bindgen` for JS interop
10. **Stale integration tests break everything** — `cargo test` compiles ALL test binaries; if integration tests require a real DB and went stale after a signature change, the entire suite fails at compilation. Read the repo's AGENTS.md: tests with known errors have their own rule (e.g. "do not fix blindly") — use `cargo test --lib` as the minimum suite and treat integration as a separate gate.

## Quality Checks

### Automation

| Check | Command | What it verifies |
|-------|---------|------------------|
| Lint | `cargo clippy -- -D warnings` | Lint, common mistakes, idiomatic code |
| Formatting | `cargo fmt --check` | Code style (rustfmt) |
| Build | `cargo build` | Compiles without errors |
| Tests | `cargo test` | Entire suite green |
| Security audit | `cargo audit` | Vulnerabilities in dependencies |

### Stack standards

- **Naming:** `snake_case` for functions/variables, `PascalCase` for types/traits, `SCREAMING_SNAKE_CASE` for constants
- **Tests:** `#[cfg(test)] mod tests` in the same file, or `tests/` for integration
- **Test naming:** `fn test_<scenario>_<expected>` or `fn <function_name>_<scenario>()`
- **Structure:** `src/domain/`, `src/infra/`, `src/application/`, `src/error.rs`
- **Error handling:** `Result<T, E>` with `thiserror` for domain, `anyhow` for infra

### Limits

| Check | Limit | Severity |
|-------|-------|----------|
| Function | ≤ 30 lines | error |
| Struct | ≤ 50 fields | warning |
| Cyclomatic complexity | ≤ 10 | warning |
| `unsafe` blocks | 0 without justification | error |
| Clippy warnings | 0 | error |

## Algorithm

1. **Detect the stack:** confirm `Cargo.toml` at the target repo's root. Without it → `warn`.
2. **Load conventions:** read the repo's `AGENTS.md` (precedence over this playbook) and check edition/rust-version in `Cargo.toml`.
3. **Contextualize the task:** read the referenced spec artifacts (TASKS.md, API_CONTRACTS.md, ERROR_CATALOG.md, COMPLIANCE.md).
4. **Apply to the implementation:** use this playbook's patterns when coding.
5. **Verify:** run `cargo clippy -- -D warnings && cargo test && cargo fmt --check` with the entire suite green.
6. **Report:** files touched, tests green, decisions made, RNs covered.

## Error mode

`warn` — divergences between the playbook and the repo's AGENTS.md resolve in
favor of the repo (record the decision in the report). It is `strict` only on
verification: without `Cargo.toml` (Step 1) or with `cargo clippy/test/fmt`
failing at Step 5, the task is not reported as completed.

## Tools

- `kit.graph` capability (graph-first policy — METHODOLOGY §10/DR-020): with the graph available and the index fresh, map the repo through structured navigation (`get_architecture`, `search_graph`, `trace_path`) BEFORE grep/glob; grep/glob are reserved for literals and for what the graph cannot resolve. Stale index → re-index before use. No graph → `grep-fallback` degradation declared in the report.

- `file`/`glob`/`grep` — inspect source code, `Cargo.toml` and configs (read-only)
- `shell` — run `cargo build`, `cargo test`, `cargo clippy` and `cargo fmt` (verification)

## Edge cases

- **Repo without tests (empty tests/ or no #[cfg(test)]):** flag `not-verified.` with the reason
- **Nightly dependency:** if the project uses a nightly feature (`#![feature(...)]`), use `rustup run nightly cargo test`
- **sqlx without DATABASE_URL:** abort and ask for the config — never invent a URL
- **Broken benchmarks:** do not block the PR, report as a warning
- **Integration tests with known errors (documented in the repo's AGENTS.md):** do NOT fix blindly — use the repo's canonical suite (`cargo test --lib`) and record it in the report
- **Workspace (Cargo.toml with [workspace]):** `cargo test --workspace`, `cargo build -p <crate>`

## Commit format

```
feat(<module>): <short-description> — refs RN-XXX
```

(The final convention belongs to the repo's AGENTS.md — this playbook only
suggests the dominant style.)
