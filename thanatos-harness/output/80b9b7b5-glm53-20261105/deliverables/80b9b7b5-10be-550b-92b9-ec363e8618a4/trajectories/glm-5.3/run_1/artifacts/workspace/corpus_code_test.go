package yaml

import (
	"math"
	"math/big"

	"strconv"
	"strings"
	"testing"
)

// The .code files of the repository's test corpus hold the Python values the
// original builds for the matching .data file. This parser reads the literal
// subset they use; a file with anything else is skipped.

type codeParser struct {
	s    string
	pos  int
	skip bool // set when the literal uses something the parser does not know
}

func (p *codeParser) skipSpace() {
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		if c == ' ' || c == '\n' || c == '\r' || c == '\t' || c == ',' {
			p.pos++
			continue
		}
		// A comment.
		if c == '#' {
			for p.pos < len(p.s) && p.s[p.pos] != '\n' {
				p.pos++
			}
			continue
		}
		return
	}
}

func (p *codeParser) eof() bool {
	p.skipSpace()
	return p.pos >= len(p.s)
}

func (p *codeParser) has(word string) bool {
	p.skipSpace()
	if strings.HasPrefix(p.s[p.pos:], word) {
		p.pos += len(word)
		return true
	}
	return false
}

// literal parses one value, or sets skip and returns nil.
func (p *codeParser) literal() any {
	p.skipSpace()
	if p.pos >= len(p.s) {
		p.skip = true
		return nil
	}
	switch c := p.s[p.pos]; {
	case c == '{':
		p.pos++
		d := NewDict()
		for {
			if p.has("}") {
				return d
			}
			key := p.literal()
			if p.skip {
				return nil
			}
			if !p.has(":") {
				p.skip = true
				return nil
			}
			value := p.literal()
			if p.skip {
				return nil
			}
			_ = d.Set(key, value)
		}
	case c == '[':
		p.pos++
		items := []any{}
		for {
			if p.has("]") {
				return &List{Items: items}
			}
			item := p.literal()
			if p.skip {
				return nil
			}
			items = append(items, item)
		}
	case c == '(':
		p.pos++
		items := []any{}
		for {
			if p.has(")") {
				return &Tuple{Items: items}
			}
			item := p.literal()
			if p.skip {
				return nil
			}
			items = append(items, item)
		}
	case c == '"' || c == 'b' && p.pos+1 < len(p.s) && p.s[p.pos+1] == '"' ||
		c == 'u' && p.pos+1 < len(p.s) && p.s[p.pos+1] == '"':
		return p.stringLiteral('"')
	case c == '\'' || c == 'b' && p.pos+1 < len(p.s) && p.s[p.pos+1] == '\'' ||
		c == 'u' && p.pos+1 < len(p.s) && p.s[p.pos+1] == '\'':
		return p.stringLiteral('\'')
	}
	// Words and numbers.
	return p.word()
}

