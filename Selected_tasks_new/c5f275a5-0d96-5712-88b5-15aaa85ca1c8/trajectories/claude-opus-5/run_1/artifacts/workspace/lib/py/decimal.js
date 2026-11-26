'use strict';
// A port of the parts of CPython's `decimal` module that csvkit relies on.
// Values are stored like CPython's _pydecimal.Decimal: a sign (0 or 1), a
// coefficient as a string of digits and an integer exponent (or 'F', 'n', 'N'
// for infinities and NaNs).

const { isDecimalDigit, digitValue } = require('./unicodedata.js');

const PREC = 28;
const EMAX = 999999;
const EMIN = -999999;
const ETINY = EMIN - (PREC - 1);
const ETOP = EMAX - (PREC - 1);

const ROUND_HALF_EVEN = 'ROUND_HALF_EVEN';
const ROUND_DOWN = 'ROUND_DOWN';
const ROUND_UP = 'ROUND_UP';
const ROUND_HALF_UP = 'ROUND_HALF_UP';
const ROUND_CEILING = 'ROUND_CEILING';
const ROUND_FLOOR = 'ROUND_FLOOR';

const { PyError } = require('./errors.js');

// The decimal exceptions, printed the way CPython's traps report them.
class DecimalException extends PyError {
    constructor(name) {
        super(`[<class 'decimal.${name}'>]`);
        this.pyName = name;
    }
}

class InvalidOperation extends DecimalException {
    constructor() {
        super('InvalidOperation');
    }
}

class DivisionByZero extends DecimalException {
    constructor() {
        super('DivisionByZero');
    }
}

class Overflow extends DecimalException {
    constructor() {
        super('Overflow');
    }
}

function allZeros(s, prec) {
    for (let i = prec; i < s.length; i++) {
        if (s[i] !== '0') return false;
    }
    return true;
}

function exactHalf(s, prec) {
    if (s[prec] !== '5') return false;
    return allZeros(s, prec + 1);
}

class Decimal {
    constructor(sign, coef, exp) {
        this._sign = sign;
        this._int = coef;
        this._exp = exp;
    }

    get isSpecial() {
        return typeof this._exp === 'string';
    }

    isNaN() {
        return this._exp === 'n' || this._exp === 'N';
    }

    isInfinity() {
        return this._exp === 'F';
    }

    isFinite() {
        return !this.isSpecial;
    }

    isZero() {
        return !this.isSpecial && this._int === '0';
    }

    adjusted() {
        if (this.isSpecial) return 0;
        return this._exp + this._int.length - 1;
    }

    negate() {
        if (this.isZero()) return new Decimal(0, this._int, this._exp);
        return new Decimal(this._sign ? 0 : 1, this._int, this._exp);
    }

    abs() {
        return this._sign ? this.negate() : this;
    }

    asTuple() {
        return [this._sign, this._int, this._exp];
    }

    toString() {
        const sign = this._sign ? '-' : '';
        if (this.isSpecial) {
            if (this._exp === 'F') return sign + 'Infinity';
            if (this._exp === 'n') return sign + 'NaN' + this._int;
            return sign + 'sNaN' + this._int;
        }

        const leftdigits = this._exp + this._int.length;
        let dotplace;
        if (this._exp <= 0 && leftdigits > -6) dotplace = leftdigits;
        else dotplace = 1;

        let intpart;
        let fracpart;
        if (dotplace <= 0) {
            intpart = '0';
            fracpart = '.' + '0'.repeat(-dotplace) + this._int;
        } else if (dotplace >= this._int.length) {
            intpart = this._int + '0'.repeat(dotplace - this._int.length);
            fracpart = '';
        } else {
            intpart = this._int.slice(0, dotplace);
            fracpart = '.' + this._int.slice(dotplace);
        }

        let exp = '';
        if (leftdigits !== dotplace) {
            const e = leftdigits - dotplace;
            exp = 'E' + (e < 0 ? '-' : '+') + Math.abs(e);
        }

        return sign + intpart + fracpart + exp;
    }

    valueOf() {
        return this.toNumber();
    }

    toNumber() {
        if (this._exp === 'F') return this._sign ? -Infinity : Infinity;
        if (this.isNaN()) return NaN;
        return Number((this._sign ? '-' : '') + this._int + 'E' + this._exp);
    }

