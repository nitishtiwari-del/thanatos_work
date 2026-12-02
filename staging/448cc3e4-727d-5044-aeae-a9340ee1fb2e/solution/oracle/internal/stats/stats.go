package stats

import (
	"sort"
)

const (
	PaletteSize   = 7
	PaletteOffset = 11
)

// Record is one decoded DOM node line.
type Record struct {
	Tag       string
	Text      string
	OrderSeed int
}

// Body is the per-tag aggregate.
type Body struct {
	Count      int
	TotalWidth int
	Mean       float64
	Colours    []int
}

// Summary keeps first-seen tag order, which a bare map cannot.
type Summary struct {
	Order []string
	Body  map[string]Body
}

// ColourFor folds the remainder back into [0, PaletteSize).
// Go's % keeps the dividend's sign, matching Java %; Java's Math.floorMod folds
// it non-negative, so the port folds too.
func ColourFor(orderSeed int) int {
	r := (orderSeed - PaletteOffset) % PaletteSize
	if r < 0 {
		r += PaletteSize
	}
	return r
}

// Width counts UTF-16 code units, the way Java String.length() does: a code
// point above U+FFFF occupies a surrogate pair and counts as two.
func Width(text string) int {
	units := 0
	for _, r := range text {
		if r > 0xFFFF {
			units += 2
		} else {
			units++
		}
	}
	return units
}

// MeanWidth is the mean of the integer widths, reported to one decimal place
// with Java Math.round semantics (half away from zero on the scaled value).
func MeanWidth(widths []int) float64 {
	if len(widths) == 0 {
		return 0.0
	}
	total := 0
	for _, w := range widths {
		total += w
	}
	mean := float64(total) / float64(len(widths))
	scaled := mean * 10.0
	rounded := javaRound(scaled)
	return float64(rounded) / 10.0
}

// javaRound reproduces Java Math.round(double): floor(x + 0.5).
func javaRound(x float64) int64 {
	return int64(floor(x + 0.5))
}

func floor(x float64) float64 {
	i := int64(x)
	if float64(i) > x {
		i--
	}
	return float64(i)
}

// Summarise groups by tag, preserving first-seen order.
func Summarise(records []Record) Summary {
	summary := Summary{Order: []string{}, Body: map[string]Body{}}
	grouped := map[string][]Record{}
	for _, record := range records {
		if _, seen := grouped[record.Tag]; !seen {
			summary.Order = append(summary.Order, record.Tag)
		}
		grouped[record.Tag] = append(grouped[record.Tag], record)
	}

	for _, tag := range summary.Order {
		rows := grouped[tag]
		widths := make([]int, 0, len(rows))
		seen := map[int]bool{}
		colours := []int{}
		total := 0
		for _, row := range rows {
			w := Width(row.Text)
			widths = append(widths, w)
			total += w
			colour := ColourFor(row.OrderSeed)
			if !seen[colour] {
				seen[colour] = true
				colours = append(colours, colour)
			}
		}
		sort.Ints(colours)
		summary.Body[tag] = Body{
			Count:      len(rows),
			TotalWidth: total,
			Mean:       MeanWidth(widths),
			Colours:    colours,
		}
	}
	return summary
}

// TailRow is one row of the tail listing.
type TailRow struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

// Tail sorts by descending count with a STABLE sort, so equal counts keep
// first-seen order exactly as Java's List.sort does.
func Tail(summary Summary, limit int) []TailRow {
	rows := make([]TailRow, 0, len(summary.Order))
	for _, tag := range summary.Order {
		rows = append(rows, TailRow{Tag: tag, Count: summary.Body[tag].Count})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Count > rows[j].Count })
	if limit < 0 {
		limit = 0
	}
	if limit > len(rows) {
		limit = len(rows)
	}
	return rows[:limit]
}
