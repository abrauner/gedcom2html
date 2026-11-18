package tree

import (
	"reflect"
	"strings"
	"testing"

	"github.com/abrauner/gedcom2html/internal/gedcom"
)

func build(t *testing.T, data string) *Tree {
	t.Helper()
	doc, err := gedcom.ParseBytes([]byte(data))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return Build(doc)
}

func sampleTree(t *testing.T) *Tree {
	t.Helper()
	doc, err := gedcom.ParseFile("../../testdata/sample.ged")
	if err != nil {
		t.Fatal(err)
	}
	return Build(doc)
}

func names(people []*Person) []string {
	var out []string
	for _, p := range people {
		out = append(out, p.Name)
	}
	return out
}

func TestBuildSample(t *testing.T) {
	tr := sampleTree(t)
	if len(tr.People) != 8 || len(tr.Families) != 3 {
		t.Fatalf("got %d people, %d families", len(tr.People), len(tr.Families))
	}
	j := tr.PersonByID("@I1@")
	if j == nil || j.Name != "Johann Heinrich Müller" || j.Given != "Johann Heinrich" || j.Surname != "Müller" || j.Sex != "M" {
		t.Fatalf("I1 = %+v", j)
	}
	if j.Birth != (Event{"12 MAR 1850", "Münster, Westfalen"}) || j.Death != (Event{"3 NOV 1921", "Köln"}) || j.Burial.Date != "6 NOV 1921" {
		t.Errorf("events wrong: %+v", j)
	}
	if !j.HasDeath || j.Occupation != "Schmied" {
		t.Errorf("death/occupation wrong: %+v", j)
	}
	if want := "Blacksmith in the old town.\nSecond line of the note, continued."; j.Notes != want {
		t.Errorf("notes = %q", j.Notes)
	}
	anna := tr.PersonByID("I2")
	if !anna.HasDeath || !anna.Death.IsZero() {
		t.Errorf("DEAT Y must count as death without details: %+v", anna)
	}
	if anna.Notes != "Shared note about Anna." {
		t.Errorf("shared note not resolved: %q", anna.Notes)
	}
	karl := tr.PersonByID("I3")
	if karl.Name != "Karl Müller Jr." {
		t.Errorf("suffix handling: %q", karl.Name)
	}
	if len(karl.FamC) != 1 || karl.FamC[0].Husband != j || karl.FamC[0].Wife != anna {
		t.Errorf("parents of Karl wrong")
	}
	if len(karl.FamS) != 1 || !reflect.DeepEqual(names(karl.FamS[0].Children), []string{"Frieda Müller", "Peter Müller"}) {
		t.Errorf("children of Karl wrong: %v", names(karl.FamS[0].Children))
	}
	f1 := j.FamS[0]
	if !f1.Married || f1.Marriage != (Event{"20 MAY 1878", "Münster"}) || f1.Divorced {
		t.Errorf("marriage wrong: %+v", f1)
	}
	if tr.PersonByID("nope") != nil || tr.PersonByID("") != nil {
		t.Error("PersonByID should return nil for unknown ids")
	}
}

func TestBuildNames(t *testing.T) {
	tr := build(t, `0 @I1@ INDI
1 NAME   Hans   Peter  /von  Berg/
0 @I2@ INDI
1 NAME /Solo/
0 @I3@ INDI
1 NAME Given Only
0 @I4@ INDI
1 NAME
2 GIVN Greta
2 SURN Holm
2 NSFX III
0 @I5@ INDI
1 SEX X
0 @I6@ INDI
1 NAME Unclosed /Slash
1 NAME Second /Name/
1 SEX f
`)
	want := [][3]string{
		{"Hans Peter von Berg", "Hans Peter", "von Berg"},
		{"Solo", "", "Solo"},
		{"Given Only", "Given Only", ""},
		{"Greta Holm III", "Greta", "Holm"},
		{"", "", ""},
		{"Unclosed Slash", "Unclosed", "Slash"},
	}
	for i, w := range want {
		p := tr.People[i]
		if got := [3]string{p.Name, p.Given, p.Surname}; got != w {
			t.Errorf("person %d: got %q, want %q", i+1, got, w)
		}
	}
	if tr.People[4].Sex != "" || tr.People[5].Sex != "F" {
		t.Errorf("sex normalisation wrong")
	}
}

