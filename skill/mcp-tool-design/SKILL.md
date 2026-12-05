---
name: mcp-tool-design
description: "Review and design MCP tools for agents: granularity, names, input schemas, agent-friendly errors, pagination, and consolidating servers with too many tools. Use when designing or auditing an MCP server's tool surface."
metadata:
  version: "1.0.0"
---

# MCP Tool Design

An agent chooses tools from their names and descriptions and pays tokens for every definition on every turn. A server with many overlapping tools is expensive and gets misused. Design the surface around what the user wants done, not around the API endpoints.

## When to use

- "Review the tools of my MCP server."
- "I have 40 tools and the agent picks the wrong one."
- "How should I name and describe this tool?"
- "Write error messages an agent can recover from."

## When NOT to use

- Security review of an MCP server or client config (tool poisoning, tokens, SSRF): use mcp-security-review.
- Checking the context cost of installed MCP tool definitions: use skill-context-budget.
- Designing REST or GraphQL APIs for human developers: this skill targets agent-facing tool surfaces; use api-breaking-change-policy for API evolution.
- Minified JSON tool lists with the lite script: it is a line-based check of pretty-printed JSON.
- Implementing the server code: the skill reviews names, schemas and errors; it does not generate server code.

## Flow

1. Get the tool list: save the server's `tools/list` result as JSON (an array of tools or `{"tools": [...]}`).
2. Run `sh scripts/review.sh tools.json`. It checks names (R02), descriptions (R03), listing tools without limit or cursor (R04) and the tool count (R06).
3. Fix each finding at the field it cites. Rules and fixes are in `references/rules.md`.
4. If there are more than 20 tools, group CRUD tools on the same object into one intent-level tool with an `action` enum. Never drop a capability: every old tool must map to an action value.
5. Rewrite error messages as what failed, why, and what to try next (`references/error-messages.md`).
6. Re-run the review until it exits 0.

## Rules of thumb

- Name as `verb_object`: `search_orders`, not `orders` or `get_data`.
- Description says what it does, `Use when ...`, and what it is not for.
- Every listing tool takes `limit` and a cursor.
- Parameters with a fixed set of values use `enum`.
- Do not repeat the object in parameter names (`id`, not `order_id`, inside `get_order`).

## Limits

The lite script is a line-based awk check of pretty-printed JSON. It covers R02, R03, R04 and R06 only. The full Go CLI `mtd` adds R01, R05, R07, consolidation proposals and JSON output. Token counts there are approximate (bytes/4). The review never connects to a server.
