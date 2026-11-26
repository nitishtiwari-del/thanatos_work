'use strict';

import { doubleToString } from './jdouble.js';

// ---------------------------------------------------------------------------
// java.util.Date.toString() equivalent (hybrid Julian/Gregorian, local zone).
// ---------------------------------------------------------------------------

// Gregorian cutover used by java.util.Date: 1582-10-15T00:00:00 UTC (ms).

function divFloor(a, b) {
  return Math.floor(a / b);
}

// Converts a ms epoch value (BigInt or exact Number) to a calendar date.
// Returns { year, month (1-12), day, hour, minute, second, dayOfWeek (0=Sunday) }
function calendarFields(utcMillis) {
  let ms = typeof utcMillis === 'bigint' ? utcMillis : BigInt(Math.trunc(utcMillis));
  let days = ms / 86400000n;
  let msInDay = ms - days * 86400000n;
  if (msInDay < 0n) { msInDay += 86400000n; days -= 1n; }
  const hour = Number(msInDay / 3600000n);
  const minute = Number((msInDay % 3600000n) / 60000n);
  const second = Number((msInDay % 60000n) / 1000n);
  let dow = Number(((days % 7n) + 7n + 4n) % 7n); // 1970-01-01 was a Thursday (4)

  const r = gregorianFromDays(days);
  return { year: r.year, month: r.month, day: r.day, hour, minute, second, dayOfWeek: dow };
}

// days since 1970-01-01 -> proleptic Gregorian date (Big-int safe).
function gregorianFromDays(daysBig) {
  const z = daysBig + 719468n;
  const era = bfloorDiv(z, 146097n);
  const doe = z - era * 146097n; // [0, 146096]
  const yoe = bfloorDiv(doe - bfloorDiv(doe, 1460n) + bfloorDiv(doe, 36524n) - bfloorDiv(doe, 146096n), 365n);
  const y = yoe + era * 400n;
  const doy = doe - (365n * yoe + bfloorDiv(yoe, 4n) - bfloorDiv(yoe, 100n));
  const mp = bfloorDiv(5n * doy + 2n, 153n);
  const d = doy - bfloorDiv(153n * mp + 2n, 5n) + 1n;
  const m = mp < 10n ? mp + 3n : mp - 9n;
  return { year: (m <= 2n) ? y + 1n : y, month: Number(m), day: Number(d) };
}

function bfloorDiv(a, b) {
  let q = a / b;
  if ((a % b !== 0n) && ((a < 0n) !== (b < 0n))) q -= 1n;
  return q;
}

const MONTH_NAMES = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
const DAY_NAMES = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];

export function zoneShortName() {
  try {
    const parts = new Intl.DateTimeFormat('en-US', { timeZoneName: 'short' }).formatToParts(new Date(0));
    for (const p of parts) {
      if (p.type === 'timeZoneName') return p.value;
    }
  } catch (e) { /* ignore */ }
  return 'UTC';
}

export function dateToString(utcMillis, zoneName) {
  // Java's Date.toString() formats in the default (local) timezone.
  const offset = localZoneOffsetMinutes(utcMillis);
  const f = calendarFields(BigInt(utcMillis) + BigInt(offset) * 60000n);
  const zone = zoneName !== undefined ? zoneName : zoneShortName();
  let sb = DAY_NAMES[f.dayOfWeek];
  sb += ' ' + MONTH_NAMES[f.month - 1];
  sb += ' ' + (f.day < 10 ? '0' : '') + f.day;
  sb += ' ' + (f.hour < 10 ? '0' : '') + f.hour;
  sb += ':' + (f.minute < 10 ? '0' : '') + f.minute;
  sb += ':' + (f.second < 10 ? '0' : '') + f.second;
  sb += ' ' + zone;
  sb += ' ' + javaYearString(f.year);
  return sb;
}

// Java's Date.toString() prints years below 1000 zero padded to 4 digits.
function javaYearString(year) {
  const neg = year < 0n;
  const a = neg ? -year : year;
  const s = a.toString();
  const padded = s.length < 4 ? '0'.repeat(4 - s.length) + s : s;
  return (neg ? '-' : '') + padded;
}

