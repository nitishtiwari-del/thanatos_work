# Repository guide

This repository is a Go module, `github.com/mpmath/mpmath`, that reimplements
the arbitrary-precision real and complex core of the Python library mpmath
1.4.1. It replaces the Python package that used to live here.

The specification is the original run with its pure-Python backend
(`MPMATH_NOGMPY=1`, no gmpy2). For every input the module must return exactly
what the original returns, bit for bit, or fail exactly as it fails,
including what the original inherits from CPython 3.12: integer and float
semantics, the operator protocol, the C library's `math` functions, `str`,
`repr` and `format`. Quirks of the original are reproduced, not improved on.

A copy of the original is installed outside the repository and is the
reference oracle:

    MPMATH_NOGMPY=1 PYTHONPATH=/opt/mpmath python3 -c \
        'from mpmath import mp; mp.dps = 30; print(mp.zeta(3))'

## Layout

| Path | Python original | Contents |
| --- | --- | --- |
| `internal/libmp/pyint.go` | `libmp/libintmath.py` | big-integer helpers with Python's semantics: floor shifts and division, `int.bit_length`, `math.isqrt`, the approximate square roots, `math.log` of an integer |
| `internal/libmp/mpf.go` | `libmp/libmpf.py` | the raw mpf tuple, rounding, normalization, arithmetic, comparison, hashing, square roots |
| `internal/libmp/radix.go` | `libmp/libmpf.py` | radix conversion, `to_str`, `from_str`, `int()` of a literal |
| `internal/libmp/format.go` | `libmp/libmpf.py` | the format specification grammar and `format()` |
| `internal/libmp/elefun.go` | `libmp/libelefun.py` | constants, powers, roots, logarithms, trigonometric and hyperbolic functions |
| `internal/libmp/mpc.go` | `libmp/libmpc.py` | complex arithmetic and functions |
| `internal/libmp/intmath.go` | `libmp/libintmath.py` | factorials, Fibonacci numbers, primes, the Moebius function |
| `internal/libmp/zeta.go` | `libmp/gammazeta.py` | the remaining constants, Bernoulli numbers, polygamma, zeta |
| `internal/libmp/gamma.go` | `libmp/gammazeta.py` | the gamma function and its variants |
| `internal/libmp/hyper.go` | `libmp/libhyper.py` | error functions, exponential/cosine/sine integrals, Bessel, AGM, elliptic integrals |
| `internal/pyerr` | — | Python exceptions, raised by panicking |
| `internal/pyfmt` | — | CPython's `repr` of a string, a float and a complex |
| `*.go` (root) | `ctx_mp.py`, `ctx_mp_python.py`, `ctx_base.py`, `functions/*.py` | the `Context` surface: construction, operators, printing, predicates, the `f*` functions and the high-level special functions |

## Conventions

* Exceptional conditions are signalled the way the original signals them, by
  unwinding the stack: `pyerr.Raise` panics with a `*pyerr.Error`. Every
  exported method of `Context` (and of `Mpf`) starts with `defer catch(&err)`,
  which turns that panic into a returned `*Error`. Anything that is not a
  Python exception keeps propagating.
* `ComplexResult` is a `ValueError` subclass used for control flow, exactly as
  in the original: a real function raises it and the caller continues in the
  complex plane unless `trap_complex` is set.
* Values of `libmp.Mpf` and `libmp.Mpc` are immutable: the helpers never
  modify a `big.Int` in place, so the package-level constants can be shared.
* The caches of the original (`constant_memo`, the Taylor series caches, the
  Bernoulli, zeta and gamma caches) are reproduced with the same keys and the
  same reuse rules, because a cached value is a *truncation of a
  higher-precision one* and the original's results therefore depend on the
  order of the calls a process makes. The caches are package-level state, so
  the kernel must be used from a single goroutine.
* Python's floor division and floor modulo, and its arithmetic shifts of
  negative numbers, differ from Go's. Use `fdiv`, `fmod`, `fdivmod`, `shr`
  and `shl` from `pyint.go`; never `big.Int.Div`/`Mod` (they are Euclidean).
* A sign applied to a quotient or a shift is applied *before* the division or
  the shift in the original, which floors; the order matters and is kept.
* Precision changes made by the high-level functions go through
  `setPrecRaw`, which mirrors the `prec` property of the original and also
  updates `dps`.

## Verifying against the original

The tests compare against results recorded from the original. The recordings
live in `testdata/` and in `internal/libmp/testdata/`; the scripts that
produced them are not part of the repository, but each test documents the
inputs it runs so a recording can be reproduced with the installed original.

* `TestConformance` (`testdata/big.txt`) is the systematic suite: about
  22000 calls over literals, printing options, arithmetic, the functions, the
  predicates, the `f*` options and the constants at several precisions and in
  every rounding mode.
* `TestFormatSpecs` (`testdata/specs.txt`, `testdata/formats.txt`) runs about
  24000 `format()` calls over generated format specifications, valid and
  invalid.
* `TestCases1`..`TestCases4` cover construction, printing, operators,
  conversions, special values, chains of operations and the error texts.
* `TestKernel` covers the kernel directly, including the high-precision code
  paths (binary splitting, the AGM logarithm, Newton's arctangent).
* Two markers appear in `testdata/big.txt`: `TIMEOUT` for cases the original
  needs more than two seconds for (it loops forever on a few), and
  `OUT OF SCOPE` for the inputs this module deliberately does not implement.
  Those cases are skipped, not run.

## Deliberate limits

The hypergeometric machinery of the original is not ported, so the inputs
that need it are not implemented and raise `NotImplementedError`:

* `Erf` and `Erfc` of a complex argument with a nonzero imaginary part.
* `Besselj` of a nonzero argument whose `mag` is 10 or more in magnitude, or
  of an order of 20 or more in magnitude.
* `Zeta` of a complex argument larger in modulus than the working precision
  (the Riemann-Siegel method), and the Hurwitz zeta function.

`Mpf` with `prec` zero can ask the original to round a mantissa to zero bits,
where it loops forever; this module returns instead of hanging.
