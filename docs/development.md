# Developer guide

This guide is for people who want to change gedcom2html. For using the tool,
see the [README](../README.md).

## Requirements

- Go 1.22 or later. There are no third-party modules, and there must not be:
  the project uses the Go standard library only.
- A current browser for checking the page (it uses CSS `color-mix()`, so
  Chrome/Edge 111+, Firefox 113+ or Safari 16.2+).

## Everyday commands

```sh
go build -o gedcom2html .                       # build the CLI
go test ./...                                    # all tests
go test ./internal/tree -run TestFilterMask      # one test in one package
go test . -run TestRunBranches                   # end-to-end tests in main_test.go
go test -cover ./...                             # coverage per package
go vet ./...
gofmt -l .                                       # must print nothing
go run ./cmd/gensample -n 3000 > sample.ged      # synthetic tree for manual testing
./gedcom2html -deceased-only -living mask -lang de -o out.html sample.ged
```

Generated `*.html` files and `*.ged` files in the repository root are
ignored by git, so you can keep private test files there. Never commit a real
family file or a page generated from one.

## Repository layout

| Path | Contents |
| --- | --- |
| `main.go` | CLI: flag definitions (`defineFlags`), validation, the pipeline in `run()` |
| `usage.go` | Help text: flag documentation by section, defaults, examples |
| `internal/gedcom` | Tolerant GEDCOM reader: encodings (`decode.go`) and line parser (`parse.go`) |
| `internal/tree` | Family model (`model.go`), date helpers (`dates.go`), privacy filter (`privacy.go`) |
| `internal/render` | Page data (`render.go`), family lines and colours (`groups.go`, `colors.go`), the page itself (`template.html`) |
| `internal/sample` | Deterministic synthetic GEDCOM generator for tests and benchmarks |
| `cmd/gensample` | CLI around `internal/sample` |
| `testdata/sample.ged` | Small hand-written fixture with invented people |
| `examples/showcase.ged` | Invented 88-person family that uses every page feature (the demo input); `examples/README.md` says where to see what |
| `.goreleaser.yaml`, `.github/workflows/` | Release configuration, CI and release workflows |
| `openspec/` | Specifications (`specs/`) and archived feature changes (`changes/archive/`) |

## Command-line flags

A flag is documented in three places that tests keep together:

1. `defineFlags` in `main.go` defines it with its default value.
2. `helpSections` in `usage.go` puts it in a section of the help with a
   placeholder (`-lang en|de`), an explanation and, only for computed
   defaults, a default text. Fixed defaults are read from the definition.
   `TestHelpListsEveryFlagOnce` fails when a defined flag is missing from the
   help or listed twice.
3. The README "Flags" section has one table row per flag under the same
   section heading. `TestReadmeMatchesHelp` fails when a row, its section,
   placeholder or default does not match the help; the README text itself
   may say more than the help.

`-h` prints the help to standard output and exits with status 0, unlike
Go's default flag handling (standard error, status 1); the flag package's own
output is switched off. Errors in the command
line return an error ending in `Run "gedcom2html -h" for help.`; value
errors name the allowed values. Flags that only work with `-deceased-only`
print a warning without it.

## Pipeline

`run(args, stdout, log, currentYear)` in `main.go` does everything and takes
the output writers and the current year as parameters, so tests can call it
without a clock or `os.Exit`. Only help and version go to `stdout`.

1. **Read** – `gedcom.ParseFile` detects the encoding (UTF-8, UTF-16 with or
   without BOM, ANSEL, Windows-1252), splits lines and builds a generic tree
   of `Node`s (`Document`, `Record`, `Child`, `ChildValue`, `Pointer`).
   Malformed input is repaired or skipped and reported in `doc.Warnings`;
   only unreadable files are errors.
2. **Build** – `tree.Build` turns records into `Person` and `Family` values
   linked by pointers. Links stated on only one side (FAM or INDI) are
   repaired. `Person.Line` holds the text of a founder fact (see below).
3. **Filter** (with `-deceased-only`) – `tree.FilterDeceased` returns a *new*
   tree; the input is never modified.
4. **Groups** – `render.Groups` resolves coloured groups from founder facts
   and the `-branch` / `-branches-of` flags; `main` logs one line per group.
5. **Render** – `render.Render` builds the JSON payload and substitutes it
   into the embedded `template.html`.

## Privacy filter

