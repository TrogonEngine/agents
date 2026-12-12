# Trogon Agents

Codex and Claude Code proposals, optional agent API and MCP bridge for Trogon.

The [proposal package](proposal) handles explicit requests to locally installed Codex and Claude Code CLIs. The optional [agent API](agentapi) requires the `agentapi` build tag. Run `go test -tags agentapi ./...` to include the API and [MCP bridge](cmd/mcp-bridge) tests. Model credentials belong to the CLI.

## Development

Use Go 1.27.1. To test the pinned dependencies in a standalone checkout, run

```sh
GOWORK=off CGO_ENABLED=0 go test -short ./...
```

Extracted from [Trogon](https://github.com/TrogonEngine/trogon/commit/397f5c803608bfee4ca7b4846186c48aba93b707). See the [SDK](https://github.com/TrogonEngine/trogon) for the module map and integration checks. No project-wide licence has been selected.
