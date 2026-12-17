# State - gm_update { dry_run: true } (seeded for the fixture)

> Representative output of the `gm_update` tool with `dry_run: true`,
> frozen as judgment data for the fixture (mode: manual). NOTHING was
> applied.

```json
{
  "profile": "essential",
  "would_write": [
    "agents/gm-new.md",
    "skills/gm-new-skill/SKILL.md",
    "AGENTS.md"
  ],
  "dr008_preserved": [
    "skills/gm-existente/SKILL.md (locally modified - customization preserved)",
    "profile/operator-profile.md (personal-by-design)"
  ],
  "applied": false
}
```

**Reading:** essential profile; 3 files to write; 2 files preserved by
DR-008 (locally modified - operator customizations); nothing applied in
the rehearsal.
