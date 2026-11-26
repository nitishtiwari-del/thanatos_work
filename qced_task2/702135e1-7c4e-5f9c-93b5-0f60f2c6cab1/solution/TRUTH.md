# TRUTH — mpmath Python → Go

## Reference

- Base: `mpmath/mpmath` tag 1.4.1 = `c1131e2d64abcbb57728ca8a499c920c0c69e67f` (BSD-3-Clause).
- Reference: one commit "Migrated this repo from Python to Go" on top of the base, the tip of
  `Zahgon/mpmath` `master` since 2026-10-29 (that `master` had been an unchanged copy of upstream
  `master`, `8e67af565cd14a4a8728a7a0879347f6778399e4`, which does not contain the base). It deletes
  `mpmath/`, `conftest.py`, `pyproject.toml`, `demo/`, `.codecov.yml` and `.readthedocs.yaml`
  and adds the Go module `github.com/mpmath/mpmath`: package `mpmath` (context, operator
  protocol, helpers, elementary and special-function wrappers, CPython float `repr`) and
  `internal/libmp`, a line-by-line port of `libintmath`, `libmpf`, `libelefun`, `libmpc`,
  `gammazeta` and `libhyper` (11,349 lines of Go in all, no dependencies). `go vet`, `gofmt`
  and `go test ./...` are clean.
- Floor: the original with the pure-Python backend (`MPMATH_NOGMPY=1`, no gmpy2 in the image)
  on CPython 3.12 (`python:3.12-bookworm@sha256:14a4933e…`).

## How the floor was built

`gen/make_corpus.py` (seed `mpmath-1.4.1`) writes 140 candidate cases per group; odd-numbered
cases are composite chains. `gen/build_floor.py` records the original twice on arm64 and once on
amd64 (emulated), runs the gold on arm64 and amd64 in `golang:1.27-bookworm@sha256:972b4110…`,
and keeps a case only when all five agree, after a Python-only pass drops cases that time out
(20 s), run out of memory (3 GiB address-space cap) or reach binary exponents beyond 2**40.
Cases of one group share a process, so the kept corpus is recorded again until a round drops
nothing. Result: 2,520 candidates → 2,494 after round 0 (24 exponent, 2 timeout/memory) →
2,491 after round 1 (3 gold differs: out-of-scope Hurwitz zeta and complex Ci/Si fallbacks) →
stable in round 2. No case differed between the two Python recordings or between arm64 and
amd64. 18 groups, 130–140 cases each, 1,235 composite.

