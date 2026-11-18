// Package gedcom implements a tolerant, dependency-free reader for GEDCOM
// files (5.5, 5.5.1 and 7.0 as well as the usual vendor dialects).
package gedcom

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// Node is one GEDCOM line together with its subordinate lines.
type Node struct {
	Level    int
	Xref     string // record identifier without the surrounding @, if any
	Tag      string // upper-cased tag
	Value    string // line value with CONT/CONC lines already merged
	Children []*Node
	Line     int // 1-based line number in the source
}

// Document is a parsed GEDCOM file.
type Document struct {
	Records  []*Node // level-0 records in file order
	Encoding string
	Warnings []string

	byXref map[string]*Node
}

// ErrNotGEDCOM is returned when the input contains no GEDCOM records.
var ErrNotGEDCOM = errors.New("input does not look like a GEDCOM file")

const maxWarnings = 50

var bom = string(rune(0xFEFF))

// ParseFile reads and parses the GEDCOM file at path.
func ParseFile(path string) (*Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseBytes(data)
}

// Parse reads all of r and parses it as GEDCOM.
func Parse(r io.Reader) (*Document, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return ParseBytes(data)
}

// ParseBytes parses raw GEDCOM data in any supported encoding.
func ParseBytes(data []byte) (*Document, error) {
	text, enc := Decode(data)
	doc := &Document{Encoding: enc, byXref: make(map[string]*Node)}

	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	var stack []*Node // stack[i] is the most recent node at level i
	var last *Node
	lineNo := 0
	for len(text) > 0 {
		var line string
		if i := strings.IndexByte(text, '\n'); i >= 0 {
			line, text = text[:i], text[i+1:]
		} else {
			line, text = text, ""
		}
		lineNo++
		trimmed := strings.TrimLeft(line, " \t"+bom)
		if strings.TrimSpace(trimmed) == "" {
			continue
		}
		n, ok := parseLine(trimmed)
		if !ok {
			// Some programs break long values without CONT; keep the text.
			if last != nil {
				last.Value += "\n" + strings.TrimRight(line, " \t")
				doc.warnf("line %d: no level/tag, treated as continuation", lineNo)
			} else {
				doc.warnf("line %d: ignored (not a GEDCOM line)", lineNo)
			}
			continue
		}
		n.Line = lineNo

		if n.Level > len(stack) {
			if len(stack) == 0 {
				doc.warnf("line %d: ignored (level %d before any record)", lineNo, n.Level)
				continue
			}
			doc.warnf("line %d: level jumps from %d to %d", lineNo, len(stack)-1, n.Level)
			n.Level = len(stack)
		}
		if n.Level > 0 && n.Xref == "" && (n.Tag == "CONT" || n.Tag == "CONC") {
			parent := stack[n.Level-1]
			if n.Tag == "CONT" {
				parent.Value += "\n"
			}
			parent.Value += n.Value
			last = parent
			continue
		}
		stack = stack[:n.Level]
		if n.Level == 0 {
			doc.Records = append(doc.Records, n)
			if n.Xref != "" {
				if _, dup := doc.byXref[n.Xref]; dup {
					doc.warnf("line %d: duplicate record id @%s@", lineNo, n.Xref)
				} else {
					doc.byXref[n.Xref] = n
				}
			}
		} else {
			parent := stack[n.Level-1]
			parent.Children = append(parent.Children, n)
		}
		stack = append(stack, n)
		last = n
	}
	if len(doc.Records) == 0 {
		return nil, ErrNotGEDCOM
	}
	return doc, nil
}

func (d *Document) warnf(format string, args ...any) {
	if len(d.Warnings) < maxWarnings {
		d.Warnings = append(d.Warnings, fmt.Sprintf(format, args...))
	}
}

// Record returns the level-0 record with the given identifier (with or
// without surrounding @ signs), or nil.
func (d *Document) Record(xref string) *Node {
	return d.byXref[strings.Trim(xref, "@")]
}

// parseLine splits "level [@xref@] tag [value]".
func parseLine(s string) (*Node, bool) {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 || i > 2 || i >= len(s) || (s[i] != ' ' && s[i] != '\t') {
		return nil, false
	}
	level := 0
	for _, c := range s[:i] {
		level = level*10 + int(c-'0')
	}
	rest := strings.TrimLeft(s[i:], " \t")
	n := &Node{Level: level}
	if strings.HasPrefix(rest, "@") {
		end := strings.IndexByte(rest[1:], '@')
		if end < 0 {
			return nil, false
		}
		n.Xref = rest[1 : 1+end]
		rest = strings.TrimLeft(rest[end+2:], " \t")
	}
	tag := rest
	value := ""
	if j := strings.IndexAny(rest, " \t"); j >= 0 {
		tag, value = rest[:j], rest[j+1:]
	}
	if tag == "" {
		return nil, false
	}
	n.Tag = strings.ToUpper(tag)
	if !IsPointer(strings.TrimSpace(value)) {
		value = strings.ReplaceAll(value, "@@", "@")
	}
	n.Value = strings.TrimRight(value, " \t")
	return n, true
}

// IsPointer reports whether v is a cross-reference such as "@I1@".
func IsPointer(v string) bool {
	return len(v) >= 3 && v[0] == '@' && v[len(v)-1] == '@' &&
		!strings.Contains(v[1:len(v)-1], "@") && v[1] != '#'
}

// Child returns the first direct child with the given tag, or nil.
func (n *Node) Child(tag string) *Node {
	if n == nil {
		return nil
	}
	for _, c := range n.Children {
		if c.Tag == tag {
			return c
		}
	}
	return nil
}

// ChildValue returns the trimmed value of the first child with the tag.
func (n *Node) ChildValue(tag string) string {
	if c := n.Child(tag); c != nil {
		return strings.TrimSpace(c.Value)
	}
	return ""
}

// ChildrenByTag returns all direct children with the given tag.
func (n *Node) ChildrenByTag(tag string) []*Node {
	var out []*Node
	for _, c := range n.Children {
		if c.Tag == tag {
			out = append(out, c)
		}
	}
	return out
}

// Pointer returns the referenced record id if the node's value is a
// cross-reference, otherwise "".
func (n *Node) Pointer() string {
	v := strings.TrimSpace(n.Value)
	if IsPointer(v) {
		return v[1 : len(v)-1]
	}
	return ""
}
