// Package libmp is the arbitrary-precision kernel: the binary
// representation of real and complex floating-point numbers, correct
// rounding, arithmetic, elementary and special functions, mathematical
// constants and radix conversion.
//
// Values of type Mpf and Mpc are immutable; the big integers they hold are
// never modified in place. The caches that mirror the Python original's are
// package-level state, so a program must use the kernel from a single
// goroutine, exactly as the original holds mp and its caches per thread.
package libmp

import (
	"math"
	"math/big"

	"github.com/mpmath/mpmath/internal/pyerr"
)

// Small integer constants. They are never mutated.
var (
	izero  = big.NewInt(0)
	ione   = big.NewInt(1)
	itwo   = big.NewInt(2)
	ithree = big.NewInt(3)
	ifive  = big.NewInt(5)
)

// iz returns a big integer with the given value.
func iz(n int64) *big.Int { return big.NewInt(n) }

// bl is Python's int.bit_length().
func bl(x *big.Int) int { return x.BitLen() }

// shr is x >> n with floor rounding; a negative n shifts left.
func shr(x *big.Int, n int) *big.Int {
	if n == 0 {
		return x
	}
	if n < 0 {
		return new(big.Int).Lsh(x, uint(-n))
	}
	return new(big.Int).Rsh(x, uint(n))
}

// shl is x << n; a negative n shifts right with floor rounding.
func shl(x *big.Int, n int) *big.Int {
	return shr(x, -n)
}

func add(a, b *big.Int) *big.Int { return new(big.Int).Add(a, b) }
func sub(a, b *big.Int) *big.Int { return new(big.Int).Sub(a, b) }
func mul(a, b *big.Int) *big.Int { return new(big.Int).Mul(a, b) }
func neg(a *big.Int) *big.Int    { return new(big.Int).Neg(a) }
func abs(a *big.Int) *big.Int    { return new(big.Int).Abs(a) }

func addi(a *big.Int, b int64) *big.Int { return new(big.Int).Add(a, iz(b)) }
func muli(a *big.Int, b int64) *big.Int { return new(big.Int).Mul(a, iz(b)) }

// fdiv is Python's a // b.
func fdiv(a, b *big.Int) *big.Int {
	if b.Sign() == 0 {
		pyerr.ZeroDivision("integer division or modulo by zero")
	}
	q, r := new(big.Int).QuoRem(a, b, new(big.Int))
	if r.Sign() != 0 && (r.Sign() < 0) != (b.Sign() < 0) {
		q.Sub(q, ione)
	}
	return q
}

// fdivi is Python's a // b for a small divisor.
func fdivi(a *big.Int, b int64) *big.Int { return fdiv(a, iz(b)) }

// fmod is Python's a % b.
func fmod(a, b *big.Int) *big.Int {
	if b.Sign() == 0 {
		pyerr.ZeroDivision("integer modulo by zero")
	}
	r := new(big.Int).Rem(a, b)
	if r.Sign() != 0 && (r.Sign() < 0) != (b.Sign() < 0) {
		r.Add(r, b)
	}
	return r
}

// fdivmod is Python's divmod(a, b).
func fdivmod(a, b *big.Int) (*big.Int, *big.Int) {
	if b.Sign() == 0 {
		pyerr.ZeroDivision("integer division or modulo by zero")
	}
	q, r := new(big.Int).QuoRem(a, b, new(big.Int))
	if r.Sign() != 0 && (r.Sign() < 0) != (b.Sign() < 0) {
		q.Sub(q, ione)
		r.Add(r, b)
	}
	return q, r
}

// mulShr is (a*b) >> n.
func mulShr(a, b *big.Int, n int) *big.Int {
	return shr(mul(a, b), n)
}

// shlDiv is (a << n) // b.
func shlDiv(a *big.Int, n int, b *big.Int) *big.Int {
	return fdiv(shl(a, n), b)
}

// one1 returns 1 << n.
func one1(n int) *big.Int {
	return new(big.Int).Lsh(ione, uint(n))
}

// ipow is Python's x ** n for a nonnegative n.
func ipow(x *big.Int, n int) *big.Int {
	return new(big.Int).Exp(x, iz(int64(n)), nil)
}

// ipowi is Python's a ** n for small integers.
func ipowi(a int64, n int) *big.Int {
	return ipow(iz(a), n)
}

// cmpi compares a big integer with a small one.
func cmpi(a *big.Int, b int64) int { return a.Cmp(iz(b)) }

// toIntExact converts a big integer to an int, as Python's int() of a value
// that is known to be small.
func toIntExact(x *big.Int) int { return int(x.Int64()) }

// isOdd reports whether x & 1 is set.
func isOdd(x *big.Int) bool { return x.Bit(0) == 1 }

// toFloat converts a big integer to a float the way CPython does, rounding
// to nearest with ties to even. Values out of range overflow to infinity;
// callers that mirror CPython's OverflowError check the magnitude first.
func toFloat(x *big.Int) float64 {
	f, _ := new(big.Float).SetInt(x).Float64()
	return f
}

// floatToBig is Python's int() of a float: truncation towards zero.
func floatToBig(f float64) *big.Int {
	i, _ := big.NewFloat(f).Int(nil)
	return i
}

// frexpInt is CPython's _PyLong_Frexp: the mantissa in [0.5, 1) of a
// positive integer, rounded to nearest, together with its bit length.
func frexpInt(x *big.Int) (float64, int) {
	e := bl(x)
	if e == 0 {
		return 0, 0
	}
	m := new(big.Float).SetPrec(53).SetInt(x)
	m.SetMantExp(m, -e)
	f, _ := m.Float64()
	return f, e
}

