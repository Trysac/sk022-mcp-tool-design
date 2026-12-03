# Usage

## Commands

```
mtd review <tools.json> [--format json|md] [--max-tools N] [--group-min N]
mtd consolidate <tools.json> [--max N] [--format json|md]
mtd --version | --help
```

| Flag | Default | Meaning |
|---|---|---|
| `--max-tools N` | 20 | R06 limit on tools per server |
| `--group-min N` | 3 | R01 minimum CRUD tools on one object |
| `--max N` | 20 | consolidate target |
| `--format` | md | json or md |

## Input

A saved `tools/list` result: an array of `{name, description, inputSchema}` or `{"tools": [...]}`. Optional `errorExamples` (array of strings) per tool feeds R05. Tools are processed sorted by name, so output is identical across runs.

## Exit codes

0 clean, 1 findings, 2 usage or input error. `consolidate` exits 1 when the tool count is above `--max`.

## Consolidate output

For each CRUD group on one object: the merged tool name, the replaced tools mapped to action values, tokens before and after, and a `capabilities_preserved` flag that is true only when every original tool is mapped or kept.

## Lite script

```
sh skill/mcp-tool-design/scripts/review.sh tools.json [max-tools]
```

Needs pretty-printed JSON with one key per line. Covers R02, R03, R04, R06.
