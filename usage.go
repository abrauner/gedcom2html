package main

import (
	"flag"
	"fmt"
	"io"
	"strings"
)

// flagDoc documents one flag for the help text. The README flag reference
// follows the same sections, placeholders and defaults; a test checks it.
type flagDoc struct {
	name   string // without the dash
	arg    string // placeholder for the value; empty for switches
	text   string // what the flag does
	def    string // default to show when it is computed; empty: the flag's own default
	repeat bool   // the flag may be given several times
}

// helpSections lists every flag, grouped by task, in the order of the help.
var helpSections = []struct {
	title string
	flags []flagDoc
}{
	{"Output", []flagDoc{
		{name: "o", arg: "file", text: "File to write the page to.", def: "input name with .html"},
		{name: "title", arg: "text", text: "Title shown above the chart and in the browser tab.",
			def: `"Family Tree", with -lang de "Stammbaum"`},
		{name: "lang", arg: "en|de", text: "Language of the page: English or German. Names, " +
			"places and family line names from the file are not translated."},
	}},
	{"Privacy", []flagDoc{
		{name: "deceased-only", text: "Publish only people who are presumably dead: with a " +
			"recorded death, burial or cremation, or born at least -max-age years ago; the " +
			"birth year may also be inferred from marriages and children. Everybody else " +
			"counts as living and is left out or masked, see -living."},
		{name: "living", arg: "hide|mask", text: "With -deceased-only: hide removes living " +
			"people; mask keeps those close to deceased relatives as empty \"Living person\" " +
			"boxes, see -mask-reach."},
		{name: "mask-reach", arg: "n|all", text: "With -deceased-only -living mask: how many " +
			"families away from a deceased relative living people are still shown as " +
			"placeholders. 1: only families with a deceased person; 2: also the own " +
			"partners and children of those placeholders; each further step adds one " +
			"family; all: everybody connected."},
		{name: "max-age", arg: "years", text: "With -deceased-only: people born at least this " +
			"many years ago count as deceased. Values below 100 print a warning."},
		{name: "no-notes", text: "Leave out all notes; they are free text and may mention " +
			"living people."},
	}},
	{"What is shown first", []flagDoc{
		{name: "root", arg: "id", text: "GEDCOM id of the person shown first, e.g. I42 (shown " +
			"as \"Reference\" in the details of a person).", def: "first person with a family"},
		{name: "view", arg: "top-down|left-right|fan", text: "Chart shown first; left-right " +
			"suits very wide generations. A view chosen in the browser is remembered and wins."},
		{name: "ancestors", arg: "n|all", text: "Generations of ancestors shown first: 0 (none) " +
			"to 10, or all. Can be changed on the page."},
		{name: "descendants", arg: "n|all", text: "Generations of descendants shown first: 1 to " +
			"10, or all. Can be changed on the page."},
	}},
	{"Colours and family lines", []flagDoc{
		{name: "branch", arg: "id[=colour]", repeat: true, text: "Colour a person and all " +
			"descendants as a branch. colour is #rgb, #rrggbb or a CSS name such as teal; " +
			"without it a palette colour is used. On the founder of a family line it only " +
			"sets that line's colour."},
		{name: "branches-of", arg: "id", repeat: true, text: "Give every child of this person " +
			"who has descendants a branch of its own colour."},
		{name: "no-lines", text: "Ignore founder facts (FACT or EVEN with TYPE Stammeltern or " +
			"Progenitors), which otherwise colour family lines and houses."},
	}},
	{"Other", []flagDoc{
		{name: "version", text: "Print the version and exit."},
		{name: "h", text: "Print this help and exit."},
	}},
}

// helpExamples are shown at the end of the help, each after a comment.
var helpExamples = []struct{ comment, command string }{
	{"Convert with defaults, writes family.html:", "gedcom2html family.ged"},
	{"Public page without living people:", "gedcom2html -deceased-only -o public.html family.ged"},
	{"German fan view starting at I1, living relatives as empty boxes:",
		"gedcom2html -deceased-only -living mask -lang de -view fan -root I1 family.ged"},
	{"A colour for each child's branch:", "gedcom2html -branches-of I1 family.ged"},
}

const (
	helpWidth  = 80 // wrap the help at this many columns
	helpIndent = 26 // explanations start in this column
	helpHint   = `Run "gedcom2html -h" for help.`
)

// flagDefault returns the default the help shows for a flag, or "".
func flagDefault(fs *flag.FlagSet, d flagDoc) string {
	if d.def != "" {
		return d.def
	}
	f := fs.Lookup(d.name)
	if f == nil {
		return ""
	}
	if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
		return ""
	}
	return f.DefValue
}

// printHelp writes the help text for the flags of fs.
func printHelp(w io.Writer, fs *flag.FlagSet) {
	fmt.Fprintln(w, "Usage: gedcom2html [flags] family.ged")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Converts a GEDCOM file into one self-contained HTML page with an interactive")
	fmt.Fprintln(w, "family tree.")
	for _, s := range helpSections {
		fmt.Fprintf(w, "\n%s\n", s.title)
		for _, d := range s.flags {
			left := "  -" + d.name
			if d.arg != "" {
				left += " " + d.arg
			}
			text := d.text
			if d.repeat {
				text += " May be repeated."
			}
			if def := flagDefault(fs, d); def != "" {
				text += " (default: " + def + ")"
			}
			lines := wrap(text, helpWidth-helpIndent)
			if len(left) < helpIndent {
				fmt.Fprintf(w, "%-*s%s\n", helpIndent, left, lines[0])
				lines = lines[1:]
			} else {
				fmt.Fprintln(w, left)
			}
			for _, l := range lines {
				fmt.Fprintf(w, "%*s%s\n", helpIndent, "", l)
			}
		}
	}
	fmt.Fprintln(w, "\nExamples")
	for _, e := range helpExamples {
		fmt.Fprintf(w, "  # %s\n  %s\n", e.comment, e.command)
	}
}

// wrap breaks text at spaces into lines of at most width characters.
func wrap(text string, width int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		switch {
		case line == "":
			line = word
		case len([]rune(line))+1+len([]rune(word)) <= width:
			line += " " + word
		default:
			lines = append(lines, line)
			line = word
		}
	}
	return append(lines, line)
}
