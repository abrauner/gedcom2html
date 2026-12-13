# Showcase GEDCOM: design

## Intent

One invented, English GEDCOM file that exercises every feature of the page.
Later a GitHub Pages workflow builds a live demo from it on every release or
push. It doubles as a regression fixture: a test pins the facts the demo
relies on.

## Goals

- Every page feature has a person or family that demonstrates it.
- Readable, stable, hand-written text; a reader can follow it in an editor.
- 100 % invented data (names, places, notes), safe to publish.

## Non-goals

- The Pages workflow itself (separate change).
- Bulk or performance testing (`cmd/gensample` does that).
- Replacing `testdata/sample.ged`, the small unit-test fixture.

## Constraints

- Pure standard library; no new dependencies.
- No real family names or places from private files (see CLAUDE.md).
- Fact text of line founders names only the line, never the person.
- The root `/*.ged` ignore rule does not cover `examples/`, so the file is
  tracked.

## Approaches

1. **Hand-written file, committed as is** (chosen). Stable, reviewable,
   guarantees every feature is present.
2. Extend `cmd/gensample` with a "showcase" mode. Rejected: more code to
   maintain, and generated text is harder to read and to keep deliberate.
3. Reuse random `gensample` output. Rejected: cannot guarantee features.

The file is drafted with a throwaway script; only the `.ged` is committed.

## Design

- `examples/showcase.ged` and `examples/README.md` (feature to person map and
  the flags for the Pages build).
- About 70 people, 8 generations (1700s to present), invented English names
  and places.
- Coverage:
  - Structure: siblings, half-siblings, remarriage, divorce with and without
    date, childless couples, a person with no dates, a married-in partner, a
    person reachable only via the mother.
  - Dates and events: exact, ABT, BEF/AFT, BET..AND, year only; birth,
    christening, death, burial, cremation with places; occupations; multi-line
    notes, a shared NOTE record.
  - Lines: nested `Progenitors` hierarchy (line, house, sub-house), colour
    words, a white line, a house without colour word, a branch target for
    `-branch`.
  - Privacy: living people, a living founder, people presumed dead only by
    inference (age, burial only, children's dates).
- Test: parse and build the file, assert no warnings and the key facts.
- Manual check: render in all three views.

## Left to the builder

Exact people and dates, ids, place names, wording of notes.
