package tree

// LivingMode says what the privacy filter does with living people.
type LivingMode int

const (
	// HideLiving removes living people from the tree altogether.
	HideLiving LivingMode = iota
	// MaskLiving keeps living people close to deceased relatives as
	// anonymous placeholders without any personal details; see
	// PrivacyOptions.MaskReach.
	MaskLiving
)

// MaskReachAll as PrivacyOptions.MaskReach shows every living person
// connected to a deceased one, however distant.
const MaskReachAll = -1

// DefaultMaskReach is used when PrivacyOptions.MaskReach is 0.
const DefaultMaskReach = 2

// PrivacyOptions configures FilterDeceased.
type PrivacyOptions struct {
	CurrentYear int        // year used to judge ages
	MaxAge      int        // people born at least this many years ago count as deceased
	Mode        LivingMode // what to do with living people
	// MaskReach limits MaskLiving to living people at most this many
	// families away from a deceased person: 1 keeps the families that
	// include a deceased person, 2 also the other families of the living
	// people in those (their own partners and children, or the parents of
	// a living in-law), and so on. MaskReachAll removes the limit, 0 means
	// DefaultMaskReach.
	MaskReach int
}

// PrivacyStats summarises what FilterDeceased did.
type PrivacyStats struct {
	Total    int // people in the source tree
	Deceased int // people kept with full details
	Masked   int // living people kept as anonymous placeholders
	Removed  int // living people removed
}

const (
	// minParentAge is the assumed minimum age of a parent at a child's
	// birth and of a partner at marriage.
	minParentAge   = 12
	defaultMaxAge  = 110
	maxGenerations = 200
)

// Deceased reports for every person whether they can be presumed dead.
//
// A person counts as deceased when the file records a death, burial or
// cremation, or when the person must have been born at least MaxAge years
// ago. The latest possible birth year is taken from the person's own dated
// events, from marriages and from the latest possible birth year of their
// children. Everybody else is treated as living: when in doubt, the person
// is protected.
func Deceased(t *Tree, currentYear, maxAge int) map[*Person]bool {
	if maxAge <= 0 {
		maxAge = defaultMaxAge
	}
	type bound struct {
		year int
		ok   bool
	}
	bounds := make(map[*Person]bound, len(t.People))
	lower := func(p *Person, year int) bool {
		if p == nil {
			return false
		}
		if b := bounds[p]; !b.ok || year < b.year {
			bounds[p] = bound{year, true}
			return true
		}
		return false
	}
	for _, p := range t.People {
		if p.hasBornBy {
			lower(p, p.bornBy)
		}
	}
	for _, f := range t.Families {
		for _, date := range []string{f.Marriage.Date, f.Divorce.Date} {
			if y, ok := UpperBoundYear(date); ok {
				lower(f.Husband, y-minParentAge)
				lower(f.Wife, y-minParentAge)
			}
		}
	}
	// Propagate from children to parents until nothing changes. The pass
	// limit guards against cyclic (corrupt) data.
	for pass := 0; pass < maxGenerations; pass++ {
		changed := false
		for _, f := range t.Families {
			for _, c := range f.Children {
				if b := bounds[c]; b.ok {
					if lower(f.Husband, b.year-minParentAge) {
						changed = true
					}
					if lower(f.Wife, b.year-minParentAge) {
						changed = true
					}
				}
			}
		}
		if !changed {
			break
		}
	}
	dead := make(map[*Person]bool, len(t.People))
	for _, p := range t.People {
		b := bounds[p]
		dead[p] = p.HasDeath || (b.ok && b.year <= currentYear-maxAge)
	}
	return dead
}

