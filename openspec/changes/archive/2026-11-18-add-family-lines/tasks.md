# Tasks

## 1. Reading founder facts

- [x] 1.1 Add `Person.Line` and, in `tree.Build`, parse the first `FACT`/`EVEN` with `TYPE` `Stammeltern`/`Progenitors` (case-insensitive, trimmed) on INDI records; verify with tests for both type names, case, `EVEN`, missing and other `TYPE`

## 2. Privacy for living founders

- [x] 2.1 In `tree.FilterDeceased` hide mode, keep a living founder as placeholder in their parents' family and keep the founder's own families only where they hold a deceased person; the placeholder copies only `Line`; an unconnected founder is dropped and reported (`Line` + parent-group founder) for a legend-only group; `main` clears `Line` before filtering when `-no-lines` is set; verify with tests that the placeholder is kept and no other living person is, the unconnected case is reported, and `-no-lines` keeps no living founder
- [x] 2.2 Ensure placeholders carry no name, dates, sex, id or notes in both hide and mask mode; verify with a test on the rendered payload

## 3. Groups, colours and labels (internal/render)

- [x] 3.1 Extend `Branch` with `Name` and `Parent`; build hierarchy (BFS upward, father first) and depth-first order; verify with hierarchy and ordering tests (line → house → sub-house, Zum Anker 1/2)
- [x] 3.2 Membership: innermost group, father wins, `br2` for the other parent's group unless it is the primary group or one of its ancestors, `bm` unchanged; masked placeholders get `br`/`bm` without `br2`; verify with tests incl. a white × green descendant and a Lindenhof × Weiße Linie descendant (no `br2`)
- [x] 3.3 Colour words (German/English stems, inflections) and base colours legible on both themes, white as light low-saturation grey; verify with tests for "Weißen", "Gelbe", "Roten", "Grünen", English words, no-word fallback to the next unused palette colour
- [x] 3.4 House shades: ±18° hue (±10° deeper, cut to the line's ±18° band so sub-houses stay inline), lightness kept; children of a near-grey parent (white line) spread over the full 360° hue circle at saturation ~0.3; `#rrggbb` output; verify with tests that shades stay within range and are distinct, incl. white-line houses and sub-houses at the band edge (Zum Anker 1/2)
- [x] 3.5 Flag precedence: `-branch id=colour` on a founder overrides line and house colour, houses shade from it; `-branch id` without colour on a founder is a no-op; verify with tests
- [x] 3.6 Label cleanup (founder words, der/die/des, "of the", dative normalisation); verify with tests for "Stammvater der Weißen Linie" → "Weiße Linie" and unchanged house names
- [x] 3.7 Payload: `branches[].name`, `parent` (1-based, omitted at top), `br2`, `lf: true` on living-founder placeholders, founder index omitted for legend-only groups; verify with payload tests

## 4. Flags and logging (main.go, README)

- [x] 4.1 Assemble groups from founder facts plus `-branch`/`-branches-of` (non-founder groups join by descent, named after the person); add `-no-lines`; verify with main tests that `-no-lines` disables fact groups and flag groups still work
- [x] 4.2 Log one line per group (`line 3: Stammhaus Lindenhof (I12) #8a9fd6 in Weiße Linie`); verify with a main test on log output and flag errors
- [x] 4.3 README: flag table rows for `-no-lines` and `-branch` precedence, section "Family lines from the GEDCOM" incl. the rule that fact text must name only the line or house; verify by reading the rendered README

## 5. Page (template.html)

- [x] 5.1 Legend as indented tree with swatch, name and link to founder/placeholder (no link for legend-only groups); verify in the browser with a synthetic test file
- [x] 5.2 Details panel: full chain ("Linie: … · …" / "Line: …") and "auch:"/"also:" for `br2`; verify in the browser in both languages
- [x] 5.3 Stepped frames in top-down and left-right views (per-row runs, nested padding, name at founder row, non-scaling stroke); verify in the browser that nested frames sit inside parents and interleaved runs get separate outlines
- [x] 5.4 Fan view: group name label at the founder's slice where it fits; verify in the browser
- [x] 5.5 Living-founder box text "Living founder"/"Stammeltern, lebend" plus group label; verify in the browser with a synthetic living founder in hide and mask mode

## 6. Integration check

- [x] 6.1 Run `go test ./...` and `go vet ./...`; verify all pass
- [x] 6.2 Generate the page from a real family file locally (never published) and check legend tree, frames in all three views, and legibility of the white line in light and dark theme

## Workflow follow-up

- Archive the change after implementation and review.
