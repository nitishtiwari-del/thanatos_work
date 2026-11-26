// Copyright (c) 2018 Chris O'Hara <cohara87@gmail.com>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package jsdate

import "strings"

// parseISO reads the ISO 8601 forms Date.parse accepts: a date, an optional
// time after T or a space, and an optional zone offset. The syntax is the
// runtime's own extension of the standard's grammar: the year is exactly four
// digits, or six with a sign, and the month and the day are exactly two.
//
// The second result says how the attempt ended: isoOK when the string is an
// ISO date, isoNo when it is not one at all, and isoFatal when the string
// begins with a complete ISO date followed by a sign, which the runtime
// rejects without reading the string with its legacy grammar.
func parseISO(us []uint16) (float64, isoResult) {
	s := make([]byte, 0, len(us))
	for _, c := range us {
		if c > 0x7F {
			return 0, isoNo
		}
		s = append(s, byte(c))
	}
	i := 0
	year, ok := readExtendedYear(s, &i)
	if !ok {
		return 0, isoNo
	}
	month, day := 1, 1
	hasDay := false
	if i < len(s) && s[i] == '-' {
		i++
		m, ok2 := readTwo(s, &i, 12)
		if !ok2 || m < 1 {
			return 0, isoNo
		}
		month = m
		if i < len(s) && s[i] == '-' {
			i++
			d, ok3 := readTwo(s, &i, 31)
			if !ok3 || d < 1 {
				return 0, isoNo
			}
			day = d
			hasDay = true
		}
	}
	if i == len(s) {
		// A date on its own is midnight, UTC.
		t, ok := clamp(TimeFromParts(year, month, day, 0, 0, 0, 0))
		if !ok {
			return 0, isoNo
		}
		return t, isoOK
	}
	// A hyphen directly after a complete date is the one thing the runtime
	// rejects outright instead of reading with its legacy grammar: there the
	// hyphen would be the sign of an hour.
	if s[i] == '-' && hasDay {
		return 0, isoFatal
	}
	// The time part, after T or a space.
	if s[i] != 'T' && s[i] != 't' && s[i] != ' ' {
		return 0, isoNo
	}
	i++
	hour, min, sec, ms, ok2 := readISOTime(s, &i)
	if !ok2 {
		return 0, isoNo
	}
	offset := 0
	switch {
	case i == len(s):
		// No offset: local time, which is UTC here.
	case s[i] == 'Z' || s[i] == 'z':
		i++
	default:
		sign := 0
		if s[i] == '+' {
			sign = 1
			i++
		} else if s[i] == '-' {
			sign = -1
			i++
		} else {
			return 0, isoNo
		}
		oh, ok3 := readTwo(s, &i, 23)
		if !ok3 {
			return 0, isoNo
		}
		if i < len(s) && s[i] == ':' {
			i++
		}
		om, ok4 := readTwo(s, &i, 59)
		if !ok4 {
			return 0, isoNo
		}
		offset = sign * (oh*3600 + om*60)
	}
	if i != len(s) {
		return 0, isoNo
	}
	// 24:00:00.000 is the first moment of the next day.
	if hour == 24 {
		if min != 0 || sec != 0 || ms != 0 {
			return 0, isoNo
		}
		day++
		hour = 0
	}
	t := TimeFromParts(year, month, day, hour, min, sec, ms)
	t -= float64(offset) * 1000
	tt, ok := clamp(t)
	if !ok {
		return 0, isoNo
	}
	return tt, isoOK
}

// isoResult says how an attempt to read a string as an ISO date ended.
type isoResult int

const (
	isoOK    isoResult = iota // the string is an ISO date
	isoNo                     // the string is not an ISO date at all
	isoFatal                  // an ISO date followed by a sign: no fallback
)

