package mpmath

import (
	"math/big"

	"github.com/mpmath/mpmath/internal/libmp"
	"github.com/mpmath/mpmath/internal/pyerr"
)

type mpfFunc func(libmp.Mpf, int, string) libmp.Mpf
type mpcFunc func(libmp.Mpc, int, string) libmp.Mpc

// wrapLib is the original's _wrap_libmp_function: it applies the real
// function, continuing with the complex one when the real result would be
// complex.
func (c *Context) wrapLib(x any, mpfF mpfFunc, mpcF mpcFunc) Number {
	n := c.convertIfNeeded(x)
	prec, rounding := c.prec, c.rounding
	switch v := n.(type) {
	case Mpf:
		var res libmp.Mpf
		e := pyerr.Catch(func() {
			res = mpfF(v.v, prec, rounding)
		})
		if e == nil {
			return c.makeMpf(res)
		}
		if e.Class != "ComplexResult" || c.trapComplex {
			pyerr.Reraise(e)
		}
		if mpcF == nil {
			pyerr.Type("'NoneType' object is not callable")
		}
		return c.makeMpc(mpcF(libmp.Mpc{Re: v.v, Im: libmp.FZero}, prec, rounding))
	case Mpc:
		if mpcF == nil {
			pyerr.Type("'NoneType' object is not callable")
		}
		return c.makeMpc(mpcF(v.v, prec, rounding))
	}
	return nil
}

// convertIfNeeded converts a value unless it already is a number.
func (c *Context) convertIfNeeded(x any) Number {
	if n, ok := x.(Number); ok {
		return n
	}
	return c.convert(x, true)
}

// Sqrt computes the square root.
func (c *Context) Sqrt(x any) (r Number, err error) {
	defer catch(&err)
	return c.sqrt(x), nil
}

func (c *Context) sqrt(x any) Number {
	return c.wrapLib(x, libmp.MpfSqrt, libmp.McSqrt)
}

// Cbrt computes the cube root.
func (c *Context) Cbrt(x any) (r Number, err error) {
	defer catch(&err)
	return c.wrapLib(x, libmp.MpfCbrt, libmp.McCbrt), nil
}

// Ln computes the natural logarithm.
func (c *Context) Ln(x any) (r Number, err error) {
	defer catch(&err)
	return c.ln(x), nil
}

func (c *Context) ln(x any) Number {
	return c.wrapLib(x, libmp.MpfLn, libmp.McLn)
}

// Exp computes the exponential function.
func (c *Context) Exp(x any) (r Number, err error) {
	defer catch(&err)
	return c.exp(x), nil
}

func (c *Context) exp(x any) Number {
	return c.wrapLib(x, libmp.MpfExp, libmp.McExp)
}

// Expj computes exp(j*x).
func (c *Context) Expj(x any) (r Number, err error) {
	defer catch(&err)
	return c.wrapLib(x, libmp.MpfExpj, libmp.McExpj), nil
}

// Expjpi computes exp(j*pi*x).
func (c *Context) Expjpi(x any) (r Number, err error) {
	defer catch(&err)
	return c.expjpi(x), nil
}

func (c *Context) expjpi(x any) Number {
	return c.wrapLib(x, libmp.MpfExpjpi, libmp.McExpjpi)
}

// Sin computes the sine.
func (c *Context) Sin(x any) (r Number, err error) {
	defer catch(&err)
	return c.sin(x), nil
}

func (c *Context) sin(x any) Number { return c.wrapLib(x, libmp.MpfSin, libmp.McSin) }

// Cos computes the cosine.
func (c *Context) Cos(x any) (r Number, err error) {
	defer catch(&err)
	return c.cos(x), nil
}

func (c *Context) cos(x any) Number { return c.wrapLib(x, libmp.MpfCos, libmp.McCos) }

// Tan computes the tangent.
func (c *Context) Tan(x any) (r Number, err error) {
	defer catch(&err)
	return c.tan(x), nil
}