    // Rounding helper: returns 1 if the coefficient truncated to `prec` digits
    // should be incremented, -1 or 0 otherwise.
    _roundingChange(prec, rounding) {
        switch (rounding) {
            case ROUND_DOWN:
                return allZeros(this._int, prec) ? 0 : -1;
            case ROUND_UP:
                return allZeros(this._int, prec) ? 0 : 1;
            case ROUND_HALF_UP:
                if ('56789'.includes(this._int[prec])) return 1;
                return allZeros(this._int, prec) ? 0 : -1;
            case ROUND_HALF_EVEN:
                if (exactHalf(this._int, prec) && (prec === 0 || '02468'.includes(this._int[prec - 1]))) return -1;
                if ('56789'.includes(this._int[prec])) return 1;
                return allZeros(this._int, prec) ? 0 : -1;
            case ROUND_CEILING: {
                const down = allZeros(this._int, prec) ? 0 : -1;
                return this._sign ? down : -down;
            }
            case ROUND_FLOOR: {
                const down = allZeros(this._int, prec) ? 0 : -1;
                return this._sign ? -down : down;
            }
            default:
                throw new Error('unsupported rounding ' + rounding);
        }
    }

    _rescale(exp, rounding) {
        if (this.isSpecial) return this;
        if (this.isZero()) return new Decimal(this._sign, '0', exp);

        if (this._exp >= exp) {
            return new Decimal(this._sign, this._int + '0'.repeat(this._exp - exp), exp);
        }

        let self = this;
        let digits = self._int.length + self._exp - exp;
        if (digits < 0) {
            self = new Decimal(self._sign, '1', exp - 1);
            digits = 0;
        }
        const changed = self._roundingChange(digits, rounding);
        let coeff = self._int.slice(0, digits) || '0';
        if (changed === 1) coeff = (BigInt(coeff) + 1n).toString();
        return new Decimal(self._sign, coeff, exp);
    }

    _fix(rounding = ROUND_HALF_EVEN) {
        if (this.isSpecial) return this;

        if (this.isZero()) {
            const newExp = Math.min(Math.max(this._exp, ETINY), EMAX);
            if (newExp !== this._exp) return new Decimal(this._sign, '0', newExp);
            return this;
        }

        let expMin = this._int.length + this._exp - PREC;
        if (expMin > ETOP) throw new Overflow();

        if (expMin < ETINY) expMin = ETINY;

        if (this._exp < expMin) {
            let self = this;
            let digits = self._int.length + self._exp - expMin;
            if (digits < 0) {
                self = new Decimal(self._sign, '1', expMin - 1);
                digits = 0;
            }
            const changed = self._roundingChange(digits, rounding);
            let coeff = self._int.slice(0, digits) || '0';
            if (changed > 0) {
                coeff = (BigInt(coeff) + 1n).toString();
                if (coeff.length > PREC) {
                    coeff = coeff.slice(0, -1);
                    expMin += 1;
                }
            }
            if (expMin > ETOP) throw new Overflow();
            return new Decimal(self._sign, coeff, expMin);
        }

        return this;
    }

    add(other) {
        other = dec(other);
        if (this.isSpecial || other.isSpecial) {
            if (this.isNaN()) return this;
            if (other.isNaN()) return other;
            if (this.isInfinity()) {
                if (this._sign !== other._sign && other.isInfinity()) throw new InvalidOperation();
                return this;
            }
            return other;
        }

        let exp = Math.min(this._exp, other._exp);

        if (this.isZero() && other.isZero()) {
            const sign = Math.min(this._sign, other._sign);
            return new Decimal(sign, '0', exp)._fix();
        }
        if (this.isZero()) {
            exp = Math.max(exp, other._exp - PREC - 1);
            return other._rescale(exp, ROUND_HALF_EVEN)._fix();
        }
        if (other.isZero()) {
            exp = Math.max(exp, this._exp - PREC - 1);
            return this._rescale(exp, ROUND_HALF_EVEN)._fix();
        }

        let op1 = { sign: this._sign, int: BigInt(this._int), exp: this._exp };
        let op2 = { sign: other._sign, int: BigInt(other._int), exp: other._exp };
        normalizeOps(op1, op2, PREC);

        let sign;
        let int;
        if (op1.sign !== op2.sign) {
            if (op1.int === op2.int) return new Decimal(0, '0', exp)._fix();
            if (op1.int < op2.int) {
                const t = op1;
                op1 = op2;
                op2 = t;
            }
            sign = op1.sign;
            int = op1.int - op2.int;
        } else {
            sign = op1.sign;
            int = op1.int + op2.int;
        }

        return new Decimal(sign, int.toString(), op1.exp)._fix();
    }

