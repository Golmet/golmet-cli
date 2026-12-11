---
name: gm-apicontracts
description: >-
   API_CONTRACTS.md (endpoints per group, conventions) and ERROR_CATALOG.md (validation 400 / business 422 / resource 404) from DATA_MODEL and the RNs.
requires: [file, edit, write]
---


# gm-apicontracts — API Contracts

Generates `<Produto>/specs/API_CONTRACTS.md` and `<Produto>/specs/ERROR_CATALOG.md`
from the data model and the business rules.

## References

- RN entity (`## RN-NNN — <title>` sections): METHODOLOGY §7.2
- Workspace layout (`specs/` folder): METHODOLOGY §2

## Path resolution

Workspace artifacts follow the METHODOLOGY §2 layout — output goes to
`specs/API_CONTRACTS.md` and `specs/ERROR_CATALOG.md`.

**Fallback rule (transition):** when **READING** an artifact, check first
the new path (e.g., `specs/DATA_MODEL.md`); if it does not exist, use the
legacy path at the workspace root (e.g., `DATA_MODEL.md`). When **WRITING/GENERATING**, use
the new path always. Workspaces not yet adopted remain readable
during the transition.

## Reads (upstream)

- `<Produto>/specs/DATA_MODEL.md` (essential — entities, fields, types; fallback: workspace root)
- `<Produto>/REQUIREMENTS.md` §5 (Business Rules) and §7 (Use Cases)
- `<Produto>/reverse/LEGACY_CONTEXT.md` (if it exists, for existing endpoints; fallback: workspace root)

## Generates (downstream)

- `<Produto>/specs/API_CONTRACTS.md`
- `<Produto>/specs/ERROR_CATALOG.md`

## Never edits

- `REQUIREMENTS.md`
- `DATA_MODEL.md`
- `golmet.index.json` (the kit is the only writer)

## Capabilities

- `file` — read DATA_MODEL.md, REQUIREMENTS.md, LEGACY_CONTEXT.md and write API_CONTRACTS.md, ERROR_CATALOG.md
- `ask` — for contract ambiguities (no native ask: ask in chat and STOP — never guess)

## Error mode

`strict` — if the contracts are not generated, the UI spec flow cannot proceed.

## Confidence propagation (legacy)

- Claims derived from an RN induced by reverse engineering **inherit the confidence mark of the source RN** (the `**Confidence:**` field in REQUIREMENTS.md).
- Scale: High → 🟢 CONFIRMED · Medium → 🟡 INFERRED · Low → 🔴 GAP.
- **Golden rule:** when in doubt, the lower level.
- When available, attach the reverse-analysis evidence (`[file:line @hash]`) — **a claim without evidence never gets 🟢**.

## Commit format

```
docs: add api contracts and error catalog for <produto>
```

## Workflow

> **Language rule:** Documents in the client's language (PT-BR default). Section titles, descriptions, error messages and friendly names in the agreed language. Only technical identifiers (HTTP codes, JSON field names, enum keys, Mermaid notation) stay in the original.
>
> **Database column naming rule:** When documenting table columns (e.g., in audit table sections, field mappings, or references to DATA_MODEL.md), column names MUST be in **UPPERCASE** per the container conventions (e.g., `CTR_DTH_INC`, not `ctr_dth_inc` nor `dataHora`). This applies to any database column reference in API_CONTRACTS.md or ERROR_CATALOG.md.

### Phase 1 — Discover the target API

Before modeling endpoints, identify **which is the correct API project** where the endpoints will be implemented:

1. Read `PROJECT_CHARTER.md` §1.1 — product repos with branch and HEAD (METHODOLOGY §7.1)
2. Search the filesystem for API projects related to the registered repos:
   - Search neighboring directories for the product's API repo (e.g., `<name>-API/`)
   - Search for stack markers (application configuration files, route definitions) to understand the URL pattern
3. **Precedence rule**: the product's dedicated API is the source of truth for the base URL.
4. Use `LEGACY_CONTEXT.md` only as a **reference** for endpoints that already exist in the legacy — not as the pattern for the new API

### Phase 1b — Learn from sibling workspaces

Before modeling, check whether other workspaces of the same organization container exist and learn their conventions:

1. Search for `specs/API_CONTRACTS.md` in existing workspaces (fallback: workspace root)
2. Extract the organization's **general conventions**:
   - URL format (with/without the `/api` prefix)
   - Error envelope (array vs object)
   - Pagination (offset vs cursor-based)
   - Date format (ISO, MM/YYYY, contextual)
   - Standard HTTP codes
   - Custom headers (Include-Fields, Exclude-Fields)
3. Document these conventions in the "General Conventions" section of `API_CONTRACTS.md`
4. If sibling workspaces exist and use patterns different from what you plan, prioritize consistency with the existing project

### Phase 2 — Model contracts