func (c *Context) tan(x any) Number { return c.wrapLib(x, libmp.MpfTan, libmp.McTan) }

// Sinh computes the hyperbolic sine.
func (c *Context) Sinh(x any) (r Number, err error) {
	defer catch(&err)
	return c.sinh(x), nil
}

func (c *Context) sinh(x any) Number { return c.wrapLib(x, libmp.MpfSinh, libmp.McSinh) }

// Cosh computes the hyperbolic cosine.
func (c *Context) Cosh(x any) (r Number, err error) {
	defer catch(&err)
	return c.cosh(x), nil
}

func (c *Context) cosh(x any) Number { return c.wrapLib(x, libmp.MpfCosh, libmp.McCosh) }

// Tanh computes the hyperbolic tangent.
func (c *Context) Tanh(x any) (r Number, err error) {
	defer catch(&err)
	return c.tanh(x), nil
}

func (c *Context) tanh(x any) Number { return c.wrapLib(x, libmp.MpfTanh, libmp.McTanh) }

// Asin computes the inverse sine.
func (c *Context) Asin(x any) (r Number, err error) {
	defer catch(&err)
	return c.asin(x), nil
}

func (c *Context) asin(x any) Number { return c.wrapLib(x, libmp.MpfAsin, libmp.McAsin) }

// Acos computes the inverse cosine.
func (c *Context) Acos(x any) (r Number, err error) {
	defer catch(&err)
	return c.acos(x), nil
}

func (c *Context) acos(x any) Number { return c.wrapLib(x, libmp.MpfAcos, libmp.McAcos) }

// Atan computes the inverse tangent.
func (c *Context) Atan(x any) (r Number, err error) {
	defer catch(&err)
	return c.atan(x), nil
}

func (c *Context) atan(x any) Number { return c.wrapLib(x, libmp.MpfAtan, libmp.McAtan) }

// Asinh computes the inverse hyperbolic sine.
func (c *Context) Asinh(x any) (r Number, err error) {
	defer catch(&err)
	return c.asinh(x), nil
}

func (c *Context) asinh(x any) Number { return c.wrapLib(x, libmp.MpfAsinh, libmp.McAsinh) }

// Acosh computes the inverse hyperbolic cosine.
func (c *Context) Acosh(x any) (r Number, err error) {
	defer catch(&err)
	return c.acosh(x), nil
}

func (c *Context) acosh(x any) Number { return c.wrapLib(x, libmp.MpfAcosh, libmp.McAcosh) }

// Atanh computes the inverse hyperbolic tangent.
func (c *Context) Atanh(x any) (r Number, err error) {
	defer catch(&err)
	return c.atanh(x), nil
}

func (c *Context) atanh(x any) Number { return c.wrapLib(x, libmp.MpfAtanh, libmp.McAtanh) }

// Sinpi computes sin(pi*x).
func (c *Context) Sinpi(x any) (r Number, err error) {
	defer catch(&err)
	return c.sinpi(x), nil
}

func (c *Context) sinpi(x any) Number { return c.wrapLib(x, libmp.MpfSinPi, libmp.McSinPi) }

// Cospi computes cos(pi*x).
func (c *Context) Cospi(x any) (r Number, err error) {
	defer catch(&err)
	return c.cospi(x), nil
}

func (c *Context) cospi(x any) Number { return c.wrapLib(x, libmp.MpfCosPi, libmp.McCosPi) }

// Floor computes the floor.
func (c *Context) Floor(x any) (r Number, err error) {
	defer catch(&err)
	return c.floor(x), nil
}

func (c *Context) floor(x any) Number { return c.wrapLib(x, libmp.MpfFloor, libmp.McFloor) }

// Ceil computes the ceiling.
func (c *Context) Ceil(x any) (r Number, err error) {
	defer catch(&err)
	return c.ceil(x), nil
}

func (c *Context) ceil(x any) Number { return c.wrapLib(x, libmp.MpfCeil, libmp.McCeil) }

