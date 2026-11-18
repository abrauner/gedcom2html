package render

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/abrauner/gedcom2html/internal/tree"
)

// Groups resolves the coloured groups of the page: one per founder in t
// (tree.Person.Line), one per founder the privacy filter left out
// (tree.Tree.LostFounders, without root), and one per extra branch from the
// command line whose root is not a founder. An extra branch on a founder
// only overrides that group's colour; without a colour it changes nothing.
//
// The result is ordered depth-first by hierarchy, siblings in file order,
// with Name, Color and Parent filled in, ready for Options.Branches.
func Groups(t *tree.Tree, extra []Branch) []Branch {
	pos := make(map[*tree.Person]int, len(t.People))
	for i, p := range t.People {
		pos[p] = i
	}
	type group struct {
		Branch
		word     string // base colour from the fact text
		pos      int    // file position of the root, for sibling order
		parent   *group
		children []*group
		// band is the hue the group's shades stay within ±18° of: the line's
		// hue, or the group's own where it starts a band; banded is false
		// for a near-grey line, whose children spread over all hues.
		band   float64
		banded bool
	}
	var all []*group
	byRoot := make(map[*tree.Person]*group)
	for _, p := range t.People {
		if p.Line != "" {
			g := &group{Branch: Branch{Root: p, Name: Label(p.Line)}, word: colorWord(p.Line), pos: pos[p]}
			byRoot[p] = g
			all = append(all, g)
		}
	}
	for _, b := range extra {
		i, ok := pos[b.Root]
		if !ok || b.Root == nil {
			continue
		}
		if g := byRoot[b.Root]; g != nil {
			if g.Color == "" {
				g.Color = b.Color // the first flag colour wins over the colour word
			}
			continue
		}
		g := &group{Branch: Branch{Root: b.Root, Name: b.Root.Name, Color: b.Color}, pos: i}
		byRoot[b.Root] = g
		all = append(all, g)
	}
	for _, g := range all {
		if q := tree.FounderAbove(g.Root, func(q *tree.Person) bool { return byRoot[q] != nil }); q != nil {
			g.parent = byRoot[q]
		}
	}
	for i, lf := range t.LostFounders {
		g := &group{Branch: Branch{Name: Label(lf.Line)}, word: colorWord(lf.Line), pos: len(t.People) + i}
		g.parent = byRoot[lf.Parent]
		all = append(all, g)
	}

	var top []*group
	for _, g := range all {
		if g.parent != nil {
			g.parent.children = append(g.parent.children, g)
		} else {
			top = append(top, g)
		}
	}
	byPos := func(gs []*group) {
		sort.SliceStable(gs, func(i, j int) bool { return gs[i].pos < gs[j].pos })
	}

	// Top-level colours: flag, then colour word, then unused palette colours.
	byPos(top)
	used := make(map[string]bool)
	for _, g := range top {
		if g.Color == "" && g.word != "" {
			g.Color = baseColors[g.word]
		}
		if g.Color != "" {
			used[strings.ToLower(g.Color)] = true
		}
	}
	next := 0
	for _, g := range top {
		if g.Color != "" {
			continue
		}
		for k := 0; k < len(Palette); k++ {
			c := Palette[(next+k)%len(Palette)]
			if !used[c] || k == len(Palette)-1 {
				g.Color, next = c, (next+k+1)%len(Palette)
				used[c] = true
				break
			}
		}
	}

	var out []Branch
	var walk func(gs []*group, parent, depth int)
	walk = func(gs []*group, parent, depth int) {
		byPos(gs)
		var colors []string
		if depth > 0 && len(gs) > 0 {
			p := gs[0].parent
			colors = shades(p.Color, len(gs), depth, p.band, p.banded)
		}
		for i, g := range gs {
			if g.Color == "" && depth > 0 {
				g.Color = colors[i]
				// Shades stay in the parent's band, except below a near-grey
				// line, where each house starts a band of its own.
				g.band, g.banded = g.parent.band, g.parent.banded
			}
			if h, s, _, ok := parseColor(g.Color); ok && !g.banded {
				// top-level, flag colour, or house of a near-grey line
				g.band, g.banded = h, s >= greySat
			}
			g.Parent = parent
			out = append(out, g.Branch)
			walk(g.children, len(out), depth+1)
		}
	}
	walk(top, 0, 0)
	return out
}

// founderWordRe matches a leading founder word and a following article.
var founderWordRe = regexp.MustCompile(`(?i)^(stammvater|stammmutter|stammeltern|progenitors?|founders?)\s+((der|die|des|of\s+the)\s+)?`)

// Label turns the text of a founder fact into a group label: a leading
// founder word and article are removed ("Stammvater der Weißen Linie" →
// "Weiße Linie"); anything else stays as recorded.
func Label(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	m := founderWordRe.FindStringSubmatch(text)
	if m == nil || len(m[0]) == len(text) {
		return text
	}
	rest := text[len(m[0]):]
	switch strings.ToLower(m[3]) {
	case "der", "des":
		// Genitive/dative after the article: "der Weißen Linie" names the
		// "Weiße Linie". Inflected adjectives before the last word lose the n.
		words := strings.Split(rest, " ")
		for i := 0; i < len(words)-1; i++ {
			if strings.HasSuffix(words[i], "en") && startsUpper(words[i]) {
				words[i] = strings.TrimSuffix(words[i], "n")
			}
		}
		rest = strings.Join(words, " ")
	}
	return rest
}

