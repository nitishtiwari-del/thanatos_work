package mpmath

import (
	"math/big"

	"github.com/mpmath/mpmath/internal/libmp"
	"github.com/mpmath/mpmath/internal/pyerr"
)

// wrapped is the original's _wrap_specfun for a function that works at ten
// extra bits and rounds its result to the working precision.
func (c *Context) wrapped(f func() Number) Number {
	prec := c.prec
	var r Number
	func() {
		defer c.setPrecRaw(prec)
		c.setPrecRaw(prec + 10)
		r = f()
	}()
	return c.pos(r)
}

// atPrec runs f with the precision raised by n bits and restores it after.
func (c *Context) atPrec(n int, f func() Number) Number {
	prec := c.prec
	var r Number
	func() {
		defer c.setPrecRaw(prec)
		c.setPrecRaw(prec + n)
		r = f()
	}()
	return r
}

// Constants of the context.
func (c *Context) piConst() Mpf     { return c.makeMpf(libmp.MpfPi(c.prec, c.rounding)) }
func (c *Context) degreeConst() Mpf { return c.makeMpf(libmp.MpfDegree(c.prec, c.rounding)) }

// constantFuncs maps the names of the context's constants to their kernel
// functions.
var constantFuncs = map[string]func(int, string) libmp.Mpf{
	"pi":        libmp.MpfPi,
	"ln2":       libmp.MpfLn2,
	"ln10":      libmp.MpfLn10,
	"phi":       libmp.MpfPhi,
	"e":         libmp.MpfE,
	"euler":     libmp.MpfEuler,
	"catalan":   libmp.MpfCatalan,
	"khinchin":  libmp.MpfKhinchin,
	"glaisher":  libmp.MpfGlaisher,
	"apery":     libmp.MpfApery,
	"degree":    libmp.MpfDegree,
	"twinprime": libmp.MpfTwinprime,
	"mertens":   libmp.MpfMertens,
}

// nonCallableAttrs are the context's exact values, which are numbers rather
// than constants and so cannot be called.
var nonCallableAttrs = map[string]string{
	"one": "mpf", "zero": "mpf", "inf": "mpf", "ninf": "mpf", "nan": "mpf",
	"j": "mpc", "eps": "",
}

// Constant evaluates a named constant of the context.
func (c *Context) Constant(name string, o PrecOptions) (r Mpf, err error) {
	defer catch(&err)
	if o.Exact != nil {
		pyerr.Type("__call__() got an unexpected keyword argument 'exact'")
	}
	if o.PrecInf || o.DpsInf {
		pyerr.Overflow("cannot convert infinity to int")
	}
	prec, rounding := c.prec, c.rounding
	if o.Prec != nil && *o.Prec != 0 {
		prec = *o.Prec
	}
	if o.Rounding != nil && *o.Rounding != "" {
		rounding = *o.Rounding
	}
	if o.Dps != nil && *o.Dps != 0 {
		prec = libmp.DpsToPrec(*o.Dps)
	}
	if name == "eps" {
		return c.makeMpf(libmp.Mpf{Sign: 0, Man: big.NewInt(1), Exp: 1 - prec, BC: 1}), nil
	}
	if f, ok := constantFuncs[name]; ok {
		return c.makeMpf(f(prec, rounding)), nil
	}
	if t, ok := nonCallableAttrs[name]; ok {
		pyerr.Type("'" + t + "' object is not callable")
	}
	pyerr.Attribute("'MPContext' object has no attribute '" + name + "'")
	return Mpf{}, nil
}

// Cot computes the cotangent.
func (c *Context) Cot(z any) (r Number, err error) {
	defer catch(&err)
	zv := c.convert(z, true)
	return c.wrapped(func() Number { return c.div(c.one(), c.tan(zv)) }), nil
}

