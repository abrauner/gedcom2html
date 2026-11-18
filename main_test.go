package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/abrauner/gedcom2html/internal/gedcom"
	"github.com/abrauner/gedcom2html/internal/sample"
	"github.com/abrauner/gedcom2html/internal/tree"
)

var dataRe = regexp.MustCompile(`(?s)<script id="data" type="application/json">(.*?)</script>`)

type pagePerson struct {
	ID     string `json:"id"`
	Name   string `json:"n"`
	Living bool   `json:"l"`
	FamC   []int  `json:"fc"`
	FamS   []int  `json:"fs"`
}

type pageData struct {
	Root   int          `json:"root"`
	People []pagePerson `json:"people"`
	Fams   []struct {
		H int   `json:"h"`
		W int   `json:"w"`
		C []int `json:"c"`
	} `json:"fams"`
}

func readPage(t *testing.T, path string) (string, pageData) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	m := dataRe.FindSubmatch(raw)
	if m == nil {
		t.Fatal("no data block in output")
	}
	var data pageData
	if err := json.Unmarshal(m[1], &data); err != nil {
		t.Fatal(err)
	}
	return string(raw), data
}

func copySample(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("testdata/sample.ged")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "family.ged")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunDefaultOutput(t *testing.T) {
	in := copySample(t)
	var log bytes.Buffer
	if err := run([]string{in}, &log, 2025); err != nil {
		t.Fatalf("run: %v\n%s", err, log.String())
	}
	page, data := readPage(t, strings.TrimSuffix(in, ".ged")+".html")
	if len(data.People) != 8 || !strings.Contains(page, "Lena") {
		t.Errorf("without filter everybody must be in the page, got %d people", len(data.People))
	}
	if !strings.Contains(log.String(), "read 8 people and 3 families (UTF-8)") {
		t.Errorf("log = %q", log.String())
	}
}

func TestRunDeceasedOnly(t *testing.T) {
	in := copySample(t)
	out := filepath.Join(t.TempDir(), "out.html")
	var log bytes.Buffer
	err := run([]string{"-deceased-only", "-o", out, "-lang", "de", "-title", "Familie Müller", "-root", "I3", in}, &log, 2025)
	if err != nil {
		t.Fatalf("run: %v\n%s", err, log.String())
	}
	page, data := readPage(t, out)
	if len(data.People) != 5 || data.Root != 2 {
		t.Errorf("got %d people, root %d", len(data.People), data.Root)
	}
	for _, s := range []string{"Peter", "Sabine", "Lena", "Wagner"} {
		if strings.Contains(page, s) {
			t.Errorf("living person leaked into page: %s", s)
		}
	}
	if !strings.Contains(page, "<title>Familie Müller</title>") {
		t.Error("title not applied")
	}
	if !strings.Contains(log.String(), "5 deceased kept, 3 living removed, 0 living masked") {
		t.Errorf("log = %q", log.String())
	}

	// The cut-off moves with the current year and -max-age.
	if err := run([]string{"-deceased-only", "-max-age", "60", "-o", out, in}, &log, 2025); err != nil {
		t.Fatal(err)
	}
	if _, data = readPage(t, out); len(data.People) != 7 {
		t.Errorf("max-age 60: got %d people, want 7", len(data.People))
	}

	log.Reset()
	if err := run([]string{"-deceased-only", "-living", "mask", "-root", "I7", "-o", out, in}, &log, 2025); err != nil {
		t.Fatal(err)
	}
	page, data = readPage(t, out)
	if len(data.People) != 8 || strings.Contains(page, "Peter") || strings.Contains(page, "Lena") {
		t.Errorf("mask: got %d people", len(data.People))
	}
	// Without a limit Peter's family comes along as well; at reach 1 only
	// Peter is left as a placeholder.
	for want, args := range map[int][]string{8: {"-mask-reach", "all"}, 6: {"-mask-reach", "1"}} {
		if err := run(append([]string{"-deceased-only", "-living", "mask", "-o", out}, append(args, in)...), &bytes.Buffer{}, 2025); err != nil {
			t.Fatal(err)
		}
		if _, d := readPage(t, out); len(d.People) != want {
			t.Errorf("%v: got %d people, want %d", args, len(d.People), want)
		}
	}
	if !strings.Contains(log.String(), "-root I7 not found") {
		t.Errorf("expected a warning about the hidden root, log = %q", log.String())
	}
}

