package sample

import (
	"bytes"
	"testing"

	"github.com/abrauner/gedcom2html/internal/gedcom"
	"github.com/abrauner/gedcom2html/internal/tree"
)

func TestGenerate(t *testing.T) {
	var a, b bytes.Buffer
	if err := Generate(&a, 500, 7, 2025); err != nil {
		t.Fatal(err)
	}
	Generate(&b, 500, 7, 2025)
	if !bytes.Equal(a.Bytes(), b.Bytes()) {
		t.Error("output must be deterministic for a seed")
	}
	doc, err := gedcom.ParseBytes(a.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Warnings) != 0 {
		t.Errorf("generated file has warnings: %v", doc.Warnings)
	}
	tr := tree.Build(doc)
	if len(tr.People) != 500 || len(tr.Families) == 0 {
		t.Fatalf("got %d people, %d families", len(tr.People), len(tr.Families))
	}
	for _, f := range tr.Families {
		if f.Husband == nil || f.Wife == nil {
			t.Fatalf("family %s lacks a partner", f.ID)
		}
	}
}
