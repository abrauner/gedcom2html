package gedcom

import (
	"encoding/binary"
	"errors"
	"strings"
	"testing"
	"unicode/utf16"
)

func mustParse(t *testing.T, data string) *Document {
	t.Helper()
	doc, err := ParseBytes([]byte(data))
	if err != nil {
		t.Fatalf("ParseBytes: %v", err)
	}
	return doc
}

func TestParseStructure(t *testing.T) {
	doc := mustParse(t, "0 HEAD\n1 CHAR UTF-8\n0 @I1@ INDI\n1 NAME John /Doe/\n1 BIRT\n2 DATE 1 JAN 1900\n2 PLAC Town\n1 FAMS @F1@\n0 @F1@ FAM\n1 HUSB @I1@\n0 TRLR\n")
	if len(doc.Records) != 4 {
		t.Fatalf("got %d records, want 4", len(doc.Records))
	}
	indi := doc.Record("@I1@")
	if indi == nil || indi.Tag != "INDI" || indi.Xref != "I1" {
		t.Fatalf("Record(@I1@) = %+v", indi)
	}
	if doc.Record("I1") != indi {
		t.Error("Record should accept ids without @")
	}
	if got := indi.ChildValue("NAME"); got != "John /Doe/" {
		t.Errorf("NAME = %q", got)
	}
	birt := indi.Child("BIRT")
	if birt == nil || birt.ChildValue("DATE") != "1 JAN 1900" || birt.ChildValue("PLAC") != "Town" {
		t.Errorf("BIRT parsed wrong: %+v", birt)
	}
	if birt.Level != 1 || birt.Child("DATE").Level != 2 || birt.Child("DATE").Line != 6 {
		t.Errorf("level/line bookkeeping wrong")
	}
	if got := indi.Child("FAMS").Pointer(); got != "F1" {
		t.Errorf("Pointer = %q, want F1", got)
	}
	if indi.Child("NAME").Pointer() != "" {
		t.Error("NAME must not be a pointer")
	}
	if indi.Child("NOPE") != nil || indi.ChildValue("NOPE") != "" || len(indi.ChildrenByTag("FAMS")) != 1 {
		t.Error("child lookup helpers wrong")
	}
	if len(doc.Warnings) != 0 {
		t.Errorf("unexpected warnings: %v", doc.Warnings)
	}
}

func TestParseContinuationLines(t *testing.T) {
	doc := mustParse(t, "0 @N1@ NOTE First\n1 CONC  part\n1 CONT Second line\n1 CONT\n1 CONT Fourth\n0 @I1@ INDI\n1 NOTE a\n2 CONT b\n1 SEX M\n")
	if got, want := doc.Record("N1").Value, "First part\nSecond line\n\nFourth"; got != want {
		t.Errorf("note = %q, want %q", got, want)
	}
	if n := doc.Record("N1"); len(n.Children) != 0 {
		t.Errorf("CONT/CONC must be merged, got %d children", len(n.Children))
	}
	indi := doc.Record("I1")
	if got := indi.ChildValue("NOTE"); got != "a\nb" {
		t.Errorf("nested note = %q", got)
	}
	if indi.ChildValue("SEX") != "M" {
		t.Error("line after continuation attached to wrong parent")
	}
}

func TestParseLineEndingsAndWhitespace(t *testing.T) {
	for name, data := range map[string]string{
		"crlf":      "0 HEAD\r\n0 @I1@ INDI\r\n1 NAME A /B/\r\n0 TRLR\r\n",
		"cr":        "0 HEAD\r0 @I1@ INDI\r1 NAME A /B/\r0 TRLR\r",
		"no final":  "0 HEAD\n0 @I1@ INDI\n1 NAME A /B/\n0 TRLR",
		"indented":  "0 HEAD\n0 @I1@ INDI\n    1 NAME A /B/\n\n\n0 TRLR\n",
		"bom":       "\xEF\xBB\xBF0 HEAD\n0 @I1@ INDI\n1 NAME A /B/\n0 TRLR\n",
		"tabs":      "0 HEAD\n0\t@I1@\tINDI\n1\tNAME\tA /B/\n0 TRLR\n",
		"lowercase": "0 head\n0 @I1@ indi\n1 name A /B/\n0 trlr\n",
		"trailing":  "0 HEAD\n0 @I1@ INDI\n1 NAME A /B/   \n0 TRLR\n",
	} {
		t.Run(name, func(t *testing.T) {
			doc := mustParse(t, data)
			if len(doc.Records) != 3 {
				t.Fatalf("got %d records, want 3", len(doc.Records))
			}
			if got := doc.Record("I1").ChildValue("NAME"); got != "A /B/" {
				t.Errorf("NAME = %q", got)
			}
		})
	}
}

