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

The token stays in its file and never appears on the command line. With the API an agent can:

- find entities by name, component or bounds, and [select them](docs/agent-api.md) by UUID, pixel or rectangle
- see what the person selected, then move, rotate or scale its own selection as one undo step
- read frame statistics and the last hitch
- reload scenes and assets that changed on disk, but never over unsaved changes
- run `sim.farm` as a job that it polls and cancels

In the host, `Plugin.Presence` says what to highlight and `Plugin.Pause` stops a session. The [method reference](docs/agent-api.md) is generated from the code.

## Session cleanup

Use `session.close` when a client has finished. Closing a session cancels its jobs, releases its leases and schedules its workspaces for deletion. A dropped connection instead keeps that state for 60 seconds so the client can call `session.resume` with its single-use resume token.

A workspace expires after two hours without a call naming it. The next maintenance sweep discards idle workspaces together. Each session keeps at most `MaxWorkspaces` recent expiry notices. Explicitly discard a fork with `workspace.discard` when you no longer need it.

## Test

```sh
GOWORK=off CGO_ENABLED=0 go test -short ./...
GOWORK=off CGO_ENABLED=0 go test -tags agentapi -short ./...
```

## Releases and license

Trogon is before 1.0, so a release can change an API or a file format in place. Each module has its own [version](VERSION) and tag. The [SDK](https://trogonengine.github.io/docs/trogon/) tests updates before it adopts them. See the [release policy](https://trogonengine.github.io/docs/trogon/versions/).

No license has been chosen for this module yet.
