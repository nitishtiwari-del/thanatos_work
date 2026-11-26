// punycode and idna codecs, ported from Python's encodings/punycode.py and
// encodings/idna.py (including nameprep from RFC 3454 via Python stringprep).
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';
import { UnicodeError, UnicodeDecodeError } from './codecs.js';

const DATA = JSON.parse(
  readFileSync(join(dirname(fileURLToPath(import.meta.url)), 'codec-data.json'), 'utf8')
);

// ---------------------------------------------------------------------------
// punycode (RFC 3492)

const DIGITS = 'abcdefghijklmnopqrstuvwxyz0123456789';

function tOf(j, bias) {
  const res = 36 * (j + 1) - bias;
  if (res < 1) return 1;
  if (res > 26) return 26;
  return res;
}

function adapt(delta, first, numchars) {
  if (first) delta = Math.floor(delta / 700);
  else delta = Math.floor(delta / 2);
  delta += Math.floor(delta / numchars);
  let divisions = 0;
  while (delta > 455) {
    delta = Math.floor(delta / 35);
    divisions += 36;
  }
  return divisions + Math.floor((36 * delta) / (delta + 38));
}

function decodeGeneralizedNumber(extended, extpos, bias, errors, strict) {
  let result = 0;
  let w = 1;
  let j = 0;
  for (;;) {
    if (extpos >= extended.length) {
      if (strict) throw new UnicodeError('incomplete punicode string');
      return [extpos + 1, null];
    }
    const char = extended.charCodeAt(extpos);
    extpos += 1;
    let digit;
    if (char >= 0x41 && char <= 0x5a) {
      digit = char - 0x41;
    } else if (char >= 0x30 && char <= 0x39) {
      digit = char - 22;
    } else if (strict) {
      throw new UnicodeError(`Invalid extended code point '${extended[extpos - 1]}'`);
    } else {
      return [extpos, null];
    }
    const t = tOf(j, bias);
    result += digit * w;
    if (digit < t) {
      return [extpos, result];
    }
    w = w * (36 - t);
    j += 1;
  }
}

// CPython's encodings/punycode.py punycode_decode:
//   pos = text.rfind(b"-")
//   if pos == -1: base = ""; extended = str(text, "ascii").upper()
//   else: base = str(text[:pos], "ascii", errors)
//         extended = str(text[pos+1:], "ascii").upper()
//   return insertion_sort(base, extended, errors)
// Note the extended half is always strict and reports positions relative to
// itself; the base half honours the error handler with absolute positions.
function punycodeDecode(bytes, errors) {
  const strict = errors === 'strict';
  let pos = -1;
  for (let i = bytes.length - 1; i >= 0; i--) {
    if (bytes[i] === 0x2d) {
      pos = i;
      break;
    }
  }
  let base;
  let extended;
  if (pos === -1) {
    base = '';
    extended = asciiDecode(bytes, 0, bytes.length, 'strict').toUpperCase();
  } else {
    base = asciiDecode(bytes, 0, pos, errors);
    extended = asciiDecode(bytes, pos + 1, bytes.length, 'strict').toUpperCase();
  }
  let char = 0x80;
  let p = -1;
  let bias = 72;
  let extpos = 0;
  while (extpos < extended.length) {
    const [newpos, delta] = decodeGeneralizedNumber(extended, extpos, bias, errors, strict);
    if (delta === null) {
      // Error in non-strict mode: synchronization is lost, return the base.
      return base;
    }
    p += delta + 1;
    char += Math.floor(p / (base.length + 1));
    if (char > 0x10ffff) {
      if (strict) {
        throw new UnicodeError(`Invalid character U+${char.toString(16).toUpperCase()}`);
      }
      char = 0x3f; // '?'
    }
    p = p % (base.length + 1);
    base = base.slice(0, p) + String.fromCodePoint(char) + base.slice(p);
    bias = adapt(delta, extpos === 0, base.length);
    extpos = newpos;
  }
  return base;
}

// bytes.decode('ascii', errors) over [start, end); positions are reported
// relative to `start` (as Python reports them for the sliced buffer).
function asciiDecode(bytes, start, end, errors) {
  let out = '';
  for (let i = start; i < end; i++) {
    const b = bytes[i];
    if (b < 0x80) {
      out += String.fromCharCode(b);
    } else if (errors === 'strict') {
      throw new UnicodeDecodeError(
        'ascii', bytes.subarray(start, end), i - start, i - start + 1,
        'ordinal not in range(128)'
      );
    } else if (errors === 'replace') {
      out += '\ufffd';
    } // 'ignore': skip
  }
  return out;
}

// punycode encode (for idna's round-trip check).
function selectiveLen(str, max) {
  let res = 0;
  for (const c of str) {
    if (c.codePointAt(0) < max) res += 1;
  }
  return res;
}

