# gedcom2html

[![CI](https://github.com/abrauner/gedcom2html/actions/workflows/ci.yml/badge.svg)](https://github.com/abrauner/gedcom2html/actions/workflows/ci.yml)

Turns a GEDCOM file into **one self-contained, static HTML page** with an
interactive family tree. No server, no external resources, no dependencies
beyond the Go standard library. Built for trees of a few thousand people.

**Live demo:** <https://abrauner.github.io/gedcom2html/> shows the invented
family from [`examples/showcase.ged`](examples/README.md), rebuilt with every
release (a [second page](https://abrauner.github.io/gedcom2html/masked.html)
shows the privacy filter).

The page can be opened straight from disk or put on any web host. With
`-deceased-only` it contains no data of living people, so it can be shared
publicly.

## Installation

**Download:** pick the archive for your system from the
[releases](https://github.com/abrauner/gedcom2html/releases) (Linux, macOS
and Windows, each for Intel/AMD and ARM), unpack it and run `gedcom2html`
from a terminal. `checksums.txt` lists the SHA-256 sums of all archives;
see [SECURITY.md](SECURITY.md#verifying-downloads) for verifying a download.

The binaries are not signed. On macOS, remove the quarantine flag once
before the first run: `xattr -d com.apple.quarantine gedcom2html`. On
Windows, SmartScreen may ask for confirmation.

**With Go** 1.22 or later:

```sh
go install github.com/abrauner/gedcom2html@latest
```

or from a clone of this repository:

```sh
go build -o gedcom2html .
```

## Usage

```sh
gedcom2html family.ged                        # writes family.html
gedcom2html -deceased-only -o public.html family.ged
gedcom2html -deceased-only -living mask -lang de -view fan -root I1 family.ged
```

`gedcom2html -h` shows all flags with their defaults and a few examples.

## Flags

### Output

| Flag | Meaning |
| --- | --- |
| `-o file` | File to write the page to (default: input name with `.html`) |
| `-title text` | Title shown above the chart and in the browser tab (default: "Family Tree", with -lang de "Stammbaum") |
| `-lang en\|de` | Language of the page: English or German. Names, places and family line names from the file are not translated (default: en) |

### Privacy

See [Privacy filter](#privacy-filter) for how living people are recognised.

| Flag | Meaning |
| --- | --- |
| `-deceased-only` | Publish only people who are presumably dead: with a recorded death, burial or cremation, or born at least `-max-age` years ago; the birth year may also be inferred from marriages and children. Everybody else counts as living and is left out or masked, see `-living` |
| `-living hide\|mask` | With `-deceased-only`: `hide` removes living people; `mask` keeps those who connect deceased relatives as empty "Living person" boxes, see `-mask-reach`. Without `-deceased-only` it has no effect and prints a warning (default: hide) |
| `-mask-reach n\|all` | With `-deceased-only -living mask`: how far from a deceased relative living people are still shown as placeholders, counted in families. `1`: only living people in a family with a deceased person; `2`: also their own partners and children, or the parents of a living in-law, so that a later marriage of a living person stays visible; each further step adds one family; `all`: everybody connected to a deceased person. An error without `-deceased-only -living mask` (default: 2) |
| `-max-age years` | With `-deceased-only`: people born at least this many years ago count as deceased. Values below 100 print a warning; without `-deceased-only` it has no effect and prints a warning (default: 110) |
| `-no-notes` | Leave out all notes; they are free text and may mention living people |

### What is shown first

Visitors can change all of these on the page.

| Flag | Meaning |
| --- | --- |
| `-root id` | GEDCOM id of the person shown first, e.g. `I42`; shown as "Reference" in the details of a person (default: first person with a family) |
| `-view top-down\|left-right\|fan` | Chart shown first; left-right suits very wide generations. A view chosen in the browser is remembered and wins (default: top-down) |
| `-ancestors n\|all` | Generations of ancestors shown first: 0 (none) to 10, or `all` (default: 4) |
| `-descendants n\|all` | Generations of descendants shown first: 1 to 10, or `all` (default: 3) |

### Colours and family lines

See [Coloured branches](#coloured-branches) and [Family lines](#family-lines-from-the-gedcom).

| Flag | Meaning |
| --- | --- |
| `-branch id[=colour]` | Colour a person and all descendants as a branch, e.g. `-branch I4=#d1495b` or `-branch I4=teal`; `colour` is `#rgb`, `#rrggbb` or a CSS colour name, without it a palette colour is used. On a founder of a family line it only sets the colour of that line or house, which beats the colour word; without a colour it changes nothing there. May be repeated |
| `-branches-of id` | Give every child of this person who has descendants a branch of its own colour. May be repeated |
| `-no-lines` | Ignore founder facts (`FACT` or `EVEN` with `TYPE` `Stammeltern` or `Progenitors`); only `-branch` / `-branches-of` colour the tree |

### Other

| Flag | Meaning |
| --- | --- |
| `-version` | Print the version and exit |
| `-h` | Print the help with all flags and examples and exit (also `-help`) |

Errors in the command line are reported with a pointer to `-h` and exit
status 1; `-h` itself writes to standard output and exits with status 0.

## Coloured branches

```sh
# the children of I1 become the roots of the branches, colours are picked automatically
gedcom2html -branches-of I1 family.ged

# choose roots and colours yourself
gedcom2html -branch I4=#d1495b -branch I5=#2e86ab -branch I6=seagreen -branch I8 family.ged
```

A branch is a person with all descendants. Members are filled in the branch
colour; partners who married into a branch get its colour as outline only.
If one branch root descends from another, the inner branch sits inside the
outer one and its members take the inner colour. Colours are `#rgb`,
`#rrggbb` or CSS colour names; without a colour a top-level branch takes the
next unused one from a built-in palette, an inner branch a shade of the outer
branch's colour. The page shows a legend, the
overview map uses the same colours, and the details of each person name the
branch. The id to use is shown as "Reference" in the details of a person.

## Family lines from the GEDCOM

Families that divide their descendants into lines and houses can record
this in the GEDCOM itself, as a fact on each founder:

```
1 FACT Stammvater der Weißen Linie
2 TYPE Stammeltern
1 FACT Stammhaus Lindenhof
2 TYPE Stammeltern
```

Any `FACT` or `EVEN` with `TYPE` `Stammeltern` or `Progenitors` (any case)
makes the person the founder of a group; only the first such fact counts.
The page then shows these groups without any flags:

- **Hierarchy**: a group whose founder descends from another founder sits
  inside that group (line → house → sub-house). Everybody belongs to the
  innermost group they descend from; if father and mother come from
  different groups, the father's wins and the details panel names the
  other one as well.
- **Names**: the fact text without a leading founder word and article
  ("Stammvater der Weißen Linie" → "Weiße Linie"). Other texts, such as
  "Stammhaus Lindenhof", are shown as recorded, also on an English page.
- **Colours**: a top-level line takes the colour of `-branch id=colour` on
  its founder, else a colour word in the fact text (gelb/yellow,
  weiß/white, rot/red, grün/green, blau/blue, braun/brown, schwarz/black,
  orange, lila/violett/purple, grau/grey, inflections included), else an
  unused palette colour. White becomes a light grey. Houses and their
  sub-houses are shades of their line within ±18° of its hue, so they never
  drift into another line's colour; houses of the white line are light
  tints of all hues.
- **Page**: the legend is a small tree of all groups, each group gets an
  outline with its name in the top-down and left-right views, the fan view
  labels a group at its founder, and the details panel shows the full chain
  ("Line: Weiße Linie · Stammhaus Lindenhof").

`-branch` and `-branches-of` on people who are not founders add further
groups, which join the hierarchy by descent and are named after the person.
The tool logs one line per group, e.g.
`line 3: Stammhaus Lindenhof (I12) #8a9fd6 in Weiße Linie`.

A living founder stays on the page as an anonymous "Living founder" box
(with `-living hide` as well as `mask`) so the group keeps its place; the
group name is the only thing taken from that person's record. **The fact
text must therefore name only the line or house, never the person.** If no
published person connects to a living founder, the group is listed in the
legend only.

## The page

- Hourglass chart around one person: ancestors above, descendants (with
  partners) below. Click anyone to re-centre the chart on them.
- Siblings stand beside the selected person; half-siblings are drawn below
  the other partner of the shared parent.
- Number of generations is selectable per direction, up to "all".
- Three views of the same data, switchable in the page (the choice is
  remembered by the browser):
  - **Top-down**: the classic chart, best for a few generations.
  - **Left to right**: one line per person, generations as columns. A
    generation of several hundred people becomes a list to scroll through
    instead of a row hundreds of thousands of pixels wide.
  - **Fan**: the selected person in the centre, descendants in rings below,
    ancestors in rings above (father's side left, mother's side right);
    the whole tree in one picture, every name readable when zoomed in.
    Each person is a framed slice; coloured branches get an outline that
    follows their shape and stays visible at every zoom level.
- Coloured branches and family lines: a legend (as a tree for nested
  lines), outlines with names around each group, and the group in the
  details of every person.
- Branches fold: the round button on a person hides or shows their
  descendants, also beyond the chosen number of generations.
- Drag to pan, wheel or pinch to zoom, "Fit" to see the whole chart.
- An overview map in the corner shows the whole chart and the part
  currently on screen. Click or drag in it to move around, drag its top
  left corner to resize it, close it with the cross. Size and visibility
  are remembered by the browser.
- Side panel with all details of the selected person and links to parents,
  siblings, half-siblings, partners and children.
- Search over all names and birth/death years.
- Every person has a link (`page.html#I42`), so browser history works.
- English or German interface (`-lang`), light and dark mode following the
  system setting.

The page needs a current browser (Chrome/Edge 111+, Firefox 113+,
Safari 16.2+).

## Privacy filter

With `-deceased-only` a person is published only if

- the file records a death, burial or cremation (a bare `1 DEAT Y` counts), or
- the person must have been born at least `-max-age` years ago. The latest
  possible birth year comes from the person's own dated events, from
  marriage dates, and from children (a parent is assumed to be at least 12
  years older than a child), followed up through all generations.

Everyone else is treated as living — when in doubt, the person is protected.
Open-ended dates such as `AFT 1900` and record change dates prove nothing.

Living people never reach the HTML file: not their names, dates, notes or
ids. Marriage and divorce details are dropped as well when one partner is
living. In `mask` mode a living person appears only as an empty "Living
person" box, and branches consisting solely of living people are removed.
A living founder of a family line is kept as an anonymous box in both
modes; see [Family lines](#family-lines-from-the-gedcom).

Notes of deceased people are free text and may mention living relatives;
use `-no-notes` if that is a concern.

The page itself never contacts the network: a Content-Security-Policy in the
page forbids all requests and allows no script but its own, so even crafted
content in a GEDCOM file cannot run code or send data anywhere. Security and
privacy problems can be reported privately, see [SECURITY.md](SECURITY.md).

## GEDCOM support

GEDCOM 5.5, 5.5.1 and 7.0 and common vendor dialects. Encodings: UTF-8,
UTF-16 (with or without BOM), ANSEL and Windows-1252/ANSI, detected
automatically. The reader is tolerant: any line ending, indented lines,
broken continuation lines, skipped levels, dangling or one-sided family
links are repaired or skipped with a warning instead of aborting.

## Development

```sh
go test ./...
go run ./cmd/gensample -n 3000 > sample.ged   # synthetic tree for trying things out
# examples/showcase.ged is an invented family that uses every feature, see examples/README.md
```

See the [developer guide](docs/development.md) for the architecture, the
page data format and testing, and [CONTRIBUTING.md](CONTRIBUTING.md) for how
to contribute.

## License

[MIT](LICENSE)
