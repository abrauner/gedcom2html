# cli-usage Specification

## Purpose

Defines how the command line explains itself: the help text with its
sections, placeholders, explanations, defaults and examples, where help and
errors are written with which exit status, and that the README flag
reference matches the help.

## Requirements

### Requirement: Help text is grouped by task
`gedcom2html -h` (and `-help`) SHALL print a usage line, a one-sentence description, the flags in the sections Output, Privacy, What is shown first, Colours and family lines, and Other, in that order, and an Examples section. Every flag SHALL appear exactly once.

#### Scenario: Sections in order
- **WHEN** the user runs `gedcom2html -h`
- **THEN** the output contains the headings Output, Privacy, What is shown first, Colours and family lines, Other and Examples in this order, and every flag the program accepts is listed once

#### Scenario: Privacy flags together
- **WHEN** the user reads the Privacy section
- **THEN** it lists `-deceased-only`, `-living`, `-mask-reach`, `-max-age` and `-no-notes`

### Requirement: Every flag explains itself
Each flag in the help SHALL show a placeholder naming its value (`file`, `text`, `id`, `n|all`, the allowed words such as `en|de` or `hide|mask`), an explanation of what it does and which other flag it depends on, and whether it may be repeated. Switches without a value show no placeholder.

#### Scenario: Placeholders
- **WHEN** the user runs `gedcom2html -h`
- **THEN** it shows `-title text`, `-lang en|de`, `-view top-down|left-right|fan`, `-living hide|mask`, `-ancestors n|all` and `-branch id[=colour]`, and no placeholder `string` or `value`

#### Scenario: Dependent flag
- **WHEN** the user reads the entry of `-living`
- **THEN** it says that it applies only together with `-deceased-only`

#### Scenario: Presumed death explained
- **WHEN** the user reads the entry of `-deceased-only`
- **THEN** it says that a recorded death, burial or cremation, or a birth at least `-max-age` years ago (also inferred from marriages and children) counts as deceased, and that everybody else is treated as living

### Requirement: Every default is shown
Each flag with a default SHALL show it, including defaults that depend on the input or on other flags. Switches show no default. The defaults SHALL be the ones the program actually uses.

#### Scenario: Computed defaults
- **WHEN** the user runs `gedcom2html -h`
- **THEN** `-o` shows "input name with .html", `-title` shows "Family Tree" (German page: "Stammbaum"), and `-root` shows that the first person with a family is shown

#### Scenario: Fixed defaults
- **WHEN** the user runs `gedcom2html -h`
- **THEN** it shows the defaults `en` for `-lang`, `top-down` for `-view`, `4` for `-ancestors`, `3` for `-descendants`, `hide` for `-living`, `2` for `-mask-reach` and `110` for `-max-age`

#### Scenario: Defaults stay true
- **WHEN** a default value in the program changes
- **THEN** the help shows the new value without a separate edit of the help text

### Requirement: Help goes to standard output and succeeds
`-h` and `-help` SHALL write the help to standard output and exit with status 0 without reading any file.

#### Scenario: Help is not an error
- **WHEN** the user runs `gedcom2html -h`
- **THEN** the help is on standard output, nothing is on standard error, and the exit status is 0

### Requirement: Errors are short and on standard error
An invalid command line SHALL print the error and the hint `Run "gedcom2html -h" for help.` to standard error and exit with status 1, without the whole help text. Running without any argument SHALL print the help to standard error and exit with status 1. Errors about a value SHALL name the allowed values.

#### Scenario: Unknown flag
- **WHEN** the user runs `gedcom2html -colour red family.ged`
- **THEN** standard error shows that `-colour` is unknown and the hint, the help sections are not printed, and the exit status is 1

#### Scenario: Bad value
- **WHEN** the user runs `gedcom2html -view tree family.ged`
- **THEN** the error names `top-down`, `left-right` and `fan` as allowed values

#### Scenario: No arguments
- **WHEN** the user runs `gedcom2html` without arguments
- **THEN** the help is printed to standard error and the exit status is 1

### Requirement: Flags without effect are reported
`-living` and `-max-age` given without `-deceased-only` SHALL print a warning that they have no effect, and the page SHALL be generated as without them. `-mask-reach` without `-deceased-only -living mask` SHALL stay an error.

#### Scenario: Living without filter
- **WHEN** the user runs `gedcom2html -living mask family.ged`
- **THEN** the log warns that `-living` has no effect without `-deceased-only`, and the page is written with all people

### Requirement: Help shows examples
The Examples section SHALL show at least: converting a file with defaults, a public page with `-deceased-only`, a masked German fan-view page with a chosen start person, and colouring by branches.

#### Scenario: Examples are runnable
- **WHEN** any example from the help is run with an existing GEDCOM file in place of `family.ged`
- **THEN** it is accepted without a flag error

### Requirement: README matches the help
The README SHALL list every flag with the same placeholder and the same default as the help, in the same sections. A test SHALL fail when a flag, placeholder or default from the help is missing in the README.

#### Scenario: New flag without README entry
- **WHEN** a flag is added to the program but not to the README table
- **THEN** the test suite fails and names the flag
