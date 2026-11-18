package render

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/abrauner/gedcom2html/internal/gedcom"
	"github.com/abrauner/gedcom2html/internal/tree"
)

var dataRe = regexp.MustCompile(`(?s)<script id="data" type="application/json">(.*?)</script>`)

func load(t *testing.T, data string) *tree.Tree {
	t.Helper()
	doc, err := gedcom.ParseBytes([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	return tree.Build(doc)
}

func sampleTree(t *testing.T) *tree.Tree {
	t.Helper()
	doc, err := gedcom.ParseFile("../../testdata/sample.ged")
	if err != nil {
		t.Fatal(err)
	}
	return tree.Build(doc)
}

func renderPage(t *testing.T, tr *tree.Tree, opts Options) (string, payload) {
	t.Helper()
	var buf bytes.Buffer
	if err := Render(&buf, tr, opts); err != nil {
		t.Fatalf("Render: %v", err)
	}
	page := buf.String()
	m := dataRe.FindStringSubmatch(page)
	if m == nil {
		t.Fatal("no data block in page")
	}
	var data payload
	if err := json.Unmarshal([]byte(m[1]), &data); err != nil {
		t.Fatalf("embedded data is not valid JSON: %v", err)
	}
	return page, data
}

func TestRenderSample(t *testing.T) {
	page, data := renderPage(t, sampleTree(t), Options{Title: "Müller & Co <test>"})
	if !strings.HasPrefix(page, "<!DOCTYPE html>") || !strings.Contains(page, "</html>") {
		t.Error("not a complete HTML document")
	}
	if strings.Contains(page, "{{") {
		t.Error("unreplaced placeholder left in page")
	}
	if !strings.Contains(page, "<title>Müller &amp; Co &lt;test&gt;</title>") || strings.Contains(page, "<test>") {
		t.Error("title missing or not escaped")
	}
	if regexp.MustCompile(`(?i)(src|href)="https?:`).MatchString(page) {
		t.Error("page must be self-contained")
	}
	if len(data.People) != 8 || len(data.Families) != 3 || data.Lang != "en" || data.DeceasedOnly {
		t.Fatalf("payload wrong: %d people, %d families, lang %q", len(data.People), len(data.Families), data.Lang)
	}
	j := data.People[0]
	if j.ID != "I1" || j.Name != "Johann Heinrich Müller" || j.Surname != "Müller" || j.Sex != "M" ||
		j.BirthDate != "12 MAR 1850" || j.BirthPlace != "Münster, Westfalen" || j.BirthYear != 1850 ||
		j.DeathYear != 1921 || !j.Dead || j.Occupation != "Schmied" || !strings.Contains(j.Notes, "Blacksmith") {
		t.Errorf("person data wrong: %+v", j)
	}
	if len(j.FamS) != 1 || j.FamS[0] != 0 || len(j.FamC) != 0 {
		t.Errorf("family links wrong: %+v", j)
	}
	f := data.Families[1]
	if f.Husband != 2 || f.Wife != 3 || len(f.Children) != 2 || f.Children[0] != 7 || f.Children[1] != 4 {
		t.Errorf("family wrong: %+v", f)
	}
	if data.Families[0].MarrDate != "20 MAY 1878" || data.Families[0].MarrPlc != "Münster" {
		t.Errorf("marriage wrong: %+v", data.Families[0])
	}
	if data.Root != 0 {
		t.Errorf("root = %d, want 0", data.Root)
	}
}

func TestRenderIndicesAreConsistent(t *testing.T) {
	_, data := renderPage(t, sampleTree(t), Options{})
	for i, p := range data.People {
		for _, fi := range p.FamS {
			f := data.Families[fi]
			if f.Husband != i && f.Wife != i {
				t.Errorf("person %d lists family %d as partner but is not in it", i, fi)
			}
		}
		for _, fi := range p.FamC {
			found := false
			for _, c := range data.Families[fi].Children {
				found = found || c == i
			}
			if !found {
				t.Errorf("person %d lists family %d as child but is not in it", i, fi)
			}
		}
	}
}

func TestRenderOptions(t *testing.T) {
	tr := sampleTree(t)
	page, data := renderPage(t, tr, Options{Lang: "de", RootID: "@I3@", OmitNotes: true, DeceasedOnly: true})
	if data.Lang != "de" || data.Root != 2 || !data.DeceasedOnly {
		t.Errorf("options not applied: %+v", data)
	}
	if !strings.Contains(page, `<html lang="de">`) || !strings.Contains(page, "<title>Stammbaum</title>") {
		t.Error("German defaults missing")
	}
	if strings.Contains(page, "Blacksmith") || strings.Contains(page, "Shared note") {
		t.Error("notes must be omitted")
	}
	_, data = renderPage(t, tr, Options{Lang: "xx", RootID: "nope"})
	if data.Lang != "en" || data.Root != 0 {
		t.Errorf("fallbacks wrong: lang %q root %d", data.Lang, data.Root)
	}
}

func TestRenderView(t *testing.T) {
	tr := sampleTree(t)
	for name, code := range map[string]string{"": "", "top-down": "v", "left-right": "h", "fan": "f", "bogus": ""} {
		_, data := renderPage(t, tr, Options{View: name})
		if data.View != code {
			t.Errorf("view %q: payload view = %q, want %q", name, data.View, code)
		}
	}
	if !ValidView("fan") || ValidView("f") || ValidView("") {
		t.Error("ValidView accepts the wrong names")
	}
}

func TestRenderGenerations(t *testing.T) {
	tr := sampleTree(t)
	_, data := renderPage(t, tr, Options{Ancestors: 6, Descendants: AllGenerations})
	if data.Ancestors != 6 || data.Descendants != AllGenerations {
		t.Errorf("generations not applied: anc %d desc %d", data.Ancestors, data.Descendants)
	}
	_, data = renderPage(t, tr, Options{Ancestors: 11, Descendants: -1})
	if data.Ancestors != 4 || data.Descendants != 3 {
		t.Errorf("invalid generations must fall back to the default: anc %d desc %d", data.Ancestors, data.Descendants)
	}
}

func TestRenderNoAncestors(t *testing.T) {
	page, data := renderPage(t, sampleTree(t), Options{Ancestors: 6, NoAncestors: true})
	if data.Ancestors != 0 || !strings.Contains(dataRe.FindStringSubmatch(page)[1], `"anc":0`) {
		t.Errorf("no ancestors must be sent as 0, got %d", data.Ancestors)
	}
}

func TestRenderDefaultRootIsConnected(t *testing.T) {
	_, data := renderPage(t, load(t, "0 @I1@ INDI\n1 NAME Loner\n0 @I2@ INDI\n1 NAME Dad\n0 @I3@ INDI\n1 NAME Kid\n0 @F1@ FAM\n1 HUSB @I2@\n1 CHIL @I3@\n"), Options{})
	if data.Root != 1 {
		t.Errorf("root = %d, want the first connected person (1)", data.Root)
	}
	_, data = renderPage(t, load(t, "0 @I1@ INDI\n1 NAME Loner\n"), Options{})
	if data.Root != 0 {
		t.Errorf("root = %d, want 0", data.Root)
	}
}

func TestRenderEmptyTree(t *testing.T) {
	_, data := renderPage(t, load(t, "0 HEAD\n0 TRLR\n"), Options{})
	if data.Root != -1 || data.People == nil || data.Families == nil {
		t.Errorf("empty tree payload wrong: %+v", data)
	}
}

func TestRenderEscapesHostileContent(t *testing.T) {
	tr := load(t, "0 @I1@ INDI\n1 NAME <b>&\"' /O'Neil/\n1 NOTE <img src=x onerror=alert(2)>\n1 OCCU </script><script>alert(1)</script>{{TITLE}}\n")
	page, data := renderPage(t, tr, Options{Title: "T"})
	if strings.Count(page, "</script>") != 2 || strings.Contains(page, "<script>alert") || strings.Contains(page, "<img") {
		t.Error("record content must not be able to inject markup")
	}
	if data.People[0].Name != `<b>&"' O'Neil` {
		t.Errorf("name did not survive the round trip: %q", data.People[0].Name)
	}
	if data.People[0].Occupation != "</script><script>alert(1)</script>{{TITLE}}" {
		t.Errorf("occupation did not survive the round trip: %q", data.People[0].Occupation)
	}
}

func TestRenderDeceasedOnlyHidesLiving(t *testing.T) {
	src := sampleTree(t)
	living := []string{"Peter", "Sabine", "Wagner", "Lena", "1950", "1952", "1985", "1980", "I5", "I6", "I7"}

	hidden, _ := tree.FilterDeceased(src, tree.PrivacyOptions{CurrentYear: 2025, MaxAge: 110, Mode: tree.HideLiving})
	page, data := renderPage(t, hidden, Options{DeceasedOnly: true})
	for _, s := range living {
		if strings.Contains(dataRe.FindStringSubmatch(page)[1], s) {
			t.Errorf("hide: data of a living person leaked: %q", s)
		}
	}
	if len(data.People) != 5 {
		t.Errorf("hide: %d people in page, want 5", len(data.People))
	}

	masked, _ := tree.FilterDeceased(src, tree.PrivacyOptions{CurrentYear: 2025, MaxAge: 110, Mode: tree.MaskLiving})
	page, data = renderPage(t, masked, Options{DeceasedOnly: true})
	for _, s := range living {
		if strings.Contains(dataRe.FindStringSubmatch(page)[1], s) {
			t.Errorf("mask: data of a living person leaked: %q", s)
		}
	}
	// Peter links his deceased parents and sister and is kept as a
	// placeholder; his wife Sabine and daughter Lena come along as
	// placeholders of his family.
	if len(data.People) != 8 {
		t.Fatalf("mask: %d people in page, want 8", len(data.People))
	}
	nLiving := 0
	for _, p := range data.People {
		if !p.Living {
			continue
		}
		nLiving++
		raw, _ := json.Marshal(p)
		if !regexp.MustCompile(`^\{("fc":\[\d+\],)?("fs":\[\d+\],)?"l":true\}$`).Match(raw) {
			t.Errorf("mask: placeholder carries data: %s", raw)
		}
	}
	if nLiving != 3 {
		t.Errorf("mask: %d placeholders, want 3", nLiving)
	}
}

const branchGED = `0 @I1@ INDI
1 NAME Founder
0 @I2@ INDI
1 NAME Wife
0 @I3@ INDI
1 NAME ChildA
0 @I4@ INDI
1 NAME ChildB
0 @I5@ INDI
1 NAME SpouseA
0 @I6@ INDI
1 NAME GrandA
0 @I7@ INDI
1 NAME SpouseOfGrandA
0 @I8@ INDI
1 NAME GreatA
0 @I9@ INDI
1 NAME Stranger
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 CHIL @I3@
1 CHIL @I4@
0 @F2@ FAM
1 HUSB @I3@
1 WIFE @I5@
1 CHIL @I6@
0 @F3@ FAM
1 HUSB @I6@
1 WIFE @I7@
1 CHIL @I8@
`

func TestRenderBranches(t *testing.T) {
	tr := load(t, branchGED)
	p := func(id string) *tree.Person { return tr.PersonByID(id) }

	_, data := renderPage(t, tr, Options{})
	if data.Branches != nil || data.People[2].Branch != 0 {
		t.Error("no branches expected without configuration")
	}

	_, data = renderPage(t, tr, Options{Branches: []Branch{
		{Root: p("I3"), Color: "#112233"},
		{Root: p("I4")},                              // palette colour
		{Root: p("I6"), Color: "teal"},               // nested in the branch of I3
		{Root: p("I3"), Color: "#ffffff"},            // duplicate, ignored
		{Root: p("I9"), Color: "red;background:url"}, // invalid colour, replaced
		{Root: nil},
		{Root: &tree.Person{Name: "not in tree"}},
	}})
	wantBranches := []struct {
		root  int
		color string
	}{{2, "#112233"}, {3, Palette[1]}, {5, "teal"}, {8, Palette[3]}}
	if len(data.Branches) != len(wantBranches) {
		t.Fatalf("branches = %+v", data.Branches)
	}
	for i, w := range wantBranches {
		if b := data.Branches[i]; b.Root == nil || *b.Root != w.root || b.Color != w.color {
			t.Errorf("branch %d = %+v, want %+v", i+1, b, w)
		}
	}
	type mark struct {
		br int
		bm bool
	}
	want := []mark{
		{0, false}, // Founder
		{0, false}, // Wife
		{1, false}, // ChildA: root of branch 1
		{2, false}, // ChildB: root of branch 2
		{1, true},  // SpouseA: married into branch 1
		{3, false}, // GrandA: nested branch 3 wins over branch 1
		{3, true},  // SpouseOfGrandA
		{3, false}, // GreatA
		{4, false}, // Stranger
	}
	for i, w := range want {
		if got := (mark{data.People[i].Branch, data.People[i].Married}); got != w {
			t.Errorf("%s: got %+v, want %+v", tr.People[i].Name, got, w)
		}
	}
}

func TestValidColor(t *testing.T) {
	for _, c := range []string{"#abc", "#A1B2C3", "teal", "RebeccaPurple"} {
		if !ValidColor(c) {
			t.Errorf("ValidColor(%q) = false", c)
		}
	}
	for _, c := range []string{"", "#ab", "#abcd", "#12345g", "rgb(1,2,3)", "red;x", "a b", `"><script>`, "url(x)"} {
		if ValidColor(c) {
			t.Errorf("ValidColor(%q) = true", c)
		}
	}
}

const livingFounderGED = `0 @I1@ INDI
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
2 PLAC Hiddenville
1 NOTE confidential
1 OCCU Spy
1 FACT Stammhaus Lindenhof
2 TYPE Stammeltern
0 @I3@ INDI
1 NAME Secret /Daughter/
1 SEX F
1 BIRT
2 DATE 2001
0 @F1@ FAM
1 HUSB @I1@
1 CHIL @I2@
0 @F2@ FAM
1 HUSB @I2@
1 CHIL @I3@
`

// placeholderRe matches a placeholder: tree position, living flag and
// group marks only.
var placeholderRe = regexp.MustCompile(`^\{("fc":\[[\d,]+\],)?("fs":\[[\d,]+\],)?"l":true(,"br":\d+)?(,"bm":true)?(,"lf":true)?\}$`)

func TestRenderPlaceholdersCarryNoData(t *testing.T) {
	src := load(t, livingFounderGED)
	for _, mode := range []tree.LivingMode{tree.HideLiving, tree.MaskLiving} {
		filtered, _ := tree.FilterDeceased(src, tree.PrivacyOptions{CurrentYear: 2025, MaxAge: 110, Mode: mode})
		page, data := renderPage(t, filtered, Options{DeceasedOnly: true})
		raw := dataRe.FindStringSubmatch(page)[1]
		for _, s := range []string{"Secret", "1975", "2001", "Hiddenville", "confidential", "Spy", `"I2"`, `"I3"`, `"x":"F"`} {
			if strings.Contains(raw, s) {
				t.Errorf("mode %d: living person's data leaked: %q", mode, s)
			}
		}
		n := 0
		for _, p := range data.People {
			if !p.Living {
				continue
			}
			n++
			if b, _ := json.Marshal(p); !placeholderRe.Match(b) {
				t.Errorf("mode %d: placeholder carries data: %s", mode, b)
			}
		}
		if n == 0 {
			t.Errorf("mode %d: the living founder must stay as a placeholder", mode)
		}
	}
}
