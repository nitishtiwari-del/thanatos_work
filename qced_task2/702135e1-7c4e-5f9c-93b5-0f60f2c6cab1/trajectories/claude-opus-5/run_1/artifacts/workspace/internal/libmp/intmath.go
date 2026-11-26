package libmp

import (
	"math/big"

	"github.com/mpmath/mpmath/internal/pyerr"
)

// maxFactorialCache bounds the double factorial cache, as in the original.
const maxFactorialCache = 1000

var (
	facCache = map[int]*big.Int{}
	fac2Even = []*big.Int{ione} // fac2Even[i] = (2i)!!
	fac2Odd  = []*big.Int{ione} // fac2Odd[i] = (2i+1)!!
)

// Ifac is n! for n >= 0.
func Ifac(n int) *big.Int {
	if n < 0 {
		pyerr.Value("factorial() not defined for negative values")
	}
	if v, ok := facCache[n]; ok {
		return v
	}
	v := new(big.Int).MulRange(1, int64(n))
	facCache[n] = v
	return v
}

// Ifac2 is the double factorial n!! for n >= 0.
func Ifac2(n int) *big.Int {
	cache := &fac2Even
	if n&1 != 0 {
		cache = &fac2Odd
	}
	idx := n / 2
	if idx < len(*cache) {
		return (*cache)[idx]
	}
	k := (len(*cache) - 1) * 2
	if n&1 != 0 {
		k++
	}
	p := (*cache)[len(*cache)-1]
	for k < n {
		k += 2
		p = muli(p, int64(k))
		if k <= maxFactorialCache {
			*cache = append(*cache, p)
		}
	}
	return p
}

// Ifib is the n-th Fibonacci number, computed with Dijkstra's logarithmic
// algorithm.
func Ifib(nb *big.Int) *big.Int {
	if nb.Sign() < 0 {
		m := neg(nb)
		v := Ifib(m)
		if !isOdd(m) {
			return neg(v)
		}
		return v
	}
	n := new(big.Int).Set(nb)
	a, b, p, q := ione, izero, izero, ione
	for n.Sign() != 0 {
		if isOdd(n) {
			aq := mul(a, q)
			a, b = add(add(mul(b, q), aq), mul(a, p)), add(mul(b, p), aq)
			n = sub(n, ione)
		} else {
			qq := mul(q, q)
			p, q = add(mul(p, p), qq), add(qq, shl(mul(p, q), 1))
			n = shr(n, 1)
		}
	}
	return b
}

// ListPrimes returns the primes up to n.
func ListPrimes(n int) []int {
	n = n + 1
	if n < 2 {
		return nil
	}
	sieve := make([]bool, n)
	for i := 2; i*i < n; i++ {
		if !sieve[i] {
			for j := i * i; j < n; j += i {
				sieve[j] = true
			}
		}
	}
	var primes []int
	for p := 2; p < n; p++ {
		if !sieve[p] {
			primes = append(primes, p)
		}
	}
	return primes
}

// Moebius evaluates the Moebius function.
func Moebius(n int) int {
	if n < 0 {
		n = -n
	}
	if n < 2 {
		return n
	}
	var factors []int
	for p := 2; p <= n; p++ {
		if n%p == 0 {
			if n%(p*p) == 0 {
				return 0
			}
			s := 0
			for _, f := range factors {
				s += p % f
			}
			if s == 0 {
				factors = append(factors, p)
			}
		}
	}
	if len(factors)&1 != 0 {
		return -1
	}
	return 1
}
