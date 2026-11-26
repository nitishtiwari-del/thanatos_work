// Port of Python 3.11's codecs: lookup, normalization and decoders that
// reproduce CPython's decode behaviour and UnicodeDecodeError messages.
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';

const _dir = dirname(fileURLToPath(import.meta.url));
const DATA = JSON.parse(readFileSync(join(_dir, 'codec-data.json'), 'utf8'));
import { decodeIso2022, decodeHz } from './iso2022.js';
import { decodeUtf7 } from './utf7.js';
import { decodeIdna, decodePunycode } from './idna.js';

export class LookupError extends Error {
  constructor(msg) {
    super(msg);
    this.name = 'LookupError';
  }
}

// CPython's UnicodeDecodeError.__str__:
//   "'%s' codec can't decode byte 0x%02x in position %zd: %s"     (end == start+1)
//   "'%s' codec can't decode bytes in position %zd-%zd: %s"       (otherwise)
export class UnicodeDecodeError extends Error {
  constructor(encoding, bytes, start, end, reason) {
    let msg;
    if (end === start + 1) {
      const b = bytes[start];
      msg = `'${encoding}' codec can't decode byte 0x${b
        .toString(16)
        .padStart(2, '0')} in position ${start}: ${reason}`;
    } else {
      msg = `'${encoding}' codec can't decode bytes in position ${start}-${end - 1}: ${reason}`;
    }
    super(msg);
    this.name = 'UnicodeDecodeError';
    this.encoding = encoding;
    this.start = start;
    this.end = end;
    this.reason = reason;
  }
}

export class UnicodeError extends Error {
  constructor(msg) {
    super(msg);
    this.name = 'UnicodeError';
  }
}

export class RuntimeError extends Error {
  constructor(msg) {
    super(msg);
    this.name = 'RuntimeError';
  }
}

// Python's encodings.normalize_encoding: lowercase, spaces/hyphens to '_'.
export function normalizeEncoding(encoding) {
  let s = '';
  for (const ch of encoding) {
    if (ch === ' ' || ch === '-') s += '_';
    else s += ch.toLowerCase();
  }
  return s;
}

const _cache = new Map();

function classify(canonical) {
  switch (canonical) {
    case 'ascii':
      return 'ascii';
    case 'utf_8':
      return 'utf8';
    case 'utf_8_sig':
      return 'utf8sig';
    case 'utf_16':
      return 'utf16';
    case 'utf_16_le':
      return 'utf16le';
    case 'utf_16_be':
      return 'utf16be';
    case 'utf_32':
      return 'utf32';
    case 'utf_32_le':
      return 'utf32le';
    case 'utf_32_be':
      return 'utf32be';
    case 'utf_7':
      return 'utf7';
    case 'unicode_escape':
      return 'unicode-escape';
    case 'raw_unicode_escape':
      return 'raw-unicode-escape';
    case 'idna':
      return 'idna';
    case 'punycode':
      return 'punycode';
    case 'undefined':
      return 'undefined';
    case 'hz':
      return 'hz';
    default:
      if (canonical.startsWith('iso2022')) return 'iso2022';
      if (canonical in DATA.single_byte) return 'single';
      if (canonical in DATA.multibyte) return 'multi';
      return 'unknown';
  }
}

/**
 * Look up a codec. Returns an object describing it, or throws LookupError
 * with CPython's exact messages.
 */
export function lookup(name) {
  if (typeof name !== 'string') {
    throw new TypeError('Codec search must be a str');
  }
  const norm = normalizeEncoding(name);
  if (_cache.has(norm)) return _cache.get(norm);

  const canonical = DATA.aliases[norm];
  if (canonical === undefined) {
    if (DATA.nontext.includes(norm)) {
      throw new LookupError(
        `'${norm}' is not a text encoding; use codecs.decode() to handle arbitrary codecs`
      );
    }
    throw new LookupError(`unknown encoding: ${name}`);
  }

  const display = DATA.display[canonical];
  const codec = {
    name: canonical,
    display,
    family: classify(canonical),
    errname: DATA.errname[canonical] || display,
  };
  if (codec.family === 'single') {
    codec.table = DATA.single_byte[canonical];
  } else if (codec.family === 'multi') {
    const mb = DATA.multibyte[canonical];
    codec.t2 = mb.t2;
    codec.t3 = mb.t3;
    codec.byteclass = mb.byteclass;
    codec.single = mb.single;
    codec.t2map = null;
    codec.t3map = null;
  }
  _cache.set(norm, codec);
  return codec;
}

