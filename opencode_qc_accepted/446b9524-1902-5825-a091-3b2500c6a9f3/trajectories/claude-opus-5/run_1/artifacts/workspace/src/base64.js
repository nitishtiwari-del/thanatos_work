'use strict';

const { PyError } = require('./pyerror');

const ALPHABET = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';

/** base64.b64decode(), including the errors binascii raises. */
function b64decode(text) {
  if (typeof text !== 'string') {
    throw new PyError(
      'TypeError',
      `argument should be a bytes-like object or ASCII string, not '${text === null ? 'NoneType' : typeof text}'`
    );
  }
  for (const ch of text) {
    if (ch.codePointAt(0) > 127) {
      throw new PyError('ValueError', 'string argument should contain only ASCII characters');
    }
  }

  const bytes = [];
  let quadPos = 0;
  let leftchar = 0;
  let pads = 0;
  let done = false;
  for (const ch of text) {
    if (ch === '=') {
      if (quadPos >= 2) {
        pads += 1;
        if (quadPos + pads >= 4) {
          done = true;
          break;
        }
      }
      continue;
    }
    const value = ALPHABET.indexOf(ch);
    if (value < 0) continue;
    pads = 0;
    if (quadPos === 0) {
      leftchar = value;
      quadPos = 1;
    } else if (quadPos === 1) {
      bytes.push(((leftchar << 2) | (value >> 4)) & 0xff);
      leftchar = value & 0x0f;
      quadPos = 2;
    } else if (quadPos === 2) {
      bytes.push(((leftchar << 4) | (value >> 2)) & 0xff);
      leftchar = value & 0x03;
      quadPos = 3;
    } else {
      bytes.push(((leftchar << 6) | value) & 0xff);
      leftchar = 0;
      quadPos = 0;
    }
  }

  if (!done && quadPos !== 0) {
    if (quadPos === 1) {
      const count = Math.floor(bytes.length / 3) * 4 + 1;
      throw new PyError(
        'binascii.Error',
        `Invalid base64-encoded string: number of data characters (${count}) ` +
          'cannot be 1 more than a multiple of 4'
      );
    }
    throw new PyError('binascii.Error', 'Incorrect padding');
  }

  return Buffer.from(bytes);
}

module.exports = { b64decode };
