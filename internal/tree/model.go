// Package tree turns parsed GEDCOM records into a linked family tree and
// implements the privacy filter for living people.
package tree

import (
	"strings"

	"github.com/abrauner/gedcom2html/internal/gedcom"
)

// Event is a dated and/or located fact such as a birth.
type Event struct {
	Date  string
	Place string
}

// IsZero reports whether the event carries no information.
func (e Event) IsZero() bool { return e.Date == "" && e.Place == "" }

// Person is one individual of the tree.
type Person struct {
	ID      string // GEDCOM record id without @
	Name    string
	Given   string
	Surname string
	Sex     string // "M", "F" or ""

	Birth       Event
	Christening Event
	Death       Event
	Burial      Event
	// HasDeath is true when the file records a death, burial or cremation,
	// even without date or place.
	HasDeath bool

	Occupation string
	Notes      string
	// Line is the text of the person's first founder fact: they founded a
	// family line or house of that name. Empty for everybody else.
	Line string

	FamC []*Family // families in which the person is a child
	FamS []*Family // families in which the person is a partner

	// Masked marks a living person whose details were removed by the
	// privacy filter; only the position in the tree is kept.
	Masked bool

	// bornBy is the latest possible birth year derived from the person's
	// own dated events; hasBornBy tells whether it is known.
	bornBy    int
	hasBornBy bool
}

// Family is a couple with their children.
type Family struct {
	ID       string
	Husband  *Person
	Wife     *Person
	Children []*Person
	Marriage Event
	Married  bool
	Divorce  Event
	Divorced bool
}

// Tree is the whole pedigree.
type Tree struct {
	People   []*Person
	Families []*Family
	// LostFounders lists living founders that FilterDeceased had to drop
	// because no published person connects to them.
	LostFounders []LostFounder
}

// LostFounder is a living founder left out of a filtered tree. Only the
// founder fact text is kept, and the founder met first above them.
type LostFounder struct {
	Line   string
	Parent *Person // nearest published founder above, in the filtered tree; nil if none
}

// FounderAbove walks up from p breadth-first, father before mother, and
// returns the first ancestor for which isFounder is true, or nil.
func FounderAbove(p *Person, isFounder func(*Person) bool) *Person {
	seen := map[*Person]bool{p: true}
	queue := []*Person{p}
	for len(queue) > 0 {
		q := queue[0]
		queue = queue[1:]
		for _, f := range q.FamC {
			for _, par := range []*Person{f.Husband, f.Wife} {
				if par == nil || seen[par] {
					continue
				}
				seen[par] = true
				if isFounder(par) {
					return par
				}
				queue = append(queue, par)
			}
		}
	}
	return nil
}

// PersonByID returns the person with the given GEDCOM id (with or without
// @ signs), or nil.
func (t *Tree) PersonByID(id string) *Person {
	id = strings.Trim(strings.TrimSpace(id), "@")
	for _, p := range t.People {
		if p.ID == id && id != "" {
			return p
		}
	}
	return nil
}

func event(n *gedcom.Node) Event {
	if n == nil {
		return Event{}
	}
	return Event{Date: n.ChildValue("DATE"), Place: n.ChildValue("PLAC")}
}

func firstEvent(rec *gedcom.Node, tags ...string) (Event, bool) {
	found := false
	for _, tag := range tags {
		for _, n := range rec.ChildrenByTag(tag) {
			found = true
			if e := event(n); !e.IsZero() {
				return e, true
			}
		}
	}
	return Event{}, found
}

func parseName(rec *gedcom.Node) (full, given, surname string) {
	n := rec.Child("NAME")
	if n == nil {
		return "", "", ""
	}
	v := n.Value
	suffix := ""
	if i := strings.IndexByte(v, '/'); i >= 0 {
		given = v[:i]
		rest := v[i+1:]
		if j := strings.IndexByte(rest, '/'); j >= 0 {
			surname, suffix = rest[:j], rest[j+1:]
		} else {
			surname = rest
		}
	} else {
		given = v
	}
	given = strings.Join(strings.Fields(given), " ")
	surname = strings.Join(strings.Fields(surname), " ")
	suffix = strings.Join(strings.Fields(suffix), " ")
	if given == "" {
		given = n.ChildValue("GIVN")
	}
	if surname == "" {
		surname = n.ChildValue("SURN")
	}
	if suffix == "" {
		suffix = n.ChildValue("NSFX")
	}
	var parts []string
	for _, s := range []string{given, surname, suffix} {
		if s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, " "), given, surname
}

func notes(doc *gedcom.Document, rec *gedcom.Node) string {
	var parts []string
	for _, n := range rec.Children {
		if n.Tag != "NOTE" && n.Tag != "SNOTE" {
			continue
		}
		text := n.Value
		if ref := n.Pointer(); ref != "" {
			text = ""
			if target := doc.Record(ref); target != nil {
				text = target.Value
			}
		}
		if text = strings.TrimSpace(text); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "\n\n")
}