/**
 * Look up a codec for a text stream (open()/reconfigure() semantics). These
 * raise CPython's io.TextIOWrapper errors for non-text codecs and unknown
 * encodings, and reject non-text codecs.
 */
export function lookupText(name) {
  const norm = normalizeEncoding(name);
  if (DATA.nontext.includes(norm)) {
    throw new LookupError(
      `'${name}' is not a text encoding; use codecs.open() to handle arbitrary codecs`
    );
  }
  return lookup(name);
}

/**
 * Decode a whole stream's bytes the way a Python text stream does: utf-16
 * and utf-32 require a BOM (the incremental decoder raises "does not start
 * with BOM" when the buffer decodes without one).
 */
export function decodeStream(bytes, encoding) {
  const codec = lookupText(encoding);
  if (codec.family === 'utf16') {
    return decodeUtf16Stream(bytes, 'utf-16');
  }
  if (codec.family === 'utf32') {
    return decodeUtf32Stream(bytes, 'utf-32');
  }
  if (codec.family === 'undefined') {
    throw new UnicodeError('undefined encoding');
  }
  return decode(bytes, encoding);
}

function decodeUtf16Stream(bytes, name) {
  if (bytes.length === 0) return '';
  if (bytes.length < 2) {
    throw new UnicodeDecodeError(`${name}-le`, bytes, 0, 1, 'truncated data');
  }
  if (bytes[0] === 0xff && bytes[1] === 0xfe) {
    return decodeUtf16(bytes, 'le', 2);
  }
  if (bytes[0] === 0xfe && bytes[1] === 0xff) {
    return decodeUtf16(bytes, 'be', 2);
  }
  // No BOM: decode as native (little) endian; on success raise the BOM error.
  const r = decodeUtf16(bytes, 'le');
  throw new UnicodeError(`${name.toUpperCase()} stream does not start with BOM`);
}

function decodeUtf32Stream(bytes, name) {
  if (bytes.length === 0) return '';
  if (bytes.length < 4) {
    throw new UnicodeDecodeError(`${name}-le`, bytes, 0, bytes.length, 'truncated data');
  }
  if (bytes[0] === 0xff && bytes[1] === 0xfe && bytes[2] === 0 && bytes[3] === 0) {
    return decodeUtf32(bytes, 'le', 4);
  }
  if (bytes[0] === 0 && bytes[1] === 0 && bytes[2] === 0xfe && bytes[3] === 0xff) {
    return decodeUtf32(bytes, 'be', 4);
  }
  const r = decodeUtf32(bytes, 'le');
  throw new UnicodeError(`${name.toUpperCase()} stream does not start with BOM`);
}

// ---------------------------------------------------------------------------
// Decoders

export function decode(bytes, encoding) {
  const codec = lookupText(encoding);
  switch (codec.family) {
    case 'ascii':
      return decodeAscii(bytes);
    case 'utf8':
      return decodeUtf8(bytes, 'utf-8', 0);
    case 'utf8sig':
      return decodeUtf8(bytes, 'utf-8', checkBomUtf8(bytes) ? 3 : 0);
    case 'utf16':
      return decodeUtf16(bytes, null);
    case 'utf16le':
      return decodeUtf16(bytes, 'le');
    case 'utf16be':
      return decodeUtf16(bytes, 'be');
    case 'utf32':
      return decodeUtf32(bytes, null);
    case 'utf32le':
      return decodeUtf32(bytes, 'le');
    case 'utf32be':
      return decodeUtf32(bytes, 'be');
    case 'single':
      return decodeSingle(bytes, codec);
    case 'multi':
      return decodeMulti(bytes, codec);
    case 'unicode-escape':
      return decodeUnicodeEscape(bytes, false);
    case 'raw-unicode-escape':
      return decodeUnicodeEscape(bytes, true);
    case 'iso2022':
      return decodeIso2022(bytes, codec);
    case 'hz':
      return decodeHz(bytes);
    case 'utf7':
      return decodeUtf7(bytes);
    case 'idna':
      return decodeIdna(bytes);
    case 'punycode':
      return decodePunycode(bytes);
    case 'undefined':
      throw new UnicodeError(
        "decoding with 'undefined' codec failed (UnicodeError: undefined encoding)"
      );
    default:
      throw new LookupError(`unknown encoding: ${encoding}`);
  }
}

