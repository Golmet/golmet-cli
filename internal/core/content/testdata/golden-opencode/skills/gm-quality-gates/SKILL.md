---
name: gm-quality-gates
description: >-
   Universal quality gates for any backend stack and the Angular frontend — checks KISS, YAGNI, DRY, SOLID, Clean Code, testing patterns, security (shallow OWASP Top 10:2025) and performance. Automation commands come from the stack playbook (single source). Metrics: complexity, coverage, duplication, smell-count. Triage of ambiguous severity with Jev (optional, non-blocking).
requires: [file, glob, grep, shell]
degrades: [edit, write, webfetch]
---


# gm-quality-gates — Universal Code Quality Checklist

Transversal quality skill for any backend stack and the Angular
frontend. Checks code principles, testing patterns, security and
performance. **Does not replace** the stack playbook — it complements it
with transversal checks that apply to any language.

## Reads (upstream)

- Source code of the target repo (read-only) — files modified by the task
- Loaded stack playbook (if any) — for verification commands
- `AGENTS.md` of the repo — specific conventions
- Domain knowledge base (T1): `packs/<pack-ativo>/domains/security-review/KNOWLEDGE.md`
  in the engine config — canonical source of the security criteria
  (section D — OWASP ASVS 5.0.0 and Top 10:2025)

## Generates (downstream)

- No module artifact — this skill generates a checklist and metrics for
  the `gm-dev-backend` report

## Never edits

- Source code (read-only)
- Module spec artifacts

## Tools

- `file`/`glob`/`grep` — inspect code (read-only)
- `shell` — run the stack's format/lint commands

## Error mode

`warn` — an unavailable or failing automation tool does not block the
audit: skip the command, record it as "not executed" in the report and
proceed with the manual check of sections A-E. A quality gate `FAIL` does
not abort the skill — it only blocks the task's `[done]` in `gm-dev-backend`.

## A — Code Principles

### KISS (Keep It Simple, Stupid)

> Keep solutions as simple as possible. If a solution has more than 2
> alternatives, pick the most direct and readable one.

| Rule | Check | Severity |
|-------|-------------|------------|
| Method with ≤ 1 level of abstraction | Each function does ONE thing | error |
| Method with ≤ 30 lines | `wc -l` or manual count | error |
| Most direct solution chosen | No complex frameworks for simple problems | warning |
| No over-engineering | Classes/interfaces not used by the current task | warning |

### YAGNI (You Ain't Gonna Need It)

> Do not implement future functionality. Only code what the spec asks for TODAY.

| Rule | Check | Severity |
|-------|-------------|------------|
| No code "for the future" | Classes/methods not called by the task | error |
| No premature generic abstractions | Interfaces with 1 implementation | warning |
| No unsolicited features | Everything implemented maps to an RN | error |
| No excessive parametrization | Config options nobody uses | warning |

### DRY (Don't Repeat Yourself)

> Extract duplicated logic into methods, services or inheritance.

| Rule | Check | Severity |
|-------|-------------|------------|
| Code duplication < 3% | Duplicated blocks > 10 lines | error |
| Business logic not duplicated | Same rule in 2+ places → extract | error |
| Validation not duplicated | Use a validation framework (FluentValidation, etc.) | warning |
| Config not duplicated | Centralized constants, not hardcoded across several files | warning |

### SOLID

| Principle | Rule | Check | Severity |
|-----------|-------|-------------|------------|
| **SRP** | 1 class = 1 responsibility | Max 5 public methods, max 3 concerns | error |
| **OCP** | Open for extension, closed for modification | Strategy for > 3 branches in the same type | warning |
| **LSP** | Subtypes are substitutable | No `NotImplementedException` in overrides | error |
| **ISP** | Small interfaces | Max 5 methods per interface | warning |
| **DIP** | Depend on abstractions | Constructor injection, no `new` of services | error |

### Clean Code

| Rule | Check | Severity |
|-------|-------------|------------|
| Names reveal intent | `GetOverdueOrders()` not `GetOrders()` | warning |
| Parameters ≤ 4 | More than 4 → use a record/object | warning |
| Early return | Avoid nested if/else > 2 levels | warning |
| Pure functions when possible | No side effects in business logic | warning |
| Named constants | No magic numbers (`MAX_RETRY = 3` not `if (count > 3)`) | error |

## B — Code Checklist

### Errors (error — blocking)

- [ ] Method > 30 lines → refactor (Extract Method)
- [ ] Class > 300 lines → split by responsibility
- [ ] Empty catch (`catch { }`) → log or re-throw
- [ ] `Console.WriteLine` / `print` in production code → remove or use a logger
- [ ] Direct `new` of a service (DI container) → use constructor injection
- [ ] `async void` (except event handlers) → change to `async Task`
- [ ] TODO without a ticket → `TODO(author): description [TICKET-123]`
- [ ] Commented-out code removed → use git history
- [ ] Magic numbers → extract to a named constant
- [ ] Concatenated SQL → use parameterized queries / ORM

