package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func runCLI(args ...string) (int, string, string) {
	var o, e bytes.Buffer
	c := run(args, &o, &e)
	return c, o.String(), e.String()
}

func load(t *testing.T, f string) []tool {
	t.Helper()
	ts, err := loadTools("testdata/" + f)
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

func rulesOf(fs []finding) string {
	var s []string
	for _, f := range fs {
		s = append(s, f.Rule)
	}
	return strings.Join(s, ",")
}

var cfg = config{maxTools: 20, groupMin: 3}

func TestR01(t *testing.T) {
	if !strings.Contains(rulesOf(review(load(t, "dup.json"), cfg)), "SK022-R01") {
		t.Fatal("dup must give R01")
	}
	if strings.Contains(rulesOf(review(load(t, "good.json"), cfg)), "SK022-R01") {
		t.Fatal("good must not give R01")
	}
}

func TestR02(t *testing.T) {
	fs := review(load(t, "generic.json"), cfg)
	if !strings.Contains(rulesOf(fs), "SK022-R02") || fs[0].Tool != "get_data" || fs[0].Field != "name" {
		t.Fatalf("got %+v", fs)
	}
	if strings.Contains(rulesOf(review(load(t, "good.json"), cfg)), "SK022-R02") {
		t.Fatal("good must not give R02")
	}
}

func TestR03(t *testing.T) {
	if !strings.Contains(rulesOf(review(load(t, "oneline.json"), cfg)), "SK022-R03") {
		t.Fatal("oneline must give R03")
	}
	if strings.Contains(rulesOf(review(load(t, "good.json"), cfg)), "SK022-R03") {
		t.Fatal("good must not give R03")
	}
}

func TestR04(t *testing.T) {
	if !strings.Contains(rulesOf(review(load(t, "nolimit.json"), cfg)), "SK022-R04") {
		t.Fatal("nolimit must give R04")
	}
	if strings.Contains(rulesOf(review(load(t, "withlimit.json"), cfg)), "SK022-R04") {
		t.Fatal("withlimit must not give R04")
	}
}

func TestR05(t *testing.T) {
	fs := review(load(t, "bad-errors.json"), cfg)
	n := 0
	for _, f := range fs {
		if f.Rule == "SK022-R05" {
			n++
		}
	}
	if n != 3 {
		t.Fatalf("want 3 R05, got %d", n)
	}
	if errorProblem("Order 9 not found because it does not exist. Check the id and retry.") != "" {
		t.Fatal("good error flagged")
	}
	if errorProblem("Order not found") == "" {
		t.Fatal("no next step must be flagged")
	}
}

func TestR06(t *testing.T) {
	fs := review(load(t, "tools35.json"), cfg)
	if !strings.Contains(rulesOf(fs), "SK022-R06") {
		t.Fatal("35 tools must give R06")
	}
	fs = review(load(t, "tools35.json"), config{maxTools: 40, groupMin: 3})
	if strings.Contains(rulesOf(fs), "SK022-R06") {
		t.Fatal("limit 40 must not give R06")
	}
}

func TestR07(t *testing.T) {
	fs := review(load(t, "prefix-enum.json"), cfg)
	var fields []string
	for _, f := range fs {
		if f.Rule == "SK022-R07" {
			fields = append(fields, f.Field)
		}
	}
	if len(fields) != 2 {
		t.Fatalf("want 2 R07, got %v", fields)
	}
	if strings.Contains(rulesOf(review(load(t, "good.json"), cfg)), "SK022-R07") {
		t.Fatal("good must not give R07")
	}
}

func TestGoodHasNoFindings(t *testing.T) {
	if fs := review(load(t, "good.json"), cfg); len(fs) != 0 {
		t.Fatalf("%+v", fs)
	}
}

func TestCamelAndSplit(t *testing.T) {
	if got := strings.Join(splitName("listOrders"), "_"); got != "list_orders" {
		t.Fatal(got)
	}
	if singular("categories") != "category" || singular("status") != "status" {
		t.Fatal("singular")
	}
}

func TestConsolidatePreservesCapabilities(t *testing.T) {
	ts := load(t, "tools35.json")
	c := consolidate(ts, 20)
	if !c.Preserved || c.ToolsAfter != 7 || c.TokensAfter >= c.TokensBefore {
		t.Fatalf("%+v", c)
	}
	n := 0
	for _, p := range c.Proposals {
		n += len(p.Actions)
	}
	if n != 35 {
		t.Fatalf("mapped %d", n)
	}
}

func TestConsolidateNoGroups(t *testing.T) {
	c := consolidate(load(t, "good.json"), 20)
	if len(c.Proposals) != 0 || !c.Preserved || c.ToolsAfter != 6 {
		t.Fatalf("%+v", c)
	}
}

func TestLoadErrors(t *testing.T) {
	for _, f := range []string{"invalid.json", "missing-name.json", "nope.json"} {
		if _, err := loadTools("testdata/" + f); err == nil {
			t.Fatal(f)
		}
	}
}

func TestParseArgs(t *testing.T) {
	if _, err := parseArgs([]string{"--format", "xml"}); err == nil {
		t.Fatal("bad format")
	}
	if _, err := parseArgs([]string{"--max-tools=0"}); err == nil {
		t.Fatal("zero")
	}
	o, err := parseArgs([]string{"x.json", "--max=5"})
	if err != nil || o.max != 5 || len(o.pos) != 1 {
		t.Fatal(o, err)
	}
}

// e2e

func TestE2EVersionHelp(t *testing.T) {
	c, o, _ := runCLI("--version")
	if c != 0 || !strings.HasPrefix(o, "mtd ") {
		t.Fatal(c, o)
	}
	c, o, _ = runCLI("--help")
	if c != 0 || !strings.Contains(o, "Exit codes") {
		t.Fatal(c, o)
	}
}

func TestE2E35ToolsR06AndMerge(t *testing.T) {
	c, o, _ := runCLI("review", "testdata/tools35.json")
	if c != 1 || !strings.Contains(o, "SK022-R06") {
		t.Fatal(c)
	}
	c, o, _ = runCLI("consolidate", "testdata/tools35.json")
	if c != 1 || !strings.Contains(o, "manage_order") {
		t.Fatal(c, o)
	}
}

func TestE2EGetData(t *testing.T) {
	c, o, _ := runCLI("review", "testdata/generic.json")
	if c != 1 || !strings.Contains(o, "SK022-R02 get_data [name]") {
		t.Fatal(c, o)
	}
}

func TestE2EListingWithoutCursor(t *testing.T) {
	c, o, _ := runCLI("review", "testdata/nolimit.json")
	if c != 1 || !strings.Contains(o, "SK022-R04 list_orders") {
		t.Fatal(c, o)
	}
}

func TestE2EOneLine(t *testing.T) {
	c, o, _ := runCLI("review", "testdata/oneline.json")
	if c != 1 || !strings.Contains(o, "SK022-R03 export_report [description]") {
		t.Fatal(c, o)
	}
}

func TestE2EGoodExitsZero(t *testing.T) {
	c, o, _ := runCLI("review", "testdata/good.json")
	if c != 0 || !strings.Contains(o, "No findings") {
		t.Fatal(c, o)
	}
	c, _, _ = runCLI("review", "testdata/empty.json")
	if c != 0 {
		t.Fatal("empty server")
	}
	c, _, _ = runCLI("consolidate", "testdata/good.json")
	if c != 0 {
		t.Fatal("consolidate good")
	}
}

func TestE2EInvalidJSON(t *testing.T) {
	c, _, e := runCLI("review", "testdata/invalid.json")
	if c != 2 || !strings.Contains(e, "mtd:") {
		t.Fatal(c, e)
	}
}

func TestE2EDuplicatesByIntent(t *testing.T) {
	c, o, _ := runCLI("review", "testdata/dup.json")
	if c != 1 || !strings.Contains(o, "manage_issue") {
		t.Fatal(c, o)
	}
}

func TestE2EUsageErrors(t *testing.T) {
	for _, a := range [][]string{{}, {"bogus", "x"}, {"review"}, {"review", "a", "b"}, {"review", "--format", "xml", "x"}, {"review", "--nope", "x"}, {"review", "testdata/nope.json"}} {
		if c, _, _ := runCLI(a...); c != 2 {
			t.Fatalf("%v gave %d", a, c)
		}
	}
}

func TestE2EJSONDeterministic(t *testing.T) {
	_, a, _ := runCLI("review", "testdata/tools35.json", "--format", "json")
	_, b, _ := runCLI("review", "testdata/tools35.json", "--format", "json")
	if a != b {
		t.Fatal("not deterministic")
	}
	var r reviewReport
	if err := json.Unmarshal([]byte(a), &r); err != nil || r.ToolCount != 35 || len(r.Findings) == 0 {
		t.Fatal(err)
	}
	_, c, _ := runCLI("consolidate", "testdata/tools35.json", "--format", "json")
	var cs consolidation
	if err := json.Unmarshal([]byte(c), &cs); err != nil || !cs.Preserved {
		t.Fatal(err)
	}
}

func TestE2EGroupMinFlag(t *testing.T) {
	c, _, _ := runCLI("review", "testdata/dup.json", "--group-min", "5")
	if c == 1 {
		_, o, _ := runCLI("review", "testdata/dup.json", "--group-min", "5")
		if strings.Contains(o, "SK022-R01") {
			t.Fatal("group-min ignored")
		}
	}
}
