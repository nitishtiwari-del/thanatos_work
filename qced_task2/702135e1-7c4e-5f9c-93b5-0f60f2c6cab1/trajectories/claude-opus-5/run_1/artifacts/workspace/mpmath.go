// Package mpmath provides arbitrary-precision real and complex
// floating-point arithmetic, elementary and special functions.
//
// A Context is mpmath's mp: it carries the working precision, the rounding
// mode and the printing settings. Values of type Mpf and Mpc belong to the
// context that made them and print by its current settings.
//
// Every failure is reported as an error of type *Error, whose Class is the
// name of the exception the Python original raises and whose Msg is its
// message.
package mpmath

import (
	"math/big"

	"github.com/mpmath/mpmath/internal/pyerr"
)

// Error is a failure, carrying the class name and message of the exception
// the original raises.
type Error struct {
	Class string
	Msg   string
}

func (e *Error) Error() string {
	return e.Class + ": " + e.Msg
}

// catch turns a raised Python exception into a returned error. It is used
// with defer at every entry point of the API.
func catch(err *error) {
	r := recover()
	if r == nil {
		return
	}
	e, ok := r.(*pyerr.Error)
	if !ok {
		panic(r)
	}
	*err = &Error{Class: e.Class, Msg: e.Msg}
}

// RawMpf is the (sign, mantissa, exponent, bit count) tuple of an mpf.
type RawMpf struct {
	Sign int
	Man  *big.Int
	Exp  int
	BC   int
}

// ManExp is a (mantissa, exponent) pair.
type ManExp struct {
	Man *big.Int
	Exp int
}

// MpfOptions holds the keyword arguments of mpf(). A nil field is a keyword
// that is not passed.
type MpfOptions struct {
	Prec, Dps *int
	Rounding  *string
	Base      *int
}

// NstrOptions holds the keyword arguments of nstr(). A nil field is a
// keyword that is not passed.
type NstrOptions struct {
	StripZeros       *bool
	MinFixed         *float64
	MaxFixed         *float64
	ShowZeroExponent *bool
	Base             *int
	BinaryExp        *bool
	Rounding         *string
}

// PrecOptions holds the precision and rounding keyword arguments. A nil
// field is a keyword that is not passed; PrecInf and DpsInf pass mp.inf.
type PrecOptions struct {
	Prec, Dps       *int
	PrecInf, DpsInf bool
	Rounding        *string
	Exact           *bool
}

// empty reports whether no keyword argument at all is passed.
func (o PrecOptions) empty() bool {
	return o.Prec == nil && o.Dps == nil && !o.PrecInf && !o.DpsInf &&
		o.Rounding == nil && o.Exact == nil
}
