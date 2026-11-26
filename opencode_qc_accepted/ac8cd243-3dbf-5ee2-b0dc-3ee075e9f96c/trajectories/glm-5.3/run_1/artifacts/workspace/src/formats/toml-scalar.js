/**
 * The TOML scalar decoder, a port of the `toml_parser` crate's
 * `decoder::scalar` module.
 * @module toml-scalar
 */

import { parseError } from './toml-parse.js';

/** @typedef {{bytes: Uint8Array, start: number, end: number}} Raw */
/** @typedef {{report: (error: Object) => void}} ErrorSink */

/**
 * The radices an integer can have.
 * @enum {number}
 */
export const IntegerRadix = {
  Dec: 10,
  Hex: 16,
  Oct: 8,
  Bin: 2,
};

/**
 * The kinds of scalar the decoder produces.
 * @enum {string}
 */
export const ScalarKind = {
  String: 'String',
  Boolean: 'Boolean',
  DateTime: 'DateTime',
  Float: 'Float',
  Integer: 'Integer',
};

const decoder = new TextDecoder('utf-8', { ignoreBOM: true });

/**
 * Decode an unquoted scalar token.
 * @param {Raw} raw - The raw token.
 * @param {ErrorSink} errors - The error sink.
 * @returns {{kind: string, radix: number, boolean: boolean, text: string}} The decoded scalar.
 */
export function decodeUnquotedScalar(raw, errors) {
  const first = raw.bytes[raw.start];
  if (first === undefined) {
    return decodeInvalid(raw, errors);
  }
  if (!(first >= 0x30 && first <= 0x39) && containsByte(raw, 0x20)) {
    return decodeInvalid(raw, errors);
  }
  if (first === 0x2b || first === 0x2d) {
    const valueStart = raw.start + 1;
    return decodeSignPrefix(raw, valueStart, errors);
  }
  if (first === 0x5f) {
    return decodeDatetimeOrFloatOrInteger(raw, raw.start, errors);
  }
  if (first === 0x30) {
    return decodeZeroPrefix(raw, raw.start, false, errors);
  }
  if (first >= 0x31 && first <= 0x39) {
    return decodeDatetimeOrFloatOrInteger(raw, raw.start, errors);
  }
  if (first === 0x2e) {
    if (ensureFloat(raw, raw.start, errors)) {
      return decodeFloatOrInteger(raw, raw.start, ScalarKind.Float, IntegerRadix.Dec, errors);
    }
    return scalar(ScalarKind.Float, '', 0, false);
  }
  if (first === 0x74 || first === 0x54) {
    return decodeSymbol(raw, 'true', ScalarKind.Boolean, true, errors);
  }
  if (first === 0x66 || first === 0x46) {
    return decodeSymbol(raw, 'false', ScalarKind.Boolean, false, errors);
  }
  if (first === 0x69 || first === 0x49) {
    return decodeSymbol(raw, 'inf', ScalarKind.Float, false, errors);
  }
  if (first === 0x6e || first === 0x4e) {
    return decodeSymbol(raw, 'nan', ScalarKind.Float, false, errors);
  }
  return decodeInvalid(raw, errors);
}

/**
 * Build a scalar value.
 * @param {string} kind - The kind of the scalar.
 * @param {string} text - The decoded text.
 * @param {number} radix - The radix of an integer.
 * @param {boolean} value - The value of a boolean.
 * @returns {{kind: string, radix: number, boolean: boolean, text: string}} The scalar.
 */
function scalar(kind, text, radix, value) {
  return { kind, radix, boolean: value, text };
}

/**
 * Whether a raw token contains a byte.
 * @param {Raw} raw - The raw token.
 * @param {number} byte - The byte to look for.
 * @returns {boolean} True when the token contains the byte.
 */
function containsByte(raw, byte) {
  for (let i = raw.start; i < raw.end; i++) {
    if (raw.bytes[i] === byte) {
      return true;
    }
  }
  return false;
}

/**
 * Decode a scalar that starts with a sign.
 * @param {Raw} raw - The raw token.
 * @param {number} valueStart - The offset after the sign.
 * @param {ErrorSink} errors - The error sink.
 * @returns {{kind: string, radix: number, boolean: boolean, text: string}} The decoded scalar.
 */
