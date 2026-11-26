/**
 * HdrHistogram's `ZigZagEncoding` and the zlib wrappers that stand in for
 * `java.util.zip.Deflater`/`Inflater`. Node's zlib is the same deflate
 * implementation Java uses, so compressed payloads are byte-identical.
 */

import zlib from 'node:zlib';
import { DataFormatException } from '../java/exceptions.js';

const MASK_64 = (value) => BigInt.asUintN(64, value);

/** `ZigZagEncoding.putLong`: LEB128-64b9B with zig-zag encoding. */
function putLong(buffer, value) {
  const signed = BigInt.asIntN(64, typeof value === 'bigint' ? value : BigInt(value));
  const v = MASK_64((signed << 1n) ^ (signed >> 63n));
  const byteAt = (shift) => Number((v >> BigInt(shift)) & 0xffn);
  const zeroAbove = (shift) => v >> BigInt(shift) === 0n;

  if (zeroAbove(7)) {
    buffer.put(byteAt(0));
    return;
  }
  buffer.put(byteAt(0) | 0x80);
  for (const shift of [7, 14, 21, 28, 35, 42, 49]) {
    if (zeroAbove(shift + 7)) {
      buffer.put(byteAt(shift));
      return;
    }
    buffer.put(byteAt(shift) | 0x80);
  }
  buffer.put(byteAt(56));
}

/** `ZigZagEncoding.getLong`, returning a BigInt. */
function getLong(buffer) {
  let v = BigInt(buffer.get());
  let value = v & 0x7fn;
  let shift = 7;
  while ((v & 0x80n) !== 0n && shift <= 49) {
    v = BigInt(buffer.get());
    value |= (v & 0x7fn) << BigInt(shift);
    shift += 7;
  }
  if ((v & 0x80n) !== 0n) {
    // The ninth byte contributes all eight of its bits, sign included.
    v = BigInt(buffer.get());
    value |= v << 56n;
  }
  value = BigInt.asIntN(64, value);
  return BigInt.asIntN(64, (MASK_64(value) >> 1n) ^ -(value & 1n));
}

/** `Deflater`-compatible compression; level 9 is `Deflater.BEST_COMPRESSION`. */
function deflate(bytes, level) {
  return zlib.deflateSync(Buffer.from(bytes.buffer, bytes.byteOffset, bytes.length), { level });
}

/**
 * `Inflater.inflate` semantics: returns everything that could be decompressed,
 * tolerating a truncated stream the way Java's Inflater does (it simply asks
 * for more input), and reporting corrupt data as a `DataFormatException`.
 */
function inflate(bytes) {
  try {
    return zlib.inflateSync(Buffer.from(bytes.buffer, bytes.byteOffset, bytes.length), {
      finishFlush: zlib.constants.Z_SYNC_FLUSH,
    });
  } catch (e) {
    throw new DataFormatException(e.message);
  }
}

export { putLong, getLong, deflate, inflate };