func TestBuildEvents(t *testing.T) {
	tr := build(t, `0 @I1@ INDI
1 BIRT
1 BIRT
2 DATE 1801
1 BAPM
2 DATE 1802
1 CREM
2 PLAC Hamburg
0 @I2@ INDI
1 CHR
2 DATE 1700
1 BURI
0 @I3@ INDI
1 NAME Alive /Person/
`)
	a, b, c := tr.People[0], tr.People[1], tr.People[2]
	if a.Birth.Date != "1801" || a.Christening.Date != "1802" || a.Burial.Place != "Hamburg" || !a.HasDeath {
		t.Errorf("a = %+v", a)
	}
	if b.Christening.Date != "1700" || !b.HasDeath {
		t.Errorf("b = %+v", b)
	}
	if c.HasDeath {
		t.Error("c has no death record")
	}
}

func TestBuildRepairsLinks(t *testing.T) {
	tr := build(t, `0 @I1@ INDI
1 NAME Dad
1 SEX M
0 @I2@ INDI
1 NAME Mum
1 SEX F
1 FAMS @F1@
1 FAMS @F404@
0 @I3@ INDI
1 NAME Kid
1 FAMC @F1@
0 @I4@ INDI
1 NAME Other
1 FAMC @F2@
0 @I5@ INDI
1 NAME Third
1 FAMS @F3@
0 @F1@ FAM
1 HUSB @I1@
1 CHIL @I3@
1 CHIL @I3@
1 CHIL @I404@
0 @F2@ FAM
1 HUSB @I1@
1 WIFE @I1@
0 @F3@ FAM
1 HUSB @I1@
1 WIFE @I2@
0 @F1@ FAM
1 HUSB @I5@
`)
	if len(tr.Families) != 3 {
		t.Fatalf("duplicate family record must be ignored, got %d families", len(tr.Families))
	}
	dad, mum, kid, other, third := tr.People[0], tr.People[1], tr.People[2], tr.People[3], tr.People[4]
	f1, f2, f3 := tr.Families[0], tr.Families[1], tr.Families[2]
	if f1.Husband != dad || f1.Wife != mum {
		t.Errorf("F1 partners wrong: FAMS of Mum should fill the wife slot")
	}
	if !reflect.DeepEqual(f1.Children, []*Person{kid}) {
		t.Errorf("F1 children = %v", names(f1.Children))
	}
	if !reflect.DeepEqual(dad.FamS, []*Family{f1, f2, f3}) {
		t.Errorf("Dad should be linked back to all his families, got %d", len(dad.FamS))
	}
	if f2.Wife != nil {
		t.Error("one person must not fill both partner slots")
	}
	if !reflect.DeepEqual(f2.Children, []*Person{other}) || !reflect.DeepEqual(other.FamC, []*Family{f2}) {
		t.Error("FAMC without matching CHIL must add the child")
	}
	if len(third.FamS) != 0 {
		t.Error("FAMS into a full family must be dropped")
	}
	if len(mum.FamS) != 2 || len(kid.FamC) != 1 {
		t.Errorf("link counts wrong: mum %d, kid %d", len(mum.FamS), len(kid.FamC))
	}
}

func TestDates(t *testing.T) {
	display := map[string]int{
		"12 JAN 1900": 1900, "ABT 1850": 1850, "BET 1800 AND 1810": 1800, "JAN 950": 950,
		"1699/00": 1699, "@#DJULIAN@ 3 MAR 1701": 1701, "": 0, "unknown": 0, "5 MAY": 0, "44 B.C.": 0, "144 B.C.": -144,
	}
	for in, want := range display {
		if got := DisplayYear(in); got != want {
			t.Errorf("DisplayYear(%q) = %d, want %d", in, got, want)
		}
	}
	type bound struct {
		y  int
		ok bool
	}
	upper := map[string]bound{
		"12 JAN 1900": {1900, true}, "BET 1800 AND 1810": {1810, true}, "BEF 1900": {1900, true},
		"ABT 1900": {1900, true}, "FROM 1900 TO 1910": {1910, true}, "TO 1910": {1910, true},
		"AFT 1900": {0, false}, "aft. 1900": {0, false}, "FROM 1900": {0, false}, "": {0, false}, "soon": {0, false},
	}
	for in, want := range upper {
		y, ok := UpperBoundYear(in)
		if (bound{y, ok}) != want {
			t.Errorf("UpperBoundYear(%q) = %d, %v, want %+v", in, y, ok, want)
		}
	}
}

func deceasedNames(tr *Tree, year, maxAge int) map[string]bool {
	out := make(map[string]bool)
	for p, d := range Deceased(tr, year, maxAge) {
		out[p.Name] = d
	}
	return out
}

