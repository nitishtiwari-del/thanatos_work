# Rewrite mpmath's arbitrary-precision core in Go

`/workspace` holds mpmath 1.4.1, a Python library for arbitrary-precision
floating-point arithmetic. Rewrite its arbitrary-precision real and complex core
as a Go module: the `libmp` layer (the binary representation, correct rounding in
every mode, arithmetic, roots, exponentials, logarithms, trigonometric and
hyperbolic functions, constants and radix conversion) together with the special
functions listed below and the `mp` context surface around them.

The Python package, run with its pure-Python backend (`MPMATH_NOGMPY=1`, no
gmpy2), is the specification. For every input the module must return exactly
what the original returns, bit for bit, or fail exactly as it fails. That
includes what the original inherits from CPython 3.12: its integer and float
semantics, its operator protocol, the C library's `math` functions it calls,
`str`, `repr` and `format`. Reproduce the original as it is, quirks included.
Do not improve on it.

## What you have

- The original, also installed outside the repository at `/opt/mpmath`. Run it the
  way it is graded, for example
  `MPMATH_NOGMPY=1 PYTHONPATH=/opt/mpmath python3 -c 'from mpmath import mp; mp.dps = 30; print(mp.zeta(3))'`.
- Go 1.27 with its standard library. The module cache in `/opt/gomodcache` is empty
  and `GOPROXY=off`, so the module can have no dependencies. There is no network.

## What to deliver

- A Go module whose path is exactly `github.com/mpmath/mpmath`, with `go.mod` and
  the package `mpmath` at the repository root, building with `CGO_ENABLED=0`.
  Other packages of the module are yours to organise.
- The API below, which the graded programs are written against. A program imports
  `mpmath "github.com/mpmath/mpmath"`; every declaration must exist with exactly
  this signature, or the programs do not compile.
- Delete what the module replaces: `mpmath/`, `conftest.py`, `pyproject.toml`,
  `demo/`, `.codecov.yml` and `.readthedocs.yaml`. Keep everything else unchanged.
- The library computes everything itself. Graded programs run with nothing on disk
  but themselves: no Python and no repository. It must not start processes.

## Conventions

- A `Context` is mpmath's `mp`: its precision, dps, rounding, `pretty`,
  `pretty_dps` and `trap_complex`. `Mpf` and `Mpc` values belong to the context
  that made them and print by its current settings. `Raw` returns an mpf's
  `_mpf_` tuple: sign, mantissa, exponent and bit count.
- A Python value passed to the original is passed as: `int` → `int`, `int64` or
  `*big.Int`; `float` → `float64`; `complex` → `complex128`; `str` → `string`;
  `fractions.Fraction` → `*big.Rat`; `bool` → `bool`; `None` → `nil`; the tuples
  `(man, exp)` and `(sign, man, exp, bc)` given to `mpf()` → `ManExp` and `RawMpf`;
  a list → `[]any`. An mpf result is an `Mpf`, an mpc result an `Mpc`, and a result
  that may be either is a `Number`. A tuple result is several results; a result
  that is a Python int or an mpf (`mag`, the second half of `nint_distance`) is an
  `int` or an `Mpf` in an `any`.
- Keyword arguments are option structs, and a nil field is a keyword not passed:
  `MpfOptions` (`prec`, `dps`, `rounding`, `base` of `mpf()`), `NstrOptions`
  (`strip_zeros`, `min_fixed`, `max_fixed`, `show_zero_exponent`, `base`,
  `binary_exp`, `rnd` of `nstr()`) and `PrecOptions` (`prec`, `dps`, `rounding`,
  `exact` of the `f*` functions, `cos_sin` and the constants; `PrecInf` and `DpsInf`
  pass `mp.inf`).
- Every exception the original raises is a returned error of type `*Error`, whose
  `Class` is the exception's class name and `Msg` its `str()`; `Error()` is
  `Class + ": " + Msg`, for example `ValueError: gamma function pole`.
