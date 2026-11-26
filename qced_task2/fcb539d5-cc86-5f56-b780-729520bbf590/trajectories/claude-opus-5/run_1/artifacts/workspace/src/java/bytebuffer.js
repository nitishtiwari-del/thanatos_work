/**
 * The big-endian subset of `java.nio.ByteBuffer` that HdrHistogram's encoding
 * uses, with Java's underflow and overflow exceptions.
 */

import { JavaThrowable } from './exceptions.js';

class BufferUnderflowException extends JavaThrowable {
  constructor() {
    super('java.nio.BufferUnderflowException', null);
  }
}

class BufferOverflowException extends JavaThrowable {
  constructor() {
    super('java.nio.BufferOverflowException', null);
  }
}

class ByteBuffer {
  constructor(bytes) {
    this.array = bytes;
    this.view = new DataView(bytes.buffer, bytes.byteOffset, bytes.length);
    this.position = 0;
    this.limit = bytes.length;
  }

  static allocate(capacity) {
    return new ByteBuffer(new Uint8Array(capacity));
  }

  static wrap(bytes) {
    return new ByteBuffer(bytes);
  }

  get capacity() {
    return this.array.length;
  }

  remaining() {
    return this.limit - this.position;
  }

  clear() {
    this.position = 0;
    this.limit = this.array.length;
    return this;
  }

  #require(count) {
    if (this.position + count > this.limit) throw new BufferUnderflowException();
  }

  #room(count) {
    if (this.position + count > this.limit) throw new BufferOverflowException();
  }

  get() {
    this.#require(1);
    return this.view.getInt8(this.position++);
  }

  put(value) {
    this.#room(1);
    this.view.setInt8(this.position++, value & 0xff);
    return this;
  }

  getInt(index) {
    if (index !== undefined) return this.view.getInt32(index, false);
    this.#require(4);
    const value = this.view.getInt32(this.position, false);
    this.position += 4;
    return value;
  }

  putInt(indexOrValue, maybeValue) {
    if (maybeValue !== undefined) {
      this.view.setInt32(indexOrValue, maybeValue | 0, false);
      return this;
    }
    this.#room(4);
    this.view.setInt32(this.position, indexOrValue | 0, false);
    this.position += 4;
    return this;
  }

  /** Reads a `long` as a Number; exact for magnitudes below 2^53. */
  getLong() {
    this.#require(8);
    const value = this.view.getBigInt64(this.position, false);
    this.position += 8;
    return Number(value);
  }

  putLong(value) {
    this.#room(8);
    this.view.setBigInt64(this.position, BigInt.asIntN(64, BigInt(value)), false);
    this.position += 8;
    return this;
  }

  getDouble() {
    this.#require(8);
    const value = this.view.getFloat64(this.position, false);
    this.position += 8;
    return value;
  }

  putDouble(value) {
    this.#room(8);
    this.view.setFloat64(this.position, value, false);
    this.position += 8;
    return this;
  }
}

export { ByteBuffer, BufferUnderflowException, BufferOverflowException };
