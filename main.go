// Command gedcom2html converts a GEDCOM file into a single static HTML
// page showing an interactive family tree.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/abrauner/gedcom2html/internal/gedcom"
	"github.com/abrauner/gedcom2html/internal/render"
	"github.com/abrauner/gedcom2html/internal/tree"
)

func main() {
	if err := run(os.Args[1:], os.Stderr, time.Now().Year()); err != nil {
		if err != flag.ErrHelp {
			fmt.Fprintln(os.Stderr, "gedcom2html:", err)
		}
		os.Exit(1)
	}
}

// safeMaxAge is the lowest -max-age that does not trigger a warning:
// below it, people that old may well still be alive.
const safeMaxAge = 100

// version is set by release builds: -ldflags "-X main.version=v1.2.3".
var version = ""

// appVersion returns the release version, the module version for
// "go install …@version", or "dev" for a local build.
func appVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

// list is a flag that may be given several times.
type list []string

func (l *list) String() string     { return strings.Join(*l, ",") }
func (l *list) Set(v string) error { *l = append(*l, v); return nil }

// generations is a flag holding a number of generations: 0 to
// render.MaxGenerations, or "all". Where 0 makes no sense the caller
// rejects it.
type generations int

func (g *generations) String() string {
	if *g == render.AllGenerations {
		return "all"
	}
	return strconv.Itoa(int(*g))
}

