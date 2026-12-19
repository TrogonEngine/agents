# Get started with Trogon Agents

Let Codex or Claude Code propose scene edits, explain playtest failures and suggest tests. A person reviews each proposal, and every applied change can be undone.

[Documentation](https://trogonengine.github.io/docs/agents/) · [All modules](https://trogonengine.github.io/docs/modules/) · [Changelog](https://trogonengine.github.io/docs/changelogs/agents/)

## Install

```sh
go get github.com/trogonengine/agents@latest
```

Needs Go 1.27 or later.

## Packages

| Package | What it does |
| --- | --- |
| [`proposal`](proposal) | Sends a scoped request through the Codex or Claude Code CLI and turns the answer into alternatives to review. Each CLI handles its own credentials. |
| [`review`](review) | Lets several authors propose edits to one scene. A stale proposal is refused until it is compared again. Undo works per author, and every step goes to an audit trail. |
| [`graphedit`](graphedit) | Compares an edit to a procedural graph across fixed seeds before you approve it |
| [`agentapi`](agentapi) | The API that a running engine or editor serves on a local socket. Needs `-tags agentapi`. |
| [`cmd/mcp-bridge`](cmd/mcp-bridge) | Connects an MCP client to that API |

## Connect an agent

The API is left out of normal builds. Build the host with `-tags agentapi`, then point an MCP client at the bridge:

```sh
go run github.com/trogonengine/agents/cmd/mcp-bridge@latest -socket /path/agent.sock -agent builder -token-file /path/builder.token
```

When working from a checkout, run `go run ./cmd/mcp-bridge` from the agents module with the same flags. The `@latest` command uses a published module and skips local changes.

The bridge reads the engine’s `help.guide` on each `tools/list`. The host filters operations by session scope and read-only mode. It checks the actual target on every call. When the engine is offline the bridge offers a provisional list. A rejected token gets no tools.

The bridge rechecks unfamiliar operations before rejecting them. When a tool call reveals a catalog change, the bridge sends `notifications/tools/list_changed` so the client can request a fresh list. It does no background polling. After an engine or permission change, call `help` with `{"op":"guide"}` to check immediately. Refresh the tool list manually if the client ignores notifications.

Start with the `help` tool and `{"op":"guide"}` to see your scopes and limits. If you have read access, call `world` with `{"op":"list"}` to find targets. Each operation lists its arguments in parentheses. A `?` marks optional fields. The bridge forwards new operations advertised by the engine even before a bridge build includes their typed argument hints.

The token stays in its file and never appears on the command line. With the API an agent can:

- find entities by name, component or bounds, and [select them](docs/agent-api.md) by UUID, pixel or rectangle
- see what the person selected, then move, rotate or scale its own selection as one undo step
- read frame statistics and the last hitch
- reload scenes and assets that changed on disk, but never over unsaved changes
- run `sim.farm` as a job that it polls and cancels

In the host, `Plugin.Presence` says what to highlight and `Plugin.Pause` stops a session. The [method reference](docs/agent-api.md) is generated from the code.

## Session cleanup

The MCP bridge manages its own session. On normal exit it sends `session.close` to cancel jobs, release leases and schedule workspace deletion. After a broken connection the bridge opens a fresh session on the next call. Check the world state before retrying a write.

Direct API clients should call `session.close` when finished. After a dropped connection they have 60 seconds to call `session.resume` with their single-use resume token.

A workspace expires after two hours without a call naming it. The next maintenance sweep discards idle workspaces together. Each session keeps at most `MaxWorkspaces` recent expiry notices. Explicitly discard a fork with `workspace.discard` when you no longer need it.

## Test

```sh
GOWORK=off CGO_ENABLED=0 go test -short ./...
GOWORK=off CGO_ENABLED=0 go test -tags agentapi -short ./...
```

## Releases and license

Trogon is before 1.0, so a release can change an API or a file format in place. Each module has its own [version](VERSION) and tag. The [SDK](https://trogonengine.github.io/docs/trogon/) tests updates before it adopts them. See the [release policy](https://trogonengine.github.io/docs/trogon/versions/).

No license has been chosen for this module yet.
