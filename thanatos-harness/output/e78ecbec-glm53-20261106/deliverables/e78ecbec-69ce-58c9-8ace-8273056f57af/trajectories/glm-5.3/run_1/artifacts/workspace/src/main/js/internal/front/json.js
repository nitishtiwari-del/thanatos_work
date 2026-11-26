/*
  Licensed to the Apache Software Foundation (ASF) under one
  or more contributor license agreements.  See the NOTICE file distributed with
  this work for additional information regarding copyright ownership.  The ASF licenses this file to You under the
  Apache License, Version 2.0 (the "License"); you may not use this file except in compliance with
  the License.  You may obtain a copy of the License at

      https://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
 */

/**
 * The JSON the command reads and writes: every number of a request is a double, the response is written as ASCII
 * with the escapes the reference gives, and objects keep the order their members were given in.
 */

import { Double, parseDouble } from '../java/numbers.js';
import { javaClassName } from '../java/objects.js';
import { IllegalStateException, RequestError } from './protocol.js';

/**
 * Reads one JSON text, as the reference's reader does: white space around values, objects that keep the order of
 * their members, numbers parsed as doubles and strings whose escapes are the ones the JSON grammar names.
 *
 * @param {string} text the JSON text
 * @returns {*} the value it holds
 */
export function read(text) {
  const reader = new JsonReader(text);
  reader.ws();
  const value = reader.value();
  reader.ws();
  if (reader.i !== text.length) {
    throw new RequestError('malformed JSON');
  }
  return value;
}

/**
 * Writes a value as the JSON the response holds: ASCII only, with the escapes the reference gives, objects in the
 * order their members were added and numbers as the integers, doubles and strings they are.
 *
 * @param {Object} out the text to append to
 * @param {*} v the value to write
 */
export function write(out, v) {
  if (v === null || v === undefined) {
    out.append('null');
  } else if (typeof v === 'boolean' || typeof v === 'number') {
    out.append(String(v));
  } else if (typeof v === 'string') {
    quote(out, v);
  } else if (v instanceof Map) {
    out.append('{');
    let first = true;
    for (const [key, value] of v) {
      if (!first) {
        out.append(',');
      }
      first = false;
      quote(out, key);
      out.append(':');
      write(out, value);
    }
    out.append('}');
  } else if (Array.isArray(v)) {
    out.append('[');
    let first = true;
    for (const item of v) {
      if (!first) {
        out.append(',');
      }
      first = false;
      write(out, item);
    }
    out.append(']');
  } else if (v instanceof Double) {
    out.append(v.toString());
  } else {
    throw new IllegalStateException(`cannot write ${javaClassName(v)}`);
  }
}

/**
 * The text of a value as JSON, for the error messages that name a value.
 *
 * @param {*} v the value
 * @returns {string} the JSON text
 */
export function toJson(v) {
  const out = stringBuilder();
  write(out, v);
  return out.toString();
}

/**
 * Answers a builder of the text the response writes.
 *
 * @returns {Object} the builder, with {@code append} and {@code toString}
 */
export function stringBuilder() {
  let text = '';
  return {
    append(value) {
      text += value;
      return this;
    },
    toString() {
      return text;
    },
  };
}

/**
 * Writes a string as the JSON string the response holds.
 *
 * @param {Object} out the text to append to
 * @param {string} s the string
 */
function quote(out, s) {
  out.append('"');
  for (let i = 0; i < s.length; i++) {
    const c = s.charAt(i);
    switch (c) {
      case '"':
        out.append('\\"');
        break;
      case '\\':
        out.append('\\\\');
        break;
      case '\b':
        out.append('\\b');
        break;
      case '\t':
        out.append('\\t');
        break;
      case '\n':
        out.append('\\n');
        break;
      case '\f':
        out.append('\\f');
        break;
      case '\r':
        out.append('\\r');
        break;
      default:
        if (c < '\u0020' || c >= '\u007f') {
          out.append(`\\u${c.charCodeAt(0).toString(16).padStart(4, '0')}`);
        } else {
          out.append(c);
        }
        break;
    }
  }
  out.append('"');
}

/**
 * The reader of JSON texts.
 */
class JsonReader {
  s;
  i = 0;

  /**
   * Constructs a reader of a text.
   *
   * @param {string} s the JSON text
   */
  constructor(s) {
    this.s = s;
  }

  /**
   * The error the reader raises for text it cannot read.
   *
   * @returns {RequestError} the error
   */
  bad() {
    return new RequestError('malformed JSON');
  }

  /**
   * Reads the white space between values.
   */
  ws() {
    while (this.i < this.s.length) {
      const c = this.s.charAt(this.i);
      if (c !== ' ' && c !== '\t' && c !== '\n' && c !== '\r') {
        break;
      }
      this.i++;
    }
  }