func (g *generations) Set(v string) error {
	if v == "all" {
		*g = render.AllGenerations
		return nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 || n > render.MaxGenerations {
		return fmt.Errorf("use 0 to %d or all", render.MaxGenerations)
	}
	*g = generations(n)
	return nil
}

// reach is the -mask-reach flag: a positive number of families, or "all".
type reach int

func (r *reach) String() string {
	if *r == tree.MaskReachAll {
		return "all"
	}
	return strconv.Itoa(int(*r))
}

func (r *reach) Set(v string) error {
	if v == "all" {
		*r = tree.MaskReachAll
		return nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return fmt.Errorf("use a number from 1 or all")
	}
	*r = reach(n)
	return nil
}

// branches turns the -branch and -branches-of flags into extra groups for
// render.Groups. People missing from the published tree are skipped with a
// warning.
func branches(t *tree.Tree, single, of list, log io.Writer) ([]render.Branch, error) {
	var out []render.Branch
	for _, spec := range single {
		id, color, _ := strings.Cut(spec, "=")
		if color != "" && !render.ValidColor(color) {
			return nil, fmt.Errorf("-branch %s: %q is not a colour (use #rrggbb or a CSS colour name)", spec, color)
		}
		p := t.PersonByID(id)
		if p == nil {
			fmt.Fprintf(log, "warning: -branch %s not found in the published tree, skipped\n", id)
			continue
		}
		out = append(out, render.Branch{Root: p, Color: color})
	}
	for _, id := range of {
		p := t.PersonByID(id)
		if p == nil {
			fmt.Fprintf(log, "warning: -branches-of %s not found in the published tree, skipped\n", id)
			continue
		}
		for _, f := range p.FamS {
			for _, c := range f.Children {
				// A child without children of their own is no branch.
				for _, cf := range c.FamS {
					if len(cf.Children) > 0 {
						out = append(out, render.Branch{Root: c})
						break
					}
				}
			}
		}
	}
	return out, nil
}

// logGroups prints one line per group: number, label, founder, colour and
// enclosing group.
func logGroups(log io.Writer, groups []render.Branch) {
	for i, g := range groups {
		who := "living founder, not shown"
		if g.Root != nil && g.Root.Masked {
			who = "living founder"
		} else if g.Root != nil {
			who = g.Root.ID
		}
		fmt.Fprintf(log, "line %d: %s (%s) %s", i+1, g.Name, who, g.Color)
		if g.Parent > 0 {
			fmt.Fprintf(log, " in %s", groups[g.Parent-1].Name)
		}
		fmt.Fprintln(log)
	}
}

func run(args []string, log io.Writer, currentYear int) error {
	fs := flag.NewFlagSet("gedcom2html", flag.ContinueOnError)
	fs.SetOutput(log)
	var (
		out          = fs.String("o", "", "output `file` (default: input name with .html)")
		deceasedOnly = fs.Bool("deceased-only", false, "only publish people who are presumably dead (privacy of living people)")
		living       = fs.String("living", "hide", "with -deceased-only: `mode` for living people: hide (remove them) or mask (anonymous placeholders)")
		maxAge       = fs.Int("max-age", 110, "with -deceased-only: people born at least this many `years` ago count as deceased")
		root         = fs.String("root", "", "GEDCOM `id` of the person shown first, e.g. I42")
		title        = fs.String("title", "", "page title")
		lang         = fs.String("lang", "en", "user interface `language`: en or de")
		view         = fs.String("view", "top-down", "`view` the page starts with: top-down, left-right or fan (a view chosen in the browser is remembered and wins)")
		noNotes      = fs.Bool("no-notes", false, "leave out notes (free text may mention living people)")
		showVersion  = fs.Bool("version", false, "print the version and exit")
		noLines      = fs.Bool("no-lines", false, "ignore founder facts (FACT/EVEN with TYPE Stammeltern or Progenitors) that define family lines and houses")
	)
	maskReach := reach(tree.DefaultMaskReach)
	fs.Var(&maskReach, "mask-reach", "with -living mask: show living people as placeholders up to `n|all` families away from a deceased relative:\n"+
		"1 = only living people in a family with a deceased person (children, partner, parents),\n"+
		"2 = also their own partners and children, or the parents of a living in-law,\n"+
		"3, 4, … = one more family each,\n"+
		"all = everybody connected to a deceased person")
	anc, desc := generations(4), generations(3)
	fs.Var(&anc, "ancestors", "generations of ancestors shown at first: `n` from 0 (none) to 10, or all")
	fs.Var(&desc, "descendants", "generations of descendants shown at first: `n` from 1 to 10, or all")
	var branch, branchesOf list
	fs.Var(&branch, "branch", "colour the descendants of a person: `id[=colour]`, e.g. I4=#d1495b or I4=teal; on a founder only sets the colour of that line or house; may be repeated")
	fs.Var(&branchesOf, "branches-of", "give each child of the person with this `id` who has descendants a branch of its own colour; may be repeated")
	fs.Usage = func() {
		fmt.Fprintln(log, "Usage: gedcom2html [flags] family.ged")
		fmt.Fprintln(log, "\nConverts a GEDCOM file into one self-contained HTML page with an interactive family tree.\n\nFlags:")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *showVersion {
		fmt.Fprintln(log, "gedcom2html", appVersion())
		return nil
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return fmt.Errorf("expected exactly one GEDCOM file, got %d arguments", fs.NArg())
	}
	if *lang != "en" && *lang != "de" {
		return fmt.Errorf("unsupported -lang %q (use en or de)", *lang)
	}
	if !render.ValidView(*view) {
		return fmt.Errorf("unsupported -view %q (use top-down, left-right or fan)", *view)
	}
	mode := tree.HideLiving
	switch *living {
	case "hide":
	case "mask":
		mode = tree.MaskLiving
	default:
		return fmt.Errorf("unsupported -living %q (use hide or mask)", *living)
	}
	if desc == 0 {
		return fmt.Errorf("-descendants must be 1 to %d or all", render.MaxGenerations)
	}
	reachSet := false
	fs.Visit(func(f *flag.Flag) { reachSet = reachSet || f.Name == "mask-reach" })
	if reachSet && (mode != tree.MaskLiving || !*deceasedOnly) {
		return fmt.Errorf("-mask-reach only applies with -deceased-only -living mask")
	}
	if *maxAge < 1 {
		return fmt.Errorf("-max-age must be positive")
	}
	if *deceasedOnly && *maxAge < safeMaxAge {
		fmt.Fprintf(log, "warning: -max-age %d is below %d years: people that old may still be alive and would be published\n", *maxAge, safeMaxAge)
	}

	in := fs.Arg(0)
	doc, err := gedcom.ParseFile(in)
	if err != nil {
		return fmt.Errorf("%s: %w", in, err)
	}
	for _, w := range doc.Warnings {
		fmt.Fprintln(log, "warning:", w)
	}
	t := tree.Build(doc)
	fmt.Fprintf(log, "read %d people and %d families (%s)\n", len(t.People), len(t.Families), doc.Encoding)
	if *noLines {
		// Also keeps the privacy filter from holding on to living founders.
		for _, p := range t.People {
			p.Line = ""
		}
	}

	if *deceasedOnly {
		var stats tree.PrivacyStats
		t, stats = tree.FilterDeceased(t, tree.PrivacyOptions{CurrentYear: currentYear, MaxAge: *maxAge, Mode: mode, MaskReach: int(maskReach)})
		fmt.Fprintf(log, "privacy filter: %d deceased kept, %d living removed, %d living masked\n",
			stats.Deceased, stats.Removed, stats.Masked)
	}
	if *root != "" && t.PersonByID(*root) == nil {
		fmt.Fprintf(log, "warning: -root %s not found in the published tree, using default\n", *root)
	}

	extra, err := branches(t, branch, branchesOf, log)
	if err != nil {
		return err
	}
	colored := render.Groups(t, extra)
	logGroups(log, colored)

	if *out == "" {
		*out = strings.TrimSuffix(in, filepath.Ext(in)) + ".html"
	}
	f, err := os.Create(*out)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	err = render.Render(w, t, render.Options{
		Title: *title, Lang: *lang, RootID: *root, OmitNotes: *noNotes, DeceasedOnly: *deceasedOnly,
		View: *view, Ancestors: int(anc), NoAncestors: anc == 0, Descendants: int(desc), Branches: colored,
	})
	if err == nil {
		err = w.Flush()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(log, "wrote %s\n", *out)
	return nil
}
