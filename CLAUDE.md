# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

`gedcom2html` converts a GEDCOM file into one self-contained static HTML page with an interactive family tree. Module `github.com/abrauner/gedcom2html`, MIT licensed. Pure Go standard library (go 1.22, no third-party modules) — keep it that way. The page must work offline with no external resources. User-facing docs (flags, privacy rules, page features) live in `README.md`, developer docs in `docs/development.md` (architecture, payload keys, testing), contributor rules in `CONTRIBUTING.md`; keep them in sync when adding or changing flags, payload fields or page features.

## Commands

```sh
go build -o gedcom2html .                         # build the CLI
go test ./...                                      # all tests
go test ./internal/tree -run TestName              # single test in one package
go test . -run TestName                            # tests in main_test.go (end-to-end via run())
go vet ./...
go run ./cmd/gensample -n 3000 > sample.ged        # synthetic tree for manual/browser testing
./gedcom2html -deceased-only -living mask -lang de -o out.html family.ged
goreleaser release --snapshot --clean              # local release build into dist/, publishes nothing
```

Releases: pushing a `v*` tag runs `.github/workflows/release.yml` (tests, then GoReleaser with `.goreleaser.yaml`); the tag is stamped into `main.version` (`-version` flag).

Generated `*.html` and root-level `*.ged` files are gitignored; private family files may sit in the root but must never be committed, and their names, places or people must not appear in code, tests or docs (fixtures use invented data). `internal/render/template.html` is the only tracked HTML.

## Architecture

Pipeline in `main.go` `run()` (takes args, log writer and current year so it is testable without `os.Exit`/clock):

1. **`internal/gedcom`** — tolerant line parser into a generic `Node` tree (`Document`, `Record`, `Child`, `ChildValue`, `Pointer`). `decode.go` auto-detects UTF-8/UTF-16/ANSEL/CP1252. Malformed input produces `doc.Warnings`, not errors.
2. **`internal/tree`** — `Build` turns the node tree into a `Tree` of `Person`/`Family` with pointer links. `privacy.go`: `Deceased` infers presumed-dead people (death/burial/cremation, or latest possible birth year propagated through events, marriages and children with `minParentAge`); `FilterDeceased` returns a *new* tree with living people removed (`HideLiving`) or replaced by anonymous placeholders up to `MaskReach` families away (`MaskLiving`). Privacy rule: when in doubt, a person is living, and no data of a living person (name, dates, notes, id) may reach the HTML.
3. **`internal/render`** — `buildPayload` flattens the tree into a compact, index-based JSON payload (short JSON keys like `n`, `by`, `fc`/`fs`; people and families reference each other by array index, not GEDCOM id). Groups (family lines from founder facts `FACT`/`EVEN` with `TYPE` `Stammeltern`/`Progenitors`, plus `-branch` groups) are resolved by `Groups` in `groups.go` (hierarchy, labels, colour words, hue shades); `assignBranches` marks members (`br`, `br2`, `bm`). `Render` substitutes `{{LANG}}`, `{{TITLE}}` and `{{DATA}}` into the embedded `template.html` (`//go:embed`); `encoding/json`'s HTML escaping is what keeps the data safe inside `<script>`. The page has a Content-Security-Policy (`csp` in `render.go`: no network, only the main script by SHA-256 hash, computed from the template at startup): never add inline event handlers, `eval`, external resources or a second executable script; all data inserted into markup goes through `esc()`.
4. **`template.html`** — the whole client: CSS, markup and vanilla JS in one file (~1100 lines). It contains the en/de UI strings (`en: {` / `de: {` tables), the three views (top-down `v`, left-right `h`, fan `f`), overview map, search, side panel, hash routing (`#I42`), and `localStorage` keys `gedcom2html.view` / `gedcom2html.map`. When changing payload fields in `render.go`, update the JS consumers here too.

`internal/sample` generates deterministic synthetic GEDCOM (seeded) used by tests and `cmd/gensample`. `testdata/sample.ged` is a hand-written fixture used by `main_test.go` and `render_test.go`. `examples/showcase.ged` is the invented feature-complete demo family (input for the future Pages demo), pinned by `examples_test.go`; keep it in step when adding page features.

Flags: defined in `defineFlags` (`main.go`), documented for `-h` in `helpSections` (`usage.go`), listed in the README "Flags" section; `TestHelpListsEveryFlagOnce` and `TestReadmeMatchesHelp` keep the three in line. `run(args, stdout, log, year)`: help and version go to stdout, everything else to log. Flag validation and branch resolution (`-branch`, `-branches-of`) happen in `main.go` against the already privacy-filtered tree, so branch roots must be published people. Living founders stay as placeholders carrying only `Person.Line`; `-no-lines` clears `Line` before filtering.

## Specs and planning

Planned features go through OpenSpec (`openspec/`, schema `spec-driven`): changes in `openspec/changes/<name>/` with `proposal.md`, `design.md`, `specs/`, `tasks.md`; validate with `openspec validate --strict`. Use the `openspec-*` skills to propose, apply and archive changes; current specs live in `openspec/specs/`, finished changes in `openspec/changes/archive/`.