function decodeAscii(bytes) {
  let out = '';
  for (let i = 0; i < bytes.length; i++) {
    const b = bytes[i];
    if (b >= 0x80) {
      throw new UnicodeDecodeError('ascii', bytes, i, i + 1, 'ordinal not in range(128)');
    }
    out += String.fromCharCode(b);
  }
  return out;
}

function decodeUtf8(bytes, name, startPos) {
  let out = '';
  const base = startPos;
  let i = startPos;
  const len = bytes.length;
  while (i < len) {
    const b = bytes[i];
    if (b < 0x80) {
      out += String.fromCharCode(b);
      i++;
      continue;
    }
    let n;
    let cp;
    let minCont; // minimum value of the first continuation byte
    let maxCont = 0xbf; // maximum value of the first continuation byte
    if (b < 0xc2 || b > 0xf4) {
      throw new UnicodeDecodeError(name, bytes, i - base, i - base + 1, 'invalid start byte');
    } else if (b < 0xe0) {
      n = 1;
      cp = b & 0x1f;
      minCont = 0x80;
    } else if (b < 0xf0) {
      n = 2;
      cp = b & 0x0f;
      if (b === 0xe0) {
        minCont = 0xa0; // no overlong
      } else if (b === 0xed) {
        minCont = 0x80;
        maxCont = 0x9f; // no surrogates
      } else {
        minCont = 0x80;
      }
    } else {
      n = 3;
      cp = b & 0x07;
      if (b === 0xf0) {
        minCont = 0x90; // no overlong
      } else if (b === 0xf4) {
        minCont = 0x80;
        maxCont = 0x8f; // max U+10FFFF
      } else {
        minCont = 0x80;
      }
    }
    // Validate the first continuation byte before checking truncation.
    if (i + 1 >= len) {
      throw new UnicodeDecodeError(name, bytes, i - base, len - base, 'unexpected end of data');
    }
    const c1 = bytes[i + 1];
    if (c1 < minCont || c1 > maxCont) {
      throw new UnicodeDecodeError(
        name,
        bytes,
        i - base,
        i - base + 1,
        'invalid continuation byte'
      );
    }
    if (i + n >= len) {
      throw new UnicodeDecodeError(name, bytes, i - base, len - base, 'unexpected end of data');
    }
    cp = (cp << 6) | (c1 & 0x3f);
    // Remaining continuation bytes: 10xxxxxx only.
    for (let j = 2; j <= n; j++) {
      const cb = bytes[i + j];
      if ((cb & 0xc0) !== 0x80) {
        throw new UnicodeDecodeError(
          name,
          bytes,
          i - base,
          i + j - base,
          'invalid continuation byte'
        );
      }
      cp = (cp << 6) | (cb & 0x3f);
    }
    out += String.fromCodePoint(cp);
    i += n + 1;
  }
  return out;
}

function checkBomUtf8(bytes) {
  return bytes.length >= 3 && bytes[0] === 0xef && bytes[1] === 0xbb && bytes[2] === 0xbf;
}

