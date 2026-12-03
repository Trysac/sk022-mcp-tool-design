package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode"
)

const margin = "Token counts are approximate (bytes/4): about +-15% for English prose and up to +-30% for Spanish or code. They are not exact for any specific model."

type prop struct {
	Type        any    `json:"type"`
	Enum        []any  `json:"enum"`
	Description string `json:"description"`
}

type schema struct {
	Properties map[string]prop `json:"properties"`
	Required   []string        `json:"required"`
}

type tool struct {
	Name          string          `json:"name"`
	Description   string          `json:"description"`
	InputSchema   json.RawMessage `json:"inputSchema"`
	ErrorExamples []string        `json:"errorExamples"`

	schema schema
	tokens int
}

func tok(n int) int { return (n + 3) / 4 }

// loadTools reads a saved tools/list result: an array of tools or {"tools":[...]}.
func loadTools(path string) ([]tool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read %s: %v", path, err)
	}
	var tools []tool
	var wrapped struct {
		Tools []tool `json:"tools"`
	}
	if err := json.Unmarshal(data, &wrapped); err == nil && wrapped.Tools != nil {
		tools = wrapped.Tools
	} else if err := json.Unmarshal(data, &tools); err != nil {
		return nil, fmt.Errorf("%s is not a tools/list JSON (array of tools or {\"tools\":[...]}): %v", path, err)
	}
	seen := map[string]bool{}
	for i := range tools {
		t := &tools[i]
		if t.Name == "" {
			return nil, fmt.Errorf("%s: tool #%d has no name", path, i+1)
		}
		if seen[t.Name] {
			return nil, fmt.Errorf("%s: duplicate tool name %q", path, t.Name)
		}
		seen[t.Name] = true
		n := len(t.Name) + len(t.Description)
		if len(t.InputSchema) > 0 {
			var buf bytes.Buffer
			if err := json.Compact(&buf, t.InputSchema); err != nil {
				return nil, fmt.Errorf("%s: tool %s has an invalid inputSchema: %v", path, t.Name, err)
			}
			n += buf.Len()
			if err := json.Unmarshal(t.InputSchema, &t.schema); err != nil {
				return nil, fmt.Errorf("%s: tool %s has an unreadable inputSchema: %v", path, t.Name, err)
			}
		}
		t.tokens = tok(n)
	}
	sort.SliceStable(tools, func(i, j int) bool { return tools[i].Name < tools[j].Name })
	return tools, nil
}

func (t *tool) propNames() []string {
	var ns []string
	for k := range t.schema.Properties {
		ns = append(ns, k)
	}
	sort.Strings(ns)
	return ns
}

// splitName breaks snake_case, kebab-case, dotted and camelCase names into lowercase tokens.
func splitName(name string) []string {
	var out []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			out = append(out, strings.ToLower(string(cur)))
			cur = cur[:0]
		}
	}
	rs := []rune(name)
	for i, r := range rs {
		switch {
		case r == '_' || r == '-' || r == '.' || r == '/' || r == ' ':
			flush()
		case unicode.IsUpper(r) && i > 0 && unicode.IsLower(rs[i-1]):
			flush()
			cur = append(cur, r)
		default:
			cur = append(cur, r)
		}
	}
	flush()
	return out
}

func singular(w string) string {
	switch {
	case strings.HasSuffix(w, "ies") && len(w) > 4:
		return w[:len(w)-3] + "y"
	case strings.HasSuffix(w, "ss"), strings.HasSuffix(w, "us"), strings.HasSuffix(w, "is"):
		return w
	case strings.HasSuffix(w, "s") && len(w) > 3:
		return w[:len(w)-1]
	}
	return w
}
