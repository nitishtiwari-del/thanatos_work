/*
  Licensed to the Apache Software Foundation (ASF) under one or more
  contributor license agreements.  See the NOTICE file distributed with
  this work for additional information regarding copyright ownership.
  The ASF licenses this file to You under the Apache License, Version 2.0
  (the "License"); you may not use this file except in compliance with
  the License.  You may obtain a copy of the License at

      https://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
 */

/**
 * The JSON of the protocol: the reader the requests are parsed with and the
 * writer the responses are written with. The reader keeps the order of the
 * members of an object and reads every number as a double.
 */

import { JInteger, JLong, doubleToString } from '../java/numbers.js';

/** The error of a request the front end cannot make sense of. */
export class RequestError extends Error {
    /**
     * @param {string} message the message
     */
    constructor(message) {
        super(message);
        this.name = 'RequestError';
    }
}

/**
 * Reads one JSON value.
 */
class JsonReader {
    /**
     * @param {string} s the text of the request
     */
    constructor(s) {
        this.s = s;
        this.i = 0;
    }

    /**
     * Reads the whole text as one JSON value.
     * @param {string} s the text
     * @returns {*} the value
     */
    static read(s) {
        const r = new JsonReader(s);
        r.ws();
        const v = r.value();
        r.ws();
        if (r.i !== s.length) {
            throw new RequestError('malformed JSON');
        }
        return v;
    }

    /**
     * @returns {RequestError} the error the reader reports
     */
    bad() {
        return new RequestError('malformed JSON');
    }

    /**
     * Skips the whitespace.
     */
    ws() {
        while (this.i < this.s.length) {
            const c = this.s[this.i];
            if (c !== ' ' && c !== '\t' && c !== '\n' && c !== '\r') {
                break;
            }
            this.i++;
        }
    }

    /**
     * Reads one value: an object keeps the order of its members, a number is
     * read as a double.
     * @returns {*} the value
     */
    value() {
        if (this.i >= this.s.length) {
            throw this.bad();
        }
        const c = this.s[this.i];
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
     * @returns {string} the next character
     */
    peek() {
        if (this.i >= this.s.length) {
            throw this.bad();
        }
        return this.s[this.i];
    }

    /**
     * Consumes the literal.
     * @param {string} word the literal
     */
    literal(word) {
        if (!this.s.startsWith(word, this.i)) {
            throw this.bad();
        }
        this.i += word.length;
    }

    /**
     * @param {number} at the index
     * @returns {boolean} whether a digit is at the index
     */
    digit(at) {
        return at < this.s.length && this.s[at] >= '0' && this.s[at] <= '9';
    }

    /**
     * Reads a number: every number is a double.
     * @returns {number} the number
     */
    number() {
        const start = this.i;
        if (this.i < this.s.length && this.s[this.i] === '-') {
            this.i++;
        }
        if (!this.digit(this.i)) {
            throw this.bad();
        }
        if (this.s[this.i] === '0') {
            this.i++;
        } else {
            while (this.digit(this.i)) {
                this.i++;
            }
        }
        if (this.i < this.s.length && this.s[this.i] === '.') {
            this.i++;
            if (!this.digit(this.i)) {
                throw this.bad();
            }
            while (this.digit(this.i)) {
                this.i++;
            }
        }
        if (this.i < this.s.length && (this.s[this.i] === 'e' || this.s[this.i] === 'E')) {
            this.i++;
            if (this.i < this.s.length && (this.s[this.i] === '+' || this.s[this.i] === '-')) {
                this.i++;
            }
            if (!this.digit(this.i)) {
                throw this.bad();
            }
            while (this.digit(this.i)) {
                this.i++;
            }
        }
        return parseFloat(this.s.substring(start, this.i));
    }

    /**
     * Reads a string with its escapes.
     * @returns {string} the string
     */
    string() {
        this.i++;
        let b = '';
        while (true) {
            if (this.i >= this.s.length) {
                throw this.bad();
            }
            const c = this.s[this.i++];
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
            const e = this.s[this.i++];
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
                        const h = parseInt(this.s[this.i + k], 16);
                        if (Number.isNaN(h) || this.s[this.i + k] > 'f') {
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
 * Writes the value as JSON: members in the order they were added, integers the
 * way Java prints them, doubles the way Java prints them, and every character
 * outside ASCII escaped.
 * @param {{append: function(string): void}} sb the builder
 * @param {*} v the value
 */
export function writeJson(sb, v) {
    if (v === null || v === undefined) {
        sb.append('null');
    } else if (typeof v === 'boolean' || v instanceof JInteger || v instanceof JLong) {
        sb.append(String(v));
    } else if (typeof v === 'string') {
        quote(sb, v);
    } else if (v instanceof Map) {
        sb.append('{');
        let first = true;
        for (const [k, value] of v) {
            if (!first) {
                sb.append(',');
            }
            first = false;
            quote(sb, k);
            sb.append(':');
            writeJson(sb, value);
        }
        sb.append('}');
    } else if (Array.isArray(v)) {
        sb.append('[');
        let first = true;
        for (const o of v) {
            if (!first) {
                sb.append(',');
            }
            first = false;
            writeJson(sb, o);
        }
        sb.append(']');
    } else if (typeof v === 'number') {
        sb.append(doubleToString(v));
    } else {
        throw new Error(`cannot write ${v.constructor.name}`);
    }
}

/**
 * Writes the string quoted, escaping every character outside ASCII.
 * @param {{append: function(string): void}} sb the builder
 * @param {string} s the string
 */
export function quote(sb, s) {
    sb.append('"');
    for (let i = 0; i < s.length; i++) {
        const c = s[i];
        switch (c) {
            case '"':
                sb.append('\\"');
                break;
            case '\\':
                sb.append('\\\\');
                break;
            case '\b':
                sb.append('\\b');
                break;
            case '\t':
                sb.append('\\t');
                break;
            case '\n':
                sb.append('\\n');
                break;
            case '\f':
                sb.append('\\f');
                break;
            case '\r':
                sb.append('\\r');
                break;
            default:
                if (c < '\u0020' || c >= '\u007f') {
                    sb.append(`\\u${c.charCodeAt(0).toString(16).padStart(4, '0')}`);
                } else {
                    sb.append(c);
                }
        }
    }
    sb.append('"');
}

/**
 * Writes the value as JSON and returns the text.
 * @param {*} v the value
 * @returns {string} the JSON text
 */
export function toJson(v) {
    const sb = { text: '', append(s) { this.text += s; } };
    writeJson(sb, v);
    return sb.text;
}

/**
 * Reads one JSON value from the text.
 * @param {string} s the text
 * @returns {*} the value
 */
export function readJson(s) {
    return JsonReader.read(s);
}
