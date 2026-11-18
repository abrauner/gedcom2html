// Package sample generates synthetic GEDCOM files for tests and demos.
package sample

import (
	"bufio"
	"fmt"
	"io"
	"math/rand"
)

var (
	maleNames   = []string{"Johann", "Heinrich", "Friedrich", "Wilhelm", "Karl", "Georg", "August", "Hermann", "Jürgen", "Ludwig", "Peter", "Franz", "Otto", "Günther", "Ernst", "Anton", "Jakob", "Matthias", "Konrad", "Paul"}
	femaleNames = []string{"Anna", "Maria", "Elisabeth", "Katharina", "Margarethe", "Sophie", "Johanna", "Luise", "Käthe", "Emma", "Martha", "Frieda", "Bertha", "Helene", "Clara", "Ida", "Gertrud", "Agnes", "Dorothea", "Charlotte"}
	surnames    = []string{"Müller", "Schmidt", "Schneider", "Fischer", "Weber", "Meyer", "Wagner", "Becker", "Schulz", "Hoffmann", "Schäfer", "Koch", "Bauer", "Richter", "Klein", "Wolf", "Schröder", "Neumann", "Schwarz", "Zimmermann", "Braun", "Krüger", "Hofmann", "Hartmann", "Lange", "Groß", "Köhler", "Böhm", "Vogt", "Jäger"}
	places      = []string{"Münster, Westfalen", "Köln", "Lübeck", "Dresden, Sachsen", "Würzburg, Bayern", "Bremen", "Osnabrück", "Paderborn", "Göttingen", "Kassel, Hessen"}
	months      = []string{"JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"}
)

type person struct {
	given, surname, sex string
	birth, death        int // death 0 = still living
	noDates             bool
	famc                int // 0 = none
	fams                []int
}

type family struct {
	husb, wife int
	married    int
	children   []int
}

// Generate writes a GEDCOM 5.5.1 file with exactly n individuals to w.
// The output is deterministic for a given seed. People who would be alive
// in currentYear carry no death record.
func Generate(w io.Writer, n int, seed int64, currentYear int) error {
	rng := rand.New(rand.NewSource(seed))
	people := []person{{}} // ids start at 1
	fams := []family{{}}

	newPerson := func(sex, surname string, birth, famc int) int {
		p := person{sex: sex, surname: surname, birth: birth, famc: famc}
		if sex == "M" {
			p.given = maleNames[rng.Intn(len(maleNames))]
		} else {
			p.given = femaleNames[rng.Intn(len(femaleNames))]
		}
		if rng.Intn(4) == 0 {
			second := maleNames
			if sex == "F" {
				second = femaleNames
			}
			p.given += " " + second[rng.Intn(len(second))]
		}
		age := 45 + rng.Intn(50)
		if rng.Intn(100) < 15 {
			age = rng.Intn(15)
		}
		if birth+age <= currentYear {
			p.death = birth + age
		}
		p.noDates = rng.Intn(100) < 6
		people = append(people, p)
		return len(people) - 1
	}

	// Several founders keep the tree from being dominated by its youngest
	// generation.
	var queue []int
	for i := 0; i < n/1000 && len(people)-1 < n; i++ {
		queue = append(queue, newPerson("M", surnames[rng.Intn(len(surnames))], 1690+rng.Intn(40), 0))
	}
	for len(people)-1 < n {
		if len(queue) == 0 {
			// A new founder starts another, unconnected line.
			queue = append(queue, newPerson("M", surnames[rng.Intn(len(surnames))], 1690+rng.Intn(40), 0))
			continue
		}
		id := queue[0]
		queue = queue[1:]
		p := people[id]
		diedYoung := p.death != 0 && p.death-p.birth < 20
		if diedYoung || p.birth+20 > currentYear || rng.Intn(100) < 15 {
			continue
		}
		spouseSex := "F"
		if p.sex == "F" {
			spouseSex = "M"
		}
		spouse := newPerson(spouseSex, surnames[rng.Intn(len(surnames))], p.birth-4+rng.Intn(9), 0)
		if sp := &people[spouse]; sp.death != 0 && sp.death-sp.birth < 45 {
			// A partner did not die as a child.
			if sp.death = sp.birth + 45 + rng.Intn(45); sp.death > currentYear {
				sp.death = 0
			}
		}
		f := family{husb: id, wife: spouse, married: p.birth + 21 + rng.Intn(10)}
		if p.sex == "F" {
			f.husb, f.wife = spouse, id
		}
		fid := len(fams)
		childSurname := people[f.husb].surname
		year := f.married
		for k := rng.Intn(6) + rng.Intn(2); k > 0 && len(people)-1 < n; k-- {
			year += 1 + rng.Intn(3)
			if year > currentYear {
				break
			}
			sex := "M"
			if rng.Intn(2) == 0 {
				sex = "F"
			}
			c := newPerson(sex, childSurname, year, fid)
			f.children = append(f.children, c)
			queue = append(queue, c)
		}
		fams = append(fams, f)
		people[id].fams = append(people[id].fams, fid)
		people[spouse].fams = append(people[spouse].fams, fid)
	}

	bw := bufio.NewWriter(w)
	date := func(year int) string {
		return fmt.Sprintf("%d %s %d", 1+rng.Intn(28), months[rng.Intn(12)], year)
	}
	fmt.Fprint(bw, "0 HEAD\n1 SOUR gedcom2html-sample\n1 GEDC\n2 VERS 5.5.1\n2 FORM LINEAGE-LINKED\n1 CHAR UTF-8\n")
	for id := 1; id < len(people); id++ {
		p := people[id]
		fmt.Fprintf(bw, "0 @I%d@ INDI\n1 NAME %s /%s/\n1 SEX %s\n", id, p.given, p.surname, p.sex)
		if !p.noDates {
			fmt.Fprintf(bw, "1 BIRT\n2 DATE %s\n2 PLAC %s\n", date(p.birth), places[rng.Intn(len(places))])
		}
		if p.death != 0 {
			if p.noDates {
				fmt.Fprint(bw, "1 DEAT Y\n")
			} else {
				fmt.Fprintf(bw, "1 DEAT\n2 DATE %s\n2 PLAC %s\n", date(p.death), places[rng.Intn(len(places))])
			}
		}
		if p.famc != 0 {
			fmt.Fprintf(bw, "1 FAMC @F%d@\n", p.famc)
		}
		for _, f := range p.fams {
			fmt.Fprintf(bw, "1 FAMS @F%d@\n", f)
		}
	}
	for id := 1; id < len(fams); id++ {
		f := fams[id]
		fmt.Fprintf(bw, "0 @F%d@ FAM\n1 HUSB @I%d@\n1 WIFE @I%d@\n1 MARR\n2 DATE %s\n", id, f.husb, f.wife, date(f.married))
		for _, c := range f.children {
			fmt.Fprintf(bw, "1 CHIL @I%d@\n", c)
		}
	}
	fmt.Fprint(bw, "0 TRLR\n")
	return bw.Flush()
}
