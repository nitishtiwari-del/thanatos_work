// CPython decimal.Decimal semantics: 28-digit context precision, ROUND_HALF_EVEN.

const PREC = 28;
const EMAX = 999999;
const ETINY = -1000026; // EMIN - (prec - 1)

class InvalidOperation extends Error {}
export class DecimalOverflow extends Error {
  constructor() { super("[<class 'decimal.Overflow'>]"); this.name = 'decimal.Overflow'; }
}
export class Decimal {
  // sign: 0 or 1, coef: BigInt (non-negative), exp: number, special: null|'NaN'|'Infinity'
  constructor(sign, coef, exp, special) {
    this.sign = sign;
    this.coef = coef;
    this.exp = exp;
    this.special = special || null;
  }

  static NaN() { return new Decimal(0, 0n, 0, 'NaN'); }
  static Infinity(sign) { return new Decimal(sign, 0n, 0, 'Infinity'); }

  static fromBigInt(n) {
    if (n < 0n) return new Decimal(1, -n, 0);
    return new Decimal(0, n, 0);
  }

  static fromInt(n) {
    return Decimal.fromBigInt(BigInt(n));
  }

  // Parse like Python's Decimal(str). Raises InvalidOperation on bad input.
  static parse(s) {
    if (typeof s === 'boolean') {
      return s ? Decimal.fromInt(1) : Decimal.fromInt(0);
    }
    if (typeof s === 'bigint') return Decimal.fromBigInt(s);
    if (typeof s === 'number') {
      if (!Number.isFinite(s)) {
        if (Number.isNaN(s)) return Decimal.NaN();
        return Decimal.Infinity(s < 0 ? 1 : 0);
      }
      return Decimal.parse(reprFloat(s));
    }
    if (s instanceof Decimal) return s;
    if (!(typeof s === 'string')) throw new InvalidOperation('invalid literal');

    // Python's numeric pattern: optional blanks and sign, digits with an
    // optional dot and signed exponent, or Infinity/NaN/sNaN.
    const m = /^\s*([+-])?(?:(?=(\d|\.\d))(\d*)(?:\.(\d*))?(?:[eE]([-+]?\d+))?|Infinity|([sS])[nN]a[nN]|[nN]a[nN])\s*$/.exec(s);
    if (!m) throw new InvalidOperation(`invalid literal for Decimal: '${s}'`);
    const sign = m[1] === '-' ? 1 : 0;
    if (m[0].includes('Infinity')) return Decimal.Infinity(sign);
    if (m[6] !== undefined || /[nN]a[nN]/.test(m[0])) return Decimal.NaN();
    const intPart = m[3] || '';
    const fracPart = m[4] || '';
    const exp = (m[5] ? parseInt(m[5], 10) : 0) - fracPart.length;
    const coef = BigInt(intPart + fracPart);
    return new Decimal(sign, coef, exp);
  }

  isSpecial() { return this.special !== null; }
  isFinite() { return this.special === null; }
  isNan() { return this.special === 'NaN'; }
  isInfinite() { return this.special === 'Infinity'; }
  isZero() { return this.special === null && this.coef === 0n; }
  isSigned() { return this.sign === 1; }
  isNegative() { return this.sign === 1 && this.special !== 'NaN' && !this.isZero() ? true : (this.sign === 1 && this.special === 'Infinity'); }

  asTuple() {
    if (this.special === 'NaN') return { sign: this.sign, digits: [0], exponent: 'F', special: 'n' };
    if (this.special === 'Infinity') return { sign: this.sign, digits: [0], exponent: 'F', special: 'F' };
    const digits = this.coef === 0n ? [0] : Array.from(this.coef.toString(), (c) => Number(c));
    return { sign: this.sign, digits, exponent: this.exp };
  }

  // Round to the context precision (28 significant digits), half-even.
  roundToPrec() {
    if (this.special !== null) return this;
    if (this.coef === 0n) return this;
    const ndigits = this.coef.toString().length;
    if (ndigits <= PREC) return this;
    const drop = ndigits - PREC;
    const divisor = 10n ** BigInt(drop);
    let q = this.coef / divisor;
    const r = this.coef % divisor;
    const half = divisor / 2n;
    if (r > half || (r === half && (q % 2n === 1n))) q += 1n;
    return new Decimal(this.sign, q, this.exp + drop);
  }

