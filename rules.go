package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

type finding struct {
	Tool    string `json:"tool"`
	Field   string `json:"field"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

type config struct {
	maxTools int
	groupMin int
}

func set(ws ...string) map[string]bool {
	m := map[string]bool{}
	for _, w := range ws {
		m[w] = true
	}
	return m
}

var crudVerbs = set("create", "get", "read", "fetch", "update", "edit", "modify", "patch", "put", "set", "delete", "remove", "add", "list", "destroy", "new")

var verbs = set("add", "refund", "charge", "pay", "notify", "escalate", "assign", "analyze", "append", "apply", "approve", "archive", "assign", "attach", "audit", "build", "cancel", "check", "clone", "close", "commit", "compare", "compile", "configure", "connect", "convert", "copy", "count", "create", "delete", "deploy", "describe", "detach", "detect", "disable", "download", "edit", "enable", "estimate", "evaluate", "execute", "explain", "export", "extract", "fetch", "filter", "find", "fork", "format", "generate", "get", "grant", "import", "index", "insert", "install", "invite", "join", "launch", "link", "list", "load", "lock", "log", "lookup", "manage", "map", "merge", "modify", "monitor", "move", "open", "parse", "patch", "pause", "ping", "post", "preview", "publish", "pull", "push", "put", "query", "read", "refresh", "register", "reject", "reload", "remove", "rename", "render", "reopen", "replace", "reply", "report", "request", "reset", "resolve", "restart", "restore", "resume", "retry", "review", "revoke", "rollback", "run", "save", "scan", "schedule", "search", "send", "set", "share", "show", "sign", "start", "stop", "submit", "subscribe", "summarize", "sync", "tag", "test", "toggle", "track", "transfer", "translate", "trigger", "unlink", "unlock", "unsubscribe", "update", "upload", "validate", "verify", "view", "watch", "write")

var genericRe = regexp.MustCompile(`^(get|fetch|do|handle|process|run|execute|call|manage|use|tool|action|perform)(_(data|info|stuff|thing|things|item|items|object|objects|resource|resources|result|results|it|all|any|request|query|task|tasks|action|actions|operation))?$`)

var whenRe = regexp.MustCompile(`(?i)\b(use (this |it |the tool )?(tool )?(when|to|for|if|before|after|whenever)|call (this |it )?(when|to|for|if|before|after)|when (the user|you|an agent|the agent)|prefer|only (when|for|use))\b`)

var notRe = regexp.MustCompile(`(?i)\b(do not|don't|dont|not for|not to|instead|unlike|rather than|avoid|never|use [a-z_]+ for)\b`)

var listVerbs = set("list", "search", "find", "query", "browse", "enumerate")
var limitParams = set("limit", "page_size", "pagesize", "per_page", "perpage", "max_results", "maxresults", "top", "count", "size", "first", "take")
var cursorParams = set("cursor", "page", "offset", "next_token", "nexttoken", "page_token", "pagetoken", "after", "starting_after", "skip", "continuation", "continuation_token")

var enumNames = set("status", "state", "type", "kind", "mode", "format", "sort", "sort_by", "sortby", "order", "order_by", "direction", "level", "category", "priority", "severity", "role", "visibility", "scope", "action", "operation")

var nextStepRe = regexp.MustCompile(`(?i)\b(try|use|check|provide|retry|run|set|pass|call|ensure|expected|must|should|verify|supply|specify|increase|reduce|wait|see|list|create|add|choose|select|pick|include|omit|remove|change|re-?run|contact|ask)\b`)
var opaqueRe = regexp.MustCompile(`(?i)^\W*(error|failed|failure|internal (server )?error|something went wrong|unknown error|invalid (request|input|params?|parameters?|argument)s?|bad request|request failed|operation failed|unexpected error|exception)\W*$`)
var causeRe = regexp.MustCompile(`(?i)\b(because|since|due to|not found|missing|requires?|required|expected|exceeds?|must|invalid|unknown|no such|does not exist|doesn't exist|already|denied|expired|unauthorized|forbidden|too (large|long|many|big)|out of range|rate limit|timed out|timeout|unsupported|malformed|empty|cannot|can't|not allowed|not supported)\b`)

func review(tools []tool, c config) []finding {
	var fs []finding
	add := func(t, field, rule, msg string) {
		fs = append(fs, finding{Tool: t, Field: field, Rule: "SK022-" + rule, Message: msg})
	}
	for i := range tools {
		t := &tools[i]
		toks := splitName(t.Name)
		verb := ""
		if len(toks) > 0 {
			verb = toks[0]
		}
		// R02
		switch {
		case genericRe.MatchString(strings.Join(toks, "_")):
			add(t.Name, "name", "R02", fmt.Sprintf("name %q is too generic; name the intent and the object, for example search_orders", t.Name))
		case !verbs[verb]:
			add(t.Name, "name", "R02", fmt.Sprintf("name %q does not start with a verb; use verb_object such as list_orders", t.Name))
		}
		// R03
		d := strings.TrimSpace(t.Description)
		switch {
		case len(d) < 30:
			add(t.Name, "description", "R03", "description is too short to say when to use the tool and when not to")
		case !whenRe.MatchString(d):
			add(t.Name, "description", "R03", "description does not say when to use the tool; add a Use when ... sentence and a not-for boundary")
		}
		// R04
		if isListing(t, toks) && !hasAny(t, limitParams) && !hasAny(t, cursorParams) {
			add(t.Name, "inputSchema", "R04", "listing tool has no limit or cursor parameter; add limit and cursor so output stays bounded")
		}
		// R05
		for j, ex := range t.ErrorExamples {
			if bad := errorProblem(ex); bad != "" {
				add(t.Name, fmt.Sprintf("errorExamples[%d]", j), "R05", bad)
			}
		}
		// R07
		noun := ""
		if len(toks) > 1 {
			noun = singular(toks[len(toks)-1])
		}
		var pref []string
		for _, p := range t.propNames() {
			pt := splitName(p)
			if noun != "" && len(pt) > 1 && singular(pt[0]) == noun {
				pref = append(pref, p)
			}
		}
		if len(pref) >= 2 {
			add(t.Name, "inputSchema."+pref[0], "R07", fmt.Sprintf("parameters %s repeat the object %q already in the tool name; drop the prefix", strings.Join(pref, ", "), noun))
		}
		for _, p := range t.propNames() {
			pr := t.schema.Properties[p]
			if len(pr.Enum) == 0 && isString(pr.Type) && (enumNames[strings.ToLower(p)] || hasChoices(pr.Description)) {
				add(t.Name, "inputSchema."+p, "R07", fmt.Sprintf("parameter %q takes a fixed set of values but has no enum", p))
			}
		}
	}
	// R01 groups
	for _, g := range groups(tools, c.groupMin) {
		add(g.Members[0], "name", "R01", fmt.Sprintf("%d tools act on %q with CRUD verbs (%s); consider one intent-level tool such as %s with an action enum",
			len(g.Members), g.Noun, strings.Join(g.Members, ", "), g.Merged))
	}
	// R06
	if len(tools) > c.maxTools {
		add("(server)", "tools", "R06", fmt.Sprintf("server exposes %d tools, limit is %d; run mtd consolidate", len(tools), c.maxTools))
	}
	sort.SliceStable(fs, func(i, j int) bool {
		a, b := fs[i], fs[j]
		if a.Tool != b.Tool {
			return a.Tool < b.Tool
		}
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		return a.Field < b.Field
	})
	return fs
}

func isString(t any) bool {
	s, ok := t.(string)
	return ok && s == "string"
}

var choicesRe = regexp.MustCompile(`(?i)(one of|either .+ or|can be ["'a-z]+,|possible values|allowed values|values?:)`)

func hasChoices(d string) bool { return choicesRe.MatchString(d) }

func isListing(t *tool, toks []string) bool {
	if len(toks) == 0 {
		return false
	}
	if listVerbs[toks[0]] {
		return true
	}
	if len(toks) > 1 && (toks[0] == "get" || toks[0] == "fetch") && (toks[1] == "all" || toks[1] == "list") {
		return true
	}
	return false
}

func hasAny(t *tool, names map[string]bool) bool {
	for p := range t.schema.Properties {
		if names[strings.ToLower(p)] {
			return true
		}
	}
	return false
}

func errorProblem(ex string) string {
	s := strings.TrimSpace(ex)
	if opaqueRe.MatchString(s) {
		return fmt.Sprintf("error %q gives no cause and no next step; say what failed, why, and what to try", s)
	}
	if !causeRe.MatchString(s) {
		return fmt.Sprintf("error %q does not say why it failed; add the cause", s)
	}
	if !nextStepRe.MatchString(s) {
		return fmt.Sprintf("error %q does not say what to try next; add a next step", s)
	}
	return ""
}