// readExtendedYear reads the year of an ISO date: exactly four digits, or
// exactly six with a sign. Any other width is not an ISO date at all, and the
// string is read with the legacy grammar instead.
func readExtendedYear(s []byte, i *int) (int, bool) {
	if *i+4 <= len(s) && isDigit(s[*i]) && isDigit(s[*i+1]) && isDigit(s[*i+2]) && isDigit(s[*i+3]) {
		if *i+4 < len(s) && isDigit(s[*i+4]) {
			return 0, false
		}
		v := atoi(s[*i : *i+4])
		*i += 4
		return v, true
	}
	if *i >= len(s) || (s[*i] != '+' && s[*i] != '-') {
		return 0, false
	}
	sign := 1
	if s[*i] == '-' {
		sign = -1
	}
	*i++
	start := *i
	for k := 0; k < 6; k++ {
		if *i >= len(s) || !isDigit(s[*i]) {
			return 0, false
		}
		*i++
	}
	return sign * atoi(s[start:*i]), true
}

// readOneOrTwo reads one or two digits, at most max.
func readOneOrTwo(s []byte, i *int, max int) (int, bool) {
	start := *i
	n := 0
	for *i < len(s) && n < 2 && isDigit(s[*i]) {
		*i++
		n++
	}
	if n == 0 {
		return 0, false
	}
	v := atoi(s[start:*i])
	if v > max {
		return 0, false
	}
	return v, true
}

// readTwo reads exactly two digits, at most max.
func readTwo(s []byte, i *int, max int) (int, bool) {
	if *i+1 >= len(s) || !isDigit(s[*i]) || !isDigit(s[*i+1]) {
		return 0, false
	}
	v := atoi(s[*i : *i+2])
	*i += 2
	if v > max {
		return 0, false
	}
	return v, true
}