  static _cmp(a, b) {
    // total ordering for finite values; returns -1/0/1 or NaN flag object
    if (a.special === 'NaN' || b.special === 'NaN') return 'nan';
    if (a.special === 'Infinity' && b.special === 'Infinity') return a.sign === b.sign ? 0 : (a.sign < b.sign ? 1 : -1);
    if (a.special === 'Infinity') return a.sign === 1 ? -1 : 1;
    if (b.special === 'Infinity') return b.sign === 1 ? 1 : -1;
    let asign = a.sign, bsign = b.sign;
    let ac = a.coef, bc = b.coef;
    if (ac === 0n && bc === 0n) return 0; // note: -0 == 0; Python: Decimal('-0') == 0
    if (ac === 0n) asign = 0;
    if (bc === 0n) bsign = 0;
    if (asign !== bsign) return asign < bsign ? 1 : -1;
    // same sign
    let c = Decimal._cmpMag(ac, a.exp, bc, b.exp);
    if (asign === 1) c = -c;
    return c;
  }

  static _cmpMag(ac, aexp, bc, bexp) {
    if (ac === 0n && bc === 0n) return 0;
    if (ac === 0n) return -1;
    if (bc === 0n) return 1;
    // Compare ac*10^aexp vs bc*10^bexp without alignment when possible
    const alen = ac.toString().length + aexp;
    const blen = bc.toString().length + bexp;
    if (alen !== blen) return alen < blen ? -1 : 1;
    // same magnitude: align exponents
    let d = aexp - bexp;
    let A = ac, B = bc;
    if (d > 0) A *= 10n ** BigInt(d);
    else if (d < 0) B *= 10n ** BigInt(-d);
    return A < B ? -1 : (A > B ? 1 : 0);
  }

  cmp(b) {
    b = Decimal._wrap(b);
    const c = Decimal._cmp(this, b);
    if (c === 'nan') throw new InvalidOperation('comparison with NaN');
    return c;
  }
  eq(b) { b = Decimal._wrap(b); if (this.isNan() || b.isNan()) return false; return Decimal._cmp(this, b) === 0; }
  lt(b) { const c = this.cmp(b); return c === -1; }
  le(b) { const c = this.cmp(b); return c <= 0; }
  gt(b) { const c = this.cmp(b); return c === 1; }
  ge(b) { const c = this.cmp(b); return c >= 0; }
  equals(b) { return this.eq(b); }

  static _wrap(b) {
    if (b instanceof Decimal) return b;
    if (typeof b === 'number' && Number.isInteger(b)) return Decimal.fromInt(b);
    if (typeof b === 'bigint') return Decimal.fromBigInt(b);
    if (typeof b === 'string') return Decimal.parse(b);
    return Decimal.fromInt(Number(b));
  }

  neg() {
    if (this.special === 'NaN') return Decimal.NaN();
    return new Decimal(this.sign === 1 ? 0 : 1, this.coef, this.exp, this.special);
  }
  abs() {
    return new Decimal(0, this.coef, this.exp, this.special);
  }
  copySign(s) { return new Decimal(s.sign, this.coef, this.exp, this.special); }

  // Apply IEEE-style subnormal clamping, precision rounding and overflow.
  static _finish(sign, coef, exp) {
    let c = coef;
    let e = exp;
    if (c !== 0n && e < ETINY) {
      const shift = ETINY - e;
      const divisor = 10n ** BigInt(shift);
      const q = c / divisor;
      const r = c % divisor;
      const half = divisor / 2n;
      let qq = q;
      if (r > half || (r === half && q % 2n === 1n)) qq = q + 1n;
      c = qq;
      e = ETINY;
    }
    const d = new Decimal(sign, c, e).roundToPrec();
    if (d.coef !== 0n && d.exp + d.coef.toString().length - 1 > EMAX) {
      throw new DecimalOverflow();
    }
    return d;
  }

  static _align(a, b) {
    // Return coefficients aligned to the same exponent (no precision loss).
    let d = a.exp - b.exp;
    let ac = a.coef, bc = b.coef;
    if (d > 0) { ac *= 10n ** BigInt(d); }
    else if (d < 0) { bc *= 10n ** BigInt(-d); }
    return [ac, bc, Math.min(a.exp, b.exp)];
  }