  /**
   * Reads one value.
   *
   * @returns {*} the value
   */
  value() {
    if (this.i >= this.s.length) {
      throw this.bad();
    }
    const c = this.s.charAt(this.i);
    switch (c) {
      case '{': {
        this.i++;
        const m = new Map();
        this.ws();
        if (this.peek() === '}') {
          this.i++;
          return m;
        }
        while (true) {
          this.ws();
          if (this.peek() !== '"') {
            throw this.bad();
          }
          const k = this.string();
          this.ws();
          if (this.peek() !== ':') {
            throw this.bad();
          }
          this.i++;
          this.ws();
          m.set(k, this.value());
          this.ws();
          const d = this.peek();
          this.i++;
          if (d === '}') {
            return m;
          }
          if (d !== ',') {
            throw this.bad();
          }
        }
      }
      case '[': {
        this.i++;
        const l = [];
        this.ws();
        if (this.peek() === ']') {
          this.i++;
          return l;
        }
        while (true) {
          this.ws();
          l.push(this.value());
          this.ws();
          const d = this.peek();
          this.i++;
          if (d === ']') {
            return l;
          }
          if (d !== ',') {
            throw this.bad();
          }
        }
      }
      case '"':
        return this.string();
      case 't':
        this.literal('true');
        return true;
      case 'f':
        this.literal('false');
        return false;
      case 'n':
        this.literal('null');
        return null;
      default:
        return this.number();
    }
  }

  /**
   * Reads the next character, which the text must hold.
   *
   * @returns {string} the character
   */
  peek() {
    if (this.i >= this.s.length) {
      throw this.bad();
    }
    return this.s.charAt(this.i);
  }

  /**
   * Reads a word the text must hold.
   *
   * @param {string} word the word
   */
  literal(word) {
    if (!this.s.startsWith(word, this.i)) {
      throw this.bad();
    }
    this.i += word.length;
  }

  /**
   * Tests whether the text holds a digit at an index.
   *
   * @param {number} at the index
   * @returns {boolean} whether a digit is there
   */
  digit(at) {
    return at < this.s.length && this.s.charAt(at) >= '0' && this.s.charAt(at) <= '9';
  }

  /**
   * Reads a number, as the double its digits name.
   *
   * @returns {Double} the number
   */
  number() {
    const start = this.i;
    if (this.i < this.s.length && this.s.charAt(this.i) === '-') {
      this.i++;
    }
    if (!this.digit(this.i)) {
      throw this.bad();
    }
    if (this.s.charAt(this.i) === '0') {
      this.i++;
    } else {
      while (this.digit(this.i)) {
        this.i++;
      }
    }
    if (this.i < this.s.length && this.s.charAt(this.i) === '.') {
      this.i++;
      if (!this.digit(this.i)) {
        throw this.bad();
      }
      while (this.digit(this.i)) {
        this.i++;
      }
    }
    if (this.i < this.s.length && (this.s.charAt(this.i) === 'e' || this.s.charAt(this.i) === 'E')) {
      this.i++;
      if (this.i < this.s.length && (this.s.charAt(this.i) === '+' || this.s.charAt(this.i) === '-')) {
        this.i++;
      }
      if (!this.digit(this.i)) {
        throw this.bad();
      }
      while (this.digit(this.i)) {
        this.i++;
      }
    }
    return new Double(parseDouble(this.s.substring(start, this.i)));
  }

  /**
   * Reads a string, with the escapes the JSON grammar names.
   *
   * @returns {string} the string
   */
  string() {
    this.i++;
    let b = '';
    while (true) {
      if (this.i >= this.s.length) {
        throw this.bad();
      }
      const c = this.s.charAt(this.i++);
      if (c === '"') {
        return b;
      }
      if (c < '\u0020') {
        throw this.bad();
      }
      if (c !== '\\') {
        b += c;
        continue;
      }
      if (this.i >= this.s.length) {
        throw this.bad();
      }
      const e = this.s.charAt(this.i++);
      switch (e) {
        case '"':
        case '\\':
        case '/':
          b += e;
          break;
        case 'b':
          b += '\b';
          break;
        case 'f':
          b += '\f';
          break;
        case 'n':
          b += '\n';
          break;
        case 'r':
          b += '\r';
          break;
        case 't':
          b += '\t';
          break;
        case 'u': {
          if (this.i + 4 > this.s.length) {
            throw this.bad();
          }
          let v = 0;
          for (let k = 0; k < 4; k++) {
            const h = hexDigit(this.s.charAt(this.i + k));
            if (h < 0 || this.s.charAt(this.i + k) > 'f') {
              throw this.bad();
            }
            v = v * 16 + h;
          }
          this.i += 4;
          b += String.fromCharCode(v);
          break;
        }
        default:
          throw this.bad();
      }
    }
  }
}

/**
 * Answers the value of a hexadecimal digit, or -1 when the character is not one.
 *
 * @param {string} c the character
 * @returns {number} the value of the digit
 */
function hexDigit(c) {
  if (c >= '0' && c <= '9') {
    return c.charCodeAt(0) - 48;
  }
  if (c >= 'a' && c <= 'f') {
    return c.charCodeAt(0) - 87;
  }
  if (c >= 'A' && c <= 'F') {
    return c.charCodeAt(0) - 55;
  }
  return -1;
}