5. Read `DATA_MODEL.md` — tables, columns, types, PKs, FKs, enum values (column comments like `1=Block, 2=Warn only`)
6. Read `REQUIREMENTS.md` §5 — EARS RNs that become API validations
7. Read `REQUIREMENTS.md` §7 — use cases that become endpoints
8. Read `LEGACY_CONTEXT.md` (if it exists) — existing endpoints as reference only
9. For each endpoint, define:
   - HTTP method and path
   - Request body/params (fields, types, requiredness)
   - Response body (structure, fields, envelope)
   - Status codes
   - Field validations (derived from EARS RNs)
   - **"Used in"** — which screen/component/feature consumes the endpoint
10. For each column with fixed values in DATA_MODEL.md, create a **Value Objects (Enums)** section in General Conventions
11. For each RN validation, register the corresponding error in ERROR_CATALOG.md
12. Write `specs/API_CONTRACTS.md` and `specs/ERROR_CATALOG.md`
13. Run `golmet validate` (post-write checkpoint) — or note the pending item if the kit is not available

### Pagination Decision

For each listing endpoint, decide between:

| Strategy | When to use |
|------------|-------------|
| **No pagination** (direct array) | Small, static volumes (< 100 records, no growth) |
| **Cursor-based** | Large lists, continuous growth, infinite scroll, mutable data (frequent insertion/removal) |
| **Offset-based** (page/size) | Lists with manual pagination ("Previous/Next" controls), data stable during the session |

If the estimated volume is not clear in DATA_MODEL.md or REQUIREMENTS.md, use `ask` to ask.

### Response Envelope

| Response type | Envelope |
|-----------------|----------|
| Single resource | Returned **directly**, no envelope |
| Paginated list | `{ content, nextCursor/offset, hasNext/totalPages }` |
| Unpaginated list | Direct array `[]` |

### Dates

The format varies by the field's semantic context:

| Context | Format | Example |
|----------|---------|--------|
| Event date (creation, business occurrence) | `YYYY-MM-DD` | `2026-08-01` |
| Validity date (start, end) | `YYYY-MM-DD` | `2026-12-31` |
| Month/year date (manufacturing, expiry) | `MM/YYYY` | `01/2026` |
| Timestamp (audit) | `YYYY-MM-DDTHH:mm:ssZ` | `2026-08-01T10:30:00Z` |

Map each date field to the corresponding format per its business context. Do NOT use generic ISO for everything.

## Template — API_CONTRACTS.md

```markdown
# API Contracts — [System Name]

> **Derived from:** DATA_MODEL.md, REQUIREMENTS.md (RN-001, RN-002)
> **Last updated:** DD/MM/YYYY

---

## General Conventions

**Partial contract / in review (FULL):** endpoints or RNs still under review —
mark the open fields as `TBD` in the contract (endpoint status
under review), list them in the run's pending checklist and
NEVER invent a payload/error code by omission.

### Base URL

[Base URL following the project convention. E.g., `/api` without a version prefix, or another adopted convention.]

### Date Format

| Context | Format |
|----------|---------|
| Event dates | `YYYY-MM-DD` (ISO 8601) |
| Month/year dates | `MM/YYYY` |
| Timestamps | `YYYY-MM-DDTHH:mm:ssZ` |

### Response Envelope — Paginated Listings

[Cursor-based or offset, decided per the pagination workflow]

```json
{
  "content": [...],
  "nextCursor": null,
  "hasNext": false
}
```

### Response Envelope — Single Resource

Individual resources are returned directly, without an envelope:

```json
{ "id": 12345, "field": "value" }
```

### Error Envelope

Always an array, even for a single error:

```json
[
  {
    "id": null,
    "message": "Error description",
    "field": "fieldName",
    "detail": null
  }
]
```

For validation errors with multiple fields:

```json
[
  { "id": null, "message": "Required field", "field": "categoriaId", "detail": null },
  { "id": null, "message": "Invalid date", "field": "data", "detail": null }
]
```

### Pagination (Parameters)

| Parameter | Type | Default | Description |
|-----------|------|--------|-----------|
| `cursor` | string | `null` | Cursor for the next page (Base64 of the last ID) |
| `limit` | integer | `50` | Items per page (max 100) |

### HTTP Codes Used

| Code | Situation |
|--------|----------|
| `200 OK` | Successful read |
| `201 Created` | Resource created successfully |
| `204 No Content` | Successful deletion |
| `400 Bad Request` | Validation error in the submitted data |
| `404 Not Found` | Resource not found |
| `409 Conflict` | Data conflict |
| `422 Unprocessable Entity` | Business rule violated |
| `500 Internal Server Error` | Generic server error |

### Value Objects (Enums)

For each enum/integer field with fixed values, document the possible values and their meanings:

```markdown
#### TipoAcao

| Code | Description | Effect |
|---|---|---|
| 1 | Block | Prevents the operation |
| 2 | Warn only | Does not block, only records an observation |