`tree.Deceased` decides who is presumed dead: a recorded death, burial or
cremation, or a latest possible birth year at least `MaxAge` years ago. The
latest possible birth year comes from the person's own dated events (except
open-ended ones like `AFT` and record change dates), from marriages
(`minParentAge` = 12 years before), and from children, propagated upwards
through all generations. Everybody else is living.

`tree.FilterDeceased` then copies deceased people with all details and
replaces living people by empty placeholders (`Person{Masked: true}`):

- `HideLiving` drops placeholders again, except living founders (below).
- `MaskLiving` keeps placeholders up to `MaskReach` families away from a
  deceased person.
- Marriage and divorce details are dropped when a partner is living.
- A living founder keeps only `Line`; if no published person connects to
  them, they are listed in `Tree.LostFounders` instead.

**Invariant:** nothing of a living person except their position in the tree
reaches the page. `render.buildPayload` emits only `l`, `fc`, `fs` and group
marks for a placeholder. Tests in `internal/tree` and `internal/render`
check this with hostile data; keep them passing and extend them when you add
payload fields.

## Page security

GEDCOM files are untrusted input: they may come from other people. The page
is protected in three layers, and changes must keep all of them:

1. The data is a JSON `<script type="application/json">` element, read with
   `JSON.parse`; `encoding/json` escapes `<`, `>` and `&`, so content cannot
   end the element.
2. The JavaScript passes every text from the data through `esc()` before it
   goes into markup (`innerHTML`), and puts colours only into `style`
   attributes after Go has validated them (`ValidColor`, palette, shades).
   Never add inline event handlers (`onclick="…"`) or `eval`-like calls.
3. A Content-Security-Policy (`csp` in `render.go`) allows no network access
   (`default-src 'none'`) and only the page's own script, identified by its
   SHA-256 hash. The hash is computed from `template.html` when the program
   starts, so editing the script needs no manual update; a test checks the
   policy and that the page has exactly one executable script.

Tests render hostile names, places and notes (`TestRenderEscapesHostileContent`)
and check the template for external references.

## Family lines and groups

A `FACT` or `EVEN` whose `TYPE` is `Stammeltern` or `Progenitors` makes its
person the founder of a group. `render.Groups` (in `groups.go`):

- finds each group's parent group by walking up from the founder,
  breadth-first, father before mother (`tree.FounderAbove`);
- orders groups depth-first, siblings in file order;
- labels groups from the fact text (`Label`: strips a leading founder word
  and article, normalises the German genitive "der Weißen Linie" →
  "Weiße Linie");
- colours top-level groups from a `-branch` colour, a colour word in the
  text (`colorWord`, German and English stems with inflections), or the
  next unused palette colour;
- shades nested groups around the parent's hue (`shades`): ±18° for houses,
  ±10° further down, never leaving the line's ±18° band. Near-grey lines
  (white) spread their houses over the whole hue circle instead.

