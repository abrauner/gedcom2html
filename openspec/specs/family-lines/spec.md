# family-lines Specification

## Purpose

Derives a family's lines, houses and sub-houses from founder facts recorded in
the GEDCOM, so the page (and later the print posters) can show them without
hand-maintained lists, while never publishing personal data of living people.

## Requirements

### Requirement: Founder facts are recognised
The system SHALL treat a `FACT` or `EVEN` on an individual whose `TYPE` is `Stammeltern` or `Progenitors` (case-insensitive, surrounding spaces ignored) as a founder fact. The first such fact on a person defines the group they found; its text is kept as recorded.

#### Scenario: German fact type
- **WHEN** an individual has `1 FACT Stammhaus Lindenhof` with `2 TYPE Stammeltern`
- **THEN** that individual founds a group with the text "Stammhaus Lindenhof"

#### Scenario: English type, other case, EVEN tag
- **WHEN** an individual has `1 EVEN Founders of the Red Line` with `2 TYPE  progenitors `
- **THEN** that individual founds a group

#### Scenario: Missing or other type
- **WHEN** a `FACT` has no `TYPE` or a different `TYPE`
- **THEN** it does not make the individual a founder

### Requirement: Founder facts are on by default and can be disabled
Groups from founder facts SHALL be built whenever the file contains founder facts. The `-no-lines` flag SHALL make the system ignore founder facts entirely.

#### Scenario: Default
- **WHEN** the file contains founder facts and no `-no-lines` is given
- **THEN** the page contains one group per published founder

#### Scenario: Disabled
- **WHEN** `-no-lines` is given
- **THEN** no groups are built from founder facts, no living founder is kept as placeholder, and groups from `-branch` / `-branches-of` still work as before

### Requirement: Groups form a hierarchy by descent
The parent of a group SHALL be the first founder met when walking up from its founder breadth-first, father before mother. Groups SHALL be ordered depth-first by parent, siblings in file order, so legend order and colours are stable.

#### Scenario: House inside a line
- **WHEN** the founder of "Stammhaus Lindenhof" descends from the founder of "Weiße Linie"
- **THEN** "Stammhaus Lindenhof" is a child group of "Weiße Linie"

#### Scenario: Sub-house
- **WHEN** the founders of "Zum Anker 1" and "Zum Anker 2" descend from the founder of "Zum Anker"
- **THEN** both are child groups of "Zum Anker", listed in file order

### Requirement: Membership follows the father
Each person SHALL belong to the innermost group reached by descent. When both parents carry a group, the father's group SHALL win; a different group reached through the mother SHALL be recorded as a secondary group, used for display in the details panel only, unless it is the primary group or one of its ancestor groups. Partners who married in keep the existing outline-only treatment.

#### Scenario: Descent from two lines
- **WHEN** a person's father is in the Weiße Linie and their mother in the Grüne Linie
- **THEN** the person belongs to the Weiße Linie and has the Grüne Linie as secondary group

#### Scenario: Mother's group is an ancestor group
- **WHEN** a person's father is in "Stammhaus Lindenhof" and their mother in the Weiße Linie, which contains "Stammhaus Lindenhof"
- **THEN** the person belongs to "Stammhaus Lindenhof" and has no secondary group

#### Scenario: Married-in partner
- **WHEN** a person without descent from any founder is the partner of a group member
- **THEN** the person is marked as married into that group, as today

### Requirement: Line colour from flag, colour word or palette
A top-level group SHALL take the colour of a `-branch id=colour` flag on its founder if given; otherwise the first colour word in its fact text, matched case-insensitively on word stems (gelb/yellow, weiß/weiss/white, rot/red, grün/gruen/green, blau/blue, braun/brown, schwarz/black, orange, lila/violett/purple, grau/grey/gray); otherwise the next palette colour not already used by another top-level group.

#### Scenario: Inflected German colour word
- **WHEN** the fact text is "Stammvater der Weißen Linie", "Gelbe Linie", "Roten Linie" or "Grünen Linie"
- **THEN** the line gets the white, yellow, red or green base colour respectively

#### Scenario: Flag wins
- **WHEN** the founder of "Gelbe Linie" is given `-branch I12=#336699`
- **THEN** the line is `#336699` and its houses are shaded from `#336699`

#### Scenario: No colour word
- **WHEN** the fact text contains no colour word and no flag colour is given
- **THEN** the line takes the next palette colour that no other top-level group uses

### Requirement: Base colours are legible in both themes
Base colours SHALL be readable on the light and the dark theme. White SHALL map to a light grey of low saturation, drawn with a darker outline.

#### Scenario: White line
- **WHEN** a line's colour word is "weiß"/"white"
- **THEN** its colour is a light, low-saturation grey that is visible on the light theme

### Requirement: Houses are shades of their line
A nested group SHALL take a `-branch` colour on its founder if given; otherwise a shade of its parent: n siblings spread evenly over ±18° hue around the parent's hue (±10° one level deeper), lightness unchanged, never exactly the parent's colour. Deeper groups SHALL stay within ±18° of their line's hue, so sub-houses never drift further from the line than houses do. Colours are emitted as `#rrggbb`.

