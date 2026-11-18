package render

import (
	"math"
	"strings"
	"testing"

	"github.com/abrauner/gedcom2html/internal/tree"
)

// linesGED models a family with four coloured lines, houses in the
// white and the yellow line, Zum Anker with two sub-houses (2 before 1 in
// the file), a white × green and a Lindenhof × white marriage.
const linesGED = `0 @I1@ INDI
1 NAME Gelb /Vater/
1 SEX M
1 FACT Stammvater Gelbe Linie
2 TYPE Stammeltern
0 @I2@ INDI
1 NAME Weiss /Vater/
1 SEX M
1 FACT Stammvater der Weißen Linie
2 TYPE Stammeltern
0 @I3@ INDI
1 NAME Rot /Vater/
1 SEX M
1 FACT Stammvater der Roten Linie
2 TYPE Stammeltern
0 @I4@ INDI
1 NAME Gruen /Mutter/
1 SEX F
1 FACT Stammmutter der Grünen Linie
2 TYPE Stammeltern
0 @I10@ INDI
1 NAME Lindenhof /Gruender/
1 SEX M
1 FACT Stammhaus Lindenhof
2 TYPE Stammeltern
0 @I11@ INDI
1 NAME Post /Gruender/
1 SEX M
1 FACT Stammhaus Zum Anker
2 TYPE Stammeltern
0 @I12@ INDI
1 NAME Post /Zwei/
1 SEX M
1 FACT Zum Anker 2
2 TYPE Stammeltern
0 @I13@ INDI
1 NAME Post /Eins/
1 SEX M
1 FACT Zum Anker 1
2 TYPE Stammeltern
0 @I21@ INDI
1 NAME Weiss /Sohn/
1 SEX M
0 @I22@ INDI
1 NAME Gruen /Tochter/
1 SEX F
0 @I23@ INDI
1 NAME Weiss Gruen /Kind/
0 @I24@ INDI
1 NAME Lindenhof /Sohn/
1 SEX M
0 @I25@ INDI
1 NAME Weiss /Enkelin/
1 SEX F
0 @I26@ INDI
1 NAME Lindenhof Weiss /Kind/
0 @I27@ INDI
1 NAME Ein /Geheirateter/
0 @I30@ INDI
1 NAME Gelb /A/
1 FACT Stammhaus A
2 TYPE Stammeltern
0 @I31@ INDI
1 NAME Gelb /B/
1 FACT Stammhaus B
2 TYPE Stammeltern
0 @I32@ INDI
1 NAME Gelb /C/
1 FACT Stammhaus C
2 TYPE Stammeltern
0 @F1@ FAM
1 HUSB @I2@
1 CHIL @I10@
1 CHIL @I11@
1 CHIL @I21@
0 @F2@ FAM
1 HUSB @I11@
1 CHIL @I12@
1 CHIL @I13@
0 @F3@ FAM
1 WIFE @I4@
1 CHIL @I22@
0 @F4@ FAM
1 HUSB @I21@
1 WIFE @I22@
1 CHIL @I23@
1 CHIL @I25@
0 @F5@ FAM
1 HUSB @I10@
1 CHIL @I24@
0 @F6@ FAM
1 HUSB @I24@
1 WIFE @I25@
1 CHIL @I26@
0 @F7@ FAM
1 HUSB @I27@
1 WIFE @I23@
0 @F8@ FAM
1 HUSB @I1@
1 CHIL @I30@
1 CHIL @I31@
1 CHIL @I32@
`

func groupNames(gs []Branch) []string {
	var out []string
	for _, g := range gs {
		s := g.Name
		if g.Parent > 0 {
			s = gs[g.Parent-1].Name + " > " + s
		}
		out = append(out, s)
	}
	return out
}

func TestGroupsHierarchy(t *testing.T) {
	tr := load(t, linesGED)
	gs := Groups(tr, nil)
	want := []string{
		"Gelbe Linie", "Gelbe Linie > Stammhaus A", "Gelbe Linie > Stammhaus B", "Gelbe Linie > Stammhaus C",
		"Weiße Linie", "Weiße Linie > Stammhaus Lindenhof", "Weiße Linie > Stammhaus Zum Anker",
		"Stammhaus Zum Anker > Zum Anker 2", "Stammhaus Zum Anker > Zum Anker 1",
		"Rote Linie", "Grüne Linie",
	}
	if got := groupNames(gs); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("groups\n got %q\nwant %q", got, want)
	}
}

