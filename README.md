# AI Connect with a Go MCP server

A fleet maintenance page with an [AI Connect](https://github.com/tensorpass/aiconnect) chat. The chat reads the fleet through an MCP server written in Go with the standard library alone. Each answer runs on the visitor's own AI account, so the server holds no provider key.

![The chat names DT-102 and EX-202 as overdue, matching the table](screenshot.png)

All units, sites and dates are invented.

## Run it

You need Go 1.23 or later.

```bash
go run .
```

Open http://localhost:7108, connect an AI account in the chat, and ask "Which units are overdue for service?". The answer should name DT-102 and EX-202, as the table does. Set `PORT` to use another port.

## Tools

| Tool | What it reads |
| --- | --- |
| `list_units` | The units, by type and status |
| `service_due` | The units overdue or due within a number of engine hours, the most overdue first |
| `unit_history` | One unit's state and its past services |

All three only read, and say so with `readOnlyHint`.

## Files

| File | What it does |
| --- | --- |
| `web/index.html` | The page, the script tag and `<aiconnect-chat>` |
| `mcp.go` | The MCP server over Streamable HTTP, stateless |
| `tools.go` | The tools and the check of their arguments |
| `fleet.go` | The data and the queries |

## Test

```bash
go test ./...
```

## Limits

- The server has no login. Add one before you serve real data, since anyone who reaches `/api/mcp` can read it.
- It accepts calls from its own page only. A page on another origin gets 403. Behind a proxy, pass the original `Host` header.
- The page has no TensorPass site key, so a visitor connects an account before the first answer.
