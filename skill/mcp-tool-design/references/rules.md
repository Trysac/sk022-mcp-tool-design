# Rules

| Rule | Field | Problem | Fix |
|---|---|---|---|
| SK022-R01 | name | Several CRUD tools act on one object | One `manage_<object>` tool with an `action` enum |
| SK022-R02 | name | Generic name (`get_data`) or no leading verb | `verb_object`, for example `search_orders` |
| SK022-R03 | description | Under 30 characters, or no `Use when` | Say what it does, when to use it, what it is not for |
| SK022-R04 | inputSchema | Listing tool without limit or cursor | Add `limit` and `cursor`, document the default page size |
| SK022-R05 | errorExamples | Error without cause or next step | What failed, why, what to try |
| SK022-R06 | tools | More than 20 tools | Consolidate by user intent |
| SK022-R07 | inputSchema | Parameters repeat the object name, or a fixed set has no enum | Drop the prefix, add `enum` |

## Granularity

Too fine: `create_order`, `get_order`, `update_order`, `delete_order`, `list_orders` cost five definitions. One `manage_order` with an `action` enum costs about one and a bit.

Too coarse: a single `do_everything(command)` hides intent and makes the schema useless. Keep tools that have different risks apart (read versus delete).

## Consolidation, safely

1. Group tools sharing an object.
2. Map each old tool to an action value. Nothing is dropped.
3. Union the parameters; mark the ones needed by only some actions in the description.
4. Keep destructive actions visible in the description.
