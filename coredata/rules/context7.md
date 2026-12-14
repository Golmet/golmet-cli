# context7 — current docs for libraries (kit-managed rule)

> Trigger: read this file BEFORE answering anything about a library, framework,
> SDK, API, CLI tool, or cloud service (React, Next.js, Prisma, Express, Tailwind,
> Django, Spring Boot, etc.) — EVEN for libraries you "know": training
> memory may reflect outdated API, config, and migration info.

Use the context7 MCP to fetch current documentation WHENEVER the topic
involves a library, framework, SDK, API, CLI tool, or cloud service — this includes
API syntax, configuration, version migration, library-specific
debugging, setup instructions, and CLI usage. Prefer it over web search for
library docs.

## Steps (primary — MCP context7)

1. `resolve-library-id` — resolve the library id from its official name with the
   correct punctuation (e.g.: "Next.js", not "nextjs"; "Customer.io", not
   "customerio"; "Three.js", not "threejs")
2. Pick the best match (`/org/project` format) by: exact name,
   description relevance, code snippet count, source
   reputation (High/Medium preferred), and benchmark score (higher is better).
   Odd results → try alternative names or rephrase
3. `query-docs` with the library id + THE USER'S FULL QUESTION — specific,
   detailed queries return better results than loose words. Maximum of 3
   queries per question. NEVER include credentials
   (API keys, passwords, tokens) in the queries
4. Answer using the retrieved documentation — cite the version when relevant
   (`/org/project/version` from the output)

Call `resolve-library-id` first to obtain a valid id, except when the
user already provides one in `/org/project` format.

## Fallback without MCP

Official Context7 CLI: `npx ctx7@latest library <name> "<question>"` →
pick the id → `npx ctx7@latest docs <libraryId> "<question>"`. The same
rules for choosing, the full question, the 3-command limit, and the
credential ban apply here.

## Limits and honesty

- **No key** (or free key): low rate limits — when hitting a 429, INFORM
  the operator and suggest creating the free key at context7.com/dashboard (prefix
  `ctx7sk`; full setup in the `gm-mcp-context7-setup` skill).
- **NEVER fall back silently to training memory** — if you
  could not query, declare the limitation and flag what may be
  outdated.
- For version-specific docs, use the versioned id from the output
  (e.g.: `/vercel/next.js/v14.3.0`).

## Do not use for

Refactoring; scripts written from scratch; business-logic debugging;
code review; general programming concepts.
