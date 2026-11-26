'use strict';

// The big endian java.nio.ByteBuffer operations HdrHistogram encoding uses,
// including the underflow/overflow failures of the original.

const {
  bufferUnderflowException,
  bufferOverflowException,
  illegalArgumentException,
  indexOutOfBoundsException,
} = require('../java/throwable');

class ByteBuffer {
  constructor(bytes, limit = bytes.length) {
    this.bytes = bytes;
    this.view = new DataView(bytes.buffer, bytes.byteOffset, bytes.length);
    this.position = 0;
    this.limit = limit;
  }

  static allocate(capacity) {
    if (!Number.isSafeInteger(capacity) || capacity < 0) {
      throw illegalArgumentException();
    }
    return new ByteBuffer(new Uint8Array(capacity));
  }

  static wrap(bytes) {
    return new ByteBuffer(bytes);
  }

  get capacity() {
    return this.bytes.length;
  }

  remaining() {
    return this.limit - this.position;
  }

  clear() {
    this.position = 0;
    this.limit = this.bytes.length;
  }

  array() {
    return this.bytes;
  }

  requireRemaining(count) {
    if (this.position + count > this.limit) {
      throw bufferUnderflowException();
    }
  }

  requireRoom(count) {
    if (this.position + count > this.limit) {
      throw bufferOverflowException();
    }
  }

  get() {
    this.requireRemaining(1);
    return this.view.getInt8(this.position++);
  }

  getInt() {
    this.requireRemaining(4);
    const value = this.view.getInt32(this.position, false);
    this.position += 4;
    return value;
  }

  getIntAt(index) {
    if (index < 0 || index + 4 > this.limit) {
      throw indexOutOfBoundsException();
    }
    return this.view.getInt32(index, false);
  }

  getLong() {
    this.requireRemaining(8);
    const value = this.view.getBigInt64(this.position, false);
    this.position += 8;
    return value;
  }

  getDouble() {
    this.requireRemaining(8);
    const value = this.view.getFloat64(this.position, false);
    this.position += 8;
    return value;
  }

  put(byteValue) {
    this.requireRoom(1);
    this.view.setInt8(this.position++, Number(BigInt.asIntN(8, BigInt(byteValue))));
  }

  putInt(value) {
    this.requireRoom(4);
    this.view.setInt32(this.position, value | 0, false);
    this.position += 4;
  }

  putIntAt(index, value) {
    this.view.setInt32(index, value | 0, false);
  }

  putLong(value) {
    this.requireRoom(8);
    this.view.setBigInt64(this.position, BigInt.asIntN(64, value), false);
    this.position += 8;
  }

  putDouble(value) {
    this.requireRoom(8);
    this.view.setFloat64(this.position, value, false);
    this.position += 8;
  }

  putBytes(source, offset, length) {
    this.requireRoom(length);
    this.bytes.set(source.subarray(offset, offset + length), this.position);
    this.position += length;
  }
}

module.exports = { ByteBuffer };
