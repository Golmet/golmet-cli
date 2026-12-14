---
name: gm-mcp-playwright-setup
description: >-
   Complete guide to configure the Playwright MCP (@playwright/mcp) in OpenCode projects, always in the project scope (.opencode/opencode.json). Use when the user asks for "configurar MCP Playwright", "setup playwright mcp", "adicionar MCP de browser", "conectar playwright ao opencode", "criar profile de conexão playwright".
requires: [file, edit, glob, grep, shell, ask]
---


# gm-mcp-playwright-setup

Step-by-step guide to integrate Playwright (browser automation) into OpenCode via MCP.

## Reads (upstream)

- Project `.opencode/opencode.json` — project local config
- Project `AGENTS.md` — existing instructions for the agent
- Project `package.json` — to detect Playwright already installed

## Generates (downstream)

- `mcp` entry in the project `opencode.json`
- `<!-- playwright-mcp -->` section in the project `AGENTS.md`

## Never edits

- Application code
- Existing `mcp` entries — adds, never overwrites
- Global config (`~/.config/opencode/opencode.jsonc`) — browser MCP is always per project (see Step 3)

## 1. Prerequisites

- **Node.js** >= 18 installed (for `npx` and `@playwright/mcp`)
- **Playwright browsers** installed (Chromium, Firefox or WebKit):
  ```bash
  npx playwright install chromium
  # or all browsers:
  npx playwright install
  ```
- **Docker** (optional) — if you prefer to run the MCP in a container

### Verify Node.js installation

```bash
node --version   # must be >= 18
```

### Verify installed browsers

```bash
npx playwright install --dry-run
# or list already installed browsers:
npx playwright install --list  # (Playwright >= 1.50)
```

## 2. Choose the execution mode

The Playwright MCP can run in three ways:

| Mode | Command | When to use |
|------|---------|-------------|
| **npx** (recommended) | `npx -y @playwright/mcp` | Quick setup, no global installation |
| **Docker** | `docker run ...` | Isolated environments, CI/CD |
| **Local install** | `node node_modules/@playwright/mcp` | Projects that already use Playwright |

### npx mode (recommended)

Simplest — `npx` downloads and runs the package automatically:

```json
{
  "command": ["npx", "-y", "@playwright/mcp"]
}
```

### Docker mode

```json
{
  "command": ["docker", "run", "--rm", "-i", "--init", "-e", "PLAYWRIGHT_SKIP_BROWSER_DOWNLOAD=1", "mcr.microsoft.com/playwright:v1.52.0", "npx", "@playwright/mcp"]
}
```

### Local mode (installed in the project)

```bash
npm install --save-dev @playwright/mcp
```

```json
{
  "command": ["npx", "@playwright/mcp"]
}
```

## 3. Configure MCP in the project

> **Always in the project scope.** Do not configure browser MCP globally
> (`~/.config/opencode/opencode.jsonc`): a global MCP stays active in every
> OpenCode session — including projects that do not use a browser — consuming
> context tokens unnecessarily. One MCP per project keeps the tools
> available only where they make sense.

Add the `mcp` block to the project `.opencode/opencode.json`:

```json
{
  "mcp": {
    "playwright": {
      "type": "local",
      "command": ["npx", "-y", "@playwright/mcp"],
      "enabled": true
    }
  }
}
```

- The server name (`playwright`) composes the tool identifier in the client; use distinct names if there are multiple Playwright MCP servers.
- `npx -y` installs and runs the package automatically.
- `enabled: true` activates the MCP at session start — requires an **OpenCode restart** to take effect (config is not hot-reloaded).

### Multiple profiles (Chromium + Firefox)

If you need two browsers simultaneously:

```json
{
  "mcp": {
    "playwright-chromium": {
      "type": "local",
      "command": ["npx", "-y", "@playwright/mcp", "--browser", "chromium"],
      "enabled": true
    },
    "playwright-firefox": {
      "type": "local",
      "command": ["npx", "-y", "@playwright/mcp", "--browser", "firefox"],
      "enabled": true
    }
  }
}
```

### @playwright/mcp command-line options

| Flag | Description | Default |
|------|-----------|--------|
| `--browser` | Browser to use: `chromium`, `firefox`, `webkit` | `chromium` |
| `--headless` | Run without a graphical interface | `true` |
| `--port` | Port for remote debugging | `9222` |
| `--user-data-dir` | User profile directory | temporary |
| `--proxy-server` | Proxy server (e.g. `http://proxy:8080`) | — |

Example with custom flags:

```json
{
  "command": ["npx", "-y", "@playwright/mcp", "--browser", "firefox", "--headless", "false"]
}
```

## 4. Instructions for the agent (AGENTS.md)

Add a section to the project `AGENTS.md`:

```markdown
<!-- playwright-mcp -->
Playwright via MCP (@playwright/mcp):
- Browser: Chromium (default)
- Mode: headless
- Use `playwright_browser_navigate` to navigate to URLs.
- Use `playwright_browser_snapshot` to capture the accessible state of the page.
- Use `playwright_browser_click` to click elements.
- Use `playwright_browser_type` to fill text fields.
- Use `playwright_browser_evaluate` to execute JavaScript in the page.
- Use `playwright_browser_find` to search text in the accessibility tree.
- Use `playwright_browser_take_screenshot` to capture a screenshot.
- Use `playwright_browser_network_requests` to inspect network traffic.
<!-- playwright-mcp -->
```

