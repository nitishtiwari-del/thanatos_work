/*
Copyright 2009 The Go Authors. All rights reserved.
Use of this source code is governed by a BSD-style
license that can be found in the Go LICENSE file.

The original C code, the long comment, and the constants below are from
FreeBSD's /usr/src/lib/msun/src/e_pow.c, e_exp.c and e_log.c and came with
this notice:

    ====================================================
    Copyright (C) 2004 by Sun Microsystems, Inc. All rights reserved.

    Developed at SunPro, a Sun Microsystems, Inc. business.
    Permission to use, copy, modify, and distribute this
    software is freely granted, provided that this notice
    is preserved.
    ====================================================
*/

//! The floating point functions that the original implementation takes from
//! the Go standard library, which implements them itself rather than using the
//! platform's libm.  They are ported here so that results agree bit for bit.
//!
//! The constants are written exactly as in the original, including the digits
//! beyond the precision of a double and the ones that duplicate constants of
//! the standard library.
#![allow(clippy::approx_constant, clippy::excessive_precision)]

const SHIFT: u32 = 52;
const MASK: u64 = 0x7ff;
const BIAS: i32 = 1023;
const SMALLEST_NORMAL: f64 = 2.2250738585072014e-308; // 2**-1022
const SQRT2: f64 = 1.41421356237309504880168872420969808;

fn normalize(x: f64) -> (f64, i32) {
    if x.abs() < SMALLEST_NORMAL {
        return (x * (1u64 << 52) as f64, -52);
    }
    (x, 0)
}

/// Breaks a float into a normalized fraction and an integral power of two,
/// like Go's `math.Frexp`.
pub fn frexp(f: f64) -> (f64, i32) {
    if f == 0.0 || f.is_infinite() || f.is_nan() {
        return (f, 0);
    }
    let (f, mut exp) = normalize(f);
    let mut x = f.to_bits();
    exp += ((x >> SHIFT) & MASK) as i32 - BIAS + 1;
    x &= !(MASK << SHIFT);
    x |= ((-1 + BIAS) as u64) << SHIFT;
    (f64::from_bits(x), exp)
}

/// `frac * 2**exp`, like Go's `math.Ldexp`.
pub fn ldexp(frac: f64, exp: i32) -> f64 {
    if frac == 0.0 || frac.is_infinite() || frac.is_nan() {
        return frac;
    }
    let (frac, e) = normalize(frac);
    let mut exp = exp + e;
    let mut x = frac.to_bits();
    exp += ((x >> SHIFT) & MASK) as i32 - BIAS;
    if exp < -1075 {
        // Underflow.
        return if frac < 0.0 { -0.0 } else { 0.0 };
    }
    if exp > 1023 {
        // Overflow.
        return if frac < 0.0 {
            f64::NEG_INFINITY
        } else {
            f64::INFINITY
        };
    }
    let mut m = 1.0;
    if exp < -1022 {
        // Denormal.
        exp += 53;
        m = 1.0 / (1u64 << 53) as f64; // 2**-53
    }
    x &= !(MASK << SHIFT);
    x |= ((exp + BIAS) as u64) << SHIFT;
    m * f64::from_bits(x)
}

/// Splits a float into its integer and fractional parts, like Go's
/// `math.Modf`.
pub fn modf(f: f64) -> (f64, f64) {
    if f < 1.0 {
        if f < 0.0 {
            let (int, frac) = modf(-f);
            return (-int, -frac);
        }
        if f == 0.0 {
            // Return -0, -0 when f == -0.
            return (f, f);
        }
        return (0.0, f);
    }

    let mut x = f.to_bits();
    let e = ((x >> SHIFT) & MASK) as i64 - BIAS as i64;

    // Keep the top 12+e bits, the integer part; clear the rest.
    if e < 64 - 12 {
        x &= !((1u64 << (64 - 12 - e)) - 1);
    }
    let int = f64::from_bits(x);
    (int, f - int)
}