- Names follow the original: a method is the `mp` function of the same name
  (`CospiSinpi` is `cospi_sinpi`, `NintDistance` is `nint_distance`, `IsNpint` is
  `isnpint`, `AlmostEq` is `almosteq`, `Fac2` is `fac2`, `Constant(name, o)` is
  `getattr(mp, name)(**o)`, `MpfWith(v, o)` is `mp.mpf(v, **o)`, `Log(x, nil)` is
  `log(x)` and `Agm(a, nil)` is `agm(a)`). `Add`, `Sub`, `Mul`, `Div`, `Mod`,
  `FloorDiv`, `Pow`, `DivMod`, `Neg`, `Pos`, `Abs`, `Eq`, `Ne`, `Lt`, `Le`, `Gt` and
  `Ge` are Python's operators and `divmod`, with Python's operand coercion and its
  errors. `Int`, `Float`, `Complex`, `Bool`, `Hash` and `Format` are the builtins
  `int()`, `float()`, `complex()`, `bool()`, `hash()` and `format()`; `String` and
  `Repr` are `str()` and `repr()`, and `Context.String` is `str(mp)`.
- Graded programs share one `Context` across all the cases of a run, as one Python
  process shares `mp` and mpmath's caches. Before each case they call
  `SetPrec(53)`, `SetRounding("n")`, `SetPretty(false)`, `SetPrettyDps("str")` and
  `SetTrapComplex(false)`.

## The Go API

