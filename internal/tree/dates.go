package tree

import (
	"regexp"
	"strconv"
	"strings"
)

var yearRe = regexp.MustCompile(`\b\d{3,4}\b`)

func years(date string) []int {
	var out []int
	bc := strings.Contains(strings.ToUpper(date), "B.C") || strings.Contains(strings.ToUpper(date), "BCE")
	for _, m := range yearRe.FindAllString(date, -1) {
		y, _ := strconv.Atoi(m)
		if bc {
			y = -y
		}
		out = append(out, y)
	}
	return out
}

// DisplayYear returns the first year mentioned in a GEDCOM date value,
// or 0 if there is none.
func DisplayYear(date string) int {
	if ys := years(date); len(ys) > 0 {
		return ys[0]
	}
	return 0
}

// UpperBoundYear returns the latest year by which the dated event must have
// happened. Open-ended dates ("AFT 1900", "FROM 1900") give no bound.
func UpperBoundYear(date string) (int, bool) {
	ys := years(date)
	if len(ys) == 0 {
		return 0, false
	}
	u := strings.ToUpper(strings.TrimSpace(date))
	if strings.HasPrefix(u, "AFT") {
		return 0, false
	}
	if strings.HasPrefix(u, "FROM") && !strings.Contains(u, " TO ") {
		return 0, false
	}
	max := ys[0]
	for _, y := range ys[1:] {
		if y > max {
			max = y
		}
	}
	return max, true
}
