# Design

## Context

See proposal.md – Why. Today `run` in `main.go` defines fifteen flags with
`flag.NewFlagSet(…, ContinueOnError)`, writes everything (log, errors, usage)
to one `log` writer, and prints help with `fs.PrintDefaults` (alphabetical,
Go's own layout). `main` exits with 1 for every error, `flag.ErrHelp`
included. Tests call `run(args, &log, year)` about forty times.

## Goals / Non-Goals

**Goals:**
- One place in the code that describes every flag for the help text.
- Defaults in the help come from the flag definitions wherever they are
  fixed values, so they cannot drift.
- The README check is a plain Go test, no generator.

**Non-Goals:**
- Changing flag names, defaults or semantics (besides the two new warnings).
- A third-party CLI library: standard library only.

## Decisions

### Flag documentation table next to the flag definitions
A table in `main.go` lists the sections in order and, per flag, its name,
placeholder, explanation and an optional default text for computed defaults
(`-o`, `-title`, `-root`). The usage strings passed to `fs.String` etc.
become short (the table is the source). The help printer walks the table; a
fixed default is taken from `fs.Lookup(name).DefValue` (for the custom
`generations` and `reach` types this is their `String()`, e.g. `4`, `2`),
switches (`IsBoolFlag`) show no default.
*Alternative*: keep `fs.PrintDefaults` and only rewrite texts – no sections,
and computed defaults would still read "(default "")". Rejected.

A test walks `fs.VisitAll` and fails if a flag is missing from the table or
listed twice, so a new flag cannot be forgotten.

### Layout
`-name placeholder` in a column of 26 characters (longer entries put the
text on the next line), text word-wrapped at 80 columns, default appended
as `(default: …)`. Repeatable flags end with "May be repeated." Examples are
a fixed list in the same file.

### Help versus errors
The flag set's output is discarded and `fs.Usage` does nothing, so the flag
package prints nothing itself:
- `flag.ErrHelp` (from `-h`/`-help`): `run` prints the help to the new
  `stdout` writer and returns nil → exit 0.
- Other parse and validation errors: `run` returns the error with the hint
  `Run "gedcom2html -h" for help.` appended; `main` prints it to standard
  error and exits 1 (unchanged).
- No input file: `run` prints the help to `log` (standard error) and returns
  the existing "expected exactly one GEDCOM file" error.

### `run(args, stdout, log, currentYear)`
`run` gets a separate writer for standard output; only help uses it. All
test call sites are updated mechanically (`io.Discard` where help output
does not matter). *Alternative*: return `flag.ErrHelp` and let `main` print
the help – then the help text is not testable through `run`. Rejected.

### Warnings for flags without effect
`fs.Visit` (set flags only) detects `-living` and `-max-age` without
`-deceased-only` and logs `warning: -living has no effect without
-deceased-only`. Errors would break existing scripts that pass these flags
unconditionally; a warning is enough. `-mask-reach` stays an error as today.

### README consistency test
The README flag reference gets the same section headings and one table row
per flag: `| \`-name placeholder\` | explanation (default: …) |`. The test
renders the help, and for every flag checks that the README contains a row
with the same `-name placeholder` and, if the help shows a default, the same
default text in that row, under the same section heading. Explanations are
not compared word by word, so the README may say more than the help.

## Risks / Trade-offs

- [Scripts that check `gedcom2html -h` for exit status 1] → unlikely; noted
  as BREAKING (minor) in the proposal and the release notes.
- [Hand-written explanations drift from behaviour] → defaults are taken from
  the definitions, every flag is enforced by test, README rows are checked;
  explanation texts remain a review item.
- [Wrapping breaks inside a placeholder or example] → examples are not
  wrapped; explanations wrap on spaces only.

## Migration Plan

No data migration. Users see the new help with the next release; the only
behaviour changes are the exit status of `-h` and the two new warnings.
