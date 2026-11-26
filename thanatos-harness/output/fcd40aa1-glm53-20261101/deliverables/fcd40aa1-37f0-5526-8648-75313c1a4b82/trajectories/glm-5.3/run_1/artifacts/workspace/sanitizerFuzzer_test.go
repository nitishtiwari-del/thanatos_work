package sanitize

import (
	"os"
	"testing"
)

// doNothingPolicy is the policy the original's fuzzer sanitized with, which
// accepts every event and writes nothing, so that only the sanitizer itself is
// under test.
type doNothingPolicy struct{}

func (doNothingPolicy) OpenDocument()                    {}
func (doNothingPolicy) CloseDocument()                   {}
func (doNothingPolicy) OpenTag(name string, attrs *AttrList) {}
func (doNothingPolicy) CloseTag(name string)             {}
func (doNothingPolicy) Text(text string)                 {}

// awkwardChars are the characters the sanitizer strips, normalizes, writes as
// references or treats as whitespace.  The original also listed the halves of
// surrogate pairs for the noncharacters at the end of the supplementary
// planes; a Go string holds UTF-8, so those appear here as the bytes of a
// surrogate written on its own, which the lexer reads as invalid UTF-8 and
// which the library maps to the noncharacters it puts in their place.
var awkwardChars = []string{
	"\x00", "\x01", "\t", "\n", "\x0b", "\f", "\r", "\x1c", "\x1f",
	" ", "\x7f", "\u0080", "\u0085", "\u009f", "\u00a0", "\u2028",
	"\u3000", "\xed\xa0\x80", "\xed\xa0\xbf", "\xed\xaf\xbf", "\xed\xb0\x80",
	"\xed\xbf\xbe", "\xed\xbf\xbf", "\ufdd0", "\ufdef", "\ufe64", "\ufeff",
	"\uff1c", "\ufffd", "\ufffe", "\uffff",
}

// TestFuzzHtmlParser throws malformed inputs at the sanitizer to try and crash
// it.  The original ran the inputs on a thread pool so that an infinite loop
// would not hang the test runner; a run that hangs here hangs the test, which
// is the same information.
//
// Like the original's, this test is stochastic: set SANITIZE_TEST_SEED to
// repeat what a run saw.
func TestFuzzHtmlParser(t *testing.T) {
	benchmarkBytes, err := os.ReadFile("testdata/benchmark-data/Yahoo!.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(benchmarkBytes)
	length := len(html)

	rnd := fuzzRnd()
	for run := 1000; run > 0; run-- {
		fuzzy := []byte(html)
		for fuzz := rnd.NextInt(25) + 1; fuzz > 0; fuzz-- {
			if rnd.NextBoolean() {
				// Half of the time pick a character that the sanitizer
				// strips, normalizes or treats as whitespace, since dropping
				// a character is where two harmless tokens can join into a
				// harmful one.
				what := rnd.NextInt(0x10000)
				if rnd.NextBoolean() {
					what = awkwardChars[rnd.NextInt(len(awkwardChars))]
				} else {
					what = string(rune(what))
				}
				copyAt(fuzzy, rnd.NextInt(length), what)
				continue
			}
			s0 := rnd.NextInt(length - 1)
			d := absFloat(rnd.NextGaussian()) / 3.0
			e0 := s0 + int(float64(rnd.NextInt(length-s0))*d)
			if e0 >= length {
				e0 = s0 + 1
			}
			s1 := rnd.NextInt(length - 1)
			d = absFloat(rnd.NextGaussian()) / 3.0
			e1 := s1 + int(float64(rnd.NextInt(length-s1))*d)
			if e1 >= length {
				e1 = s1 + 1
			}
			if s0 > s1 {
				s0, s1 = s1, s0
				e0, e1 = e1, e0
			}
			if e0 > s1 {
				e0 = s1
			}
			// Swap the ranges [s0, e0) and [s1, e1).
			fuzzy = append([]byte(nil), fuzzy[:s0]...)
			fuzzy = append(fuzzy, fuzzy[s1:e1]...)
			fuzzy = append(fuzzy, fuzzy[e0:s1]...)
			fuzzy = append(fuzzy, fuzzy[s0:e0]...)
			fuzzy = append(fuzzy, fuzzy[e1:]...)
		}
		// A panic is the failure the original collected from its pool
		// threads; recover() here reports it with the seed it happened at.
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s\nsanitize panicked on <<<%s>>>",
						fuzzMessage("panic"), fuzzy)
				}
			}()
			Sanitize(string(fuzzy), doNothingPolicy{})
		}()
	}
}

// copyAt copies what over the bytes of buf at offset, as far as it goes.
func copyAt(buf []byte, offset int, what string) {
	copy(buf[offset:], what)
}

// absFloat is the original's Math.abs for the lengths the fuzzer draws.
func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
