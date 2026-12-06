---
name: gm-stack-java-quarkus
description: >-
   Java/Quarkus stack playbook for the dev executors (gm-dev-backend). Build/verify commands (mvn), project structure, dominant patterns (REST Client, Panache/Hibernate, OpenAPI, Flyway), JUnit test conventions (@QuarkusTest, @InjectMock) and pitfalls (JDK vs pom.xml, form-urlencoded, per-profile config). Conditional Oracle schema validation before mapping @JoinColumn. Stack pom.xml/build.gradle.
requires: [file, glob, grep, shell]
degrades: [edit, write, webfetch]
---

# gm-stack-java-quarkus — Java/Quarkus Stack Playbook

Knowledge playbook for the workflow dev executors that implement
code in Java/Quarkus repos. It contains the
**how** of the stack — commands, patterns and pitfalls. The **what** (task,
contract, RNs) comes from TASKS.md/API_CONTRACTS.md/REQUIREMENTS.md;
repo-specific conventions come from the repo's `AGENTS.md` (precedence
over this playbook).

## Scope

- **Applies to:** Quarkus backend repos (Java, Maven)
- **Source of truth for versions:** the repo's `pom.xml` (not this playbook) —
  e.g. `maven.compiler.version` defines Java 17 or 21; REPOSITORIES.md
  documents the base template, but the repo may have diverged.

## Reads (upstream)

- The target repo's `AGENTS.md` — repo-specific conventions (precedence over this playbook)
- Repo source code (read-only) — `pom.xml`, `application.properties`, `src/main/java/**`, `src/main/resources/` (incl. `db/migration/`), existing tests
- Module spec artifacts referenced by the task: TASKS.md, API_CONTRACTS.md, ERROR_CATALOG.md, ACCEPTANCE_CRITERIA.md, REQUIREMENTS.md
- Current docs for the playbook's libs (syntax/API/config) — MCP context7 (`resolve-library-id` + `query-docs`) when available; this playbook defines the house pattern, not current syntax

## Generates (downstream)

- No module artifacts — this playbook only guides the implementation applied by the dev executors (`gm-dev-backend`): Java/Quarkus code, JUnit tests and the task report

## Never edits

- Module spec artifacts (REQUIREMENTS.md, DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, ACCEPTANCE_CRITERIA.md, COMPLIANCE.md, TASKS.md) — read-only
- The target repo's `AGENTS.md`

## Tools

- `kit.graph` capability (graph-first policy — METHODOLOGY §10/DR-020): with the graph available and the index fresh, map the repo through structured navigation (`get_architecture`, `search_graph`, `trace_path`) BEFORE grep/glob; grep/glob are reserved for literals and for what the graph cannot resolve. Stale index → re-index before use. No graph → `grep-fallback` degradation declared in the report.

- `file`/`glob`/`grep` — inspect source code, `pom.xml` and configs (read-only)
- `shell` — run `mvn verify`, `mvn test` and adjust `JAVA_HOME`

## Error mode

`warn` — repo without `pom.xml`/`build.gradle` (unknown stack): flag `needs-stack-playbook.`, follow the repo's `AGENTS.md` conventions and end with guidance — do not apply Quarkus patterns by inference. A JDK diverging from the `pom.xml` is not blocking: adjust `JAVA_HOME` and record it in the report.

## Build and verification commands

| Action | Command |
|--------|---------|
| Full build + tests | `mvn verify` |
| One module's tests | `mvn -pl <module> test` |
| Single test | `mvn test -Dtest=<TestClass>` |
| Dev mode | `mvn quarkus:dev` (do not use in CI) |
| Wrapper without Maven on the PATH | `./mvnw <command>` (Linux) / `.\mvnw.cmd <command>` (Windows) |
| Native packaging (rare) | `mvn package -Dnative` |

**Environment pre-check:** confirm `java -version` ≥ the version in the
`pom.xml`. A divergent JDK on the PATH (e.g. JDK 11 with a Java 21 project) is a
common pitfall — adjust `JAVA_HOME` before `mvn verify` and record it in the
report.

## Typical project structure

```
src/main/java/com/org/quarkus/
├── infra/<integration>/        # package per integration (inventory, billing, ...)
│   ├── <Int>RestClient.java    # REST Client (@RegisterRestClient)
│   ├── Create<Entity><Int>Service.java
│   ├── <Int>TokenCacheService.java (when there is auth)
│   └── <Int>AuthRestInterceptor.java (when there is auth)
├── infra/<domain>/             # Panache entities, repositories
├── resource/ or api/           # REST endpoints (JAX-RS)
└── ...                         # DTOs, mappers, exceptions
src/main/resources/
├── application.properties      # config + profiles %dev/%prod
├── db/migration/               # Flyway (V<NN>__<description>.sql)
└── config/security.yaml        # secrets via env var (NEVER hardcoded)
src/test/java/...               # tests mirroring the main structure
```

## Dominant patterns

### External REST Client
- `@RegisterRestClient` + interface with `@POST`/`@GET`/`@Path`
- Config in `application.properties`: `<base-uri>` + `mp-rest/*`
- Content-Type per contract (e.g. `application/x-www-form-urlencoded`
  for the OAuth2 token, **not** JSON)

### External call error handling
- Wrap calls in the project's standardized executor — never let a raw exception bubble up
- 401/403: log ERROR and **no automatic retry** (per-contract policy)
- Map the provider's synchronous errors to the module's ERROR_CATALOG