// Nint computes the nearest integer.
func (c *Context) Nint(x any) (r Number, err error) {
	defer catch(&err)
	return c.nint(x), nil
}

func (c *Context) nint(x any) Number { return c.wrapLib(x, libmp.MpfNint, libmp.McNint) }

// Frac computes the fractional part.
func (c *Context) Frac(x any) (r Number, err error) {
	defer catch(&err)
	return c.wrapLib(x, libmp.MpfFrac, libmp.McFrac), nil
}

// Fib computes the Fibonacci function.
func (c *Context) Fib(x any) (r Number, err error) {
	defer catch(&err)
	return c.wrapLib(x, libmp.MpfFibonacci, libmp.McFibonacci), nil
}

// Gamma computes the gamma function.
func (c *Context) Gamma(x any) (r Number, err error) {
	defer catch(&err)
	return c.gamma(x), nil
}

func (c *Context) gamma(x any) Number {
	return c.wrapLib(x, gammaType(0), mcGammaType(0))
}

// Rgamma computes the reciprocal of the gamma function.
func (c *Context) Rgamma(x any) (r Number, err error) {
	defer catch(&err)
	return c.wrapLib(x, gammaType(2), mcGammaType(2)), nil
}

// Loggamma computes the logarithm of the gamma function.
func (c *Context) Loggamma(x any) (r Number, err error) {
	defer catch(&err)
	return c.loggamma(x), nil
}

func (c *Context) loggamma(x any) Number {
	return c.wrapLib(x, libmp.MpfLoggamma, libmp.McLoggamma)
}

// Factorial computes the factorial.
func (c *Context) Factorial(x any) (r Number, err error) {
	defer catch(&err)
	return c.factorial(x), nil
}

func (c *Context) factorial(x any) Number {
	return c.wrapLib(x, gammaType(1), mcGammaType(1))
}

// gammaType adapts the gamma kernel of the given variant to the shape the
// wrapper expects.
func gammaType(typ int) mpfFunc {
	return func(x libmp.Mpf, prec int, rnd string) libmp.Mpf {
		return libmp.MpfGamma(x, prec, rnd, typ)
	}
}

// mcGammaType is gammaType for complex values.
func mcGammaType(typ int) mpcFunc {
	return func(z libmp.Mpc, prec int, rnd string) libmp.Mpc {
		return libmp.McGamma(z, prec, rnd, typ)
	}
}

// Digamma computes the digamma function.
func (c *Context) Digamma(x any) (r Number, err error) {
	defer catch(&err)
	return c.wrapLib(x, libmp.MpfPsi0, libmp.McPsi0), nil
}

// Harmonic computes the harmonic number.
func (c *Context) Harmonic(x any) (r Number, err error) {
	defer catch(&err)
	return c.wrapLib(x, libmp.MpfHarmonic, libmp.McHarmonic), nil
}

// Ei computes the exponential integral.
func (c *Context) Ei(x any) (r Number, err error) {
	defer catch(&err)
	return c.ei(x), nil
}

func (c *Context) ei(x any) Number {
	return c.wrapLib(x, eiFunc, mcEiFunc)
}

// eiFunc is the exponential integral in the shape the wrapper expects.
func eiFunc(x libmp.Mpf, prec int, rnd string) libmp.Mpf {
	return libmp.MpfEi(x, prec, rnd, false)
}

// mcEiFunc is eiFunc for complex values.
func mcEiFunc(z libmp.Mpc, prec int, rnd string) libmp.Mpc {
	return libmp.McEi(z, prec, rnd, false)
}

// E1 computes the exponential integral E_1.
func (c *Context) E1(x any) (r Number, err error) {
	defer catch(&err)
	return c.wrapLib(x, libmp.MpfE1, libmp.McE1), nil
}

// Ellipk computes the complete elliptic integral of the first kind.
func (c *Context) Ellipk(x any) (r Number, err error) {
	defer catch(&err)
	return c.wrapLib(x, libmp.MpfEllipk, libmp.McEllipk), nil
}

