'use strict';
/*
 * base64.b64decode() with binascii.a2b_base64()'s semantics: characters
 * outside the alphabet are skipped, misplaced padding is ignored, and the
 * two failures the decoder reports use CPython's messages.
 */

const { PyError, ValueError } = require('./pycompat');

const ALPHABET = new Int8Array(128).fill(-1);
{
  const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';
  for (let i = 0; i < chars.length; i++) {
    ALPHABET[chars.charCodeAt(i)] = i;
  }
}

/** binascii.Error. */
class BinasciiError extends PyError {
  constructor(message) {
    super('binascii.Error', message);
  }
}

/**
 * base64.b64decode(s) for a string, buffer or null.
 * @param {string|Buffer|null} input
 * @returns {Buffer}
 */
function b64decode(input) {
  if (input === null || input === undefined) {
    throw new PyError('TypeError',
      "argument should be a bytes-like object or ASCII string, not 'NoneType'");
  }
  if (typeof input === 'string') {
    // str input is first encoded with the ASCII codec.
    for (const ch of input) {
      if (ch.codePointAt(0) > 0x7f) {
        throw new ValueError('string argument should contain only ASCII characters');
      }
    }
  }
  const text = Buffer.isBuffer(input) ? input.toString('latin1') : input;

  let total = 0;
  const quad = [];
  let pendingPad = false;
  let stopped = false;
  const out = [];

  const emit = (values, byteCount) => {
    let bits = 0;
    for (const v of values) {
      bits = (bits << 6) | v;
    }
    if (byteCount === 3) {
      out.push((bits >> 16) & 0xff, (bits >> 8) & 0xff, bits & 0xff);
    } else if (byteCount === 2) {
      out.push((bits >> 10) & 0xff, (bits >> 2) & 0xff);
    } else if (byteCount === 1) {
      out.push((bits >> 4) & 0xff);
    }
  };

  for (const ch of text) {
    if (stopped) {
      break;
    }
    const code = ch.charCodeAt(0);
    if (code < 128 && ALPHABET[code] !== -1) {
      total++;
      pendingPad = false;
      quad.push(ALPHABET[code]);
      if (quad.length === 4) {
        emit(quad, 3);
        quad.length = 0;
      }
    } else if (ch === '=') {
      if (pendingPad && quad.length === 2) {
        emit(quad, 1);
        quad.length = 0;
        stopped = true;
      } else if (quad.length === 3) {
        emit(quad, 2);
        quad.length = 0;
        stopped = true;
      } else if (quad.length === 2) {
        pendingPad = true;
      }
      // Zero or one data characters: the padding is ignored.
    }
  }

  if (!stopped) {
    if (quad.length === 1) {
      throw new BinasciiError('Invalid base64-encoded string: number of data characters (' +
        total + ') cannot be 1 more than a multiple of 4');
    }
    if (quad.length === 2 || quad.length === 3) {
      throw new BinasciiError('Incorrect padding');
    }
  }

  return Buffer.from(out);
}

module.exports = { b64decode, BinasciiError };
