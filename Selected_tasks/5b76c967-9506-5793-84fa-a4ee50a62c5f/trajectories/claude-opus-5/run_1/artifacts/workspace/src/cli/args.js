// Port of `clap_lex`: looking at one command line argument as a flag, a value or an escape.
// Arguments are byte strings, which may hold data that is not valid UTF-8.

import { toStringLossy, toStringStrict } from '../os.js';

const DASH = 0x2d;
const EQUALS = 0x3d;

// The length of the longest prefix of `bytes` that is valid UTF-8 (`Utf8Error::valid_up_to`).
function validUtf8Prefix(bytes) {
  let i = 0;
  while (i < bytes.length) {
    const first = bytes[i];
    let size;
    let lowest;
    if (first < 0x80) {
      size = 1;
      lowest = 0;
    } else if (first >= 0xc2 && first <= 0xdf) {
      size = 2;
      lowest = 0x80;
    } else if (first >= 0xe0 && first <= 0xef) {
      size = 3;
      lowest = 0x800;
    } else if (first >= 0xf0 && first <= 0xf4) {
      size = 4;
      lowest = 0x10000;
    } else {
      return i;
    }
    if (i + size > bytes.length) {
      return i;
    }
    let code = first & (0xff >> (size + 1));
    for (let k = 1; k < size; k += 1) {
      const next = bytes[i + k];
      if ((next & 0xc0) !== 0x80) {
        return i;
      }
      code = (code << 6) | (next & 0x3f);
    }
    if (code < lowest || code > 0x10ffff || (code >= 0xd800 && code <= 0xdfff)) {
      return i;
    }
    i += size;
  }
  return i;
}

function characterSize(byte) {
  if (byte < 0x80) {
    return 1;
  }
  if (byte < 0xe0) {
    return 2;
  }
  if (byte < 0xf0) {
    return 3;
  }
  return 4;
}

// `ShortFlags`.
export class ShortFlags {
  constructor(bytes) {
    this.bytes = bytes;
    this.offset = 0;
    this.validLength = validUtf8Prefix(bytes);
  }

  nextFlag() {
    if (this.offset < this.validLength) {
      const size = characterSize(this.bytes[this.offset]);
      const character = this.bytes.subarray(this.offset, this.offset + size).toString('utf8');
      this.offset += size;
      return { character, invalid: null };
    }
    if (this.offset < this.bytes.length) {
      const invalid = this.bytes.subarray(this.offset);
      this.offset = this.bytes.length;
      return { character: null, invalid };
    }
    return null;
  }

  // `clone().next_value_os()`: everything that is left, without advancing.
  peekValue() {
    return this.offset < this.bytes.length ? this.bytes.subarray(this.offset) : null;
  }

  isEmpty() {
    return this.offset >= this.bytes.length;
  }
}

export class ParsedArg {
  constructor(bytes) {
    this.bytes = bytes;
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

  // `to_long`: the flag (which may not be valid UTF-8) and an attached value.
  toLong() {
    if (this.bytes.length < 2 || this.bytes[0] !== DASH || this.bytes[1] !== DASH) {
      return null;
    }
    const remainder = this.bytes.subarray(2);
    if (remainder.length === 0) {
      return null;
    }
    const split = remainder.indexOf(EQUALS);
    const flag = split < 0 ? remainder : remainder.subarray(0, split);
    const value = split < 0 ? null : remainder.subarray(split + 1);
    return { flag, name: toStringStrict(flag), value };
  }

  // `to_short`.
  toShort() {
    if (this.bytes.length === 0 || this.bytes[0] !== DASH) {
      return null;
    }
    const remainder = this.bytes.subarray(1);
    if (remainder.length === 0 || remainder[0] === DASH) {
      return null;
    }
    return new ShortFlags(remainder);
  }

  // `to_value`: `null` when the argument is not valid UTF-8.
  value() {
    return toStringStrict(this.bytes);
  }

  // `display`.
  display() {
    return toStringLossy(this.bytes);
  }
}

export class ArgCursor {
  constructor(bytesList) {
    this.items = bytesList.map((bytes) => new ParsedArg(bytes));
    this.position = 0;
  }

  next() {
    if (this.position >= this.items.length) {
      return null;
    }
    const item = this.items[this.position];
    this.position += 1;
    return item;
  }

  // `remaining`, without moving the cursor.
  remaining() {
    return this.items.slice(this.position);
  }
}