/// The base-e exponential of x, like Go's `math.Exp`.
pub fn exp(x: f64) -> f64 {
    const LN2_HI: f64 = 6.93147180369123816490e-01;
    const LN2_LO: f64 = 1.90821492927058770002e-10;
    const LOG2E: f64 = 1.44269504088896338700e+00;

    const OVERFLOW: f64 = 7.09782712893383973096e+02;
    const UNDERFLOW: f64 = -7.45133219101941108420e+02;
    const NEAR_ZERO: f64 = 1.0 / (1u64 << 28) as f64; // 2**-28

    // Special cases.
    if x.is_nan() || x == f64::INFINITY {
        return x;
    }
    if x == f64::NEG_INFINITY {
        return 0.0;
    }
    if x > OVERFLOW {
        return f64::INFINITY;
    }
    if x < UNDERFLOW {
        return 0.0;
    }
    if -NEAR_ZERO < x && x < NEAR_ZERO {
        return 1.0 + x;
    }

    // Reduce; computed as r = hi - lo for extra precision.
    let k = if x < 0.0 {
        (LOG2E * x - 0.5) as i32
    } else {
        (LOG2E * x + 0.5) as i32
    };
    let hi = x - f64::from(k) * LN2_HI;
    let lo = f64::from(k) * LN2_LO;

    exp_multi(hi, lo, k)
}

/// `exp(hi - lo) * 2**k`.
fn exp_multi(hi: f64, lo: f64, k: i32) -> f64 {
    const P1: f64 = 1.66666666666666657415e-01;
    const P2: f64 = -2.77777777770155933842e-03;
    const P3: f64 = 6.61375632143793436117e-05;
    const P4: f64 = -1.65339022054652515390e-06;
    const P5: f64 = 4.13813679705723846039e-08;

    let r = hi - lo;
    let t = r * r;
    let c = r - t * (P1 + t * (P2 + t * (P3 + t * (P4 + t * P5))));
    let y = 1.0 - ((lo - (r * c) / (2.0 - c)) - hi);
    ldexp(y, k)
}

/// The natural logarithm of x, like Go's `math.Log`.
pub fn log(x: f64) -> f64 {
    const LN2_HI: f64 = 6.93147180369123816490e-01;
    const LN2_LO: f64 = 1.90821492927058770002e-10;
    const L1: f64 = 6.666666666666735130e-01;
    const L2: f64 = 3.999999999940941908e-01;
    const L3: f64 = 2.857142874366239149e-01;
    const L4: f64 = 2.222219843214978396e-01;
    const L5: f64 = 1.818357216161805012e-01;
    const L6: f64 = 1.531383769920937332e-01;
    const L7: f64 = 1.479819860511658591e-01;

    // Special cases.
    if x.is_nan() || x == f64::INFINITY {
        return x;
    }
    if x < 0.0 {
        return f64::NAN;
    }
    if x == 0.0 {
        return f64::NEG_INFINITY;
    }

    // Reduce.
    let (mut f1, mut ki) = frexp(x);
    if f1 < SQRT2 / 2.0 {
        f1 *= 2.0;
        ki -= 1;
    }
    let f = f1 - 1.0;
    let k = f64::from(ki);

    // Compute.
    let s = f / (2.0 + f);
    let s2 = s * s;
    let s4 = s2 * s2;
    let t1 = s2 * (L1 + s4 * (L3 + s4 * (L5 + s4 * L7)));
    let t2 = s4 * (L2 + s4 * (L4 + s4 * L6));
    let r = t1 + t2;
    let hfsq = 0.5 * f * f;
    k * LN2_HI - ((hfsq - (s * (hfsq + r) + k * LN2_LO)) - f)
}

/// Converts a float to an `i64` like Go does on amd64, where values that are
/// out of range (including NaN) yield the "indefinite integer value".
pub fn float_to_i64(value: f64) -> i64 {
    if value.is_nan() || value < i64::MIN as f64 || value >= -(i64::MIN as f64) {
        return i64::MIN;
    }
    value as i64
}

/// Converts a float to an `i32` like Go does on amd64, where values that are
/// out of range (including NaN) yield the "indefinite integer value".
pub fn float_to_i32(value: f64) -> i32 {
    if value.is_nan() || value < i32::MIN as f64 || value >= -(i32::MIN as f64) {
        return i32::MIN;
    }
    value as i32
}

fn is_odd_int(x: f64) -> bool {
    if x.abs() >= (1u64 << 53) as f64 {
        // 1 << 53 is the largest exact integer in the float64 format.
        // Any number outside this range will be truncated before the
        // calculation and result in a even number.  Returning false ensures
        // that the result is not mistakenly reported as odd.
        return false;
    }
    let (xi, xf) = modf(x);
    xf == 0.0 && (xi as i64) & 1 == 1
}