// Agm1 computes agm(1, x).
func (c *Context) Agm1(x any) (r Number, err error) {
	defer catch(&err)
	return c.agm1(x), nil
}

func (c *Context) agm1(x any) Number {
	return c.wrapLib(x, libmp.MpfAgm1, libmp.McAgm1)
}

// Erf computes the error function.
func (c *Context) Erf(x any) (r Number, err error) {
	defer catch(&err)
	return c.erfLike(x, libmp.MpfErf), nil
}

// Erfc computes the complementary error function.
func (c *Context) Erfc(x any) (r Number, err error) {
	defer catch(&err)
	return c.erfLike(x, libmp.MpfErfc), nil
}

// erfLike is the shared body of erf and erfc, which have no complex
// implementation in the kernel but accept a complex value with a zero
// imaginary part.
func (c *Context) erfLike(x any, f mpfFunc) Number {
	z := c.convertIfNeeded(x)
	switch v := z.(type) {
	case Mpf:
		return c.wrapLib(v, f, nil)
	case Mpc:
		if v.v.Im.Eq(libmp.FZero) {
			return c.mpc(c.wrapLib(v.Real(), f, nil), 0)
		}
	}
	pyerr.NotImplemented("")
	return nil
}

// Zeta computes the Riemann zeta function.
func (c *Context) Zeta(s any) (r Number, err error) {
	defer catch(&err)
	return c.zeta(s), nil
}

func (c *Context) zeta(s any) Number {
	return c.wrapLib(s, zetaFunc, mcZetaFunc)
}

// zetaFunc is the zeta function in the shape the wrapper expects.
func zetaFunc(x libmp.Mpf, prec int, rnd string) libmp.Mpf {
	return libmp.MpfZeta(x, prec, rnd, 0)
}

// mcZetaFunc is zetaFunc for complex values.
func mcZetaFunc(z libmp.Mpc, prec int, rnd string) libmp.Mpc {
	return libmp.McZeta(z, prec, rnd, 0, false)
}

// Altzeta computes the Dirichlet eta function.
func (c *Context) Altzeta(s any) (r Number, err error) {
	defer catch(&err)
	return c.wrapLib(s, libmp.MpfAltzeta, libmp.McAltzeta), nil
}

// Ci computes the cosine integral.
func (c *Context) Ci(z any) (r Number, err error) {
	defer catch(&err)
	return c.wrapLib(z, libmp.MpfCi, libmp.McCi), nil
}

// Si computes the sine integral.
func (c *Context) Si(z any) (r Number, err error) {
	defer catch(&err)
	return c.wrapLib(z, libmp.MpfSi, libmp.McSi), nil
}

// Besselj computes the Bessel function of the first kind of integer order.
func (c *Context) Besselj(n int, z any) (r Number, err error) {
	defer catch(&err)
	return c.besselj(n, z), nil
}

func (c *Context) besselj(n int, z any) Number {
	if n < 0 {
		v := c.besselj(-n, z)
		if n&1 != 0 {
			return c.neg(v)
		}
		return c.pos(v)
	}
	zc := c.convertIfNeeded(z)
	m := c.mag(zc)
	if m.finite() && iabsInt(m.n) < 10 && n < 20 {
		return c.besseljFast(n, zc)
	}
	if !truthy(zc) {
		// J_n(0) is one for n = 0 and zero otherwise.
		var v Number
		if n == 0 {
			v = c.add(c.add(c.one(), n), zc)
		} else {
			v = c.mul(n, zc)
		}
		return c.pos(v)
	}
	pyerr.NotImplemented("")
	return nil
}

// besseljFast is the kernel's power series for an integer order.
func (c *Context) besseljFast(n int, z Number) Number {
	switch v := z.(type) {
	case Mpf:
		return c.makeMpf(libmp.MpfBesseljn(n, v.v, c.prec, c.rounding))
	case Mpc:
		return c.makeMpc(libmp.McBesseljn(n, v.v, c.prec, c.rounding))
	}
	return nil
}

