package main

import (
	"bytes"
	"testing"

	"github.com/abrauner/gedcom2html/internal/gedcom"
	"github.com/abrauner/gedcom2html/internal/tree"
)

func TestRun(t *testing.T) {
	var out, log bytes.Buffer
	if err := run([]string{"-n", "200", "-seed", "7"}, &out, &log, 2025); err != nil {
		t.Fatalf("run: %v\n%s", err, log.String())
	}
	doc, err := gedcom.ParseBytes(out.Bytes())
	if err != nil {
		t.Fatalf("output is not GEDCOM: %v", err)
	}
	if len(doc.Warnings) != 0 {
		t.Errorf("output has warnings: %v", doc.Warnings)
	}
	if tr := tree.Build(doc); len(tr.People) != 200 || len(tr.Families) == 0 {
		t.Errorf("got %d people and %d families", len(tr.People), len(tr.Families))
	}

	// The same seed gives the same file.
	var again bytes.Buffer
	if err := run([]string{"-n", "200", "-seed", "7"}, &again, &log, 2025); err != nil || !bytes.Equal(out.Bytes(), again.Bytes()) {
		t.Error("output must be deterministic for a seed")
	}
}

func TestRunErrors(t *testing.T) {
	for name, args := range map[string][]string{
		"zero people":  {"-n", "0"},
		"not a number": {"-n", "many"},
		"unknown flag": {"-x"},
	} {
		if err := run(args, &bytes.Buffer{}, &bytes.Buffer{}, 2025); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
