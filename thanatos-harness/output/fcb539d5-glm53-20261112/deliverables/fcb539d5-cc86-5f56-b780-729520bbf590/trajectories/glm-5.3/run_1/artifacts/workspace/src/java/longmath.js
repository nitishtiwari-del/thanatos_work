'use strict';

// Java long (64-bit signed) arithmetic helpers built on BigInt.

const MASK64 = (1n << 64n) - 1n;
export const LONG_MAX = (1n << 63n) - 1n;
export const LONG_MIN = -(1n << 63n);

export function toLong(v) {
  // Emulate Java's 64-bit two's complement wrap-around.
  return BigInt.asIntN(64, v & MASK64);
}

export function longToNumber(v) {
  return Number(BigInt.asIntN(64, v));
}

// Emulate Java's (long) cast from double: truncate toward zero, saturate at long range.
export function doubleToLong(d) {
  if (Number.isNaN(d)) return 0n;
  if (d === Infinity) return LONG_MAX;
  if (d === -Infinity) return LONG_MIN;
  const t = Math.trunc(d);
  if (t >= 9223372036854775808) return LONG_MAX; // 2^63
  if (t <= -9223372036854775809) return LONG_MIN;
  return BigInt(t);
}

// Emulate Java's (int) cast from double.
export function doubleToInt(d) {
  if (Number.isNaN(d)) return 0;
  return Math.trunc(d) | 0;
}

export function shl(value, n) {
  return BigInt.asIntN(64, value << BigInt(n));
}

export function shrUnsigned(value, n) {
  return BigInt.asUintN(64, value) >> BigInt(n);
}

export function shr(value, n) {
  return BigInt.asIntN(64, value >> BigInt(n));
}

// Java's Long.numberOfLeadingZeros for a 64 bit value (BigInt or exact Number).
export function numberOfLeadingZeros(value) {
  const v = typeof value === 'bigint' ? BigInt.asUintN(64, value) : (BigInt(Math.trunc(value)) & MASK64);
  if (v === 0n) return 64;
  const hi = Number(v >> 32n);
  if (hi !== 0) return Math.clz32(hi);
  const lo = Number(v);
  return 32 + Math.clz32(lo);
}

export class ArrayIndexOutOfBoundsException extends Error {
  constructor(message) {
    super(message);
    this.name = 'java.lang.ArrayIndexOutOfBoundsException';
  }
}
export class IllegalArgumentException extends Error {
  constructor(message) {
    super(message);
    this.name = 'java.lang.IllegalArgumentException';
  }
}
export class IllegalStateException extends Error {
  constructor(message) {
    super(message);
    this.name = 'java.lang.IllegalStateException';
  }
}
export class RuntimeException extends Error {
  constructor(message) {
    super(message);
    this.name = 'java.lang.RuntimeException';
  }
}
export class NoSuchElementException extends Error {
  constructor(message) {
    super(message);
    this.name = 'java.util.NoSuchElementException';
  }
}
export class InputMismatchException extends Error {
  constructor(message) {
    super(message);
    this.name = 'java.util.InputMismatchException';
  }
}
export class NumberFormatException extends Error {
  constructor(message) {
    super(message);
    this.name = 'java.lang.NumberFormatException';
  }
}
export class FileNotFoundException extends Error {
  constructor(message) {
    super(message);
    this.name = 'java.io.FileNotFoundException';
  }
}
export class DataFormatException extends Error {
  constructor(message) {
    super(message);
    this.name = 'java.util.zip.DataFormatException';
  }
}
export class BufferUnderflowException extends Error {
  constructor(message) {
    super(message);
    this.name = 'java.nio.BufferUnderflowException';
  }
}

// Renders a thrown error the way Java's e.toString() does for the exceptions we model.
export function exceptionToString(e) {
  const name = e && e.name !== undefined ? e.name : 'java.lang.RuntimeException';
  const msg = e && e.message;
  return msg === undefined || msg === '' ? name : name + ': ' + msg;
}
