// Command mtd reviews MCP tool definitions for agent-friendly design and
// proposes consolidations. Offline: it only reads a saved tools/list JSON.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const version = "1.0.0"

const usage = `mtd - review and consolidate MCP tool design for agents

Usage:
  mtd review <tools.json> [--format json|md] [--max-tools N] [--group-min N]
  mtd consolidate <tools.json> [--max N] [--format json|md]
  mtd --version | --help

Options:
  --max-tools N   R06 limit on tools per server (default 20)
  --group-min N   R01 minimum CRUD tools on one object to flag (default 3)
  --max N         consolidate target number of tools (default 20)
  --format        json or md (default md)

Input: a saved tools/list result (array of tools or {"tools":[...]}). Optional
per-tool "errorExamples": ["..."] enables rule R05. Never connects to a server.
Tokens are approximated as bytes/4 (about +-15% English, up to +-30% Spanish or code).
Exit codes: 0 clean, 1 findings, 2 usage or input error.
`

type options struct {
	format   string
	maxTools int
	groupMin int
	max      int
	pos      []string
}

func parseArgs(args []string) (options, error) {
	o := options{format: "md", maxTools: 20, groupMin: 3, max: 20}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "--") {
			o.pos = append(o.pos, a)
			continue
		}
		name, val, has := a, "", false
		if k := strings.Index(a, "="); k > 0 {
			name, val, has = a[:k], a[k+1:], true
		}
		switch name {
		case "--format", "--max-tools", "--group-min", "--max":
		default:
			return o, fmt.Errorf("unknown flag %s", name)
		}
		if !has {
			if i+1 >= len(args) {
				return o, fmt.Errorf("%s needs a value", name)
			}
			i++
			val = args[i]
		}
		if name == "--format" {
			if val != "json" && val != "md" {
				return o, fmt.Errorf("--format must be json or md, got %q", val)
			}
			o.format = val
			continue
		}
		n, err := strconv.Atoi(val)
		if err != nil || n < 1 {
			return o, fmt.Errorf("%s needs a positive integer, got %q", name, val)
		}
		switch name {
		case "--max-tools":
			o.maxTools = n
		case "--group-min":
			o.groupMin = n
		case "--max":
			o.max = n
		}
	}
	return o, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "--help", "-h", "help":
		fmt.Fprint(stdout, usage)
		return 0
	case "--version":
		fmt.Fprintln(stdout, "mtd "+version)
		return 0
	}
	cmd := args[0]
	o, err := parseArgs(args[1:])
	if err != nil {
		fmt.Fprintln(stderr, "mtd: "+err.Error())
		return 2
	}
	if cmd != "review" && cmd != "consolidate" {
		fmt.Fprintf(stderr, "mtd: unknown command %q\n%s", cmd, usage)
		return 2
	}
	if len(o.pos) != 1 {
		fmt.Fprintf(stderr, "mtd: %s needs exactly one tools.json\n", cmd)
		return 2
	}
	tools, err := loadTools(o.pos[0])
	if err != nil {
		fmt.Fprintln(stderr, "mtd: "+err.Error())
		return 2
	}
	if cmd == "review" {
		rep := buildReview(tools, config{maxTools: o.maxTools, groupMin: o.groupMin})
		if o.format == "json" {
			writeJSON(stdout, rep)
		} else {
			writeReviewMD(stdout, rep)
		}
		if len(rep.Findings) > 0 {
			return 1
		}
		return 0
	}
	c := consolidate(tools, o.max)
	if o.format == "json" {
		writeJSON(stdout, c)
	} else {
		writeConsolidateMD(stdout, c)
	}
	if len(tools) > o.max {
		return 1
	}
	return 0
}

func writeJSON(w io.Writer, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	w.Write(append(b, '\n'))
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
