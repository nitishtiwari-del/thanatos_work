package mpmath

import (
	"math/big"

	"github.com/mpmath/mpmath/internal/libmp"
	"github.com/mpmath/mpmath/internal/pyerr"
)

// magKind distinguishes a finite logarithmic magnitude from the infinities
// and NaN that the original returns as mpf values.
type magKind int

const (
	magFinite magKind = iota
	magPosInf
	magNegInf
	magNan
)

// magNum is the result of mag(): an integer or an infinity or NaN.
type magNum struct {
	n    int
	kind magKind
}

// finiteMag is a finite magnitude.
func finiteMag(n int) magNum { return magNum{n: n} }

func (m magNum) finite() bool { return m.kind == magFinite }

// value returns the magnitude as the API reports it: an int or an Mpf.
func (m magNum) value(c *Context) any {
	switch m.kind {
	case magPosInf:
		return c.inf()
	case magNegInf:
		return c.ninf()
	case magNan:
		return c.nan()
	}
	return m.n
}

// sub is the difference of two magnitudes, following the arithmetic of
// infinities and NaN.
func (m magNum) sub(o magNum) magNum {
	if m.kind == magNan || o.kind == magNan {
		return magNum{kind: magNan}
	}
	if m.kind == magPosInf {
		if o.kind == magPosInf {
			return magNum{kind: magNan}
		}
		return magNum{kind: magPosInf}
	}
	if m.kind == magNegInf {
		if o.kind == magNegInf {
			return magNum{kind: magNan}
		}
		return magNum{kind: magNegInf}
	}
	switch o.kind {
	case magPosInf:
		return magNum{kind: magNegInf}
	case magNegInf:
		return magNum{kind: magPosInf}
	}
	return finiteMag(m.n - o.n)
}

// lt orders two magnitudes; NaN compares false.
func (m magNum) lt(o magNum) bool {
	if m.kind == magNan || o.kind == magNan {
		return false
	}
	return m.order() < o.order()
}

// ltInt compares a magnitude with an integer.
func (m magNum) ltInt(n int) bool {
	switch m.kind {
	case magNan:
		return false
	case magPosInf:
		return false
	case magNegInf:
		return true
	}
	return m.n < n
}

// gtInt compares a magnitude with an integer.
func (m magNum) gtInt(n int) bool {
	switch m.kind {
	case magNan:
		return false
	case magPosInf:
		return true
	case magNegInf:
		return false
	}
	return m.n > n
}

func (m magNum) order() float64 {
	switch m.kind {
	case magPosInf:
		return 1e300
	case magNegInf:
		return -1e300
	}
	return float64(m.n)
}

// gt orders two magnitudes; NaN compares false.
func (m magNum) gt(o magNum) bool {
	if m.kind == magNan || o.kind == magNan {
		return false
	}
	return m.order() > o.order()
}

// add is the sum of two magnitudes.
func (m magNum) add(o magNum) magNum {
	if m.kind == magNan || o.kind == magNan {
		return magNum{kind: magNan}
	}
	if m.kind == magPosInf || o.kind == magPosInf {
		if m.kind == magNegInf || o.kind == magNegInf {
			return magNum{kind: magNan}
		}
		return magNum{kind: magPosInf}
	}
	if m.kind == magNegInf || o.kind == magNegInf {
		return magNum{kind: magNegInf}
	}
	return finiteMag(m.n + o.n)
}

// subInt subtracts an integer from a magnitude.
func (m magNum) subInt(n int) magNum {
	if m.finite() {
		return finiteMag(m.n - n)
	}
	return m
}

// maxMag is the larger of two magnitudes.
func maxMag(a, b magNum) magNum {
	if a.lt(b) {
		return b
	}
	return a
}

// mpfMag is the original's _mpf_mag.
func (c *Context) mpfMag(x libmp.Mpf) magNum {
	if x.IsZero() {
		return magNum{kind: magNegInf}
	}
	if x.IsInf() || x.IsNinf() {
		return magNum{kind: magPosInf}
	}
	if x.IsNan() {
		return magNum{kind: magNan}
	}
	return finiteMag(x.Exp + x.Man.BitLen())
}

// mag is the original's mag: a logarithmic magnitude estimate.
func (c *Context) mag(x any) magNum {
	switch v := x.(type) {
	case Mpf:
		return c.mpfMag(v.v)
	case Mpc:
		r, i := v.v.Re, v.v.Im
		if r.IsZero() {
			return c.mpfMag(i)
		}
		if i.IsZero() {
			return c.mpfMag(r)
		}
		m := maxMag(c.mpfMag(r), c.mpfMag(i))
		if m.finite() {
			return finiteMag(1 + m.n)
		}
		return m
	case *big.Rat:
		p, q := v.Num(), v.Denom()
		if p.Sign() != 0 {
			return finiteMag(1 + p.BitLen() - q.BitLen())
		}
		return magNum{kind: magNegInf}
	}
	if n, ok := pyInt(x); ok {
		if n.Sign() != 0 {
			return finiteMag(n.BitLen())
		}
		return magNum{kind: magNegInf}
	}
	return c.mag(c.convert(x, true))
}

