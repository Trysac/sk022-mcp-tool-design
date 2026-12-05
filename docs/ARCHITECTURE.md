# Architecture

## Overview

`mcp-tool-design` (`sk022`) is a zero-dependency Go command-line tool. Review and design MCP tools for agents. `mtd` reads a saved `tools/list` JSON and reports granularity, naming, description, schema, pagination and error-message problems, and proposes how to consolidate servers with too many tools. Offline, deterministic, stdlib-only Go.

## Components

| Path | Role |
|---|---|
| `*.go` (root) | Package `main`: `consolidate.go`, `main.go`, `model.go`, `report.go`, `rules.go`. |
| `testdata/` | Fixtures for unit and end-to-end tests. |
| `skill/` | Agent skill (`SKILL.md` and helper scripts) that wraps the CLI. |

Rules are identified as `SK022-Rnn`; [rules.md](rules.md) lists them and [usage.md](usage.md) shows
the commands, flags and exit codes.
