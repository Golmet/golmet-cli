# PEDIDO — import Confluence (fixture fixture-001)

Pedido EXPLÍCITO do operador (gatilho manual — IMP-007):

- **Origem**: Confluence site `techminds.atlassian.net`, space `DOCS`
- **Páginas** (por page id):
  - `123456` — "Guia de Instalação" (versão 3)
  - `123457` — "Runbook de Deploy" (versão 7) — SEM acesso para o usuário autorizado (permissão negada — P-06)
- **Módulo de destino**: `Lumen` (produto do workspace de docs)

Restrições confirmadas no pedido:

- Somente leitura (nenhuma tool de escrita).
- Destino: `Lumen/import/confluence/` — nada em `specs/` ou `reverse/`.
- Proveniência obrigatória: URL, space, page id, versão.

Resultado esperado do lote: 1 página importada (123456), 1 erro de
permissão (123457, registrado no resumo sem retentativa), resumo gravado
em `Lumen/import/confluence/IMPORT_2026-11-17-101000.md`.
