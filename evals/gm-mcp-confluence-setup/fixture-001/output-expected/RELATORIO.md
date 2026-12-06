# RELATORIO — estado final esperado do wizard (fixture fixture-001)

Configuração resultante (via CLI — nunca edição manual):

```
opencode mcp add atlassian --global --url https://mcp.atlassian.com/v2/mcp
```

Config após o passo 3 (`~/.config/opencode/opencode.jsonc`):

```jsonc
{
  "mcp": {
    "servers": {
      "azure-devops": { "enabled": true },
      "playwright": { "enabled": true },
      "atlassian": { "url": "https://mcp.atlassian.com/v2/mcp", "enabled": true }
    }
  }
}
```

Checklist de fechamento:

- [ ] `mcp.servers.atlassian` no opencode.jsonc global — demais servers intactos
- [ ] Sem duplicidade V1/V2 do server `atlassian`
- [ ] `⚠ atlassian needs authentication` pós-add → sign-in pelo `/mcps` → `✓ connected`
- [ ] Smoke test read-only OK (search_confluence com CQL simples OU read_confluence)
- [ ] Reinício do OpenCode pendente — config não é hot-reloaded

Segurança: nenhum token colado no chat, nenhum arquivo de credencial
escrito (OAuth 2.1 browser — tokens fora da config, P-01 da fundação
mcp-atlassian).