#### Scenario: Shades stay near the line
- **WHEN** a line has several houses
- **THEN** each house colour is within ±18° hue of the line's colour and the house colours are distinct

#### Scenario: No drift into another line
- **WHEN** the Gelbe Linie has houses
- **THEN** none of them is shaded towards red or any other line's hue beyond the ±18° range

#### Scenario: Sub-houses stay in the line's range
- **WHEN** "Zum Anker" lies at the edge of the Gelbe Linie's ±18° range and has the sub-houses "Zum Anker 1" and "Zum Anker 2"
- **THEN** both sub-houses are within ±10° of "Zum Anker", within ±18° of the Gelbe Linie, and distinct from "Zum Anker" and each other

### Requirement: Houses of a near-grey line are tints
A near-grey parent (the white line) has no usable hue: its children SHALL be spread evenly over the full 360° hue circle at a saturation of about 0.3, lightness unchanged. Groups below them shade ±10° as usual, within ±18° of their house.

#### Scenario: Houses of the white line
- **WHEN** the Weiße Linie has several houses
- **THEN** the house colours are light tints with hues spread evenly over the full circle, saturation about 0.3 and the line's lightness, and are distinct

### Requirement: Group labels come from the fact text
The label SHALL be the fact text with a leading founder word removed (Stammvater, Stammmutter, Stammeltern, Progenitor(s), Founder, plus a following der/die/des or "of the") and the German dative ending normalised. Other texts stay as recorded and are never translated.

#### Scenario: Founder word and dative
- **WHEN** the fact text is "Stammvater der Weißen Linie"
- **THEN** the label is "Weiße Linie"

#### Scenario: House names unchanged
- **WHEN** the fact text is "Stammhaus Lindenhof" or "Zum Anker 1"
- **THEN** the label is the text unchanged, also on an English page

### Requirement: Flag-defined groups join the hierarchy
`-branch` on a person who is not a founder, and `-branches-of`, SHALL add groups as today; these groups join the hierarchy by descent like founder groups and are named after the person. `-branch id` without a colour on a founder SHALL change nothing.

#### Scenario: Branch inside a line
- **WHEN** `-branch I500` names a non-founder descending from the Rote Linie
- **THEN** a group named after I500 appears as a child of the Rote Linie

### Requirement: Groups are logged
The tool SHALL print one log line per group with its number, label, founder id, colour and parent label.

#### Scenario: Log line
- **WHEN** the page is generated with a house "Stammhaus Lindenhof" founded by I12 inside "Weiße Linie"
- **THEN** the log contains a line like `line 3: Stammhaus Lindenhof (I12) #8a9fd6 in Weiße Linie`

### Requirement: Payload carries the hierarchy
Each group in the page data SHALL carry its name and, when nested, its 1-based parent index. People SHALL keep their group and married-in marks and MAY carry a secondary group. A living founder's placeholder SHALL be marked as living founder.

#### Scenario: Nested group in payload
- **WHEN** "Zum Anker 1" is a child of "Zum Anker"
- **THEN** its entry carries `name` "Zum Anker 1" and `parent` pointing at "Zum Anker"; top-level entries omit `parent`

### Requirement: Living founders remain as anonymous placeholders
A living founder SHALL appear as an anonymous placeholder in both `-living mask` and `-living hide`, so the group keeps its label, colour, frame and legend link. In hide mode the placeholder sits in its parents' family, and the founder's own families are kept only where they hold a deceased person; all other living people are removed as today. If such a placeholder would have no connection to any published person, it SHALL be dropped and the group kept as a legend-only entry.

#### Scenario: Hide mode
- **WHEN** `-living hide` is used and a founder is living
- **THEN** the founder appears as a placeholder in their parents' family and no other living person appears

#### Scenario: Mask mode
- **WHEN** `-living mask` is used and a founder is living
- **THEN** the founder is a masked placeholder and the legend links to it

#### Scenario: Unconnected living founder in hide mode
- **WHEN** `-living hide` is used, a founder is living, and neither the founder's parents' family nor any own family holds a published person
- **THEN** no placeholder box is emitted; the group stays in the page data with name, colour and parent but no founder, and a log line reports it

### Requirement: No personal data of living people
The HTML SHALL contain no name, dates, id, notes or sex of a living person. A living founder's placeholder SHALL take nothing from the record except the founder fact text, and the group label SHALL be the only text derived from it. Masked placeholders SHALL carry the group of the house they sit in (no secondary group). The README SHALL state that the fact text must name only the line or house, never the person.

#### Scenario: Placeholder content
- **WHEN** a living founder's placeholder is emitted
- **THEN** it carries the group label and colour and no name, dates, sex or id

#### Scenario: Masked relatives keep colour
- **WHEN** living members of a house are masked
- **THEN** their placeholders carry the house's group, so frames have no holes
