// Package render writes a family tree as one self-contained HTML page.
package render

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"html"
	"io"
	"regexp"
	"strings"

	"github.com/abrauner/gedcom2html/internal/tree"
)

//go:embed template.html
var pageTemplate string

// csp is the page's Content-Security-Policy: no network access of any
// kind, and no script but the page's own, identified by its hash. The
// page data sits in a JSON script element, which is never executed.
var csp = func() string {
	m := regexp.MustCompile(`(?s)<script>(.*?)</script>`).FindStringSubmatch(pageTemplate)
	if m == nil {
		panic("render: template.html has no script")
	}
	sum := sha256.Sum256([]byte(m[1]))
	return "default-src 'none'; script-src 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) +
		"'; style-src 'unsafe-inline'; img-src data:; base-uri 'none'; form-action 'none'"
}()

// Options controls the generated page.
type Options struct {
	Title        string // page title
	Lang         string // UI language: "en" or "de"
	RootID       string // GEDCOM id of the person shown first; optional
	OmitNotes    bool   // leave out free-text notes
	DeceasedOnly bool   // show a hint that living people were filtered out
	View         string // view shown on a first visit, see Views; empty means "top-down"
	Ancestors    int    // generations of ancestors shown at first, 1–MaxGenerations or AllGenerations; 0 means 4
	NoAncestors  bool   // start without ancestors instead; overrides Ancestors
	Descendants  int    // generations of descendants shown at first, likewise; 0 means 3
	Branches     []Branch
}

// The page offers 1 to MaxGenerations generations per direction, or all of
// them (AllGenerations).
const (
	MaxGenerations = 10
	AllGenerations = 99
)

// ValidGenerations reports whether n is a number of generations the page
// offers.
func ValidGenerations(n int) bool { return n >= 1 && n <= MaxGenerations || n == AllGenerations }

// Views lists the names of the chart views, in the order of the page's
// view selector, with the code the page uses for each.
var Views = []struct{ Name, Code string }{
	{"top-down", "v"}, {"left-right", "h"}, {"fan", "f"},
}

// viewCode returns the page's code for the named view, or "" if there is
// no view of that name.
func viewCode(name string) string {
	for _, v := range Views {
		if v.Name == name {
			return v.Code
		}
	}
	return ""
}

// ValidView reports whether name is one of Views.
func ValidView(name string) bool { return viewCode(name) != "" }

// Branch is a coloured group of the tree: a founder and their descendants,
// such as a family line or a house inside one. Where groups are nested, the
// innermost one wins. See Groups for building them.
type Branch struct {
	Root   *tree.Person // founder; nil for a group whose founder is not shown
	Color  string       // CSS colour, see ValidColor; empty picks one from the palette
	Name   string       // label; empty for the name of Root
	Parent int          // 1-based index of the enclosing group in the same list; 0 for none
}

// Palette holds the colours given to branches without a colour of their own.
var Palette = []string{"#d1495b", "#2e86ab", "#3a9d5d", "#e09f1f", "#7b5ea7", "#00798c", "#c26a2e", "#8a8f2a"}

var colorRe = regexp.MustCompile(`^(#[0-9a-fA-F]{3}|#[0-9a-fA-F]{6}|[a-zA-Z]{3,30})$`)

// ValidColor reports whether c is a colour the page accepts: "#rgb",
// "#rrggbb" or a CSS colour name such as "teal".
func ValidColor(c string) bool { return colorRe.MatchString(c) }

type branch struct {
	Root   *int   `json:"root,omitempty"` // founder's index; missing when not shown
	Color  string `json:"color"`
	Name   string `json:"name,omitempty"`
	Parent int    `json:"parent,omitempty"` // 1-based, like person.Branch
}

type person struct {
	ID         string `json:"id,omitempty"`
	Name       string `json:"n,omitempty"`
	Given      string `json:"g,omitempty"`
	Surname    string `json:"s,omitempty"`
	Sex        string `json:"x,omitempty"`
	BirthDate  string `json:"b,omitempty"`
	BirthPlace string `json:"bp,omitempty"`
	ChrDate    string `json:"c,omitempty"`
	ChrPlace   string `json:"cp,omitempty"`
	DeathDate  string `json:"d,omitempty"`
	DeathPlace string `json:"dp,omitempty"`
	BurialDate string `json:"u,omitempty"`
	BurialPlc  string `json:"up,omitempty"`
	BirthYear  int    `json:"by,omitempty"`
	DeathYear  int    `json:"dy,omitempty"`
	Dead       bool   `json:"dd,omitempty"`
	Occupation string `json:"o,omitempty"`
	Notes      string `json:"nt,omitempty"`
	FamC       []int  `json:"fc,omitempty"`
	FamS       []int  `json:"fs,omitempty"`
	Living     bool   `json:"l,omitempty"`
	// Branch is the 1-based index of the coloured group the person
	// belongs to; Married marks partners of group members. Second is a
	// different group reached through the other parent (details only).
	Branch  int  `json:"br,omitempty"`
	Married bool `json:"bm,omitempty"`
	Second  int  `json:"br2,omitempty"`
	// Founder marks the placeholder of a living founder.
	Founder bool `json:"lf,omitempty"`
}