// FilterDeceased returns a new tree that contains personal details of
// presumably deceased people only. The source tree is not modified.
//
// A living founder (Person.Line set) is kept as a placeholder in both modes
// so that the group they found does not disappear; the placeholder carries
// nothing but Line. In HideLiving such a placeholder only keeps the families
// that include a deceased person. Founders connected to nobody published are
// dropped and listed in Tree.LostFounders.
func FilterDeceased(t *Tree, opts PrivacyOptions) (*Tree, PrivacyStats) {
	dead := Deceased(t, opts.CurrentYear, opts.MaxAge)
	stats := PrivacyStats{Total: len(t.People)}

	// Copies of everybody; living people become empty placeholders that
	// are dropped again below unless the mode keeps them.
	copies := make(map[*Person]*Person, len(t.People))
	for _, p := range t.People {
		if dead[p] {
			cp := *p
			cp.FamC, cp.FamS = nil, nil
			copies[p] = &cp
		} else if opts.Mode == MaskLiving || p.Line != "" {
			copies[p] = &Person{Masked: true, Line: p.Line}
		}
	}

	out := &Tree{}
	famCopies := make(map[*Family]*Family, len(t.Families))
	type candidate struct {
		src, cp           *Family
		members, deceased int
	}
	var cands []candidate
	for _, f := range t.Families {
		nf := &Family{ID: f.ID, Husband: copies[f.Husband], Wife: copies[f.Wife]}
		c := candidate{src: f, cp: nf}
		count := func(p *Person) {
			if p != nil {
				c.members++
				if !p.Masked {
					c.deceased++
				}
			}
		}
		count(nf.Husband)
		count(nf.Wife)
		for _, ch := range f.Children {
			if cp := copies[ch]; cp != nil {
				nf.Children = append(nf.Children, cp)
				count(cp)
			}
		}
		cands = append(cands, c)
	}
	// A family is worth keeping if it still links people and is close
	// enough to a deceased person: reach 1 for a family with a deceased
	// member, n+1 for a family sharing a placeholder with one of reach n.
	reach := opts.MaskReach
	if opts.Mode == HideLiving {
		reach = 1 // the only placeholders are living founders
	} else if reach == 0 {
		reach = DefaultMaskReach
	}
	byPerson := make(map[*Person][]int) // placeholder -> candidate families
	for i, c := range cands {
		for _, p := range append([]*Person{c.cp.Husband, c.cp.Wife}, c.cp.Children...) {
			if p != nil && p.Masked {
				byPerson[p] = append(byPerson[p], i)
			}
		}
	}
	keep := make(map[*Family]bool)
	var level []int
	for i, c := range cands {
		if c.members >= 2 && c.deceased > 0 {
			keep[c.src] = true
			level = append(level, i)
		}
	}
	for n := 1; len(level) > 0 && (reach == MaskReachAll || n < reach); n++ {
		var next []int
		for _, i := range level {
			c := cands[i]
			for _, p := range append([]*Person{c.cp.Husband, c.cp.Wife}, c.cp.Children...) {
				if p == nil || !p.Masked {
					continue
				}
				for _, j := range byPerson[p] {
					if d := cands[j]; !keep[d.src] && d.members >= 2 {
						keep[d.src] = true
						next = append(next, j)
					}
				}
			}
		}
		level = next
	}
	for _, c := range cands {
		if !keep[c.src] {
			continue
		}
		f, nf := c.src, c.cp
		// Marriage details also describe the living partner.
		livingPartner := (f.Husband != nil && !dead[f.Husband]) || (f.Wife != nil && !dead[f.Wife])
		if !livingPartner {
			nf.Marriage, nf.Married = f.Marriage, f.Married
			nf.Divorce, nf.Divorced = f.Divorce, f.Divorced
		}
		famCopies[f] = nf
		out.Families = append(out.Families, nf)
	}

	kept := make(map[*Person]bool, len(t.People))
	var lost []*Person
	for _, p := range t.People {
		cp := copies[p]
		if cp == nil {
			stats.Removed++
			continue
		}
		for _, f := range p.FamC {
			if nf := famCopies[f]; nf != nil {
				cp.FamC = append(cp.FamC, nf)
			}
		}
		for _, f := range p.FamS {
			if nf := famCopies[f]; nf != nil {
				cp.FamS = append(cp.FamS, nf)
			}
		}
		if cp.Masked && len(cp.FamC) == 0 && len(cp.FamS) == 0 {
			stats.Removed++
			if cp.Line != "" {
				lost = append(lost, p)
			}
			continue
		}
		kept[p] = true
		if cp.Masked {
			stats.Masked++
		} else {
			stats.Deceased++
		}
		out.People = append(out.People, cp)
	}
	for _, p := range lost {
		lf := LostFounder{Line: p.Line}
		if q := FounderAbove(p, func(q *Person) bool { return q.Line != "" && kept[q] }); q != nil {
			lf.Parent = copies[q]
		}
		out.LostFounders = append(out.LostFounders, lf)
	}
	return out, stats
}