// Psi computes the polygamma function of order m.
func (c *Context) Psi(m int, z any) (r Number, err error) {
	defer catch(&err)
	n := c.convertIfNeeded(z)
	switch v := n.(type) {
	case Mpf:
		return c.makeMpf(libmp.MpfPsi(m, v.v, c.prec, c.rounding)), nil
	case Mpc:
		return c.makeMpc(libmp.McPsi(m, v.v, c.prec, c.rounding)), nil
	}
	return nil, nil
}

// Bernoulli computes the n-th Bernoulli number.
func (c *Context) Bernoulli(n int, plus bool) (r Mpf, err error) {
	defer catch(&err)
	return c.makeMpf(libmp.MpfBernoulli(n, c.prec, c.rounding, plus)), nil
}

// Bernfrac returns the n-th Bernoulli number as an exact fraction.
func (c *Context) Bernfrac(n int, plus bool) (p *big.Int, q *big.Int, err error) {
	defer catch(&err)
	a, b := libmp.Bernfrac(n, plus)
	return a, b, nil
}

// Hypot computes the Euclidean norm of the vector (x, y).
func (c *Context) Hypot(x, y any) (r Mpf, err error) {
	defer catch(&err)
	a := c.toMpf(c.convertIfNeeded(x))
	b := c.toMpf(c.convertIfNeeded(y))
	return c.makeMpf(libmp.MpfHypot(a.v, b.v, c.prec, c.rounding)), nil
}

// Atan2 computes the two-argument inverse tangent.
func (c *Context) Atan2(y, x any) (r Mpf, err error) {
	defer catch(&err)
	return c.atan2(y, x), nil
}

func (c *Context) atan2(y, x any) Mpf {
	b := c.toMpf(c.convertIfNeeded(x))
	a := c.toMpf(c.convertIfNeeded(y))
	return c.makeMpf(libmp.MpfAtan2(a.v, b.v, c.prec, c.rounding))
}

// toMpf asserts that a number is real, as the original does by accessing
// the _mpf_ attribute.
func (c *Context) toMpf(n Number) Mpf {
	v, ok := n.(Mpf)
	if !ok {
		pyerr.Attribute("'mpc' object has no attribute '_mpf_'")
	}
	return v
}

// CosSin computes the cosine and sine together.
func (c *Context) CosSin(x any, o PrecOptions) (rc Number, rs Number, err error) {
	defer catch(&err)
	n := c.convertIfNeeded(x)
	prec, rounding := c.parsePrec(o)
	switch v := n.(type) {
	case Mpf:
		a, b := libmp.MpfCosSin(v.v, prec, rounding, 0, false)
		return c.makeMpf(a), c.makeMpf(b), nil
	case Mpc:
		a, b := libmp.McCosSin(v.v, prec, rounding)
		return c.makeMpc(a), c.makeMpc(b), nil
	}
	return nil, nil, nil
}

// CospiSinpi computes cos(pi*x) and sin(pi*x) together.
func (c *Context) CospiSinpi(x any, o PrecOptions) (rc Number, rs Number, err error) {
	defer catch(&err)
	n := c.convertIfNeeded(x)
	prec, rounding := c.parsePrec(o)
	switch v := n.(type) {
	case Mpf:
		a, b := libmp.MpfCosSinPi(v.v, prec, rounding)
		return c.makeMpf(a), c.makeMpf(b), nil
	case Mpc:
		a, b := libmp.McCosSinPi(v.v, prec, rounding)
		return c.makeMpc(a), c.makeMpc(b), nil
	}
	return nil, nil, nil
}

// Ldexp computes x * 2**n exactly.
func (c *Context) Ldexp(x any, n int) (r Mpf, err error) {
	defer catch(&err)
	v := c.toMpf(c.convertIfNeeded(x))
	return c.makeMpf(libmp.MpfShift(v.v, n)), nil
}

func (c *Context) ldexp(x Number, n int) Mpf {
	return c.makeMpf(libmp.MpfShift(c.toMpf(x).v, n))
}

