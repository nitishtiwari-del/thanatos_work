/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import { CalcError, MathError } from './error.js';
import { displayF64, formatFixed } from './num.js';

export { displayF64, formatFixed };

/** Number of digits a comma is put after. */
const GROUP = 3;
/** Width the integral part of a non decimal result is right aligned in. */
const INTEGER_WIDTH = 10;
/** Digits of the bases above 10. */
const DIGITS = '0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ';

/**
 * Put a comma before every third digit left of the decimal point.
 *
 * @param {string} text
 * @returns {string}
 */
function thousandSeparators(text) {
  let out = text;
  let end = out.indexOf('.');
  const sign = out.startsWith('-') ? 1 : 0;
  const commas = Math.floor((end - sign - 1) / GROUP);
  for (let i = 0; i < commas; i++) {
    end -= GROUP;
    out = `${out.slice(0, end)},${out.slice(end)}`;
  }
  return out;
}

/**
 * The line eva prints for a result, without the newline.
 *
 * @param {number} base radix of the result
 * @param {number} fix number of decimal places
 * @param {number} ans result of the evaluation
 * @returns {string}
 */
export function format(base, fix, ans) {
  if (!Number.isFinite(ans)) {
    return Number.isNaN(ans) ? 'nan' : ans > 0 ? 'inf' : '-inf';
  }
  if (base === 10) {
    return thousandSeparators(formatFixed(ans, fix));
  }
  const value = Number(formatFixed(ans, fix));
  if (base === 1 && Math.abs(value) >= 1) {
    throw CalcError.math(MathError.UnknownBase);
  }
  let integral = BigInt(Math.trunc(Math.abs(value)));
  const outBase = BigInt(base);
  const quotient = [];
  while (integral >= outBase) {
    quotient.push(DIGITS[Number(integral % outBase)]);
    integral /= outBase;
  }
  quotient.push(DIGITS[Number(integral)]);
  if (value < 0 || Object.is(value, -0)) {
    quotient.push('-');
  }
  const integralText = quotient.reverse().join('').padStart(INTEGER_WIDTH);

  let fraction = Math.abs(value) % 1;
  let fractionText = '';
  let i = 0;
  for (;;) {
    fraction *= base;
    fractionText += DIGITS[Math.trunc(fraction)];
    i += 1;
    if (fraction % 1 === 0 || i >= fix) {
      break;
    }
    fraction %= 1;
  }
  return thousandSeparators(`${integralText}.${fractionText}`);
}
