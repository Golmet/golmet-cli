<p align="center"><a href="README.md">English</a> | Português (Brasil)</p>

<p align="center">
  <a href="https://github.com/Golmet">
    <img src="banner-golmet.png" alt="GOLMET — the stone guardian of your product's documented truth" width="640">
  </a>
</p>

<h1 align="center">golmet-cli</h1>

<p align="center">
  <a href="https://www.npmjs.com/package/golmet-cli"><img src="https://img.shields.io/npm/v/golmet-cli.svg" alt="npm version"></a>
  <a href="https://www.npmjs.com/package/golmet-cli"><img src="https://img.shields.io/npm/dw/golmet-cli.svg" alt="npm downloads"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="MIT License"></a>
</p>

## O problema que o Golmet resolve

Todo time conhece a pergunta. "Por que essa feature saiu assim?" Quase
sempre ninguém sabe responder com confiança. Os requisitos ficam num
documento que ninguém relê. A especificação é um diagrama desenhado uma
vez, no começo do projeto, e nunca mais atualizado. O código sai do jeito
que dá.

Quando alguém pergunta de novo, a resposta vira um chute. "Imagino que
tenha sido o analista que decidiu assim." Três meses depois, nem o
analista lembra.

Perder um requisito dói. Perder a confiança dói mais. A cada decepção, a
documentação cai mais um degrau, até o dia em que **ninguém confia mais
nela**. Ela está sempre desatualizada, sempre incompleta, sempre em outro
lugar. Então o time para de escrever. E quando um dev ou o analista vai
embora, o conhecimento do que ele fez vai junto. O porquê de cada decisão
nunca esteve no documento, só na cabeça de quem decidiu.

O Golmet ataca esse ciclo de frente. É um workflow em que a IA escreve
código guiado por requisitos escritos. Cada requisito vira um documento
que descreve o comportamento esperado do sistema. A cada validação, antes
de qualquer merge, o Golmet **compara o que o documento promete com o que
o código entrega**. Quando documento e código contam a mesma história, a
validação confirma. Se o código deixou de entregar algo que o documento
promete, o Golmet aponta a divergência com o arquivo e a linha, em vez de
deixar o erro passar em silêncio.

É assim que a documentação volta a ser a parte confiável do projeto. O
que ela diz, o sistema faz. O que o sistema faz, a documentação explica.

## O que o Golmet faz, na prática

O Golmet organiza tudo em dois níveis, a **Organização** e o projeto. O
analista abre a pasta da empresa e roda `golmet init`. Nasce a
**Organização**, o `golmet.yaml` que declara os produtos, a constituição
e o índice. Dentro dela ele cria o projeto de um produto, que nasce com os
documentos certos já no lugar. O `PROJECT_CHARTER.md` declara o que o
produto é, e o `REQUIREMENTS.md` traz as regras de negócio, uma por
seção, cada uma com estado e dono.

Nem todo projeto começa do zero. Quando o sistema já existe em produção,
com histórico, a jornada começa pela **engenharia reversa**. O GOLMET
congela o código-fonte e o transforma em verdade documentada, isto é,
modelos, contratos e regras de negócio. Toda afirmação carrega o arquivo,
a linha e o hash. O kit então semeia a fila de candidatos e entrega a
você a leitura guiada do legado, para você planejar o workflow novo sobre
a verdade documentada e não sobre a memória do modelo. Veja [engenharia
reversa](docs/concepts/reverse.pt-br.md).

Então o ciclo diário começa. O cliente pede a feature "agendamento com
confirmação de vaga", e o requisito entra no REQUIREMENTS como uma seção
`## RN-001 — ...`. Cada regra carrega **evidência**, isto é, o arquivo, a
linha e o hash do código que a implementa. Dali em diante a spec técnica
desce para `specs/`, a task para `delivery/`, e o código sai.

Antes de qualquer merge, alguém roda `golmet validate`, e o kit faz três
conferências. A regra RN-001 aponta para código que existe? O hash bate
com o HEAD? A spec está desatualizada? O que divergiu aparece e não
mergeia.

Quando o projeto termina, o que sobra não é um Word esquecido. É um
**pacote de conhecimento** com o que o trabalho produziu. Ele guarda as
normas de como aquela organização trabalha, os padrões que os projetos
revelaram e a fundação de domínio pesquisada. O próximo projeto começa
com tudo isso já carregado.

**IA em todo o ciclo.** O Golmet não é um validador solitário. Ele vem
com um workflow de skills `gm-*` que a sua IA executa. A IA elicita os
requisitos com você, escreve a spec, escreve o código com testes verdes
contra a spec aprovada e revisa o código contra essa mesma spec. A
documentação deixa de ser o que ninguém tem tempo de fazer.

## O modo recomendado

> **Para extrair o máximo do Golmet, use Organização + perfil FULL + Opencode.**
> Este é o caminho testado, e é o que este guia segue. A Organização dá a
> você a estrutura e o conhecimento compartilhado. O perfil FULL instala o
> workflow completo no seu engine, a ferramenta onde as skills de IA
> rodam. O Opencode é o engine onde toda capacidade do kit roda sem
> redução. Outros engines funcionam também. Com o perfil essencial, o kit
> vive versionado no repo. Ainda assim, é neste modo que nada falta.
> Detalhes em [docs/recommended.pt-br.md](docs/recommended.pt-br.md).