// Mag returns a logarithmic magnitude estimate: an integer or infinity m
// with abs(x) <= 2**m.
func (c *Context) Mag(x any) (r any, err error) {
	defer catch(&err)
	return c.mag(x).value(c), nil
}

// NintDistance returns the nearest integer to x and an estimate of the
// base-two logarithm of the distance to it.
func (c *Context) NintDistance(x any) (n *big.Int, d any, err error) {
	defer catch(&err)
	nn, dd := c.nintDistance(x)
	return nn, dd.value(c), nil
}

func (c *Context) nintDistance(x any) (*big.Int, magNum) {
	if v, ok := x.(*big.Rat); ok {
		p, q := v.Num(), v.Denom()
		n, r := new(big.Int).QuoRem(p, q, new(big.Int))
		if r.Sign() != 0 && (r.Sign() < 0) != (q.Sign() < 0) {
			n.Sub(n, big.NewInt(1))
			r.Add(r, q)
		}
		switch {
		case new(big.Int).Lsh(r, 1).Cmp(q) >= 0:
			n = new(big.Int).Add(n, big.NewInt(1))
		case r.Sign() == 0:
			return n, magNum{kind: magNegInf}
		}
		d := new(big.Int).Sub(p, new(big.Int).Mul(n, q)).BitLen() - q.BitLen()
		return n, finiteMag(d)
	}
	if v, ok := pyInt(x); ok {
		return v, magNum{kind: magNegInf}
	}
	var re libmp.Mpf
	imDist := magNum{kind: magNegInf}
	switch v := x.(type) {
	case Mpf:
		re = v.v
	case Mpc:
		re = v.v.Re
		iman, iexp := libmp.ToManExp(v.v.Im, true)
		if iman.Sign() != 0 {
			imDist = finiteMag(iexp + iman.BitLen())
		}
	default:
		conv := c.convert(x, true)
		return c.nintDistance(conv)
	}
	man, exp := libmp.ToManExp(re, true)
	mag := exp + man.BitLen()
	var n *big.Int
	reDist := magNum{kind: magNegInf}
	if mag < 0 {
		n = big.NewInt(0)
		reDist = finiteMag(mag)
	} else if man.Sign() != 0 {
		sign := man.Sign() < 0
		man = new(big.Int).Abs(man)
		switch {
		case exp >= 0:
			n = new(big.Int).Lsh(man, uint(exp))
		case exp == -1:
			n = new(big.Int).Add(new(big.Int).Rsh(man, 1), big.NewInt(1))
			reDist = finiteMag(0)
		default:
			d := uint(-exp - 1)
			t := new(big.Int).Rsh(man, d)
			if t.Bit(0) == 1 {
				t = new(big.Int).Add(t, big.NewInt(1))
				man = new(big.Int).Sub(new(big.Int).Lsh(t, d), man)
			} else {
				man = new(big.Int).Sub(man, new(big.Int).Lsh(t, d))
			}
			n = new(big.Int).Rsh(t, 1)
			reDist = finiteMag(exp + man.BitLen())
		}
		if sign {
			n = new(big.Int).Neg(n)
		}
	} else {
		n = big.NewInt(0)
	}
	return n, maxMag(reDist, imDist)
}

// IsInf reports whether the absolute value of x is infinite.
func (c *Context) IsInf(x any) (r bool, err error) {
	defer catch(&err)
	return c.isInf(x), nil
}

func (c *Context) isInf(x any) bool {
	switch v := x.(type) {
	case Mpf:
		return v.v.IsInf() || v.v.IsNinf()
	case Mpc:
		return libmp.McIsInf(v.v)
	case *big.Rat:
		return false
	}
	if _, ok := pyInt(x); ok {
		return false
	}
	return c.isInf(c.convert(x, true))
}

// IsNan reports whether x is a NaN, or has a NaN part.
func (c *Context) IsNan(x any) (r bool, err error) {
	defer catch(&err)
	return c.isNan(x), nil
}

func (c *Context) isNan(x any) bool {
	switch v := x.(type) {
	case Mpf:
		return v.v.IsNan()
	case Mpc:
		return v.v.Re.IsNan() || v.v.Im.IsNan()
	case *big.Rat:
		return false
	}
	if _, ok := pyInt(x); ok {
		return false
	}
	conv := c.convert(x, true)
	if isNumber(conv) {
		return c.isNan(conv)
	}
	pyerr.Type("isnan() needs a number as input")
	return false
}

