# Proposal

## Why

`gedcom2html -h` is the first thing a new user sees, and it is hard to use:
fifteen flags in alphabetical order with the privacy flags scattered between
display options, several defaults missing (`-title`, `-root`, `-living`,
`-o` only in prose), odd placeholders (`-title string`, `-view view`), terse
texts that do not say how "presumably dead" is decided, and an exit status
of 1 for a successful help request. With the first public release coming,
the help text, the README flag table and the actual behaviour should agree
and explain themselves.

## What Changes

- `-h` / `-help` print a hand-laid-out usage text with sections — Output,
  Privacy, What is shown first, Colours and family lines, Other — and a few
  examples at the end. Every flag gets a clear placeholder (`-title text`,
  `-lang en|de`, `-view top-down|left-right|fan`), one or two sentences of
  explanation, and its default, including computed ones ("input name with
  .html", "Family Tree" / "Stammbaum" by language, "first person with a
  family").
- **BREAKING (minor):** `-h` writes to standard output and exits with status
  0 instead of writing to standard error with status 1.
- Errors stay on standard error with status 1, but print the error and a
  one-line hint ("run gedcom2html -h for help") instead of the whole usage
  text. Running without any argument still prints the usage (to standard
  error, status 1).
- Flags that only take effect with `-deceased-only` (`-living`, `-max-age`)
  print a warning when given without it, like `-mask-reach` already
  rejects; nothing changes for valid combinations.
- The README flag table follows the same groups and shows the same
  placeholders and defaults; a test fails when a flag, placeholder or default
  in the help text is missing from the README.
- Validation messages name the allowed values and the default where they do
  not already.

Non-goals: new flags or changed default values, long `--flag` aliases beyond
what Go's flag package already accepts, translated help text, and the help of
the developer tool `cmd/gensample`.

## Capabilities

### New Capabilities
- `cli-usage`: the command-line interface's help text (sections,
  placeholders, explanations, defaults, examples), help and error output
  streams and exit statuses, warnings for flags without effect, and keeping
  the README flag reference in line with it.

### Modified Capabilities
<!-- None: family-lines only names -no-lines and -branch, whose behaviour does not change. -->

## Impact

- `main.go`: flag definitions keep their names and defaults; a custom usage
  function prints the grouped help; `run` gains a writer for standard output.
- `main_test.go`: call sites of `run` updated; tests for help output, exit
  behaviour, warnings and README consistency.
- `README.md`: flag table regrouped, placeholders and defaults aligned.
- `docs/development.md`: note where flags are documented and how the
  consistency test works.
- No new dependencies; no change to the generated page.
