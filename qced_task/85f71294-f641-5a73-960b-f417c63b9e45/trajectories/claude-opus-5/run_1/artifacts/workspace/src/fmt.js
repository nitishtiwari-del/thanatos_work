/* Rendering of an answer, the line eva prints for a result. */

import { CalcError, MathError } from './error.js';
import { formatFixed } from './number.js';

const DIGITS = '0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ';
const PAD_WIDTH = 10;
const GROUP = 3;

/** Insert a comma every three characters left of the decimal point. */
function thousandSep(text) {
  let end = text.indexOf('.');
  const sign = text.startsWith('-') ? 1 : 0;
  let result = text;
  for (let group = Math.floor((end - sign - 1) / GROUP); group > 0; group--) {
    end -= GROUP;
    result = `${result.slice(0, end)},${result.slice(end)}`;
  }
  return result;
}

/** The exact integral part of a finite double as an integer. */
function integralPart(x) {
  return BigInt(Math.trunc(x));
}

/** Render the integral part of `ans` in `base`, most significant digit first. */
function integralDigits(ans, base) {
  const radix = BigInt(base);
  let integral = integralPart(Math.abs(ans));
  let digits = '';
  while (integral >= radix) {
    digits += DIGITS[Number(integral % radix)];
    integral /= radix;
  }
  digits += DIGITS[Number(integral)];
  if (ans < 0 || Object.is(ans, -0)) {
    digits += '-';
  }
  return [...digits].reverse().join('');
}

/** Render the fractional part of `ans` in `base`, at most `fix` digits. */
function fractionalDigits(ans, base, fix) {
  let fract = Math.abs(ans) - Math.trunc(Math.abs(ans));
  let digits = '';
  let written = 0;
  for (;;) {
    fract *= base;
    digits += DIGITS[Math.trunc(fract)];
    written += 1;
    if (fract - Math.trunc(fract) === 0 || written >= fix) {
      return digits;
    }
    fract -= Math.trunc(fract);
  }
}

/**
 * The line eva prints for `ans`, without the trailing newline.
 *
 * Throws the unknown base error when base one cannot represent the answer.
 */
export function format(base, fix, ans) {
  if (!Number.isFinite(ans)) {
    if (Number.isNaN(ans)) {
      return 'nan';
    }
    return ans > 0 ? 'inf' : '-inf';
  }
  if (base === 10) {
    // use the standard formatter since it handles printing pretty well
    return thousandSep(formatFixed(ans, fix));
  }
  const rounded = Number(formatFixed(ans, fix));
  if (base === 1 && Math.abs(rounded) >= 1) {
    // Repeated division by one never terminates, so there is nothing to print.
    throw CalcError.math(MathError.UnknownBase);
  }
  const integral = integralDigits(rounded, base).padStart(PAD_WIDTH);
  return thousandSep(`${integral}.${fractionalDigits(rounded, base, fix)}`);
}