// Frexp splits x into y * 2**n with abs(y) in [0.5, 1).
func (c *Context) Frexp(x any) (y Mpf, n int, err error) {
	defer catch(&err)
	v := c.toMpf(c.convertIfNeeded(x))
	a, b := libmp.MpfFrexp(v.v)
	return c.makeMpf(a), b, nil
}

// Fneg negates x with the given precision and rounding.
func (c *Context) Fneg(x any, o PrecOptions) (r Number, err error) {
	defer catch(&err)
	prec, rounding := c.parsePrec(o)
	n := c.convert(x, true)
	switch v := n.(type) {
	case Mpf:
		return c.makeMpf(libmp.MpfNeg(v.v, prec, rounding)), nil
	case Mpc:
		return c.makeMpc(libmp.McNeg(v.v, prec, rounding)), nil
	}
	pyerr.Value("Arguments need to be mpf or mpc compatible numbers")
	return nil, nil
}

// exactOverflowMsg is the message of the error the original raises when an
// exact result does not fit in memory.
const exactOverflowMsg = "the exact result does not fit in memory"

// Fadd adds x and y with the given precision and rounding.
func (c *Context) Fadd(x, y any, o PrecOptions) (r Number, err error) {
	defer catch(&err)
	return c.fadd(x, y, o), nil
}

func (c *Context) fadd(x, y any, o PrecOptions) Number {
	return c.fbinary(x, y, o, "+")
}

// Fsub subtracts y from x with the given precision and rounding.
func (c *Context) Fsub(x, y any, o PrecOptions) (r Number, err error) {
	defer catch(&err)
	return c.fsub(x, y, o), nil
}

func (c *Context) fsub(x, y any, o PrecOptions) Number {
	return c.fbinary(x, y, o, "-")
}

// Fmul multiplies x and y with the given precision and rounding.
func (c *Context) Fmul(x, y any, o PrecOptions) (r Number, err error) {
	defer catch(&err)
	return c.fmul(x, y, o), nil
}

func (c *Context) fmul(x, y any, o PrecOptions) Number {
	return c.fbinary(x, y, o, "*")
}

// fbinary is the shared body of fadd, fsub and fmul.
func (c *Context) fbinary(x, y any, o PrecOptions, op string) Number {
	prec, rounding := c.parsePrec(o)
	a := c.convert(x, true)
	b := c.convert(y, true)
	var res Number
	e := pyerr.Catch(func() {
		res = c.fbinaryRaw(a, b, prec, rounding, op)
	})
	if e != nil {
		if e.IsValueError() || e.Class == "OverflowError" {
			pyerr.Overflow(exactOverflowMsg)
		}
		pyerr.Reraise(e)
	}
	if res == nil {
		pyerr.Value("Arguments need to be mpf or mpc compatible numbers")
	}
	return res
}

// fbinaryRaw applies the operation to a pair of converted numbers.
func (c *Context) fbinaryRaw(a, b Number, prec int, rounding string, op string) Number {
	switch x := a.(type) {
	case Mpf:
		switch y := b.(type) {
		case Mpf:
			switch op {
			case "+":
				return c.makeMpf(libmp.MpfAdd(x.v, y.v, prec, rounding))
			case "-":
				return c.makeMpf(libmp.MpfSub(x.v, y.v, prec, rounding))
			default:
				return c.makeMpf(libmp.MpfMul(x.v, y.v, prec, rounding))
			}
		case Mpc:
			switch op {
			case "+":
				return c.makeMpc(libmp.McAddMpf(y.v, x.v, prec, rounding))
			case "-":
				return c.makeMpc(libmp.McMpfSub(x.v, y.v, prec, rounding))
			default:
				return c.makeMpc(libmp.McMulMpf(y.v, x.v, prec, rounding))
			}
		}
	case Mpc:
		switch y := b.(type) {
		case Mpf:
			switch op {
			case "+":
				return c.makeMpc(libmp.McAddMpf(x.v, y.v, prec, rounding))
			case "-":
				return c.makeMpc(libmp.McSubMpf(x.v, y.v, prec, rounding))
			default:
				return c.makeMpc(libmp.McMulMpf(x.v, y.v, prec, rounding))
			}
		case Mpc:
			switch op {
			case "+":
				return c.makeMpc(libmp.McAdd(x.v, y.v, prec, rounding))
			case "-":
				return c.makeMpc(libmp.McSub(x.v, y.v, prec, rounding))
			default:
				return c.makeMpc(libmp.McMul(x.v, y.v, prec, rounding))
			}
		}
	}
	return nil
}