### Persistence
- Hibernate ORM with Panache (entities extend `PanacheEntity` or use
  `PanacheRepository`)
- Oracle as the database; dialect and datasource in `application.properties`
- Migrations **always** via versioned Flyway — never manual DDL

### OpenAPI
- `@Operation`, `@Schema` (smallrye-openapi) consistent with API_CONTRACTS.md
- DTOs with Bean Validation (`@NotNull`, `@Size`, ...) — the
  validations come from the contract, not from intuition

## Tests

- **Unit/integration:** JUnit 5 + `@QuarkusTest`
- **REST Client mocks:** `@InjectMock` on the RestClient or `@RestClientMock`
  (Quarkus rest-client mocking) — pick the pattern already used in the repo
- **One test per RN** at minimum + contract error scenarios
- Run via `mvn verify` — the entire suite must be green, not just
  the new tests

## Pitfalls

1. **JDK on the PATH ≠ the pom.xml Java** — check before building
2. **`mvn` missing from the PATH** — use `./mvnw`; if the wrapper is not
   configured, report `not-verified.` with the reason
3. **Hardcoded secret** — `config/security.yaml` and `application.properties`
   only with `${ENV_VAR}` placeholders; a real secret violates the security RN
   (see the module's ACCEPTANCE_CRITERIA)
4. **Relative path on the RestClient** — `@Path("oauth/token")` without a
   leading slash is valid with the Quarkus REST Client; check `base-uri` in the config
5. **Panache transactional** — `@Transactional` on the service methods that
   write; the Panache repository does not replace the annotation

## Quality Checks

### Automation

| Check | Command | What it verifies |
|-------|---------|------------------|
| Checkstyle | `mvn checkstyle:check` | Style guide, naming conventions |
| SpotBugs | `mvn spotbugs:check` | Bug patterns, code smells |
| Full build | `mvn verify` | Compilation + tests |
| Coverage | `mvn verify jacoco:report` | Line/branch coverage |
| Formatting | Google Java Format (if configured) | Code style |

### Stack standards

- **Naming:** `PascalCase` for classes, `camelCase` for methods/fields, `UPPER_SNAKE_CASE` for constants
- **Tests:** `@QuarkusTest` for integration, `@InjectMock` for mocks
- **Test naming:** `shouldExpectedBehavior_whenCondition` or `given_when_then`
- **Structure:** `src/main/java/com/org/quarkus/` with packages per concern (resource, service, repository, model)

### Limits

| Check | Limit | Severity |
|-------|-------|----------|
| Method | ≤ 30 lines | error |
| Class | ≤ 300 lines | error |
| Parameters | ≤ 4 | warning |
| Cyclomatic complexity | ≤ 10 | warning |
| Dependencies per class | ≤ 7 | warning |

## Algorithm

1. **Detect the stack:** confirm `pom.xml` (or `build.gradle`) with Quarkus in the target repo. Without them → `warn` (see Error mode).
2. **Load conventions:** read the repo's `AGENTS.md` (precedence over this playbook) and check Java/Quarkus in the `pom.xml`.
3. **Contextualize the task:** read the referenced spec artifacts (TASKS.md, API_CONTRACTS.md, ERROR_CATALOG.md) to know the **what**.
4. **Apply to the implementation:** use this playbook's patterns (REST Client + RestExecutor, Panache/Flyway, OpenAPI, Bean Validation) when coding.
5. **Verify:** run `mvn verify` with the entire suite green; report `not-verified.`/`regressed.` as applicable.
5.1. **Validate the Oracle schema before mapping `@JoinColumn` (conditional):** when creating or editing a JPA entity with `@JoinColumn`, if a database client/MCP is available in the session, validate that the column exists in Oracle via the `ALL_TAB_COLUMNS` query:
   ```sql
   SELECT COLUMN_NAME, NULLABLE FROM ALL_TAB_COLUMNS
   WHERE OWNER = '<schema>' AND TABLE_NAME = '<table>' AND COLUMN_NAME = '<column>'
   ```
   - No database client available → validate against the repo's artifacts
     (Flyway migrations in `src/main/resources/db/migration/` and the H2 seed
     `import.sql`) and record `schema: not-verified (no SQL client)` in the
     report — do not block the task over a missing tool
   - If the column does not exist → **ERROR**: do not map it; report the correct name to the operator
   - If `NULLABLE = 'Y'` and the JOIN is mandatory → **WARN**: the field can be NULL; use `LEFT JOIN FETCH` in the JPQL
   - Never assume column names by similarity to other tables (e.g. `ADDRESS_INT_NUMBER` ≠ `ADDRESS_INT_NUMBER_MAIN`)
   - Also verify the H2 test table: the `import.sql` seed must use the same column name

## Edge cases

- **Repo with build.gradle (not Maven):** adapt the commands (`gradle build`,
  `gradle test`); flag the divergence from the standard template in the report
- **Multi-module repo:** use `-pl <module>` for targeted tests;
  full `mvn verify` for the final report
- **Old Quarkus versions (without rest-client-reactive):** use the classic
  client; flag in `decisions:`
- **Divergent config profile (%dev vs %prod):** tests run in %dev;
  %prod URL/secret contracts are the Variable Group's
  responsibility — never hardcode

## Commit format

```
feat(<module>): <short-description> — refs RN-XXX
```
