<p align="center"><a href="i18n-create-a-locale.md">English</a> | <a href="i18n-create-a-locale.pt-br.md">Português (Brasil)</a></p>

# Criar um novo idioma para o Golmet

Adicione ao Golmet um idioma que ele ainda não tem (ex.: francês `fr`) **sem esperar um novo release**. O idioma vive fora do binário, numa pasta ou no pack da sua organização, e o CLI o carrega sozinho. Para só usar ou trocar de idioma, veja [Usar e trocar de idioma](i18n-use-and-switch-language.pt-br.md). Referência completa: [`golmet i18n`](../reference/i18n.pt-br.md).

## O que você produz

Quatro arquivos lado a lado, **sem subpastas por idioma**:

```
<pasta>/
  fr.yaml            # frases traduzidas (chave: valor)
  fr.manifest.json   # hash do inglês, cobertura, reviewed
  fr.glossary.yaml   # termos com tradução fixa
  overrides.yaml     # terminologia da organização (compartilhado)
```

A `<pasta>` pode ser `packs/<sua-org>/i18n/cli/` (descoberta automática em quem instala o pack) ou qualquer pasta informada com `--dir` ou `GOLMET_EXTRA_LOCALES_DIR`. Uma subpasta por idioma **não é encontrada**.

## Passo a passo

**1. Gerar o esqueleto**

```bash
golmet i18n scaffold fr --dir ./packs/minha-org/i18n/cli
```

Cria o pacote com todas as frases (~1.400) copiadas em inglês como ponto de partida. Não sobrescreve idioma existente sem `--force-confirm` e recusa `en` e `pt-BR` (embarcados).

**2. Traduzir**

Em `fr.yaml`, troque **só os valores**; as chaves não mudam. Regras que o lint cobra:

- mantenha os placeholders (`%s`, `%d`, `%q`, `%v`) na **mesma ordem** do inglês;
- mantenha os blocos de plural `{count, plural, one {…} other {…}}` com `other`;
- não traduza comandos, flags, IDs, caminhos de arquivo nem nomes de tools;
- termos fixos vão em `fr.glossary.yaml` (`termo: tradução`, sem valores vazios);
- terminologia só da sua organização vai em `overrides.yaml` (a chave precisa existir no catálogo inglês).

**3. Validar**

```bash
golmet i18n lint --locale fr --dir ./packs/minha-org/i18n/cli
```

Exit `0` = sem erros, `1` = erros, `2` = uso incorreto. Checa: `coverage`, `placeholder`, `icu`, `no-leak` (português vazando em idiomas latinos), `glossary`, `overrides` e `staleness`. Avisos não bloqueiam; erros sim.

**4. Acompanhar**

```bash
golmet i18n status fr    # cobertura e frases ainda em fallback inglês
golmet i18n diff fr      # faltantes, desatualizadas (stale) e órfãs
```

Tradução parcial já funciona: o que falta aparece em inglês.

**5. Ativar**

```bash
golmet i18n config --locale fr
```

**6. Revisar e publicar**

Um revisor diferente de quem traduziu confere o texto (de preferência nativo) e muda `reviewed` para `true` no manifest. Publique o pack (`golmet pack publish`) para o time receber via `golmet pack update`.

## Manutenção

Após atualizar o Golmet, rode `golmet i18n diff fr`, traduza as frases faltantes ou stale e repita o `lint`.

## Problemas comuns

| Problema | Causa | Solução |
|---|---|---|
| `scaffold` recusa o idioma | já existe, ou é `en`/`pt-BR` | `--force-confirm` para recriar um existente |
| O idioma não aparece no `status` | subpasta por idioma, ou pasta fora do alcance | arquivos planos em `i18n/cli/`; ou `--dir`/`GOLMET_EXTRA_LOCALES_DIR` |
| Erro de `placeholder` | `%s`/`%d` removido ou reordenado | reproduza os placeholders na ordem do inglês |
| Erro de `icu` | plural sem `other` ou chaves desbalanceadas | corrija o bloco `{count, plural, …}` |
| `no-leak` com `não`, `você` | português colado na tradução | traduza essas frases |
| Staleness `stale` após atualizar | o inglês mudou | `golmet i18n diff` e atualize as frases listadas |

## Veja também

- [Idioma na abordagem agêntica](i18n-agents-and-language.pt-br.md): criar um idioma com ajuda de IA (`gm-i18n-locale`) e regras de revisão.