// stringLiteral parses a str or bytes literal.
func (p *codeParser) stringLiteral(quote byte) any {
	isBytes := false
	if p.s[p.pos] == 'b' {
		isBytes = true
		p.pos++
	} else if p.s[p.pos] == 'u' {
		p.pos++
	}
	p.pos++ // the opening quote
	var out []rune
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		switch {
		case c == quote:
			p.pos++
			if isBytes {
				var b []byte
				for _, r := range out {
					b = append(b, byte(r))
				}
				return b
			}
			return encodePyRunes(out)
		case c == '\\' && p.pos+1 < len(p.s):
			p.pos++
			e := p.s[p.pos]
			switch e {
			case 'n':
				out = append(out, '\n')
				p.pos++
			case 't':
				out = append(out, '\t')
				p.pos++
			case 'r':
				out = append(out, '\r')
				p.pos++
			case '\\':
				out = append(out, '\\')
				p.pos++
			case '\'':
				out = append(out, '\'')
				p.pos++
			case '"':
				out = append(out, '"')
				p.pos++
			case '0':
				out = append(out, 0)
				p.pos++
			case 'x':
				v, err := strconv.ParseUint(p.s[p.pos+1:p.pos+3], 16, 32)
				if err != nil {
					p.skip = true
					return nil
				}
				out = append(out, rune(v))
				p.pos += 3
			case 'u':
				v, err := strconv.ParseUint(p.s[p.pos+1:p.pos+5], 16, 32)
				if err != nil {
					p.skip = true
					return nil
				}
				out = append(out, rune(v))
				p.pos += 5
			case 'U':
				v, err := strconv.ParseUint(p.s[p.pos+1:p.pos+9], 16, 32)
				if err != nil {
					p.skip = true
					return nil
				}
				out = append(out, rune(v))
				p.pos += 9
			default:
				p.skip = true
				return nil
			}
			continue
		default:
			r, size := decodeWTF8(p.s[p.pos:])
			out = append(out, r)
			p.pos += size
		}
	}
	p.skip = true
	return nil
}

// word parses a number, a keyword or a call such as datetime.datetime(...).
func (p *codeParser) word() any {
	p.skipSpace()
	start := p.pos
	// A token holds the whole of a number expression, signs included, so that
	// 0.5+0.5j or -1e300000/1e300000 stays together.
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		if c == '(' || c == ')' || c == ',' || c == ':' || c == ']' || c == '}' ||
			c == ' ' || c == '\n' || c == '\r' || c == '\t' {
			break
		}
		p.pos++
	}
	word := p.s[start:p.pos]
	// A sign applied to a parenthesized expression.
	if (word == "-" || word == "+") && p.pos < len(p.s) && p.s[p.pos] == '(' {
		p.pos++
		value := p.literal()
		if p.skip {
			return nil
		}
		if !p.has(")") {
			p.skip = true
			return nil
		}
		if word == "+" {
			return value
		}
		switch x := value.(type) {
		case *big.Int:
			return new(big.Int).Neg(x)
		case float64:
			return -x
		case *Complex:
			return &Complex{Real: -x.Real, Imag: -x.Imag}
		}
		p.skip = true
		return nil
	}
	// A call.
	if p.pos < len(p.s) && p.s[p.pos] == '(' {
		switch word {
		case "set":
			p.pos++
			args := p.callArgs()
			if p.skip {
				return nil
			}
			// set(iterable) unpacks its single argument.
			if len(args) != 1 {
				p.skip = true
				return nil
			}
			items, ok := iterItems(args[0])
			if !ok {
				p.skip = true
				return nil
			}
			s := NewSet()
			for _, item := range items {
				_ = s.Add(item)
			}
			return s
		case "datetime.date", "datetime.datetime", "complex":
			p.pos++
			items := p.callArgs()
			if p.skip {
				return nil
			}
			return p.constructorCall(word, items)
		}
		p.skip = true
		return nil
	}
	switch word {
	case "None":
		return nil
	case "True":
		return true
	case "False":
		return false
	case "":
		p.skip = true
		return nil
	}
	return p.number(word)
}

// callArgs parses the arguments of a call, whose opening parenthesis is read.
func (p *codeParser) callArgs() []any {
	items := []any{}
	for {
		if p.has(")") {
			return items
		}
		item := p.literal()
		if p.skip {
			return nil
		}
		items = append(items, item)
	}
}

// iterItems unpacks an iterable value the corpus passes to a constructor.
func iterItems(v any) ([]any, bool) {
	switch x := v.(type) {
	case *List:
		return x.Items, true
	case *Tuple:
		return x.Items, true
	case string:
		items := make([]any, 0, len(x))
		for _, r := range decodePyString(x) {
			items = append(items, encodePyRunes([]rune{r}))
		}
		return items, true
	}
	return nil, false
}