function decodeUtf16(bytes, endian, base) {
  let start = base | 0;
  if (endian === null) {
    if (bytes.length - start >= 2) {
      if (bytes[start] === 0xff && bytes[start + 1] === 0xfe) {
        endian = 'le';
        start += 2;
      } else if (bytes[start] === 0xfe && bytes[start + 1] === 0xff) {
        endian = 'be';
        start += 2;
      }
    }
    if (endian === null) endian = 'le';
  }
  const name = `utf-16-${endian}`;
  let out = '';
  const len = bytes.length;
  let i = start;
  while (i < len) {
    if (i + 2 > len) {
      throw new UnicodeDecodeError(name, bytes, i, i + 1, 'truncated data');
    }
    let w;
    if (endian === 'le') w = bytes[i] | (bytes[i + 1] << 8);
    else w = (bytes[i] << 8) | bytes[i + 1];
    if (w >= 0xd800 && w <= 0xdbff) {
      if (i + 4 > len) {
        throw new UnicodeDecodeError(name, bytes, i, len, 'unexpected end of data');
      }
      let w2;
      if (endian === 'le') w2 = bytes[i + 2] | (bytes[i + 3] << 8);
      else w2 = (bytes[i + 2] << 8) | bytes[i + 3];
      if (w2 < 0xdc00 || w2 > 0xdfff) {
        throw new UnicodeDecodeError(name, bytes, i, i + 2, 'illegal UTF-16 surrogate');
      }
      const cp = 0x10000 + ((w - 0xd800) << 10) + (w2 - 0xdc00);
      out += String.fromCodePoint(cp);
      i += 4;
    } else if (w >= 0xdc00 && w <= 0xdfff) {
      throw new UnicodeDecodeError(name, bytes, i, i + 2, 'illegal encoding');
    } else {
      out += String.fromCharCode(w);
      i += 2;
    }
  }
  return out;
}

function decodeUtf32(bytes, endian, base) {
  let start = base | 0;
  if (endian === null) {
    if (bytes.length - start >= 4) {
      if (bytes[start] === 0xff && bytes[start + 1] === 0xfe && bytes[start + 2] === 0 && bytes[start + 3] === 0) {
        endian = 'le';
        start += 4;
      } else if (bytes[start] === 0 && bytes[start + 1] === 0 && bytes[start + 2] === 0xfe && bytes[start + 3] === 0xff) {
        endian = 'be';
        start += 4;
      }
    }
    if (endian === null) endian = 'le';
  }
  const name = `utf-32-${endian}`;
  let out = '';
  const len = bytes.length;
  let i = start;
  while (i < len) {
    if (i + 4 > len) {
      throw new UnicodeDecodeError(name, bytes, i, len, 'truncated data');
    }
    let cp;
    if (endian === 'le') {
      cp = (bytes[i] | (bytes[i + 1] << 8) | (bytes[i + 2] << 16) | (bytes[i + 3] << 24)) >>> 0;
    } else {
      cp = ((bytes[i] << 24) | (bytes[i + 1] << 16) | (bytes[i + 2] << 8) | bytes[i + 3]) >>> 0;
    }
    if (cp > 0x10ffff || (cp >= 0xd800 && cp <= 0xdfff)) {
      throw new UnicodeDecodeError(name, bytes, i, i + 4, 'code point not in range(0x110000)');
    }
    out += String.fromCodePoint(cp);
    i += 4;
  }
  return out;
}

function decodeSingle(bytes, codec) {
  const table = codec.table;
  const errname = codec.errname;
  let out = '';
  for (let i = 0; i < bytes.length; i++) {
    const cp = table[bytes[i]];
    if (cp === null || cp === undefined) {
      throw new UnicodeDecodeError(errname, bytes, i, i + 1, 'character maps to <undefined>');
    }
    out += String.fromCharCode(cp);
  }
  return out;
}

function ensure2map(codec) {
  if (codec.t2map === null) {
    const m = new Map();
    for (const [k, v] of Object.entries(codec.t2)) {
      m.set(parseInt(k, 16), v);
    }
    codec.t2map = m;
  }
  return codec.t2map;
}

function ensure3map(codec) {
  if (codec.t3 !== null && codec.t3 !== undefined && codec.t3map === null) {
    const m = new Map();
    for (const [k, v] of Object.entries(codec.t3)) {
      m.set(parseInt(k, 16), v);
    }
    codec.t3map = m;
  }
  return codec.t3map;
}

