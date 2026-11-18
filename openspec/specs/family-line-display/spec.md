# family-line-display Specification

## Purpose

Shows a family's lines and houses on the interactive page: a legend tree,
the line chain in the details panel, and named frames around each group in
all three views.

## Requirements

### Requirement: Legend shows the group tree
The legend SHALL list groups as a tree, indented per level, each with a colour swatch and its name linking to the founder (or the founder's placeholder). A group whose founder has no box SHALL be listed with swatch and name but without a link.

#### Scenario: Nested legend
- **WHEN** the page has "Weiße Linie" with houses including "Stammhaus Lindenhof"
- **THEN** "Stammhaus Lindenhof" appears indented under "Weiße Linie" with its own swatch, and clicking it selects its founder

#### Scenario: Group without founder box
- **WHEN** a group's living founder was dropped in hide mode because no published person connects to them
- **THEN** the legend lists the group at its place in the tree with swatch and name, not as a link

### Requirement: Details panel names the full chain
The details panel SHALL show the person's group as the full chain from the top ("Linie: Weiße Linie · Stammhaus Lindenhof"; English "Line: …") and, if present, the secondary group ("auch: …"; English "also: …").

#### Scenario: Person in two lines
- **WHEN** a person belongs to "Weiße Linie · Stammhaus Lindenhof" with "Grüne Linie" as secondary group
- **THEN** the panel shows "Linie: Weiße Linie · Stammhaus Lindenhof" and "auch: Grüne Linie" on a German page

### Requirement: Stepped frames in top-down and left-right views
For each group with members in the current layout, the page SHALL draw an outline that follows the generation rows (per row from the leftmost to the rightmost member box, partners included), padded a few pixels, in the group colour with non-scaling stroke. Nested frames SHALL sit inside their parent's frame. The group name SHALL sit on the frame's top edge at the founder's row.

#### Scenario: House inside line
- **WHEN** a line and one of its houses are both visible in top-down view
- **THEN** the house frame lies inside the line frame and both carry their names

#### Scenario: Interleaved runs
- **WHEN** a group's members form several separate runs in one row because of marriages
- **THEN** each run gets its own outline rather than one rectangle spanning foreign boxes

### Requirement: Fan view labels groups
The fan view SHALL keep its existing outlines for nested groups and add the group name at the founder's slice where it fits.

#### Scenario: Fan label
- **WHEN** the fan view shows a house founder's slice wide enough for the label
- **THEN** the house name is drawn at that slice

### Requirement: Living-founder box
A living founder's placeholder box SHALL read "Living founder" / "Stammeltern, lebend" plus the group label, instead of "Living person" / "Lebende Person".

#### Scenario: German page
- **WHEN** a living founder of "Stammhaus Lindenhof" is shown on a German page
- **THEN** the box reads "Stammeltern, lebend" and "Stammhaus Lindenhof" and nothing else of the person

### Requirement: Overview map uses group colours
The overview map SHALL stay as it is, colouring people with their group colours.

#### Scenario: Overview
- **WHEN** groups from founder facts exist
- **THEN** the overview map shows people in their group's colour
