# Rules

Every finding names the tool and the field.

| Rule | Field | Trigger | Fix |
|---|---|---|---|
| SK022-R01 | name | at least `--group-min` tools with CRUD verbs (create, get, update, delete, list, ...) on the same object and at least 2 distinct verbs | one `manage_<object>` tool with an action enum |
| SK022-R02 | name | generic name (`get_data`, `handle_it`) or the first word is not a known verb | `verb_object` |
| SK022-R03 | description | under 30 characters, or no "use when" style cue | add `Use when` and a not-for boundary |
| SK022-R04 | inputSchema | listing tool (list, search, find, query, browse, get_all) without a limit-like or cursor-like parameter | add `limit` and `cursor` |
| SK022-R05 | errorExamples[i] | opaque message, no cause, or no next step | what failed, why, what to try |
| SK022-R06 | tools | more tools than `--max-tools` | consolidate by intent |
| SK022-R07 | inputSchema.param | two or more parameters repeat the object in the tool name, or a string parameter like status or type has no enum | drop the prefix, add enum |

## Consolidation method

Group tools by CRUD verb plus object (plural folded to singular). Each group of 2 or more with 2 or more distinct verbs becomes `manage_<object>`; every old tool maps to an action value, parameters are the union. Tokens after the merge are estimated as the largest member plus 8 per extra action. Ungrouped tools are kept; tools sharing a noun are listed as related for manual review. Nothing is removed without a mapping.

## Heuristic limits

Rules are lexical. A good tool can be flagged and a bad one can pass; review each finding. Token counts are bytes/4 estimates (about +-15% English, up to +-30% Spanish or code).
