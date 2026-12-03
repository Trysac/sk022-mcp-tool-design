#!/bin/sh
# Lite MCP tool review in awk. No Go needed.
# Usage: sh review.sh tools.json [max-tools]
# Input: a saved tools/list result, pretty-printed with one key per line.
# Rules: R02 name, R03 description, R04 listing without limit/cursor, R06 tool count.
# Exit 0 clean, 1 findings, 2 input error. No network, no environment reads.
[ -f "$1" ] || { echo "review.sh: cannot read ${1:-<none>}" >&2; exit 2; }
grep -q '"name"' "$1" || { echo "review.sh: $1 has no tool names; expected a saved tools/list JSON" >&2; exit 2; }
max=${2:-20}
awk -v max="$max" '
function flush(   d, v, n) {
  if (name == "") return
  count++
  n = name; gsub(/[A-Z]/, "_&", n); n = tolower(n); sub(/^_/, "", n)
  split(n, parts, /[_.\-]/); v = parts[1]
  if (n ~ /^(get|fetch|do|handle|process|run|execute|call|manage|use|tool|action|perform)(_(data|info|stuff|thing|things|item|items|object|objects|resource|resources|result|results|it|all|any|request|query|task|tasks|action|actions|operation))?$/)
    out[++k] = name " 02 name: name is too generic; name the intent and the object"
  else if (index(" " verbs " ", " " v " ") == 0)
    out[++k] = name " 02 name: name does not start with a verb; use verb_object"
  d = desc
  if (length(d) < 30)
    out[++k] = name " 03 description: description is too short to say when to use the tool and when not to"
  else if (tolower(d) !~ /(use (this |it |the tool )?(when|to|for|if|before|after)|call (this |it )?(when|to|for)|when (the user|you|an agent|the agent)|prefer|only (when|for))/)
    out[++k] = name " 03 description: description does not say when to use the tool; add Use when"
  if (v ~ /^(list|search|find|query|browse|enumerate)$/ || n ~ /^(get|fetch)_(all|list)/)
    if (!lim) out[++k] = name " 04 inputSchema: listing tool has no limit or cursor parameter"
  name = ""; desc = ""; lim = 0
}
BEGIN { verbs = "add refund charge pay notify escalate assign analyze append apply approve archive attach audit build cancel check clone close commit compare compile configure connect convert copy count create delete deploy describe detach detect disable download edit enable estimate evaluate execute explain export extract fetch filter find fork format generate get grant import index insert install invite join launch link list load lock log lookup manage map merge modify monitor move open parse patch pause ping post preview publish pull push put query read refresh register reject reload remove rename render reopen replace reply report request reset resolve restart restore resume retry review revoke rollback run save scan schedule search send set share show sign start stop submit subscribe summarize sync tag test toggle track transfer translate trigger unlink unlock unsubscribe update upload validate verify view watch write" }
{
  tmp = $0; sub(/^[ 	]*/, "", tmp)
  if (tmp ~ /^"name"[ 	]*:/ && (base == 0 || depth == base)) {
    if (base == 0) base = depth
    flush()
    s = tmp; sub(/^"name"[ 	]*:[ 	]*"/, "", s); sub(/",?[ 	]*$/, "", s); name = s
  } else if (base > 0 && depth == base && tmp ~ /^"description"[ 	]*:/) {
    s = tmp; sub(/^"description"[ 	]*:[ 	]*"/, "", s); sub(/",?[ 	]*$/, "", s); desc = s
  } else if (base > 0 && depth > base && tolower(tmp) ~ /^"(limit|page_size|per_page|max_results|cursor|page|offset|next_token|page_token|after|top|first|take|skip)"[ 	]*:/) lim = 1
  o = gsub(/[\{\[]/, "&", tmp)
  c = gsub(/[\}\]]/, "&", tmp)
  depth += o - c
}
END {
  flush()
  if (count > max) out[++k] = "(server) 06 tools: server exposes " count " tools, limit is " max "; merge CRUD tools by intent"
  for (i = 1; i <= k; i++) {
    split(out[i], f, " ")
    m = out[i]; sub(/^[^ ]+ [0-9][0-9] [a-zA-Z]+: /, "", m)
    print "SK022-R" f[2] " " f[1] " [" substr(f[3], 1, length(f[3]) - 1) "]: " m
  }
  if (k == 0) print "No findings (" count " tools)"
  exit k > 0 ? 1 : 0
}' "$1"