type family struct {
	Husband  int    `json:"h"`
	Wife     int    `json:"w"`
	Children []int  `json:"c"`
	MarrDate string `json:"m,omitempty"`
	MarrPlc  string `json:"mp,omitempty"`
	DivDate  string `json:"dv,omitempty"`
	Divorced bool   `json:"dvd,omitempty"`
}

type payload struct {
	Lang         string   `json:"lang"`
	Root         int      `json:"root"`
	DeceasedOnly bool     `json:"deceasedOnly,omitempty"`
	View         string   `json:"view,omitempty"`
	Ancestors    int      `json:"anc"`
	Descendants  int      `json:"desc"`
	People       []person `json:"people"`
	Families     []family `json:"fams"`
	Branches     []branch `json:"branches,omitempty"`
}

func buildPayload(t *tree.Tree, opts Options) payload {
	pIdx := make(map[*tree.Person]int, len(t.People))
	for i, p := range t.People {
		pIdx[p] = i
	}
	fIdx := make(map[*tree.Family]int, len(t.Families))
	for i, f := range t.Families {
		fIdx[f] = i
	}
	idx := func(p *tree.Person) int {
		if i, ok := pIdx[p]; ok && p != nil {
			return i
		}
		return -1
	}

	data := payload{
		Lang:         opts.Lang,
		Root:         -1,
		DeceasedOnly: opts.DeceasedOnly,
		View:         viewCode(opts.View),
		Ancestors:    validOr(opts.Ancestors, 4),
		Descendants:  validOr(opts.Descendants, 3),
		People:       make([]person, 0, len(t.People)),
		Families:     make([]family, 0, len(t.Families)),
	}
	for _, p := range t.People {
		var jp person
		if p.Masked {
			// Never emit anything but the tree position of a living person;
			// a living founder's group label lives in the group, not here.
			jp.Living = true
			jp.Founder = p.Line != ""
		} else {
			jp = person{
				ID: p.ID, Name: p.Name, Given: p.Given, Surname: p.Surname, Sex: p.Sex,
				BirthDate: p.Birth.Date, BirthPlace: p.Birth.Place,
				ChrDate: p.Christening.Date, ChrPlace: p.Christening.Place,
				DeathDate: p.Death.Date, DeathPlace: p.Death.Place,
				BurialDate: p.Burial.Date, BurialPlc: p.Burial.Place,
				Dead: p.HasDeath, Occupation: p.Occupation,
			}
			jp.BirthYear = tree.DisplayYear(p.Birth.Date)
			if jp.BirthYear == 0 {
				jp.BirthYear = tree.DisplayYear(p.Christening.Date)
			}
			jp.DeathYear = tree.DisplayYear(p.Death.Date)
			if jp.DeathYear == 0 {
				jp.DeathYear = tree.DisplayYear(p.Burial.Date)
			}
			if !opts.OmitNotes {
				jp.Notes = p.Notes
			}
		}
		for _, f := range p.FamC {
			if i, ok := fIdx[f]; ok {
				jp.FamC = append(jp.FamC, i)
			}
		}
		for _, f := range p.FamS {
			if i, ok := fIdx[f]; ok {
				jp.FamS = append(jp.FamS, i)
			}
		}
		data.People = append(data.People, jp)
	}
	for _, f := range t.Families {
		jf := family{
			Husband: idx(f.Husband), Wife: idx(f.Wife), Children: []int{},
			MarrDate: f.Marriage.Date, MarrPlc: f.Marriage.Place,
			DivDate: f.Divorce.Date, Divorced: f.Divorced,
		}
		for _, c := range f.Children {
			if i := idx(c); i >= 0 {
				jf.Children = append(jf.Children, i)
			}
		}
		data.Families = append(data.Families, jf)
	}

	if opts.NoAncestors {
		data.Ancestors = 0
	}
	assignBranches(&data, t, pIdx, opts.Branches)

	if p := t.PersonByID(opts.RootID); p != nil && opts.RootID != "" {
		data.Root = pIdx[p]
	}
	if data.Root < 0 {
		// Start with the first person that is actually connected.
		for i, p := range t.People {
			if p.Masked {
				continue
			}
			if data.Root < 0 {
				data.Root = i
			}
			if len(p.FamC)+len(p.FamS) > 0 {
				data.Root = i
				break
			}
		}
	}
	return data
}

