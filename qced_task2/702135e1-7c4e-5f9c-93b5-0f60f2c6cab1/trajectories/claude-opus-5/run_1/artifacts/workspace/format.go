package mpmath

import (
	"github.com/mpmath/mpmath/internal/libmp"
)

// Nstr converts a number to a decimal string with n significant digits.
func (c *Context) Nstr(x Number, n int, o NstrOptions) (s string, err error) {
	defer catch(&err)
	opts := libmp.DefaultStrOptions()
	if o.StripZeros != nil {
		opts.StripZeros = *o.StripZeros
	}
	opts.MinFixed = o.MinFixed
	opts.MaxFixed = o.MaxFixed
	if o.ShowZeroExponent != nil {
		opts.ShowZeroExponent = *o.ShowZeroExponent
	}
	if o.Base != nil {
		opts.Base = *o.Base
	}
	if o.BinaryExp != nil {
		opts.BinaryExp = *o.BinaryExp
	}
	if o.Rounding != nil {
		opts.Rnd = *o.Rounding
	}
	switch v := x.(type) {
	case Mpf:
		return libmp.ToStr(v.v, n, opts), nil
	case Mpc:
		return "(" + libmp.McToStr(v.v, n, opts) + ")", nil
	}
	return "", nil
}

// Format formats a number according to a format specification.
func (c *Context) Format(x Number, spec string) (s string, err error) {
	defer catch(&err)
	switch v := x.(type) {
	case Mpf:
		return libmp.FormatMpf(v.v, spec, c.prec, c.rounding, c.prettyReprDps), nil
	case Mpc:
		return libmp.FormatMpc(v.v, spec, c.prec, c.rounding, c.prettyReprDps), nil
	}
	return "", nil
}
