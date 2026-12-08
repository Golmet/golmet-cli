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
- `gm_score_ambiguity` v2: camada determinística de texto + juízes
  replicados (base T1 requirements-ambiguity — P-03/P-04/P-05/P-07/P-08).
  Novo input `text`: detectores determinísticos por função pura
  (regexp/unicode, sem NLP externo) — léxico versionado de weak phrases
  PT-BR/EN (P-03: EN citado de NASA SATC + INCOSE GtWR v4; PT-BR é
  derivação da org) com exceção de âncora de métrica ("adequado:
  p95 < 200 ms" não é flagged), flags estruturais EARS (P-04: sujeito +
  ação obrigatórios, condição/gatilho opcionais) e singularidade de
  modais (P-05) — todo finding com evidência (termo, ocorrências,
  posição, trecho; P-07) e `suggest_markings` apenas com derivação
  suportada por evidência (c2 ← weak phrase; c4 ← sem sujeito).
  Novo input `markings`: 1..10 juízes replicados — maioria simples por
  critério; empate = fail-closed (`met=false` + `divergent_criteria`),
  pois a variância de juiz (não a aritmética) é o elo fraco medido no
  experimento (P-08). Compat v1 preservado: `c1`..`c5` diretos continuam
  = 1 juiz com resultado idêntico; sem markings, o output traz só os
  blocos determinísticos (sem score).
