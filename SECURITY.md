# Security policy

gedcom2html handles family data, and its pages are often shared publicly.
Two kinds of problems count as security issues here:

- **Privacy leaks:** a page generated with `-deceased-only` contains any data
  of a living person (name, dates, places, notes, sex or GEDCOM id), beyond
  the documented exceptions (the name of a family line founded by a living
  person, and free-text notes of deceased people).
- **Unsafe pages:** content of a GEDCOM file can run script in, or change
  the behaviour of, the generated page, or the page loads anything from the
  network.

## Reporting

Please **do not open a public issue**. Report the problem privately through
GitHub: on the repository's **Security** tab, choose **Report a
vulnerability**. If you need to include a GEDCOM file, reduce it to the
smallest anonymised excerpt that still shows the problem; never send real
data of living people.

You can expect a first answer within a week. Fixes are released as a new
version, and the advisory is published once a fixed release is available.

## Supported versions

Only the latest release is supported. Please check that the problem still
occurs with it before reporting.

## Verifying downloads

Every release lists SHA-256 sums in `checksums.txt`. Releases also carry
signed build provenance, which shows that an archive was built by this
repository's release workflow:

```sh
gh attestation verify gedcom2html_v1.2.3_linux_amd64.tar.gz --repo abrauner/gedcom2html
```
