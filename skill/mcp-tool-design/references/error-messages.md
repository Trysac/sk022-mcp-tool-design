# Error messages for agents

An agent reads the error and decides its next call. Give it three parts.

1. What failed: `Order 123 was not found.`
2. Why: `The id does not exist or belongs to another account.`
3. What to try: `Use search_orders to find the id, then retry.`

Bad: `Error`, `Request failed`, `Something went wrong`.

Good: `Unknown status 'opn': expected one of open, paid, shipped. Retry with a valid status.`

## Pagination

Return a `next_cursor` and say how to use it: `More results exist. Call again with cursor=abc123.` Cap the page size and state the default in the tool description.