function decodeSignPrefix(raw, valueStart, errors) {
  let start = valueStart;
  let first;
  for (;;) {
    first = start < raw.end ? raw.bytes[start] : undefined;
    if (first === undefined) {
      return decodeInvalid(raw, errors);
    }
    if (first !== 0x2b && first !== 0x2d) {
      break;
    }
    errors.report(
      parseError('redundant numeric sign')
        .withContext(raw.start, raw.end)
        .withExpected([])
        .withUnexpected(start, start + 1),
    );
    start += 1;
  }
  if (first === 0x5f) {
    return decodeDatetimeOrFloatOrInteger(raw, start, errors);
  }
  if (first === 0x30) {
    return decodeZeroPrefix(raw, start, true, errors);
  }
  if (first >= 0x31 && first <= 0x39) {
    return decodeDatetimeOrFloatOrInteger(raw, start, errors);
  }
  if (first === 0x2e) {
    if (ensureFloat(raw, raw.start, errors)) {
      return decodeFloatOrInteger(raw, raw.start, ScalarKind.Float, IntegerRadix.Dec, errors);
    }
    return scalar(ScalarKind.Float, '', 0, false);
  }
  if (first === 0x69 || first === 0x49) {
    return decodeSignedSymbol(raw, start, 'inf', errors);
  }
  if (first === 0x6e || first === 0x4e) {
    return decodeSignedSymbol(raw, start, 'nan', errors);
  }
  return decodeInvalid(raw, errors);
}

/**
 * Decode an `inf` or `nan` that follows a sign.
 * @param {Raw} raw - The raw token.
 * @param {number} valueStart - The offset of the symbol.
 * @param {string} symbol - The symbol expected.
 * @param {ErrorSink} errors - The error sink.
 * @returns {{kind: string, radix: number, boolean: boolean, text: string}} The decoded scalar.
 */
function decodeSignedSymbol(raw, valueStart, symbol, errors) {
  const invalid = symbol === 'inf' ? 'invalid float' : 'invalid float';
  const value = decoder.decode(raw.bytes.subarray(valueStart, raw.end));
  if (value !== symbol) {
    errors.report(
      parseError(invalid)
        .withContext(raw.start, raw.end)
        .withExpected([['literal', symbol]])
        .withUnexpected(valueStart, raw.end),
    );
    return scalar(ScalarKind.Float, symbol, 0, false);
  }
  return scalar(ScalarKind.Float, decoder.decode(raw.bytes.subarray(raw.start, raw.end)), 0, false);
}

/**
 * Decode a scalar that starts with a zero.
 * @param {Raw} raw - The raw token.
 * @param {number} valueStart - The offset of the zero.
 * @param {boolean} signed - Whether a sign was consumed.
 * @param {ErrorSink} errors - The error sink.
 * @returns {{kind: string, radix: number, boolean: boolean, text: string}} The decoded scalar.
 */
function decodeZeroPrefix(raw, valueStart, signed, errors) {
  if (raw.end - valueStart === 1) {
    return decodeFloatOrInteger(raw, raw.start, ScalarKind.Integer, IntegerRadix.Dec, errors);
  }
  const radixByte = raw.bytes[valueStart + 1];
  if (radixByte === 0x78 || radixByte === 0x58) {
    return decodeRadixPrefix(raw, valueStart, signed, IntegerRadix.Hex, '0x', errors);
  }
  if (radixByte === 0x6f || radixByte === 0x4f) {
    return decodeRadixPrefix(raw, valueStart, signed, IntegerRadix.Oct, '0o', errors);
  }
  if (radixByte === 0x62 || radixByte === 0x42) {
    return decodeRadixPrefix(raw, valueStart, signed, IntegerRadix.Bin, '0b', errors);
  }
  if (radixByte === 0x64 || radixByte === 0x44) {
    if (containsByte(raw, 0x20)) {
      return decodeInvalid(raw, errors);
    }
    if (signed) {
      errors.report(
        parseError('integers with a radix cannot be signed')
          .withContext(raw.start, raw.end)
          .withExpected([])
          .withUnexpected(raw.start, raw.start + 1),
      );
    }
    errors.report(
      parseError('redundant integer number prefix')
        .withContext(raw.start, raw.end)
        .withExpected([])
        .withUnexpected(raw.start, raw.start + 2),
    );
    const digitsStart = valueStart + 2;
    if (ensureRadixedValue(raw, digitsStart, IntegerRadix.Dec, errors)) {
      return decodeFloatOrInteger(raw, digitsStart, ScalarKind.Integer, IntegerRadix.Dec, errors);
    }
    return scalar(ScalarKind.Integer, '', IntegerRadix.Dec, false);
  }
  return decodeDatetimeOrFloatOrInteger(raw, valueStart, errors);
}