// IsFinite reports whether x is neither infinite nor a NaN.
func (c *Context) IsFinite(x any) (r bool, err error) {
	defer catch(&err)
	return c.isFinite(x), nil
}

func (c *Context) isFinite(x any) bool {
	return !c.isInf(x) && !c.isNan(x)
}

// IsNormal reports whether x is nonzero, finite and not a NaN.
func (c *Context) IsNormal(x any) (r bool, err error) {
	defer catch(&err)
	return c.isNormal(x), nil
}

func (c *Context) isNormal(x any) bool {
	switch v := x.(type) {
	case Mpf:
		if c.isFinite(v) {
			man, _ := libmp.ToManExp(v.v, true)
			return man.Sign() != 0
		}
		return false
	case Mpc:
		re, im := v.v.Re, v.v.Im
		reNormal := re.Man.Sign() != 0
		imNormal := im.Man.Sign() != 0
		if re.Eq(libmp.FZero) {
			return imNormal
		}
		if im.Eq(libmp.FZero) {
			return reNormal
		}
		return reNormal && imNormal
	case *big.Rat:
		return v.Sign() != 0
	}
	if n, ok := pyInt(x); ok {
		return n.Sign() != 0
	}
	return c.isNormal(c.convert(x, true))
}

// IsInt reports whether x is integer-valued; with gaussian set, a complex
// number with integer parts counts as well.
func (c *Context) IsInt(x any, gaussian bool) (r bool, err error) {
	defer catch(&err)
	return c.isInt(x, gaussian), nil
}

func (c *Context) isInt(x any, gaussian bool) bool {
	if _, ok := pyInt(x); ok {
		return true
	}
	switch v := x.(type) {
	case Mpf:
		if c.isFinite(v) {
			man, exp := libmp.ToManExp(v.v, true)
			return (man.Sign() != 0 && exp >= 0) || v.v.IsZero()
		}
		return false
	case Mpc:
		if !c.isFinite(v) {
			return false
		}
		re, im := v.v.Re, v.v.Im
		man, exp := libmp.ToManExp(re, true)
		reIsint := (man.Sign() != 0 && exp >= 0) || re.Eq(libmp.FZero)
		man, exp = libmp.ToManExp(im, true)
		imIsint := (man.Sign() != 0 && exp >= 0) || im.Eq(libmp.FZero)
		if gaussian {
			return reIsint && imIsint
		}
		return reIsint && im.Eq(libmp.FZero)
	case *big.Rat:
		return v.IsInt()
	}
	return c.isInt(c.convert(x, true), gaussian)
}

// IsNpint reports whether x is a nonpositive integer.
func (c *Context) IsNpint(x any) (r bool, err error) {
	defer catch(&err)
	return c.isNpint(x), nil
}

func (c *Context) isNpint(x any) bool {
	if !truthy(x) {
		return true
	}
	switch v := x.(type) {
	case Mpf:
		if c.isFinite(v) {
			man, exp := libmp.ToManExp(v.v, true)
			return man.Sign() < 0 && exp >= 0
		}
		return false
	case Mpc:
		return !truthy(v.Imag()) && c.isNpint(v.Real())
	case *big.Rat:
		p, q := v.Num(), v.Denom()
		if p.Sign() == 0 {
			return true
		}
		return q.Cmp(big.NewInt(1)) == 0 && p.Sign() <= 0
	}
	if n, ok := pyInt(x); ok {
		return n.Sign() <= 0
	}
	return c.isNpint(c.convert(x, true))
}

// AlmostEq reports whether the difference between s and t is smaller than
// the given relative or absolute epsilon.
func (c *Context) AlmostEq(s, t, relEps, absEps any) (r bool, err error) {
	defer catch(&err)
	return c.almosteq(s, t, relEps, absEps), nil
}

func (c *Context) almosteq(s, t, relEps, absEps any) bool {
	sv := c.convert(s, true)
	tv := c.convert(t, true)
	for _, v := range []Number{sv, tv} {
		if c.isInf(v) || c.isNan(v) {
			return c.eq(sv, tv)
		}
	}
	if absEps == nil && relEps == nil {
		e := c.ldexp(c.one(), -c.prec+4)
		relEps, absEps = e, e
	}
	if absEps == nil {
		absEps = relEps
	} else if relEps == nil {
		relEps = absEps
	}
	diff := c.abs(c.sub(sv, tv))
	if c.compare(diff, absEps, "<=") {
		return true
	}
	abss := c.abs(sv)
	abst := c.abs(tv)
	var errv Number
	if c.compare(abss, abst, "<") {
		errv = c.div(diff, abst)
	} else {
		errv = c.div(diff, abss)
	}
	return c.compare(errv, relEps, "<=")
}
