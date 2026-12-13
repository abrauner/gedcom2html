# Pages demo and release screenshots: design

## Intent
Every release publishes a live demo of the invented family
(`examples/showcase.ged`) to GitHub Pages and attaches screenshots of the
three views to the release notes.

## Goals / non-goals
- Goals: demo rendered by the released binary itself; latest version only;
  screenshots of top-down, left-right and fan in the release notes; no new
  Go modules and no Node.
- Non-goals: per-version pages, a custom domain, deploying on every push.

## Approach
Two jobs after `release` in `release.yml` (a separate "release published"
workflow would not start, since `GITHUB_TOKEN` events trigger nothing).
`demo` downloads and verifies the `linux_amd64` archive, runs
`.github/scripts/build-demo.sh` (full page, masked page, one page per `-view`
photographed with the runner's headless Chrome), uploads the PNGs as release
assets, appends a Screenshots section to the notes and uploads the Pages
artifact. `deploy` publishes it with `actions/deploy-pages`.

## Constraints
Actions pinned to commit hashes; `demo` has `contents: write` only; tag name
passed through `env`, never interpolated into scripts; Pages source must be
"GitHub Actions" (one-time setting, done by the repository owner).
