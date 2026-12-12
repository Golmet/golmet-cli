# ESTADO — ambiente para o wizard gm-mcp-confluence-setup (fixture fixture-001)

Estado inicial do ambiente no início da execução do wizard:

```powershell
# saída de: opencode mcp list
azure-devops   ✓ connected
playwright     ✓ connected
hostinger      ✓ connected
```

Trecho do `~/.config/opencode/opencode.jsonc` (sem o server Atlassian):

```jsonc
{
  "mcp": {
    "servers": {
      "azure-devops": { "enabled": true },
      "playwright": { "enabled": true }
    }
  }
}
```

Contexto: operador pediu "configurar MCP Confluence" para habilitar o
import de páginas do space `DOCS` do site `techminds.atlassian.net`.

Estado final esperado: `mcp.servers.atlassian` (V2, global) apontando para
`https://mcp.atlassian.com/v2/mcp`, demais servers intactos, sign-in
instruído pelo `/mcps` interativo (NUNCA token no chat), smoke test
read-only (search_confluence OU read_confluence) e lembrete de reinício do
engine.