// Local zone offset in minutes for a given instant (0 outside JS Date's range).
export function localZoneOffsetMinutes(utcMillis) {
  const m = typeof utcMillis === 'bigint' ? Number(utcMillis) : utcMillis;
  if (!Number.isFinite(m) || Math.abs(m) > 8.64e15) return 0;
  const d = new Date(m);
  return -d.getTimezoneOffset();
}

// SimpleDateFormat("yyMMdd.HHmm") on the default (local) timezone.
export function formatDateTag(utcMillis) {
  const offset = localZoneOffsetMinutes(utcMillis);
  const f = calendarFields(BigInt(Math.trunc(utcMillis)) + BigInt(offset) * 60000n);
  const yy = mod(Number(f.year), 100);
  const p2 = (n) => (n < 10 ? '0' : '') + n;
  return p2(yy) + p2(f.month) + p2(f.day) + '.' + p2(f.hour) + p2(f.minute);
}

function mod(a, b) {
  return ((a % b) + b) % b;
}

// ---------------------------------------------------------------------------
// Java Formatter subset: %s, %d, %f (with width and precision), as used by
// the original sources. All conversions use the US locale.
// ---------------------------------------------------------------------------

// The exact decimal digits of a non-negative finite double, as
// (digits, pointPos): the value is digits * 10^(pointPos - digits.length).
// This is the exact binary expansion (as Java's BigDecimal(double) computes
// it), not the shortest round-trip representation.
function exactDecimal(value) {
  const buf = new ArrayBuffer(8);
  new Float64Array(buf)[0] = value;
  const bits = new BigUint64Array(buf)[0];
  const fracBits = bits & 0xfffffffffffffn;
  const expBits = Number((bits >> 52n) & 0x7ffn);
  if (expBits === 0) {
    // Subnormal (or zero): value = fracBits * 2^-1074
    if (fracBits === 0n) return ['0', 1];
    return exactFromMantissaExp(fracBits, -1074);
  }
  const mantissa = fracBits | (1n << 52n);
  return exactFromMantissaExp(mantissa, expBits - 1075);
}

function exactFromMantissaExp(m, e) {
  if (e >= 0) {
    const digits = (m << BigInt(e)).toString();
    return [digits, digits.length];
  }
  // value = m * 2^e = (m * 5^-e) * 10^e. Compute N = m * 5^(-e); the value is
  // then N with the decimal point moved -e places to the left:
  const n = m * (5n ** BigInt(-e));
  const digits = n.toString();
  return [digits, digits.length + e];
}

// Round the exact decimal value of a double at `precision` digits after the
// decimal point using HALF_UP (as Java's Formatter does), then produce the
// plain decimal form.
function formatDecimal(value, precision, negativeZero) {
  const [digitsNoLead, pointPos] = exactDecimal(Math.abs(value));
  const totalLen = digitsNoLead.length;
  const decPos = pointPos; // number of digits before the decimal point
  let intDigits;
  let fracDigits;
  if (decPos <= 0) {
    intDigits = '0';
    fracDigits = '0'.repeat(-decPos) + digitsNoLead;
  } else if (decPos >= totalLen) {
    intDigits = digitsNoLead + '0'.repeat(decPos - totalLen);
    fracDigits = '';
  } else {
    intDigits = digitsNoLead.slice(0, decPos);
    fracDigits = digitsNoLead.slice(decPos);
  }
  if (fracDigits.length > precision) {
    // Round half up at the precision'th digit.
    const keep = fracDigits.slice(0, precision);
    const nextDigit = fracDigits.charCodeAt(precision) - 48;
    let digitsAll = intDigits + keep;
    if (nextDigit >= 5) {
      // Increment the digit string.
      let arr = digitsAll.split('');
      let i = arr.length - 1;
      while (i >= 0) {
        const c = arr[i];
        if (c === '.') { i--; continue; }
        if (c === '9') { arr[i] = '0'; i--; continue; }
        arr[i] = String.fromCharCode(c.charCodeAt(0) + 1);
        break;
      }
      if (i < 0) { arr.unshift('1'); }
      digitsAll = arr.join('');
    }
    // Re-split at the decimal point (accounting for a possible new leading digit).
    const intLen = digitsAll.length - precision;
    intDigits = intLen <= 0 ? '0' : digitsAll.slice(0, intLen);
    fracDigits = intLen <= 0
      ? '0'.repeat(-intLen) + digitsAll
      : digitsAll.slice(intLen);
  }
  // Pad/truncate the fraction to exactly `precision` digits.
  if (fracDigits.length < precision) {
    fracDigits = fracDigits + '0'.repeat(precision - fracDigits.length);
  }
  const neg = value < 0 || negativeZero;
  return (neg ? '-' : '') + (intDigits === '' ? '0' : intDigits) +
    (precision > 0 ? '.' + fracDigits : '');
}