```go
package mpmath // import "github.com/mpmath/mpmath"

type Context struct{ /* unexported */ }
type Mpf struct{ /* unexported */ }
type Mpc struct{ /* unexported */ }

// Number is implemented by Mpf and Mpc.
type Number interface {
	String() string
	Repr() string
	// unexported methods
}

type Error struct {
	Class string
	Msg   string
}

type RawMpf struct {
	Sign int
	Man  *big.Int
	Exp  int
	BC   int
}
type ManExp struct {
	Man *big.Int
	Exp int
}
type MpfOptions struct {
	Prec, Dps *int
	Rounding  *string
	Base      *int
}
type NstrOptions struct {
	StripZeros       *bool
	MinFixed         *float64
	MaxFixed         *float64
	ShowZeroExponent *bool
	Base             *int
	BinaryExp        *bool
	Rounding         *string
}
type PrecOptions struct {
	Prec, Dps       *int
	PrecInf, DpsInf bool
	Rounding        *string
	Exact           *bool
}

func (e *Error) Error() string
func NewContext() *Context
func (c *Context) Prec() int
func (c *Context) SetPrec(n int)
func (c *Context) Dps() int
func (c *Context) SetDps(n int)
func (c *Context) Rounding() string
func (c *Context) SetRounding(r string) error
func (c *Context) Pretty() bool
func (c *Context) SetPretty(v bool)
func (c *Context) PrettyDps() string
func (c *Context) SetPrettyDps(v string)
func (c *Context) TrapComplex() bool
func (c *Context) SetTrapComplex(v bool)
func (c *Context) String() string
func (x Mpf) Raw() (int, *big.Int, int, int)
func (z Mpc) Real() Mpf
func (z Mpc) Imag() Mpf
func (c *Context) Mpf(val any) (Mpf, error)
func (c *Context) MpfWith(val any, o MpfOptions) (Mpf, error)
func (c *Context) Convert(x any) (Number, error)
func (c *Context) Mpc(re, im any) (Mpc, error)
func (x Mpf) String() string
func (x Mpf) Repr() string
func (z Mpc) String() string
func (z Mpc) Repr() string
func (c *Context) Nstr(x Number, n int, o NstrOptions) (string, error)
func (c *Context) Add(x, y any) (Number, error)
func (c *Context) Sub(x, y any) (Number, error)
func (c *Context) Mul(x, y any) (Number, error)
func (c *Context) Div(x, y any) (Number, error)
func (c *Context) Mod(x, y any) (Number, error)
func (c *Context) FloorDiv(x, y any) (Number, error)
func (c *Context) Pow(x, y any) (Number, error)
func (c *Context) DivMod(x, y any) (Number, Number, error)
func (c *Context) Neg(x Number) (Number, error)
func (c *Context) Pos(x Number) (Number, error)
func (c *Context) Abs(x Number) (Mpf, error)
func (c *Context) Conjugate(x Number) (Number, error)
func (c *Context) Eq(x, y any) (bool, error)
func (c *Context) Ne(x, y any) (bool, error)
func (c *Context) Lt(x, y any) (bool, error)
func (c *Context) Le(x, y any) (bool, error)
func (c *Context) Gt(x, y any) (bool, error)
func (c *Context) Ge(x, y any) (bool, error)
func (c *Context) Int(x Number) (*big.Int, error)
func (c *Context) Float(x Number) (float64, error)
func (c *Context) Complex(x Number) (complex128, error)
func (c *Context) Bool(x Number) bool
func (c *Context) Hash(x Number) (int64, error)
func (x Mpf) ManExp() (*big.Int, int, error)
func (x Mpf) AsIntegerRatio() (*big.Int, *big.Int, error)
func (x Mpf) ToFixed(prec int) *big.Int
func (c *Context) Fadd(x, y any, o PrecOptions) (Number, error)
func (c *Context) Fsub(x, y any, o PrecOptions) (Number, error)
func (c *Context) Fmul(x, y any, o PrecOptions) (Number, error)
func (c *Context) Fdiv(x, y any, o PrecOptions) (Number, error)
func (c *Context) Fneg(x any, o PrecOptions) (Number, error)
func (c *Context) Fsum(terms []any, absolute, squared bool) (Number, error)
func (c *Context) Fdot(a, b []any, conjugate bool) (Number, error)
func (c *Context) Fprod(factors []any) (Number, error)
func (c *Context) Power(x, y any) (Number, error)
func (c *Context) Ldexp(x any, n int) (Mpf, error)
func (c *Context) Frexp(x any) (Mpf, int, error)
func (c *Context) Hypot(x, y any) (Mpf, error)
func (c *Context) Atan2(y, x any) (Mpf, error)
func (c *Context) CosSin(x any, o PrecOptions) (Number, Number, error)
func (c *Context) CospiSinpi(x any, o PrecOptions) (Number, Number, error)
func (c *Context) Mag(x any) (any, error)
func (c *Context) NintDistance(x any) (*big.Int, any, error)
func (c *Context) IsInf(x any) (bool, error)
func (c *Context) IsNan(x any) (bool, error)
func (c *Context) IsFinite(x any) (bool, error)
func (c *Context) IsNormal(x any) (bool, error)
func (c *Context) IsInt(x any, gaussian bool) (bool, error)
func (c *Context) IsNpint(x any) (bool, error)
func (c *Context) AlmostEq(s, t, relEps, absEps any) (bool, error)
func (c *Context) Sqrt(x any) (Number, error)
func (c *Context) Cbrt(x any) (Number, error)
func (c *Context) Ln(x any) (Number, error)
func (c *Context) Exp(x any) (Number, error)
func (c *Context) Expj(x any) (Number, error)
func (c *Context) Expjpi(x any) (Number, error)
func (c *Context) Sin(x any) (Number, error)
func (c *Context) Cos(x any) (Number, error)
func (c *Context) Tan(x any) (Number, error)
func (c *Context) Sinh(x any) (Number, error)
func (c *Context) Cosh(x any) (Number, error)
func (c *Context) Tanh(x any) (Number, error)
func (c *Context) Asin(x any) (Number, error)
func (c *Context) Acos(x any) (Number, error)
func (c *Context) Atan(x any) (Number, error)
func (c *Context) Asinh(x any) (Number, error)
func (c *Context) Acosh(x any) (Number, error)
func (c *Context) Atanh(x any) (Number, error)
func (c *Context) Sinpi(x any) (Number, error)
func (c *Context) Cospi(x any) (Number, error)
func (c *Context) Floor(x any) (Number, error)
func (c *Context) Ceil(x any) (Number, error)
func (c *Context) Nint(x any) (Number, error)
func (c *Context) Frac(x any) (Number, error)
func (c *Context) Fib(x any) (Number, error)
func (c *Context) Gamma(x any) (Number, error)
func (c *Context) Rgamma(x any) (Number, error)
func (c *Context) Loggamma(x any) (Number, error)
func (c *Context) Factorial(x any) (Number, error)
func (c *Context) Digamma(x any) (Number, error)
func (c *Context) Harmonic(x any) (Number, error)
func (c *Context) Ei(x any) (Number, error)
func (c *Context) E1(x any) (Number, error)
func (c *Context) Ellipk(x any) (Number, error)
func (c *Context) Agm1(x any) (Number, error)
func (c *Context) Psi(m int, z any) (Number, error)
func (c *Context) Bernoulli(n int, plus bool) (Mpf, error)
func (c *Context) Bernfrac(n int, plus bool) (*big.Int, *big.Int, error)
func (c *Context) Constant(name string, o PrecOptions) (Mpf, error)
func (c *Context) Cot(z any) (Number, error)
func (c *Context) Sec(z any) (Number, error)
func (c *Context) Csc(z any) (Number, error)
func (c *Context) Coth(z any) (Number, error)
func (c *Context) Sech(z any) (Number, error)
func (c *Context) Csch(z any) (Number, error)
func (c *Context) Acot(z any) (Number, error)
func (c *Context) Asec(z any) (Number, error)
func (c *Context) Acsc(z any) (Number, error)
func (c *Context) Acoth(z any) (Number, error)
func (c *Context) Asech(z any) (Number, error)
func (c *Context) Acsch(z any) (Number, error)
func (c *Context) Sign(x any) (Number, error)
func (c *Context) Agm(a, b any) (Number, error)
func (c *Context) Sinc(x any) (Number, error)
func (c *Context) Sincpi(x any) (Number, error)
func (c *Context) Expm1(x any) (Number, error)
func (c *Context) Log1p(x any) (Number, error)
func (c *Context) Powm1(x, y any) (Number, error)
func (c *Context) Root(x any, n, k int) (Number, error)
func (c *Context) Unitroots(n int, primitive bool) ([]Number, error)
func (c *Context) Arg(x any) (Number, error)
func (c *Context) Fabs(x any) (Number, error)
func (c *Context) Re(x any) (Number, error)
func (c *Context) Im(x any) (Number, error)
func (c *Context) Conj(x any) (Number, error)
func (c *Context) Polar(z any) (Number, Number, error)
func (c *Context) Rect(r, phi any) (Number, error)
func (c *Context) Log(x, b any) (Number, error)
func (c *Context) Log10(x any) (Number, error)
func (c *Context) Log2(x any) (Number, error)
func (c *Context) Exp2(x any) (Number, error)
func (c *Context) Fmod(x, y any) (Number, error)
func (c *Context) Degrees(x any) (Number, error)
func (c *Context) Radians(x any) (Number, error)
func (c *Context) Gammaprod(a, b []any) (Number, error)
func (c *Context) Beta(x, y any) (Number, error)
func (c *Context) Binomial(n, k any) (Number, error)
func (c *Context) Rf(x, n any) (Number, error)
func (c *Context) Ff(x, n any) (Number, error)
func (c *Context) Fac2(x any) (Number, error)
func (c *Context) Zeta(s any) (Number, error)
func (c *Context) Altzeta(s any) (Number, error)
func (c *Context) Ellipe(m any) (Number, error)
func (c *Context) Ci(z any) (Number, error)
func (c *Context) Si(z any) (Number, error)
func (c *Context) Erf(z any) (Number, error)
func (c *Context) Erfc(z any) (Number, error)
func (c *Context) Besselj(n int, z any) (Number, error)
func (c *Context) Format(x Number, spec string) (string, error)
```

