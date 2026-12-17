# State - gm_upgrade { check: true } (seeded for the fixture)

> Representative output of the `gm_upgrade` tool with `check: true`,
> frozen as judgment data for the fixture (mode: manual).

```json
{
  "current_version": "dev",
  "latest_version": "2.3.0",
  "has_update": false,
  "major_jump": false,
  "managed_by": "local-build",
  "note": "binary is a local build (go install / npm link) - self-update does not apply"
}
```

**Reading:** version `dev` - the binary is a local build; the self-update
check DOES NOT APPLY to a local build.