func TestGroupsMembership(t *testing.T) {
	tr := load(t, linesGED)
	tr.PersonByID("I25").Masked = true // placeholders keep br, never br2
	_, data := renderPage(t, tr, Options{Branches: Groups(tr, nil)})
	name := func(n int) string {
		if n == 0 {
			return ""
		}
		return data.Branches[n-1].Name
	}
	type marks struct {
		br, br2 string
		bm      bool
	}
	for id, want := range map[string]marks{
		"I2":  {"Weiße Linie", "", false},
		"I21": {"Weiße Linie", "", false},
		"I22": {"Grüne Linie", "", false},
		"I23": {"Weiße Linie", "Grüne Linie", false}, // white × green: father wins
		"I24": {"Stammhaus Lindenhof", "", false},
		"I25": {"Weiße Linie", "", false}, // masked: no br2
		// The mother's line encloses Lindenhof and is skipped; her own second
		// group (green, through her mother) is passed on.
		"I26": {"Stammhaus Lindenhof", "Grüne Linie", false},
		"I27": {"Weiße Linie", "", true}, // married in
		"I12": {"Zum Anker 2", "", false},
	} {
		p := data.People[indexOf(tr, id)]
		if got := (marks{name(p.Branch), name(p.Second), p.Married}); got != want {
			t.Errorf("%s: got %+v, want %+v", id, got, want)
		}
	}
}

func indexOf(tr *tree.Tree, id string) int {
	for i, p := range tr.People {
		if p.ID == id {
			return i
		}
	}
	return -1
}

func TestColorWords(t *testing.T) {
	for text, want := range map[string]string{
		"Stammvater der Weißen Linie":  "white",
		"Gelbe Linie":                  "yellow",
		"Stammvater der Roten Linie":   "red",
		"Stammmutter der Grünen Linie": "green",
		"Gruene Linie":                 "green",
		"Founders of the Red Line":     "red",
		"The White Line":               "white",
		"blue line, later green":       "blue",
		"Stammhaus Rothenbach":         "",
		"Stammhaus Lindenhof":          "",
	} {
		if got := colorWord(text); got != want {
			t.Errorf("colorWord(%q) = %q, want %q", text, got, want)
		}
	}

	tr := load(t, `0 @I1@ INDI
1 FACT Stammhaus Lindenhof
2 TYPE Stammeltern
0 @I2@ INDI
1 FACT Rote Linie
2 TYPE Stammeltern
0 @I3@ INDI
1 FACT Stammhaus Mühlenkamp
2 TYPE Stammeltern
`)
	gs := Groups(tr, nil)
	// Red is taken by the colour word, so the palette skips it.
	if gs[0].Color != Palette[1] || gs[1].Color != baseColors["red"] || gs[2].Color != Palette[2] {
		t.Errorf("colours = %s %s %s", gs[0].Color, gs[1].Color, gs[2].Color)
	}
}

func TestBaseColorsLegible(t *testing.T) {
	for name, c := range baseColors {
		_, s, l, ok := parseColor(c)
		if !ok || l < 0.25 || l > 0.86 {
			t.Errorf("%s %s: lightness %.2f not legible on both themes", name, c, l)
		}
		if name == "white" && (s > 0.15 || l < 0.75) {
			t.Errorf("white must be a light low-saturation grey, got s %.2f l %.2f", s, l)
		}
	}
}

func hueDist(a, b float64) float64 {
	d := math.Abs(a - b)
	return math.Min(d, 360-d)
}

