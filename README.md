# Trogon Agents

Request [scene edits, playtest explanations and test suggestions](proposal) through Codex or Claude Code. Each CLI handles its own credentials.

[Review concurrent proposals](review) against a changing scene. Stale proposals are refused until they are compared again. Proposals can be cancelled, and undo works per author. Every step goes to an audit trail.

Compare [procedural graph edits](graphedit) across fixed seeds before approving them.

Through the API an agent [selects entities](docs/agent-api.md) by UUID, pixel or rectangle, sees what the human selected, and moves, rotates or scales its selection as one undo step. `Plugin.Presence` tells the host what to highlight and `Plugin.Pause` stops a session.

Use `-tags agentapi` to include the [local API](agentapi) and [MCP bridge](cmd/mcp-bridge) in tests. The [method reference](docs/agent-api.md) is generated.

Find entities by name, component or bounds, read frame statistics and the last hitch, and reload scenes and assets edited on disk. `sim.farm` can run as a job that is polled and cancelled. Unsaved changes are never reloaded over.

Go 1.27.1 · `GOWORK=off CGO_ENABLED=0 go test -short ./...`

[Trogon SDK](https://github.com/TrogonEngine/trogon) · No project-wide license selected.

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