func TestRunErrors(t *testing.T) {
	in := copySample(t)
	notGed := filepath.Join(t.TempDir(), "x.txt")
	os.WriteFile(notGed, []byte("hello world\n"), 0o644)
	cases := map[string][]string{
		"no input":        {},
		"two inputs":      {in, in},
		"missing file":    {filepath.Join(t.TempDir(), "missing.ged")},
		"not gedcom":      {notGed},
		"bad lang":        {"-lang", "fr", in},
		"bad living":      {"-living", "show", in},
		"bad max age":     {"-max-age", "0", in},
		"bad view":        {"-view", "f", in},
		"bad mask reach":  {"-deceased-only", "-living", "mask", "-mask-reach", "0", in},
		"reach w/o mask":  {"-deceased-only", "-mask-reach", "all", in},
		"bad ancestors":   {"-ancestors", "11", in},
		"no descendants":  {"-descendants", "0", in},
		"bad descendants": {"-descendants", "many", in},
		"unknown flag":    {"-nope", in},
		"unwritable out":  {"-o", filepath.Join(t.TempDir(), "no", "such", "dir.html"), in},
	}
	for name, args := range cases {
		var log bytes.Buffer
		if err := run(args, &log, 2025); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

// TestLargeTree covers the target size of the tool: a tree of 3000 people
// has to convert quickly, stay consistent and respect the privacy filter.
func TestLargeTree(t *testing.T) {
	const n, year = 3000, 2025
	dir := t.TempDir()
	in := filepath.Join(dir, "big.ged")
	var ged bytes.Buffer
	if err := sample.Generate(&ged, n, 1, year); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(in, ged.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	doc, err := gedcom.ParseBytes(ged.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	src := tree.Build(doc)
	if len(src.People) != n {
		t.Fatalf("sample has %d people, want %d", len(src.People), n)
	}
	deadIDs := make(map[string]bool)
	for p, dead := range tree.Deceased(src, year, 110) {
		if dead {
			deadIDs[p.ID] = true
		}
	}
	if len(deadIDs) < n/3 || len(deadIDs) > n-n/20 {
		t.Fatalf("sample should mix living and deceased people, got %d deceased of %d", len(deadIDs), n)
	}

	check := func(t *testing.T, data pageData) {
		t.Helper()
		np, nf := len(data.People), len(data.Fams)
		if data.Root < 0 || data.Root >= np {
			t.Fatalf("root %d out of range", data.Root)
		}
		for i, p := range data.People {
			for _, f := range append(append([]int{}, p.FamC...), p.FamS...) {
				if f < 0 || f >= nf {
					t.Fatalf("person %d: family index %d out of range", i, f)
				}
			}
		}
		for i, f := range data.Fams {
			for _, p := range append([]int{f.H, f.W}, f.C...) {
				if p < -1 || p >= np {
					t.Fatalf("family %d: person index %d out of range", i, p)
				}
			}
		}
	}

	t.Run("full", func(t *testing.T) {
		out := filepath.Join(dir, "full.html")
		start := time.Now()
		if err := run([]string{"-o", out, in}, &bytes.Buffer{}, year); err != nil {
			t.Fatal(err)
		}
		if d := time.Since(start); d > 5*time.Second {
			t.Errorf("conversion took %v", d)
		}
		page, data := readPage(t, out)
		if len(data.People) != n {
			t.Errorf("page has %d people, want %d", len(data.People), n)
		}
		if len(page) > 3<<20 {
			t.Errorf("page is %d bytes; expected well below 3 MB for %d people", len(page), n)
		}
		check(t, data)
	})

	t.Run("deceased only", func(t *testing.T) {
		out := filepath.Join(dir, "dead.html")
		if err := run([]string{"-deceased-only", "-o", out, in}, &bytes.Buffer{}, year); err != nil {
			t.Fatal(err)
		}
		_, data := readPage(t, out)
		if len(data.People) != len(deadIDs) {
			t.Errorf("page has %d people, want the %d deceased", len(data.People), len(deadIDs))
		}
		for _, p := range data.People {
			if p.Living || !deadIDs[p.ID] {
				t.Fatalf("living person %q (%s) in deceased-only page", p.ID, p.Name)
			}
		}
		check(t, data)
	})

	t.Run("masked", func(t *testing.T) {
		out := filepath.Join(dir, "mask.html")
		if err := run([]string{"-deceased-only", "-living", "mask", "-o", out, in}, &bytes.Buffer{}, year); err != nil {
			t.Fatal(err)
		}
		_, data := readPage(t, out)
		named, masked := 0, 0
		for _, p := range data.People {
			if p.Living {
				masked++
				if p.ID != "" || p.Name != "" {
					t.Fatalf("placeholder carries identity: %+v", p)
				}
				continue
			}
			named++
			if !deadIDs[p.ID] {
				t.Fatalf("living person %q shown with details", p.ID)
			}
		}
		if named != len(deadIDs) || masked == 0 {
			t.Errorf("got %d named and %d masked people, want %d named and some masked", named, masked, len(deadIDs))
		}
		check(t, data)
	})
}

func BenchmarkConvert3000(b *testing.B) {
	dir := b.TempDir()
	in := filepath.Join(dir, "big.ged")
	var ged bytes.Buffer
	sample.Generate(&ged, 3000, 42, 2025)
	os.WriteFile(in, ged.Bytes(), 0o644)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := run([]string{"-deceased-only", "-o", filepath.Join(dir, "o.html"), in}, &bytes.Buffer{}, 2025); err != nil {
			b.Fatal(err)
		}
	}
}

type branchPage struct {
	Branches []struct {
		Root   int    `json:"root"`
		Color  string `json:"color"`
		Name   string `json:"name"`
		Parent int    `json:"parent"`
	} `json:"branches"`
	People []struct {
		Name   string `json:"n"`
		Branch int    `json:"br"`
		Marr   bool   `json:"bm"`
	} `json:"people"`
}

func readBranches(t *testing.T, path string) branchPage {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var data branchPage
	if err := json.Unmarshal(dataRe.FindSubmatch(raw)[1], &data); err != nil {
		t.Fatal(err)
	}
	return data
}

func TestRunBranches(t *testing.T) {
	in := copySample(t)
	out := filepath.Join(t.TempDir(), "out.html")
	var log bytes.Buffer

	// Karl (I3) has two children; only Peter (I5) has descendants.
	if err := run([]string{"-branches-of", "I3", "-o", out, in}, &log, 2025); err != nil {
		t.Fatal(err)
	}
	data := readBranches(t, out)
	if len(data.Branches) != 1 || data.Branches[0].Root != 4 || data.Branches[0].Color != "#d1495b" {
		t.Fatalf("branches = %+v", data.Branches)
	}
	marks := map[string][2]any{}
	for _, p := range data.People {
		marks[p.Name] = [2]any{p.Branch, p.Marr}
	}
	for name, want := range map[string][2]any{
		"Peter Müller": {1, false}, "Lena Müller": {1, false}, "Sabine Wagner": {1, true},
		"Frieda Müller": {0, false}, "Karl Müller Jr.": {0, false},
	} {
		if marks[name] != want {
			t.Errorf("%s: got %v, want %v", name, marks[name], want)
		}
	}
	if !strings.Contains(log.String(), "line 1: Peter Müller (I5) #d1495b\n") {
		t.Errorf("log = %q", log.String())
	}

	// Explicit branches with and without colour, repeated flags, unknown id.
	log.Reset()
	err := run([]string{"-branch", "I1=teal", "-branch", "@I5@", "-branch", "I1=#000000", "-branch", "I99", "-branches-of", "I3", "-o", out, in}, &log, 2025)
	if err != nil {
		t.Fatal(err)
	}
	data = readBranches(t, out)
	// Peter descends from I1, so his group is nested and shaded from teal.
	if b := data.Branches; len(b) != 2 || b[0].Color != "teal" || b[0].Root != 0 ||
		b[1].Parent != 1 || b[1].Root != 4 || !strings.HasPrefix(b[1].Color, "#") || b[1].Name != "Peter Müller" {
		t.Errorf("branches = %+v", data.Branches)
	}
	if !strings.Contains(log.String(), "-branch I99 not found") {
		t.Errorf("log = %q", log.String())
	}

	// A branch root hidden by the privacy filter is skipped, not an error.
	log.Reset()
	if err := run([]string{"-deceased-only", "-branch", "I5", "-branches-of", "I404", "-o", out, in}, &log, 2025); err != nil {
		t.Fatal(err)
	}
	if data = readBranches(t, out); len(data.Branches) != 0 {
		t.Errorf("branches = %+v", data.Branches)
	}
	if !strings.Contains(log.String(), "-branch I5 not found") || !strings.Contains(log.String(), "-branches-of I404 not found") {
		t.Errorf("log = %q", log.String())
	}

	if err := run([]string{"-branch", "I1=rgb(1,2,3)", "-o", out, in}, &log, 2025); err == nil {
		t.Error("an invalid colour must be rejected")
	}
}

// writeGed writes data as a GEDCOM file into a temporary directory.
func writeGed(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "family.ged")
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

const livingFounderGed = `0 @I1@ INDI
1 NAME Old /Father/
1 SEX M
1 DEAT Y
1 FACT Stammvater der Weißen Linie
2 TYPE Stammeltern
0 @I2@ INDI
1 NAME Secret /Founder/
1 SEX M
1 BIRT
2 DATE 1975
1 FACT Stammhaus Lindenhof
2 TYPE Stammeltern
0 @I3@ INDI
1 NAME Secret /Sibling/
1 BIRT
2 DATE 1977
0 @F1@ FAM
1 HUSB @I1@
1 CHIL @I2@
1 CHIL @I3@
`

func TestRunLivingFounder(t *testing.T) {
	in := writeGed(t, livingFounderGed)
	out := filepath.Join(t.TempDir(), "out.html")
	for _, c := range []struct {
		args   []string
		people int
	}{
		{[]string{"-deceased-only"}, 2},              // founder kept as placeholder, sibling removed
		{[]string{"-deceased-only", "-no-lines"}, 1}, // no living founder kept
		{[]string{"-deceased-only", "-living", "mask"}, 3},
	} {
		var log bytes.Buffer
		if err := run(append(c.args, "-o", out, in), &log, 2025); err != nil {
			t.Fatalf("%v: %v\n%s", c.args, err, log.String())
		}
		page, data := readPage(t, out)
		if len(data.People) != c.people {
			t.Errorf("%v: got %d people, want %d", c.args, len(data.People), c.people)
		}
		if strings.Contains(page, "Secret") || strings.Contains(page, "1975") || strings.Contains(page, `"I2"`) {
			t.Errorf("%v: living founder's data leaked", c.args)
		}
	}
}

const linesGed = `0 @I1@ INDI
1 NAME Weiss /Vater/
1 SEX M
1 DEAT Y
1 FACT Stammvater der Weißen Linie
2 TYPE Stammeltern
0 @I2@ INDI
1 NAME Lindenhof /Gruender/
1 SEX M
1 DEAT Y
1 FACT Stammhaus Lindenhof
2 TYPE Stammeltern
0 @I3@ INDI
1 NAME Lindenhof /Sohn/
1 DEAT Y
0 @F1@ FAM
1 HUSB @I1@
1 CHIL @I2@
0 @F2@ FAM
1 HUSB @I2@
1 CHIL @I3@
`

func TestRunFamilyLines(t *testing.T) {
	in := writeGed(t, linesGed)
	out := filepath.Join(t.TempDir(), "out.html")
	var log bytes.Buffer
	if err := run([]string{"-o", out, in}, &log, 2025); err != nil {
		t.Fatal(err)
	}
	data := readBranches(t, out)
	if len(data.Branches) != 2 || data.Branches[0].Name != "Weiße Linie" || data.Branches[1].Name != "Stammhaus Lindenhof" || data.Branches[1].Parent != 1 {
		t.Fatalf("branches = %+v", data.Branches)
	}
	if !regexp.MustCompile(`line 1: Weiße Linie \(I1\) #d4d7dc\nline 2: Stammhaus Lindenhof \(I2\) #[0-9a-f]{6} in Weiße Linie\n`).MatchString(log.String()) {
		t.Errorf("log = %q", log.String())
	}

	// -no-lines ignores the founder facts; flag groups still work.
	log.Reset()
	if err := run([]string{"-no-lines", "-branch", "I2=teal", "-o", out, in}, &log, 2025); err != nil {
		t.Fatal(err)
	}
	data = readBranches(t, out)
	if len(data.Branches) != 1 || data.Branches[0].Name != "Lindenhof Gruender" || data.Branches[0].Color != "teal" || data.Branches[0].Root != 1 {
		t.Errorf("-no-lines: branches = %+v", data.Branches)
	}
	if !strings.Contains(log.String(), "line 1: Lindenhof Gruender (I2) teal\n") {
		t.Errorf("-no-lines: log = %q", log.String())
	}

	// Flag errors are still reported with founder facts present.
	if err := run([]string{"-branch", "I2=url(x)", "-o", out, in}, &log, 2025); err == nil {
		t.Error("an invalid colour must be rejected")
	}

	// A living founder in hide mode is logged without id.
	in = writeGed(t, livingFounderGed)
	log.Reset()
	if err := run([]string{"-deceased-only", "-o", out, in}, &log, 2025); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(log.String(), "line 2: Stammhaus Lindenhof (living founder) ") {
		t.Errorf("living founder: log = %q", log.String())
	}
}

func TestFlagValues(t *testing.T) {
	var g generations
	for in, want := range map[string]string{"all": "all", "0": "0", "10": "10"} {
		if err := g.Set(in); err != nil || g.String() != want {
			t.Errorf("generations %q: got %q, %v", in, g.String(), err)
		}
	}
	for _, in := range []string{"-1", "11", "x"} {
		if g.Set(in) == nil {
			t.Errorf("generations %q must be rejected", in)
		}
	}
	var r reach
	for in, want := range map[string]string{"all": "all", "1": "1", "7": "7"} {
		if err := r.Set(in); err != nil || r.String() != want {
			t.Errorf("reach %q: got %q, %v", in, r.String(), err)
		}
	}
	if r.Set("0") == nil {
		t.Error("reach 0 must be rejected")
	}
	var l list
	l.Set("a")
	l.Set("b")
	if l.String() != "a,b" {
		t.Errorf("list = %q", l.String())
	}
}

func TestRunHelp(t *testing.T) {
	var log bytes.Buffer
	if err := run([]string{"-h"}, &log, 2025); err == nil {
		t.Error("-h must stop the run")
	}
	for _, f := range []string{"-deceased-only", "-living", "-no-lines", "-branch", "-view"} {
		if !strings.Contains(log.String(), f) {
			t.Errorf("usage does not mention %s", f)
		}
	}
}

func TestRunVersion(t *testing.T) {
	var log bytes.Buffer
	if err := run([]string{"-version"}, &log, 2025); err != nil {
		t.Fatalf("run -version: %v", err)
	}
	if !regexp.MustCompile(`^gedcom2html \S+\n$`).MatchString(log.String()) {
		t.Errorf("version output = %q", log.String())
	}

	old := version
	defer func() { version = old }()
	version = "v1.2.3"
	if appVersion() != "v1.2.3" {
		t.Errorf("a version set at build time must win, got %q", appVersion())
	}
}

func TestRunWarnsAboutLowMaxAge(t *testing.T) {
	in := copySample(t)
	out := filepath.Join(t.TempDir(), "out.html")
	for args, warn := range map[string]bool{"60": true, "99": true, "100": false, "110": false} {
		var log bytes.Buffer
		if err := run([]string{"-deceased-only", "-max-age", args, "-o", out, in}, &log, 2025); err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(log.String(), "warning: -max-age"); got != warn {
			t.Errorf("-max-age %s: warning %v, want %v\n%s", args, got, warn, log.String())
		}
	}
	// Without -deceased-only the value does not matter.
	var log bytes.Buffer
	if err := run([]string{"-max-age", "60", "-o", out, in}, &log, 2025); err != nil || strings.Contains(log.String(), "warning: -max-age") {
		t.Errorf("unexpected warning without -deceased-only: %v\n%s", err, log.String())
	}
}