    sub(other) {
        other = dec(other);
        if (this.isSpecial || other.isSpecial) {
            if (this.isNaN()) return this;
            if (other.isNaN()) return other;
        }
        return this.add(other.negate());
    }

    mul(other) {
        other = dec(other);
        const resultsign = this._sign ^ other._sign;

        if (this.isSpecial || other.isSpecial) {
            if (this.isNaN()) return this;
            if (other.isNaN()) return other;
            if (this.isInfinity()) {
                if (other.isZero()) throw new InvalidOperation();
                return new Decimal(resultsign, '0', 'F');
            }
            if (other.isInfinity()) {
                if (this.isZero()) throw new InvalidOperation();
                return new Decimal(resultsign, '0', 'F');
            }
        }

        const resultexp = this._exp + other._exp;

        if (this.isZero() || other.isZero()) return new Decimal(resultsign, '0', resultexp)._fix();

        const int = BigInt(this._int) * BigInt(other._int);
        return new Decimal(resultsign, int.toString(), resultexp)._fix();
    }

    div(other) {
        other = dec(other);
        const sign = this._sign ^ other._sign;

        if (this.isSpecial || other.isSpecial) {
            if (this.isNaN()) return this;
            if (other.isNaN()) return other;
            if (this.isInfinity() && other.isInfinity()) throw new InvalidOperation();
            if (this.isInfinity()) return new Decimal(sign, '0', 'F');
            if (other.isInfinity()) return new Decimal(sign, '0', ETINY);
        }

        if (other.isZero()) {
            if (this.isZero()) throw new InvalidOperation();
            throw new DivisionByZero();
        }

        let exp;
        let coeff;
        if (this.isZero()) {
            exp = this._exp - other._exp;
            coeff = 0n;
        } else {
            const shift = other._int.length - this._int.length + PREC + 1;
            exp = this._exp - other._exp - shift;
            const op1 = BigInt(this._int);
            const op2 = BigInt(other._int);
            let remainder;
            if (shift >= 0) {
                const num = op1 * 10n ** BigInt(shift);
                coeff = num / op2;
                remainder = num % op2;
            } else {
                const den = op2 * 10n ** BigInt(-shift);
                coeff = op1 / den;
                remainder = op1 % den;
            }
            if (remainder) {
                if (coeff % 5n === 0n) coeff += 1n;
            } else {
                const idealExp = this._exp - other._exp;
                while (exp < idealExp && coeff % 10n === 0n) {
                    coeff /= 10n;
                    exp += 1;
                }
            }
        }

        return new Decimal(sign, coeff.toString(), exp)._fix();
    }

    // Integer powers only, as used by agate's variance calculation.
    pow(n) {
        if (typeof n !== 'number' || !Number.isInteger(n) || n < 0) {
            throw new Error('Decimal.pow supports non-negative integer exponents only');
        }
        if (this.isSpecial) {
            if (this.isNaN()) return this;
            return n === 0 ? new Decimal(0, '1', 0) : new Decimal(n % 2 === 0 ? 0 : this._sign, '0', 'F');
        }
        if (n === 0) return new Decimal(0, '1', 0);
        const sign = n % 2 === 0 ? 0 : this._sign;
        const int = BigInt(this._int) ** BigInt(n);
        return new Decimal(sign, int.toString(), this._exp * n)._fix();
    }

