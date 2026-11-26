// Splitting of raw command line arguments, as clap_lex 1.1.0 does it.

import { toStr, toStringLossy, validUpTo } from '../utf8.js';

const DASH = 0x2d;
const EQUALS = 0x3d;

/** One raw argument: bytes, which need not be valid UTF-8. */
export class RawArg {
  constructor(bytes) {
    this.bytes = bytes;
  }

  /** The argument as it is displayed in messages, with lossy conversion. */
  get display() {
    return toStringLossy(this.bytes);
  }

  /** The argument as text, or null if it is not valid UTF-8. */
  toValue() {
    return toStr(this.bytes);
  }

  isEscape() {
    return this.bytes.length === 2 && this.bytes[0] === DASH && this.bytes[1] === DASH;
  }

  isStdio() {
    return this.bytes.length === 1 && this.bytes[0] === DASH;
  }

  isLong() {
    return this.bytes.length > 2 && this.bytes[0] === DASH && this.bytes[1] === DASH;
  }

  isShort() {
    return this.bytes.length > 1 && this.bytes[0] === DASH && this.bytes[1] !== DASH;
  }

  /** A long flag with its attached value: `--flag` or `--flag=value`. */
  toLong() {
    if (!this.isLong()) return null;
    const remainder = this.bytes.subarray(2);
    const equals = remainder.indexOf(EQUALS);
    const flag = equals < 0 ? remainder : remainder.subarray(0, equals);
    const value = equals < 0 ? null : remainder.subarray(equals + 1);
    return { flag: toStr(flag), flagDisplay: toStringLossy(flag), value };
  }

  /** The short flags of an argument like `-abc`. */
  toShort() {
    if (!this.isShort()) return null;
    return new ShortFlags(this.bytes.subarray(1));
  }
}

/** Walks the short flags of one argument. */
export class ShortFlags {
  constructor(bytes) {
    this.bytes = bytes;
    this.validEnd = validUpTo(bytes);
    this.position = 0;
  }

  clone() {
    const copy = new ShortFlags(this.bytes);
    copy.position = this.position;
    return copy;
  }

  isEmpty() {
    return this.position >= this.bytes.length;
  }

  /** The next flag: `{ flag }`, `{ invalid }` for invalid UTF-8, or null. */
  nextFlag() {
    if (this.position < this.validEnd) {
      const text = this.bytes.subarray(this.position, this.validEnd).toString('utf8');
      const flag = String.fromCodePoint(text.codePointAt(0));
      this.position += Buffer.byteLength(flag, 'utf8');
      return { flag };
    }
    if (this.position < this.bytes.length) {
      const invalid = this.bytes.subarray(this.position);
      this.position = this.bytes.length;
      return { invalid };
    }
    return null;
  }

  /** Everything left of the argument, as the value of the current flag. */
  nextValue() {
    if (this.position >= this.bytes.length) return null;
    const value = this.bytes.subarray(this.position);
    this.position = this.bytes.length;
    return value;
  }
}
