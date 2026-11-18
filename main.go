// Command gedcom2html converts a GEDCOM file into a single static HTML
// page showing an interactive family tree.
package main

import (
	"bufio"
	"errors"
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
	if err := run(os.Args[1:], os.Stdout, os.Stderr, time.Now().Year()); err != nil {
		fmt.Fprintln(os.Stderr, "gedcom2html:", err)
		os.Exit(1)
	}
}

// usageError adds the pointer to the help to an error in the command line.
func usageError(err error) error { return fmt.Errorf("%w\n%s", err, helpHint) }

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
		return fmt.Errorf("use a number of generations up to %d, or all", render.MaxGenerations)
	}
	*g = generations(n)
	return nil
}

// years is the -max-age flag: a positive number of years.
type years int

func (y *years) String() string { return strconv.Itoa(int(*y)) }

func (y *years) Set(v string) error {
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return fmt.Errorf("use a whole number of years, at least 1")
	}
	*y = years(n)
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
		return fmt.Errorf("use a number of families, 1 or more, or all")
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
			return nil, usageError(fmt.Errorf("-branch %s: %q is not a colour (use #rgb, #rrggbb or a CSS colour name)", spec, color))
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

// options holds the values of all command-line flags.
type options struct {
	out, living, root, title, lang, view string
	deceasedOnly, noNotes, showVersion   bool
	noLines                              bool
	maxAge                               years
	maskReach                            reach
	anc, desc                            generations
	branch, branchesOf                   list
}

// defineFlags defines all flags with their defaults on fs. Their help
// texts are in usage.go.
func defineFlags(fs *flag.FlagSet) *options {
	o := &options{maxAge: 110, maskReach: tree.DefaultMaskReach, anc: 4, desc: 3}
	fs.StringVar(&o.out, "o", "", "output file")
	fs.StringVar(&o.title, "title", "", "page title")
	fs.StringVar(&o.lang, "lang", "en", "page language")
	fs.BoolVar(&o.deceasedOnly, "deceased-only", false, "publish only presumably dead people")
	fs.StringVar(&o.living, "living", "hide", "hide or mask living people")
	fs.Var(&o.maskReach, "mask-reach", "families shown as placeholders")
	fs.Var(&o.maxAge, "max-age", "age that counts as deceased")
	fs.BoolVar(&o.noNotes, "no-notes", false, "leave out notes")
	fs.StringVar(&o.root, "root", "", "person shown first")
	fs.StringVar(&o.view, "view", "top-down", "view shown first")
	fs.Var(&o.anc, "ancestors", "generations of ancestors")
	fs.Var(&o.desc, "descendants", "generations of descendants")
	fs.Var(&o.branch, "branch", "colour a branch")
	fs.Var(&o.branchesOf, "branches-of", "colour the branches of the children")
	fs.BoolVar(&o.noLines, "no-lines", false, "ignore founder facts")
	fs.BoolVar(&o.showVersion, "version", false, "print the version")
	return o
}

// run is the whole program: it parses args, writes help and version to
// stdout, log messages and warnings to log, and returns any error. The
// current year is a parameter so that tests do not depend on the clock.
func run(args []string, stdout, log io.Writer, currentYear int) error {
	fs := flag.NewFlagSet("gedcom2html", flag.ContinueOnError)
	// The help and its texts live in usage.go; the flag package prints nothing.
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	o := defineFlags(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printHelp(stdout, fs)
			return nil
		}
		return usageError(err)
	}
	if o.showVersion {
		fmt.Fprintln(stdout, "gedcom2html", appVersion())
		return nil
	}
	if fs.NArg() == 0 {
		printHelp(log, fs)
		return fmt.Errorf("no GEDCOM file given")
	}
	if fs.NArg() > 1 {
		return usageError(fmt.Errorf("expected exactly one GEDCOM file, got %d arguments (flags must come before the file)", fs.NArg()))
	}
	if o.lang != "en" && o.lang != "de" {
		return usageError(fmt.Errorf("unsupported -lang %q (use en or de)", o.lang))
	}
	if !render.ValidView(o.view) {
		return usageError(fmt.Errorf("unsupported -view %q (use top-down, left-right or fan)", o.view))
	}
	mode := tree.HideLiving
	switch o.living {
	case "hide":
	case "mask":
		mode = tree.MaskLiving
	default:
		return usageError(fmt.Errorf("unsupported -living %q (use hide or mask)", o.living))
	}
	if o.desc == 0 {
		return usageError(fmt.Errorf("-descendants must be 1 to %d or all", render.MaxGenerations))
	}
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if set["mask-reach"] && (mode != tree.MaskLiving || !o.deceasedOnly) {
		return usageError(fmt.Errorf("-mask-reach only applies with -deceased-only -living mask"))
	}
	for _, spec := range o.branch {
		if _, color, _ := strings.Cut(spec, "="); color != "" && !render.ValidColor(color) {
			return usageError(fmt.Errorf("-branch %s: %q is not a colour (use #rgb, #rrggbb or a CSS colour name)", spec, color))
		}
	}
	if !o.deceasedOnly {
		for _, name := range []string{"living", "max-age"} {
			if set[name] {
				fmt.Fprintf(log, "warning: -%s has no effect without -deceased-only\n", name)
			}
		}
	}
	if o.deceasedOnly && o.maxAge < safeMaxAge {
		fmt.Fprintf(log, "warning: -max-age %d is below %d years: people that old may still be alive and would be published\n", o.maxAge, safeMaxAge)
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
	if o.noLines {
		// Also keeps the privacy filter from holding on to living founders.
		for _, p := range t.People {
			p.Line = ""
		}
	}

	if o.deceasedOnly {
		var stats tree.PrivacyStats
		t, stats = tree.FilterDeceased(t, tree.PrivacyOptions{CurrentYear: currentYear, MaxAge: int(o.maxAge), Mode: mode, MaskReach: int(o.maskReach)})
		fmt.Fprintf(log, "privacy filter: %d deceased kept, %d living removed, %d living masked\n",
			stats.Deceased, stats.Removed, stats.Masked)
	}
	if o.root != "" && t.PersonByID(o.root) == nil {
		fmt.Fprintf(log, "warning: -root %s not found in the published tree, using default\n", o.root)
	}

	extra, err := branches(t, o.branch, o.branchesOf, log)
	if err != nil {
		return err
	}
	colored := render.Groups(t, extra)
	logGroups(log, colored)

	if o.out == "" {
		o.out = strings.TrimSuffix(in, filepath.Ext(in)) + ".html"
	}
	f, err := os.Create(o.out)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	err = render.Render(w, t, render.Options{
		Title: o.title, Lang: o.lang, RootID: o.root, OmitNotes: o.noNotes, DeceasedOnly: o.deceasedOnly,
		View: o.view, Ancestors: int(o.anc), NoAncestors: o.anc == 0, Descendants: int(o.desc), Branches: colored,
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
	fmt.Fprintf(log, "wrote %s\n", o.out)
	return nil
}