func TestParseTolerance(t *testing.T) {
	t.Run("broken long line", func(t *testing.T) {
		doc := mustParse(t, "0 @I1@ INDI\n1 NOTE first\nrest of the note\n1 SEX F\n")
		if got := doc.Record("I1").ChildValue("NOTE"); got != "first\nrest of the note" {
			t.Errorf("NOTE = %q", got)
		}
		if len(doc.Warnings) != 1 {
			t.Errorf("want 1 warning, got %v", doc.Warnings)
		}
	})
	t.Run("level jump", func(t *testing.T) {
		doc := mustParse(t, "0 @I1@ INDI\n3 NAME A /B/\n1 SEX F\n")
		indi := doc.Record("I1")
		if indi.ChildValue("NAME") != "A /B/" || indi.ChildValue("SEX") != "F" {
			t.Errorf("level jump not repaired: %+v", indi.Children)
		}
		if len(doc.Warnings) == 0 {
			t.Error("expected a warning")
		}
	})
	t.Run("garbage before first record", func(t *testing.T) {
		doc := mustParse(t, "garbage\n1 ORPHAN x\n0 @I1@ INDI\n")
		if len(doc.Records) != 1 {
			t.Errorf("got %d records", len(doc.Records))
		}
	})
	t.Run("duplicate id keeps first", func(t *testing.T) {
		doc := mustParse(t, "0 @I1@ INDI\n1 SEX M\n0 @I1@ INDI\n1 SEX F\n")
		if doc.Record("I1").ChildValue("SEX") != "M" || len(doc.Warnings) != 1 {
			t.Errorf("duplicate handling wrong: %v", doc.Warnings)
		}
	})
	t.Run("escaped at sign", func(t *testing.T) {
		doc := mustParse(t, "0 @I1@ INDI\n1 EMAIL me@@example.org\n1 BIRT\n2 DATE @#DJULIAN@ 1 JAN 1700\n")
		indi := doc.Record("I1")
		if got := indi.ChildValue("EMAIL"); got != "me@example.org" {
			t.Errorf("EMAIL = %q", got)
		}
		if indi.Child("BIRT").Child("DATE").Pointer() != "" {
			t.Error("calendar escape is not a pointer")
		}
	})
	t.Run("warnings are capped", func(t *testing.T) {
		doc := mustParse(t, "0 @I1@ INDI\n"+strings.Repeat("junk\n", 500))
		if len(doc.Warnings) != maxWarnings {
			t.Errorf("got %d warnings", len(doc.Warnings))
		}
	})
}

func TestParseRejectsNonGEDCOM(t *testing.T) {
	for _, data := range []string{"", "\n\n", "<html><body>hello</body></html>", "just some text\nmore text\n"} {
		if _, err := ParseBytes([]byte(data)); !errors.Is(err, ErrNotGEDCOM) {
			t.Errorf("ParseBytes(%q) error = %v, want ErrNotGEDCOM", data, err)
		}
	}
	if _, err := ParseFile("does-not-exist.ged"); err == nil {
		t.Error("ParseFile on a missing file should fail")
	}
}

func TestParseReader(t *testing.T) {
	doc, err := Parse(strings.NewReader("0 HEAD\n0 TRLR\n"))
	if err != nil || len(doc.Records) != 2 {
		t.Fatalf("Parse = %v, %v", doc, err)
	}
}

func utf16Bytes(s string, order binary.AppendByteOrder, bom bool) []byte {
	var out []byte
	if bom {
		out = order.AppendUint16(out, 0xFEFF)
	}
	for _, u := range utf16.Encode([]rune(s)) {
		out = order.AppendUint16(out, u)
	}
	return out
}

func TestEncodings(t *testing.T) {
	const want = "Jürgen /Groß/"
	head := "0 HEAD\n1 CHAR %s\n0 @I1@ INDI\n1 NAME "
	tests := []struct {
		name string
		data []byte
		enc  string
	}{
		{"utf8", []byte(strings.Replace(head, "%s", "UTF-8", 1) + want + "\n"), "UTF-8"},
		{"utf8 declared ansi", []byte(strings.Replace(head, "%s", "ANSI", 1) + want + "\n"), "UTF-8"},
		{"utf16le bom", utf16Bytes(strings.Replace(head, "%s", "UNICODE", 1)+want+"\n", binary.LittleEndian, true), "UTF-16LE"},
		{"utf16be bom", utf16Bytes(strings.Replace(head, "%s", "UNICODE", 1)+want+"\n", binary.BigEndian, true), "UTF-16BE"},
		{"utf16le no bom", utf16Bytes(strings.Replace(head, "%s", "UNICODE", 1)+want+"\n", binary.LittleEndian, false), "UTF-16LE"},
		{"utf16be no bom", utf16Bytes(strings.Replace(head, "%s", "UNICODE", 1)+want+"\n", binary.BigEndian, false), "UTF-16BE"},
		{"cp1252", []byte(strings.Replace(head, "%s", "ANSI", 1) + "J\xFCrgen /Gro\xDF/\n"), "CP1252"},
		{"ansel", []byte(strings.Replace(head, "%s", "ANSEL", 1) + "J\xE8urgen /Gro\xCF/\n"), "ANSEL"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := ParseBytes(tc.data)
			if err != nil {
				t.Fatal(err)
			}
			if doc.Encoding != tc.enc {
				t.Errorf("encoding = %s, want %s", doc.Encoding, tc.enc)
			}
			if got := doc.Record("I1").ChildValue("NAME"); got != want {
				t.Errorf("NAME = %q, want %q", got, want)
			}
		})
	}
}

func TestDecodeDetails(t *testing.T) {
	if got, _ := Decode([]byte("0 HEAD\n1 NOTE \x80 \x93x\x94\n")); !strings.Contains(got, "€ “x”") {
		t.Errorf("CP1252 specials wrong: %q", got)
	}
	// ANSEL: special letters, a precomposable accent and one that is not.
	got := decodeANSEL([]byte("\xA2 \xB5 \xE2e \xF0c \xE5x \xE2\xE8u \xBE"))
	want := "Ø æ é ç x̄ ǘ �"
	if got != want {
		t.Errorf("ANSEL = %q, want %q", got, want)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("disk on fire") }

func TestParseReadErrors(t *testing.T) {
	if _, err := Parse(failingReader{}); err == nil || !strings.Contains(err.Error(), "disk on fire") {
		t.Errorf("Parse must pass on read errors, got %v", err)
	}
	if _, err := ParseFile("testdata/does-not-exist.ged"); err == nil {
		t.Error("ParseFile must fail for a missing file")
	}
}
