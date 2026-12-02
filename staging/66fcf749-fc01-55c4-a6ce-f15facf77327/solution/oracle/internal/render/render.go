package render

import (
	"sort"
	"strconv"
	"unicode/utf16"

	"ansikit/internal/styles"
)

// Report is the width measurement measure emits.
type Report struct {
	Units int
	Runes int
	Ratio float64
}

// Segment is one resolved style: its opening escape and ordering weight.
type Segment struct {
	Open   string
	Weight int
}

// Composition keeps first-seen style order, which a bare map cannot.
type Composition struct {
	Order    []string
	Segments map[string]Segment
}

// Measure reports the payload width as JavaScript measures it: String#length
// counts UTF-16 code units, so an astral rune counts as two.
func Measure(payload string) Report {
	runes := []rune(payload)
	units := len(utf16.Encode(runes))
	ratio := 0.0
	if len(runes) != 0 {
		ratio = float64(units) / float64(len(runes))
	}
	return Report{Units: units, Runes: len(runes), Ratio: ratio}
}

// Compose resolves a style chain to one segment per name in first-seen order.
// An unknown name is reported so the CLI can exit 3.
func Compose(names []string) (Composition, string, bool) {
	comp := Composition{Order: []string{}, Segments: map[string]Segment{}}
	for _, name := range names {
		style, ok := styles.Table[name]
		if !ok {
			return comp, name, false
		}
		if _, seen := comp.Segments[name]; !seen {
			comp.Order = append(comp.Order, name)
		}
		comp.Segments[name] = Segment{
			Open:   "\u001b[" + strconv.Itoa(style.Open) + "m",
			Weight: style.Weight,
		}
	}
	return comp, "", true
}

// Row is one ranked style.
type Row struct {
	Name   string
	Weight int
}

// Rank orders the composed segments by descending weight with a STABLE sort, so
// equal weights keep the first-seen order Compose produced.
func Rank(comp Composition) []Row {
	rows := make([]Row, 0, len(comp.Order))
	for _, name := range comp.Order {
		rows = append(rows, Row{Name: name, Weight: comp.Segments[name].Weight})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Weight > rows[j].Weight })
	return rows
}

// Wrap concatenates the opening codes in first-seen order, the payload, then the
// reset, reproducing chalk's openAll + string + closeAll shape.
func Wrap(comp Composition, payload string) string {
	open := ""
	for _, name := range comp.Order {
		open += comp.Segments[name].Open
	}
	close := ""
	if len(comp.Order) > 0 {
		close = "\u001b[0m"
	}
	return open + payload + close
}

// PyFloat is not used; FormatRatio renders the ratio the way JSON.stringify
// does: shortest round-trip, whole values with no trailing .0.
func FormatRatio(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}