/**
 * Decode a scalar that starts with a radix prefix.
 * @param {Raw} raw - The raw token.
 * @param {number} valueStart - The offset of the zero.
 * @param {boolean} signed - Whether a sign was consumed.
 * @param {number} radix - The radix of the integer.
 * @param {string} prefix - The expected prefix.
 * @param {ErrorSink} errors - The error sink.
 * @returns {{kind: string, radix: number, boolean: boolean, text: string}} The decoded scalar.
 */
function decodeRadixPrefix(raw, valueStart, signed, radix, prefix, errors) {
  if (containsByte(raw, 0x20)) {
    return decodeInvalid(raw, errors);
  }
  const upper = prefix[1].toUpperCase();
  if (signed) {
    errors.report(
      parseError('integers with a radix cannot be signed')
        .withContext(raw.start, raw.end)
        .withExpected([])
        .withUnexpected(raw.start, raw.start + 1),
    );
  }
  if (raw.bytes[valueStart + 1] === upper.charCodeAt(0)) {
    errors.report(
      parseError('radix must be lowercase')
        .withContext(raw.start, raw.end)
        .withExpected([['literal', prefix]])
        .withUnexpected(valueStart, valueStart + 2),
    );
  }
  const digitsStart = valueStart + 2;
  if (ensureRadixedValue(raw, digitsStart, radix, errors)) {
    return decodeFloatOrInteger(raw, digitsStart, ScalarKind.Integer, radix, errors);
  }
  return scalar(ScalarKind.Integer, '', radix, false);
}

/**
 * Decode a scalar that starts with a digit.
 * @param {Raw} raw - The raw token.
 * @param {number} valueStart - The offset of the first digit.
 * @param {ErrorSink} errors - The error sink.
 * @returns {{kind: string, radix: number, boolean: boolean, text: string}} The decoded scalar.
 */
function decodeDatetimeOrFloatOrInteger(raw, valueStart, errors) {
  let digitEnd = valueStart;
  while (digitEnd < raw.end && raw.bytes[digitEnd] >= 0x30 && raw.bytes[digitEnd] <= 0x39) {
    digitEnd += 1;
  }
  if (digitEnd === raw.end) {
    if (ensureNoLeadingZero(raw, valueStart, errors)) {
      return decodeFloatOrInteger(raw, raw.start, ScalarKind.Integer, IntegerRadix.Dec, errors);
    }
    return scalar(ScalarKind.Integer, '', IntegerRadix.Dec, false);
  }
  const restStart = digitEnd;
  if (raw.bytes[restStart] === 0x2d || raw.bytes[restStart] === 0x3a) {
    return scalar(ScalarKind.DateTime, textOf(raw, raw.start, raw.end), 0, false);
  }
  if (containsByteFrom(raw, restStart, 0x20)) {
    return decodeInvalid(raw, errors);
  }
  if (isFloatFrom(raw, restStart)) {
    if (ensureFloat(raw, valueStart, errors)) {
      return decodeFloatOrInteger(raw, raw.start, ScalarKind.Float, IntegerRadix.Dec, errors);
    }
    return scalar(ScalarKind.Float, '', 0, false);
  }
  if (raw.bytes[restStart] === 0x5f) {
    if (ensureNoLeadingZero(raw, valueStart, errors)) {
      return decodeFloatOrInteger(raw, raw.start, ScalarKind.Integer, IntegerRadix.Dec, errors);
    }
    return scalar(ScalarKind.Integer, '', IntegerRadix.Dec, false);
  }
  return decodeInvalid(raw, errors);
}