// Sec computes the secant.
func (c *Context) Sec(z any) (r Number, err error) {
	defer catch(&err)
	zv := c.convert(z, true)
	return c.wrapped(func() Number { return c.div(c.one(), c.cos(zv)) }), nil
}

// Csc computes the cosecant.
func (c *Context) Csc(z any) (r Number, err error) {
	defer catch(&err)
	zv := c.convert(z, true)
	return c.wrapped(func() Number { return c.div(c.one(), c.sin(zv)) }), nil
}

// Coth computes the hyperbolic cotangent.
func (c *Context) Coth(z any) (r Number, err error) {
	defer catch(&err)
	zv := c.convert(z, true)
	return c.wrapped(func() Number { return c.div(c.one(), c.tanh(zv)) }), nil
}

// Sech computes the hyperbolic secant.
func (c *Context) Sech(z any) (r Number, err error) {
	defer catch(&err)
	zv := c.convert(z, true)
	return c.wrapped(func() Number { return c.div(c.one(), c.cosh(zv)) }), nil
}

// Csch computes the hyperbolic cosecant.
func (c *Context) Csch(z any) (r Number, err error) {
	defer catch(&err)
	zv := c.convert(z, true)
	return c.wrapped(func() Number { return c.div(c.one(), c.sinh(zv)) }), nil
}

// Acot computes the inverse cotangent.
func (c *Context) Acot(z any) (r Number, err error) {
	defer catch(&err)
	zv := c.convert(z, true)
	return c.wrapped(func() Number {
		if !truthy(zv) {
			return c.mul(c.piConst(), 0.5)
		}
		return c.atan(c.recipOrZero(zv))
	}), nil
}

// Asec computes the inverse secant.
func (c *Context) Asec(z any) (r Number, err error) {
	defer catch(&err)
	zv := c.convert(z, true)
	return c.wrapped(func() Number { return c.acos(c.recipOrZero(zv)) }), nil
}

// Acsc computes the inverse cosecant.
func (c *Context) Acsc(z any) (r Number, err error) {
	defer catch(&err)
	zv := c.convert(z, true)
	return c.wrapped(func() Number { return c.asin(c.recipOrZero(zv)) }), nil
}

// Acoth computes the inverse hyperbolic cotangent.
func (c *Context) Acoth(z any) (r Number, err error) {
	defer catch(&err)
	zv := c.convert(z, true)
	return c.wrapped(func() Number {
		if !truthy(zv) {
			return c.mul(c.piConst(), complex(0, 0.5))
		}
		return c.atanh(c.recipOrZero(zv))
	}), nil
}

// Asech computes the inverse hyperbolic secant.
func (c *Context) Asech(z any) (r Number, err error) {
	defer catch(&err)
	zv := c.convert(z, true)
	return c.wrapped(func() Number { return c.acosh(c.div(c.one(), zv)) }), nil
}

// Acsch computes the inverse hyperbolic cosecant.
func (c *Context) Acsch(z any) (r Number, err error) {
	defer catch(&err)
	zv := c.convert(z, true)
	return c.wrapped(func() Number { return c.asinh(c.div(c.one(), zv)) }), nil
}

// recipOrZero is the original's "zero if infinite else one over z".
func (c *Context) recipOrZero(z Number) Number {
	if c.isInf(z) {
		return c.zero()
	}
	return c.div(c.one(), z)
}

// Sign computes the sign of x.
func (c *Context) Sign(x any) (r Number, err error) {
	defer catch(&err)
	return c.sign(x), nil
}

func (c *Context) sign(x any) Number {
	xv := c.convert(x, true)
	if !truthy(xv) || c.isNan(xv) {
		return xv
	}
	if xv.isReal() {
		if c.compare(xv, 0, ">") {
			return c.one()
		}
		return c.neg(c.one())
	}
	return c.div(xv, c.abs(xv))
}