`assignBranches` in `render.go` then marks people: `br` is the innermost
group by descent (the father's wins), `br2` a different group reached
through the mother (not for placeholders), `bm` a partner who married into a
group.

## Page data

The page receives one JSON object in `<script id="data">`. Keys are short to
keep large trees small; people and families refer to each other by array
index, never by GEDCOM id.

| Key | Meaning |
| --- | --- |
| `lang` | UI language, `en` or `de` |
| `root` | index of the person shown first |
| `deceasedOnly` | show the "living people hidden" note |
| `view` | initial view: `v` top-down, `h` left-right, `f` fan |
| `anc`, `desc` | initial generations (99 = all, `anc` 0 = none) |
| `people[]` | `id` GEDCOM id, `n` name, `g` given, `s` surname, `x` sex, `b`/`bp` birth date/place, `c`/`cp` christening, `d`/`dp` death, `u`/`up` burial, `by`/`dy` display years, `dd` dead without details, `o` occupation, `nt` notes, `fc`/`fs` families as child/partner, `l` living placeholder, `br` group, `bm` married into group, `br2` second group, `lf` living founder |
| `fams[]` | `h` husband, `w` wife (−1 if none), `c` children, `m`/`mp` marriage date/place, `dv` divorce date, `dvd` divorced without date |
| `branches[]` | `root` founder index (missing for a group without founder box), `color`, `name`, `parent` (1-based, missing at top level) |

`encoding/json` escapes `<`, `>` and `&`, which keeps the data from breaking
out of the `<script>` element. When you add or rename a key, update both
`render.go` and the JavaScript consumers in `template.html`.

## The page (`template.html`)

One file with CSS, markup and plain JavaScript (no frameworks, no build
step). `Render` replaces `{{LANG}}`, `{{TITLE}}` and `{{DATA}}`. The script is
divided by `/* ---------- name ---------- */` comments:

- **static texts** – the `I18N` table (`en`, `de`), legend, controls;
- **layout** – the hourglass chart in (s, g) coordinates shared by the
  top-down and left-right views, group frames (`frames()`), and the fan
  chart (`layoutFan`);
- **overview map**, **pan & zoom**, **details** (side panel), **people
  index** (search), **navigation** (hash routing `#I42`, placeholders as
  `#~index`, and the `localStorage` keys `gedcom2html.view` and
  `gedcom2html.map`).

### Adding a UI language

1. Add a table to `I18N` in `template.html` with the same keys as `en`
   (a test checks that all tables have the same keys).
2. Accept the code in `main.go` (`-lang` validation) and in `render.Render`
   (fallback and default title).
3. Mention it in the README.

## Tests

- `internal/gedcom`: encodings and malformed input.
- `internal/tree`: building, date bounds, presumed death, privacy filter,
  founder facts.
- `internal/render`: payload, escaping, privacy of placeholders, groups,
  colours, labels, template checks.
- `main_test.go`: end-to-end runs of `run()` with temporary files, flag
  errors, log output, and a 3000-person synthetic tree;
  `BenchmarkConvert3000` measures a full conversion.
- `examples_test.go`: `examples/showcase.ged` parses without warnings, keeps its
  lines, living and presumed-dead people, and leaks nobody under the privacy
  filter in 2026 and 2040.
- `cmd/gensample`: output is valid GEDCOM.

The JavaScript has no automated tests. After changing the page, check it in
a browser with `cmd/gensample` output: all three views, both languages,
light and dark mode (`prefers-color-scheme`), `-living hide` and `mask`.

CI (`.github/workflows/ci.yml`) runs the format check, `go vet` and the tests
with coverage on every push and pull request; see [Releasing](#releasing) for
the release workflow.

## Releasing

Releases are built by [GoReleaser](https://goreleaser.com) (open source, MIT)
from `.goreleaser.yaml`: static binaries for Linux, macOS and Windows on
amd64 and arm64, packed as `.tar.gz` (`.zip` for Windows) with README and
LICENSE, plus `checksums.txt` and release notes from the commit messages.
The version is stamped into `main.version` and shown by `-version`.

```sh
goreleaser check                       # validate the configuration
goreleaser release --snapshot --clean  # build everything into dist/ without publishing
git tag v1.2.3 && git push origin v1.2.3
```

Pushing a `v*` tag starts `.github/workflows/release.yml`: it runs the
format check, vet and tests, then GoReleaser builds and publishes the GitHub
release, and the archives get signed build provenance (public repositories
only; verify with `gh attestation verify`). Commit messages starting with
`docs:`, `test:` or `ci:` are left out of the release notes.

Two more jobs follow the release in the same workflow (a separate one would not
start, because events caused by `GITHUB_TOKEN` trigger no workflows):

- `demo` downloads the `linux_amd64` archive of the new release, checks it
  against `checksums.txt` and runs `.github/scripts/build-demo.sh` with it on
  `examples/showcase.ged`. The script writes `site/index.html` and
  `site/masked.html` and, with `CHROME` set, one screenshot per view. The
  screenshots are uploaded as release assets and appended to the release notes
  as a `## Screenshots` section (an earlier section is replaced on a re-run),
  and `site/` becomes the Pages artifact.
- `deploy` publishes that artifact with `actions/deploy-pages`. Every release
  replaces the site, so it always shows the latest version. The repository
  needs Settings > Pages > Source: GitHub Actions once.

A failure in these jobs leaves the already published release as it is. To try
the script locally: `CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
.github/scripts/build-demo.sh ./gedcom2html /tmp/demo`.

Supply chain: workflow actions are pinned to commit hashes (the version is in
a comment) and updated by Dependabot (`.github/dependabot.yml`); GoReleaser
itself is pinned to an exact version in the workflow. The release job builds
without the shared Go cache. A repository ruleset lets only admins create,
move or delete `v*` tags.

## Planning larger changes

Larger features are planned with [OpenSpec](https://github.com/Fission-AI/OpenSpec):
a change in `openspec/changes/<name>/` holds `proposal.md`, `design.md`,
delta specs and `tasks.md`; `openspec validate --strict` checks it, and
archiving merges the delta specs into `openspec/specs/`. Using OpenSpec is
optional for contributors; an issue describing the change is enough to start.
