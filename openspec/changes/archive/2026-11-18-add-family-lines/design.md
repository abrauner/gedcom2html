# Design

## Context

See proposal.md for motivation and specs/ for the required behaviour.

Today branches come only from flags: `main.branches` turns `-branch` /
`-branches-of` into `[]render.Branch{Root, Color}`, and
`render.assignBranches` marks descendants (`br`) and married-in partners
(`bm`). Nested branches already keep their own colour, and the fan view
already draws nested outlines. Privacy filtering happens in
`tree.FilterDeceased` before rendering; `-living mask` produces anonymous
placeholders.

## Goals / Non-Goals

**Goals:**
- Reuse the existing branch pipeline; founder facts become one more source of
  `render.Branch` values.
- Compute colours and hierarchy in Go so the payload is complete for the
  later print posters.

**Non-Goals:**
- Print posters, editing facts, translating recorded names (see proposal).
- Changing the overview map.

## Decisions

### Data source: GEDCOM founder facts, not flags
Founder facts define the groups, names and default colours; flags can
override colours. New houses appear with the next export from the genealogy
program.
*Alternative*: 16 `-branch id=colour` flags plus names on the command line —
works without parser changes but duplicates the genealogy data and goes
stale.
Rejected.

### Reading (internal/tree)
`Person` gains `Line string`, set in `tree.Build`: the text of the first
`FACT`/`EVEN` on the INDI record whose `TYPE` matches
`Stammeltern`/`Progenitors` (case-insensitive, trimmed). `internal/gedcom` is
unchanged.

### Groups (internal/render, assembled in main)
`Branch` gains `Name string` and `Parent int` (index of the enclosing group,
0 = none).

1. Founders are people with `Line` who are in the published tree (deceased,
   or kept as living-founder placeholder), plus unconnected living founders
   reported by `FilterDeceased` (see Privacy), which get a legend-only group.
2. Parent group: walk up breadth-first, father first then mother; first
   founder met is the parent.
3. Order: depth-first by parent, siblings in file order.
4. Top-level colour: `-branch` flag colour → first colour word in the text
   (stem match, case-insensitive) → next palette colour not already used by
   another top-level group. White maps to a light low-saturation grey.
5. Nested colour: `-branch` flag colour → shade of parent: n siblings evenly
   over ±18° hue (±10° one level deeper), lightness unchanged, never on the
   parent's hue. Every group carries a hue band, its line's hue ±18°; deeper
   ±10° ranges are cut to that band, so sub-houses stay as close to the line
   as houses (Zum Anker 1/2 would otherwise drift towards red). Exception: a
   near-grey parent (the white line) has no usable hue, so its children are
   spread evenly over the full 360° hue circle at saturation ~0.3, lightness
   unchanged; each such house starts its own band (its hue ±18°). A group
   with a `-branch` colour starts its own band too. Emitted as `#rrggbb`.
6. Label: strip leading founder word (+ der/die/des / "of the"), normalise
   German dative ("Weißen Linie" → "Weiße Linie").

Membership: innermost group by descent; father's group wins; the other
parent's group becomes `br2` (details panel only), unless it equals the
primary group or is one of its ancestors in the hierarchy (it is then already
in the chain). Married-in partners keep `bm`.

### Shade variant: B (hue shift), narrowed
Mockups compared A (light/dark), B (hue shift), C (mixed). B was chosen with
a narrower shift than mocked up, so no house comes near another line's hue.
The Weiße Linie is light grey with a darker outline; its houses are delicate
tints spread over the full hue circle at low saturation (pearl, ice blue,
sand, lilac …), since grey has no hue to shift around.

### Two-line descent: father's line
People descending from two lines through marriages between them take the
father's group colour; the details panel names both. *Alternative*: split colour / striped boxes — more visual noise,
rejected.

### Flags (main.go)
- Founder groups on whenever facts exist; `-no-lines` turns them off.
- `-branch id=colour` on a founder overrides that group's colour (beats the
  colour word); houses shade from it. `-branch id` without colour on a
  founder is a no-op.
- `-branch` on a non-founder and `-branches-of` add groups as today, joining
  the hierarchy by descent, named after the person.
- Log line per group: `line 3: Stammhaus Lindenhof (I12) #8a9fd6 in Weiße Linie`.

### Payload
`branches[]` entries gain `name` and `parent` (1-based, omitted for top
level); the founder index is omitted for a group whose founder has no box. People keep `br`/`bm`, gain optional `br2`. A living founder's
placeholder gains `lf: true`.

### Frames: outline following generation rows
For each group with members in the current layout: per generation row take
leftmost and rightmost member box (partners included) and draw one stepped
outline, padded a few pixels; nested groups get less padding so they sit
inside the parent's frame. Name on the top edge at the founder's row.
Non-scaling stroke in group colour, like fan outlines. Separate runs in one
row (interleaving through marriages) get separate outlines.
*Alternative*: bounding rectangle per group — simpler, but rectangles overlap
where houses sit side by side through cousins and cross-house marriages.
Rejected.

### Privacy
A living founder is treated like any other living person, except the box
stays:
- `-living mask`: anonymous placeholder as today; group keeps label, colour,
  frame; legend links to the placeholder.
- `-living hide`: `tree.FilterDeceased` reads `Person.Line` and keeps a living
  founder as placeholder in their parents' family; the founder's own families
  are kept only where they hold a deceased person (like mask reach 1, limited
  to the founder).
- The placeholder copies only `Line` from the founder's record (today's
  placeholder is an empty `&Person{Masked: true}`); render derives the label
  and `lf` from it. Nothing else of the record is copied.
- `-no-lines`: `main` clears `Person.Line` on all people before
  `FilterDeceased`, so no living founder is kept and hide mode behaves as
  today.
- Hide mode, unconnected founder: if neither the parents' family nor any own
  family holds a published person, the placeholder is dropped like any
  unconnected placeholder. `FilterDeceased` reports such founders (only
  `Line` and the parent-group founder found by the upward walk on the
  unfiltered tree, pointing into the filtered tree, or none). The group stays
  in `branches[]` without a founder index (legend entry with swatch and name,
  no link, no frame, no members), and a log line says so.
- Masked placeholders carry `br`/`bm` of the house they sit in (no `br2`):
  their position already shows it, and frames have no holes.

## Risks / Trade-offs

- [Fact text naming a living person would be published as label] → README
  states the fact text must name only the line or house; label is the only
  text taken from a living founder.
- [Colour-word matching hits an unintended word] → only the first colour word
  counts, stems are a fixed list; `-branch id=colour` overrides.
- [Many sibling houses make ±18° shades hard to tell apart] → frames and
  labels carry the distinction; accept.
- [Stepped outlines get complex with heavy interleaving] → one outline per
  contiguous run; builder may simplify corner rendering.

## Migration Plan

No data migration. Pages without founder facts render as before; existing
`-branch`/`-branches-of` usage keeps working. Rollback: `-no-lines`.

## Open Questions

Left to the builder, within the rules above:
- Exact base colour values and shade formula.
- Frame padding, label font size, behaviour when a label does not fit.
- Whether the stepped outline is drawn as one path with rounded corners.