// Agm computes the arithmetic-geometric mean. A nil b means one.
func (c *Context) Agm(a, b any) (r Number, err error) {
	defer catch(&err)
	if b == nil || c.eq(b, 1) {
		return c.agm1(a), nil
	}
	av := c.convert(a, true)
	bv := c.convert(b, true)
	return c.agm(av, bv), nil
}

func (c *Context) agm(a, b Number) Number {
	af, aReal := a.(Mpf)
	bf, bReal := b.(Mpf)
	if aReal && bReal {
		var res libmp.Mpf
		e := pyerr.Catch(func() {
			res = libmp.MpfAgm(af.v, bf.v, c.prec, c.rounding)
		})
		if e == nil {
			return c.makeMpf(res)
		}
		if e.Class != "ComplexResult" {
			pyerr.Reraise(e)
		}
	}
	return c.makeMpc(libmp.McAgm(c.toMpcVal(a), c.toMpcVal(b), c.prec, c.rounding))
}

// toMpcVal is the raw complex value of a number.
func (c *Context) toMpcVal(x Number) libmp.Mpc {
	switch v := x.(type) {
	case Mpf:
		return libmp.Mpc{Re: v.v, Im: libmp.FZero}
	case Mpc:
		return v.v
	}
	return libmp.McZero
}

// Sinc computes the unnormalized sinc function.
func (c *Context) Sinc(x any) (r Number, err error) {
	defer catch(&err)
	xv := c.convert(x, true)
	return c.wrapped(func() Number {
		if c.isInf(xv) {
			return c.div(1, xv)
		}
		if !truthy(xv) {
			return c.add(xv, 1)
		}
		return c.div(c.sin(xv), xv)
	}), nil
}

// Sincpi computes the normalized sinc function.
func (c *Context) Sincpi(x any) (r Number, err error) {
	defer catch(&err)
	xv := c.convert(x, true)
	return c.wrapped(func() Number {
		if c.isInf(xv) {
			return c.div(1, xv)
		}
		if !truthy(xv) {
			return c.add(xv, 1)
		}
		return c.div(c.sinpi(xv), c.mul(c.piConst(), xv))
	}), nil
}

// Expm1 computes exp(x)-1 accurately.
func (c *Context) Expm1(x any) (r Number, err error) {
	defer catch(&err)
	xv := c.convert(x, true)
	return c.wrapped(func() Number {
		if !truthy(xv) {
			return c.zero()
		}
		if c.mag(xv).ltInt(-c.prec) {
			return c.add(xv, c.mul(0.5, c.pow(xv, 2)))
		}
		return c.sumAccurately(func() []any {
			return []any{c.exp(xv), -1}
		}, 1)
	}), nil
}

// Log1p computes log(1+x) accurately.
func (c *Context) Log1p(x any) (r Number, err error) {
	defer catch(&err)
	xv := c.convert(x, true)
	return c.wrapped(func() Number { return c.log1p(xv) }), nil
}

func (c *Context) log1p(x Number) Number {
	const log1pExtraprec = 10
	if !truthy(x) {
		return c.zero()
	}
	cmag := c.mag(x)
	a := c.re(x)
	b := c.im(x)
	wp := c.prec
	if !cmag.ltInt(-wp) {
		if cmag.ltInt(4) {
			if c.mag(a).gt(c.mag(b)) {
				wp *= 2
			} else {
				wp *= 3
			}
		}
		arg := c.fadd(1.0, x, PrecOptions{Prec: &wp})
		return c.logBase(arg, nil)
	}
	// A series expansion, c - c**2/2, with care for cancellation.
	real := c.add(a, c.mul(c.mul(b, b), 0.5))
	if c.compare(a, 0.0, "<") &&
		!c.mag(real).gt(c.mag(a).subInt(log1pExtraprec)) {
		a2 := c.mul(a, a)
		wp2 := 2 * wp
		wp3 := 3 * wp
		b2 := c.fmul(b, b, PrecOptions{Prec: &wp2})
		diff := c.fsub(b2, a2, PrecOptions{Prec: &wp3})
		real = c.add(a, c.ldexp(diff, -1))
	}
	if x.isReal() {
		return real
	}
	return c.mpc(real, b)
}