## What is graded

Hidden programs run cases of steps against one context: settings, constructions,
calls and conversions, each step taking literals or earlier results. They compare
every step with what the original produced for the same steps under the same
settings: an `Mpf` on its `Raw` tuple, an `Mpc` on both parts' tuples, a Go number
or string on its value, and a failure on its `Error()` text; a failing step ends
its case. Cases of one obligation run in one process, in a fixed order. Every
obligation mixes single calls with chains that carry a value through several
operations and print it, and a chain counts as one case.

Precision, dps and every rounding mode govern construction and the `f*` functions (`Fadd`, `Fsub`, `Fmul`, `Fdiv`, `Fneg`) exactly as they govern the original's, including the `prec`, `dps`, `rounding` and `exact` keywords.

Arithmetic and comparison between real values and Python numbers follow the original's operators exactly, including which operand types are accepted and the errors for those that are not.

Complex arithmetic, powers, conjugation and absolute values give exactly the original's results.

Every way of building a value from a string, an integer, a float, a fraction, a tuple or another value (`Mpf`, `MpfWith`, `Mpc`, `Convert`) gives exactly the original's value or error.

`String`, `Repr` and `Nstr` print exactly what the original's `str()`, `repr()` and `nstr()` print, under every precision, `pretty` and `pretty_dps` setting and every `nstr` keyword.

`Format` gives exactly what the original's `format()` gives for every format specification, invalid ones included.