// validOr returns n if the page offers that many generations, else def.
func validOr(n, def int) int {
	if ValidGenerations(n) {
		return n
	}
	return def
}

// assignBranches puts the groups into the payload and marks every person
// with the innermost group they descend from (the father's when both
// parents have one), a second group reached through the other parent, and
// partners who married into a group.
func assignBranches(data *payload, t *tree.Tree, pIdx map[*tree.Person]int, branches []Branch) {
	roots := make(map[*tree.Person]int) // person -> 1-based group
	outIdx := make(map[int]int)         // index in branches -> 1-based group
	var parent []int                    // 1-based group -> enclosing group
	parent = append(parent, 0)
	for k, b := range branches {
		i, ok := pIdx[b.Root]
		if b.Root == nil {
			if b.Name == "" {
				continue
			}
		} else if !ok || roots[b.Root] != 0 {
			continue
		}
		color := b.Color
		if !ValidColor(color) {
			color = Palette[len(data.Branches)%len(Palette)]
		}
		jb := branch{Color: color, Name: b.Name, Parent: outIdx[b.Parent-1]} // outIdx[-1] is 0
		if b.Root != nil {
			jb.Root = &i
		}
		data.Branches = append(data.Branches, jb)
		parent = append(parent, jb.Parent)
		outIdx[k] = len(data.Branches)
		if b.Root != nil {
			roots[b.Root] = len(data.Branches)
		}
	}
	if len(roots) == 0 {
		return
	}
	// within reports whether group a is b or encloses it.
	within := func(a, b int) bool {
		for ; b != 0; b = parent[b] {
			if a == b {
				return true
			}
		}
		return false
	}

	type marks struct{ first, second int }
	memo := make(map[*tree.Person]*marks)
	var mark func(p *tree.Person) marks
	mark = func(p *tree.Person) marks {
		if m := memo[p]; m != nil {
			return *m
		}
		m := &marks{}
		memo[p] = m // guards against cyclic (corrupt) data
		if n := roots[p]; n != 0 {
			m.first = n
		}
		var cands []int
		var fathers, mothers []marks
		for _, f := range p.FamC {
			if f.Husband != nil {
				fathers = append(fathers, mark(f.Husband))
			}
			if f.Wife != nil {
				mothers = append(mothers, mark(f.Wife))
			}
		}
		for _, x := range fathers {
			cands = append(cands, x.first)
		}
		for _, x := range mothers {
			cands = append(cands, x.first)
		}
		for _, x := range fathers {
			cands = append(cands, x.second)
		}
		for _, x := range mothers {
			cands = append(cands, x.second)
		}
		for _, n := range cands {
			switch {
			case n == 0:
			case m.first == 0:
				m.first = n
			case m.second == 0 && !within(n, m.first):
				m.second = n
			}
		}
		return *m
	}
	member := make(map[*tree.Person]int)
	for _, p := range t.People {
		m := mark(p)
		if m.first == 0 {
			continue
		}
		member[p] = m.first
		jp := &data.People[pIdx[p]]
		jp.Branch = m.first
		if !p.Masked && m.second != 0 && !within(m.second, m.first) {
			jp.Second = m.second
		}
	}
	for _, p := range t.People {
		n := member[p]
		if n == 0 {
			continue
		}
		for _, f := range p.FamS {
			for _, sp := range []*tree.Person{f.Husband, f.Wife} {
				if sp != nil && member[sp] == 0 {
					jp := &data.People[pIdx[sp]]
					if jp.Branch == 0 || n < jp.Branch {
						jp.Branch, jp.Married = n, true
					}
				}
			}
		}
	}
}

// Render writes the HTML page for t to w.
func Render(w io.Writer, t *tree.Tree, opts Options) error {
	if opts.Lang != "de" {
		opts.Lang = "en"
	}
	if opts.Title == "" {
		opts.Title = "Family Tree"
		if opts.Lang == "de" {
			opts.Title = "Stammbaum"
		}
	}
	// encoding/json escapes <, > and & so the data cannot break out of
	// the surrounding <script> element.
	data, err := json.Marshal(buildPayload(t, opts))
	if err != nil {
		return err
	}
	r := strings.NewReplacer(
		"{{CSP}}", csp,
		"{{LANG}}", opts.Lang,
		"{{TITLE}}", html.EscapeString(opts.Title),
		"{{DATA}}", string(data),
	)
	_, err = r.WriteString(w, pageTemplate)
	return err
}