// Powm1 computes x**y - 1 accurately.
func (c *Context) Powm1(x, y any) (r Number, err error) {
	defer catch(&err)
	xv := c.convert(x, true)
	yv := c.convert(y, true)
	return c.wrapped(func() Number {
		one := c.one()
		w := c.sub(c.pow(xv, yv), one)
		m := c.mag(w)
		if m.gtInt(-8) {
			return w
		}
		if !truthy(w) {
			if !truthy(yv) || (isUnitRoot(xv) && c.isInt(yv, false)) {
				return w
			}
		}
		magy := c.mag(yv)
		lnx := c.ln(xv)
		if magy.add(c.mag(lnx)).ltInt(-c.prec) {
			t := c.mul(lnx, yv)
			return c.add(t, c.div(c.pow(t, 2), 2))
		}
		return c.sumAccurately(func() []any {
			return []any{c.pow(xv, yv), -1}
		}, 1)
	}), nil
}

// isUnitRoot reports whether x is one of 1, -1, j or -j.
func isUnitRoot(x Number) bool {
	switch v := x.(type) {
	case Mpf:
		return libmp.MpfEq(v.v, libmp.FOne) || libmp.MpfEq(v.v, libmp.FNone)
	case Mpc:
		re, im := v.v.Re, v.v.Im
		if im.Eq(libmp.FZero) {
			return libmp.MpfEq(re, libmp.FOne) || libmp.MpfEq(re, libmp.FNone)
		}
		if re.Eq(libmp.FZero) {
			return libmp.MpfEq(im, libmp.FOne) || libmp.MpfEq(im, libmp.FNone)
		}
	}
	return false
}

// rootof1 is the k-th power of the n-th root of unity.
func (c *Context) rootof1(k, n int) Number {
	if n == 0 {
		pyerr.ZeroDivision("integer modulo by zero")
	}
	// Python's modulo takes the sign of the divisor.
	k = ((k % n) + n) % n
	switch {
	case k == 0:
		return c.one()
	case 2*k == n:
		return c.neg(c.one())
	case 4*k == n:
		return c.j()
	case 4*k == 3*n:
		return c.neg(c.j())
	}
	m := c.mpf(k, c.prec, c.rounding, 0)
	return c.expjpi(c.div(c.mul(2, m), n))
}

// Root computes the k-th n-th root of x.
func (c *Context) Root(x any, n, k int) (r Number, err error) {
	defer catch(&err)
	return c.root(x, n, k), nil
}

func (c *Context) root(x any, n, k int) Number {
	xv := c.convert(x, true)
	if k != 0 {
		if (n&1 != 0 && 2*k == n-1) && !truthy(c.im(xv)) && c.compare(c.re(xv), 0, "<") {
			return c.neg(c.root(c.neg(xv), n, 0))
		}
		return c.pos(c.atPrec(10, func() Number {
			return c.mul(c.root(xv, n, 0), c.rootof1(k, n))
		}))
	}
	return c.nthroot(xv, n)
}

func (c *Context) nthroot(x Number, n int) Number {
	if v, ok := x.(Mpf); ok {
		var res libmp.Mpf
		e := pyerr.Catch(func() {
			res = libmp.MpfNthroot(v.v, n, c.prec, c.rounding)
		})
		if e == nil {
			return c.makeMpf(res)
		}
		if e.Class != "ComplexResult" || c.trapComplex {
			pyerr.Reraise(e)
		}
	}
	return c.makeMpc(libmp.McNthroot(c.toMpcVal(x), n, c.prec, c.rounding))
}

