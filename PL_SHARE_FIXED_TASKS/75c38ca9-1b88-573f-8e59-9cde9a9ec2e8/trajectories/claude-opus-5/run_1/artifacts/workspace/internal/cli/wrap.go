package cli

import (
	"strings"

	"github.com/trentm/python-markdown2/internal/pyre"
)

// The help text layout follows Python's argparse, which in turn uses
// textwrap. The pieces below reproduce enough of textwrap.wrap to render
// identical help output.

const (
	twWhitespace   = "[\\\t\\\n\\\v\\\f\\\r\\ ]"
	twNoWhitespace = "[^\\\t\\\n\\\v\\\f\\\r\\ ]"
	twWordPunct    = `[\w!"'&.,?]`
	twLetter       = `[^\d\W]`
)

var wordsepRe = pyre.MustCompile(`
    ( # any whitespace
      `+twWhitespace+`+
    | # em-dash between words
      (?<=`+twWordPunct+`) -{2,} (?=\w)
    | # word, possibly hyphenated
      `+twNoWhitespace+`+? (?:
        # hyphenated word
          -(?: (?<=`+twLetter+`{2}-) | (?<=`+twLetter+`-`+twLetter+`-))
          (?= `+twLetter+` -? `+twLetter+`)
        | # end of word
          (?=`+twWhitespace+`|\Z)
        | # em-dash
          (?<=`+twWordPunct+`) (?=-{2,}\w)
        )
    )`, pyre.Verbose)

// wrap splits text into lines of at most width characters, like
// textwrap.wrap with its default settings.
func wrap(text string, width int) []string {
	text = mungeWhitespace(text)
	var chunks []string
	for _, c := range wordsepRe.Split(text, -1) {
		if c != "" {
			chunks = append(chunks, c)
		}
	}
	return wrapChunks(chunks, width)
}

func mungeWhitespace(text string) string {
	text = expandTabs(text, 8)
	return strings.NewReplacer(
		"\t", " ", "\n", " ", "\v", " ", "\f", " ", "\r", " ",
	).Replace(text)
}

func expandTabs(s string, tabsize int) string {
	if !strings.Contains(s, "\t") {
		return s
	}
	var sb strings.Builder
	col := 0
	for _, r := range s {
		switch r {
		case '\t':
			n := tabsize - col%tabsize
			sb.WriteString(strings.Repeat(" ", n))
			col += n
		case '\n', '\r':
			sb.WriteRune(r)
			col = 0
		default:
			sb.WriteRune(r)
			col++
		}
	}
	return sb.String()
}

func wrapChunks(chunks []string, width int) []string {
	var lines []string
	// The chunks are consumed from the end, as textwrap does.
	rev := make([]string, len(chunks))
	for i, c := range chunks {
		rev[len(chunks)-1-i] = c
	}
	for len(rev) > 0 {
		var curLine []string
		curLen := 0

		if strings.TrimSpace(rev[len(rev)-1]) == "" && len(lines) > 0 {
			rev = rev[:len(rev)-1]
		}
		for len(rev) > 0 {
			l := len(rev[len(rev)-1])
			if curLen+l > width {
				break
			}
			curLine = append(curLine, rev[len(rev)-1])
			rev = rev[:len(rev)-1]
			curLen += l
		}
		if len(rev) > 0 && len(rev[len(rev)-1]) > width {
			rev, curLine = handleLongWord(rev, curLine, curLen, width)
		}
		if len(curLine) > 0 && strings.TrimSpace(curLine[len(curLine)-1]) == "" {
			curLine = curLine[:len(curLine)-1]
		}
		if len(curLine) > 0 {
			lines = append(lines, strings.Join(curLine, ""))
		}
	}
	return lines
}

func handleLongWord(rev, curLine []string, curLen, width int) ([]string, []string) {
	spaceLeft := 1
	if width >= 1 {
		spaceLeft = width - curLen
	}
	end := spaceLeft
	chunk := rev[len(rev)-1]
	if len(chunk) > spaceLeft {
		if hyphen := strings.LastIndex(chunk[:spaceLeft], "-"); hyphen > 0 {
			if strings.Trim(chunk[:hyphen], "-") != "" {
				end = hyphen + 1
			}
		}
	}
	if end > len(chunk) {
		end = len(chunk)
	}
	curLine = append(curLine, chunk[:end])
	rev[len(rev)-1] = chunk[end:]
	if rev[len(rev)-1] == "" {
		rev = rev[:len(rev)-1]
	}
	return rev, curLine
}
