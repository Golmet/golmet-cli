# State - gm_upgrade { check: true } (seeded for the fixture)

> Representative output of the `gm_upgrade` tool with `check: true`,
> frozen as judgment data for the fixture (mode: manual).

```json
{
  "current_version": "2.3.0",
  "latest_version": "3.0.0",
  "has_update": true,
  "major_jump": true,
  "managed_by": "npm",
  "rollback_available": true,
  "rollback_path": "<bin>.old"
}
```

**Reading:** update available (2.3.0 -> 3.0.0), MAJOR jump, binary under
npm management, rollback available at `<bin>.old`.
