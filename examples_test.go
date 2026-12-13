package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/abrauner/gedcom2html/internal/gedcom"
	"github.com/abrauner/gedcom2html/internal/tree"
)

const showcasePath = "examples/showcase.ged"

// showcaseLiving are people the file records without any death information
// and born after 1940, so they count as living in every year this century.
var showcaseLiving = []string{
	"Colin Calloway", "Susan Calloway", "Michael Ashford", "Helen Ashford",
	"Martin Ashford", "Neil Ashford", "Claire Ashford", "Imogen Ashford",
	"Felix Ashford", "Janet Wells", "Tom Reed", "Noah Reed", "Ruby Reed",
}

// showcaseInferred are presumed dead without a death record: by birth year
// (Gordon), by the marriage date (Elsie) and by a child's birth (Nora).
// All were born at least 130 years ago, so 2040 does not change this.
var showcaseInferred = []string{"Gordon Ashford", "Elsie Holt", "Nora King"}

// showcaseAncestor is the common ancestor of every line founder.
const showcaseAncestor = "Gideon Ashford"

// showcaseBranchName is a person who is not a founder, for -branch.
const showcaseBranchName = "Dennis Ashford"

type showcasePerson struct {
	ID     string `json:"id"`
	Name   string `json:"n"`
	Living bool   `json:"l"`
	Founde bool   `json:"lf"`
}

func runShowcase(t *testing.T, year int, args ...string) (string, []showcasePerson, string) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "showcase.html")
	var log bytes.Buffer
	full := append(append([]string{}, args...), "-o", out, showcasePath)
	if err := run(full, io.Discard, &log, year); err != nil {
		t.Fatalf("run %v: %v\n%s", args, err, log.String())
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	m := dataRe.FindSubmatch(raw)
	if m == nil {
		t.Fatal("no data block in output")
	}
	var data struct {
		People []showcasePerson `json:"people"`
	}
	if err := json.Unmarshal(m[1], &data); err != nil {
		t.Fatal(err)
	}
	return string(raw), data.People, log.String()
}

