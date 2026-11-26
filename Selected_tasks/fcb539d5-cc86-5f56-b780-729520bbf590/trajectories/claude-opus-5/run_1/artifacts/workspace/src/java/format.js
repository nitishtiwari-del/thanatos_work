'use strict';

// The subset of java.util.Formatter (Locale.US) used by HdrHistogram and
// jHiccup: %s, %d and %f with optional width and precision.
//
// Java does not round the exact binary value of a double: it rounds the
// shortest decimal representation of it (the digits Double.toString would
// produce) half up. "%.2f" of 1.005 is therefore "1.01" in Java while an exact
// conversion would give "1.00".

const { shortestDigits } = require('./lang');

/** String.format(Locale.US, format, ...args) */
function format(formatString, ...args) {
  let result = '';
  let index = 0;
  let argumentIndex = 0;
  while (index < formatString.length) {
    const character = formatString[index];
    if (character !== '%') {
      result += character;
      index++;
      continue;
    }
    const specifier = /^%([-+ 0,#]*)(\d+)?(?:\.(\d+))?([sdf%])/.exec(formatString.substring(index));
    if (!specifier) {
      throw new Error(`Unsupported format specifier in "${formatString}"`);
    }
    index += specifier[0].length;
    const [, flags, widthText, precisionText, conversion] = specifier;
    if (conversion === '%') {
      result += '%';
      continue;
    }
    const width = widthText === undefined ? 0 : Number(widthText);
    const argument = args[argumentIndex++];
    let text;
    if (conversion === 's') {
      text = String(argument);
    } else if (conversion === 'd') {
      text = formatInteger(argument);
    } else {
      text = formatFixed(argument, precisionText === undefined ? 6 : Number(precisionText));
    }
    result += pad(text, width, flags.includes('-'));
  }
  return result;
}

/** An integral value in full, as Java prints a long. */
function formatInteger(value) {
  if (typeof value === 'bigint' || Number.isSafeInteger(value)) {
    return value.toString();
  }
  return BigInt(value).toString();
}

function pad(text, width, leftJustify) {
  if (text.length >= width) {
    return text;
  }
  const padding = ' '.repeat(width - text.length);
  return leftJustify ? text + padding : padding + text;
}

/** The digits Java's %f conversion produces for a double. */
function formatFixed(value, precision) {
  if (Number.isNaN(value)) {
    return 'NaN';
  }
  if (value === Infinity) {
    return 'Infinity';
  }
  if (value === -Infinity) {
    return '-Infinity';
  }
  const negative = value < 0 || Object.is(value, -0);
  const magnitude = Math.abs(value);
  let digits = '0';
  let pointPosition = 1;
  if (magnitude !== 0) {
    const shortest = shortestDigits(magnitude);
    digits = shortest.digits;
    pointPosition = shortest.exponent + 1;
  }
  // Keep the first (pointPosition + precision) digits, rounding half up.
  const kept = pointPosition + precision;
  let scaled;
  if (kept < 0) {
    scaled = '0';
  } else {
    scaled = digits.substring(0, kept);
    while (scaled.length < kept) {
      scaled += '0';
    }
    const roundUp = kept < digits.length && digits.charCodeAt(kept) >= 0x35;
    if (scaled === '') {
      scaled = '0';
    }
    if (roundUp) {
      scaled = incrementDecimal(scaled);
    }
  }
  while (scaled.length < precision + 1) {
    scaled = `0${scaled}`;
  }
  const integerPart = scaled.substring(0, scaled.length - precision);
  const fraction = scaled.substring(scaled.length - precision);
  const text = precision > 0 ? `${integerPart}.${fraction}` : integerPart;
  return negative ? `-${text}` : text;
}

function incrementDecimal(digits) {
  let index = digits.length - 1;
  const characters = digits.split('');
  while (index >= 0) {
    if (characters[index] === '9') {
      characters[index] = '0';
      index--;
    } else {
      characters[index] = String.fromCharCode(characters[index].charCodeAt(0) + 1);
      return characters.join('');
    }
  }
  return `1${characters.join('')}`;
}

module.exports = { format, formatFixed };
