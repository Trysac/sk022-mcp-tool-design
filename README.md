# sk022-mcp-tool-design

Review and design MCP tools for agents. `mtd` reads a saved `tools/list` JSON and reports granularity, naming, description, schema, pagination and error-message problems, and proposes how to consolidate servers with too many tools. Offline, deterministic, stdlib-only Go.

It never connects to a server. Token counts are approximate (bytes/4): about +-15% English, up to +-30% Spanish or code.

## Install

```
go build -o mtd .      # Go 1.22+, no dependencies
```

Lite skill without compiling anything: copy `skill/mcp-tool-design/` into your skills folder and run `sh scripts/review.sh tools.json`.

## Usage

```
mtd review tools.json                     # rules R01 to R07
mtd review tools.json --max-tools 30 --format json
mtd consolidate tools.json --max 20       # merge proposal with action mapping
```

Input is an array of tools or `{"tools": [...]}`. An optional `"errorExamples": ["..."]` per tool enables rule R05.

Example finding:

```
- SK022-R04 list_orders [inputSchema]: listing tool has no limit or cursor parameter; add limit and cursor so output stays bounded
```

## Rules

R01 CRUD tools on one object, R02 generic or verbless name, R03 weak description, R04 listing without limit or cursor, R05 opaque error, R06 too many tools, R07 prefixed parameters or missing enum. Details in [docs/rules.md](docs/rules.md).

## Exit codes

0 clean, 1 findings (or consolidate above the target), 2 usage or input error (bad flag, invalid JSON, duplicate tool name).

## More

- [docs/usage.md](docs/usage.md) CLI reference
- [docs/rules.md](docs/rules.md) rules and the consolidation method
- [docs/process-log.md](docs/process-log.md) how this was built
- [skill/](skill/mcp-tool-design/) the free lite skill

MIT licensed. Reads only the file you name; no network, no environment reads.
