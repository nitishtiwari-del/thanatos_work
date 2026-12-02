package stats

import (
	"sort"
	"strconv"
)

const (
	PaletteSize   = 7
	PaletteOffset = 11
)

// Record is one decoded supervision-telemetry line.
type Record struct {
	Proc        string
	UptimeMS    float64
	RestartSeed int
	TS          string
}

// Body is the per-process aggregate.
type Body struct {
	Count   int
	P50     float64
	P90     float64
	Colours []int
}

// Summary keeps first-seen process order, which a bare map cannot.
type Summary struct {
	Order []string
	Body  map[string]Body
}

// ColourFor folds the remainder back into [0, PaletteSize).
// Go's % keeps the dividend's sign; Python's takes the divisor's.
func ColourFor(restartSeed int) int {
	r := (restartSeed - PaletteOffset) % PaletteSize
	if r < 0 {
		r += PaletteSize
	}
	return r
}

// roundHalfToEven reproduces CPython round(x, n).
//
// Scaling by a power of ten first is WRONG and the difference is observable:
// 0.35 is really 0.34999..., but 0.35*10 rounds to exactly 3.5 in float64, so
// a scaled RoundToEven reports 0.4 where CPython reports 0.3. FormatFloat
// rounds the true binary value to the requested number of decimal places with
// ties-to-even, which is the rule CPython's round() applies.
func roundHalfToEven(v float64, places int) float64 {
	rounded, err := strconv.ParseFloat(strconv.FormatFloat(v, 'f', places, 64), 64)
	if err != nil {
		return v
	}
	return rounded
}

// Percentile is nearest-rank, reported to one decimal place.
func Percentile(values []float64, pct int) float64 {
	if len(values) == 0 {
		return 0.0
	}
	ordered := make([]float64, len(values))
	copy(ordered, values)
	sort.Float64s(ordered)
	rank := (pct*len(ordered) + 99) / 100
	if rank < 1 {
		rank = 1
	}
	return roundHalfToEven(ordered[rank-1], 1)
}

// Summarise groups by process, preserving first-seen order.
func Summarise(records []Record) Summary {
	summary := Summary{Order: []string{}, Body: map[string]Body{}}
	grouped := map[string][]Record{}
	for _, record := range records {
		if _, seen := grouped[record.Proc]; !seen {
			summary.Order = append(summary.Order, record.Proc)
		}
		grouped[record.Proc] = append(grouped[record.Proc], record)
	}

	for _, proc := range summary.Order {
		rows := grouped[proc]
		uptimes := make([]float64, 0, len(rows))
		seen := map[int]bool{}
		colours := []int{}
		for _, row := range rows {
			uptimes = append(uptimes, row.UptimeMS)
			colour := ColourFor(row.RestartSeed)
			if !seen[colour] {
				seen[colour] = true
				colours = append(colours, colour)
			}
		}
		sort.Ints(colours)
		summary.Body[proc] = Body{
			Count:   len(rows),
			P50:     Percentile(uptimes, 50),
			P90:     Percentile(uptimes, 90),
			Colours: colours,
		}
	}
	return summary
}

// TailRow is one row of the tail listing.
type TailRow struct {
	Proc  string `json:"proc"`
	Count int    `json:"count"`
}

// Tail sorts by descending count with a STABLE sort, so equal counts keep
// first-seen order exactly as Python's sorted() does.
func Tail(summary Summary, limit int) []TailRow {
	rows := make([]TailRow, 0, len(summary.Order))
	for _, proc := range summary.Order {
		rows = append(rows, TailRow{Proc: proc, Count: summary.Body[proc].Count})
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
