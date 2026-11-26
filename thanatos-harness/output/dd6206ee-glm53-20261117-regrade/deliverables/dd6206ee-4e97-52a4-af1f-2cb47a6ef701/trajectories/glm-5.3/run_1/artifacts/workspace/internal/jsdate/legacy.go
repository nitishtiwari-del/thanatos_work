package jsdate

import "strings"

// The legacy reader accepts the human formats V8 falls back to: month and
// weekday names, numeric dates joined by - or /, times, GMT/UTC/EST style
// zone names and parenthesised comments.

type legKind int

const (
	legNumber legKind = iota
	legDateSeq
	legTime
	legOffset
	legMonth
	legWeekday
	legTZ
)

type legTok struct {
	kind   legKind
	digits string   // legNumber
	nums   []string // legDateSeq
	seps   byte     // legDateSeq separator
	val    int      // month value, tz offset in minutes
	utcish bool     // GMT/UTC/UT style zone that may take a numeric offset
	hour   string
	minute string
	second string
	frac   string
}

var monthPrefixes = []string{"jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"}
var weekdayPrefixes = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

// tzZones maps zone names to offsets in minutes (east positive).
var tzZones = []struct {
	name string
	off  int
}{
	{"gmt", 0}, {"utc", 0}, {"ut", 0}, {"z", 0},
	{"est", -300}, {"edt", -240}, {"cst", -360}, {"cdt", -300},
	{"mst", -420}, {"mdt", -360}, {"pst", -480}, {"pdt", -420},
}

// parseLegacy mirrors V8's keyword-based fallback parser.
func parseLegacy(s string) (int64, bool) {
	toks, ok := lexLegacy(s)
	if !ok {
		return 0, false
	}
	month, day, year := 0, 1, 0
	seenMonth, seenDay, seenYear := false, false, false
	monthFromSeq := false
	hour, minute, second, ms := 0, 0, 0, 0
	seenTime := false
	tzOff, tzSet := 0, false
	seenSeq := false

	for i := 0; i < len(toks); i++ {
		t := toks[i]
		switch t.kind {
		case legMonth:
			// A month keyword replaces a numeric date group wholesale, so its
			// day resets; a keyword-parsed date keeps its day.
			if monthFromSeq {
				day, seenDay = 1, true
			}
			month, seenMonth, monthFromSeq = t.val, true, false
		case legWeekday:
			// Weekday names are decorative.
		case legTZ:
			if !tzSet || t.val != tzOff {
				tzOff, tzSet = t.val, true
				if t.utcish && i+1 < len(toks) && toks[i+1].kind == legOffset {
					tzOff = toks[i+1].val
					i++
				}
			}
		case legOffset:
			if !tzSet {
				tzOff, tzSet = t.val, true
			}
		case legDateSeq:
			if seenSeq || seenMonth || seenDay || seenYear {
				return 0, false
			}
			seenSeq = true
			if len(t.nums[0]) >= 4 {
				y, ok := adjustYear(number(t.nums[0]))
				if !ok || len(t.nums) < 2 {
					return 0, false
				}
				m := number(t.nums[1])
				if m < 1 || m > 12 {
					return 0, false
				}
				year, month, seenYear, seenMonth, monthFromSeq = y, m, true, true, true
				if len(t.nums) >= 3 {
					d := number(t.nums[2])
					if d < 1 || d > 31 {
						return 0, false
					}
					day, seenDay = d, true
				}
			} else {
				if len(t.nums) < 3 {
					return 0, false
				}
				m, d := number(t.nums[0]), number(t.nums[1])
				if m < 1 || m > 12 || d < 1 || d > 31 {
					return 0, false
				}
				y, ok := adjustYear(number(t.nums[2]))
				if !ok {
					return 0, false
				}
				month, day, year = m, d, y
				seenMonth, seenDay, seenYear, monthFromSeq = true, true, true, true
			}
		case legNumber:
			if seenTime {
				continue
			}
			yearSlot := len(t.digits) >= 4
			if seenMonth {
				switch {
				case yearSlot:
					if seenYear {
						return 0, false
					}
					y, ok := adjustYear(number(t.digits))
					if !ok {
						return 0, false
					}
					year, seenYear = y, true
				case !seenDay:
					v := number(t.digits)
					if v < 1 || v > 31 {
						return 0, false
					}
					day, seenDay = v, true
				case !seenYear:
					y, ok := adjustYear(number(t.digits))
					if !ok {
						return 0, false
					}
					year, seenYear = y, true
				default:
					return 0, false
				}
			} else {
				switch {
				case yearSlot:
					if seenYear {
						return 0, false
					}
					y, ok := adjustYear(number(t.digits))
					if !ok {
						return 0, false
					}
					year, seenYear = y, true
				case seenDay:
					if seenYear {
						return 0, false
					}
					y, ok := adjustYear(number(t.digits))
					if !ok {
						return 0, false
					}
					year, seenYear = y, true
				default:
					v := number(t.digits)
					if v < 1 || v > 31 {
						return 0, false
					}
					day, seenDay = v, true
				}
			}
		case legTime:
			if seenTime {
				return 0, false
			}
			seenTime = true
			hour = number(t.hour)
			minute = number(t.minute)
			if len(t.hour) > 2 || hour > 99 {
				return 0, false
			}
			if minute > 59 {
				return 0, false
			}
			if t.second != "" {
				sec := number(t.second)
				if sec > 59 {
					sec, ms = 0, 0
				} else if t.frac != "" {
					ms = fractionMillis(t.frac)
				}
				second = sec
			}
		}
	}
	if !seenMonth || !seenYear {
		return 0, false
	}
	total := makeDay(year, month, day, hour, minute, second, ms)
	if tzSet {
		total -= int64(tzOff) * 60000
	}
	return total, true
}

