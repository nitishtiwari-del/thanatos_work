'use strict';
/*
 * gzip.GzipFile(fileobj=BytesIO(data)).read() with CPython's exact
 * behaviour: multi-member streams, zero padding, and the exact
 * BadGzipFile / EOFError messages the original prints.
 */

const zlib = require('zlib');
const { PyError } = require('./pycompat');

const FEXTRA = 1;
const FNAME = 4;
const FCOMMENT = 8;
const FHCRC = 2;

class BadGzipFile extends PyError {
  constructor(message) {
    super('BadGzipFile', message);
  }
}

class EOFError extends PyError {
  constructor() {
    super('EOFError', 'Compressed file ended before the end-of-stream ' +
      'marker was reached');
  }
}

/** repr() of a Python bytes object, as CPython prints it. */
function pyBytesRepr(data) {
  let out = "b'";
  for (const byte of data) {
    const ch = String.fromCharCode(byte);
    if (byte === 0x27) {
      out += "\\'";
    } else if (byte === 0x5c) {
      out += '\\\\';
    } else if (byte >= 0x20 && byte < 0x7f) {
      out += ch;
    } else if (byte === 0x0a) {
      out += '\\n';
    } else if (byte === 0x0d) {
      out += '\\r';
    } else if (byte === 0x09) {
      out += '\\t';
    } else {
      out += '\\x' + byte.toString(16).padStart(2, '0');
    }
  }
  return out + "'";
}

/** Read exactly n bytes at pos, raising EOFError like _read_exact. */
function readExact(data, pos, n) {
  if (pos + n > data.length) {
    // CPython only raises once nothing more can be read.
    if (pos >= data.length) {
      throw new EOFError();
    }
    throw new EOFError();
  }
  return data.slice(pos, pos + n);
}

/**
 * _read_gzip_header: returns the offset after the header, or null when the
 * input ended cleanly.
 */
function readGzipHeader(data, pos) {
  if (pos >= data.length) return null;
  const magicEnd = Math.min(pos + 2, data.length);
  const magic = data.slice(pos, magicEnd);
  if (magic.length === 0) return null;
  if (magic.length !== 2 || magic[0] !== 0x1f || magic[1] !== 0x8b) {
    throw new BadGzipFile('Not a gzipped file (' + pyBytesRepr(magic) + ')');
  }
  const rest = readExact(data, pos + 2, 8);
  const method = rest[0];
  const flag = rest[1];
  if (method !== 8) {
    throw new BadGzipFile('Unknown compression method');
  }
  let offset = pos + 2 + 8;
  if (flag & FEXTRA) {
    const lenBytes = readExact(data, offset, 2);
    const extraLen = lenBytes[0] + (lenBytes[1] << 8);
    readExact(data, offset + 2, extraLen);
    offset += 2 + extraLen;
  }
  if (flag & FNAME) {
    while (offset < data.length && data[offset] !== 0) offset++;
    offset++;
  }
  if (flag & FCOMMENT) {
    while (offset < data.length && data[offset] !== 0) offset++;
    offset++;
  }
  if (flag & FHCRC) {
    readExact(data, offset, 2);
    offset += 2;
  }
  return offset;
}

/** Find the end of the raw deflate stream at [pos, data.length). */
function findDeflateEnd(data, pos) {
  const body = data.slice(pos);
  try {
    zlib.inflateRawSync(body);
  } catch (e) {
    return null;
  }
  if (body.length === 0) return null;
  // Binary search the smallest prefix that inflates cleanly.
  let low = 1;
  let high = body.length;
  while (low < high) {
    const mid = Math.floor((low + high) / 2);
    try {
      zlib.inflateRawSync(body.slice(0, mid));
      high = mid;
    } catch (e) {
      low = mid + 1;
    }
  }
  return pos + low;
}

/** CRC32 of the decompressed data, like zlib.crc32. */
function crc32(data) {
  return zlib.crc32(data) >>> 0;
}

/**
 * GzipFile(fileobj=BytesIO(data)).read(): decompress every member.
 */
function gzipRead(data) {
  const out = [];
  let pos = 0;
  for (;;) {
    const headerEnd = readGzipHeader(data, pos);
    if (headerEnd === null) break;
    pos = headerEnd;
    const end = findDeflateEnd(data, pos);
    if (end === null) {
      throw new EOFError();
    }
    let decompressed;
    try {
      decompressed = zlib.inflateRawSync(data.slice(pos, end));
    } catch (e) {
      throw new EOFError();
    }
    if (end + 8 > data.length) {
      throw new EOFError();
    }
    const trailer = data.slice(end, end + 8);
    const storedCrc = trailer.readUInt32LE(0);
    const storedSize = trailer.readUInt32LE(4);
    const computedCrc = crc32(decompressed);
    if (storedCrc !== computedCrc) {
      throw new BadGzipFile('CRC check failed ' + hex(storedCrc) +
        ' != ' + hex(computedCrc));
    }
    if (storedSize !== (decompressed.length & 0xffffffff)) {
      throw new BadGzipFile('Incorrect length of data produced');
    }
    pos = end + 8;
    // Consume zero padding before the next member.
    while (pos < data.length && data[pos] === 0) pos++;
    out.push(decompressed);
  }
  return Buffer.concat(out);
}

/** hex() of a Python int, as used in the CRC error message. */
function hex(value) {
  return '0x' + (value >>> 0).toString(16);
}

module.exports = { gzipRead, BadGzipFile, EOFError, pyBytesRepr };