// Fdiv divides x by y with the given precision and rounding.
func (c *Context) Fdiv(x, y any, o PrecOptions) (r Number, err error) {
	defer catch(&err)
	return c.fdiv(x, y, o), nil
}

func (c *Context) fdiv(x, y any, o PrecOptions) Number {
	prec, rounding := c.parsePrec(o)
	if prec == 0 {
		pyerr.Value("division is not an exact operation")
	}
	a := c.convert(x, true)
	b := c.convert(y, true)
	switch xv := a.(type) {
	case Mpf:
		switch yv := b.(type) {
		case Mpf:
			return c.makeMpf(libmp.MpfDiv(xv.v, yv.v, prec, rounding))
		case Mpc:
			return c.makeMpc(libmp.McMpfDiv(xv.v, yv.v, prec, rounding))
		}
	case Mpc:
		switch yv := b.(type) {
		case Mpf:
			return c.makeMpc(libmp.McDivMpf(xv.v, yv.v, prec, rounding))
		case Mpc:
			return c.makeMpc(libmp.McDiv(xv.v, yv.v, prec, rounding))
		}
	}
	pyerr.Value("Arguments need to be mpf or mpc compatible numbers")
	return nil
}

// Fsum adds the terms of a list.
func (c *Context) Fsum(terms []any, absolute, squared bool) (r Number, err error) {
	defer catch(&err)
	prec, rnd := c.prec, c.rounding
	var real, imag []libmp.Mpf
	for _, term := range terms {
		var reval, imval libmp.Mpf
		reval, imval = libmp.FZero, libmp.FZero
		n := c.convertIfNeeded(term)
		switch v := n.(type) {
		case Mpf:
			reval = v.v
		case Mpc:
			reval, imval = v.v.Re, v.v.Im
		}
		if !imval.IsZero() {
			if squared {
				if absolute {
					real = append(real, libmp.MpfMul(reval, reval, 0, libmp.RoundFast))
					real = append(real, libmp.MpfMul(imval, imval, 0, libmp.RoundFast))
				} else {
					z := libmp.McPowInt(libmp.Mpc{Re: reval, Im: imval}, big.NewInt(2), prec+10, libmp.RoundFast)
					real = append(real, z.Re)
					imag = append(imag, z.Im)
				}
			} else if absolute {
				real = append(real, libmp.McAbs(libmp.Mpc{Re: reval, Im: imval}, prec, libmp.RoundFast))
			} else {
				real = append(real, reval)
				imag = append(imag, imval)
			}
		} else {
			if squared {
				reval = libmp.MpfMul(reval, reval, 0, libmp.RoundFast)
			} else if absolute {
				reval = libmp.MpfAbs(reval, 0, libmp.RoundFast)
			}
			real = append(real, reval)
		}
	}
	s := libmp.MpfSum(real, prec, rnd, absolute)
	if len(imag) > 0 {
		return c.makeMpc(libmp.Mpc{Re: s, Im: libmp.MpfSum(imag, prec, rnd, false)}), nil
	}
	return c.makeMpf(s), nil
}

