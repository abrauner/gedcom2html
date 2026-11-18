# Proposal

## Why

Some families organise their descendants into coloured lines (for example
Gelbe, Weiße, Rote, Grüne Linie) and, inside them, houses ("Stammhäuser")
that may again have sub-houses (Zum Anker with Zum Anker 1 and 2). Genealogy
programs can record this as a custom fact on each founder:

```
1 FACT Stammvater der Weißen Linie
2 TYPE Stammeltern
1 FACT Stammhaus Lindenhof
2 TYPE Stammeltern
```

Today the page can only colour branches from hand-written `-branch` /
`-branches-of` flags, which duplicate the genealogy program's data and go
stale with the next export. The page should show the line → house → sub-house structure straight
from the GEDCOM. The same data will later drive the printed posters, so it has
to be correct in the page payload, not only in the drawing. The tool is also
meant for other families and English users, so the fact type must be
recognised in German and English.

## What Changes

- Read founder facts (`FACT` or `EVEN` with `TYPE` `Stammeltern` or
  `Progenitors`, case-insensitive, trimmed) from INDI records.
- Build a group hierarchy (line → house → sub-house) by descent; each person
  belongs to the innermost group, the father's group winning over the
  mother's; a second group reached through the other parent is recorded too.
- Colours: top-level lines take their colour from a `-branch` flag, else from
  a colour word in the fact text (German and English, inflections included),
  else the palette; houses are shades of their line within a narrow hue range
  so no house drifts into another line's colour; the near-grey white line's
  houses are light tints spread over the whole colour wheel instead.
- Labels from the fact text with the founder word removed and the German
  dative normalised ("Stammvater der Weißen Linie" → "Weiße Linie").
- Page: legend as a small tree, full line chain in the details panel, stepped
  outlines with the group name around each group in top-down and left-right
  views, name labels in the fan view.
- Living founders stay as anonymous "living founder" placeholders (in both
  `-living hide` and `-living mask`) so their group does not disappear; only
  the group label is published.
- New flag `-no-lines` to ignore founder facts. `-branch id=colour` on a
  founder overrides that group's colour. `-branch`/`-branches-of` on
  non-founders still add groups, which join the hierarchy by descent.
- One log line per group; README gains flag rows and a section "Family lines
  from the GEDCOM".

Non-goals: print posters (separate change building on this), editing or
creating facts (the GEDCOM is the single source), translating recorded names
("Stammhaus Lindenhof" stays German on an English page).

## Capabilities

### New Capabilities
- `family-lines`: detecting family lines and houses from founder facts,
  building the hierarchy, membership, colours, labels, related flags, the page
  payload and the privacy treatment of living founders.
- `family-line-display`: how the groups appear on the page: legend tree,
  details panel, group frames in all three views, living-founder boxes.

### Modified Capabilities
<!-- None: no specs exist yet under openspec/specs/. -->

## Impact

- `internal/tree`: `Person.Line`, read from INDI founder facts in `Build`
  (no change to `internal/gedcom`); `FilterDeceased` keeps living founders as
  placeholders in hide mode.
- `internal/render`: `Branch` gains `Name`, `Parent`; hierarchy, colour words,
  shades, labels, `br2`, `lf`; `template.html` legend, details panel, frames.
- `main.go`: `-no-lines`, group assembly from facts and flags, log lines.
- `README.md`: flags and new section.
- No new dependencies.