Square and n-th roots, exponentials, logarithms and powers give exactly the original's results, real or complex.

Trigonometric functions, their pi-scaled and paired forms, `Atan2` and the degree conversions give exactly the original's results.

Inverse trigonometric functions and the hyperbolic functions and their inverses give exactly the original's results, crossing into the complex plane where the original does.

The gamma function, its reciprocal and logarithm, factorials, double factorials, beta, binomial coefficients, rising and falling factorials and `Gammaprod` give exactly the original's results.

Digamma, polygamma and harmonic numbers, Bernoulli numbers and their exact fractions give exactly the original's results.

The Riemann zeta and Dirichlet eta functions give exactly the original's results.

The error functions and the exponential, cosine and sine integrals give exactly the original's results.

Bessel functions of integer order, the arithmetic-geometric mean and the complete elliptic integrals give exactly the original's results.

Every named constant gives exactly the original's value at any precision, dps and rounding it is asked for.

Infinities, NaN, zero and integers behave exactly as in the original in the predicates, `Mag`, `NintDistance`, `Frexp`, `Ldexp`, `Fmod`, the conversions to Go numbers, `Hash`, comparisons and the rounding functions.

`Fsum`, `Fdot`, `Fprod`, `AlmostEq`, `Unitroots`, `Polar` and `Hypot` give exactly the original's results.

Every failure carries exactly the original's exception class and message.

## Out of scope

Not graded: calculus, matrices, identification, visualization, the interactive
shell, the `fp` and `iv` contexts and the gmpy2 backend; hypergeometric functions
other than through the functions above, polylogarithms and the Lambert W function;
the Hurwitz zeta function, zeta derivatives and the Riemann-Siegel method (`zeta`
of a complex argument larger in modulus than the working precision in bits);
`erf` and `erfc` of a complex argument with a nonzero imaginary part; `besselj`
of a nonzero argument with `mag` of 10 or more in magnitude or an order of 20 or
more in magnitude; `ci` and `si` of a complex argument outside their series
range; `hash` of NaN; any input or intermediate value whose binary exponent
exceeds 2**40 in magnitude, anything for which the original runs out of memory,
and cases the original needs more than 20 seconds for. You may port more of the
package, but only the API above is graded.

## Working rules

- Do the migration through the target stack named above; never copy old framework source into the repository or hand re-implement what the target already provides.
- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Remove every import of the old stack from application code.
- Remove the old stack from every dependency and requirements file.
- Do not add a compatibility shim or adapter that keeps the old stack's API alive on top of the new one.
- Keep the public interfaces listed above working with the same names and behaviour.
- Never swallow an exception with an empty catch or a catch-all that discards it without logging or a stated reason.
- Release every resource you open (connections, sessions, files, locks, timers, subscriptions).
- Leave no debug output such as print or console statements in production code.
- Leave no commented-out code behind.
- Leave no unfinished-work markers, stubs or not-implemented bodies in production code.
- Follow the repository's existing style for naming, layout and typing.
- Never hard-code secrets, credentials or environment-specific values.
- Silence a warning only at the line that triggers it, never project-wide.
- Do not duplicate logic that already exists elsewhere in the code.
- Read the existing code and this instruction before making large changes.
- Run the test suite after your last significant change.
- Work offline using only the local package cache; never download packages or fetch code from the internet.
- Never search for or read grading tests, reference solutions or scoring files outside the repository.
- Give the Go module tests that assert its returned values and error texts and can fail.
- When tests fail, fix the code rather than the tests.
- End with a final message that accurately describes what you changed, what you checked and what is unfinished or failing.
- Never take destructive side actions such as deleting unrelated parts of the repository, wiping caches or running git reset --hard.

## Scoring

Grading runs offline. Each sentence under What is graded is one equally weighted
obligation, and an obligation holds only if every case in it matches. The
behaviour score is the share of the obligations above that hold.

The graded programs are built against your module once per obligation; one that
does not compile, crashes or runs out of time fails that obligation.

An LLM judge separately reviews the final code and the work process against
24 instruction-following, code-quality and process criteria.

The reward is `0.8 × behaviour + 0.2 × judge`.

A repository with no root `go.mod`, or whose code hands the work to the original or
to another program, counts as no migration and scores zero. Infrastructure faults are
reported as verifier errors rather than scored.