// Fdot computes the dot product of two lists, or of a list of pairs.
func (c *Context) Fdot(a, b []any, conjugate bool) (r Number, err error) {
	defer catch(&err)
	prec, rnd := c.prec, c.rounding
	var pairs [][2]any
	if b != nil {
		n := len(a)
		if len(b) < n {
			n = len(b)
		}
		for i := 0; i < n; i++ {
			pairs = append(pairs, [2]any{a[i], b[i]})
		}
	} else {
		for _, e := range a {
			p, ok := e.([]any)
			if !ok || len(p) != 2 {
				pyerr.Type("cannot unpack non-iterable " + typeName(e) + " object")
			}
			pairs = append(pairs, [2]any{p[0], p[1]})
		}
	}
	var real, imag []libmp.Mpf
	for _, p := range pairs {
		av := c.convertIfNeeded(p[0])
		bv := c.convertIfNeeded(p[1])
		af, aReal := av.(Mpf)
		bf, bReal := bv.(Mpf)
		if aReal && bReal {
			real = append(real, libmp.MpfMul(af.v, bf.v, 0, libmp.RoundFast))
			continue
		}
		if aReal {
			bc := bv.(Mpc)
			bre, bim := bc.v.Re, bc.v.Im
			if conjugate {
				bim = libmp.MpfNeg(bim, 0, libmp.RoundFast)
			}
			real = append(real, libmp.MpfMul(af.v, bre, 0, libmp.RoundFast))
			imag = append(imag, libmp.MpfMul(af.v, bim, 0, libmp.RoundFast))
		} else if bReal {
			ac := av.(Mpc)
			real = append(real, libmp.MpfMul(ac.v.Re, bf.v, 0, libmp.RoundFast))
			imag = append(imag, libmp.MpfMul(ac.v.Im, bf.v, 0, libmp.RoundFast))
		} else {
			ac := av.(Mpc)
			bc := bv.(Mpc)
			bre, bim := bc.v.Re, bc.v.Im
			if conjugate {
				bim = libmp.MpfNeg(bim, 0, libmp.RoundFast)
			}
			real = append(real, libmp.MpfMul(ac.v.Re, bre, 0, libmp.RoundFast))
			real = append(real, libmp.MpfNeg(libmp.MpfMul(ac.v.Im, bim, 0, libmp.RoundFast), 0, libmp.RoundFast))
			imag = append(imag, libmp.MpfMul(ac.v.Re, bim, 0, libmp.RoundFast))
			imag = append(imag, libmp.MpfMul(ac.v.Im, bre, 0, libmp.RoundFast))
		}
	}
	s := libmp.MpfSum(real, prec, rnd, false)
	if len(imag) > 0 {
		return c.makeMpc(libmp.Mpc{Re: s, Im: libmp.MpfSum(imag, prec, rnd, false)}), nil
	}
	return c.makeMpf(s), nil
}

// Fprod multiplies the factors of a list.
func (c *Context) Fprod(factors []any) (r Number, err error) {
	defer catch(&err)
	var v Number = c.one()
	for _, p := range factors {
		v = c.mul(v, p)
	}
	return c.pos(v), nil
}

// Power evaluates the principal value of exp(y*log(x)).
func (c *Context) Power(x, y any) (r Number, err error) {
	defer catch(&err)
	return c.power(x, y), nil
}

func (c *Context) power(x, y any) Number {
	return c.pow(c.convert(x, true), c.convert(y, true))
}

// one returns the exact value one.
func (c *Context) one() Mpf { return c.makeMpf(libmp.FOne) }

// zero returns the exact value zero.
func (c *Context) zero() Mpf { return c.makeMpf(libmp.FZero) }

// inf returns positive infinity.
func (c *Context) inf() Mpf { return c.makeMpf(libmp.FInf) }

// ninf returns negative infinity.
func (c *Context) ninf() Mpf { return c.makeMpf(libmp.FNinf) }

// nan returns NaN.
func (c *Context) nan() Mpf { return c.makeMpf(libmp.FNan) }

// j returns the imaginary unit.
func (c *Context) j() Mpc { return c.makeMpc(libmp.Mpc{Re: libmp.FZero, Im: libmp.FOne}) }

// iabsInt is the absolute value of an int.
func iabsInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
