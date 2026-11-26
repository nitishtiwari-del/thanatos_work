/* Copyright (C) 2019 Akshay Oppiliappan <nerdypepper@tuta.io>
 * Refer to LICENCE for more information.
 * */

import { CalcError, MathError } from './error.js';
import { formatFixed, rustFract } from './number.js';

const DIGITS = '0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ';

/// A comma every three digits left of the decimal point, counted from the
/// point, never directly after a leading `-`.
function thousandSep(text) {
  if (!text.includes('.')) {
    return text;
  }
  let end = text.indexOf('.');
  const sign = text.startsWith('-') ? 1 : 0;
  const commas = Math.floor((end - sign - 1) / 3);
  let separated = text;
  for (let i = 0; i < commas; i++) {
    end -= 3;
    separated = `${separated.slice(0, end)},${separated.slice(end)}`;
  }
  return separated;
}

/// The line eva prints for a result, without the newline.
export function format(base, fix, ans) {
  if (ans === Infinity) {
    return 'inf';
  }
  if (ans === -Infinity) {
    return '-inf';
  }
  if (Number.isNaN(ans)) {
    return 'nan';
  }
  if (base === 10) {
    // use standard library formatter since it handles printing pretty well
    return thousandSep(formatFixed(ans, fix));
  }
  const rounded = Number(formatFixed(ans, fix));
  if (base === 1 && Math.abs(rounded) >= 1) {
    throw new CalcError('Math', null, MathError.UnknownBase);
  }

  // format integral part of float
  let integral = BigInt(Math.trunc(Math.abs(rounded)));
  let digits = '';
  const baseBig = BigInt(base);
  while (integral >= baseBig) {
    digits += DIGITS[Number(integral % baseBig)];
    integral /= baseBig;
  }
  digits += DIGITS[Number(integral)];
  if (Object.is(rounded, -0) || rounded < 0) {
    digits += '-';
  }
  const integralText = [...digits].reverse().join('');

  // format fractional part of float
  let fract = rustFract(Math.abs(rounded));
  let fractionDigits = '';
  let count = 0;
  for (;;) {
    fract *= base;
    fractionDigits += DIGITS[Math.trunc(fract)];
    count++;
    if (rustFract(fract) === 0 || count >= fix) {
      break;
    }
    fract = rustFract(fract);
  }
  return thousandSep(`${integralText.padStart(10)}.${fractionDigits}`);
}