/**
 * Whether the rest of a scalar marks it as a float.
 * @param {Raw} raw - The raw token.
 * @param {number} from - The offset to check from.
 * @returns {boolean} True when the rest holds a `.`, `e` or `E`.
 */
function isFloatFrom(raw, from) {
  for (let i = from; i < raw.end; i++) {
    const byte = raw.bytes[i];
    if (byte === 0x2e || byte === 0x65 || byte === 0x45) {
      return true;
    }
  }
  return false;
}

/**
 * Whether a raw token contains a byte from an offset.
 * @param {Raw} raw - The raw token.
 * @param {number} from - The offset to check from.
 * @param {number} byte - The byte to look for.
 * @returns {boolean} True when the token contains the byte.
 */
function containsByteFrom(raw, from, byte) {
  for (let i = from; i < raw.end; i++) {
    if (raw.bytes[i] === byte) {
      return true;
    }
  }
  return false;
}

/**
 * Check the mantissa, fraction and exponent of a float.
 * @param {Raw} raw - The raw token.
 * @param {number} valueStart - The offset of the number.
 * @param {ErrorSink} errors - The error sink.
 * @returns {boolean} True when the float is well formed.
 */
function ensureFloat(raw, valueStart, errors) {
  let isValid = true;
  let index = valueStart;
  isValid = ensureDecUint(raw, index, false, 'invalid mantissa', errors, (next) => {
    index = next;
  }) && isValid;
  if (raw.bytes[index] === 0x2e) {
    index += 1;
    isValid = ensureDecUint(raw, index, true, 'invalid fraction', errors, (next) => {
      index = next;
    }) && isValid;
  }
  if (raw.bytes[index] === 0x65 || raw.bytes[index] === 0x45) {
    index += 1;
    if (raw.bytes[index] === 0x2b || raw.bytes[index] === 0x2d) {
      index += 1;
    }
    isValid = ensureDecUint(raw, index, true, 'invalid exponent', errors, (next) => {
      index = next;
    }) && isValid;
  }
  if (index < raw.end) {
    errors.report(
      parseError('invalid float')
        .withContext(raw.start, raw.end)
        .withExpected([])
        .withUnexpected(index, raw.end),
    );
    isValid = false;
  }
  return isValid;
}

/**
 * Check the decimal digits of a float part.
 * @param {Raw} raw - The raw token.
 * @param {number} index - The offset to check from.
 * @param {boolean} zeroPrefix - Whether a leading zero is allowed.
 * @param {string} invalidDescription - The description for missing digits.
 * @param {ErrorSink} errors - The error sink.
 * @param {(next: number) => void} advance - Sets the offset after the digits.
 * @returns {boolean} True when the part is well formed.
 */
function ensureDecUint(raw, index, zeroPrefix, invalidDescription, errors, advance) {
  let isValid = true;
  const start = index;
  let digitCount = 0;
  let end = index;
  while (end < raw.end) {
    const byte = raw.bytes[end];
    if (byte >= 0x30 && byte <= 0x39) {
      digitCount += 1;
    } else if (byte === 0x5f) {
      // Underscores are skipped over.
    } else {
      break;
    }
    end += 1;
  }
  advance(end);
  if (digitCount === 0) {
    errors.report(
      parseError(invalidDescription)
        .withContext(raw.start, raw.end)
        .withExpected([['description', 'digits']])
        .withUnexpected(start, start),
    );
    isValid = false;
  } else if (digitCount > 1 && raw.bytes[start] === 0x30 && !zeroPrefix) {
    errors.report(
      parseError('unexpected leading zero')
        .withContext(raw.start, raw.end)
        .withExpected([])
        .withUnexpected(start, start + 1),
    );
    isValid = false;
  }
  return isValid;
}

/**
 * Check that an integer has no leading zero.
 * @param {Raw} raw - The raw token.
 * @param {number} valueStart - The offset of the number.
 * @param {ErrorSink} errors - The error sink.
 * @returns {boolean} True when the integer is well formed.
 */
function ensureNoLeadingZero(raw, valueStart, errors) {
  if (raw.bytes[valueStart] === 0x30) {
    errors.report(
      parseError('unexpected leading zero')
        .withContext(raw.start, raw.end)
        .withExpected([])
        .withUnexpected(valueStart, valueStart + 1),
    );
    return false;
  }
  return true;
}