`-rewardkit-2` keeps every one of those rows byte for byte and appends `gen/make_hard.py`'s seeded
streams (seed `mpmath-1.4.1-hard`, ids `<group>/hNNN`, after each group's existing cases) to six
obligations, each sweeping a surface its sentence names: `parse` (fraction, ratio and malformed
strings), `erf_ei` (the largest, smallest and far-out arguments), `format_spec` (specifications
whose precision rounds digits away, real and complex), `special_values` (`Hash` of complex values),
`powers_logs` (cube and n-th roots of negative reals at 150–640 bits under every rounding) and
`bessel_elliptic` (`agm1`, `agm`, `ellipk`, `ellipe` next to 1 at every precision and rounding).
The same `gen/build_floor.py` filter recorded the 4,141 candidates: round 0 dropped 35 for
exponents beyond 2**40 and round 1 dropped nothing, leaving 4,106 cases (parse 340, erf_ei 300,
format_spec 390, special_values 390, powers_logs 488, bessel_elliptic 540, the other twelve
unchanged). No case was kept or dropped by how any port answers it.

## Implicit behaviour the port must rebuild (why each group is hard)

| Group | Why a careful port still misses it |
|---|---|
| rounding | `normalize`'s asserts, `round_fast` defaults buried in every helper, `exact=True` and `prec=inf` paths of `_parse_prec` |
| arith_real | CPython's operator protocol: reflected methods mpmath lacks (`__rfloordiv__`), `str`/sequence errors, `RecursionError` for complex `%` |
| arith_complex | `mpc_pow_int` exact path vs log/exp path, `mpc_nthroot` seeded from CPython's `complex ** float` (glibc `pow`, `atan2`, `hypot`) |
| parse | `int(text, base)` semantics (underscores, Unicode digits, `0x` prefixes per base), `get_complex` regex fallback, error reprs |
| str_repr | `to_str` truncate-then-round double rounding, `repr_dps`, pretty modes, `nstr` keywords incl. binary/hex output |
| format_spec | the format-spec regex with backtracking fill/align, `round_digits` called with a tuple as its sign argument |
| powers_logs | cached Taylor/AGM switch points, `nthroot_fixed` seeded with glibc `pow`, Go `math.Pow` is ulps off |
| trig | `cos_sin_cache`, `mod_pi2` cancellation loop, pi memo history |
| inverse_hyperbolic | Hull–Fairgrieve–Tang complex `acos_asin` crossovers, `atan_newton` seeded with glibc `atan` |
| gamma | Taylor coefficient cache reused in dict insertion order, Stirling with FMA-sensitive float branch cut |
| polygamma | Bernoulli cache keyed by rounded precision, `bernoulli_size` from `math.log` |
| zeta | Borwein coefficients, Euler-product shortcut from `2.0**m`, pre-Hurwitz shortcuts |
| erf_ei | asymptotic/Taylor switch thresholds, `UnboundLocalError` in complex Ci/Si |
| bessel_elliptic | fixed-point Bessel precision bookkeeping, `ellipe` evaluated at prec+10 (`defun_wrapped`) |
| constants | `constant_memo` truncation of the highest precision computed so far |
| special_values | `mag`, `nint_distance`, CPython's numeric `hash`, nan ordering |
| sums_products | `mpf_sum` cut-offs, `fdot` conjugation, `unitroots` |
| errors | exact CPython 3.12 messages (`integer modulo by zero`, int() literal reprs) |

## Prediction

0.25–0.40, unmeasured: the elementary core ports nearly line by line, so a strong run may pass
parse, rounding, constants and sums; the hidden-depth groups (formatting, operator protocol,
glibc-seeded paths, cache history, special functions) are where points go.

## Deliverables

| ID | Deliverable | Graded by |
|---|---|---|
| D1 | precision, dps, rounding modes and the f* functions match the Python original bit for bit | test group `rounding` |
| D2 | real arithmetic and comparisons follow the original's operator protocol exactly, errors included | test group `arith_real` |
| D3 | complex arithmetic, powers, conjugation and abs match the Python original bit for bit | test group `arith_complex` |
| D4 | mpf()/mpc()/convert() from every input type match the Python original's value or error | test group `parse` |
| D5 | str(), repr() and nstr() match the Python original under every setting and keyword | test group `str_repr` |
| D6 | format() matches the Python original for every format specification | test group `format_spec` |
| D7 | roots, exp, logarithms and powers match the Python original bit for bit | test group `powers_logs` |
| D8 | trigonometric functions, sinpi/cospi, cos_sin, atan2 and degree conversions match the original | test group `trig` |
| D9 | inverse trigonometric and (inverse) hyperbolic functions match the Python original | test group `inverse_hyperbolic` |
| D10 | gamma family, factorials, beta, binomial, rf/ff and gammaprod match the Python original | test group `gamma` |
| D11 | digamma, psi, harmonic, bernoulli and bernfrac match the Python original | test group `polygamma` |
| D12 | zeta and altzeta match the Python original bit for bit | test group `zeta` |
| D13 | erf, erfc, ei, e1, ci and si match the Python original bit for bit | test group `erf_ei` |
| D14 | besselj (integer order), agm and ellipk/ellipe match the Python original | test group `bessel_elliptic` |
| D15 | named constants match the Python original at every precision, dps and rounding | test group `constants` |
| D16 | inf/nan/zero/integer handling, predicates, mag, frexp/ldexp, conversions and hash match | test group `special_values` |
| D17 | fsum, fdot, fprod, almosteq, unitroots, polar and hypot match the Python original | test group `sums_products` |
| D18 | every failure carries the Python original's exception class and message | test group `errors` |