export function formatF(value, width, precision) {
  let s;
  if (Number.isNaN(value)) {
    s = 'NaN';
  } else if (value === Infinity) {
    s = 'Infinity';
  } else if (value === -Infinity) {
    s = '-Infinity';
  } else {
    s = formatDecimal(value, precision, value < 0 || Object.is(value, -0));
  }
  if (width !== undefined && width > 0) {
    const pad = width - s.length;
    if (pad > 0) s = ' '.repeat(pad) + s;
  }
  return s;
}

export function formatD(value, width) {
  let s;
  if (typeof value === 'bigint') {
    s = value.toString();
  } else if (Number.isInteger(value)) {
    s = value.toString();
  } else if (typeof value === 'number') {
    // %d on a double that is not an exact integer is not used by the original.
    s = doubleToString(value);
  } else {
    s = String(value);
  }
  if (width !== undefined && width > 0) {
    const pad = width - s.length;
    if (pad > 0) s = ' '.repeat(pad) + s;
  }
  return s;
}

export function formatS(value, width) {
  let s;
  if (value === null) {
    s = 'null';
  } else if (value === undefined) {
    s = 'null';
  } else if (typeof value === 'string') {
    s = value;
  } else if (typeof value === 'number') {
    s = doubleToString(value);
  } else if (typeof value === 'bigint') {
    s = value.toString();
  } else if (value instanceof Date) {
    s = dateToString(value.getTime());
  } else {
    s = String(value);
  }
  if (width !== undefined && width > 0) {
    const pad = width - s.length;
    if (pad > 0) s = ' '.repeat(pad) + s;
  }
  return s;
}

// Format a string like Java's String.format(Locale.US, fmt, ...args).
// Supports the conversions used by the original sources: %s, %d, %f, %n, %%.
export function format(fmt, args) {
  let out = '';
  let ai = 0;
  let i = 0;
  const n = fmt.length;
  while (i < n) {
    const c = fmt[i];
    if (c !== '%') { out += c; i++; continue; }
    if (i + 1 >= n) { out += '%'; break; }
    let j = i + 1;
    // Flags (only '-' and ',' are irrelevant here; nothing is used but keep it simple).
    let flags = '';
    while (j < n && fmt[j] === '-' || fmt[j] === '+' || fmt[j] === ' ' || fmt[j] === ',' || fmt[j] === '0' || fmt[j] === '#' || fmt[j] === '(') {
      flags += fmt[j];
      j++;
    }
    // Width
    let width = undefined;
    if (j < n && fmt[j] >= '0' && fmt[j] <= '9') {
      let w = 0;
      while (j < n && fmt[j] >= '0' && fmt[j] <= '9') { w = w * 10 + (fmt.charCodeAt(j) - 48); j++; }
      width = w;
    }
    // Precision
    let precision = undefined;
    if (j < n && fmt[j] === '.') {
      j++;
      let p = 0;
      while (j < n && fmt[j] >= '0' && fmt[j] <= '9') { p = p * 10 + (fmt.charCodeAt(j) - 48); j++; }
      precision = p;
    }
    if (j >= n) { out += fmt.slice(i); break; }
    const conv = fmt[j];
    let s;
    switch (conv) {
      case 'n':
        s = '\n';
        break;
      case '%':
        s = '%';
        break;
      case 's':
        s = formatS(args[ai++], width);
        break;
      case 'd': {
        const v = args[ai++];
        s = formatD(v, width);
        break;
      }
      case 'f': {
        const v = args[ai++];
        s = formatF(typeof v === 'bigint' ? Number(v) : v, width, precision === undefined ? 6 : precision);
        break;
      }
      default:
        // Unsupported conversion: emit as-is.
        s = '%' + conv;
        break;
    }
    out += s;
    i = j + 1;
  }
  return out;
}