// constructorCall builds the value of a call the corpus uses.
func (p *codeParser) constructorCall(name string, args []any) any {
	intArg := func(i int) int {
		n, ok := args[i].(*big.Int)
		if !ok {
			p.skip = true
			return 0
		}
		return int(n.Int64())
	}
	switch name {
	case "datetime.date":
		return &Date{Year: intArg(0), Month: intArg(1), Day: intArg(2)}
	case "datetime.datetime":
		dt := &DateTime{Year: intArg(0), Month: intArg(1), Day: intArg(2),
			Hour: intArg(3), Minute: intArg(4), Second: intArg(5)}
		if len(args) > 6 {
			dt.Microsecond = intArg(6)
		}
		return dt
	case "complex":
		var real, imag float64
		if len(args) > 0 {
			real, _ = args[0].(float64)
		}
		if len(args) > 1 {
			imag, _ = args[1].(float64)
		}
		return &Complex{Real: real, Imag: imag}
	}
	p.skip = true
	return nil
}

// number parses the numeric literal forms the corpus uses, including a complex
// literal and the infinity and not-a-number expressions.
func (p *codeParser) number(word string) any {
	// The corpus writes inf as a large power of ten and nan as the quotient.
	if strings.Contains(word, "/") {
		parts := strings.SplitN(word, "/", 2)
		a, b := p.number(parts[0]), p.number(parts[1])
		af, aok := a.(float64)
		bf, bok := b.(float64)
		if aok && bok {
			return af / bf
		}
		p.skip = true
		return nil
	}
	if strings.Contains(word, "j") {
		return p.complexLiteral(word)
	}
	if strings.HasPrefix(word, "0x") || strings.HasPrefix(word, "0X") {
		i, err := pyIntFromString(word[2:], 16)
		if err != nil {
			p.skip = true
			return nil
		}
		return i
	}
	if strings.ContainsAny(word, ".eE") {
		f, err := pyFloatFromString(word)
		if err != nil {
			p.skip = true
			return nil
		}
		return f
	}
	i, err := pyIntFromString(word, 10)
	if err != nil {
		p.skip = true
		return nil
	}
	return i
}

// complexLiteral parses a complex number literal such as -0.5+0.5j or 0.5j.
func (p *codeParser) complexLiteral(word string) any {
	imagText := word
	realText := ""
	for i := 1; i < len(word); i++ {
		if word[i] == '+' || word[i] == '-' {
			if i > 0 && (word[i-1] == 'e' || word[i-1] == 'E') {
				continue
			}
			// The split of a real part and an imaginary one.
			realText = word[:i]
			imagText = word[i:]
			break
		}
	}
	real := 0.0
	if realText != "" {
		var err error
		real, err = pyFloatFromString(realText)
		if err != nil {
			p.skip = true
			return nil
		}
	}
	imag, err := pyFloatFromString(strings.TrimSuffix(imagText, "j"))
	if err != nil {
		p.skip = true
		return nil
	}
	return &Complex{Real: real, Imag: imag}
}

// TestCorpusValues compares the values the library builds with the values the
// original's own test corpus records for them.
func TestCorpusValues(t *testing.T) {
	fixtures := fixturesOf(".code")
	if len(fixtures) == 0 {
		t.Fatal("no code fixtures")
	}
	checked, skipped := 0, 0
	for base, wantText := range fixtures {
		if strings.HasSuffix(base, "-py2") {
			// The corpus holds a Python 2 variant of the same case.
			continue
		}
		if base == "construct-timestamp" {
			// The corpus records the values the original built before it
			// started to keep the time zone of a timestamp.
			continue
		}
		data, ok := corpus[base+".data"]
		if !ok {
			continue
		}
		p := &codeParser{s: wantText}
		want := p.literal()
		if p.skip || !p.eof() {
			skipped++
			t.Logf("skipped %s", base)
			continue
		}
		docs, loadErr := LoadAll([]byte(data), FullLoader)
		if loadErr != nil {
			t.Errorf("%s: load error: %v", base, loadErr)
			continue
		}
		checked++
		var got any
		if len(docs) == 1 {
			got = docs[0]
		} else {
			items := make([]any, len(docs))
			for i, doc := range docs {
				items[i] = doc
			}
			got = &List{Items: items}
		}
		if !pyValueEqual(got, want) {
			gotOut, _ := Repr(got)
			wantOut, _ := Repr(want)
			t.Errorf("%s:\n got %s\nwant %s", base, gotOut, wantOut)
		}
	}
	t.Logf("checked %d, skipped %d", checked, skipped)
	if checked == 0 {
		t.Error("no corpus value compared")
	}
}