// readISOTime reads HH:MM[:SS[.fff]], requiring two digits for the hour and
// the minute.
func readISOTime(s []byte, i *int) (hour, min, sec, ms int, ok bool) {
	hour, ok = readTwo(s, i, 24)
	if !ok {
		return
	}
	if *i >= len(s) || s[*i] != ':' {
		return 0, 0, 0, 0, false
	}
	*i++
	min, ok = readTwo(s, i, 59)
	if !ok {
		return
	}
	sec, ms = 0, 0
	if *i < len(s) && s[*i] == ':' {
		*i++
		sec, ok = readTwo(s, i, 59)
		if !ok {
			return
		}
		if *i < len(s) && s[*i] == '.' {
			*i++
			start := *i
			for *i < len(s) && isDigit(s[*i]) {
				*i++
			}
			if *i == start {
				return 0, 0, 0, 0, false
			}
			// The fraction is truncated to milliseconds.
			digits := s[start:*i]
			for k := 0; k < 3; k++ {
				ms *= 10
				if k < len(digits) {
					ms += int(digits[k] - '0')
				}
			}
		}
	}
	return hour, min, sec, ms, true
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func atoi(s []byte) int {
	v := 0
	for _, c := range s {
		v = v*10 + int(c-'0')
	}
	return v
}

// clamp rejects a time outside the range a Date can hold.
func clamp(t float64) (float64, bool) {
	if t > MaxTime || t < MinTime {
		return 0, false
	}
	return t, true
}

// The token kinds the legacy parser reads.
type tokenKind int

const (
	tokNone    tokenKind = iota // no token read yet
	tokSep                      // a separator, ignored
	tokNumber                   // a digit run
	tokTime                     // a digit run followed by a colon
	tokKeyword                  // a letter run
	tokParen                    // a parenthesised block, ignored
	tokSigned                   // a digit run with a leading sign
)

// legacyParser reads the other forms Date.parse accepts: month names, weekday
// names, slash separated numbers, twelve hour clocks and zone names, in the
// loose arrangement the runtime's own parser allows.
type legacyParser struct {
	src []byte
	pos int

	kind   tokenKind
	text   string
	num    int
	digits int

	month   int // 1-12, 0 when unset
	day     int // 1 when unset
	year    int
	hasYear bool
	hour    int
	minute  int
	second  int
	millis  int
	hasTime bool
	am, pm  bool

	offset   int // seconds east of UTC
	hasOff   bool
	zoneNext bool // a zone keyword was read; a signed number may follow

	dayNums   []int // numbers seen without a month name
	dayDigits []int
	daySeen   bool
	monthKw   bool
	seen      bool

	// The parts of a time that a too large value left unfilled. The runtime
	// reads the digits that failed as a date field instead, and the next
	// number it meets fills the part that is still open.
	minOpen  bool
	secOpen  bool
	msOpen   bool
	skipSlot bool // the number being read again is the one that failed

	// Where a two digit number followed by a colon may belong: to the date,
	// as the month after a four digit year or the day after such a month, or
	// to the time. The runtime reads the number as a date field only in the
	// places the ISO grammar would put one, and leaves the colon to whatever
	// follows it.
	prevYear4  bool // the number before this one was a four digit year
	monthCand  bool // the number before this one was a two digit month after a year
	monthClaim bool // a month has already been claimed
	dayClaim   bool // a day has already been claimed

	time   float64
	failed bool

	prevKind tokenKind // the kind of the token before the current one
	lastKind tokenKind // the kind of the last token that was not a separator

	wordDigits bool // a digit follows the word that was just read
}

func parseLegacy(us []uint16) (float64, bool) {
	s := make([]byte, 0, len(us))
	for _, c := range us {
		if c >= 0x80 {
			return 0, false
		}
		s = append(s, byte(c))
	}
	p := &legacyParser{src: s, day: 1}
	for !p.failed && p.next() {
		if !p.consume() {
			return 0, false
		}
	}
	if p.failed {
		return 0, false
	}
	if !p.finish() {
		return 0, false
	}
	return p.time, true
}

// next reads the next token into the parser state. It returns false when the
// input is exhausted.
// next reads the next token into the parser state. It returns false when the
// input is exhausted, or when it reads a sign the runtime rejects outright.
func (p *legacyParser) next() bool {
	p.prevKind = p.kind
	for p.pos < len(p.src) && isSpace(p.src[p.pos]) {
		p.pos++
	}
	if p.pos >= len(p.src) {
		return false
	}
	p.kind = tokSep
	p.text = ""
	p.num = 0
	p.digits = 0
	c := p.src[p.pos]
	switch {
	case c == '(':
		depth := 1
		p.pos++
		for p.pos < len(p.src) && depth > 0 {
			if p.src[p.pos] == '(' {
				depth++
			} else if p.src[p.pos] == ')' {
				depth--
			}
			p.pos++
		}
		p.kind = tokParen
		return true
	case isDigit(c):
		return p.readNumber(false)
	case c == '+' || c == '-':
		// A sign right after the digits of a time names a zone offset; after
		// the digits of a date, a hyphen is the separator the runtime reads
		// there and a plus is an error.
		if p.prevKind != tokNone && p.pos > 0 && isDigit(p.src[p.pos-1]) {
			if p.prevKind == tokTime {
				return p.readNumber(true)
			}
			if c == '+' {
				p.failed = true
				return false
			}
			p.pos++
			return true
		}
		// A sign that follows a time or a zone keyword names a zone offset.
		if p.hasTime || p.zoneNext {
			return p.readNumber(true)
		}
		// A sign after a number, a time or another sign is an error; after
		// anything else, and before anything at all, it is a separator.
		switch p.prevKind {
		case tokNumber, tokTime, tokSigned:
			p.failed = true
			return false
		}
		if p.prevKind == tokSep && p.pos > 0 && (p.src[p.pos-1] == '-' || p.src[p.pos-1] == '+') {
			p.failed = true
			return false
		}
		p.pos++
		return true
	case isLetter(c):
		start := p.pos
		for p.pos < len(p.src) && isLetter(p.src[p.pos]) {
			p.pos++
		}
		p.kind = tokKeyword
		p.text = strings.ToLower(string(p.src[start:p.pos]))
		p.wordDigits = p.pos < len(p.src) && isDigit(p.src[p.pos])
		return true
	case c == ':':
		// A colon the time reader has not consumed separates the parts of
		// the date; once a time has been read, it is only allowed when a
		// number follows it, and never while a part of the time is unfilled.
		if p.hasTime {
			if p.minOpen || p.secOpen || p.msOpen {
				// A part of the time is unfilled: the colon may not belong to
				// the number that failed that part, which it touches.
				if p.pos == 0 || !isLegacySep(p.src[p.pos-1]) {
					p.failed = true
					return false
				}
			}
			i := p.pos + 1
			for i < len(p.src) && isLegacySep(p.src[i]) {
				i++
			}
			if i >= len(p.src) || !isDigit(p.src[i]) {
				p.failed = true
				return false
			}
		}
		p.pos++
		return true
	}
	if isLegacySep(c) {
		p.pos++
		return true
	}
	// Any other character is one the runtime only tolerates beside a word.
	if c == ')' && (p.lastKind == tokKeyword || p.lastKind == tokNone) {
		// A closing parenthesis closes a comment that never began.
		p.pos++
		return true
	}
	if p.pos > 0 && isLetter(p.src[p.pos-1]) {
		// A character the runtime does not know, hung on the end of a word
		// it does know, is skipped with it.
		p.pos++
		return true
	}
	if p.lastKind == tokKeyword || p.lastKind == tokNone {
		// Elsewhere the runtime steps over such a character only when a
		// separator or a closing parenthesis follows it.
		i := p.pos
		for i < len(p.src) && !isLegacySep(p.src[i]) && !isDigit(p.src[i]) &&
			p.src[i] != ')' && p.src[i] != '+' && p.src[i] != '-' {
			i++
		}
		if i < len(p.src) && (isLegacySep(p.src[i]) || p.src[i] == ')' ||
			p.src[i] == '+' || p.src[i] == '-') {
			p.pos = i
			return true
		}
	}
	p.failed = true
	return false
}

// readNumber reads a digit run, recording whether a colon follows it and
// whether a sign led it.
func (p *legacyParser) readNumber(signed bool) bool {
	neg := false
	if signed {
		neg = p.src[p.pos] == '-'
		p.pos++ // the sign
		if p.pos >= len(p.src) || !isDigit(p.src[p.pos]) {
			// A sign that names no offset is not a part of the date.
			p.failed = true
			return false
		}
	}
	start := p.pos
	for p.pos < len(p.src) && isDigit(p.src[p.pos]) {
		p.pos++
	}
	p.num = atoi(p.src[start:p.pos])
	p.digits = p.pos - start
	p.text = string(p.src[start:p.pos])
	p.kind = tokNumber
	claimed := false
	if signed {
		p.kind = tokSigned
		if neg {
			p.num = -p.num
		}
	} else if p.pos < len(p.src) && p.src[p.pos] == ':' && !p.secOpen && !p.msOpen && !p.minOpen {
		// A number that a colon follows is the hour of a time, unless the
		// place it stands in makes it a date field instead: the month or the
		// day of a year first date, or a number too wide for the clock.
		p.kind = tokTime
		if !p.monthKw && p.digits == 2 && dash(p.src, start) && p.num >= 1 {
			if p.prevYear4 && !p.monthClaim && p.num <= 12 {
				// The month of a year first date.
				p.kind = tokNumber
				p.monthClaim = true
				claimed = true
			} else if p.monthCand && !p.dayClaim && p.num <= 31 {
				// The day that follows such a month.
				p.kind = tokNumber
				p.dayClaim = true
				claimed = true
			}
		}
		if p.kind == tokTime && !p.monthKw && p.num > 24 && p.digits == 4 {
			// A four digit number the clock has no hour for is a year, and
			// the colon belongs to what follows it. After a month name the
			// clock is the only thing a colon can name.
			p.kind = tokNumber
		}
	}
	if signed {
		// A zone offset takes no part in the arrangement of the date.
		return true
	}
	if claimed {
		// A claimed field is already a date field: nothing more can be
		// claimed after it.
		p.prevYear4 = false
		p.monthCand = false
	} else {
		p.monthCand = p.prevYear4 && p.digits == 2 && dash(p.src, start) && p.num >= 1 && p.num <= 12
		p.prevYear4 = p.digits == 4
	}
	return true
}

// dash says whether a hyphen immediately precedes the position.
func dash(s []byte, pos int) bool { return pos > 0 && s[pos-1] == '-' }

// isLegacySep says whether the runtime's legacy parser treats a character as
// a separator between the parts of a date.
func isLegacySep(c byte) bool {
	switch c {
	case ' ', '\t', '\n', '\r', '\f', '\v',
		'!', '"', '#', '$', '%', '&', '\'', '*', ',', '.', '/', ';',
		'<', '=', '>', '?', '@':
		return true
	}
	return false
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v'
}

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// consume applies the current token to the date being built.
func (p *legacyParser) consume() bool {
	switch p.kind {
	case tokSep, tokParen:
		return true
	case tokNumber:
		p.seen = true
		p.lastKind = tokNumber
		return p.consumeNumber()
	case tokTime:
		p.seen = true
		p.lastKind = tokTime
		return p.consumeTime()
	case tokKeyword:
		p.lastKind = tokKeyword
		return p.consumeKeyword()
	case tokSigned:
		p.lastKind = tokSigned
		return p.consumeSignedZone()
	}
	return true
}

// consumeSignedZone reads a signed zone offset in the forms +HH, +HHMM and
// +HH:MM, whether or not a zone keyword came before it.
// consumeSignedZone reads a signed zone offset in the forms +HH, +HHMM and
// +HH:MM, whether or not a zone keyword came before it.
// consumeSignedZone reads a signed zone offset in the forms +HH, +HHMM and
// +HH:MM, whether or not a zone keyword came before it. A sign that follows a
// zone keyword before any date part has been read names a date instead: the
// runtime reads its digits as a plain date number.
// consumeSignedZone reads a signed zone offset in the forms +HH, +HHMM and
// +HH:MM, whether or not a zone keyword came before it. A sign that follows a
// zone keyword before any date or time has been read names a date instead:
// the runtime reads its digits as a plain date number.
func (p *legacyParser) consumeSignedZone() bool {
	if p.zoneNext && len(p.dayNums) == 0 && !p.hasTime {
		num := p.num
		if num < 0 {
			num = -num
		}
		p.dayNums = append(p.dayNums, num)
		p.dayDigits = append(p.dayDigits, p.digits)
		p.zoneNext = false
		p.kind = tokNumber
		p.seen = true
		// A colon after it names a time the runtime cannot read there.
		if p.pos < len(p.src) && p.src[p.pos] == ':' {
			p.failed = true
			return false
		}
		return true
	}
	sign := 1
	if p.num < 0 {
		sign = -1
		p.num = -p.num
	}

	if p.digits <= 2 {
		p.offset = sign * p.num * 3600
	} else {
		hh := p.num / 100
		mm := p.num % 100
		if mm > 59 {
			return false
		}
		p.offset = sign * (hh*3600 + mm*60)
	}
	// A colon after the hours names the minutes of the offset.
	if p.pos < len(p.src) && p.src[p.pos] == ':' {
		save := p.pos
		p.pos++
		start := p.pos
		for p.pos < len(p.src) && isDigit(p.src[p.pos]) {
			p.pos++
		}
		if n := p.pos - start; n >= 1 && n <= 2 {
			mm := atoi(p.src[start:p.pos])
			if mm > 59 {
				return false
			}
			p.offset = sign * (p.num*3600 + mm*60)
		} else {
			p.pos = save
		}
	}
	p.hasOff = true
	p.zoneNext = false
	return true
}

// consumeNumber collects a plain number for the date. Whether a number is a
// day or a year depends on the numbers that follow it, so they are all kept
// until the whole string has been read. A number may instead fill a part of
// the time that a too large value left open, and the number that failed the
// time is read again here as the date field it turned out to be.
func (p *legacyParser) consumeNumber() bool {
	if p.skipSlot {
		p.skipSlot = false
	} else if p.minOpen {
		p.minOpen = false
		if p.num > 59 {
			return false
		}
		p.minute = p.num
		return true
	} else if p.secOpen {
		p.secOpen = false
		if p.num > 59 {
			return false
		}
		p.second = p.num
		p.readMillis()
		return true
	} else if p.msOpen {
		p.msOpen = false
		if p.num > 999 {
			return false
		}
		p.millis = p.num
		return true
	}
	p.dayNums = append(p.dayNums, p.num)
	p.dayDigits = append(p.dayDigits, p.digits)
	return true
}

// setYear records a year, applying the two digit year rule.
// setYear records a year, applying the two digit year rule the runtime's own
// parser applies to a year below 100 whatever its digits.
func (p *legacyParser) setYear(num, digits int) bool {
	if num < 100 {
		if num < 50 {
			num += 2000
		} else {
			num += 1900
		}
	}
	p.year = num
	p.hasYear = true
	return true
}

// consumeTime reads a clock time whose hour this token holds. The parts of
// the time are separated by colons, and each part may be empty, in which case
// it is zero. After the seconds the runtime reads the milliseconds, either
// after a full stop, as a fraction of a second, or after another colon, as a
// plain count. A part whose value is too large is not a part of the time at
// all: the digits are left to be read as a date field, and the part stays
// open for the next number the parser meets.
func (p *legacyParser) consumeTime() bool {
	if p.hasTime {
		return false
	}
	p.hour = p.num
	// The colon that follows the hour has already been seen by the number
	// reader.
	p.pos++
	afterColon := p.pos
	v, empty := p.readTimeComp(false)
	if !empty && v > 59 {
		// Not the minutes: a date field, read again from the stream.
		p.pos = afterColon
		p.minOpen = true
		p.skipSlot = true
		p.hasTime = true
		return true
	}
	p.minute = v
	if p.pos < len(p.src) && p.src[p.pos] == '.' {
		// A fraction may only follow the seconds.
		return false
	}
	if p.pos >= len(p.src) || p.src[p.pos] != ':' {
		p.hasTime = true
		return true
	}
	p.pos++
	afterColon = p.pos
	v, empty = p.readTimeComp(empty)
	if !empty && v > 59 {
		// Not the seconds: a date field, read again from the stream.
		p.pos = afterColon
		p.secOpen = true
		p.skipSlot = true
		p.hasTime = true
		return true
	}
	p.second = v
	p.millis = 0
	if empty {
		// An empty part for the seconds ends the time: no milliseconds.
		p.hasTime = true
		return true
	}
	p.readMillis()
	p.hasTime = true
	return true
}

// readMillis reads the milliseconds of a time whose seconds have been read:
// a fraction after a full stop, or a plain count after a colon. A fraction of
// the milliseconds that follows the count is dropped.
func (p *legacyParser) readMillis() {
	switch {
	case p.pos < len(p.src) && p.src[p.pos] == '.':
		p.pos++
		start := p.pos
		for p.pos < len(p.src) && isDigit(p.src[p.pos]) {
			p.pos++
		}
		if p.pos == start {
			// A fraction with no digits is not a part of the time.
			p.pos = start - 1
			p.failed = true
			return
		}
		p.millis = scaleMillis(p.src[start:p.pos])
	case p.pos < len(p.src) && p.src[p.pos] == ':':
		p.pos++
		afterColon := p.pos
		v, empty := p.readTimeComp(false)
		if !empty && v > 999 {
			// Not the milliseconds: a date field, read again from the stream.
			p.pos = afterColon
			p.msOpen = true
			p.skipSlot = true
			return
		}
		p.millis = v
		if p.pos < len(p.src) && p.src[p.pos] == '.' {
			// A fraction of the milliseconds, which the runtime drops.
			p.pos++
			for p.pos < len(p.src) && isDigit(p.src[p.pos]) {
				p.pos++
			}
		}
	}
}

// readTimeComp reads one part of a time: the separators before the digits are
// skipped, and once one has been skipped, colons are skipped as well. A part
// that follows an empty one skips the colons before it too. It returns the
// value and whether any digits were read at all.
func (p *legacyParser) readTimeComp(colons bool) (int, bool) {
	skipped := colons
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if isLegacySep(c) {
			p.pos++
			skipped = true
		} else if c == ':' && skipped {
			p.pos++
		} else {
			break
		}
	}
	start := p.pos
	for p.pos < len(p.src) && isDigit(p.src[p.pos]) {
		p.pos++
	}
	if p.pos == start {
		return 0, true
	}
	return atoi(p.src[start:p.pos]), false
}