  add(b) {
    b = Decimal._wrap(b);
    if (this.isNan() || b.isNan()) return Decimal.NaN();
    if (this.special === 'Infinity' || b.special === 'Infinity') {
      if (this.special === 'Infinity' && b.special === 'Infinity' && this.sign !== b.sign) return Decimal.NaN();
      if (this.special === 'Infinity') return this;
      return b;
    }
    const expdiff = Math.abs(this.exp - b.exp);
    if (expdiff > 100000) {
      // The C decimal truncates the operands instead of aligning millions of
      // digits. Only the operand with the greater magnitude can affect the
      // result rounded to the context precision.
      const adjA = this.isZero() ? null : this.exp + this.coef.toString().length - 1;
      const adjB = b.isZero() ? null : b.exp + b.coef.toString().length - 1;
      let dominant;
      if (adjA === null) dominant = b;
      else if (adjB === null) dominant = this;
      else if (adjA !== adjB) dominant = adjA > adjB ? this : b;
      else {
        const [ac, bc, e] = Decimal._align(this, b);
        let s = this.sign === 1 ? -ac : ac;
        s += b.sign === 1 ? -bc : bc;
        return Decimal._finish(s < 0n ? 1 : 0, s < 0n ? -s : s, e);
      }
      return Decimal._finish(dominant.sign, dominant.coef, dominant.exp);
    }
    const [ac, bc, exp] = Decimal._align(this, b);
    let s = this.sign === 1 ? -ac : ac;
    s += b.sign === 1 ? -bc : bc;
    return Decimal._finish(s < 0n ? 1 : 0, s < 0n ? -s : s, exp);
  }

  sub(b) { b = Decimal._wrap(b); return this.add(b.neg()); }

  mul(b) {
    b = Decimal._wrap(b);
    if (this.isNan() || b.isNan()) return Decimal.NaN();
    if (this.special === 'Infinity' || b.special === 'Infinity') {
      if (this.isZero() || b.isZero()) return Decimal.NaN();
      return Decimal.Infinity(this.sign === b.sign ? 0 : 1);
    }
    const sign = this.sign === b.sign ? 0 : 1;
    return Decimal._finish(sign, this.coef * b.coef, this.exp + b.exp);
  }

  div(b) {
    b = Decimal._wrap(b);
    if (this.isNan() || b.isNan()) return Decimal.NaN();
    if (b.isZero()) throw new InvalidOperation('division by zero');
    if (b.special === 'Infinity') {
      if (this.special === 'Infinity') return Decimal.NaN();
      return new Decimal(this.sign === b.sign ? 0 : 1, 0n, 0);
    }
    if (this.special === 'Infinity') return Decimal.Infinity(this.sign === b.sign ? 0 : 1);
    if (this.isZero()) return new Decimal(this.sign === b.sign ? 0 : 1, 0n, 0);
    const sign = this.sign === b.sign ? 0 : 1;

    // Scale the numerator well beyond the target precision, integer divide,
    // then round the quotient back to the context precision. Terminating
    // quotients are exact because the scaled division has no remainder.
    const nb = b.coef.toString().length;
    const scale = PREC + 4 + nb;
    const q = (this.coef * 10n ** BigInt(scale)) / b.coef;
    return Decimal._finish(sign, q, this.exp - b.exp - scale);
  }

  sqrt() {
    if (this.isNan()) return Decimal.NaN();
    if (this.special === 'Infinity') return this;
    if (this.sign === 1 && this.coef !== 0n) throw new InvalidOperation('square root of negative');
    if (this.isZero()) return new Decimal(this.sign, 0n, 0);

    // value = coef * 10^exp. Scale the coefficient so the integer square root
    // comes back with a couple of guard digits beyond the context precision,
    // then round. Exact roots divide without remainder, so they are exact.
    let coef = this.coef;
    let exp = this.exp;
    if (exp % 2 !== 0) {
      coef *= 10n;
      exp -= 1;
    }
    let m = 30 - Math.ceil(coef.toString().length / 2);
    if (m < 0) m = 0;
    const N = coef * 10n ** BigInt(2 * m);
    const q = isqrt(N);
    return Decimal._finish(0, q, (exp - 2 * m) / 2);
  }

  powInt(n) {
    // integer power via repeated multiplication with rounding
    n = Number(n);
    if (n === 0) return Decimal.fromInt(1);
    let negPow = n < 0;
    if (negPow) n = -n;
    let result = Decimal.fromInt(1);
    let base = this;
    while (n > 0) {
      if (n & 1) result = result.mul(base);
      n >>= 1;
      if (n) base = base.mul(base);
    }
    if (negPow) return Decimal.fromInt(1).div(result);
    return result;
  }

