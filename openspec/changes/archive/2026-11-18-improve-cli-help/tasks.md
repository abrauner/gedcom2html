# Tasks

## 1. Output streams and exit status

- [x] 1.1 Add the `stdout` writer to `run(args, stdout, log, currentYear)`, pass `os.Stdout` from `main`, and update all `run` call sites in `main_test.go`; verify with `go test ./...`
- [x] 1.2 Silence the flag package's own output; on `-h`/`-help` print the help to `stdout` and return nil; on other errors return the error with the hint `Run "gedcom2html -h" for help.`; without arguments print the help to `log` and fail; verify with tests for `-h` (stdout only, nil error), an unknown flag (hint, no help sections) and no arguments (help on log, error)

## 2. Help text

- [x] 2.1 Add the flag documentation table (sections Output, Privacy, What is shown first, Colours and family lines, Other; placeholder, explanation, computed default text) and shorten the usage strings in the flag definitions; verify with a test that every flag from `fs.VisitAll` appears exactly once and the sections come in order
- [x] 2.2 Write the help printer: 26-column flag column, wrapping at 80 columns, defaults from `DefValue` for fixed values, computed default texts for `-o`, `-title`, `-root`, none for switches, "May be repeated." for `-branch`/`-branches-of`; verify with tests for the placeholders and defaults listed in the spec, no `string`/`value` placeholder, and no line longer than 80 characters
- [x] 2.3 Write the explanations, including how presumed death is decided (`-deceased-only`), which flags depend on `-deceased-only` / `-living mask`, and that a view chosen in the browser wins over `-view`; verify by reading the help in a terminal and with tests for the `-living` and `-deceased-only` scenarios
- [x] 2.4 Add the Examples section (defaults, public page, masked German fan view with `-root`, branches); verify with a test that runs every example against `testdata/sample.ged` without a flag error

## 3. Warnings and messages

- [x] 3.1 Warn when `-living` or `-max-age` is given without `-deceased-only` and keep `-mask-reach` an error; verify with tests that the warning appears, the page still contains all people, and valid combinations print no warning
- [x] 3.2 Make every value error name the allowed values (check `-max-age`, `-ancestors`, `-descendants`, `-mask-reach`, `-living`, `-view`, `-lang`, `-branch` colour); verify with a table test over invalid values that each message lists the allowed values

## 4. README and developer docs

- [x] 4.1 Regroup the README flag reference into the help's sections with the same placeholders and defaults; verify with a test that fails, naming the flag, when a flag, placeholder or default from the help is missing in the README under the same section
- [x] 4.2 Describe in `docs/development.md` where flags are documented (table in `main.go`, README) and what the consistency test checks; mention the `-h` exit status change for the release notes; verify by reading the rendered docs

## 5. Integration check

- [x] 5.1 Run `gofmt -l .`, `go vet ./...` and `go test ./...`; verify all are clean
- [x] 5.2 Run `gedcom2html -h`, `gedcom2html -h | head`, `gedcom2html` without arguments and `gedcom2html -colour red x.ged` and check output streams and exit statuses by hand (`echo $?`)

## Workflow follow-up

- Archive the change after implementation and review.
