# HUMANIZE — READMEs golmet-cli (reescrita do zero, EN + PT-BR)

> Data: 2026-12-07 · Modo: clareza (base primária) + neurociencia-atencao-leitor (apoio)
> Leitor pretendido: dev técnico se deparando com a documentação do GOLMET pela primeira vez (declarado pelo operador)
> Fundação: clareza-textual v1.0.0 + neurociencia-atencao-leitor v1.0.0 (válidas até 2027-05-30)
> Diretrizes do operador: prosa corrida com ZERO `:` e ZERO `—` de pausa; reescrita do zero, reinterpretada; títulos H2 são API do pipeline de sync (intocados).

## Resumo

README.md e README.pt-br.md reescritos do zero na branch `docs/review` (fonte durável), com a mesma prosa nova espelhada nas 16 páginas geradas do site. Abertura do problema parte da pergunta universal dos times; ciclo diário recontado em parágrafos de uma ideia; jargão (Organization, engine, evidência, knowledge package) definido na primeira aparição. Verificação mecanizada zero `:`/`—` em prosa nos 18 arquivos. Espelho do site OK.

## Principais reescritas

| Antes | Depois | Por quê |
|-------|--------|---------|
| "Inside it he creates" (antecedente duplo) | "Inside the Organization he creates" | AP-02 (clareza-textual) |
| "Golmet exists for that: …" | "Golmet exists to restore that trust. Documentation becomes…" | P-07 (clareza-textual) |
| "The new workflow is planned…" | "You plan the new workflow…" | P-04 (clareza-textual) |
| "runs `golmet init`: the Organization is born — the golmet.yaml" | "runs `golmet init`. The Organization is born, the golmet.yaml" | diretriz do operador |
| "O Golmet existe para isso: fazer…" | "O Golmet existe para devolver essa confiança." | P-07 (clareza-textual) |
| "stale" sem definição | "desatualizada" / evidência explicada como arquivo, linha e hash | P-11 (clareza-textual) |

## Verificação final

- Checklist dos modos aplicado à reescrita — OK; resíduo de `:`/`—` em prosa — zero (varredura mecanizada)
- Leitura simulada — abertura em ordem contexto → detalhe, atores nomeados, jornada navegável
- Fórmula de legibilidade — triagem apenas (P-10)

## Pendências factuais para decisão do operador (não alteradas)

1. Divergência L1–L10 (code block) vs L1–L14 (tabela) no README.pt-br.md
2. Ao publicar os READMEs em `main`, re-rodar `npm run cli-docs:fetch` no site para a sincronização oficial
