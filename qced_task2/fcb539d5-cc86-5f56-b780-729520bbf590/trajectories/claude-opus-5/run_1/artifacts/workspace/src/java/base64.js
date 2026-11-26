/**
 * `java.util.Base64` basic encoder and decoder, including JDK 8's rejection
 * messages, which HdrHistogram's log format surfaces for malformed payloads.
 */

import { IllegalArgumentException } from './exceptions.js';

const ALPHABET = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';

const FROM_BASE64 = new Int8Array(256).fill(-1);
for (let i = 0; i < ALPHABET.length; i++) {
  FROM_BASE64[ALPHABET.charCodeAt(i)] = i;
}
FROM_BASE64['='.charCodeAt(0)] = -2;

/** `Base64.getEncoder().encodeToString(byte[])`. */
function printBase64Binary(bytes) {
  return Buffer.from(bytes.buffer, bytes.byteOffset, bytes.length).toString('base64');
}

/** `java.lang.Integer.toString(int, 16)` of a signed byte, for the error text. */
function signedByteHex(value) {
  const signed = value > 127 ? value - 256 : value;
  return signed < 0 ? `-${(-signed).toString(16)}` : signed.toString(16);
}

/** `Base64.getDecoder().decode(String)`. */
function parseBase64Binary(text) {
  const src = Buffer.from(text, 'latin1');
  const length = src.length;
  if (length === 0) return new Uint8Array(0);
  if (length < 2) {
    throw new IllegalArgumentException(
      'Input byte[] should at least have 2 bytes for base64 bytes',
    );
  }
  const dst = new Uint8Array(3 * Math.ceil(length / 4) + 3);

  let sp = 0;
  let dp = 0;
  let bits = 0;
  let shiftto = 18;
  while (sp < length) {
    const raw = src[sp++];
    const value = FROM_BASE64[raw];
    if (value < 0) {
      if (value === -2) {
        if ((shiftto === 6 && (sp === length || src[sp++] !== 0x3d)) || shiftto === 18) {
          throw new IllegalArgumentException('Input byte array has wrong 4-byte ending unit');
        }
        break;
      }
      throw new IllegalArgumentException(`Illegal base64 character ${signedByteHex(raw)}`);
    }
    bits |= value << shiftto;
    shiftto -= 6;
    if (shiftto < 0) {
      dst[dp++] = (bits >> 16) & 0xff;
      dst[dp++] = (bits >> 8) & 0xff;
      dst[dp++] = bits & 0xff;
      shiftto = 18;
      bits = 0;
    }
  }
  if (shiftto === 6) {
    dst[dp++] = (bits >> 16) & 0xff;
  } else if (shiftto === 0) {
    dst[dp++] = (bits >> 16) & 0xff;
    dst[dp++] = (bits >> 8) & 0xff;
  } else if (shiftto === 12) {
    throw new IllegalArgumentException('Last unit does not have enough valid bits');
  }
  if (sp < length) {
    throw new IllegalArgumentException(`Input byte array has incorrect ending byte at ${sp}`);
  }
  return dst.subarray(0, dp);
}

export { printBase64Binary, parseBase64Binary };
