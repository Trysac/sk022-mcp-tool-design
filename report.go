package main

import (
	"fmt"
	"io"
	"strings"
)

type toolInfo struct {
	Name   string   `json:"name"`
	Tokens int      `json:"tokens"`
	Rules  []string `json:"rules"`
}

type reviewReport struct {
	Method      string     `json:"method"`
	Margin      string     `json:"margin"`
	ToolCount   int        `json:"tool_count"`
	Tokens      int        `json:"tokens"`
	Tools       []toolInfo `json:"tools"`
	Findings    []finding  `json:"findings"`
	Suggestions []string   `json:"suggestions"`
}

var fixes = map[string]string{
	"SK022-R01": "merge CRUD tools on one object into one intent-level tool with an action enum (see mtd consolidate)",
	"SK022-R02": "rename to verb_object with a specific object, for example search_orders",
	"SK022-R03": "add Use when ... and a not-for boundary to the description",
	"SK022-R04": "add limit and cursor parameters and document the default page size",
	"SK022-R05": "rewrite errors as what failed, why, and what to try next",
	"SK022-R06": "consolidate by user intent until the server is under the limit",
	"SK022-R07": "remove the redundant prefix and add enums for fixed value sets",
}

func buildReview(tools []tool, c config) *reviewReport {
	r := &reviewReport{Method: "bytes/4", Margin: margin, ToolCount: len(tools), Tools: []toolInfo{}}
	fs := review(tools, c)
	rules := map[string]map[string]bool{}
	for _, f := range fs {
		if rules[f.Tool] == nil {
			rules[f.Tool] = map[string]bool{}
		}
		rules[f.Tool][f.Rule] = true
	}
	for _, t := range tools {
		info := toolInfo{Name: t.Name, Tokens: t.tokens, Rules: []string{}}
		for _, rule := range []string{"SK022-R01", "SK022-R02", "SK022-R03", "SK022-R04", "SK022-R05", "SK022-R06", "SK022-R07"} {
			if rules[t.Name][rule] {
				info.Rules = append(info.Rules, rule)
			}
		}
		r.Tools = append(r.Tools, info)
		r.Tokens += t.tokens
	}
	r.Findings = append([]finding{}, fs...)
	r.Suggestions = []string{}
	seen := map[string]bool{}
	for _, f := range fs {
		if !seen[f.Rule] {
			seen[f.Rule] = true
		}
	}
	for _, rule := range []string{"SK022-R01", "SK022-R02", "SK022-R03", "SK022-R04", "SK022-R05", "SK022-R06", "SK022-R07"} {
		if seen[rule] {
			r.Suggestions = append(r.Suggestions, rule+": "+fixes[rule])
		}
	}
	return r
}

func writeReviewMD(w io.Writer, r *reviewReport) {
	fmt.Fprintf(w, "# MCP tool design review\n\nTools: %d | estimated tokens: %d\n\n> %s\n\n", r.ToolCount, r.Tokens, r.Margin)
	if r.ToolCount > 0 {
		fmt.Fprintln(w, "| tool | tokens | rules |")
		fmt.Fprintln(w, "|---|---:|---|")
		for _, t := range r.Tools {
			fmt.Fprintf(w, "| %s | %d | %s |\n", t.Name, t.Tokens, strings.Join(t.Rules, " "))
		}
		fmt.Fprintln(w)
	}
	if len(r.Findings) == 0 {
		fmt.Fprintln(w, "No findings.")
		return
	}
	fmt.Fprintln(w, "## Findings")
	for _, f := range r.Findings {
		fmt.Fprintf(w, "- %s %s [%s]: %s\n", f.Rule, f.Tool, f.Field, f.Message)
	}
	fmt.Fprintln(w, "\n## Suggestions")
	for _, s := range r.Suggestions {
		fmt.Fprintf(w, "- %s\n", s)
	}
}

func writeConsolidateMD(w io.Writer, c *consolidation) {
	fmt.Fprintf(w, "# MCP consolidation proposal\n\nTools: %d -> %d (target %d) | tokens: %d -> %d\n\n> %s\n\n", c.ToolsBefore, c.ToolsAfter, c.Max, c.TokensBefore, c.TokensAfter, c.Margin)
	fmt.Fprintf(w, "%s.\n\n", c.Note)
	if len(c.Proposals) == 0 {
		fmt.Fprintln(w, "No CRUD groups found.")
	} else {
		fmt.Fprintln(w, "| merged tool | replaces | tokens before | tokens after |")
		fmt.Fprintln(w, "|---|---|---:|---:|")
		for _, p := range c.Proposals {
			var rs []string
			for _, a := range p.Actions {
				rs = append(rs, a.Tool+" (action="+a.Action+")")
			}
			fmt.Fprintf(w, "| %s | %s | %d | %d |\n", p.Merged, strings.Join(rs, ", "), p.TokensBefore, p.TokensAfter)
		}
		fmt.Fprintf(w, "\nCapabilities preserved: %v. Every replaced tool maps to an action value; keep the union of parameters (%s).\n", c.Preserved, "see json output")
	}
	if len(c.Kept) > 0 {
		fmt.Fprintf(w, "\n## Kept as they are\n\n%s\n", strings.Join(c.Kept, ", "))
	}
	if len(c.Related) > 0 {
		fmt.Fprintln(w, "\n## Related tools to review by intent")
		for _, r := range c.Related {
			fmt.Fprintf(w, "- %s: %s\n", r.Noun, strings.Join(r.Tools, ", "))
		}
	}
}
