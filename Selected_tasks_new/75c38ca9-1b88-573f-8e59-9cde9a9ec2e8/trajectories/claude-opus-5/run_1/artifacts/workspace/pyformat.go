package markdown2

import (
	"fmt"
	"strconv"
	"strings"
)

// parsePyInt parses an integer the way Python's int() does for the forms
// that can appear in extra arguments.
func parsePyInt(s string) (int, error) {
	t := pyStrip(s)
	t = strings.ReplaceAll(t, "_", "")
	if t == "" {
		return 0, fmt.Errorf("invalid literal for int(): %q", s)
	}
	return strconv.Atoi(t)
}

// formatValueError is returned for a template that Python's % operator would
// reject outright, as opposed to one with the wrong number of arguments.
type formatValueError struct{ msg string }

func (e *formatValueError) Error() string { return e.msg }

// pyPercentFormat applies Python's % string formatting for the %s and %d
// conversions used by footnote back links.
func pyPercentFormat(template string, args ...any) (string, error) {
	var sb strings.Builder
	argIdx := 0
	for i := 0; i < len(template); i++ {
		if template[i] != '%' {
			sb.WriteByte(template[i])
			continue
		}
		if i+1 >= len(template) {
			return "", &formatValueError{"incomplete format"}
		}
		i++
		// Skip flags, width and precision.
		start := i
		for i < len(template) && strings.IndexByte("-+ #0123456789.", template[i]) >= 0 {
			i++
		}
		if i >= len(template) {
			return "", &formatValueError{"incomplete format"}
		}
		verb := template[i]
		spec := template[start:i]
		if verb == '%' && spec == "" {
			sb.WriteByte('%')
			continue
		}
		if argIdx >= len(args) {
			return "", fmt.Errorf("not enough arguments for format string")
		}
		arg := args[argIdx]
		argIdx++
		switch verb {
		case 's':
			sb.WriteString(fmt.Sprintf("%"+spec+"v", arg))
		case 'd', 'i':
			n, ok := toInt(arg)
			if !ok {
				return "", fmt.Errorf("%%d format: a number is required")
			}
			sb.WriteString(fmt.Sprintf("%"+spec+"d", n))
		default:
			return "", &formatValueError{fmt.Sprintf("unsupported format character %q", verb)}
		}
	}
	if argIdx != len(args) {
		return "", fmt.Errorf("not all arguments converted during string formatting")
	}
	return sb.String(), nil
}
