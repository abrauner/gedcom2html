# Examples

`showcase.ged` is an **invented** family (the Ashfords of Millbrook and their
in-laws): 94 people in 36 families, from the 1700s to today. Every name, place
and date is made up. It uses every feature of the page once or more and is the
input for the demo page; `examples_test.go` keeps the facts below true.

```sh
go build -o gedcom2html .
./gedcom2html -ancestors 0 -descendants all \
    -o showcase.html examples/showcase.ged                                 # everybody, one tree
./gedcom2html -deceased-only -living mask -mask-reach all -view fan \
    -ancestors 0 -descendants all -o showcase-masked.html examples/showcase.ged   # privacy filter
./gedcom2html -lang de -o showcase-de.html examples/showcase.ged           # German interface
```

The file starts with the common ancestors, so the page opens on Gideon
Ashford (I1). The names, places and notes in the file are English and are not
translated with `-lang`.

## The shape of the tree

Gideon Ashford and Martha Whitlock (I1, I2) have six children. The four who
have children of their own found the four lines:

| Child | Founds | Notes |
| --- | --- | --- |
| Thomas Ashford (I4) | White Line | the big line, with houses and a sub-house |
| Mary Ashford (I3) | Yellow Line | her husband Edmund Brightwell (I10) married in |
| Susanna Ashford (I5) | Northmoor Line | no colour word in the fact text, so a palette colour |
| Hester Ashford (I6) | Green Line | no houses |

The other two children found nothing: Ruth (I7, only christening and burial
recorded) and Daniel (I8, a childless marriage). Only the large White Line is
divided into houses: Elmhurst (I20) and Marlowe (I25); Lantern Row (I34)
inside Elmhurst; Riverside (I73) inside Lantern Row. Marriages between lines
are rare, exactly two: Elizabeth Ashford (I15, White) and Henry Brightwell
(I47, Yellow), and Harold Ashford (I38, White) and Violet Dunmore (I68,
Northmoor).

## Where to see what

| Feature | Look at |
| --- | --- |
| Common ancestors; six children of whom four found lines | Gideon Ashford and Martha Whitlock (I1, I2) |
| Five children in one family | Thomas Ashford and Mary Penrose (I4, I13): I14 to I18 |
| Remarriage, half-siblings | Henry Brightwell (I47): children of Jane Hale (I49, I50) and of Elizabeth Ashford (I51, I52) |
| Divorce with a date | Mary Brightwell (I52) and John Pike (I53), 1835 |
| Divorce without a date | Walter Dunmore (I64) and Ida Brook (I65) |
| Childless couple | Daniel Ashford (I8) and Hannah Cole (I9) |
| Person without any data | Baby Ashford (I23) |
| Only christening and burial | Ruth Ashford (I7) |
| Partner who married into a line | the husbands of the three founding daughters: Edmund Brightwell (I10), Edward Dunmore (I11), Richard Calloway (I12) |
| Child with a second line through the mother | Charles and Mary Brightwell (I51, I52), also White; Dennis Ashford (I70), also Northmoor |
| Dates: `ABT`, `BET … AND`, `AFT`, `BEF`, year only, full dates | I13 (`ABT`, `AFT`), I4 (`BET … AND`), I9 (`ABT`, `BEF`), I14 (christening), most others (year only) |
| Birth, christening, death, burial, cremation with places | I14, I7, I59 and I43 (cremation) |
| Occupations | Thomas Ashford (I4, miller), Ernest Ashford (I34, schoolmaster) |
| Multi-line and long notes | I4 (two lines), I34 (long line) |
| Note shared by two people | Arthur and Emily Ashford (I27, I28) |
| Family lines (top level) | White Line (I4), Yellow Line (I3), Green Line (I6), Northmoor Line (I5, no colour word) |
| Houses and sub-houses | House of Elmhurst (I20) and House of Marlowe (I25) in the White Line; Sub-house of Lantern Row (I34) in Elmhurst |
| Nested four levels deep | House of Riverside (I73) in Lantern Row in Elmhurst in the White Line |
| Living founder | Michael Ashford (I73), founder of House of Riverside: a placeholder with the privacy filter |
| Living people (13 in total) | I45, I46, I72 to I80, I93 and I94, born from 1943 on |
| Presumed dead without a death record | Gordon Ashford (I40, by birth year), Elsie Holt (I41, no dates, married 1920) and Nora King (I36, no dates, married 1895), the last two dated by their marriage year |
| A person to try `-branch` on | `-branch I70=#d1495b` colours Dennis Ashford and his descendants |

Living people have no death record and are born after 1940, and the people
presumed dead were born at least 130 years ago, so the privacy filter gives
the same result for years to come.
