'use strict';

import zlib from 'node:zlib';
import { IllegalArgumentException, DataFormatException, BufferUnderflowException } from './longmath.js';

const ALPHABET = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';

// java.util.Base64.getEncoder() encoding of a byte array.
export function base64Encode(bytes) {
  let out = '';
  const len = bytes.length;
  let i = 0;
  for (; i + 2 < len; i += 3) {
    const n = (bytes[i] << 16) | (bytes[i + 1] << 8) | bytes[i + 2];
    out += ALPHABET[(n >> 18) & 63] + ALPHABET[(n >> 12) & 63] + ALPHABET[(n >> 6) & 63] + ALPHABET[n & 63];
  }
  const rem = len - i;
  if (rem === 1) {
    const n = bytes[i] << 16;
    out += ALPHABET[(n >> 18) & 63] + ALPHABET[(n >> 12) & 63] + '==';
  } else if (rem === 2) {
    const n = (bytes[i] << 16) | (bytes[i + 1] << 8);
    out += ALPHABET[(n >> 18) & 63] + ALPHABET[(n >> 12) & 63] + ALPHABET[(n >> 6) & 63] + '=';
  }
  return out;
}

// Decodes base64 exactly as java.util.Base64.getDecoder().decode(String) does
// on JDK 8 (ISO-8859-1 byte extraction, outLength checks, decode0, error text).
export function base64Decode(str) {
  // str.getBytes(ISO_8859_1): chars above 0xff are unmappable and become '?'.
  const bytes = new Array(str.length);
  for (let i = 0; i < str.length; i++) {
    const c = str.charCodeAt(i);
    bytes[i] = c <= 0xff ? c : 0x3f;
  }

  // Decoder.outLength():
  const sl = bytes.length;
  if (sl === 0) return Buffer.alloc(0);
  if (sl < 2) {
    throw new IllegalArgumentException('Input byte array has wrong 4-byte ending unit');
  }
  let paddings = 0;
  if (bytes[sl - 1] === 0x3d) {
    paddings++;
    if (bytes[sl - 2] === 0x3d) paddings++;
  }
  const len = sl - paddings;
  if ((len & 0x3) === 1) {
    throw new IllegalArgumentException('Input byte array has wrong 4-byte ending unit');
  }

  // Decoder.decode0():
  const out = [];
  let bits = 0;
  let shiftto = 18; // position of the first byte of the current 24-bit block
  let sp = 0;
  while (sp < sl) {
    const b = bytes[sp++];
    if (b === 0x3d /* '=' */) {
      if (shiftto === 6 && (sp === sl || bytes[sp++] !== 0x3d)) {
        throw new IllegalArgumentException('Input byte array has wrong 4-byte ending unit');
      }
      break;
    }
    const v = DECODE_TABLE[b];
    if (v < 0) {
      const signed = b >= 0x80 ? b - 0x100 : b; // src[sp - 1] is a signed byte
      throw new IllegalArgumentException('Illegal base64 character ' + signed.toString(16));
    }
    bits |= v << shiftto;
    shiftto -= 6;
    if (shiftto < 0) {
      out.push((bits >> 16) & 0xff, (bits >> 8) & 0xff, bits & 0xff);
      shiftto = 18;
      bits = 0;
    }
  }
  if (shiftto === 6) { // xx (with or without '=' padding): one output byte
    out.push((bits >> 16) & 0xff);
  } else if (shiftto === 0) { // xxx (with or without '=' padding): two output bytes
    out.push((bits >> 16) & 0xff, (bits >> 8) & 0xff);
  }
  if (shiftto === 12) { // a dangling single character is never a valid ending
    throw new IllegalArgumentException('Input byte array has wrong 4-byte ending unit');
  }
  return Buffer.from(out);
}

const DECODE_TABLE = (() => {
  const t = new Int8Array(256).fill(-1);
  for (let i = 0; i < ALPHABET.length; i++) t[ALPHABET.charCodeAt(i)] = i;
  return t;
})();


// ---------------------------------------------------------------------------
// java.util.zip.Deflater / Inflater emulation, limited to the single-shot use
// pattern of AbstractHistogram's encode/decode paths.
// ---------------------------------------------------------------------------

export const BEST_COMPRESSION = 9;

export function deflate(bytes) {
  return zlib.deflateSync(bytes, { level: BEST_COMPRESSION });
}

// Emulates a sequence of Inflater.inflate(byte[]) calls: the decompressed data
// is produced (and the adler32 verified) the same way zlib does it, but the
// caller may cut it off at any point exactly like a limited output buffer.
export class Inflater {
  constructor() {
    this.output = null; // full decompressed bytes, or an error
    this.err = null;
    this.pos = 0;
  }

  setInput(bytes) {
    try {
      this.output = zlib.inflateSync(bytes, { finishFlush: zlib.constants.Z_SYNC_FLUSH });
    } catch (e) {
      this.err = new DataFormatException(e.message);
      this.output = Buffer.alloc(0);
    }
  }

  // Equivalent of inflate(byte[] b): fills as much as fits, returns the count.
  inflate(capacity) {
    if (this.err) throw this.err;
    const avail = this.output.length - this.pos;
    const n = Math.min(capacity, avail);
    const slice = this.output.subarray(this.pos, this.pos + n);
    this.pos += n;
    return slice;
  }
}