### Available tools

| Tool | Use | Example |
|------------|-----|---------|
| `playwright_browser_navigate` | Navigate to a URL | `{ url: "https://example.com" }` |
| `playwright_browser_snapshot` | Capture the accessibility tree | `{ depth: 5 }` |
| `playwright_browser_click` | Click an element | `{ target: "ref-123" }` |
| `playwright_browser_type` | Fill a text field | `{ target: "ref-456", text: "value" }` |
| `playwright_browser_evaluate` | Execute JS in the page | `{ function: "() => document.title" }` |
| `playwright_browser_find` | Search text in the tree | `{ text: "Login" }` |
| `playwright_browser_take_screenshot` | Screenshot of the page | `{ scale: "css" }` |
| `playwright_browser_network_requests` | List network requests | `{ static: false }` |
| `playwright_browser_network_request` | Details of one request | `{ index: 1 }` |
| `playwright_browser_resize` | Resize the viewport | `{ width: 1280, height: 720 }` |
| `playwright_browser_press_key` | Press a key | `{ key: "Enter" }` |
| `playwright_browser_hover` | Hover the mouse over an element | `{ target: "ref-789" }` |
| `playwright_browser_select_option` | Select in a dropdown | `{ target: "ref-012", values: ["option"] }` |
| `playwright_browser_fill_form` | Fill multiple fields | `{ fields: [...] }` |
| `playwright_browser_drag` | Drag an element | `{ startTarget: "...", endTarget: "..." }` |
| `playwright_browser_drop` | Drop a file/data | `{ target: "...", paths: [...] }` |
| `playwright_browser_handle_dialog` | Accept/dismiss a dialog | `{ accept: true }` |
| `playwright_browser_emulate_media` | Emulate CSS media | `{ colorScheme: "dark" }` |
| `playwright_browser_console_messages` | Get console messages | `{ level: "info" }` |
| `playwright_browser_tabs` | Manage tabs | `{ action: "list" }` |
| `playwright_browser_wait_for` | Wait for a condition | `{ text: "loaded" }` |
| `playwright_browser_navigate_back` | Go back in history | `{}` |
| `playwright_browser_close` | Close the page | `{}` |

## 5. Install Playwright browsers

If the browsers are not installed yet:

```bash
# Chromium only (most common, enough for most cases)
npx playwright install chromium

# All browsers
npx playwright install

# With system dependencies (Linux)
npx playwright install-deps chromium
```

### Verify the installation

```bash
# Test that Playwright can start the browser
npx playwright open --browser=chromium https://example.com
```

## 6. Validation

After configuring, validate with these steps:

1. **Restart OpenCode** — the config is not hot-reloaded.

2. **Navigate to a URL** — tests that the MCP server responds:
   ```
   playwright_browser_navigate(url: "https://example.com")
   ```

3. **Capture a snapshot** — verifies the browser rendered:
   ```
   playwright_browser_snapshot(depth: 3)
   ```

4. **Execute JavaScript** — validates that the page is interactive:
   ```
   playwright_browser_evaluate(function: "() => document.title")
   ```

5. **Screenshot** — confirms visual rendering:
   ```
   playwright_browser_take_screenshot(scale: "css")
   ```

## Troubleshooting

| Error | Cause | Solution |
|------|-------|---------|
| `browserType.launch: Executable doesn't exist` | Browser not installed | Run `npx playwright install chromium` |
| `npx: command not found` | Node.js not installed | Install Node.js (>= 18) |
| `Port already in use` | Port 9222 occupied | Use `--port` with a different value |
| `MCP server not responding` | Server did not start | Check `opencode.json` and restart OpenCode |
| `Error: Connection refused` | Browser crashed | Run `npx playwright install --force chromium` |
| `Host system dependencies missing` | Missing libs on Linux | Run `npx playwright install-deps chromium` |
| `Timeout waiting for browser` | Browser slow to start | Increase the timeout or check system resources |
| `Permission denied` | Chromium sandbox | Use `--no-sandbox` (container/CI only) |
| `MCP server already exists` | Duplicate name in opencode.json | Use a different name (e.g. `playwright-2`) |

## Error mode

- MCP server fails to start: follow the Troubleshooting table; if it persists, check that the browsers were installed correctly with `npx playwright install --list`.
- Existing `mcp` entry in the project with the same name: never overwrite — propose another server name (e.g. `playwright-2`, `playwright-firefox`).

## Edge cases

- **Multiple browsers:** create one MCP entry per browser in `opencode.json` with distinct names (`playwright-chromium`, `playwright-firefox`, `playwright-webkit`) and the matching `--browser` flag.
- **Headless false mode:** useful for visual debugging; requires an environment with a display (does not work in CI/SSH without Xvfb).
- **CI/Docker without a display:** use `--headless` (default) or configure `xvfb-run`.
- **Corporate proxy:** configure `--proxy-server` or the `HTTP_PROXY`/`HTTPS_PROXY` environment variables.
- **User asks for a global MCP:** explain the trade-off (a MCP active in every session consumes tokens even when unused) and configure per project; only accept global if the user explicitly insists after the warning.
- **Playwright already installed in the project:** detect `@playwright/mcp` in `package.json` and suggest local mode instead of npx.
- **Windows vs Linux paths:** use backslashes on Windows for `--user-data-dir` paths.
- **Firewall blocking outbound traffic:** configure a proxy or use `--proxy-server` for browser traffic.