// scaleMillis reads a fraction of a second as milliseconds, keeping the first
// three digits.
func scaleMillis(digits []byte) int {
	ms := 0
	for k := 0; k < 3; k++ {
		ms *= 10
		if k < len(digits) {
			ms += int(digits[k] - '0')
		}
	}
	return ms
}

// consumeKeyword applies a name to the date being built.
func (p *legacyParser) consumeKeyword() bool {
	if m, ok := monthName(p.text); ok {
		p.month = m
		p.monthKw = true
		return true
	}
	switch p.text {
	case "am", "pm":
		// The runtime applies the hour mark to the time it has read.
		if p.hasTime {
			if p.hour > 12 {
				return false
			}
			if p.text == "pm" {
				if p.hour < 12 {
					p.hour += 12
				}
			} else if p.hour == 12 {
				p.hour = 0
			}
			return true
		}
	case "gmt", "utc", "ut", "z":
		if p.seen {
			// The zero zones are read once a part of the date has been seen,
			// and an offset may follow them.
			p.offset = 0
			p.hasOff = true
			p.zoneNext = true
			return true
		}
	default:
		if off, ok := zoneName(p.text); ok && p.seen {
			p.offset = off
			p.hasOff = true
			return true
		}
	}
	// A word the runtime has not met here, with digits hung on it, is not a
	// date at all; without them it is skipped with everything up to the next
	// separator, or lets the date fail once a part of it has been seen.
	if p.wordDigits {
		return false
	}
	if !p.seen {
		p.skipToDateSeparator()
		return true
	}
	return false
}

