# Contributing

Thanks for your interest in gedcom2html. Bug reports, GEDCOM files that the
reader trips over, and pull requests are all welcome.

## Before you start

- For anything larger than a small fix, open an issue first so we can agree
  on the approach.
- Read [docs/development.md](docs/development.md): it explains the
  architecture, the page data format and how to test.

## Ground rules

- **Go standard library only.** No third-party modules, and the generated
  page must work offline without any external resource (no CDN, no fonts,
  no scripts from elsewhere).
- **Privacy first.** With `-deceased-only`, no data of a living person (name,
  dates, places, notes, sex, GEDCOM id) may reach the HTML. When in doubt, a
  person counts as living. Every change that touches the payload needs a
  test that checks this.
- **No real family data.** Test fixtures, examples and screenshots must use
  invented people and places. If you report a bug with a real GEDCOM file,
  reduce it to the smallest anonymised excerpt that still shows the problem.
- **Keep the README in sync** when you add or change flags or page features.
  A new flag needs an entry in `usage.go` and a row in the README "Flags"
  section; tests check both.
- Code is formatted with `gofmt`, passes `go vet ./...`, and comes with tests
  (`go test ./...`).

## Pull requests

1. Fork, create a branch, make your change with tests.
2. Run `gofmt -l .`, `go vet ./...` and `go test ./...`; all must be clean.
3. If the change affects the page, check it in a browser with a synthetic
   tree (`go run ./cmd/gensample -n 3000 > sample.ged`), in both languages
   (`-lang en`, `-lang de`) and in light and dark mode.
4. Describe what changed and why in the pull request.

Larger features can be planned with [OpenSpec](https://github.com/Fission-AI/OpenSpec)
(`openspec/`); see the development guide. This is optional for contributors.

## Reporting privacy problems

If you find a way that data of living people ends up in a generated page,
or that a GEDCOM file can run script in it, please report it privately as
described in [SECURITY.md](SECURITY.md) instead of opening a public issue.

## License

By contributing you agree that your contributions are licensed under the
[MIT License](LICENSE).