// adjustYear applies the two-digit year rule: 0-49 becomes 2000+, 50-99 1900+.
// Years above 99999 are rejected.
func adjustYear(y int) (int, bool) {
	switch {
	case y <= 49:
		return y + 2000, true
	case y <= 99:
		return y + 1900, true
	case y <= 99999:
		return y, true
	}
	return 0, false
}

func lexLegacy(s string) ([]legTok, bool) {
	var toks []legTok
	i := 0
	for i < len(s) {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == ',' || c == ';':
			i++
		case c == '(':
			end := strings.IndexByte(s[i:], ')')
			if end < 0 {
				return nil, false
			}
			i += end + 1
		case isAlpha(c):
			j := i
			for j < len(s) && isAlpha(s[j]) {
				j++
			}
			run := strings.ToLower(s[i:j])
			i = j
			if m, ok := matchPrefix(run, monthPrefixes); ok {
				toks = append(toks, legTok{kind: legMonth, val: m + 1})
				continue
			}
			if _, ok := matchPrefix(run, weekdayPrefixes); ok {
				toks = append(toks, legTok{kind: legWeekday})
				continue
			}
			off, ok := tzLookup(run)
			if !ok {
				return nil, false
			}
			toks = append(toks, legTok{kind: legTZ, val: off, utcish: run != "z"})
		case isDigit(c):
			j := i
			for j < len(s) && isDigit(s[j]) {
				j++
			}
			if j < len(s) && s[j] == ':' {
				tok, ni, ok := lexTime(s, i)
				if !ok {
					return nil, false
				}
				toks = append(toks, tok)
				i = ni
				continue
			}
			if j < len(s) && (s[j] == '-' || s[j] == '/') && j+1 < len(s) && isDigit(s[j+1]) {
				seq, ni, ok := lexDateSeq(s, i)
				if !ok {
					return nil, false
				}
				toks = append(toks, seq)
				i = ni
				continue
			}
			toks = append(toks, legTok{kind: legNumber, digits: s[i:j]})
			i = j
		case c == '+' || c == '-':
			off, ni, ok := lexOffset(s, i)
			if !ok {
				return nil, false
			}
			toks = append(toks, legTok{kind: legOffset, val: off})
			i = ni
		default:
			return nil, false
		}
	}
	return toks, true
}