#### TipoMovimentacao

| Code | Description |
|---|---|
| 1 | Inbound (Receipt) |
| 2 | Outbound (Dispatch) |
| 3 | Both (Inbound and Outbound) |
```

**How to derive:** From DATA_MODEL.md columns with commented fixed values (e.g., `1=Block, 2=Warn only`) and from the domain concepts in REQUIREMENTS.md §4.

### Type Glossary

| Type | Meaning | Usage |
|---|---|---|
| Long | 64-bit integer | Entity IDs |
| Integer | 32-bit integer | Small IDs, enums, FKs |
| String(N) | Text with N characters | Codes, descriptions |
| Boolean | True/False | Flags |

---

## 1. [Group Name: Master Data / Operations / ...]

All endpoints in this section are `GET` without a request body. Endpoints without pagination return full arrays (small, static volumes). Endpoints with pagination use [cursor-based/offset].

---

### 1.1 [Resource Name]

```
GET /[path]
```

**Pagination:** [cursor-based / offset / none]

**Query Params:**

| Parameter | Type | Required | Description |
|-----------|------|-------------|-----------|
| `param1` | string | No | Filter... |

**Header Params:**

| Parameter | Type | Required | Description |
|-----------|------|-------------|-----------|
| `Include-Fields` | string (CSV) | No | List of fields to return |
| `Exclude-Fields` | string (CSV) | No | List of fields to not return |

**Response `200 OK`:**

```json
[
  { "id": 1, "field": "value" }
]
```

**Used in:** [Screen/Component that consumes this endpoint]

---

## 2. [Group Name: Operations]

### 2.1 [Method] /[path]

**Related RNs:** RN-001, RN-002

**Request:**

```json
{
  "field": "type (required/optional)"
}
```

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| field | String | Yes | Description |

**Response 201:**

```json
{
  "id": 1,
  "field": "value"
}
```

**Status codes:**

| Code | Condition |
|--------|----------|
| 201 | Resource created successfully |
| 400 | Required field missing |
| 422 | Business rule violated (see ERROR_CATALOG.md) |

**Validations:**

| Condition | Error | HTTP |
|----------|------|------|
| Required field missing | "Required field: {field}" | 400 |
| Business rule violated | Specific message | 422 |

**Used in:** [Screen/Component]

---

## 3. Common Patterns

### 3.1 Dates

| Context | Format |
|----------|---------|
| [context 1] | `YYYY-MM-DD` |
| [context 2] | `MM/YYYY` |
```

## Template — ERROR_CATALOG.md

```markdown
# Error Catalog — [System Name]

> API errors foreseen in contract. Unforeseen support incidents
> go in KNOWN_ERRORS.md (if the workspace maintains it — boundary: contract-
> foreseen vs real incident).

---

## 1. Validation Errors (400)

| Code | Field | Message | RN | HTTP |
|--------|-------|----------|----|------|
| ERR-001 | nome | Required field | RN-001 | 400 |
| ERR-002 | email | Invalid email format | RN-002 | 400 |

## 2. Business Errors (422)

| Code | Field | Message | RN | HTTP |
|--------|-------|----------|----|------|
| ERR-010 | dataVencimento | Expired record | RN-003 | 422 |
| ERR-011 | quantidade | Minimum 1, quantity > 0 | RN-004 | 422 |

## 3. Resource Errors (404)

| Code | Field | Message | RN | HTTP |
|--------|-------|----------|----|------|
| ERR-020 | id | Resource not found | — | 404 |
```

## Edge Cases

- **No target API found**: ask via `ask` where the endpoints will be implemented before modeling — do not assume the legacy monorepo as the base URL. No native ask: ask in chat and STOP — never guess.
- **Sibling workspaces with conflicting conventions**: prioritize consistency with the existing project; if the conflict persists, document the decision in the "General Conventions" section.
- **DATA_MODEL.md without commented fixed-value columns**: do not invent enums — document only the Value Objects derivable from the commented columns and from the §4 concepts of REQUIREMENTS.md.
- **Undefined listing volume**: use `ask` to decide the pagination strategy (no pagination / cursor / offset) instead of choosing arbitrarily.
- **Endpoint existing only in the legacy**: document it as a reference coming from LEGACY_CONTEXT.md — it does not become a contract of the new API.

---

compatibility: multi-engine

> **Checkpoint degradation:** the `post-write: validate` checkpoint depends on the golmet kit being available. Without the kit, the skill keeps working — the checkpoint becomes "run `golmet validate` manually" after writing.
## Convergence with the minimum twin (FULL)

The minimum twin `gm-apicontracts` published in the kit covers the essential flow. This edition
FULL preserves the INTEGRAL twin (no minimum step removed) and adds the
FULL pipeline extras (sections marked "FULL" in this document). Minimum and FULL sections coincide in this item — the minimum had already consolidated the source's FULL content.
