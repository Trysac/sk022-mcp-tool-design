package main

import (
	"sort"
	"strings"
)

type group struct {
	Noun    string
	Merged  string
	Members []string
	Verbs   []string
}

// groups clusters tools whose names are CRUD verb + the same object.
func groups(tools []tool, min int) []group {
	by := map[string][]string{}
	verbOf := map[string]string{}
	for i := range tools {
		toks := splitName(tools[i].Name)
		if len(toks) < 2 || !crudVerbs[toks[0]] {
			continue
		}
		rest := append([]string{}, toks[1:]...)
		rest[len(rest)-1] = singular(rest[len(rest)-1])
		key := strings.Join(rest, "_")
		by[key] = append(by[key], tools[i].Name)
		verbOf[tools[i].Name] = toks[0]
	}
	names := map[string]bool{}
	for i := range tools {
		names[tools[i].Name] = true
	}
	var keys []string
	for k := range by {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []group
	for _, k := range keys {
		ms := by[k]
		sort.Strings(ms)
		vs := map[string]bool{}
		for _, m := range ms {
			vs[verbOf[m]] = true
		}
		if len(ms) < min || len(vs) < 2 {
			continue
		}
		var verbList []string
		for v := range vs {
			verbList = append(verbList, v)
		}
		sort.Strings(verbList)
		merged := "manage_" + k
		for names[merged] {
			merged += "_tool"
		}
		out = append(out, group{Noun: strings.ReplaceAll(k, "_", " "), Merged: merged, Members: ms, Verbs: verbList})
	}
	return out
}

type action struct {
	Action string `json:"action"`
	Tool   string `json:"replaces"`
}

type proposal struct {
	Merged       string   `json:"merged_tool"`
	Intent       string   `json:"intent"`
	Actions      []action `json:"actions"`
	Params       []string `json:"parameters"`
	TokensBefore int      `json:"tokens_before"`
	TokensAfter  int      `json:"tokens_after"`
}

type related struct {
	Noun  string   `json:"object"`
	Tools []string `json:"tools"`
}

type consolidation struct {
	Method       string     `json:"method"`
	Margin       string     `json:"margin"`
	Max          int        `json:"max"`
	ToolsBefore  int        `json:"tools_before"`
	ToolsAfter   int        `json:"tools_after"`
	TokensBefore int        `json:"tokens_before"`
	TokensAfter  int        `json:"tokens_after"`
	Preserved    bool       `json:"capabilities_preserved"`
	Proposals    []proposal `json:"proposals"`
	Kept         []string   `json:"kept"`
	Related      []related  `json:"related"`
	Note         string     `json:"note"`
}

func consolidate(tools []tool, max int) *consolidation {
	r := &consolidation{Method: "bytes/4", Margin: margin, Max: max, ToolsBefore: len(tools),
		Proposals: []proposal{}, Kept: []string{}, Related: []related{}}
	idx := map[string]*tool{}
	for i := range tools {
		idx[tools[i].Name] = &tools[i]
		r.TokensBefore += tools[i].tokens
	}
	mapped := map[string]bool{}
	for _, g := range groups(tools, 2) {
		p := proposal{Merged: g.Merged, Intent: "manage " + g.Noun, Actions: []action{}}
		ps := map[string]bool{}
		maxTok := 0
		for _, m := range g.Members {
			t := idx[m]
			mapped[m] = true
			p.Actions = append(p.Actions, action{Action: splitName(m)[0], Tool: m})
			p.TokensBefore += t.tokens
			if t.tokens > maxTok {
				maxTok = t.tokens
			}
			for _, pn := range t.propNames() {
				ps[pn] = true
			}
		}
		for pn := range ps {
			p.Params = append(p.Params, pn)
		}
		sort.Strings(p.Params)
		if len(p.Params) == 0 {
			p.Params = []string{}
		}
		p.TokensAfter = maxTok + 8*(len(g.Members)-1)
		r.Proposals = append(r.Proposals, p)
	}
	after := 0
	byNoun := map[string][]string{}
	for i := range tools {
		t := &tools[i]
		if mapped[t.Name] {
			continue
		}
		r.Kept = append(r.Kept, t.Name)
		toks := splitName(t.Name)
		if len(toks) > 1 {
			k := singular(toks[len(toks)-1])
			byNoun[k] = append(byNoun[k], t.Name)
		}
	}
	for _, p := range r.Proposals {
		r.TokensAfter += p.TokensAfter
	}
	for _, k := range r.Kept {
		r.TokensAfter += idx[k].tokens
	}
	after = len(r.Proposals) + len(r.Kept)
	r.ToolsAfter = after
	var ks []string
	for k := range byNoun {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		if len(byNoun[k]) >= 2 {
			r.Related = append(r.Related, related{Noun: k, Tools: byNoun[k]})
		}
	}
	total := len(r.Kept)
	for _, p := range r.Proposals {
		total += len(p.Actions)
	}
	r.Preserved = total == len(tools)
	switch {
	case len(tools) <= max:
		r.Note = "server is within the limit; merging is optional"
	case after <= max:
		r.Note = "merging the proposed groups brings the server within the limit"
	default:
		r.Note = "still above the limit after merging; group the related tools by user intent next"
	}
	return r
}