function decodeMulti(bytes, codec) {
  const errname = codec.errname;
  const map = ensure2map(codec);
  const map3 = ensure3map(codec);
  const has3 = map3 !== null && map3.size > 0;
  let out = '';
  const len = bytes.length;
  let i = 0;
  const isGb18030 = codec.name === 'gb18030';
  while (i < len) {
    const b = bytes[i];
    const cls = codec.byteclass[b];
    if (cls === 'S') {
      out += String.fromCodePoint(codec.single[b]);
      i++;
      continue;
    }
    if (cls === 'L') {
      // 3-byte sequence (euc family SS3 lead).
      if (b === 0x8f && has3) {
        if (i + 1 >= len) {
          throw new UnicodeDecodeError(
            errname,
            bytes,
            i,
            i + 1,
            'incomplete multibyte sequence'
          );
        }
        if (i + 2 >= len) {
          throw new UnicodeDecodeError(
            errname,
            bytes,
            i,
            i + 2,
            'incomplete multibyte sequence'
          );
        }
        const k3 = (bytes[i + 1] << 8) | bytes[i + 2];
        const cp3 = map3.get(k3);
        if (cp3 !== undefined) {
          out += String.fromCodePoint(cp3);
          i += 3;
          continue;
        }
        throw new UnicodeDecodeError(errname, bytes, i, i + 1, 'illegal multibyte sequence');
      }
      if (i + 1 >= len) {
        throw new UnicodeDecodeError(
          errname,
          bytes,
          i,
          i + 1,
          'incomplete multibyte sequence'
        );
      }
      const b2 = bytes[i + 1];
      const key = (b << 8) | b2;
      const cp = map.get(key);
      if (cp !== undefined) {
        out += String.fromCodePoint(cp);
        i += 2;
        continue;
      }
      if (isGb18030 && b2 >= 0x30 && b2 <= 0x39) {
        // 4-byte sequence: bytes 2 and 4 in 0x30-0x39, 3 in 0x81-0xFE.
        const avail = len - i;
        if (avail < 4) {
          throw new UnicodeDecodeError(
            errname,
            bytes,
            i,
            i + avail,
            'incomplete multibyte sequence'
          );
        }
        const b3 = bytes[i + 2];
        const b4 = bytes[i + 3];
        if (b3 >= 0x81 && b3 <= 0xfe && b4 >= 0x30 && b4 <= 0x39) {
          const row = (b - 0x81) * 10 + (b2 - 0x30);
          const col = (b3 - 0x81) * 10 + (b4 - 0x30);
          const cp4 = gb18030Lookup(row, col);
          if (cp4 !== null) {
            out += String.fromCodePoint(cp4);
            i += 4;
            continue;
          }
        }
        throw new UnicodeDecodeError(errname, bytes, i, i + 1, 'illegal multibyte sequence');
      }
      throw new UnicodeDecodeError(errname, bytes, i, i + 1, 'illegal multibyte sequence');
    }
    throw new UnicodeDecodeError(errname, bytes, i, i + 1, 'illegal multibyte sequence');
  }
  return out;
}

// gb18030 4-byte linear segment lookup: row -> [[col, cp], ...]
let _gbRows = null;
function gb18030Lookup(row, col) {
  if (_gbRows === null) {
    _gbRows = new Map();
    for (const [k, segs] of Object.entries(DATA.gb18030)) {
      _gbRows.set(Number(k), segs);
    }
  }
  const segs = _gbRows.get(row);
  if (segs === undefined) return null;
  let lo = 0;
  let hi = segs.length - 1;
  while (lo <= hi) {
    const mid = (lo + hi) >> 1;
    const segCol = segs[mid][0];
    const segCp = segs[mid][1];
    if (col < segCol) {
      hi = mid - 1;
    } else {
      const nextCol = mid + 1 < segs.length ? segs[mid + 1][0] : Infinity;
      if (col < nextCol) {
        return segCp + (col - segCol);
      }
      lo = mid + 1;
    }
  }
  return null;
}