function selectiveFind(str, char, index, pos) {
  const l = str.length;
  for (;;) {
    pos += 1;
    if (pos === l) return [-1, -1];
    const c = str[pos];
    if (c === char) return [index + 1, pos];
    else if (c < char) index += 1;
  }
}

function insertionUnsort(str, extended) {
  let oldchar = 0x80;
  const result = [];
  let oldindex = -1;
  for (const c of extended) {
    let index = -1;
    let pos = -1;
    const char = c.codePointAt(0);
    const curlen = selectiveLen(str, char);
    let delta = (curlen + 1) * (char - oldchar);
    for (;;) {
      [index, pos] = selectiveFind(str, c, index, pos);
      if (index === -1) break;
      delta += index - oldindex;
      result.push(delta - 1);
      oldindex = index;
      delta = 0;
    }
    oldchar = char;
  }
  return result;
}

function generateGeneralizedInteger(N, bias) {
  const result = [];
  let j = 0;
  for (;;) {
    const t = tOf(j, bias);
    if (N < t) {
      result.push(DIGITS[N]);
      return result.join('');
    }
    result.push(DIGITS[t + ((N - t) % (36 - t))]);
    N = Math.floor((N - t) / (36 - t));
    j += 1;
  }
}

function generateIntegers(baselen, deltas) {
  const result = [];
  let bias = 72;
  for (let points = 0; points < deltas.length; points++) {
    const s = generateGeneralizedInteger(deltas[points], bias);
    result.push(s);
    bias = adapt(deltas[points], points === 0, baselen + points + 1);
  }
  return result.join('');
}

function punycodeEncode(text) {
  const baseChars = [];
  const extendedSet = new Set();
  for (const c of text) {
    if (c.codePointAt(0) < 128) baseChars.push(c);
    else extendedSet.add(c);
  }
  const extended = [...extendedSet].sort((a, b) =>
    a.codePointAt(0) < b.codePointAt(0) ? -1 : a.codePointAt(0) > b.codePointAt(0) ? 1 : 0
  );
  const base = baseChars.join('');
  const deltas = insertionUnsort(text, extended);
  const ext = generateIntegers(base.length, deltas);
  if (base) return base + '-' + ext;
  return ext;
}

// ---------------------------------------------------------------------------
// nameprep (RFC 3453) via the dumped stringprep tables.

function makeRangeTest(name) {
  const ranges = DATA.stringprep[name];
  return (cp) => {
    let lo = 0;
    let hi = ranges.length - 1;
    while (lo <= hi) {
      const mid = (lo + hi) >> 1;
      const [start, end] = ranges[mid];
      if (cp < start) hi = mid - 1;
      else if (cp > end) lo = mid + 1;
      else return true;
    }
    return false;
  };
}

const inB1 = makeRangeTest('b1');
const inC12 = makeRangeTest('c12');
const inC22 = makeRangeTest('c22');
const inC3 = makeRangeTest('c3');
const inC4 = makeRangeTest('c4');
const inC5 = makeRangeTest('c5');
const inC6 = makeRangeTest('c6');
const inC7 = makeRangeTest('c7');
const inC8 = makeRangeTest('c8');
const inC9 = makeRangeTest('c9');
const inD1 = makeRangeTest('d1');
const inD2 = makeRangeTest('d2');
const B2 = new Map(Object.entries(DATA.stringprep.b2).map(([k, v]) => [Number(k), v]));

function nameprep(label) {
  // Map: table B.1 to nothing, B.2 case folding.
  let chars = [];
  for (const c of label) {
    if (inB1(c.codePointAt(0))) continue;
    const cp = c.codePointAt(0);
    const mapped = B2.get(cp);
    chars.push(mapped !== undefined ? mapped : c);
  }
  label = chars.join('');
  // Normalize: NFKC using Python's ucd_3_2_0. JavaScript's NFKC (Unicode
  // 15) differs from Unicode 3.2 for a handful of code points; the ones in
  // the IDN range agree in practice.
  label = label.normalize('NFKC');
  // Prohibit.
  for (const c of label) {
    const cp = c.codePointAt(0);
    if (
      inC12(cp) || inC22(cp) || inC3(cp) || inC4(cp) || inC5(cp) ||
      inC6(cp) || inC7(cp) || inC8(cp) || inC9(cp)
    ) {
      throw new UnicodeError(pyReprChar(c));
    }
  }
  // Bidi.
  const randAL = [...label].map((x) => inD1(x.codePointAt(0)));
  if (randAL.some(Boolean)) {
    if ([...label].some((x) => inD2(x.codePointAt(0)))) {
      throw new UnicodeError('Violation of BIDI requirement 2');
    }
    if (!randAL[0] || !randAL[randAL.length - 1]) {
      throw new UnicodeError('Violation of BIDI requirement 3');
    }
  }
  return label;
}