// founderLine returns the text of the first FACT or EVEN of rec whose TYPE
// is Stammeltern or Progenitors, or "".
func founderLine(rec *gedcom.Node) string {
	for _, n := range rec.Children {
		if n.Tag != "FACT" && n.Tag != "EVEN" {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(n.ChildValue("TYPE"))) {
		case "stammeltern", "progenitors":
			if text := strings.TrimSpace(n.Value); text != "" {
				return text
			}
		}
	}
	return ""
}

func contains[T comparable](list []T, v T) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// Build creates the linked tree from a parsed document. Inconsistent or
// dangling links are repaired or dropped rather than reported as errors.
func Build(doc *gedcom.Document) *Tree {
	t := &Tree{}
	people := make(map[string]*Person)
	families := make(map[string]*Family)
	type rec struct {
		node *gedcom.Node
		p    *Person
		f    *Family
	}
	var recs []rec

	for _, r := range doc.Records {
		switch r.Tag {
		case "INDI":
			if _, dup := people[r.Xref]; dup && r.Xref != "" {
				continue
			}
			p := &Person{ID: r.Xref}
			p.Name, p.Given, p.Surname = parseName(r)
			switch strings.ToUpper(r.ChildValue("SEX")) {
			case "M":
				p.Sex = "M"
			case "F":
				p.Sex = "F"
			}
			p.Birth, _ = firstEvent(r, "BIRT")
			p.Christening, _ = firstEvent(r, "CHR", "BAPM")
			p.Death, p.HasDeath = firstEvent(r, "DEAT")
			var buried bool
			p.Burial, buried = firstEvent(r, "BURI", "CREM")
			p.HasDeath = p.HasDeath || buried
			p.Occupation = r.ChildValue("OCCU")
			p.Notes = notes(doc, r)
			p.Line = founderLine(r)
			for _, c := range r.Children {
				if c.Tag == "CHAN" || c.Tag == "CREA" {
					continue
				}
				if y, ok := UpperBoundYear(c.ChildValue("DATE")); ok && (!p.hasBornBy || y < p.bornBy) {
					p.bornBy, p.hasBornBy = y, true
				}
			}
			if r.Xref != "" {
				people[r.Xref] = p
			}
			t.People = append(t.People, p)
			recs = append(recs, rec{node: r, p: p})
		case "FAM":
			if _, dup := families[r.Xref]; dup && r.Xref != "" {
				continue
			}
			f := &Family{ID: r.Xref}
			f.Marriage, f.Married = firstEvent(r, "MARR")
			f.Divorce, f.Divorced = firstEvent(r, "DIV")
			if r.Xref != "" {
				families[r.Xref] = f
			}
			t.Families = append(t.Families, f)
			recs = append(recs, rec{node: r, f: f})
		}
	}

	// Links as stated by the family records.
	for _, r := range recs {
		if r.f == nil {
			continue
		}
		for _, c := range r.node.Children {
			p := people[c.Pointer()]
			if p == nil {
				continue
			}
			switch c.Tag {
			case "HUSB":
				if r.f.Husband == nil && r.f.Wife != p {
					r.f.Husband = p
				}
			case "WIFE":
				if r.f.Wife == nil && r.f.Husband != p {
					r.f.Wife = p
				}
			case "CHIL":
				if !contains(r.f.Children, p) {
					r.f.Children = append(r.f.Children, p)
				}
			}
		}
	}
	// Links as stated by the individuals; these also define the order of
	// a person's marriages.
	for _, r := range recs {
		if r.p == nil {
			continue
		}
		p := r.p
		for _, c := range r.node.Children {
			f := families[c.Pointer()]
			if f == nil {
				continue
			}
			switch c.Tag {
			case "FAMS":
				if f.Husband != p && f.Wife != p {
					switch {
					case p.Sex == "F" && f.Wife == nil:
						f.Wife = p
					case f.Husband == nil:
						f.Husband = p
					case f.Wife == nil:
						f.Wife = p
					default:
						continue
					}
				}
				if !contains(p.FamS, f) {
					p.FamS = append(p.FamS, f)
				}
			case "FAMC":
				if !contains(f.Children, p) {
					f.Children = append(f.Children, p)
				}
				if !contains(p.FamC, f) {
					p.FamC = append(p.FamC, f)
				}
			}
		}
	}
	// Back-links missing on the individual side.
	for _, f := range t.Families {
		for _, p := range []*Person{f.Husband, f.Wife} {
			if p != nil && !contains(p.FamS, f) {
				p.FamS = append(p.FamS, f)
			}
		}
		for _, p := range f.Children {
			if !contains(p.FamC, f) {
				p.FamC = append(p.FamC, f)
			}
		}
	}
	return t
}