/// `x**y`, the base-x exponential of y, like Go's `math.Pow`.
pub fn pow(x: f64, y: f64) -> f64 {
    if y == 0.0 || x == 1.0 {
        return 1.0;
    }
    if y == 1.0 {
        return x;
    }
    if x.is_nan() || y.is_nan() {
        return f64::NAN;
    }
    if x == 0.0 {
        if y < 0.0 {
            if x.is_sign_negative() && is_odd_int(y) {
                return f64::NEG_INFINITY;
            }
            return f64::INFINITY;
        }
        // y > 0
        if x.is_sign_negative() && is_odd_int(y) {
            return x;
        }
        return 0.0;
    }
    if y.is_infinite() {
        if x == -1.0 {
            return 1.0;
        }
        if (x.abs() < 1.0) == (y == f64::INFINITY) {
            return 0.0;
        }
        return f64::INFINITY;
    }
    if x.is_infinite() {
        if x == f64::NEG_INFINITY {
            return pow(1.0 / x, -y); // pow(-0, -y)
        }
        if y < 0.0 {
            return 0.0;
        }
        return f64::INFINITY;
    }
    if y == 0.5 {
        return x.sqrt();
    }
    if y == -0.5 {
        return 1.0 / x.sqrt();
    }

    let (mut yi, mut yf) = modf(y.abs());
    if yf != 0.0 && x < 0.0 {
        return f64::NAN;
    }
    if yi >= (1u64 << 63) as f64 {
        // yi is a large even int that will lead to overflow (or underflow to
        // 0) for all x except -1 (x == 1 was handled earlier).
        if x == -1.0 {
            return 1.0;
        }
        if (x.abs() < 1.0) == (y > 0.0) {
            return 0.0;
        }
        return f64::INFINITY;
    }

    // ans = a1 * 2**ae (= 1 for now).
    let mut a1 = 1.0;
    let mut ae = 0i32;

    // ans *= x**yf
    if yf != 0.0 {
        if yf > 0.5 {
            yf -= 1.0;
            yi += 1.0;
        }
        a1 = exp(yf * log(x));
    }

    // ans *= x**yi by repeated squaring - each loop halves yi and squares x1.
    let (mut x1, mut xe) = frexp(x);
    let mut i = yi as i64;
    while i != 0 {
        if !(-(1 << 12)..=(1 << 12)).contains(&xe) {
            // Catastrophic under/overflow; the result is 0 or Inf, which the
            // scaling below produces from the exponent alone.
            ae += xe;
            break;
        }
        if i & 1 == 1 {
            a1 *= x1;
            ae += xe;
        }
        x1 *= x1;
        xe <<= 1;
        if x1 < 0.5 {
            x1 += x1;
            xe -= 1;
        }
        i >>= 1;
    }

    // ans *= a1 * 2**ae
    if y < 0.0 {
        a1 = 1.0 / a1;
        ae = -ae;
    }
    ldexp(a1, ae)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn frexp_and_ldexp_round_trip() {
        for value in [1.0, 0.5, -3.25, 1e300, 1e-300, 5e-324] {
            let (frac, exp) = frexp(value);
            assert!((0.5..1.0).contains(&frac.abs()), "fraction of {}", value);
            assert_eq!(ldexp(frac, exp), value, "round trip of {}", value);
        }
        assert_eq!(frexp(1.0), (0.5, 1));
        assert_eq!(frexp(0.0), (0.0, 0));
    }

    #[test]
    fn modf_splits_values() {
        assert_eq!(modf(3.5), (3.0, 0.5));
        assert_eq!(modf(-3.5), (-3.0, -0.5));
        assert_eq!(modf(0.25), (0.0, 0.25));
    }

    #[test]
    fn exp_and_log_are_consistent() {
        assert_eq!(exp(0.0), 1.0);
        assert_eq!(log(1.0), 0.0);
        assert_eq!(log(exp(1.0)), 1.0);
        assert!(log(-1.0).is_nan());
        assert_eq!(log(0.0), f64::NEG_INFINITY);
    }

    #[test]
    fn pow_matches_the_go_implementation() {
        assert_eq!(pow(2.0, 10.0), 1024.0);
        assert_eq!(pow(2.0, 0.5), 2f64.sqrt());
        assert_eq!(pow(-2.0, 3.0), -8.0);
        assert!(pow(-2.0, 0.5).is_nan());
        // The result of this one differs from the platform's pow.
        assert_eq!(
            format!("{:e}", pow(1.1, 7447.081)),
            "1.7975425555842324e308"
        );
    }
}
