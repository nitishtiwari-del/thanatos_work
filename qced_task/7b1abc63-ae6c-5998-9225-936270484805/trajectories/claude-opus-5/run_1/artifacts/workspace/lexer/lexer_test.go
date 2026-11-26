package lexer_test

import (
	"fmt"
	"math/rand"
	"reflect"
	"testing"

	"github.com/ryanmab/ignored/internal/fuzz"
	"github.com/ryanmab/ignored/lexer"
)

func TestLexing(t *testing.T) {
	cases := []struct {
		pattern string
		output  lexer.TokenStream
		err     error
	}{
		{
			pattern: `hello`,
			output: lexer.TokenStream{
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'h', 'e', 'l', 'l', 'o'}},
			},
		},
		{
			pattern: `hello\world`,
			output: lexer.TokenStream{
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'h', 'e', 'l', 'l', 'o'}},
				{Kind: lexer.ExplicitLiteral, Bytes: []byte{'w'}},
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'o', 'r', 'l', 'd'}},
			},
		},
		{
			pattern: `hello\`,
			err:     &lexer.Error{Pattern: `hello\`},
		},
		{
			pattern: `!foo`,
			output: lexer.TokenStream{
				{Kind: lexer.Negation},
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'f', 'o', 'o'}},
			},
		},
		{
			pattern: `\!foo`,
			output: lexer.TokenStream{
				{Kind: lexer.ExplicitLiteral, Bytes: []byte{'!'}},
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'f', 'o', 'o'}},
			},
		},
		{
			pattern: `fo!o`,
			output: lexer.TokenStream{
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'f', 'o', '!', 'o'}},
			},
		},
		{
			pattern: `!fo!o`,
			output: lexer.TokenStream{
				{Kind: lexer.Negation},
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'f', 'o', '!', 'o'}},
			},
		},
		{
			pattern: `hello/world/`,
			output: lexer.TokenStream{
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'h', 'e', 'l', 'l', 'o'}},
				{Kind: lexer.DirectorySeparator},
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'w', 'o', 'r', 'l', 'd'}},
				{Kind: lexer.DirectorySeparator},
			},
		},
		{
			pattern: `hello/?/world/`,
			output: lexer.TokenStream{
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'h', 'e', 'l', 'l', 'o'}},
				{Kind: lexer.DirectorySeparator},
				{Kind: lexer.QuestionMark},
				{Kind: lexer.DirectorySeparator},
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'w', 'o', 'r', 'l', 'd'}},
				{Kind: lexer.DirectorySeparator},
			},
		},
		{
			pattern: `**`,
			output: lexer.TokenStream{
				{Kind: lexer.DoubleAsterisk},
			},
		},
		{
			pattern: `/foo/**/*bar`,
			output: lexer.TokenStream{
				{Kind: lexer.DirectorySeparator},
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'f', 'o', 'o'}},
				{Kind: lexer.DirectorySeparator},
				{Kind: lexer.DoubleAsterisk},
				{Kind: lexer.DirectorySeparator},
				{Kind: lexer.Asterisk},
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'b', 'a', 'r'}},
			},
		},
		{
			pattern: `/*****`,
			output: lexer.TokenStream{
				{Kind: lexer.DirectorySeparator},
				{Kind: lexer.DoubleAsterisk},
				{Kind: lexer.DoubleAsterisk},
				{Kind: lexer.Asterisk},
			},
		},
		{
			pattern: `hello/[a-zA-Z0-9]/world`,
			output: lexer.TokenStream{
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'h', 'e', 'l', 'l', 'o'}},
				{Kind: lexer.DirectorySeparator},
				{Kind: lexer.Range, Bytes: []byte{'a', '-', 'z', 'A', '-', 'Z', '0', '-', '9'}},
				{Kind: lexer.DirectorySeparator},
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'w', 'o', 'r', 'l', 'd'}},
			},
		},
		{
			pattern: `hello/[a-/world`,
			err:     &lexer.Error{Pattern: `hello/[a-/world`},
		},
		{
			pattern: `/hello/[a-zA-Z0-9]/world/`,
			output: lexer.TokenStream{
				{Kind: lexer.DirectorySeparator},
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'h', 'e', 'l', 'l', 'o'}},
				{Kind: lexer.DirectorySeparator},
				{Kind: lexer.Range, Bytes: []byte{'a', '-', 'z', 'A', '-', 'Z', '0', '-', '9'}},
				{Kind: lexer.DirectorySeparator},
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'w', 'o', 'r', 'l', 'd'}},
				{Kind: lexer.DirectorySeparator},
			},
		},
		{
			pattern: `# Hello World`,
			output: lexer.TokenStream{
				{Kind: lexer.Comment, Bytes: []byte{' ', 'H', 'e', 'l', 'l', 'o', ' ', 'W', 'o', 'r', 'l', 'd'}},
			},
		},
		{
			pattern: `!deep_keep.log`,
			output: lexer.TokenStream{
				{Kind: lexer.Negation},
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'d', 'e', 'e', 'p', '_', 'k', 'e', 'e', 'p', '.', 'l', 'o', 'g'}},
			},
		},
		{
			pattern: `foo `,
			output: lexer.TokenStream{
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'f', 'o', 'o', ' '}},
			},
		},
		{
			pattern: `foo \ `,
			output: lexer.TokenStream{
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'f', 'o', 'o', ' '}},
				{Kind: lexer.ExplicitLiteral, Bytes: []byte{' '}},
			},
		},
		{
			pattern: ``,
			output:  lexer.TokenStream{},
		},
		{
			pattern: `   `,
			output: lexer.TokenStream{
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{' ', ' ', ' '}},
			},
		},
		{
			pattern: `fileé.txt`,
			output: lexer.TokenStream{
				{Kind: lexer.ImplicitLiteral, Bytes: []byte{'f', 'i', 'l', 'e', 0xc3, 0xa9, '.', 't', 'x', 't'}},
			},
		},
	}

	for i, test := range cases {
		t.Run(fmt.Sprintf("case_%d", i+1), func(t *testing.T) {
			output, err := lexer.Analyse(test.pattern)

			if !reflect.DeepEqual(err, test.err) {
				t.Fatalf("Analyse(%q) error = %v, want %v", test.pattern, err, test.err)
			}

			if !reflect.DeepEqual(output, test.output) {
				t.Fatalf("Analyse(%q) = %v, want %v", test.pattern, output, test.output)
			}

			if err == nil {
				// Token streams should convert back into a byte-for-byte
				// identical string.
				if got := output.String(); got != test.pattern {
					t.Errorf("Analyse(%q).String() = %q", test.pattern, got)
				}
			}
		})
	}
}

func TestLexingNeverPanics(t *testing.T) {
	rng := rand.New(rand.NewSource(1))

	for i := 0; i < 256; i++ {
		pattern := fuzz.Pattern(rng)

		// This should never panic and should return no error.
		if _, err := lexer.Analyse(pattern); err != nil {
			t.Errorf("Failed to lex pattern: %q: %v", pattern, err)
		}
	}
}