func TestDeceasedRules(t *testing.T) {
	tr := build(t, `0 @I1@ INDI
1 NAME death record
1 DEAT Y
0 @I2@ INDI
1 NAME buried only
1 BURI
2 PLAC Somewhere
0 @I3@ INDI
1 NAME born long ago
1 BIRT
2 DATE 1 JAN 1900
0 @I4@ INDI
1 NAME born recently
1 BIRT
2 DATE 1 JAN 1960
0 @I5@ INDI
1 NAME no information
0 @I6@ INDI
1 NAME born after
1 BIRT
2 DATE AFT 1800
0 @I7@ INDI
1 NAME changed recently but old
1 BIRT
2 DATE 1850
1 CHAN
2 DATE 1 JAN 2020
0 @I8@ INDI
1 NAME only change date
1 CHAN
2 DATE 1 JAN 1890
0 @I9@ INDI
1 NAME old baptism
1 CHR
2 DATE 1880
0 @I10@ INDI
1 NAME old residence
1 RESI
2 DATE 1905
0 @I11@ INDI
1 NAME exactly at limit
1 BIRT
2 DATE 1915
0 @I12@ INDI
1 NAME just under limit
1 BIRT
2 DATE 1916
0 @I13@ INDI
1 NAME range crosses limit
1 BIRT
2 DATE BET 1910 AND 1920
`)
	got := deceasedNames(tr, 2025, 110)
	want := map[string]bool{
		"death record": true, "buried only": true, "born long ago": true,
		"born recently": false, "no information": false, "born after": false,
		"changed recently but old": true, "only change date": false,
		"old baptism": true, "old residence": true,
		"exactly at limit": true, "just under limit": false, "range crosses limit": false,
	}
	if !reflect.DeepEqual(got, want) {
		for k, v := range want {
			if got[k] != v {
				t.Errorf("%s: deceased = %v, want %v", k, got[k], v)
			}
		}
	}
	// A shorter limit and the default limit.
	if !deceasedNames(tr, 2025, 60)["born recently"] {
		t.Error("max age 60 should treat a 1960 birth as deceased in 2025")
	}
	if got := deceasedNames(tr, 2025, 0); got["just under limit"] || !got["exactly at limit"] {
		t.Error("max age 0 should fall back to the default of 110")
	}
}

func TestDeceasedInferredFromRelatives(t *testing.T) {
	tr := build(t, `0 @I1@ INDI
1 NAME great grandfather
0 @I2@ INDI
1 NAME grandmother
0 @I3@ INDI
1 NAME grandfather in law
0 @I4@ INDI
1 NAME dated child
1 BIRT
2 DATE 1925
0 @I5@ INDI
1 NAME undated sibling
0 @I6@ INDI
1 NAME married long ago
0 @I7@ INDI
1 NAME spouse married long ago
0 @I8@ INDI
1 NAME parent of recent child
0 @I9@ INDI
1 NAME recent child
1 BIRT
2 DATE 1990
0 @F1@ FAM
1 HUSB @I1@
1 CHIL @I2@
0 @F2@ FAM
1 WIFE @I2@
1 HUSB @I3@
1 CHIL @I4@
1 CHIL @I5@
0 @F3@ FAM
1 HUSB @I6@
1 WIFE @I7@
1 MARR
2 DATE 1920
0 @F4@ FAM
1 HUSB @I8@
1 CHIL @I9@
`)
	got := deceasedNames(tr, 2025, 110)
	want := map[string]bool{
		// child born 1925 -> parents born by 1913 -> grandparent born by 1901
		"great grandfather": true, "grandmother": true, "grandfather in law": true,
		"dated child": false, "undated sibling": false,
		"married long ago": true, "spouse married long ago": true,
		"parent of recent child": false, "recent child": false,
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: deceased = %v, want %v", k, got[k], v)
		}
	}
}

func TestDeceasedTerminatesOnCycles(t *testing.T) {
	// Corrupt data: two people are each other's parent.
	tr := build(t, `0 @I1@ INDI
1 NAME a
1 BIRT
2 DATE 1990
0 @I2@ INDI
1 NAME b
0 @F1@ FAM
1 HUSB @I1@
1 CHIL @I2@
0 @F2@ FAM
1 HUSB @I2@
1 CHIL @I1@
`)
	if got := Deceased(tr, 2025, 110); len(got) != 2 {
		t.Fatalf("got %d results", len(got))
	}
}

