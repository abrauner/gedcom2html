# Examples

`showcase.ged` is an **invented** family (the Ashfords of Millbrook and their
in-laws): 88 people in 35 families, from the 1700s to today. Every name, place
and date is made up. It uses every feature of the page once or more and is the
input for the demo page; `examples_test.go` keeps the facts below true.

```sh
go build -o gedcom2html .
./gedcom2html -root I79 -ancestors 0 -descendants all \
    -o showcase.html examples/showcase.ged                                 # everybody, one tree
./gedcom2html -deceased-only -living mask -mask-reach all -view fan \
    -root I79 -ancestors 0 -descendants all -o showcase-masked.html examples/showcase.ged      # privacy filter
./gedcom2html -lang de -o showcase-de.html examples/showcase.ged           # German interface
```

The names, places and notes in the file are English and are not translated
with `-lang`.

## Where to see what

| Feature | Look at |
| --- | --- |
| Common ancestors of every line: the whole tree from one person | Gideon Ashford and Martha Whitlock (I79, I80): Thomas (I1, White Line) is their son, Henry Brightwell (I9, Yellow) their grandson, William Calloway (I29, Green) and Peter Dunmore (I25, Northmoor) their great-grandsons. Open the page on I79 with all descendants |
| Cousins who marry (a person appears twice in the descendant view) | Susan Brightwell (I18) and William Calloway (I29); Margaret Ashford (I14) and Peter Dunmore (I25) |
| Five children in one family | Thomas Ashford and Mary Penrose (I1, I2): I3 to I7 |
| Remarriage, half-siblings | Henry Brightwell (I9): children of Jane Hale (I17, I18) and of Elizabeth Ashford (I19, I20) |
| Divorce with a date | Mary Brightwell (I20) and John Pike (I31), 1835 |
| Divorce without a date | Walter Dunmore (I26) and Ida Brook (I37) |
| Childless couple | James Ashford (I6) and Hannah Cole (I11) |
| Person without any data | Baby Ashford (I16) |
| Only christening and burial | Ann Ashford (I5) |
| Partner who married into a line | Elizabeth Ashford (I4) into the Yellow Line; Margaret Ashford (I14) into the Northmoor Line |
| Child of a founder through the mother | Dennis Ashford (I59): father in the White Line, mother Violet Dunmore (I40) in the Northmoor Line |
| Dates: `ABT`, `BET … AND`, `AFT`, `BEF`, year only, full dates | I2 (`ABT`, `AFT`), I1 (`BET … AND`), I11 (`BEF`), I3 (christening), most others (year only) |
| Birth, christening, death, burial, cremation with places | I3, I5, I55 and I63 (cremation) |
| Occupations | Thomas Ashford (I1, miller), Ernest Ashford (I35, schoolmaster) |
| Multi-line and long notes | I1 (two lines), I35 (long line) |
| Note shared by two people | Arthur and Emily Ashford (I23, I24) |
| Family lines (top level) | White Line (I1), Yellow Line (I9), Green Line (I29), Northmoor Line (I25, no colour word) |
| Houses and sub-houses | House of Elmhurst (I13) and House of Marlowe (I21) in the White Line; Sub-house of Lantern Row (I35) in Elmhurst; House of Greenwood (I30) in the Green Line |
| Nested four levels deep | House of Riverside (I71) in Lantern Row in Elmhurst in the White Line |
| Living founder | Michael Ashford (I71), founder of House of Riverside: a placeholder with the privacy filter |
| Living people (13 in total) | I65, I66 and I68 to I78, born from 1943 on |
| Presumed dead without a death record | Gordon Ashford (I53, by birth year), Elsie Holt (no dates, married 1920) and Nora King (no dates, married 1895), the last two dated by their marriage year |
| A person to try `-branch` on | `-branch I59=#d1495b` colours Dennis Ashford and his descendants |

Living people have no death record and are born after 1940, and the people
presumed dead were born at least 130 years ago, so the privacy filter gives
the same result for years to come.
