package suite

import (
	"fmt"

	"conduit/internal/rng"
)

// field is one schema field of a generated program.
type field struct {
	name  string
	typ   string // int, decimal, string, bool, string?, list<string>, list<ItemN>
	annot string // location annotation, possibly empty
}

// Model is the shape of one generated program before it is rendered.
// The cross-check runner reuses it to build expressions and inputs.
type Model struct {
	N                    int
	In, Item, Out        string
	Map, Flow            string
	InFmt, OutFmt        string
	InFields, ItemFields []field
	OutFields            []field
	HasItems, HasTags    bool
	HasNote              bool
	Indent               string
	CRLF, BOM            bool
	IfSkip               bool
	Parallel             int
	Comments             bool
}

var scalarPool = []string{"name", "city", "amount", "qty", "price", "code",
	"label", "region", "status", "score", "weight", "rate", "active", "level",
	"title", "zone", "unit", "depth", "batch", "grade"}

var outPool = []string{"label", "total", "flag", "summary", "grade",
	"weight_sum", "tag_count", "ratio", "band", "headline"}

var scalarTypes = []string{"int", "decimal", "string", "bool"}

// constraints a kind puts on the model.
type need struct {
	fmt     string // required input format, "" for any
	notJSON bool   // input must be xml or csv
	items   bool
	note    bool
}

func newModel(r *rng.R, n int, nd need) *Model {
	m := &Model{
		N: n, In: fmt.Sprintf("In%d", n), Item: fmt.Sprintf("Item%d", n),
		Out: fmt.Sprintf("Out%d", n), Map: fmt.Sprintf("m%d", n), Flow: fmt.Sprintf("f%d", n),
		Indent: rng.Pick(r, []string{"  ", "  ", "    ", "\t"}),
		CRLF:   r.Chance(10), BOM: r.Chance(5), IfSkip: r.Chance(20),
		Comments: r.Chance(40),
	}
	switch {
	case nd.fmt != "":
		m.InFmt = nd.fmt
	case nd.items:
		m.InFmt = rng.Pick(r, []string{"xml", "json"})
	case nd.notJSON:
		m.InFmt = rng.Pick(r, []string{"xml", "csv"})
	default:
		m.InFmt = rng.Pick(r, []string{"xml", "xml", "json", "csv"})
	}
	m.OutFmt = rng.Pick(r, []string{"json", "json", "csv"})
	if r.Chance(30) {
		m.Parallel = rng.Pick(r, []int{1, 2, 4, 8, 64})
	}
	m.HasNote = nd.note || r.Chance(35)
	if m.InFmt != "csv" {
		m.HasItems = nd.items || r.Chance(60)
		m.HasTags = r.Chance(40)
	}
	m.buildInput(r)
	m.buildOutput(r)
	return m
}

func (m *Model) buildInput(r *rng.R) {
	m.InFields = []field{{name: "id", typ: "int", annot: m.loc(r, "id", 0, true)}}
	names := append([]string(nil), scalarPool...)
	rng.Shuffle(r, names)
	k := r.Range(2, 5)
	for i := 0; i < k; i++ {
		m.InFields = append(m.InFields, field{name: names[i], typ: rng.Pick(r, scalarTypes),
			annot: m.loc(r, names[i], i+1, true)})
	}
	if m.HasNote {
		m.InFields = append(m.InFields, field{name: "note", typ: "string?", annot: m.loc(r, "note", len(m.InFields), false)})
	}
	if m.HasTags {
		a := ""
		if m.InFmt == "xml" {
			a = `@path("tags/tag")`
		}
		m.InFields = append(m.InFields, field{name: "tags", typ: "list<string>", annot: a})
	}
	if m.HasItems {
		a := ""
		if m.InFmt == "xml" {
			a = `@path("items/item")`
		}
		m.InFields = append(m.InFields, field{name: "items", typ: "list<" + m.Item + ">", annot: a})
		m.ItemFields = []field{
			{name: "sku", typ: "string", annot: m.loc(r, "sku", 0, false)},
			{name: "qty", typ: "int", annot: m.loc(r, "qty", 1, false)},
			{name: "price", typ: "decimal", annot: m.loc(r, "price", 2, false)},
		}
	}
}

// loc returns a location annotation for a field of the input format.
func (m *Model) loc(r *rng.R, name string, col int, attrOK bool) string {
	switch m.InFmt {
	case "xml":
		if attrOK && r.Chance(30) {
			return fmt.Sprintf("@attr(%q)", name)
		}
		return fmt.Sprintf("@path(%q)", name)
	case "json":
		if r.Chance(40) {
			return fmt.Sprintf("@key(%q)", name)
		}
		return ""
	}
	if r.Chance(30) {
		return fmt.Sprintf("@index(%d)", col)
	}
	return fmt.Sprintf("@col(%q)", name)
}

func (m *Model) buildOutput(r *rng.R) {
	m.OutFields = []field{{name: "id", typ: "int", annot: m.outLoc("id")}}
	names := append([]string(nil), outPool...)
	rng.Shuffle(r, names)
	k := r.Range(1, 4)
	for i := 0; i < k; i++ {
		m.OutFields = append(m.OutFields, field{name: names[i], typ: rng.Pick(r, scalarTypes), annot: m.outLoc(names[i])})
	}
	if m.OutFmt == "json" && m.HasItems && r.Chance(50) {
		m.OutFields = append(m.OutFields, field{name: "skus", typ: "list<string>"})
	}
	if m.OutFmt == "json" && r.Chance(25) {
		m.OutFields = append(m.OutFields, field{name: "remark", typ: "string?"})
	}
}

func (m *Model) outLoc(name string) string {
	if m.OutFmt == "csv" {
		return fmt.Sprintf("@col(%q)", name)
	}
	return ""
}

func (m *Model) ext(format string) string {
	switch format {
	case "json":
		return "ndjson"
	case "xml":
		return "xml"
	}
	return "csv"
}