func TestFilterHide(t *testing.T) {
	src := sampleTree(t)
	out, stats := FilterDeceased(src, PrivacyOptions{CurrentYear: 2025, MaxAge: 110, Mode: HideLiving})

	// Emma has no dates but a child born 1915, Karl was born 1880.
	want := []string{"Johann Heinrich Müller", "Anna Maria Schmidt", "Karl Müller Jr.", "Emma Becker", "Frieda Müller"}
	if got := names(out.People); !reflect.DeepEqual(got, want) {
		t.Fatalf("kept %v, want %v", got, want)
	}
	if stats != (PrivacyStats{Total: 8, Deceased: 5, Removed: 3}) {
		t.Errorf("stats = %+v", stats)
	}
	if len(out.Families) != 2 {
		t.Fatalf("got %d families, want 2 (the all-living family must go)", len(out.Families))
	}
	karl := out.PersonByID("I3")
	if len(karl.FamS) != 1 || !reflect.DeepEqual(names(karl.FamS[0].Children), []string{"Frieda Müller"}) {
		t.Errorf("living child must be removed from the family: %v", names(karl.FamS[0].Children))
	}
	if karl.FamC[0].Marriage.Date != "20 MAY 1878" {
		t.Error("marriage of two deceased people must be kept")
	}
	for _, p := range out.People {
		for _, f := range append(append([]*Family{}, p.FamC...), p.FamS...) {
			if !contains(out.Families, f) {
				t.Errorf("%s links to a family outside the filtered tree", p.Name)
			}
		}
		if p.Masked {
			t.Errorf("hide mode must not produce placeholders")
		}
	}
	for _, f := range out.Families {
		for _, p := range append([]*Person{f.Husband, f.Wife}, f.Children...) {
			if p != nil && !contains(out.People, p) {
				t.Errorf("family %s links to a person outside the filtered tree", f.ID)
			}
		}
	}
	// The source tree is untouched.
	if len(src.People) != 8 || len(src.Families) != 3 || len(src.PersonByID("I3").FamS[0].Children) != 2 {
		t.Error("FilterDeceased must not modify its input")
	}
}

func TestFilterMask(t *testing.T) {
	src := build(t, `0 @I1@ INDI
1 NAME Old /Father/
1 DEAT Y
0 @I2@ INDI
1 NAME Living /Widow/
1 BIRT
2 DATE 1950
1 NOTE secret
0 @I3@ INDI
1 NAME Living /Son/
1 BIRT
2 DATE 1975
0 @I4@ INDI
1 NAME Dead /Daughter/
1 BIRT
2 DATE 1977
1 DEAT
2 DATE 1979
0 @I5@ INDI
1 NAME Living /Daughterinlaw/
0 @I6@ INDI
1 NAME Living /Grandchild/
0 @I7@ INDI
1 NAME Living /Stranger/
0 @I8@ INDI
1 NAME Living /Greatgrandchild/
0 @I9@ INDI
1 NAME Living /Grandchildinlaw/
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 MARR
2 DATE 1974
2 PLAC Secretville
1 DIV
2 DATE 1990
1 CHIL @I3@
1 CHIL @I4@
0 @F2@ FAM
1 HUSB @I3@
1 WIFE @I5@
1 CHIL @I6@
0 @F3@ FAM
1 HUSB @I6@
1 WIFE @I9@
1 CHIL @I8@
`)
	out, stats := FilterDeceased(src, PrivacyOptions{CurrentYear: 2025, MaxAge: 110, Mode: MaskLiving})
	// The living son is a placeholder in his parents' family, so his own
	// family shows up with placeholders too (F2); one level further (F3)
	// and unconnected people are left out.
	if stats != (PrivacyStats{Total: 9, Deceased: 2, Masked: 4, Removed: 3}) {
		t.Errorf("stats = %+v", stats)
	}
	if len(out.People) != 6 || len(out.Families) != 2 {
		t.Fatalf("got %d people and %d families; want the placeholder son's family and nothing beyond", len(out.People), len(out.Families))
	}
	if f2 := out.Families[1]; f2.ID != "F2" || f2.Husband == nil || !f2.Husband.Masked || f2.Wife == nil || !f2.Wife.Masked ||
		len(f2.Children) != 1 || !f2.Children[0].Masked || len(f2.Husband.FamC) != 1 || len(f2.Children[0].FamS) != 0 {
		t.Errorf("placeholder family wrong: %+v", f2)
	}
	for _, p := range out.People {
		if !p.Masked {
			continue
		}
		blank := Person{Masked: true, FamC: p.FamC, FamS: p.FamS}
		if !reflect.DeepEqual(*p, blank) {
			t.Errorf("masked person leaks data: %+v", *p)
		}
	}
	f := out.Families[0]
	if f.Husband == nil || f.Husband.Name != "Old Father" || f.Wife == nil || !f.Wife.Masked || len(f.Children) != 2 {
		t.Errorf("family structure wrong: %+v", f)
	}
	if !f.Marriage.IsZero() || f.Married || !f.Divorce.IsZero() || f.Divorced {
		t.Errorf("marriage details involving a living partner must be removed: %+v", f)
	}

	// The reach sets how many families away from a deceased person living
	// people are still shown: 1 is the family of the deceased only, all
	// is everybody connected. The stranger is never shown.
	for _, c := range []struct {
		reach, people, families, removed int
	}{{1, 4, 1, 5}, {2, 6, 2, 3}, {3, 8, 3, 1}, {MaskReachAll, 8, 3, 1}} {
		o, st := FilterDeceased(src, PrivacyOptions{CurrentYear: 2025, MaxAge: 110, Mode: MaskLiving, MaskReach: c.reach})
		if len(o.People) != c.people || len(o.Families) != c.families || st.Removed != c.removed {
			t.Errorf("reach %d: %d people, %d families, %d removed; want %d, %d, %d",
				c.reach, len(o.People), len(o.Families), st.Removed, c.people, c.families, c.removed)
		}
	}

	// Hide mode on the same data keeps only the two deceased.
	hidden, _ := FilterDeceased(src, PrivacyOptions{CurrentYear: 2025, MaxAge: 110, Mode: HideLiving})
	if got := names(hidden.People); !reflect.DeepEqual(got, []string{"Old Father", "Dead Daughter"}) {
		t.Errorf("hide kept %v", got)
	}
	if len(hidden.Families) != 1 || !hidden.Families[0].Marriage.IsZero() {
		t.Errorf("hide: family or marriage details wrong: %+v", hidden.Families)
	}
	for _, p := range hidden.People {
		if strings.Contains(p.Name, "Living") {
			t.Errorf("living person kept: %s", p.Name)
		}
	}
}

