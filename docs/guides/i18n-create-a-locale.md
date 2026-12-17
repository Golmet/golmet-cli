<p align="center"><a href="i18n-create-a-locale.md">English</a> | <a href="i18n-create-a-locale.pt-br.md">Português (Brasil)</a></p>

# Create a new language for Golmet

Add a language Golmet doesn't have yet (e.g. French `fr`) **without waiting for a new release**. The language lives outside the binary, in a folder or in your organization's pack, and the CLI loads it by itself. To only use or switch languages, see [Use and switch language](i18n-use-and-switch-language.md). Full reference: [`golmet i18n`](../reference/i18n.md).

## What you produce

Four files side by side, **with no per-language subfolders**:

```
<folder>/
  fr.yaml            # translated phrases (key: value)
  fr.manifest.json   # English hash, coverage, reviewed
  fr.glossary.yaml   # terms with a fixed translation
  overrides.yaml     # organization terminology (shared)
```

`<folder>` can be `packs/<your-org>/i18n/cli/` (auto-discovered wherever the pack is installed) or any folder given with `--dir` or `GOLMET_EXTRA_LOCALES_DIR`. A subfolder per language is **not found**.

## Step by step

**1. Generate the skeleton**

```bash
golmet i18n scaffold fr --dir ./packs/my-org/i18n/cli
```

Creates the package with every phrase (~1,400) copied in English as a starting point. It won't overwrite an existing language without `--force-confirm`, and it refuses `en` and `pt-BR` (embedded).

**2. Translate**

In `fr.yaml`, change **only the values**; keys stay the same. Rules the lint enforces:

- keep placeholders (`%s`, `%d`, `%q`, `%v`) in the **same order** as English;
- keep plural blocks `{count, plural, one {…} other {…}}` with `other`;
- do not translate commands, flags, IDs, file paths or tool names;
- fixed terms go in `fr.glossary.yaml` (`term: translation`, no empty values);
- terminology specific to your organization goes in `overrides.yaml` (the key must exist in the English catalog).

**3. Validate**

```bash
golmet i18n lint --locale fr --dir ./packs/my-org/i18n/cli
```

Exit `0` = no errors, `1` = errors, `2` = usage error. Checks: `coverage`, `placeholder`, `icu`, `no-leak` (Portuguese leaking into Latin-script languages), `glossary`, `overrides` and `staleness`. Warnings don't block; errors do.

**4. Track progress**

```bash
golmet i18n status fr    # coverage and phrases still falling back to English
golmet i18n diff fr      # missing, outdated (stale) and orphan phrases
```

A partial translation already works: whatever is missing shows in English.

**5. Activate**

```bash
golmet i18n config --locale fr
```

**6. Review and publish**

A reviewer other than the translator checks the text (ideally a native speaker) and sets `reviewed` to `true` in the manifest. Publish the pack (`golmet pack publish`) so the team receives it via `golmet pack update`.

## Maintenance

After updating Golmet, run `golmet i18n diff fr`, translate the missing or stale phrases and run `lint` again.

## Common problems

| Problem | Cause | Fix |
|---|---|---|
| `scaffold` refuses the language | it exists, or it is `en`/`pt-BR` | `--force-confirm` to recreate an existing one |
| The language doesn't show in `status` | per-language subfolder, or folder out of reach | flat files in `i18n/cli/`; or `--dir`/`GOLMET_EXTRA_LOCALES_DIR` |
| `placeholder` error | `%s`/`%d` removed or reordered | reproduce the placeholders in English order |
| `icu` error | plural without `other` or unbalanced braces | fix the `{count, plural, …}` block |
| `no-leak` on words like `não`, `você` | Portuguese pasted into the translation | translate those phrases |
| `stale` staleness after updating | English changed | `golmet i18n diff` and update the listed phrases |

## See also

- [Language in the agentic approach](i18n-agents-and-language.md): creating a language with AI help (`gm-i18n-locale`) and reviewer rules.