// unicode_escape / raw_unicode_escape decoders (bytes -> str).
function decodeUnicodeEscape(bytes, raw) {
  const s = bytes.toString('latin1');
  const name = raw ? 'rawunicodeescape' : 'unicodeescape';
  let out = '';
  let i = 0;
  const len = s.length;
  while (i < len) {
    const c = s[i];
    if (c !== '\\') {
      out += c;
      i++;
      continue;
    }
    if (i + 1 >= len) {
      out += '\\';
      i++;
      continue;
    }
    const n = s[i + 1];
    if (n === 'u' && !raw) {
      const hex = s.slice(i + 2, i + 6);
      if (hex.length < 4 || !/^[0-9a-fA-F]{4}$/.test(hex)) {
        if (hex.length < 4 && /^[0-9a-fA-F]*$/.test(hex)) {
          throw new UnicodeDecodeError(name, bytes, i, i + 5, 'truncated \\uXXXX escape');
        }
        throw new UnicodeDecodeError(name, bytes, i, i + 1, 'malformed \\N character escape');
      }
      out += String.fromCharCode(parseInt(hex, 16));
      i += 6;
      continue;
    }
    if (n === 'U' && !raw) {
      const hex = s.slice(i + 2, i + 10);
      if (hex.length < 8 || !/^[0-9a-fA-F]{8}$/.test(hex)) {
        if (hex.length < 8 && /^[0-9a-fA-F]*$/.test(hex)) {
          throw new UnicodeDecodeError(name, bytes, i, i + 9, 'truncated \\UXXXXXXXX escape');
        }
        throw new UnicodeDecodeError(name, bytes, i, i + 1, 'malformed \\N character escape');
      }
      const cp = parseInt(hex, 16);
      if (cp > 0x10ffff) {
        throw new UnicodeDecodeError(name, bytes, i, i + 1, 'illegal Unicode character');
      }
      out += String.fromCodePoint(cp);
      i += 10;
      continue;
    }
    if (n === 'x') {
      const hex = s.slice(i + 2, i + 4);
      if (hex.length < 2 || !/^[0-9a-fA-F]{2}$/.test(hex)) {
        if (raw) {
          out += '\\x';
          i += 2;
          continue;
        }
        if (hex.length < 2 && /^[0-9a-fA-F]*$/.test(hex)) {
          throw new UnicodeDecodeError(name, bytes, i, i + 3, 'truncated \\xXX escape');
        }
        throw new UnicodeDecodeError(name, bytes, i, i + 1, 'malformed \\N character escape');
      }
      out += String.fromCharCode(parseInt(hex, 16));
      i += 4;
      continue;
    }
    if (n === 'N' && !raw) {
      const close = s.indexOf('}', i + 2);
      if (close === -1) {
        throw new UnicodeDecodeError(name, bytes, i, i + 2, 'malformed \\N character escape');
      }
      const charName = s.slice(i + 2, close);
      const cp = unicodedataLookup(charName);
      if (cp === null) {
        throw new UnicodeDecodeError(name, bytes, i, i + 2, 'unknown Unicode character name');
      }
      out += String.fromCodePoint(cp);
      i = close + 1;
      continue;
    }
    switch (n) {
      case 'n':
        out += '\n';
        break;
      case 't':
        out += '\t';
        break;
      case 'r':
        out += '\r';
        break;
      case 'a':
        out += '\x07';
        break;
      case 'b':
        out += '\x08';
        break;
      case 'f':
        out += '\x0c';
        break;
      case 'v':
        out += '\x0b';
        break;
      case '0':
      case '1':
      case '2':
      case '3':
      case '4':
      case '5':
      case '6':
      case '7': {
        let oct = '';
        let j = i + 1;
        while (j < len && oct.length < 3 && /[0-7]/.test(s[j])) {
          oct += s[j];
          j++;
        }
        out += String.fromCharCode(parseInt(oct, 8));
        i = j;
        continue;
      }
      default:
        out += n;
        break;
    }
    i += 2;
  }
  return out;
}

// A minimal \N{...} lookup for the few names commonly used.
function unicodedataLookup(name) {
  const aliases = {
    NUL: 0,
    'LINE FEED': 10,
    NEWLINE: 10,
    'CARRIAGE RETURN': 13,
    SPACE: 32,
    BULLET: 0x2022,
    HYPHEN: 0x2010,
    'MINUS SIGN': 0x2212,
    'EM DASH': 0x2014,
    'EN DASH': 0x2013,
    'LEFT SINGLE QUOTATION MARK': 0x2018,
    'RIGHT SINGLE QUOTATION MARK': 0x2019,
    'LEFT DOUBLE QUOTATION MARK': 0x201c,
    'RIGHT DOUBLE QUOTATION MARK': 0x201d,
    ELLIPSIS: 0x2026,
    'DEGREE SIGN': 0xb0,
    'EURO SIGN': 0x20ac,
    'MICRO SIGN': 0xb5,
    'LATIN SMALL LETTER E WITH ACUTE': 0xe9,
    'LATIN SMALL LETTER A WITH ACUTE': 0xe1,
  };
  return name in aliases ? aliases[name] : null;
}
