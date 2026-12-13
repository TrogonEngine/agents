# Trogon Agents

Request [scene edits and playtest explanations](proposal) through Codex or Claude Code. Each CLI handles its own credentials.

Use `-tags agentapi` to include the [local API](agentapi) and [MCP bridge](cmd/mcp-bridge) in tests.

Go 1.27.1 · `GOWORK=off CGO_ENABLED=0 go test -short ./...`

[Trogon SDK](https://github.com/TrogonEngine/trogon) · No project-wide license selected.