/**
 * Check the digits of a radixed integer.
 * @param {Raw} raw - The raw token.
 * @param {number} valueStart - The offset of the digits.
 * @param {number} radix - The radix of the integer.
 * @param {ErrorSink} errors - The error sink.
 * @returns {boolean} True when the integer is well formed.
 */
function ensureRadixedValue(raw, valueStart, radix, errors) {
  let isValid = true;
  let start = valueStart;
  if (raw.bytes[start] === 0x2b || raw.bytes[start] === 0x2d) {
    const pos = findByte(raw, raw.start, raw.bytes[start]);
    errors.report(
      parseError('unexpected sign')
        .withContext(raw.start, raw.end)
        .withExpected([])
        .withUnexpected(pos, pos + 1),
    );
    isValid = false;
    start += 1;
  }
  for (let index = start; index < raw.end; index++) {
    const byte = raw.bytes[index];
    if (!isRadixDigit(byte, radix) && byte !== 0x5f) {
      errors.report(
        parseError(radixInvalidDescription(radix))
          .withContext(raw.start, raw.end)
          .withUnexpected(index, index),
      );
      isValid = false;
    }
  }
  return isValid;
}

/**
 * Find the first occurrence of a byte in a raw token.
 * @param {Raw} raw - The raw token.
 * @param {number} from - The offset to search from.
 * @param {number} byte - The byte to find.
 * @returns {number} The offset of the byte.
 */
function findByte(raw, from, byte) {
  for (let i = from; i < raw.end; i++) {
    if (raw.bytes[i] === byte) {
      return i;
    }
  }
  return raw.end;
}

/**
 * Whether a byte is a digit of a radix.
 * @param {number} byte - The byte to check.
 * @param {number} radix - The radix of the integer.
 * @returns {boolean} True when the byte is a digit.
 */
function isRadixDigit(byte, radix) {
  switch (radix) {
    case IntegerRadix.Hex:
      return (
        (byte >= 0x30 && byte <= 0x39) ||
        (byte >= 0x61 && byte <= 0x66) ||
        (byte >= 0x41 && byte <= 0x46)
      );
    case IntegerRadix.Oct:
      return byte >= 0x30 && byte <= 0x37;
    case IntegerRadix.Bin:
      return byte === 0x30 || byte === 0x31;
    default:
      return byte >= 0x30 && byte <= 0x39;
  }
}

/**
 * The error description of an invalid radixed integer.
 * @param {number} radix - The radix of the integer.
 * @returns {string} The description.
 */
function radixInvalidDescription(radix) {
  switch (radix) {
    case IntegerRadix.Hex:
      return 'invalid hexadecimal number';
    case IntegerRadix.Oct:
      return 'invalid octal number';
    case IntegerRadix.Bin:
      return 'invalid binary number';
    default:
      return 'invalid integer number';
  }
}

/**
 * Decode a float or integer, removing the underscores.
 * @param {Raw} raw - The raw token.
 * @param {number} streamStart - The offset of the number.
 * @param {number} radix - The radix of an integer, or zero for a float.
 * @param {ErrorSink} errors - The error sink.
 * @returns {{kind: string, radix: number, boolean: boolean, text: string}} The decoded scalar.
 */
function decodeFloatOrInteger(raw, streamStart, kind, radix, errors) {
  let output = '';
  let index = streamStart;
  while (index < raw.end) {
    const sepPos = findUnderscore(raw, index);
    const sepStart = sepPos === -1 ? raw.end : sepPos;
    const part = decoder.decode(raw.bytes.subarray(index, sepStart));
    if (sepPos !== -1) {
      let isInvalidSep = false;
      if (sepStart > index) {
        if (!isAnyDigit(raw.bytes[sepStart - 1], kind)) {
          isInvalidSep = true;
        }
      } else if (index === streamStart) {
        isInvalidSep = true;
      }
      const nextByte = sepStart + 1 < raw.end ? raw.bytes[sepStart + 1] : undefined;
      if (nextByte === undefined) {
        isInvalidSep = true;
      } else if (!isAnyDigit(nextByte, kind)) {
        isInvalidSep = true;
      }
      if (isInvalidSep) {
        errors.report(
          parseError('`_` may only go between digits')
            .withContext(raw.start, raw.end)
            .withExpected([])
            .withUnexpected(sepStart, sepStart + 1),
        );
      }
    }
    output += part;
    index = sepPos === -1 ? raw.end : sepStart + 1;
  }
  return scalar(kind, output, radix, false);
}