### Warnings (warning — informational)

- [ ] Method with too many abstraction levels → extract helpers
- [ ] Class with too many dependencies → apply ISP (smaller interfaces)
- [ ] Parameters > 4 → use a record/DTO
- [ ] Method does too much → split it (SRP)
- [ ] Duplicated code in 2+ files → extract to a service/shared
- [ ] Inline validation → use a framework (FluentValidation, etc.)
- [ ] Magic strings → extract to constants or enums

## C — Testing Patterns

### Test Pyramid

```
        /\
       / E2E \          ~10% — slow, expensive, fragile
      /--------\
     /Integration\       ~20% — moderate speed
    /--------------\
   /  Unit            \   ~70% — fast, isolated, cheap
  /------------------\
```

### AAA (Arrange, Act, Assert)

```csharp
[Fact]
public void CalculateTotal_WithValidItems_ReturnsSum()
{
    // Arrange
    var items = new[] { new Item(10), new Item(20) };
    var calculator = new OrderCalculator();

    // Act
    var result = calculator.CalculateTotal(items);

    // Assert
    Assert.Equal(30, result);
}
```

### Test Naming

| Stack | Format | Example |
|-------|---------|---------|
| .NET | `Method_Scenario_ExpectedResult` | `GetUser_WithValidId_ReturnsUser` |
| Java | `should ExpectedBehavior when Condition` | `shouldReturnUserWhenIdIsValid` |
| Rust | `fn test_<scenario>_<expected>` | `fn test_get_user_valid_id_returns_user` |

### Test Checklist

- [ ] At least 1 test per RN
- [ ] Error scenarios covered (contract)
- [ ] Independent tests (order does not matter)
- [ ] No external state dependency (mock/in-memory)
- [ ] Deterministic (no random, no time-dependent)
- [ ] Name describes the tested behavior
- [ ] AAA pattern (no logic in the test)
- [ ] Assertions ≤ 3 per test (ideal: 1 per behavior)

## D — Security

Canonical source of criteria: T1 base `packs/<pack-ativo>/domains/security-review/KNOWLEDGE.md`
(OWASP ASVS 5.0.0 + Top 10:2025 + Secure Code Review Cheat Sheet) —
table below updated from the 2021 list to the **Top 10:2025** (A03
Software Supply Chain Failures and A10 Mishandling of Exceptional
Conditions are new; Misconfiguration moved up to A02; Injection dropped
to A05; SSRF was absorbed into A01). Roles: this table is a shallow
reference at the gate; **deep triage of security findings** belongs to
the `gm-security-audit` skill (consumed by the `gm-dev-reviewer`, security axis).

### OWASP Top 10:2025 — Checklist

| # | Risk (2025) | Check | Severity |
|---|--------------|-------------|------------|
| A01 | Broken Access Control (SSRF absorbed) | Server-side Auth + AuthZ per object, default deny, no bypass via the direct API (P-03) | error |
| A02 | Security Misconfiguration | Secure defaults per environment, headers/TLS, debug off in prod, secrets out of the code (P-05) | warning |
| A03 | Software Supply Chain Failures | CVE triage, pinned versions, artifact/hash integrity verification (P-06) | error |
| A04 | Cryptographic Failures | Modern algorithms, dedicated password hash + salt, CSPRNG, correct IV/nonce (P-07) | error |
| A05 | Injection | Parameterized queries / ORM, contextual output encoding, allowlist (P-02) | error |
| A06 | Insecure Design | Abuse cases in new features, rate limit/quota on sensitive flows (P-10) | warning |
| A07 | Authentication Failures | Rate limiting, lockout, dedicated password hash, session management (P-03/P-07) | error |
| A08 | Software or Data Integrity Failures | Pinning/signing of artifacts and updates, protected pipeline (P-06) | warning |
| A09 | Security Logging & Alerting Failures | Security events logged without PII and with a correlated alert (P-08) | warning |
| A10 | Mishandling of Exceptional Conditions | Fail closed, errors without stack/sensitive data disclosure (P-04) | error |

### Input Validation

- Use a validation framework (FluentValidation, Jakarta Validation, etc.)
- Validate in the handler/command, not in the controller
- Size limits on strings (MaximumLength)
- Primitive types validated (do not trust casting)

### Secret Management

- [ ] No secret hardcoded in the code
- [ ] Secrets via environment variables or a secret manager
- [ ] `appsettings.json` without real secrets
- [ ] `.gitignore` excludes files with secrets

## E — Performance

### N+1 Queries