// Unitroots returns the n-th roots of unity, or only the primitive ones.
func (c *Context) Unitroots(n int, primitive bool) (r []Number, err error) {
	defer catch(&err)
	prec := c.prec
	var v []Number
	func() {
		defer c.setPrecRaw(prec)
		c.setPrecRaw(prec + 10)
		for k := 0; k < n; k++ {
			if primitive && gcdInt(k, n) != 1 {
				continue
			}
			v = append(v, c.rootof1(k, n))
		}
	}()
	out := make([]Number, len(v))
	for i, x := range v {
		out[i] = c.pos(x)
	}
	return out, nil
}

// gcdInt is math.gcd of two ints.
func gcdInt(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

// Arg computes the complex argument.
func (c *Context) Arg(x any) (r Number, err error) {
	defer catch(&err)
	xv := c.convert(x, true)
	return c.atan2(c.im(xv), c.re(xv)), nil
}

// Fabs computes the absolute value.
func (c *Context) Fabs(x any) (r Number, err error) {
	defer catch(&err)
	return c.abs(c.convert(x, true)), nil
}

// Re returns the real part.
func (c *Context) Re(x any) (r Number, err error) {
	defer catch(&err)
	return c.re(c.convert(x, true)), nil
}

func (c *Context) re(x Number) Number {
	if v, ok := x.(Mpc); ok {
		return v.Real()
	}
	return x
}

// Im returns the imaginary part.
func (c *Context) Im(x any) (r Number, err error) {
	defer catch(&err)
	return c.im(c.convert(x, true)), nil
}

func (c *Context) im(x Number) Number {
	if v, ok := x.(Mpc); ok {
		return v.Imag()
	}
	return c.zero()
}

// Conj returns the complex conjugate.
func (c *Context) Conj(x any) (r Number, err error) {
	defer catch(&err)
	return c.conjugate(c.convert(x, true)), nil
}

// Polar returns the absolute value and argument of z.
func (c *Context) Polar(z any) (r Number, phi Number, err error) {
	defer catch(&err)
	zv := c.convert(z, true)
	return c.abs(zv), c.atan2(c.im(zv), c.re(zv)), nil
}

// Rect builds a complex number from polar coordinates.
func (c *Context) Rect(r, phi any) (res Number, err error) {
	defer catch(&err)
	rv := c.convert(r, true)
	pv := c.convert(phi, true)
	return c.wrapped(func() Number {
		cs, sn := c.cosSinPair(pv)
		return c.mul(rv, c.mpc(cs, sn))
	}), nil
}

// cosSinPair is the original's cos_sin at the working precision.
func (c *Context) cosSinPair(x Number) (Number, Number) {
	switch v := x.(type) {
	case Mpf:
		a, b := libmp.MpfCosSin(v.v, c.prec, c.rounding, 0, false)
		return c.makeMpf(a), c.makeMpf(b)
	case Mpc:
		a, b := libmp.McCosSin(v.v, c.prec, c.rounding)
		return c.makeMpc(a), c.makeMpc(b)
	}
	return nil, nil
}

// Log computes the logarithm of x, to base b if given.
func (c *Context) Log(x, b any) (r Number, err error) {
	defer catch(&err)
	return c.logBase(x, b), nil
}

func (c *Context) logBase(x, b any) Number {
	if b == nil {
		return c.ln(x)
	}
	wp := c.prec + 20
	return c.div(c.lnPrec(x, wp), c.lnPrec(b, wp))
}

// lnPrec is the logarithm at an explicit precision.
func (c *Context) lnPrec(x any, prec int) Number {
	n := c.convertIfNeeded(x)
	switch v := n.(type) {
	case Mpf:
		var res libmp.Mpf
		e := pyerr.Catch(func() {
			res = libmp.MpfLn(v.v, prec, c.rounding)
		})
		if e == nil {
			return c.makeMpf(res)
		}
		if e.Class != "ComplexResult" || c.trapComplex {
			pyerr.Reraise(e)
		}
		return c.makeMpc(libmp.McLn(libmp.Mpc{Re: v.v, Im: libmp.FZero}, prec, c.rounding))
	case Mpc:
		return c.makeMpc(libmp.McLn(v.v, prec, c.rounding))
	}
	return nil
}

// Log10 computes the base ten logarithm.
func (c *Context) Log10(x any) (r Number, err error) {
	defer catch(&err)
	return c.logBase(x, 10), nil
}

// Log2 computes the base two logarithm.
func (c *Context) Log2(x any) (r Number, err error) {
	defer catch(&err)
	return c.logBase(x, 2), nil
}

// Exp2 computes two to the power x.
func (c *Context) Exp2(x any) (r Number, err error) {
	defer catch(&err)
	return c.power(2, x), nil
}

// Fmod computes the floating-point remainder.
func (c *Context) Fmod(x, y any) (r Number, err error) {
	defer catch(&err)
	return c.mod(c.convert(x, true), c.convert(y, true)), nil
}

// Degrees converts radians to degrees.
func (c *Context) Degrees(x any) (r Number, err error) {
	defer catch(&err)
	return c.div(x, c.degreeConst()), nil
}

// Radians converts degrees to radians.
func (c *Context) Radians(x any) (r Number, err error) {
	defer catch(&err)
	return c.mul(x, c.degreeConst()), nil
}

// Gammaprod computes a quotient of gamma functions, with poles cancelled.
func (c *Context) Gammaprod(a, b []any) (r Number, err error) {
	defer catch(&err)
	return c.gammaprod(a, b), nil
}

func (c *Context) gammaprod(a, b []any) Number {
	var polesNum, polesDen, regularNum, regularDen []Number
	for _, x := range a {
		v := c.convert(x, true)
		if c.isNpint(v) {
			polesNum = append(polesNum, v)
		} else {
			regularNum = append(regularNum, v)
		}
	}
	for _, x := range b {
		v := c.convert(x, true)
		if c.isNpint(v) {
			polesDen = append(polesDen, v)
		} else {
			regularDen = append(regularDen, v)
		}
	}
	if len(polesNum) < len(polesDen) {
		return c.zero()
	}
	if len(polesNum) > len(polesDen) {
		return c.inf()
	}
	prec := c.prec
	var p Number
	func() {
		defer c.setPrecRaw(prec)
		c.setPrecRaw(prec + 15)
		p = c.one()
		for len(polesNum) > 0 {
			i := polesNum[len(polesNum)-1]
			polesNum = polesNum[:len(polesNum)-1]
			j := polesDen[len(polesDen)-1]
			polesDen = polesDen[:len(polesDen)-1]
			s := c.pow(-1, c.add(i, j))
			p = c.mul(p, c.div(c.mul(s, c.gamma(c.sub(1, j))), c.gamma(c.sub(1, i))))
		}
		for _, x := range regularNum {
			p = c.mul(p, c.gamma(x))
		}
		for _, x := range regularDen {
			p = c.div(p, c.gamma(x))
		}
	}()
	return c.pos(p)
}

// Beta computes the beta function.
func (c *Context) Beta(x, y any) (r Number, err error) {
	defer catch(&err)
	xv := c.convert(x, true)
	yv := c.convert(y, true)
	if c.isInf(yv) {
		xv, yv = yv, xv
	}
	if c.isInf(xv) {
		if c.eq(xv, c.inf()) && !truthy(c.im(yv)) {
			if c.eq(yv, c.ninf()) {
				return c.nan(), nil
			}
			if c.compare(yv, 0, ">") {
				return c.zero(), nil
			}
			if c.isInt(yv, false) {
				return c.nan(), nil
			}
			if c.compare(yv, 0, "<") {
				return c.mul(c.sign(c.gamma(yv)), c.inf()), nil
			}
		}
		return c.nan(), nil
	}
	p2 := 2 * c.prec
	xy := c.fadd(xv, yv, PrecOptions{Prec: &p2})
	return c.gammaprod([]any{xv, yv}, []any{xy}), nil
}

// Binomial computes the binomial coefficient.
func (c *Context) Binomial(n, k any) (r Number, err error) {
	defer catch(&err)
	p2 := 2 * c.prec
	o := PrecOptions{Prec: &p2}
	n1 := c.fadd(n, 1, o)
	k1 := c.fadd(k, 1, o)
	nk1 := c.fsub(n1, k, o)
	return c.gammaprod([]any{n1}, []any{k1, nk1}), nil
}

// Rf computes the rising factorial.
func (c *Context) Rf(x, n any) (r Number, err error) {
	defer catch(&err)
	p2 := 2 * c.prec
	o := PrecOptions{Prec: &p2}
	xn := c.fadd(x, n, o)
	return c.gammaprod([]any{xn}, []any{x}), nil
}

// Ff computes the falling factorial.
func (c *Context) Ff(x, n any) (r Number, err error) {
	defer catch(&err)
	p2 := 2 * c.prec
	o := PrecOptions{Prec: &p2}
	x1 := c.fadd(x, 1, o)
	xn1 := c.fadd(c.fsub(x, n, o), 1, o)
	return c.gammaprod([]any{x1}, []any{xn1}), nil
}

// Fac2 computes the double factorial.
func (c *Context) Fac2(x any) (r Number, err error) {
	defer catch(&err)
	xv := c.convert(x, true)
	return c.wrapped(func() Number {
		if c.isInf(xv) {
			if c.eq(xv, c.inf()) {
				return xv
			}
			return c.nan()
		}
		half := c.div(xv, 2)
		t1 := c.pow(2, half)
		t2 := c.pow(c.div(c.piConst(), 2), c.div(c.sub(c.cospi(xv), 1), 4))
		t3 := c.gamma(c.add(half, 1))
		return c.mul(c.mul(t1, t2), t3)
	}), nil
}

// Ellipe computes the complete elliptic integral of the second kind.
func (c *Context) Ellipe(m any) (r Number, err error) {
	defer catch(&err)
	mv := c.convert(m, true)
	return c.wrapped(func() Number {
		return c.wrapLib(mv, libmp.MpfEllipe, libmp.McEllipe)
	}), nil
}

// sumAccurately sums a series, raising the precision until the cancellation
// is accounted for.
func (c *Context) sumAccurately(terms func() []any, checkStep int) Number {
	prec := c.prec
	defer c.setPrecRaw(prec)
	extraprec := 10
	var s Number
	for {
		c.setPrecRaw(prec + extraprec + 5)
		maxMagV := magNum{kind: magNegInf}
		sumMag := finiteMag(0)
		s = c.zero()
		k := 0
		for _, term := range terms() {
			s = c.add(s, term)
			if k%checkStep == 0 && truthy(term) {
				termMag := c.mag(term)
				maxMagV = maxMag(maxMagV, termMag)
				sumMag = c.mag(s)
				if sumMag.sub(termMag).gtInt(c.prec) {
					break
				}
			}
			k++
		}
		cancellation := maxMagV.sub(sumMag)
		if cancellation.kind == magNan {
			break
		}
		if cancellation.ltInt(extraprec) {
			break
		}
		inc := c.prec
		if cancellation.finite() && cancellation.n < inc {
			inc = cancellation.n
		}
		extraprec += inc
		if extraprec > maxRunawayPrec {
			// The terms cancel completely, so the original raises the
			// precision without bound until it can no longer be converted
			// to a float. The precision here is a machine integer, so the
			// same runaway is reported where it leaves the usable range.
			pyerr.Overflow("int too large to convert to float")
		}
	}
	return s
}

// maxRunawayPrec is far beyond any precision a computation can use, so
// reaching it means the series will never converge.
const maxRunawayPrec = 1 << 30
