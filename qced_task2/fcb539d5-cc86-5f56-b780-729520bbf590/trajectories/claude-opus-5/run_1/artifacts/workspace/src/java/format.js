/**
 * The subset of `java.util.Formatter` that jHiccup and HdrHistogram use: the
 * `%s`, `%d` and `%f` conversions with optional flags, width and precision.
 *
 * `%f` reproduces JDK 8's rounding, which rounds the *shortest decimal
 * representation* of the double half-up rather than its exact binary value.
 * That is why, for instance, `%.1f` of 0.15 is "0.2" in Java but "0.1" in C.
 */

import { shortestDecimal, doubleToString, longToString } from './numbers.js';

const SPEC = /%(\d+\$)?([-#+ 0,(]*)(\d+)?(?:\.(\d+))?([a-zA-Z%])/g;
const CHAR_FIVE = 0x35;

/** Keeps `keep` leading digits of `allDigits`, rounding half-up. */
function roundHalfUp(allDigits, keep) {
  if (keep >= allDigits.length) {
    return { digits: allDigits + '0'.repeat(keep - allDigits.length), carry: false };
  }
  const kept = Array.from(allDigits.substring(0, keep));
  if (allDigits.charCodeAt(keep) < CHAR_FIVE) {
    return { digits: kept.join(''), carry: false };
  }
  let i = kept.length - 1;
  while (i >= 0 && kept[i] === '9') {
    kept[i] = '0';
    i--;
  }
  if (i < 0) return { digits: `1${kept.join('')}`, carry: true };
  kept[i] = String.fromCharCode(kept[i].charCodeAt(0) + 1);
  return { digits: kept.join(''), carry: false };
}

/** The digits of a `%f` conversion of a finite value, without sign or padding. */
function decimalFloat(value, precision) {
  const { digits, decExp } = shortestDecimal(value);
  let integerPart;
  let fractionPart;
  if (decExp <= 0) {
    integerPart = '0';
    fractionPart = '0'.repeat(-decExp) + digits;
  } else if (decExp >= digits.length) {
    integerPart = digits + '0'.repeat(decExp - digits.length);
    fractionPart = '';
  } else {
    integerPart = digits.substring(0, decExp);
    fractionPart = digits.substring(decExp);
  }
  const rounded = roundHalfUp(integerPart + fractionPart, integerPart.length + precision);
  const integerLength = integerPart.length + (rounded.carry ? 1 : 0);
  const whole = rounded.digits.substring(0, integerLength);
  return precision === 0 ? whole : `${whole}.${rounded.digits.substring(integerLength)}`;
}

function pad(text, width, leftJustify) {
  if (width === undefined || text.length >= width) return text;
  const spaces = ' '.repeat(width - text.length);
  return leftJustify ? text + spaces : spaces + text;
}

function formatFloat(value, width, precision, leftJustify) {
  const prec = precision === undefined ? 6 : precision;
  let text;
  if (Number.isNaN(value)) {
    text = 'NaN';
  } else if (value === Infinity) {
    text = 'Infinity';
  } else if (value === -Infinity) {
    text = '-Infinity';
  } else {
    const negative = value < 0 || Object.is(value, -0);
    text = (negative ? '-' : '') + decimalFloat(value, prec);
  }
  return pad(text, width, leftJustify);
}

/**
 * `java.util.Formatter.format` for the conversions used here. Arguments may be
 * Numbers, BigInts or strings; `%s` of a Number prints `Double.toString`.
 */
function format(formatString, ...args) {
  let argIndex = 0;
  return formatString.replace(SPEC, (match, argPos, flags, widthText, precText, conversion) => {
    if (conversion === '%') return '%';
    const width = widthText === undefined ? undefined : Number(widthText);
    const precision = precText === undefined ? undefined : Number(precText);
    const leftJustify = flags.includes('-');
    const arg = args[argPos === undefined ? argIndex++ : Number(argPos.slice(0, -1)) - 1];
    switch (conversion) {
      case 'f':
        return formatFloat(Number(arg), width, precision, leftJustify);
      case 'd':
        return pad(longToString(arg), width, leftJustify);
      case 's': {
        let text;
        if (arg === null || arg === undefined) text = String(arg);
        else if (typeof arg === 'number') text = doubleToString(arg);
        else text = String(arg);
        if (precision !== undefined) text = text.substring(0, precision);
        return pad(text, width, leftJustify);
      }
      default:
        throw new Error(`Unsupported conversion: ${match}`);
    }
  });
}

export { format, decimalFloat };