    sqrt() {
        if (this.isSpecial) {
            if (this.isNaN()) return this;
            if (this.isInfinity() && this._sign === 0) return this;
        }

        if (this.isZero()) {
            return new Decimal(this._sign, '0', Math.floor(this._exp / 2))._fix();
        }

        if (this._sign === 1) throw new InvalidOperation();

        const prec = PREC + 1;
        let e = this._exp >> 1;
        let c;
        let l;
        if (this._exp & 1) {
            c = BigInt(this._int) * 10n;
            l = (this._int.length >> 1) + 1;
        } else {
            c = BigInt(this._int);
            l = (this._int.length + 1) >> 1;
        }

        const shift = prec - l;
        let exact;
        if (shift >= 0) {
            c *= 100n ** BigInt(shift);
            exact = true;
        } else {
            const d = 100n ** BigInt(-shift);
            const remainder = c % d;
            c = c / d;
            exact = remainder === 0n;
        }
        e -= shift;

        let n = 10n ** BigInt(prec);
        for (;;) {
            const q = c / n;
            if (n <= q) break;
            n = (n + q) >> 1n;
        }
        exact = exact && n * n === c;

        if (exact) {
            if (shift >= 0) n /= 10n ** BigInt(shift);
            else n *= 10n ** BigInt(-shift);
            e += shift;
        } else if (n % 5n === 0n) {
            n += 1n;
        }

        return new Decimal(0, n.toString(), e)._fix(ROUND_HALF_EVEN);
    }

    normalize() {
        const dup = this._fix();
        if (dup.isInfinity()) return dup;
        if (dup.isZero()) return new Decimal(dup._sign, '0', 0);
        let end = dup._int.length;
        let exp = dup._exp;
        while (dup._int[end - 1] === '0' && exp < EMAX) {
            exp += 1;
            end -= 1;
        }
        return new Decimal(dup._sign, dup._int.slice(0, end), exp);
    }

    quantize(exp, rounding = ROUND_HALF_EVEN) {
        const target = typeof exp === 'number' ? exp : dec(exp)._exp;
        if (this.isZero()) return new Decimal(this._sign, '0', target)._fix();
        const selfAdjusted = this.adjusted();
        if (selfAdjusted - target + 1 > PREC) {
            throw new InvalidOperation();
        }
        const ans = this._rescale(target, rounding);
        if (ans._int.length > PREC) {
            throw new InvalidOperation();
        }
        return ans;
    }

    toIntegralValue(rounding = ROUND_HALF_EVEN) {
        if (this.isSpecial) return this;
        if (this._exp >= 0) return this;
        return this._rescale(0, rounding);
    }

    compare(other) {
        other = dec(other);
        if (this.isNaN() || other.isNaN()) return NaN;
        if (this.isZero() && other.isZero()) return 0;

        // Infinities
        if (this.isInfinity() || other.isInfinity()) {
            const a = this.isInfinity() ? (this._sign ? -1 : 1) : 0;
            const b = other.isInfinity() ? (other._sign ? -1 : 1) : 0;
            if (a === b && a !== 0) return 0;
            if (this.isInfinity()) return a > 0 ? 1 : -1;
            return other._sign ? 1 : -1;
        }

        if (this.isZero()) return other._sign ? 1 : -1;
        if (other.isZero()) return this._sign ? -1 : 1;

        if (this._sign !== other._sign) return this._sign ? -1 : 1;

        const sign = this._sign ? -1 : 1;
        const selfAdj = this.adjusted();
        const otherAdj = other.adjusted();
        if (selfAdj !== otherAdj) return selfAdj > otherAdj ? sign : -sign;

        const exp = Math.min(this._exp, other._exp);
        const a = BigInt(this._int) * 10n ** BigInt(this._exp - exp);
        const b = BigInt(other._int) * 10n ** BigInt(other._exp - exp);
        if (a === b) return 0;
        return a > b ? sign : -sign;
    }

    equals(other) {
        return this.compare(other) === 0;
    }
}

function normalizeOps(op1, op2, prec) {
    let tmp;
    let other;
    if (op1.exp < op2.exp) {
        tmp = op2;
        other = op1;
    } else {
        tmp = op1;
        other = op2;
    }

    const tmpLen = tmp.int.toString().length;
    const otherLen = other.int.toString().length;
    const exp = tmp.exp + Math.min(-1, tmpLen - prec - 2);
    if (otherLen + other.exp - 1 < exp) {
        other.int = 1n;
        other.exp = exp;
    }

    tmp.int *= 10n ** BigInt(tmp.exp - other.exp);
    tmp.exp = other.exp;
}