// mathLogInt is CPython's math.log of a nonnegative integer.
func mathLogInt(x *big.Int) float64 {
	m, e := frexpInt(x)
	if m == 0.5 && e == 1 {
		return 0
	}
	return math.Log(m) + math.Log(2)*float64(e)
}

// mathLog2Int is CPython's math.log(x, 2) of a nonnegative integer.
func mathLog2Int(x *big.Int) float64 {
	return mathLogInt(x) / math.Log(2)
}

// pyRound is Python's round() of a float: half-way cases go to even.
func pyRound(x float64) float64 { return math.RoundToEven(x) }

// trailing counts the trailing zero bits of abs(n), zero for n == 0.
func trailing(n *big.Int) int {
	if n.Sign() == 0 {
		return 0
	}
	a := n
	if a.Sign() < 0 {
		a = abs(a)
	}
	return int(a.TrailingZeroBits())
}

// isqrt is math.isqrt: the floor of the square root.
func isqrt(x *big.Int) *big.Int {
	return new(big.Int).Sqrt(x)
}

var (
	i2p800 = one1(800)
	i2p600 = one1(600)
	i2p400 = one1(400)
	i2p200 = one1(200)
	i2p100 = one1(100)
	i2p50  = one1(50)
)

// isqrtSmall is the division-based integer square root, exact for x < 2**800.
func isqrtSmall(x *big.Int) *big.Int {
	if x.Sign() == 0 {
		return x
	}
	if x.Cmp(i2p50) < 0 {
		return floatToBig(math.Sqrt(toFloat(x)))
	}
	r := addi(floatToBig(math.Sqrt(toFloat(x))*1.00000000000001), 1)
	for {
		y := shr(add(r, fdiv(x, r)), 1)
		if y.Cmp(r) >= 0 {
			return r
		}
		r = y
	}
}

// isqrtFast is the approximate, division-free integer square root. The result
// is almost always floor(sqrt(x)) but may be one unit too small.
func isqrtFast(x *big.Int) *big.Int {
	if x.Cmp(i2p800) < 0 {
		y := floatToBig(math.Sqrt(toFloat(x)))
		if x.Cmp(i2p100) >= 0 {
			y = shr(add(y, fdiv(x, y)), 1)
			if x.Cmp(i2p200) >= 0 {
				y = shr(add(y, fdiv(x, y)), 1)
				if x.Cmp(i2p400) >= 0 {
					y = shr(add(y, fdiv(x, y)), 1)
				}
			}
		}
		return y
	}
	bc := bl(x)
	guardBits := 10
	x = shl(x, 2*guardBits)
	bc += 2 * guardBits
	bc += bc & 1
	hbc := bc / 2
	startprec := hbc
	if startprec > 50 {
		startprec = 50
	}
	// Newton iteration for 1/sqrt(x), with a floating-point starting value.
	top := toFloat(shr(x, bc-2*startprec))
	r := floatToBig(math.Pow(2.0, float64(2*startprec)) * math.Pow(top, -0.5))
	pp := startprec
	p := pp
	for _, p = range giantSteps(startprec, hbc, 2) {
		r2 := shr(mul(r, r), 2*pp-p)
		xr2 := shr(mul(shr(x, bc-p), r2), p)
		r = shr(mul(r, sub(shl(ithree, p), xr2)), pp+1)
		pp = p
	}
	return shr(mul(r, shr(x, hbc)), p+guardBits)
}

// sqrtrem is the integer square root with remainder, as the original's
// pure-Python sqrtrem.
func sqrtrem(x *big.Int) (*big.Int, *big.Int) {
	if x.Cmp(i2p600) < 0 {
		y := isqrtSmall(x)
		return y, sub(x, mul(y, y))
	}
	y := addi(isqrtFast(x), 1)
	rem := sub(x, mul(y, y))
	for rem.Sign() < 0 {
		y = sub(y, ione)
		rem = add(rem, addi(muli(y, 2), 1))
	}
	if rem.Sign() != 0 {
		for rem.Cmp(muli(addi(y, 1), 2)) > 0 {
			y = add(y, ione)
			rem = sub(rem, addi(muli(y, 2), 1))
		}
	}
	return y, rem
}

// sqrtFixed is isqrtFast(x << prec).
func sqrtFixed(x *big.Int, prec int) *big.Int {
	return isqrtFast(shl(x, prec))
}

// giantSteps returns conservatively rounded precision steps from start to
// target, each step smaller than the next by a factor of about n.
func giantSteps(start, target, n int) []int {
	l := []int{target}
	for l[len(l)-1] > start*n {
		l = append(l, l[len(l)-1]/n+2)
	}
	for i, j := 0, len(l)-1; i < j; i, j = i+1, j-1 {
		l[i], l[j] = l[j], l[i]
	}
	return l
}

// stddigits holds the digits used for radix conversion.
const stddigits = "0123456789abcdefghijklmnopqrstuvwxyz"

// binToRadix changes the radix of a fixed-point number, converting
// x * 2**-xbits to floor(x * base**bdigits).
func binToRadix(x *big.Int, xbits, base, bdigits int) *big.Int {
	return shr(mul(x, ipowi(int64(base), bdigits)), xbits)
}

// numeral represents a nonnegative integer in the given base.
func numeral(n *big.Int, base int) string {
	return n.Text(base)
}
