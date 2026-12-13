# Showcase GEDCOM Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add `examples/showcase.ged`, an invented English family tree that exercises every page feature, with a test that pins the facts the later GitHub Pages demo relies on.

**Architecture:** A hand-written GEDCOM 5.5.1 file plus an end-to-end test in package `main` that drives `run()` (like `main_test.go`) and a small parse check. A README in `examples/` maps features to people. No product code changes.

**Tech Stack:** Go 1.22 standard library only; GEDCOM text; browser check with the Chrome DevTools MCP.

**Spec:** `docs/superpowers/specs/2026-12-13-showcase-gedcom-design.md`

## Global Constraints

- Standard library only, no new modules.
- All data invented and English: no name, place or note taken from any private or third-party GEDCOM file.
- Founder fact text (`FACT`/`EVEN` with `TYPE Progenitors`) names only the line or house, never a person.
- `examples/showcase.ged` must be tracked (root `/*.ged` ignore does not reach `examples/`; verify with `git check-ignore`).
- Keep README, `docs/development.md` and CLAUDE.md in sync where they list fixtures.
- Do not commit; leave changes staged-ready and let the user ask for the commit.

## Review Focus

- **Year drift:** the Pages build runs with the real clock. People presumed dead only by inference (age ≥ 110, children's dates) must stay dead in 2026 and in 2040, and living people must stay living. Pin both years in the test.
- **Leak check:** with `-deceased-only -living mask` and with `-living hide`, no living person's name appears in the page.
- **Default root:** without `-root` the page opens on a person who has a family and shows a populated chart.
- **Childless / single person:** the childless couple and the person with no dates render without errors in all three views.
- **Line hierarchy:** nesting line, house and sub-house yields the expected `line N: … in …` log lines and no group is orphaned.

---

### Task 1: Showcase file with pinning test

**Files:**
- Create: `examples/showcase.ged`
- Create: `examples_test.go` (package `main`)

**Interfaces:**
- Consumes: `run(args []string, stdout, log io.Writer, currentYear int) error` (`main.go:213`), `readPage(t, path) (string, pageData)` and `pagePerson` (`main_test.go`), `gedcom.ParseFile(path) (*Document, error)` with `doc.Warnings`.
- Produces: the file path `examples/showcase.ged` used by Task 2 and the future Pages workflow.

- [ ] **Step 1: Write the failing test** `TestShowcase` subtests in `examples_test.go`, each running `run` with `showcase.ged` and `-o` into `t.TempDir()`, year 2026 unless stated:
  - `parses`: `gedcom.ParseFile` returns no error and `len(doc.Warnings) == 0`.
  - `size`: log contains `read ` and people count in the page is between 60 and 80, families ≥ 25.
  - `forms`: file text contains each of `ABT `, `BEF `, `AFT `, `BET `, ` AND `, `CHR`, `CREM`, `DIV`, `OCCU`, `CONC`, `CONT`, `HEAD` source line, and a `0 @N… NOTE` record referenced by an `INDI`.
  - `lines`: run without flags; log has at least 6 lines matching `line \d+:` and at least 3 containing ` in ` (hierarchy: ≥ 1 line, ≥ 2 houses, ≥ 1 sub-house); a white line exists (fact text contains `white`).
  - `no-person-in-fact`: for every `1 FACT`/`1 EVEN` following a `2 TYPE Progenitors`, the fact text must not contain any given name from the file's `GIVN` lines.
  - `privacy`: for years 2026 and 2040, `-deceased-only -living hide` and `-deceased-only -living mask -mask-reach all`: the set of living people (names listed in a `showcaseLiving` slice in the test, ≥ 8 names) never appears in the page; the log reports `living masked` > 0 in mask mode; at least one living founder exists (page JSON `lf` true, check by unmarshalling extra field) in mask mode.
  - `inferred-dead`: in both years the person named in a `showcaseInferred` slice (≥ 3 names) is present in `-deceased-only` output.
  - `views`: runs with `-view top-down`, `-view left-right`, `-view fan`, `-ancestors all -descendants all` all succeed.
  - `branch`: `-branch` on the person whose id is held in a `showcaseBranchRoot` constant succeeds and the log mentions a group for it.

- [ ] **Step 2: Run it to verify it fails**

Run: `go test . -run TestShowcase -v`
Expected: FAIL, file `examples/showcase.ged` not found.

- [ ] **Step 3: Write `examples/showcase.ged`** (UTF-8, `1 CHAR UTF-8`, `1 GEDC` / `2 VERS 5.5.1`, source `1 SOUR gedcom2html showcase`), 60–80 people, 8 generations (1700s to present), family surnames invented English (e.g. Ashford, Brightwell, Calloway, Dunmore, Ellery, Fairbank, Harrowgate). Draft with a throwaway script in the scratchpad, commit only the `.ged`. Blueprint the file must follow:
  - One founding couple around 1740 whose house is the root `Progenitors` group ("Stammvater" style text in English, e.g. `Progenitors of the White Line`) with `2 TYPE Progenitors`; two more top-level lines whose texts contain `Yellow` and `Green`, and one with no colour word (palette fallback). Under the White Line: two houses (`House Elmhurst`, `House Marlowe`), and under `House Elmhurst` one sub-house (`Sub-house Lantern Row`). One house under the Green line to show a second nesting.
  - Relationships: ≥ 1 remarriage (children from both marriages, so half-siblings), ≥ 1 divorce with `DATE` and ≥ 1 with `DIV Y` only, a childless couple, a person with no dates and no family, a married-in partner, a person descending from a different line through the mother (father's group wins, `br2` set), a person with several siblings in one family (≥ 5).
  - Dates: use `ABT`, `BEF`, `AFT`, `BET … AND …`, year only, full dates; `BIRT`, `CHR`, `DEAT`, `BURI`, `CREM` with `PLAC`; `OCCU`; a multi-line `NOTE` with `CONT`/`CONC`; one shared `0 @N1@ NOTE` record referenced by two people.
  - Privacy: ≥ 8 living people (no `DEAT`, born after 1940), spanning three generations; one living founder of a house (fact text names only the house); ≥ 3 people presumed dead by inference only (born ≥ 130 years ago with no death record; one with only `BURI`; one dated only through their children), all at least 20 years inside the 110-year cutoff so 2040 does not flip them.
  - Constants for the test: put the living names in `showcaseLiving`, inferred-dead names in `showcaseInferred`, and a `-branch` target id (a person without a founder fact) in `showcaseBranchRoot`, all at the top of `examples_test.go`.

- [ ] **Step 4: Run the test to verify it passes**

Run: `go test . -run TestShowcase -v && go vet ./...`
Expected: all subtests PASS, no vet output.

- [ ] **Step 5: Verify the file is tracked, not ignored**

Run: `git check-ignore -v examples/showcase.ged; echo $?`
Expected: no match, exit status 1. Then `git status --short` lists `examples/showcase.ged` and `examples_test.go`.

---

### Task 2: Feature map and doc sync

**Files:**
- Create: `examples/README.md`
- Modify: `docs/development.md` (testing/fixtures section), `CLAUDE.md` (the `internal/sample` / `testdata` paragraph), `README.md` (one sentence under "Usage" pointing to `examples/showcase.ged`)

**Interfaces:**
- Consumes: `examples/showcase.ged` ids and names from Task 1.
- Produces: the flag set the Pages build should use, stated once in `examples/README.md`.

- [ ] **Step 1: Write `examples/README.md`:** a table "Feature → where to see it" with one row per bullet of the spec's Coverage (person id and name each), and the recommended Pages command, e.g. `gedcom2html -deceased-only -living mask -mask-reach all -view fan -root <id> -title "Ashford Family" -o index.html examples/showcase.ged`. State that the family is invented.
- [ ] **Step 2: Add one line each** to `docs/development.md`, `CLAUDE.md` and `README.md` mentioning `examples/showcase.ged` as the feature-complete demo fixture covered by `examples_test.go`.
- [ ] **Step 3: Verify docs tests still pass**

Run: `go test ./... `
Expected: all pass (`TestReadmeMatchesHelp` and `TestHelpListsEveryFlagOnce` unaffected).

---

### Task 3: Browser check

**Files:** none (generated pages go to the scratchpad).

- [ ] **Step 1:** Build and render `go build -o gedcom2html . && ./gedcom2html -deceased-only -living mask -mask-reach all -o <scratchpad>/showcase.html examples/showcase.ged`, plus an unfiltered `<scratchpad>/showcase-full.html`.
- [ ] **Step 2:** Open each in the Chrome DevTools MCP and take screenshots of top-down, left-right and fan views, the legend as a tree, the details panel of the remarried person (half-siblings), the childless couple, the masked "Living person" boxes and the "Living founder" box.
- [ ] **Step 3:** Check the console for errors (`list_console_messages`), and fix the file (not the product code) if a feature is not visible; rerun Task 1 step 4.
- [ ] **Step 4:** Report what each screenshot shows; leave the working tree uncommitted for the user.

---

## Self-review

- Spec coverage: structure, dates/events, lines, privacy (Task 1 blueprint + tests); README map (Task 2); manual check (Task 3). Non-goals untouched.
- Review Focus lines map to tests: year drift and leak check → `privacy`, `inferred-dead`; default root → `views` (no `-root`); childless/no-date → `views` plus Task 3; line hierarchy → `lines`.
- Types: `showcaseLiving`, `showcaseInferred`, `showcaseBranchRoot` defined in Task 1 only.