## Getting started (os 5 minutos)

```bash
# instalar (npm — a via principal; o launcher despacha o binário da sua plataforma)
npm install -g golmet-cli

# onboard: engine + skills + catálogo MCP + doctor, um comando
golmet install --engine opencode

# inicializar (o wizard pergunta o que criar)
golmet init

# os primeiros comandos, na ordem
golmet validate   # o workspace contra o METHODOLOGY v1 — exit ≠ 0 bloqueia o CI
golmet lint       # a varredura estrutural determinística (L1–L15)
golmet doctor     # a saúde do ambiente (S1–S5, checks de máquina)
golmet status     # o dashboard dos estados das entidades
```

> A atualização depende do canal de instalação. Instalações **Go/binário**
> usam `golmet upgrade` para o self-update. Instalações npm usam
> `npm update -g golmet-cli`.

## A documentação

A doc pública é escrita como uma **jornada**, um caminho que você segue
em ordem. Comece no primeiro passo e deixe cada página preparar o passo
seguinte.

| Doc                                                                                      | O que é                                                                                                                                        |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| [Primeiros passos (os tutoriais em PT)](docs/getting-started/00-por-que-golmet.pt-br.md) | **Comece aqui.** Por que o Golmet existe, e a jornada pela Organização, o projeto, o trabalho com IA, o ciclo de uma feature e o que sobra no fim |
| [docs/concepts/overview.pt-br.md](docs/concepts/overview.pt-br.md)                       | **O que o Golmet entrega**, o mapa completo em uma página com tudo camada por camada (os tutoriais mostram a jornada, este é o mapa)            |
| [docs/concepts/artefatos.pt-br.md](docs/concepts/artefatos.pt-br.md)                     | A arquitetura de artefatos, isto é, para que serve cada documento, o que o alimenta e o que ele alimenta                                                |
| [docs/recommended.pt-br.md](docs/recommended.pt-br.md)                                   | O modo recomendado (Organização + FULL + Opencode), e o que você perde sem ele                                                                |
| [docs/concepts/](docs/concepts/)                                                         | Os conceitos em profundidade, da organização e do versionamento às camadas de conteúdo, profile, conhecimento e self-governing                          |
| [docs/METHODOLOGY.pt-br.md](docs/METHODOLOGY.pt-br.md)                                   | A spec normativa (v1), o contrato que todo check enforça                                                                                      |
| [docs/reference/compatibility.md](docs/reference/compatibility.pt-br.md)                 | A matriz real MCP x engine, verificada célula a célula e travada por testes, com marcas honestas de "não verificado"                              |
| [docs/reference/](docs/reference/)                                                       | Referência: os 20 commands e as 23 tools MCP                                                                                                    |
| [docs/guides/](docs/guides/) | Guias práticos: usar e trocar o idioma do CLI, e criar um novo locale, e idioma na abordagem agêntica |
| [docs/reference/lint.pt-br.md](docs/reference/lint.pt-br.md)                             | As camadas do lint em profundidade, com o que cada check (L1-L15) valida, por que existe, um exemplo de finding e o teste que trava                   |
| [CHANGELOG.md](CHANGELOG.md)                                                             | Onda por onda, com a motivação real de cada mudança                                                                                                            || [LICENSE](LICENSE)                                                                       | MIT                                                                                                                                            |

Depois de cada release, o site público renderiza esta árvore de
documentação. O repo é a fonte, e o site é um render dela.

## Desinstalação

`golmet uninstall` remove a estrutura global do Golmet por camadas. Ele
lê primeiro o estado real da sua máquina, a partir do manifest, do
`personal.json` e da config do engine. Tudo vem selecionado por padrão,
MENOS o pack, e o repositório remoto do pack nunca é tocado. As flags são
`--only <csv> --yes` para rodar sem interação, além de `--dry-run` e
`--json`.

## Development

O CLI é escrito em **Go 1.22+**, no módulo `github.com/Golmet/golmet-cli`.
A única dependência externa é a
[spf13/cobra](https://github.com/spf13/cobra). **639 testes Go**
(unitários + integração + e2e do binário) sustentam o estado atual.

```bash
go build ./...            # build
go build -o golmet ./cmd/golmet   # binário local
go test ./...             # testes
go vet ./... && gofmt -l . # obrigatórios antes de commitar
```

## Roadmap · Contributing · Licença

O plano de marcos vive no [ROADMAP.md](ROADMAP.pt-br.md), onde F1 é este
release, F2 é o site de docs e F3 é o fluxo de contribuição e a migração
de workspace. As contribuições seguem o
[CONTRIBUTING.pt-br.md](CONTRIBUTING.pt-br.md), onde testes table-driven e
`gofmt` são obrigatórios. A licença é [MIT](LICENSE).