  // Python to_integral_value with ROUND_CEILING/ROUND_FLOOR
  toIntegralValue(rounding) {
    if (this.special !== null) return this;
    if (this.exp >= 0) return new Decimal(this.sign, this.coef, this.exp);
    const drop = -this.exp;
    const divisor = 10n ** BigInt(drop);
    let q = this.coef / divisor;
    const r = this.coef % divisor;
    if (rounding === 'CEILING') {
      if (this.sign === 0 && r > 0n) q += 1n;
    } else if (rounding === 'FLOOR') {
      if (this.sign === 1 && r > 0n) q += 1n;
    } else if (rounding === 'HALF_EVEN') {
      const half = divisor / 2n;
      if (r > half || (r === half && q % 2n === 1n)) q += 1n;
    }
    return new Decimal(this.sign, q, 0);
  }

  // quantize with exponent exp (used by round_limits, not by csvkit directly)
  quantize(qexp, rounding) {
    if (this.special !== null) return this;
    const target = typeof qexp === 'number' ? qexp : qexp.exp;
    if (target >= this.exp) {
      const mult = 10n ** BigInt(target - this.exp);
      return new Decimal(this.sign, this.coef * mult, target).roundToPrec();
    }
    const drop = this.exp - target;
    const divisor = 10n ** BigInt(drop);
    let q = this.coef / divisor;
    const r = this.coef % divisor;
    const half = divisor / 2n;
    if (r > half || (r === half && q % 2n === 1n)) q += 1n;
    return new Decimal(this.sign, q, target).roundToPrec();
  }

  normalize() {
    if (this.special !== null) return this;
    if (this.coef === 0n) {
      return new Decimal(this.sign, 0n, 0);
    }
    let coef = this.coef;
    let exp = this.exp;
    while (coef % 10n === 0n) {
      coef /= 10n;
      exp += 1;
    }
    return new Decimal(this.sign, coef, exp).roundToPrec();
  }

  // Python str(): no exponent for a "reasonable" range, else scientific
  toString() {
    return pyDecimalStr(this, false);
  }
  repr() {
    return pyDecimalStr(this, true);
  }
  toJSON() {
    return this.toString();
  }

  toNumber() {
    // Python float(Decimal): correctly-rounded conversion
    const s = this.toString();
    const f = Number(s);
    return f;
  }
  valueOf() { return this.toNumber(); }
}

function isqrt(n) {
  if (n < 0n) throw new InvalidOperation('negative');
  if (n < 2n) return n;
  let x = BigInt(Math.floor(Math.sqrt(Number(n))));
  // Newton refine
  while (x > 0n) {
    const y = (x + n / x) / 2n;
    if (y >= x) break;
    x = y;
  }
  while (x * x > n) x -= 1n;
  while ((x + 1n) * (x + 1n) <= n) x += 1n;
  return x;
}

// Python's Decimal.__str__ (and __repr__ inside containers)
export function pyDecimalStr(d, reprMode) {
  if (d.special === 'NaN') return reprMode ? "Decimal('NaN')" : 'NaN';
  if (d.special === 'Infinity') {
    const s = d.sign === 1 ? '-Infinity' : 'Infinity';
    return reprMode ? `Decimal('${s}')` : s;
  }
  let sign = d.sign === 1 ? '-' : '';
  let digits = d.coef.toString();
  let exp = d.exp;

  // Python: if adjusted exponent (exp + len(digits) - 1) < -6 or exponent > 0
  // then scientific notation is used.
  const adjusted = exp + digits.length - 1;
  let body;
  if (exp <= 0 && adjusted >= -6) {
    // plain notation
    if (exp === 0) {
      body = digits;
    } else {
      const point = digits.length + exp;
      if (point <= 0) {
        body = '0.' + '0'.repeat(-point) + digits;
      } else {
        body = digits.slice(0, point) + '.' + digits.slice(point);
      }
    }
  } else {
    // scientific notation: d.dddE{sign}exp  (adjusted exponent)
    const intPart = digits[0];
    const frac = digits.slice(1);
    const e = adjusted;
    body = intPart + (frac ? '.' + frac : '') + (e < 0 ? 'E-' : 'E') + Math.abs(e);
  }
  const out = sign + body;
  return reprMode ? `Decimal('${out}')` : out;
}

// Python repr of a float (repr()): shortest string that round-trips.
export function reprFloat(f) {
  if (Number.isInteger(f) && Math.abs(f) < 1e16) {
    // JS prints 1.0 as "1"; Python prints "1.0"
    return f + '.0';
  }
  return String(f);
}

export { PREC };