func startsUpper(s string) bool {
	for _, r := range s {
		return unicode.IsUpper(r)
	}
	return false
}

// colorStems maps colour word stems (German and English) to base colours.
var colorStems = map[string]string{
	"gelb": "yellow", "yellow": "yellow",
	"weiß": "white", "weiss": "white", "white": "white",
	"rot": "red", "red": "red",
	"grün": "green", "gruen": "green", "green": "green",
	"blau": "blue", "blue": "blue",
	"braun": "brown", "brown": "brown",
	"schwarz": "black", "black": "black",
	"orange": "orange",
	"lila":   "purple", "violett": "purple", "purple": "purple",
	"grau": "grey", "grey": "grey", "gray": "grey",
}

// baseColors are legible on the light and the dark theme. White is a light
// grey of low saturation; the page draws it with a darker outline.
var baseColors = map[string]string{
	"yellow": "#d9a400",
	"white":  "#d4d7dc",
	"red":    "#d1495b",
	"green":  "#3a9d5d",
	"blue":   "#2e86ab",
	"brown":  "#8b5a2b",
	"black":  "#555b66",
	"orange": "#e07b28",
	"purple": "#7b5ea7",
	"grey":   "#8a8f99",
}

// colorWord returns the base colour named by the first colour word in text,
// or "". German inflections (Weißen, Gelbe, Roten) count; longer words that
// merely start with a stem ("Rotkohl") do not.
func colorWord(text string) string {
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) }) {
		for _, suffix := range []string{"", "e", "en", "er", "es", "em"} {
			if c, ok := colorStems[strings.TrimSuffix(w, suffix)]; ok && strings.HasSuffix(w, suffix) {
				return c
			}
		}
	}
	return ""
}

// greySat is the saturation below which a colour counts as near-grey.
const greySat = 0.15

// shades returns the colours of n children of a group coloured parent at
// the given depth (1 = children of a top-level group): hues spread over
// ±18° around the parent's (±10° further down), cut to the band ±18°
// around band, never exactly the parent's hue; lightness and saturation
// kept. The children are shared out between the two sides of the parent
// by the room each side has. A near-grey parent has no usable hue; its
// children spread over the whole circle at a saturation of 0.3.
func shades(parent string, n, depth int, band float64, banded bool) []string {
	out := make([]string, n)
	h, s, l, ok := parseColor(parent)
	if !ok {
		for i := range out {
			out[i] = parent
		}
		return out
	}
	if s < greySat {
		for i := range out {
			out[i] = hslHex(200+360*float64(i)/float64(n), 0.3, l)
		}
		return out
	}
	r := 18.0
	if depth > 1 {
		r = 10
	}
	left, right := r, r
	if banded {
		// band centre relative to h, the short way round the circle
		c := math.Mod(band-h+540, 360) - 180
		left = math.Max(0, math.Min(r, 18-c))
		right = math.Max(0, math.Min(r, 18+c))
	}
	nl := 0
	if left+right > 0 {
		nl = int(math.Round(float64(n) * left / (left + right)))
	}
	nr := n - nl
	i := 0
	for k := nl; k >= 1; k-- {
		out[i] = hslHex(h-left*float64(k)/float64(nl), s, l)
		i++
	}
	for k := 1; k <= nr; k++ {
		out[i] = hslHex(h+right*float64(k)/float64(nr), s, l)
		i++
	}
	return out
}

// parseColor returns hue (degrees), saturation and lightness of a "#rgb",
// "#rrggbb" or CSS colour name.
func parseColor(c string) (h, s, l float64, ok bool) {
	c = strings.ToLower(c)
	if hex, named := cssColors[c]; named {
		c = "#" + hex
	}
	if len(c) == 4 && c[0] == '#' {
		c = string([]byte{'#', c[1], c[1], c[2], c[2], c[3], c[3]})
	}
	if len(c) != 7 || c[0] != '#' {
		return 0, 0, 0, false
	}
	v, err := strconv.ParseUint(c[1:], 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	r, g, b := float64(v>>16&255)/255, float64(v>>8&255)/255, float64(v&255)/255
	max, min := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	l = (max + min) / 2
	if d := max - min; d > 0 {
		if l > 0.5 {
			s = d / (2 - max - min)
		} else {
			s = d / (max + min)
		}
		switch max {
		case r:
			h = math.Mod((g-b)/d+6, 6)
		case g:
			h = (b-r)/d + 2
		default:
			h = (r-g)/d + 4
		}
		h *= 60
	}
	return h, s, l, true
}

// hslHex formats a colour given as hue (degrees), saturation and lightness.
func hslHex(h, s, l float64) string {
	h = math.Mod(math.Mod(h, 360)+360, 360)
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g = c, x
	case h < 120:
		r, g = x, c
	case h < 180:
		g, b = c, x
	case h < 240:
		g, b = x, c
	case h < 300:
		r, b = x, c
	default:
		r, b = c, x
	}
	to := func(v float64) int { return int(math.Round((v + m) * 255)) }
	return fmt.Sprintf("#%02x%02x%02x", to(r), to(g), to(b))
}