func TestBuildFounderFacts(t *testing.T) {
	tr := build(t, `0 @I1@ INDI
1 FACT Stammhaus Lindenhof
2 TYPE Stammeltern
1 FACT Stammhaus Mühlenkamp
2 TYPE Stammeltern
0 @I2@ INDI
1 EVEN  Founders of the Red Line 
2 TYPE  progenitors 
0 @I3@ INDI
1 FACT Not a founder
0 @I4@ INDI
1 FACT Not a founder either
2 TYPE Beruf
1 EVEN Stammhaus Eichengrund
2 TYPE STAMMELTERN
0 @I5@ INDI
1 OCCU Founder
2 TYPE Stammeltern
`)
	for id, want := range map[string]string{
		"I1": "Stammhaus Lindenhof", // the first founder fact counts
		"I2": "Founders of the Red Line",
		"I3": "",
		"I4": "Stammhaus Eichengrund",
		"I5": "", // only FACT and EVEN
	} {
		if got := tr.PersonByID(id).Line; got != want {
			t.Errorf("%s: Line = %q, want %q", id, got, want)
		}
	}
}

const livingFounders = `0 @I1@ INDI
1 NAME Old /Father/
1 SEX M
1 DEAT Y
1 FACT Stammvater der Weißen Linie
2 TYPE Stammeltern
0 @I2@ INDI
1 NAME Living /Mother/
1 BIRT
2 DATE 1950
0 @I3@ INDI
1 NAME Living /Founder/
1 SEX M
1 BIRT
2 DATE 1975
1 NOTE secret
1 FACT Stammhaus Lindenhof
2 TYPE Stammeltern
0 @I4@ INDI
1 NAME Living /Sibling/
0 @I5@ INDI
1 NAME Living /Wife/
0 @I6@ INDI
1 NAME Living /Grandson/
1 SEX M
1 FACT Stammhaus Mühlenkamp
2 TYPE Stammeltern
0 @I7@ INDI
1 NAME Dead /Daughter/
1 DEAT Y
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
1 HUSB @I3@
1 CHIL @I7@
`