func TestShowcase(t *testing.T) {
	text, err := os.ReadFile(showcasePath)
	if err != nil {
		t.Fatal(err)
	}
	file := string(text)

	t.Run("parses", func(t *testing.T) {
		doc, err := gedcom.ParseFile(showcasePath)
		if err != nil {
			t.Fatal(err)
		}
		if len(doc.Warnings) != 0 {
			t.Errorf("warnings: %v", doc.Warnings)
		}
	})

	t.Run("lines grow from the children of one ancestor", func(t *testing.T) {
		doc, err := gedcom.ParseFile(showcasePath)
		if err != nil {
			t.Fatal(err)
		}
		tr := tree.Build(doc)
		var root *tree.Person
		for _, p := range tr.People {
			if p.Name == showcaseAncestor {
				root = p
			}
		}
		if root == nil {
			t.Fatalf("%s not in the file", showcaseAncestor)
		}
		below := map[*tree.Person]bool{}
		var walk func(p *tree.Person)
		walk = func(p *tree.Person) {
			for _, f := range p.FamS {
				for _, c := range f.Children {
					if !below[c] {
						below[c] = true
						walk(c)
					}
				}
			}
		}
		walk(root)
		// six children; the four with children of their own found the lines
		if len(root.FamS) != 1 || len(root.FamS[0].Children) != 6 {
			t.Fatalf("%s must have one family with six children", showcaseAncestor)
		}
		withKids := 0
		for _, c := range root.FamS[0].Children {
			kids := 0
			for _, f := range c.FamS {
				kids += len(f.Children)
			}
			if kids > 0 {
				withKids++
				if c.Line == "" {
					t.Errorf("%s has children but founds no line", c.Name)
				}
			} else if c.Line != "" {
				t.Errorf("%s has no children but founds a line", c.Name)
			}
		}
		if withKids != 4 {
			t.Errorf("%d children with descendants, want 4", withKids)
		}
		// every line and house descends from the ancestor
		for _, p := range tr.People {
			if p.Line != "" && !below[p] {
				t.Errorf("%s (%s) does not descend from %s", p.Name, p.Line, showcaseAncestor)
			}
		}
		// few marriages between the lines: both partners descend from him
		between := 0
		for _, f := range tr.Families {
			if f.Husband != nil && f.Wife != nil && below[f.Husband] && below[f.Wife] {
				between++
			}
		}
		if between != 2 {
			t.Errorf("%d marriages between his descendants, want exactly 2", between)
		}
	})

	t.Run("size", func(t *testing.T) {
		_, people, log := runShowcase(t, 2026)
		if len(people) < 60 || len(people) > 100 {
			t.Errorf("%d people, want 60..100", len(people))
		}
		if !strings.Contains(log, "families") {
			t.Errorf("log = %q", log)
		}
		if n := strings.Count(file, " FAM\n"); n < 25 {
			t.Errorf("%d families, want at least 25", n)
		}
	})

	t.Run("forms", func(t *testing.T) {
		for _, s := range []string{
			"ABT ", "BEF ", "AFT ", "BET ", " AND ", "1 CHR", "1 CREM", "1 DIV", "1 OCCU",
			"CONC ", "CONT ", "1 SOUR gedcom2html showcase", "0 @N1@ NOTE", "1 NOTE @N1@",
		} {
			if !strings.Contains(file, s) {
				t.Errorf("file lacks %q", s)
			}
		}
		if !strings.Contains(file, "1 DIV Y") {
			t.Error("file lacks a divorce without date")
		}
		if !regexp.MustCompile(`(?m)^1 DIV\n2 DATE `).MatchString(file) {
			t.Error("file lacks a divorce with date")
		}
	})

	t.Run("lines", func(t *testing.T) {
		_, _, log := runShowcase(t, 2026)
		if n := len(regexp.MustCompile(`(?m)^line \d+:`).FindAllString(log, -1)); n < 8 {
			t.Errorf("%d line groups, want at least 8\n%s", n, log)
		}
		if n := strings.Count(log, " in "); n < 4 {
			t.Errorf("%d nested groups, want at least 4\n%s", n, log)
		}
		for _, s := range []string{"White Line", "Yellow Line", "Green Line", "Northmoor Line", "Lantern Row", "Riverside"} {
			if !strings.Contains(log, s) {
				t.Errorf("no group %q in log", s)
			}
		}
	})

	t.Run("no person in founder facts", func(t *testing.T) {
		given := map[string]bool{}
		for _, m := range regexp.MustCompile(`(?m)^2 GIVN (.+)$`).FindAllStringSubmatch(file, -1) {
			for _, w := range strings.Fields(m[1]) {
				given[w] = true
			}
		}
		facts := regexp.MustCompile(`(?m)^1 (?:FACT|EVEN) (.+)$`).FindAllStringSubmatch(file, -1)
		if len(facts) < 8 {
			t.Fatalf("%d founder facts, want at least 8", len(facts))
		}
		for _, f := range facts {
			for _, w := range strings.FieldsFunc(f[1], func(r rune) bool { return r == ' ' || r == '-' }) {
				if given[w] {
					t.Errorf("founder fact %q names a person (%s)", f[1], w)
				}
			}
		}
	})

	for _, year := range []int{2026, 2040} {
		for _, mode := range [][]string{
			{"-deceased-only", "-living", "hide"},
			{"-deceased-only", "-living", "mask", "-mask-reach", "all"},
		} {
			t.Run("privacy "+strings.Join(mode, " "), func(t *testing.T) {
				page, people, log := runShowcase(t, year, mode...)
				for _, name := range showcaseLiving {
					if strings.Contains(page, name) {
						t.Errorf("year %d: living person %q leaked", year, name)
					}
				}
				for _, name := range showcaseInferred {
					if !strings.Contains(page, name) {
						t.Errorf("year %d: presumed dead %q missing", year, name)
					}
				}
				if mode[2] == "mask" {
					if !strings.Contains(log, "living masked") || strings.Contains(log, " 0 living masked") {
						t.Errorf("nobody masked: %s", log)
					}
					founders := 0
					for _, p := range people {
						if p.Founde {
							founders++
						}
					}
					if founders == 0 {
						t.Error("no living founder placeholder in the masked page")
					}
				}
			})
		}
	}

	t.Run("views", func(t *testing.T) {
		for _, view := range []string{"top-down", "left-right", "fan"} {
			_, people, _ := runShowcase(t, 2026, "-view", view, "-ancestors", "all", "-descendants", "all")
			if len(people) == 0 {
				t.Errorf("view %s: empty page", view)
			}
		}
		runShowcase(t, 2026, "-no-lines")
		runShowcase(t, 2026, "-no-notes", "-lang", "de")
	})

	t.Run("branch", func(t *testing.T) {
		_, people, _ := runShowcase(t, 2026)
		id := ""
		for _, p := range people {
			if p.Name == showcaseBranchName {
				id = p.ID
			}
		}
		if id == "" {
			t.Fatalf("%s not in the file", showcaseBranchName)
		}
		_, _, log := runShowcase(t, 2026, "-branch", id+"=#d1495b")
		if !strings.Contains(log, showcaseBranchName) {
			t.Errorf("no group for the branch root:\n%s", log)
		}
	})
}