const PARSE_RE = /^(?<sign>[-+])?(?:(?=[0-9]|\.[0-9])(?<int>[0-9]*)(?:\.(?<frac>[0-9]*))?(?:[Ee](?<exp>[-+]?[0-9]+))?|(?<inf>[Ii][Nn][Ff](?:[Ii][Nn][Ii][Tt][Yy])?)|(?<snan>[sS])?[nN][aA][nN](?<diag>[0-9]*))$/;

// Convert Unicode decimal digits to ASCII, as int() and Decimal() accept them.
function asciifyDigits(s) {
    let out = '';
    for (const ch of s) {
        const code = ch.codePointAt(0);
        if (code < 128) {
            out += ch;
        } else if (isDecimalDigit(code)) {
            out += String(digitValue(code));
        } else {
            return null;
        }
    }
    return out;
}

const PY_STRIP = /^[\s\u001c-\u001f\u0085]+|[\s\u001c-\u001f\u0085]+$/g;

function fromString(value) {
    let s = value.replace(PY_STRIP, '').replace(/_/g, '');
    s = asciifyDigits(s);
    if (s === null) throw new InvalidOperation();
    const m = PARSE_RE.exec(s);
    if (!m) throw new InvalidOperation();
    const g = m.groups;
    const sign = g.sign === '-' ? 1 : 0;
    if (g.inf !== undefined) return new Decimal(sign, '0', 'F');
    if (g.int === undefined) {
        // NaN
        return new Decimal(sign, g.diag || '', g.snan ? 'N' : 'n');
    }
    const intpart = g.int || '';
    const fracpart = g.frac === undefined ? '' : g.frac;
    let exp = g.exp ? parseInt(g.exp, 10) : 0;
    exp -= fracpart.length;
    let digits = (intpart + fracpart).replace(/^0+(?=.)/, '');
    if (digits === '') digits = '0';
    return new Decimal(sign, digits, exp);
}

function fromBigInt(v) {
    const sign = v < 0n ? 1 : 0;
    const abs = v < 0n ? -v : v;
    return new Decimal(sign, abs.toString(), 0);
}

// Python's repr() of a float: the shortest string that round-trips.
function floatRepr(f) {
    if (Number.isNaN(f)) return 'nan';
    if (f === Infinity) return 'inf';
    if (f === -Infinity) return '-inf';
    if (Number.isInteger(f) && Math.abs(f) < 1e16) {
        return (Object.is(f, -0) ? '-0' : String(f)) + '.0';
    }
    let s = String(f);
    const m = /^(-?)(\d)(?:\.(\d+))?e([-+])(\d+)$/.exec(s);
    if (m) {
        // JavaScript writes 1e+21 as "1e+21" and 1e-7 as "1e-7"; Python pads
        // the exponent to at least two digits and keeps a trailing ".0".
        const exp = m[5].length < 2 ? '0' + m[5] : m[5];
        const mantissa = m[3] ? `${m[2]}.${m[3]}` : m[2];
        return `${m[1]}${mantissa}e${m[4]}${exp}`;
    }
    // Python switches to exponential notation outside 1e-4 <= |x| < 1e16.
    const abs = Math.abs(f);
    if (abs !== 0 && (abs < 1e-4 || abs >= 1e16)) {
        s = f.toExponential();
        const mm = /^(-?)(\d)(?:\.(\d+))?e([-+])(\d+)$/.exec(s);
        const exp = mm[5].length < 2 ? '0' + mm[5] : mm[5];
        const mantissa = mm[3] ? `${mm[2]}.${mm[3]}` : mm[2];
        return `${mm[1]}${mantissa}e${mm[4]}${exp}`;
    }
    return s;
}

function dec(value) {
    if (value instanceof Decimal) return value;
    if (typeof value === 'bigint') return fromBigInt(value);
    if (typeof value === 'number') {
        if (Number.isInteger(value)) return fromBigInt(BigInt(value));
        return fromString(floatRepr(value));
    }
    if (typeof value === 'string') return fromString(value);
    if (typeof value === 'boolean') return new Decimal(0, value ? '1' : '0', 0);
    throw new InvalidOperation();
}

module.exports = {
    Decimal,
    dec,
    floatRepr,
    DecimalException,
    InvalidOperation,
    DivisionByZero,
    Overflow,
    PREC,
    ROUND_HALF_EVEN,
    ROUND_DOWN,
    ROUND_UP,
    ROUND_HALF_UP,
    ROUND_CEILING,
    ROUND_FLOOR,
};
