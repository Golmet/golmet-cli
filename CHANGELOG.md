# Changelog

This changelog is **generated automatically by
[git-cliff](https://git-cliff.org)** from
[Conventional Commits](https://www.conventionalcommits.org) at each release
(Keep a Changelog layout, SemVer via the `version` workflow).

- **Per-release notes**: see the [Releases
  page](https://github.com/Golmet/golmet-cli/releases) — each release ships
  its section as notes plus the full generated `CHANGELOG.md` as an asset.
- **Contribution rules**: Conventional Commits are enforced by CI
  (`feat` → minor, `fix` → patch, `!`/`BREAKING CHANGE:` → major, other
  types don't cut a release) — see [CONTRIBUTING.md](CONTRIBUTING.md).

## Unreleased

### Added

- `gm_score_ambiguity` (MCP, tool 16): score de ambiguidade determinístico
  do fluxo gm-clarify — recebe as 5 marcações C1–C5 do item e soma os
  pesos da rubrica v1 (30/25/20/15/10, limiar 70) por aritmética pura;
  devolve score, classificação (`clear`/`ambiguous`), ação
  (`rn_candidate`/`pend_followup`) e detalhe por critério. O LLM julga os
  critérios; a tool garante a soma e o gate >= 70. Campo ausente,
  não-booleano ou extra vira tool-error.