// skipToDateSeparator skips the rest of a word the runtime does not know,
// which it does not read at all: it steps over everything until a character
// that can begin a part of the date.
func (p *legacyParser) skipToDateSeparator() {
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if (isLegacySep(c) && c != '(') || c == ':' || c == '-' || c == '+' || c == ')' {
			return
		}
		p.pos++
	}
}

// finish assembles the collected parts into a time value, applying the rules
// the runtime's legacy parser uses to interpret the numbers.
func (p *legacyParser) finish() bool {
	if p.monthKw {
		if len(p.dayNums) == 0 {
			// A month name that no number follows is not a date, whatever
			// else the string holds.
			return false
		}
		if !p.applyMonthNumbers() {
			return false
		}
	} else if !p.applyNumbers() {
		return false
	}
	if p.month == 0 {
		return false
	}
	if !p.hasYear {
		// The runtime's legacy default year.
		p.year = 2001
	}
	if p.hasTime {
		// The hours stop at the end of the day, and midnight of the next day
		// is the only hour twenty four names.
		if p.hour > 24 || (p.hour == 24 && (p.minute != 0 || p.second != 0 || p.millis != 0)) {
			return false
		}
	}
	t := TimeFromParts(p.year, p.month, p.day, p.hour, p.minute, p.second, p.millis)
	t -= float64(p.offset) * 1000
	tt, ok := clamp(t)
	if !ok {
		return false
	}
	p.time = tt
	return true
}