func TestShades(t *testing.T) {
	tr := load(t, linesGED)
	gs := Groups(tr, nil)
	byName := map[string]Branch{}
	for _, g := range gs {
		byName[g.Name] = g
		if g.Color[0] != '#' || len(g.Color) != 7 {
			t.Errorf("%s: colour %q is not #rrggbb", g.Name, g.Color)
		}
	}
	check := func(parent string, kids []string, r float64) {
		ph, ps, pl, _ := parseColor(byName[parent].Color)
		seen := map[string]bool{}
		for _, k := range kids {
			c := byName[k].Color
			h, s, l, _ := parseColor(c)
			if hueDist(h, ph) > r+0.6 || math.Abs(l-pl) > 0.01 || math.Abs(s-ps) > 0.02 {
				t.Errorf("%s %s not a shade of %s %s within ±%.0f°", k, c, parent, byName[parent].Color, r)
			}
			if seen[c] || c == byName[parent].Color && len(kids) > 1 {
				t.Errorf("%s: colour %s not distinct", k, c)
			}
			seen[c] = true
		}
	}
	check("Gelbe Linie", []string{"Stammhaus A", "Stammhaus B", "Stammhaus C"}, 18)
	check("Stammhaus Zum Anker", []string{"Zum Anker 1", "Zum Anker 2"}, 10)

	// Houses of the white line spread over the whole circle at s 0.3.
	_, _, wl, _ := parseColor(byName["Weiße Linie"].Color)
	h1, s1, l1, _ := parseColor(byName["Stammhaus Lindenhof"].Color)
	h2, s2, l2, _ := parseColor(byName["Stammhaus Zum Anker"].Color)
	if hueDist(h1, h2) < 170 || math.Abs(s1-0.3) > 0.03 || math.Abs(s2-0.3) > 0.03 || math.Abs(l1-wl) > 0.01 || math.Abs(l2-wl) > 0.01 {
		t.Errorf("white-line houses: %s, %s", byName["Stammhaus Lindenhof"].Color, byName["Stammhaus Zum Anker"].Color)
	}
}

func TestGroupsFlags(t *testing.T) {
	tr := load(t, linesGED)
	p := tr.PersonByID
	gs := Groups(tr, []Branch{
		{Root: p("I1"), Color: "#336699"}, // founder: overrides the colour word
		{Root: p("I1"), Color: "teal"},    // later flag on the same founder: ignored
		{Root: p("I2")},                   // founder without colour: no-op
		{Root: p("I24")},                  // non-founder inside Lindenhof
		{Root: p("I22"), Color: "orange"}, // non-founder with own colour
	})
	byName := map[string]Branch{}
	for _, g := range gs {
		byName[g.Name] = g
	}
	if c := byName["Gelbe Linie"].Color; c != "#336699" {
		t.Errorf("flag colour must win over the colour word, got %s", c)
	}
	ph, _, _, _ := parseColor("#336699")
	if h, _, _, _ := parseColor(byName["Stammhaus A"].Color); hueDist(h, ph) > 18.6 {
		t.Errorf("houses must shade from the flag colour, got %s", byName["Stammhaus A"].Color)
	}
	if byName["Weiße Linie"].Color != baseColors["white"] || len(gs) != 13 {
		t.Errorf("-branch on a founder without colour must change nothing: %v", groupNames(gs))
	}
	if g := byName["Lindenhof Sohn"]; g.Parent == 0 || gs[g.Parent-1].Name != "Stammhaus Lindenhof" || g.Color[0] != '#' {
		t.Errorf("flag group must join the hierarchy: %+v", g)
	}
	if g := byName["Gruen Tochter"]; g.Color != "orange" || gs[g.Parent-1].Name != "Grüne Linie" {
		t.Errorf("flag group colour: %+v", g)
	}
	// A house shaded from a colour name.
	gs = Groups(tr, []Branch{{Root: p("I1"), Color: "teal"}})
	if c := gs[1].Color; c[0] != '#' || c == "teal" {
		t.Errorf("houses must shade from a CSS colour name, got %s", c)
	}
}

