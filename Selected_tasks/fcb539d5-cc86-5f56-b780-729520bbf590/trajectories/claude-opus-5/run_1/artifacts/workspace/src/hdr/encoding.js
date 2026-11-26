'use strict';

// ZigZag LEB128-64b9B encoding, the strict java.util.Base64 codec and the
// java.util.zip.Deflater/Inflater behaviour HdrHistogram log payloads need.

const pako = require('pako');

const {
  illegalArgumentException,
  dataFormatException,
  arrayIndexOutOfBoundsException,
} = require('../java/throwable');
const { toLong, toUnsignedLong } = require('../java/lang');

const ZigZagEncoding = {
  putLong(buffer, value) {
    const encoded = toLong((toLong(value) << 1n) ^ (toLong(value) >> 63n));
    const unsigned = (shift) => toUnsignedLong(encoded) >> BigInt(shift);
    if (unsigned(7) === 0n) {
      buffer.put(encoded);
      return;
    }
    buffer.put((encoded & 0x7fn) | 0x80n);
    for (const shift of [7, 14, 21, 28, 35, 42, 49]) {
      if (unsigned(shift + 7) === 0n) {
        buffer.put(unsigned(shift));
        return;
      }
      buffer.put(unsigned(shift) | 0x80n);
    }
    buffer.put(unsigned(56));
  },

  getLong(buffer) {
    let next = BigInt(buffer.get());
    let value = next & 0x7fn;
    for (const shift of [7, 14, 21, 28, 35, 42, 49]) {
      if ((next & 0x80n) === 0n) {
        return fromZigZag(value);
      }
      next = BigInt(buffer.get());
      value = toLong(value | ((next & 0x7fn) << BigInt(shift)));
    }
    if ((next & 0x80n) !== 0n) {
      next = BigInt(buffer.get());
      value = toLong(value | (next << 56n));
    }
    return fromZigZag(value);
  },
};

function fromZigZag(value) {
  return toLong((toUnsignedLong(value) >> 1n) ^ -(value & 1n));
}

const BASE64_ALPHABET = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';
const BASE64_INVERSE = new Int8Array(256).fill(-1);
for (let index = 0; index < BASE64_ALPHABET.length; index++) {
  BASE64_INVERSE[BASE64_ALPHABET.charCodeAt(index)] = index;
}
BASE64_INVERSE['='.charCodeAt(0)] = -2;

/** java.util.Base64.getEncoder().encodeToString(byte[]) */
function printBase64Binary(bytes) {
  return Buffer.from(bytes).toString('base64');
}

/** java.util.Base64.getDecoder().decode(String) */
function parseBase64Binary(text) {
  // Base64.Decoder.decode(String) encodes the string as ISO-8859-1 first, which
  // turns every character beyond U+00FF into '?'.
  const source = new Uint8Array(text.length);
  for (let index = 0; index < text.length; index++) {
    const code = text.charCodeAt(index);
    source[index] = code > 0xff ? 0x3f : code;
  }
  const output = new Uint8Array(base64OutLength(source));
  let outputIndex = 0;
  let bits = 0;
  let shift = 18;
  let sourceIndex = 0;
  while (sourceIndex < source.length) {
    let value = BASE64_INVERSE[source[sourceIndex++]];
    if (value < 0) {
      if (value === -2) {
        if ((shift === 6 && (sourceIndex === source.length
          || source[sourceIndex++] !== 0x3d)) || shift === 18) {
          throw illegalArgumentException('Input byte array has wrong 4-byte ending unit');
        }
        break;
      }
      throw illegalArgumentException(
        `Illegal base64 character ${(source[sourceIndex - 1] << 24 >> 24).toString(16)}`,
      );
    }
    bits |= value << shift;
    shift -= 6;
    if (shift < 0) {
      output[outputIndex++] = (bits >> 16) & 0xff;
      output[outputIndex++] = (bits >> 8) & 0xff;
      output[outputIndex++] = bits & 0xff;
      shift = 18;
      bits = 0;
    }
  }
  if (shift === 6) {
    output[outputIndex++] = (bits >> 16) & 0xff;
  } else if (shift === 0) {
    output[outputIndex++] = (bits >> 16) & 0xff;
    output[outputIndex++] = (bits >> 8) & 0xff;
  } else if (shift === 12) {
    throw illegalArgumentException('Last unit does not have enough valid bits');
  }
  return outputIndex === output.length ? output : output.subarray(0, outputIndex);
}

function base64OutLength(source) {
  const length = source.length;
  if (length === 0) {
    return 0;
  }
  if (length < 2) {
    throw illegalArgumentException('Input byte[] should at least have 2 bytes for base64 bytes');
  }
  let paddings = 0;
  if (source[length - 1] === 0x3d) {
    paddings++;
    if (source[length - 2] === 0x3d) {
      paddings++;
    }
  }
  if (paddings === 0 && (length & 0x3) !== 0) {
    paddings = 4 - (length & 0x3);
  }
  return 3 * (((length + 3) / 4) | 0) - paddings;
}

/**
 * Deflater(level) over a complete input, as HdrHistogram compresses. pako is a
 * port of zlib and produces the same bytes as the JVM's Deflater, which the
 * compressed histogram payloads of a log are compared against.
 */
function deflate(bytes, level) {
  return pako.deflate(bytes, { level });
}

// Inflater.inflate() does not fail on a truncated stream, it simply returns
// fewer bytes; only corrupt input is a DataFormatException.
const Z_BUF_ERROR = -5;

/**
 * An Inflater: a partially consumable decompressed stream over a byte range of
 * a buffer.
 */
class Inflater {
  constructor(bytes, offset, length) {
    if (offset < 0 || length < 0 || offset > bytes.length - length) {
      throw arrayIndexOutOfBoundsException();
    }
    this.input = bytes.subarray(offset, offset + length);
    this.output = null;
    this.consumed = 0;
  }

  inflate(target) {
    if (this.output === null) {
      const inflater = new pako.Inflate();
      const chunks = [];
      let totalLength = 0;
      inflater.onData = (chunk) => {
        chunks.push(chunk);
        totalLength += chunk.length;
      };
      inflater.push(this.input, true);
      if (inflater.err < 0 && inflater.err !== Z_BUF_ERROR) {
        throw dataFormatException(inflater.msg);
      }
      this.output = new Uint8Array(totalLength);
      let offset = 0;
      for (const chunk of chunks) {
        this.output.set(chunk, offset);
        offset += chunk.length;
      }
    }
    const count = Math.min(target.length, this.output.length - this.consumed);
    if (count > 0) {
      target.set(this.output.subarray(this.consumed, this.consumed + count), 0);
      this.consumed += count;
    }
    return count > 0 ? count : 0;
  }
}

module.exports = {
  ZigZagEncoding,
  printBase64Binary,
  parseBase64Binary,
  deflate,
  Inflater,
};
