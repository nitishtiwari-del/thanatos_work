package lexer_test

import (
	"reflect"
	"testing"

	"github.com/ryanmab/ignored/lexer"
)

// token builds a token of the given kind, with the payload of a literal, range or comment
// token.
func token(kind lexer.Kind, bytes ...byte) lexer.Token {
	if len(bytes) == 0 {
		return lexer.Token{Kind: kind}
	}
	return lexer.Token{Kind: kind, Bytes: bytes}
}

// tokensEqual reports whether two token streams hold the same tokens, with the same
// payloads.
func tokensEqual(got, want lexer.TokenStream) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i].Kind != want[i].Kind {
			return false
		}
		if !bytesEqual(got[i].Bytes, want[i].Bytes) {
			return false
		}
	}
	return true
}

// bytesEqual compares the payloads of two tokens, treating nil and empty payloads alike.
func bytesEqual(got, want []byte) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

// TestLexing checks the tokens produced for a range of patterns, and that token streams
// convert back into the pattern which produced them.
func TestLexing(t *testing.T) {
	tests := []struct {
		pattern string
		stream  lexer.TokenStream
		failure string
	}{
		{
			pattern: `hello`,
			stream: lexer.TokenStream{
				token(lexer.ImplicitLiteral, 'h', 'e', 'l', 'l', 'o'),
			},
		},
		{
			pattern: `hello\world`,
			stream: lexer.TokenStream{
				token(lexer.ImplicitLiteral, 'h', 'e', 'l', 'l', 'o'),
				token(lexer.ExplicitLiteral, 'w'),
				token(lexer.ImplicitLiteral, 'o', 'r', 'l', 'd'),
			},
		},
		{
			pattern: `hello\`,
			failure: `hello\`,
		},
		{
			pattern: `!foo`,
			stream: lexer.TokenStream{
				token(lexer.Negation),
				token(lexer.ImplicitLiteral, 'f', 'o', 'o'),
			},
		},
		{
			pattern: `\!foo`,
			stream: lexer.TokenStream{
				token(lexer.ExplicitLiteral, '!'),
				token(lexer.ImplicitLiteral, 'f', 'o', 'o'),
			},
		},
		{
			pattern: `fo!o`,
			stream: lexer.TokenStream{
				token(lexer.ImplicitLiteral, 'f', 'o', '!', 'o'),
			},
		},
		{
			pattern: `!fo!o`,
			stream: lexer.TokenStream{
				token(lexer.Negation),
				token(lexer.ImplicitLiteral, 'f', 'o', '!', 'o'),
			},
		},
		{
			pattern: `hello/world/`,
			stream: lexer.TokenStream{
				token(lexer.ImplicitLiteral, 'h', 'e', 'l', 'l', 'o'),
				token(lexer.DirectorySeparator),
				token(lexer.ImplicitLiteral, 'w', 'o', 'r', 'l', 'd'),
				token(lexer.DirectorySeparator),
			},
		},
		{
			pattern: `hello/?/world/`,
			stream: lexer.TokenStream{
				token(lexer.ImplicitLiteral, 'h', 'e', 'l', 'l', 'o'),
				token(lexer.DirectorySeparator),
				token(lexer.QuestionMark),
				token(lexer.DirectorySeparator),
				token(lexer.ImplicitLiteral, 'w', 'o', 'r', 'l', 'd'),
				token(lexer.DirectorySeparator),
			},
		},
		{
			pattern: `**`,
			stream: lexer.TokenStream{
				token(lexer.DoubleAsterisk),
			},
		},
		{
			pattern: `/foo/**/*bar`,
			stream: lexer.TokenStream{
				token(lexer.DirectorySeparator),
				token(lexer.ImplicitLiteral, 'f', 'o', 'o'),
				token(lexer.DirectorySeparator),
				token(lexer.DoubleAsterisk),
				token(lexer.DirectorySeparator),
				token(lexer.Asterisk),
				token(lexer.ImplicitLiteral, 'b', 'a', 'r'),
			},
		},
		{
			pattern: `/*****`,
			stream: lexer.TokenStream{
				token(lexer.DirectorySeparator),
				token(lexer.DoubleAsterisk),
				token(lexer.DoubleAsterisk),
				token(lexer.Asterisk),
			},
		},
		{
			pattern: `hello/[a-zA-Z0-9]/world`,
			stream: lexer.TokenStream{
				token(lexer.ImplicitLiteral, 'h', 'e', 'l', 'l', 'o'),
				token(lexer.DirectorySeparator),
				token(lexer.Range, 'a', '-', 'z', 'A', '-', 'Z', '0', '-', '9'),
				token(lexer.DirectorySeparator),
				token(lexer.ImplicitLiteral, 'w', 'o', 'r', 'l', 'd'),
			},
		},
		{
			pattern: `hello/[a-/world`,
			failure: `hello/[a-/world`,
		},
		{
			pattern: `/hello/[a-zA-Z0-9]/world/`,
			stream: lexer.TokenStream{
				token(lexer.DirectorySeparator),
				token(lexer.ImplicitLiteral, 'h', 'e', 'l', 'l', 'o'),
				token(lexer.DirectorySeparator),
				token(lexer.Range, 'a', '-', 'z', 'A', '-', 'Z', '0', '-', '9'),
				token(lexer.DirectorySeparator),
				token(lexer.ImplicitLiteral, 'w', 'o', 'r', 'l', 'd'),
				token(lexer.DirectorySeparator),
			},
		},
		{
			pattern: `# Hello World`,
			stream: lexer.TokenStream{
				token(lexer.Comment, ' ', 'H', 'e', 'l', 'l', 'o', ' ', 'W', 'o', 'r', 'l', 'd'),
			},
		},
		{
			pattern: `!deep_keep.log`,
			stream: lexer.TokenStream{
				token(lexer.Negation),
				token(lexer.ImplicitLiteral, 'd', 'e', 'e', 'p', '_', 'k', 'e', 'e', 'p', '.', 'l', 'o', 'g'),
			},
		},
		{
			pattern: `foo `,
			stream: lexer.TokenStream{
				token(lexer.ImplicitLiteral, 'f', 'o', 'o', ' '),
			},
		},
		{
			pattern: `foo \ `,
			stream: lexer.TokenStream{
				token(lexer.ImplicitLiteral, 'f', 'o', 'o', ' '),
				token(lexer.ExplicitLiteral, ' '),
			},
		},
		{
			pattern: ``,
			stream:  lexer.TokenStream{},
		},
		{
			pattern: `   `,
			stream: lexer.TokenStream{
				token(lexer.ImplicitLiteral, ' ', ' ', ' '),
			},
		},
		{
			pattern: `fileé.txt`,
			stream: lexer.TokenStream{
				token(lexer.ImplicitLiteral, 'f', 'i', 'l', 'e', 0xc3, 0xa9, '.', 't', 'x', 't'),
			},
		},
	}

	for index, test := range tests {
		t.Run(caseName(index), func(t *testing.T) {
			stream, err := lexer.Analyse(test.pattern)

			if test.failure != "" {
				if err == nil {
					t.Fatalf("Analyse(%q) = %v, want an error", test.pattern, stream)
				}
				if err.Error() != "Invalid pattern: "+test.failure {
					t.Fatalf("Analyse(%q) error = %q, want %q", test.pattern, err, "Invalid pattern: "+test.failure)
				}
				return
			}

			if err != nil {
				t.Fatalf("Analyse(%q) failed: %v", test.pattern, err)
			}
			if !tokensEqual(stream, test.stream) {
				t.Fatalf("Analyse(%q) = %v, want %v", test.pattern, stream, test.stream)
			}

			// Token streams should convert back into a byte-for-byte identical string.
			if pattern := stream.String(); pattern != test.pattern {
				t.Fatalf("String() = %q, want %q", pattern, test.pattern)
			}
		})
	}
}

// caseName returns the name of the case with the given index, starting at one.
func caseName(index int) string {
	return "case_" + itoa(index+1)
}

// itoa converts a small positive number to its decimal representation.
func itoa(value int) string {
	if value < 10 {
		return string(rune('0' + value))
	}
	return itoa(value/10) + string(rune('0'+value%10))
}

// TestLexingNeverPanics checks that lexing arbitrary patterns never fails, which is the
// property the original implementation fuzzes for.
func TestLexingNeverPanics(t *testing.T) {
	for _, pattern := range fuzzPatterns() {
		stream, err := lexer.Analyse(pattern)
		if err != nil {
			t.Fatalf("Analyse(%q) failed: %v", pattern, err)
		}
		if pattern == "" {
			if len(stream) != 0 {
				t.Fatalf("Analyse(%q) = %v, want no tokens", pattern, stream)
			}
			continue
		}
		if stream.String() != pattern {
			t.Fatalf("String() = %q, want %q", stream.String(), pattern)
		}
	}
}

// fuzzPatterns generates ".gitignore" like patterns, covering literals, wildcards, ranges,
// escapes, comments and negations.
func fuzzPatterns() []string {
	components := []string{
		"abcdef", "ghijkl", "x", "a.b", "_", "-", "0123456789",
		"*", "**", "?", "[abc]", "[0-9]", "[a-z]", `[\d]`, `[\x41]`,
		`\!`, `\#`, `\ `, `\\`, `\*`, `\.`, `/`,
	}

	patterns := make([]string, 0, 512)
	for i := range 8 {
		for j := range 8 {
			pattern := components[i] + components[j]
			switch (i + j) % 7 {
			case 0:
				pattern = "# " + pattern
			case 1:
				pattern = "!" + pattern
			case 2:
				pattern = "/" + pattern
			case 3:
				pattern += "/"
			case 4:
				pattern += " "
			case 5:
				pattern = "  " + pattern + "  "
			}
			patterns = append(patterns, pattern)
		}
	}
	return patterns
}

// TestTokenAsStr checks the string representation of tokens, including tokens whose
// payload is not valid UTF-8.
func TestTokenAsStr(t *testing.T) {
	tests := []struct {
		token lexer.Token
		want  string
	}{
		{token(lexer.Negation), "!"},
		{token(lexer.DirectorySeparator), "/"},
		{token(lexer.Asterisk), "*"},
		{token(lexer.DoubleAsterisk), "**"},
		{token(lexer.QuestionMark), "?"},
		{token(lexer.ImplicitLiteral, 'h', 'i'), "hi"},
		{token(lexer.ExplicitLiteral, '!'), "!"},
		{token(lexer.Range, 'a', '-', 'z'), "a-z"},
		{token(lexer.Comment, ' ', 'x'), " x"},
		// A payload which is not valid UTF-8 has no string representation.
		{token(lexer.ImplicitLiteral, 'x', 0xff), ""},
	}

	for _, test := range tests {
		if got := test.token.AsStr(); got != test.want {
			t.Fatalf("AsStr() = %q, want %q", got, test.want)
		}
	}
}

// TestStreamString checks that token streams convert back into the escaping of the
// original pattern.
func TestStreamString(t *testing.T) {
	tests := []struct {
		stream lexer.TokenStream
		want   string
	}{
		{lexer.TokenStream{}, ""},
		{lexer.TokenStream{token(lexer.Negation)}, "!"},
		{lexer.TokenStream{token(lexer.ExplicitLiteral, '*')}, `\*`},
		{lexer.TokenStream{token(lexer.Range, 'a')}, "[a]"},
		{lexer.TokenStream{token(lexer.Comment, ' ', 'x')}, "# x"},
	}

	for _, test := range tests {
		if got := test.stream.String(); got != test.want {
			t.Fatalf("String() = %q, want %q", got, test.want)
		}
	}
}

// TestKindValues checks the values of the token kinds, which are part of the interface.
func TestKindValues(t *testing.T) {
	kinds := []lexer.Kind{
		lexer.Negation,
		lexer.ExplicitLiteral,
		lexer.ImplicitLiteral,
		lexer.DirectorySeparator,
		lexer.Asterisk,
		lexer.DoubleAsterisk,
		lexer.QuestionMark,
		lexer.Range,
		lexer.Comment,
	}

	want := make([]int, len(kinds))
	for i := range want {
		want[i] = i
	}

	got := make([]int, len(kinds))
	for i, kind := range kinds {
		got[i] = int(kind)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Kind values = %v, want %v", got, want)
	}
}
