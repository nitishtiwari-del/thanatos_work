package mpmath

import (
	"strconv"
	"strings"

	"github.com/mpmath/mpmath/internal/libmp"
	"github.com/mpmath/mpmath/internal/pyerr"
)

// defaultPrec and defaultDps are the precision of a Python float, which the
// original uses as its default.
const (
	defaultPrec = 53
	defaultDps  = 15
)

// Context is mpmath's mp: the working precision, rounding mode and printing
// settings shared by the values it creates.
type Context struct {
	prec          int
	dps           int
	rounding      string
	pretty        bool
	prettyReprDps bool
	trapComplex   bool
}

// NewContext returns a context with the original's default settings.
func NewContext() *Context {
	c := &Context{}
	c.rounding = libmp.RoundNearest
	c.setPrecRaw(defaultPrec)
	return c
}

// Prec returns the working precision in bits.
func (c *Context) Prec() int { return c.prec }

// SetPrec sets the working precision in bits.
func (c *Context) SetPrec(n int) { c.setPrecRaw(n) }

func (c *Context) setPrecRaw(n int) {
	c.prec = n
	if c.prec < 1 {
		c.prec = 1
	}
	c.dps = libmp.PrecToDps(n)
}

// Dps returns the working precision in decimal digits.
func (c *Context) Dps() int { return c.dps }

// SetDps sets the working precision in decimal digits.
func (c *Context) SetDps(n int) {
	c.prec = libmp.DpsToPrec(n)
	c.dps = n
	if c.dps < 1 {
		c.dps = 1
	}
}

// Rounding returns the rounding mode.
func (c *Context) Rounding() string { return c.rounding }

// SetRounding sets the rounding mode. It accepts both mpmath's and MPFR's
// names of the five modes.
func (c *Context) SetRounding(r string) (err error) {
	defer catch(&err)
	m, ok := mpfrRoundingMap[r]
	if !ok {
		pyerr.Value("invalid rounding mode")
	}
	c.rounding = m
	return nil
}

// Pretty reports whether repr prints values without the mpf() wrapper.
func (c *Context) Pretty() bool { return c.pretty }

// SetPretty sets the pretty printing flag.
func (c *Context) SetPretty(v bool) { c.pretty = v }

// PrettyDps returns the number of digits pretty repr uses, either "str" or
// "repr".
func (c *Context) PrettyDps() string {
	if c.prettyReprDps {
		return "repr"
	}
	return "str"
}

// SetPrettyDps selects the number of digits pretty repr uses.
func (c *Context) SetPrettyDps(v string) { c.prettyReprDps = v == "repr" }

// TrapComplex reports whether a real function that would return a complex
// result fails instead.
func (c *Context) TrapComplex() bool { return c.trapComplex }

// SetTrapComplex sets the trap_complex flag.
func (c *Context) SetTrapComplex(v bool) { c.trapComplex = v }

// String describes the context's settings.
func (c *Context) String() string {
	lines := []string{
		"Mpmath settings:",
		ljust("  mp.prec = "+strconv.Itoa(c.prec), 30) + "[default: 53]",
		ljust("  mp.dps = "+strconv.Itoa(c.dps), 30) + "[default: 15]",
		ljust("  mp.rounding = '"+c.rounding+"'", 30) + "[default: 'n']",
		ljust("  mp.trap_complex = "+pyBool(c.trapComplex), 30) + "[default: False]",
	}
	return strings.Join(lines, "\n")
}

func ljust(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}

func pyBool(v bool) string {
	if v {
		return "True"
	}
	return "False"
}

// strDigits is the number of digits str() prints.
func (c *Context) strDigits() int { return c.dps }

// reprDigits is the number of digits repr() prints.
func (c *Context) reprDigits() int { return libmp.ReprDps(c.prec) }

// mpfrRoundingMap maps the accepted rounding names to mpmath's.
var mpfrRoundingMap = map[string]string{
	"N": libmp.RoundNearest,
	"D": libmp.RoundFloor,
	"U": libmp.RoundCeiling,
	"Y": libmp.RoundUp,
	"Z": libmp.RoundDown,
	"n": libmp.RoundNearest,
	"f": libmp.RoundFloor,
	"c": libmp.RoundCeiling,
	"u": libmp.RoundUp,
	"d": libmp.RoundDown,
}

// parsePrec implements the original's _parse_prec: the precision and
// rounding mode selected by the keyword arguments.
func (c *Context) parsePrec(o PrecOptions) (int, string) {
	if o.empty() {
		return c.prec, c.rounding
	}
	if o.Exact != nil && *o.Exact {
		return 0, libmp.RoundFloor
	}
	prec, rounding := c.prec, c.rounding
	if o.Rounding != nil {
		m, ok := mpfrRoundingMap[*o.Rounding]
		if !ok {
			pyerr.Key(*o.Rounding)
		}
		rounding = m
	}
	switch {
	case o.PrecInf:
		return 0, libmp.RoundFloor
	case o.Prec != nil:
		prec = *o.Prec
	case o.DpsInf:
		return 0, libmp.RoundFloor
	case o.Dps != nil:
		prec = libmp.DpsToPrec(*o.Dps)
	}
	return prec, rounding
}
