// The markup tokenizer, ported from chameleon/tokenize.py. The regular
// expressions of the original are implemented directly so that token
// boundaries, and therefore source positions, match exactly.
// Modified for the Go implementation: 2026-11-01.

package chameleon

// iterText yields the whole body as one token, as iter_text does.
func iterText(body, filename string) []*Token {
	return []*Token{newToken(body, 0, body, true, filename)}
}

type scanner struct {
	rs []rune
}

func (s *scanner) isNameStart(i int) bool {
	if i >= len(s.rs) {
		return false
	}
	c := s.rs[i]
	if c >= 0x80 {
		return true
	}
	return c == '_' || c == ':' || c == '@' ||
		(c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

func (s *scanner) isNameChar(i int) bool {
	if i >= len(s.rs) {
		return false
	}
	c := s.rs[i]
	if c >= 0x80 {
		return true
	}
	return c == '_' || c == ':' || c == '.' || c == '-' ||
		(c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') ||
		(c >= '0' && c <= '9')
}

// name matches Name, returning the end offset or -1.
func (s *scanner) name(i int) int {
	if !s.isNameStart(i) {
		return -1
	}
	i++
	for s.isNameChar(i) {
		i++
	}
	return i
}

func isSpaceRune(c rune) bool {
	return c == ' ' || c == '\n' || c == '\t' || c == '\r'
}

// space matches S (one or more), returning the end offset or -1.
func (s *scanner) space(i int) int {
	j := i
	for j < len(s.rs) && isSpaceRune(s.rs[j]) {
		j++
	}
	if j == i {
		return -1
	}
	return j
}

// optSpace matches (S)?
func (s *scanner) optSpace(i int) int {
	if j := s.space(i); j >= 0 {
		return j
	}
	return i
}

func (s *scanner) has(i int, lit string) bool {
	for _, c := range lit {
		if i >= len(s.rs) || s.rs[i] != c {
			return false
		}
		i++
	}
	return true
}

// until2Hyphens matches up to and including the first "--".
func (s *scanner) until2Hyphens(i int) int {
	for j := i; j+1 < len(s.rs); j++ {
		if s.rs[j] == '-' && s.rs[j+1] == '-' {
			return j + 2
		}
	}
	return -1
}

// commentCE matches Until2Hyphens followed by an optional ">".
func (s *scanner) commentCE(i int) int {
	j := s.until2Hyphens(i)
	if j < 0 {
		return -1
	}
	if j < len(s.rs) && s.rs[j] == '>' {
		j++
	}
	return j
}

// cdataCE matches up to and including the first "]>" that follows a "]".
func (s *scanner) cdataCE(i int) int {
	for j := i; j+1 < len(s.rs); j++ {
		if s.rs[j] == ']' && s.rs[j+1] == '>' {
			return j + 2
		}
	}
	return -1
}

// quoted matches QuoteSE.
func (s *scanner) quoted(i int) int {
	if i >= len(s.rs) {
		return -1
	}
	q := s.rs[i]
	if q != '"' && q != '\'' {
		return -1
	}
	for j := i + 1; j < len(s.rs); j++ {
		if s.rs[j] == q {
			return j + 1
		}
	}
	return -1
}

// dtIdentSE matches S Name (S (Name|QuoteSE))*
func (s *scanner) dtIdentSE(i int) int {
	j := s.space(i)
	if j < 0 {
		return -1
	}
	k := s.name(j)
	if k < 0 {
		return -1
	}
	j = k
	for {
		sp := s.space(j)
		if sp < 0 {
			break
		}
		if n := s.name(sp); n >= 0 {
			j = n
			continue
		}
		if q := s.quoted(sp); q >= 0 {
			j = q
			continue
		}
		break
	}
	return j
}

// dtItemSE matches DT_ItemSE.
func (s *scanner) dtItemSE(i int) int {
	if i >= len(s.rs) {
		return -1
	}
	if s.rs[i] == '<' {
		j := i + 1
		if j < len(s.rs) && s.rs[j] == '!' {
			j++
			if s.has(j, "--") {
				k := s.until2Hyphens(j + 2)
				if k < 0 || k >= len(s.rs) || s.rs[k] != '>' {
					return -1
				}
				return k + 1
			}
			if j < len(s.rs) && s.rs[j] != '-' {
				j++
				if k := s.markupDeclCE(j); k >= 0 {
					return k
				}
			}
			return -1
		}
		if j < len(s.rs) && s.rs[j] == '?' {
			j++
			k := s.name(j)
			if k < 0 {
				return -1
			}
			if t := s.piTail(k); t >= 0 {
				return t
			}
			return -1
		}
		return -1
	}
	if s.rs[i] == '%' {
		k := s.name(i + 1)
		if k >= 0 && k < len(s.rs) && s.rs[k] == ';' {
			return k + 1
		}
		return -1
	}
	if j := s.space(i); j >= 0 {
		return j
	}
	return -1
}

// markupDeclCE matches (?:[^\]"'><]+|QuoteSE)*>
func (s *scanner) markupDeclCE(i int) int {
	j := i
	for j < len(s.rs) {
		c := s.rs[j]
		if c == '>' {
			return j + 1
		}
		if c == '"' || c == '\'' {
			q := s.quoted(j)
			if q < 0 {
				return -1
			}
			j = q
			continue
		}
		if c == ']' || c == '<' {
			return -1
		}
		j++
	}
	return -1
}

// docTypeCE matches DocTypeCE.
func (s *scanner) docTypeCE(i int) int {
	j := s.dtIdentSE(i)
	if j < 0 {
		return -1
	}
	j = s.optSpace(j)
	if j < len(s.rs) && s.rs[j] == '[' {
		k := j + 1
		for {
			n := s.dtItemSE(k)
			if n < 0 {
				break
			}
			k = n
		}
		if k < len(s.rs) && s.rs[k] == ']' {
			j = s.optSpace(k + 1)
		}
	}
	if j < len(s.rs) && s.rs[j] == '>' {
		j++
	}
	return j
}

// piTail matches PI_Tail.
func (s *scanner) piTail(i int) int {
	if s.has(i, "?>") {
		return i + 2
	}
	if i < len(s.rs) && isSpaceRune(s.rs[i]) {
		// S1 UntilQMs (?:[^>?] UntilQMs)* >
		j := i + 1
		for j < len(s.rs) {
			// UntilQMs: [^?]*\?+
			k := j
			for k < len(s.rs) && s.rs[k] != '?' {
				k++
			}
			if k >= len(s.rs) {
				return -1
			}
			for k < len(s.rs) && s.rs[k] == '?' {
				k++
			}
			if k < len(s.rs) && s.rs[k] == '>' {
				return k + 1
			}
			if k >= len(s.rs) {
				return -1
			}
			// [^>?] then repeat
			j = k + 1
		}
		return -1
	}
	return -1
}

// attValSE matches AttValSE.
func (s *scanner) attValSE(i int) int {
	if q := s.quoted(i); q >= 0 {
		return q
	}
	j := i
	for j < len(s.rs) {
		c := s.rs[j]
		if isSpaceRune(c) || c == '=' || c == '<' || c == '>' || c == '`' {
			break
		}
		j++
	}
	if j == i {
		return -1
	}
	return j
}

// simple matches Simple.
func (s *scanner) simple(i int) int {
	j := i
	for j < len(s.rs) {
		c := s.rs[j]
		if c == '"' || c == '\'' || c == '>' || c == '/' {
			break
		}
		j++
	}
	if j == i {
		return -1
	}
	return j
}

// elemTagCE matches ElemTagCE, returning the end offset or -1.
func (s *scanner) elemTagCE(i int) int {
	j := s.name(i)
	if j < 0 {
		return -1
	}
	for {
		sp := s.space(j)
		if sp < 0 {
			break
		}
		n := s.name(sp)
		if n < 0 {
			break
		}
		// Either "=" with a value, or no "=" at all.
		eq := s.optSpace(n)
		if eq < len(s.rs) && s.rs[eq] == '=' {
			v := s.optSpace(eq + 1)
			if k := s.attValSE(v); k >= 0 {
				j = k
				continue
			}
			if k := s.simple(v); k >= 0 {
				j = k
				continue
			}
			break
		}
		// Negative lookahead (?!(?:S)?=) succeeded.
		j = n
	}
	j = s.optSpace(j)
	if j < len(s.rs) && s.rs[j] == '/' && j+1 < len(s.rs) && s.rs[j+1] == '>' {
		return j + 2
	}
	if j < len(s.rs) && s.rs[j] == '>' {
		return j + 1
	}
	return j
}

// markup matches MarkupSPE at i, which always succeeds for a "<".
func (s *scanner) markup(i int) int {
	j := i + 1
	if j >= len(s.rs) {
		return j
	}
	switch s.rs[j] {
	case '!':
		j++
		if s.has(j, "--") {
			if k := s.commentCE(j + 2); k >= 0 {
				return k
			}
			return j + 2
		}
		if s.has(j, "[CDATA[") {
			if k := s.cdataCE(j + 7); k >= 0 {
				return k
			}
			return j + 7
		}
		if s.has(j, "DOCTYPE") {
			if k := s.docTypeCE(j + 7); k >= 0 {
				return k
			}
			return j + 7
		}
		return j
	case '?':
		j++
		k := s.name(j)
		if k < 0 {
			return j
		}
		if t := s.piTail(k); t >= 0 {
			return t
		}
		return k
	case '/':
		j++
		k := s.name(j)
		if k < 0 {
			return j
		}
		k = s.optSpace(k)
		if k < len(s.rs) && s.rs[k] == '>' {
			return k + 1
		}
		return k
	default:
		if k := s.elemTagCE(j); k >= 0 {
			return k
		}
		return j
	}
}

// iterXML tokenizes markup as iter_xml does.
func iterXML(body, filename string) []*Token {
	s := &scanner{rs: []rune(body)}
	var out []*Token
	i := 0
	for i < len(s.rs) {
		if s.rs[i] != '<' {
			j := i
			for j < len(s.rs) && s.rs[j] != '<' {
				j++
			}
			out = append(out, newToken(string(s.rs[i:j]), i, body, true, filename))
			i = j
			continue
		}
		j := s.markup(i)
		if j <= i {
			j = i + 1
		}
		out = append(out, newToken(string(s.rs[i:j]), i, body, true, filename))
		i = j
	}
	return out
}