```csharp
// WRONG: N+1 queries
var orders = await context.Orders.ToListAsync();
foreach (var order in orders)
{
    order.Customer = await context.Customers.FindAsync(order.CustomerId); // N queries!
}

// CORRECT: Eager loading
var orders = await context.Orders
    .Include(o => o.Customer)
    .ToListAsync(); // 1 query
```

| Check | Severity |
|-------|------------|
| Queries in a loop → eager loading | error |
| `ToList()` before the filter → filter first | warning |
| `AsNoTracking()` on read queries | warning |
| Missing `Include()` → N+1 | error |

### Async/Await

| Check | Severity |
|-------|------------|
| `.Result` / `.Wait()` / `.GetAwaiter().GetResult()` → deadlock | error |
| Unneeded `Task.Run()` → thread pool starvation | warning |
| CancellationToken not propagated → memory leak | error |
| `ConfigureAwait(false)` in libraries | warning |

### Memory

| Check | Severity |
|-------|------------|
| IDisposable without `using` / `await using` | error |
| Static collections growing unbounded | warning |
| Streams not disposed | error |
| Event handlers not unsubscribed | warning |

### Connections

| Check | Severity |
|-------|------------|
| Connection pooling enabled | warning |
| Connection string with pooling params | warning |
| HttpClient without IHttpClientFactory | error |

## F — Automation per Stack (single source: the stack playbook)

Automation commands are **not duplicated in this skill** — see the
"Build and verification commands" / "Quality Checks" section of the
loaded stack playbook (`gm-stack-dotnet-csharp`, `gm-stack-java-quarkus`,
`gm-stack-angular`, `gm-stack-rust`), which is the **single source**.
Without a loaded playbook, apply only the manual checklist (A-E) and record
automation as "not executed".

**Interpreting Angular frontend results:** bundle budget
exceeded (`angular.json` budgets) = warning; TypeScript compilation
error = error; component without a spec = warning.

## G — Metrics

Collect and report the following metrics:

### Complexity

| Metric | Limit | Action |
|---------|--------|------|
| Cyclomatic complexity | ≤ 10 per method | Refactor if > 10 |
| Cognitive complexity | ≤ 15 per method | Refactor if > 15 |
| Lines per method | ≤ 30 | Extract Method |
| Lines per class | ≤ 300 | Split responsibility |

### Coverage

| Metric | Minimum | Action |
|---------|--------|------|
| Line coverage (new code) | ≥ 80% | Add tests |
| Branch coverage | ≥ 75% | Test all paths |
| Mutation score | ≥ 70% | Mutation testing |

### Duplication

| Metric | Limit | Action |
|---------|--------|------|
| Code duplication rate | < 3% | Extract a shared method |
| Duplicated blocks > 10 lines | 0 | Refactor immediately |

### Technical Debt

| Metric | Limit | Action |
|---------|--------|------|
| Debt ratio | < 5% | Fix accumulated issues |
| Issue density | < 1/1000 lines | Resolve critical issues |

## G2 — Severity Triage with Jev (optional, non-blocking)

Issues ambiguous between levels (e.g., a magic number that could be a hidden business
rule != plain style) can get a **calibrated second opinion**
from the Jev model before classification. Optional, exception-based use:
only when the severity is not obvious from the A-F tables. Executor: whoever has it** (e.g., primary `gm-dev` running inline) — subagents like the
`gm-dev-backend` use the curl directly below; both paths are
equivalent.

**Call (PowerShell):**

```powershell
$key = [System.Environment]::GetEnvironmentVariable("TYPESAFE_API_KEY", "User")
$state = "Issue: <issue description with a code excerpt>`nContext: <related RN or rule, if any>"
$body = @{
  state = $state; model = "jev-latest"
  questions = @{
    severidade = @{ type = "choice"; criteria = @{ bloqueia_release = "Business rule violation or production bug risk"; warning = "Technical debt or readability, no rule break"; info = "Style or suggestion, no functional effect" } }
    evidencia = @{ type = "noul"; instructions = "Does the issue have objective evidence in the code, without depending on additional context?" }
  }
} | ConvertTo-Json -Depth 10
$r = Invoke-RestMethod -Uri "https://api.typesafe.ai/v1/systemone" -Method Post -ContentType "application/json" -Headers @{ Authorization = "Bearer $key" } -Body ([System.Text.Encoding]::UTF8.GetBytes($body))
# $r.answers.severidade.choice + .confidence ; $r.answers.evidencia.noul
```

**Rules:**

- Without an API key, without network, or confidence < 0.5 → classify from the
  A-F tables and move on (the Jev triage did not happen — do not mention it in the report)
- Confidence ≥ 0.5 → use the suggested severity and record it in the report:
  `severity: <level> (Jev, conf. <0.00-1.00>)`