func TestFilterHideKeepsLivingFounders(t *testing.T) {
	src := build(t, livingFounders)
	out, stats := FilterDeceased(src, PrivacyOptions{CurrentYear: 2025, MaxAge: 110, Mode: HideLiving})

	// The living founder stays as a placeholder in the parents' family and
	// in the own family with a deceased child (F3); the all-living family
	// F2 and every other living person go.
	if stats != (PrivacyStats{Total: 7, Deceased: 2, Masked: 1, Removed: 4}) {
		t.Errorf("stats = %+v", stats)
	}
	if got := names(out.People); !reflect.DeepEqual(got, []string{"Old Father", "", "Dead Daughter"}) {
		t.Fatalf("kept %q", got)
	}
	ph := out.People[1]
	if want := (Person{Masked: true, Line: "Stammhaus Lindenhof", FamC: ph.FamC, FamS: ph.FamS}); !reflect.DeepEqual(*ph, want) {
		t.Errorf("placeholder carries more than the founder fact: %+v", *ph)
	}
	if len(ph.FamC) != 1 || ph.FamC[0].ID != "F1" || len(ph.FamS) != 1 || ph.FamS[0].ID != "F3" {
		t.Errorf("placeholder families wrong: FamC %v, FamS %v", ph.FamC, ph.FamS)
	}
	if f1 := ph.FamC[0]; f1.Wife != nil || len(f1.Children) != 1 {
		t.Errorf("living mother or sibling kept in F1: %+v", f1)
	}

	// The living grandson founds a house too but is connected to nobody
	// published; he is dropped and reported with the founder above him.
	if len(out.LostFounders) != 1 || out.LostFounders[0] != (LostFounder{Line: "Stammhaus Mühlenkamp", Parent: ph}) {
		t.Errorf("lost founders = %+v", out.LostFounders)
	}

	// Without founder facts hide mode removes every living person as before.
	for _, p := range src.People {
		p.Line = ""
	}
	plain, _ := FilterDeceased(src, PrivacyOptions{CurrentYear: 2025, MaxAge: 110, Mode: HideLiving})
	if got := names(plain.People); !reflect.DeepEqual(got, []string{"Old Father", "Dead Daughter"}) || len(plain.LostFounders) != 0 {
		t.Errorf("without founder facts kept %q, lost %v", got, plain.LostFounders)
	}
}

func TestFilterMaskKeepsFounderLine(t *testing.T) {
	src := build(t, livingFounders)
	out, _ := FilterDeceased(src, PrivacyOptions{CurrentYear: 2025, MaxAge: 110, Mode: MaskLiving, MaskReach: MaskReachAll})
	lines := map[string]bool{}
	for _, p := range out.People {
		if p.Masked {
			if want := (Person{Masked: true, Line: p.Line, FamC: p.FamC, FamS: p.FamS}); !reflect.DeepEqual(*p, want) {
				t.Errorf("masked person leaks data: %+v", *p)
			}
			lines[p.Line] = true
		}
	}
	if !lines["Stammhaus Lindenhof"] || !lines["Stammhaus Mühlenkamp"] || len(out.LostFounders) != 0 {
		t.Errorf("masked founders lost their line: %v, lost %v", lines, out.LostFounders)
	}
}

func TestFounderAbove(t *testing.T) {
	tr := build(t, `0 @I1@ INDI
1 SEX M
1 FACT Line A
2 TYPE Stammeltern
0 @I2@ INDI
1 SEX F
1 FACT Line B
2 TYPE Stammeltern
0 @I3@ INDI
0 @I4@ INDI
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 CHIL @I3@
0 @F2@ FAM
1 HUSB @I3@
1 CHIL @I4@
`)
	isFounder := func(p *Person) bool { return p.Line != "" }
	if got := FounderAbove(tr.PersonByID("I4"), isFounder); got == nil || got.ID != "I1" {
		t.Errorf("FounderAbove(I4) = %v, want the father's side first (I1)", got)
	}
	if got := FounderAbove(tr.PersonByID("I1"), isFounder); got != nil {
		t.Errorf("FounderAbove(I1) = %v, want nil", got)
	}
	// Corrupt data: a person who is their own ancestor must not loop.
	f2 := tr.Families[1]
	f2.Children = append(f2.Children, tr.PersonByID("I3"))
	tr.PersonByID("I3").FamC = append(tr.PersonByID("I3").FamC, f2)
	if got := FounderAbove(tr.PersonByID("I4"), func(*Person) bool { return false }); got != nil {
		t.Errorf("got %v", got)
	}
}