/**
 * Find the next underscore in a raw token.
 * @param {Raw} raw - The raw token.
 * @param {number} from - The offset to search from.
 * @returns {number} The offset of the underscore, or -1.
 */
function findUnderscore(raw, from) {
  for (let i = from; i < raw.end; i++) {
    if (raw.bytes[i] === 0x5f) {
      return i;
    }
  }
  return -1;
}

/**
 * Whether a byte counts as a digit for the separator check.
 * @param {number} byte - The byte to check.
 * @param {string} kind - The kind of the scalar.
 * @returns {boolean} True when the byte is a digit.
 */
function isAnyDigit(byte, kind) {
  if (kind === ScalarKind.Float) {
    return byte >= 0x30 && byte <= 0x39;
  }
  return (
    (byte >= 0x30 && byte <= 0x39) ||
    (byte >= 0x61 && byte <= 0x66) ||
    (byte >= 0x41 && byte <= 0x46)
  );
}

/**
 * Decode a `true`, `false`, `inf` or `nan` symbol.
 * @param {Raw} raw - The raw token.
 * @param {string} symbol - The symbol expected.
 * @param {string} kind - The kind of the scalar.
 * @param {boolean} value - The value of a boolean.
 * @param {ErrorSink} errors - The error sink.
 * @returns {{kind: string, radix: number, boolean: boolean, text: string}} The decoded scalar.
 */
function decodeSymbol(raw, symbol, kind, value, errors) {
  const text = textOf(raw, raw.start, raw.end);
  if (text !== symbol) {
    if (containsByte(raw, 0x20)) {
      return decodeInvalid(raw, errors);
    }
    errors.report(
      parseError(kind === ScalarKind.Boolean ? 'invalid boolean' : 'invalid float')
        .withContext(raw.start, raw.end)
        .withExpected([['literal', symbol]])
        .withUnexpected(raw.start, raw.end),
    );
  }
  return scalar(kind, symbol, 0, value);
}

/**
 * Decode a scalar that cannot be read as a value.
 * @param {Raw} raw - The raw token.
 * @param {ErrorSink} errors - The error sink.
 * @returns {{kind: string, radix: number, boolean: boolean, text: string}} The decoded scalar.
 */
function decodeInvalid(raw, errors) {
  const text = textOf(raw, raw.start, raw.end);
  if (text.endsWith("'''")) {
    errors.report(
      parseError('missing opening quote')
        .withContext(raw.start, raw.end)
        .withExpected([['literal', "'''"]])
        .withUnexpected(raw.start, raw.start),
    );
  } else if (text.endsWith('"""')) {
    errors.report(
      parseError('missing opening quote')
        .withContext(raw.start, raw.end)
        .withExpected([['literal', '"""']])
        .withUnexpected(raw.start, raw.start),
    );
  } else if (text.endsWith("'")) {
    errors.report(
      parseError('missing opening quote')
        .withContext(raw.start, raw.end)
        .withExpected([['literal', "'"]])
        .withUnexpected(raw.start, raw.start),
    );
  } else if (text.endsWith('"')) {
    errors.report(
      parseError('missing opening quote')
        .withContext(raw.start, raw.end)
        .withExpected([['literal', '"']])
        .withUnexpected(raw.start, raw.start),
    );
  } else {
    errors.report(
      parseError('string values must be quoted')
        .withContext(raw.start, raw.end)
        .withExpected([['description', 'literal string']])
        .withUnexpected(raw.start, raw.end),
    );
  }
  return scalar(ScalarKind.String, text, 0, false);
}

/**
 * The text of a range of the raw token.
 * @param {Raw} raw - The raw token.
 * @param {number} start - The start of the range.
 * @param {number} end - The end of the range.
 * @returns {string} The text.
 */
function textOf(raw, start, end) {
  return decoder.decode(raw.bytes.subarray(start, end));
}