func isAlpha(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }

// matchPrefix reports the index of the name the run starts with.
func matchPrefix(run string, names []string) (int, bool) {
	if len(run) < 3 {
		return 0, false
	}
	for i, name := range names {
		if strings.HasPrefix(run, name) {
			return i, true
		}
	}
	return 0, false
}

func tzLookup(run string) (int, bool) {
	if run == "z" {
		return 0, true
	}
	for _, z := range tzZones {
		if strings.HasPrefix(run, z.name) {
			return z.off, true
		}
	}
	return 0, false
}

// lexTime reads digits ':' digits (':' digits ('.' digits)?)?.
func lexTime(s string, i int) (legTok, int, bool) {
	j := i
	for j < len(s) && isDigit(s[j]) {
		j++
	}
	hour := s[i:j]
	if j >= len(s) || s[j] != ':' {
		return legTok{}, 0, false
	}
	j++
	k := j
	for k < len(s) && isDigit(s[k]) {
		k++
	}
	if k == j {
		return legTok{}, 0, false
	}
	minute := s[j:k]
	j = k
	second, frac := "", ""
	if j < len(s) && s[j] == ':' {
		j++
		k = j
		for k < len(s) && isDigit(s[k]) {
			k++
		}
		if k == j {
			return legTok{}, 0, false
		}
		second = s[j:k]
		j = k
		if j < len(s) && s[j] == '.' {
			j++
			k = j
			for k < len(s) && isDigit(s[k]) {
				k++
			}
			if k == j {
				return legTok{}, 0, false
			}
			frac = s[j:k]
			j = k
		}
	}
	return legTok{kind: legTime, hour: hour, minute: minute, second: second, frac: frac}, j, true
}

// lexDateSeq reads up to three numbers joined by the same separator.
func lexDateSeq(s string, i int) (legTok, int, bool) {
	var nums []string
	sep := byte(0)
	j := i
	for {
		k := j
		for k < len(s) && isDigit(s[k]) {
			k++
		}
		if k == j {
			return legTok{}, 0, false
		}
		nums = append(nums, s[j:k])
		j = k
		if j < len(s) && (s[j] == '-' || s[j] == '/') {
			if sep == 0 {
				sep = s[j]
			} else if sep != s[j] {
				break
			}
			if j+1 >= len(s) || !isDigit(s[j+1]) || len(nums) == 3 {
				break
			}
			j++
			continue
		}
		break
	}
	return legTok{kind: legDateSeq, nums: nums, seps: sep}, j, true
}

// lexOffset reads a signed zone offset: ±H, ±HH, ±HHMM or ±HH:MM (east positive).
func lexOffset(s string, i int) (int, int, bool) {
	sign := 1
	if s[i] == '-' {
		sign = -1
	}
	j := i + 1
	k := j
	for k < len(s) && isDigit(s[k]) {
		k++
	}
	if k == j {
		return 0, 0, false
	}
	digits := s[j:k]
	var oh, om, next int
	switch {
	case k < len(s) && s[k] == ':':
		if len(digits) > 2 || !digitsAt(s, k+1, 2) {
			return 0, 0, false
		}
		oh, om = number(digits), number(s[k+1:k+3])
		next = k + 3
	case len(digits) <= 2:
		oh, om, next = number(digits), 0, k
	case len(digits) == 4:
		oh, om, next = number(digits[:2]), number(digits[2:]), k
	default:
		return 0, 0, false
	}
	if oh > 23 || om > 59 {
		return 0, 0, false
	}
	return sign * (oh*60 + om), next, true
}