func TestLabel(t *testing.T) {
	for text, want := range map[string]string{
		"Stammvater der Weißen Linie":  "Weiße Linie",
		"Stammmutter der Grünen Linie": "Grüne Linie",
		"Stammvater Gelbe Linie":       "Gelbe Linie",
		"Stammeltern des Roten Hauses": "Rote Hauses",
		"Founders of the Red Line":     "Red Line",
		"Progenitor   Blue Line":       "Blue Line",
		"Stammhaus Lindenhof":          "Stammhaus Lindenhof",
		"Zum Anker 1":                  "Zum Anker 1",
		"Stammvater":                   "Stammvater",
	} {
		if got := Label(text); got != want {
			t.Errorf("Label(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestGroupsPayload(t *testing.T) {
	src := load(t, livingFounderGED+`0 @I4@ INDI
1 NAME Lost /Founder/
1 BIRT
2 DATE 1990
1 FACT Stammhaus Mühlenkamp
2 TYPE Stammeltern
0 @F3@ FAM
1 WIFE @I3@
1 CHIL @I4@
`)
	filtered, _ := tree.FilterDeceased(src, tree.PrivacyOptions{CurrentYear: 2025, MaxAge: 110, Mode: tree.HideLiving})
	page, data := renderPage(t, filtered, Options{DeceasedOnly: true, Branches: Groups(filtered, nil)})
	if len(data.Branches) != 3 {
		t.Fatalf("branches = %+v", data.Branches)
	}
	w, b, r := data.Branches[0], data.Branches[1], data.Branches[2]
	if w.Name != "Weiße Linie" || w.Parent != 0 || w.Root == nil || *w.Root != 0 {
		t.Errorf("line = %+v", w)
	}
	if b.Name != "Stammhaus Lindenhof" || b.Parent != 1 || b.Root == nil || !data.People[*b.Root].Founder || !data.People[*b.Root].Living {
		t.Errorf("living-founder house = %+v", b)
	}
	// Mühlenkamp's founder is connected to nobody published: legend entry only.
	if r.Name != "Stammhaus Mühlenkamp" || r.Root != nil || r.Parent != 2 {
		t.Errorf("lost house = %+v", r)
	}
	raw := dataRe.FindStringSubmatch(page)[1]
	if !strings.Contains(raw, `"name":"Stammhaus Mühlenkamp","parent":2`) || strings.Contains(raw, "Lost") || strings.Contains(raw, "1990") {
		t.Errorf("payload: %s", raw)
	}
	for _, p := range data.People {
		if p.Founder && !p.Living {
			t.Errorf("lf on a published person: %+v", p)
		}
	}
}

func TestSubHousesStayInline(t *testing.T) {
	tr := load(t, `0 @I1@ INDI
1 FACT Gelbe Linie
2 TYPE Stammeltern
0 @I2@ INDI
1 FACT Stammhaus Zum Anker
2 TYPE Stammeltern
0 @I3@ INDI
1 FACT Stammhaus Birkenweg
2 TYPE Stammeltern
0 @I4@ INDI
1 FACT Zum Anker 1
2 TYPE Stammeltern
0 @I5@ INDI
1 FACT Zum Anker 2
2 TYPE Stammeltern
0 @I6@ INDI
1 FACT Zum Anker 3
2 TYPE Stammeltern
0 @F1@ FAM
1 HUSB @I1@
1 CHIL @I2@
1 CHIL @I3@
0 @F2@ FAM
1 HUSB @I2@
1 CHIL @I4@
1 CHIL @I5@
1 CHIL @I6@
`)
	gs := Groups(tr, nil)
	hue := func(c string) float64 { h, _, _, _ := parseColor(c); return h }
	byName := map[string]string{}
	for _, g := range gs {
		byName[g.Name] = g.Color
	}
	line, house := hue(byName["Gelbe Linie"]), hue(byName["Stammhaus Zum Anker"])
	if d := hueDist(house, line); d < 17 {
		t.Fatalf("test needs Zum Anker at the edge of the band, it is %.1f° from the line", d)
	}
	hs := []float64{house}
	for _, n := range []string{"Zum Anker 1", "Zum Anker 2", "Zum Anker 3"} {
		h := hue(byName[n])
		if hueDist(h, line) > 18.6 || hueDist(h, house) > 10.6 {
			t.Errorf("%s %s: %.1f° from the line, %.1f° from the house", n, byName[n], hueDist(h, line), hueDist(h, house))
		}
		for _, o := range hs {
			if hueDist(h, o) < 2.5 {
				t.Errorf("%s %s: too close to a sibling or the house (%.1f°)", n, byName[n], hueDist(h, o))
			}
		}
		hs = append(hs, h)
	}
}

func TestLabelEdgeCases(t *testing.T) {
	for text, want := range map[string]string{
		"Stammvater der Weißen":         "Weißen", // nothing after the adjective: unchanged
		"Stammvater der weißen Linie":   "weißen Linie",
		"  Stammhaus   Lindenhof  ":     "Stammhaus Lindenhof",
		"Founder of the  Green  Line":   "Green Line",
		"Stammmutter des  Roten Hauses": "Rote Hauses",
	} {
		if got := Label(text); got != want {
			t.Errorf("Label(%q) = %q, want %q", text, got, want)
		}
	}
	if startsUpper("") {
		t.Error(`startsUpper("") must be false`)
	}
}