// Python repr of a character: quote if printable.
function pyReprChar(c) {
  const cp = c.codePointAt(0);
  if (cp >= 0x20 && cp < 0x7f) return `Invalid character '${c}'`;
  if (cp < 0x100) return `Invalid character '\\x${cp.toString(16).padStart(2, '0')}'`;
  if (cp < 0x10000) return `Invalid character '\\u${cp.toString(16).padStart(4, '0')}'`;
  return `Invalid character '\\U${cp.toString(16).padStart(8, '0')}'`;
}

function toASCII(label) {
  // Step 1: try ASCII.
  if (/^[\x00-\x7f]*$/.test(label)) {
    if (label.length > 0 && label.length < 64) {
      return label;
    }
    throw new UnicodeError('label empty or too long');
  }
  // Step 2: nameprep.
  label = nameprep(label);
  // Step 4: try ASCII again.
  if (/^[\x00-\x7f]*$/.test(label)) {
    if (label.length > 0 && label.length < 64) {
      return label;
    }
    throw new UnicodeError('label empty or too long');
  }
  // Step 5: ACE prefix check.
  if (label.startsWith('xn--')) {
    throw new UnicodeError('Label starts with ACE prefix');
  }
  // Step 6: punycode.
  const encoded = punycodeEncode(label);
  // Step 7: prepend prefix.
  const full = 'xn--' + encoded;
  if (full.length > 0 && full.length < 64) {
    return full;
  }
  throw new UnicodeError('label empty or too long');
}

function toUnicode(label) {
  // label is an ASCII string (from bytes).
  // Step 3: ACE prefix check.
  if (!label.startsWith('xn--')) {
    return label;
  }
  // Step 4: remove prefix.
  const label1 = label.slice(4);
  // Step 5: punycode decode (errors wrapped like str.decode does).
  let result;
  try {
    result = punycodeDecode(Buffer.from(label1, 'latin1'), 'strict');
  } catch (e) {
    if (e instanceof UnicodeError) {
      throw new UnicodeError(
        `decoding with 'punycode' codec failed (UnicodeError: ${e.message})`
      );
    }
    throw e;
  }
  // Step 6: ToASCII.
  const label2 = toASCII(result);
  // Step 7: round-trip check.
  if (label.toLowerCase() !== label2) {
    throw new UnicodeError(
      `('IDNA does not round-trip', ${pyBytesRepr(label)}, ${pyBytesRepr(label2)})`
    );
  }
  return result;
}

function pyBytesRepr(s) {
  // Python repr of a bytes object containing printable ASCII.
  let out = "b'";
  for (const c of s) {
    const cp = c.codePointAt(0);
    if (c === "'") out += "\\'";
    else if (c === '\\') out += '\\\\';
    else if (cp >= 0x20 && cp < 0x7f) out += c;
    else if (cp === 0x0a) out += '\\n';
    else if (cp === 0x0d) out += '\\r';
    else if (cp === 0x09) out += '\\t';
    else out += `\\x${cp.toString(16).padStart(2, '0')}`;
  }
  return out + "'";
}

// ---------------------------------------------------------------------------
// Codec entry points.

export function decodePunycode(bytes, errors = 'strict') {
  if (errors !== 'strict' && errors !== 'replace' && errors !== 'ignore') {
    throw new UnicodeError('Unsupported error handling ' + errors);
  }
  return punycodeDecode(bytes, errors);
}

// CPython's encodings/idna.py IncrementalDecoder._buffer_decode (final=True):
//   input = str(input, "ascii"); labels = input.split(".")
//   if labels[-1] == "": trailing_dot = "."; del labels[-1]
//   result = [ToUnicode(label) for label in labels]
//   return ".".join(result) + trailing_dot
export function decodeIdna(bytes, errors = 'strict') {
  if (errors !== 'strict') {
    throw new UnicodeError('Unsupported error handling ' + errors);
  }
  if (bytes.length === 0) return '';
  // Must be ASCII: the whole input, with absolute error positions.
  let text = '';
  for (let i = 0; i < bytes.length; i++) {
    const b = bytes[i];
    if (b >= 0x80) {
      throw new UnicodeDecodeError('ascii', bytes, i, i + 1, 'ordinal not in range(128)');
    }
    text += String.fromCharCode(b);
  }
  let labels = text.split('.');
  let trailingDot = '';
  if (labels.length && labels[labels.length - 1] === '') {
    trailingDot = '.';
    labels = labels.slice(0, -1);
  }
  const result = [];
  for (const label of labels) {
    result.push(toUnicode(label));
  }
  return result.join('.') + trailingDot;
}