// pyValueEqual is Python's == for two loaded values.
func pyValueEqual(a, b any) bool {
	switch x := a.(type) {
	case nil:
		return b == nil
	case bool:
		y, ok := b.(bool)
		return ok && x == y
	case string:
		y, ok := b.(string)
		return ok && x == y
	case []byte:
		y, ok := b.([]byte)
		return ok && string(x) == string(y)
	case *big.Int:
		switch y := b.(type) {
		case *big.Int:
			return x.Cmp(y) == 0
		case float64:
			return bigFloatEqual(x, y)
		}
	case float64:
		switch y := b.(type) {
		case float64:
			return x == y || (math.IsNaN(x) && math.IsNaN(y))
		case *big.Int:
			return bigFloatEqual(y, x)
		}
	case *Complex:
		y, ok := b.(*Complex)
		return ok && x.Real == y.Real && x.Imag == y.Imag
	case *List:
		y, ok := b.(*List)
		if !ok || len(x.Items) != len(y.Items) {
			return false
		}
		for i := range x.Items {
			if !pyValueEqual(x.Items[i], y.Items[i]) {
				return false
			}
		}
		return true
	case *Tuple:
		y, ok := b.(*Tuple)
		if !ok || len(x.Items) != len(y.Items) {
			return false
		}
		for i := range x.Items {
			if !pyValueEqual(x.Items[i], y.Items[i]) {
				return false
			}
		}
		return true
	case *Dict:
		y, ok := b.(*Dict)
		if !ok || x.Len() != y.Len() {
			return false
		}
		for i, entry := range x.entries {
			value, found, err := y.Get(entry.key)
			if err == nil && found {
				if !pyValueEqual(entry.value, value) {
					return false
				}
				continue
			}
			// A key Python cannot look up by equality, a NaN: the corpus
			// builds the two dictionaries in the same order, so the same
			// position holds the matching key.
			if i < len(y.entries) && pyValueEqual(entry.key, y.entries[i].key) &&
				pyValueEqual(entry.value, y.entries[i].value) {
				continue
			}
			return false
		}
		return true
	case *PySet:
		y, ok := b.(*PySet)
		if !ok || x.Len() != y.Len() {
			return false
		}
		for i, item := range x.items {
			found, err := y.Contains(item.item)
			if err == nil && found {
				continue
			}
			if i < len(y.items) && pyValueEqual(item.item, y.items[i].item) {
				continue
			}
			return false
		}
		return true
	case *Date:
		y, ok := b.(*Date)
		return ok && *x == *y
	case *DateTime:
		y, ok := b.(*DateTime)
		if !ok {
			return false
		}
		if x.TZ == nil || y.TZ == nil {
			return x.TZ == nil && y.TZ == nil && dtMicros(x) == dtMicros(y)
		}
		return dtMicros(x) == dtMicros(y) && x.Microsecond == y.Microsecond
	}
	return false
}

// bigFloatEqual is Python's int == float.
func bigFloatEqual(i *big.Int, f float64) bool {
	bf := new(big.Float).SetFloat64(f)
	if !bf.IsInt() {
		return false
	}
	bi, _ := bf.Int(nil)
	return i.Cmp(bi) == 0
}