// applyMonthNumbers interprets the numbers seen beside a month name: a number
// within the month names a day, a larger one names a year, and the numbers
// that follow fill whichever of the two is still missing.
func (p *legacyParser) applyMonthNumbers() bool {
	extra := 0
	for i, num := range p.dayNums {
		switch {
		case !p.daySeen && num >= 1 && num <= 31:
			p.day = num
			p.daySeen = true
		case !p.hasYear:
			if !p.setYear(num, p.dayDigits[i]) {
				return false
			}
		default:
			// One number the date has no place for is tolerated once the day
			// has been named; a second, or one before any day, is not a date
			// at all.
			extra++
			if extra > 1 || !p.daySeen {
				return false
			}
		}
	}
	return true
}

// applyNumbers interprets the numbers seen without a month name. The runtime
// reads them as a month, day and year in one of three orders, by the size of
// the numbers.
// applyNumbers interprets the numbers seen without a month name. The runtime
// reads them as a month, day and year in one of three orders, by the size of
// the numbers; a number that is too small to be a month and too small to be a
// year can only be a day, and a day without a month is not a date.
func (p *legacyParser) applyNumbers() bool {
	n := len(p.dayNums)
	switch {
	case n == 0:
		return p.hasYear || p.hasTime
	case n == 1:
		switch {
		case p.dayNums[0] == 0, p.dayNums[0] > 31:
			if !p.setYear(p.dayNums[0], p.dayDigits[0]) {
				return false
			}
			p.month = 1
			return true
		case p.dayNums[0] <= 12:
			p.month = p.dayNums[0]
			return true
		default:
			return false
		}
	case n == 2:
		switch {
		case p.dayNums[0] == 0, p.dayNums[0] > 31:
			// year month
			if p.dayNums[1] < 1 || p.dayNums[1] > 12 {
				return false
			}
			if !p.setYear(p.dayNums[0], p.dayDigits[0]) {
				return false
			}
			p.month = p.dayNums[1]
			return true
		case p.dayNums[0] > 12 || p.dayNums[1] < 1 || p.dayNums[1] > 31:
			return false
		default:
			p.month = p.dayNums[0]
			p.day = p.dayNums[1]
			p.daySeen = true
			return true
		}
	case n == 3:
		switch {
		case p.dayNums[0] == 0, p.dayNums[0] > 31:
			// year month day
			if p.dayNums[1] < 1 || p.dayNums[1] > 12 || p.dayNums[2] < 1 || p.dayNums[2] > 31 {
				return false
			}
			if !p.setYear(p.dayNums[0], p.dayDigits[0]) {
				return false
			}
			p.month = p.dayNums[1]
			p.day = p.dayNums[2]
		default:
			// month day year
			if p.dayNums[0] > 12 || p.dayNums[1] < 1 || p.dayNums[1] > 31 {
				return false
			}
			if !p.setYear(p.dayNums[2], p.dayDigits[2]) {
				return false
			}
			p.month = p.dayNums[0]
			p.day = p.dayNums[1]
		}
		p.daySeen = true
		return true
	default:
		return false
	}
}

// monthName reads a month name, which may be its first three letters.
func monthName(s string) (int, bool) {
	if len(s) < 3 {
		return 0, false
	}
	switch s[:3] {
	case "jan":
		return 1, true
	case "feb":
		return 2, true
	case "mar":
		return 3, true
	case "apr":
		return 4, true
	case "may":
		return 5, true
	case "jun":
		return 6, true
	case "jul":
		return 7, true
	case "aug":
		return 8, true
	case "sep":
		return 9, true
	case "oct":
		return 10, true
	case "nov":
		return 11, true
	case "dec":
		return 12, true
	}
	return 0, false
}

// zoneName reads a zone name the runtime knows, returning its offset in
// seconds east of UTC. The names match exactly.
func zoneName(s string) (int, bool) {
	switch s {
	case "est":
		return -5 * 3600, true
	case "edt":
		return -4 * 3600, true
	case "cst":
		return -6 * 3600, true
	case "cdt":
		return -5 * 3600, true
	case "mst":
		return -7 * 3600, true
	case "mdt":
		return -6 * 3600, true
	case "pst":
		return -8 * 3600, true
	case "pdt":
		return -7 * 3600, true
	}
	return 0, false
}
