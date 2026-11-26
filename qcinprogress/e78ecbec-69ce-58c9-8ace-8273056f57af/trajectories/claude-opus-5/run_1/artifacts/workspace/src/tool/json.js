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
 * The JSON the command reads and writes: requests come in as one text per line and responses go out as ASCII.
 *
 * <p>
 * An object is a {@code Map}, which keeps the order of its members and tells an absent member from one whose value is
 * null, and an array is an {@code Array}. Every number is a JavaScript number, as every number of a request is a Java
 * {@code double} there.
 * </p>
 *
 * @module
 */

import { RequestError } from './errors.js';
import { doubleToString } from '../java/numbers.js';

/**
 * Reads one JSON text.
 */
class JsonReader {
    /**
     * Constructs a reader over a text.
     *
     * @param {string} text the text to read.
     */
    constructor(text) {
        this.text = text;
        this.at = 0;
    }

    /**
     * Reads a whole JSON text, which may not be followed by anything but white space.
     *
     * @param {string} text the text to read.
     * @return {*} the value.
     */
    static read(text) {
        const reader = new JsonReader(text);
        reader.whitespace();
        const value = reader.value();
        reader.whitespace();
        if (reader.at !== text.length) {
            throw new RequestError('malformed JSON');
        }
        return value;
    }

    /**
     * Returns the error a malformed text raises.
     *
     * @return {RequestError} the error.
     */
    bad() {
        return new RequestError('malformed JSON');
    }

    /** Steps over the white space of JSON: a space, a tab, a carriage return or a line feed. */
    whitespace() {
        while (this.at < this.text.length) {
            const c = this.text.charAt(this.at);
            if (c !== ' ' && c !== '\t' && c !== '\n' && c !== '\r') {
                break;
            }
            this.at++;
        }
    }

    /**
     * Returns the character at the position of this reader.
     *
     * @return {string} the character.
     */
    peek() {
        if (this.at >= this.text.length) {
            throw this.bad();
        }
        return this.text.charAt(this.at);
    }

    /**
     * Steps over a literal.
     *
     * @param {string} word the literal the text must hold.
     */
    literal(word) {
        if (!this.text.startsWith(word, this.at)) {
            throw this.bad();
        }
        this.at += word.length;
    }

    /**
     * Tests whether the character at a position is a digit.
     *
     * @param {number} at the position to test.
     * @return {boolean} whether there is a digit.
     */
    digit(at) {
        return at < this.text.length && this.text.charAt(at) >= '0' && this.text.charAt(at) <= '9';
    }

    /**
     * Reads one value.
     *
     * @return {*} the value.
     */
    value() {
        if (this.at >= this.text.length) {
            throw this.bad();
        }
        switch (this.text.charAt(this.at)) {
        case '{':
            return this.object();
        case '[':
            return this.array();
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
     * Reads an object.
     *
     * @return {Map<string, *>} the members of the object, in the order they are written.
     */
    object() {
        this.at++;
        const members = new Map();
        this.whitespace();
        if (this.peek() === '}') {
            this.at++;
            return members;
        }
        for (;;) {
            this.whitespace();
            if (this.peek() !== '"') {
                throw this.bad();
            }
            const key = this.string();
            this.whitespace();
            if (this.peek() !== ':') {
                throw this.bad();
            }
            this.at++;
            this.whitespace();
            members.set(key, this.value());
            this.whitespace();
            const delimiter = this.peek();
            this.at++;
            if (delimiter === '}') {
                return members;
            }
            if (delimiter !== ',') {
                throw this.bad();
            }
        }
    }

    /**
     * Reads an array.
     *
     * @return {Array<*>} the elements of the array.
     */
    array() {
        this.at++;
        const elements = [];
        this.whitespace();
        if (this.peek() === ']') {
            this.at++;
            return elements;
        }
        for (;;) {
            this.whitespace();
            elements.push(this.value());
            this.whitespace();
            const delimiter = this.peek();
            this.at++;
            if (delimiter === ']') {
                return elements;
            }
            if (delimiter !== ',') {
                throw this.bad();
            }
        }
    }

    /**
     * Reads a number.
     *
     * @return {number} the value of the number.
     */
    number() {
        const start = this.at;
        if (this.at < this.text.length && this.text.charAt(this.at) === '-') {
            this.at++;
        }
        if (!this.digit(this.at)) {
            throw this.bad();
        }
        if (this.text.charAt(this.at) === '0') {
            this.at++;
        } else {
            while (this.digit(this.at)) {
                this.at++;
            }
        }
        if (this.at < this.text.length && this.text.charAt(this.at) === '.') {
            this.at++;
            if (!this.digit(this.at)) {
                throw this.bad();
            }
            while (this.digit(this.at)) {
                this.at++;
            }
        }
        if (this.at < this.text.length && (this.text.charAt(this.at) === 'e' || this.text.charAt(this.at) === 'E')) {
            this.at++;
            if (this.at < this.text.length && (this.text.charAt(this.at) === '+' || this.text.charAt(this.at) === '-')) {
                this.at++;
            }
            if (!this.digit(this.at)) {
                throw this.bad();
            }
            while (this.digit(this.at)) {
                this.at++;
            }
        }
        return Number.parseFloat(this.text.substring(start, this.at));
    }

    /**
     * Reads a string, whose escapes may name a surrogate that is not part of a pair.
     *
     * @return {string} the value of the string.
     */
    string() {
        this.at++;
        let value = '';
        for (;;) {
            if (this.at >= this.text.length) {
                throw this.bad();
            }
            const c = this.text.charAt(this.at++);
            if (c === '"') {
                return value;
            }
            if (c < ' ') {
                throw this.bad();
            }
            if (c !== '\\') {
                value += c;
                continue;
            }
            if (this.at >= this.text.length) {
                throw this.bad();
            }
            const escape = this.text.charAt(this.at++);
            switch (escape) {
            case '"':
            case '\\':
            case '/':
                value += escape;
                break;
            case 'b':
                value += '\b';
                break;
            case 'f':
                value += '\f';
                break;
            case 'n':
                value += '\n';
                break;
            case 'r':
                value += '\r';
                break;
            case 't':
                value += '\t';
                break;
            case 'u': {
                if (this.at + 4 > this.text.length) {
                    throw this.bad();
                }
                const digits = this.text.substring(this.at, this.at + 4);
                if (!/^[0-9a-fA-F]{4}$/.test(digits)) {
                    throw this.bad();
                }
                this.at += 4;
                value += String.fromCharCode(Number.parseInt(digits, 16));
                break;
            }
            default:
                throw this.bad();
            }
        }
    }
}

/**
 * Reads one JSON text.
 *
 * @param {string} text the text to read.
 * @return {*} the value.
 */
export function parseJson(text) {
    return JsonReader.read(text);
}

/**
 * Writes a string as an ASCII JSON string.
 *
 * @param {string} value the string to write.
 * @return {string} the quoted string.
 */
function quote(value) {
    let result = '"';
    for (let i = 0; i < value.length; i++) {
        const c = value.charAt(i);
        switch (c) {
        case '"':
            result += '\\"';
            break;
        case '\\':
            result += '\\\\';
            break;
        case '\b':
            result += '\\b';
            break;
        case '\t':
            result += '\\t';
            break;
        case '\n':
            result += '\\n';
            break;
        case '\f':
            result += '\\f';
            break;
        case '\r':
            result += '\\r';
            break;
        default: {
            const code = c.charCodeAt(0);
            result += code < 0x20 || code >= 0x7f
                ? `\\u${code.toString(16).padStart(4, '0')}`
                : c;
        }
        }
    }
    return `${result}"`;
}

/**
 * Writes a value as JSON, in ASCII only.
 *
 * @param {*} value the value to write: null, a boolean, a number, a string, an array or a map.
 * @param {boolean} [fromRequest] whether the numbers of the value come from a request, where every number is a Java
 *        {@code double} and prints as one.
 * @return {string} the JSON text.
 */
export function stringifyJson(value, fromRequest = false) {
    if (value === null || value === undefined) {
        return 'null';
    }
    if (typeof value === 'boolean') {
        return String(value);
    }
    if (typeof value === 'number') {
        return fromRequest ? doubleToString(value) : String(value);
    }
    if (typeof value === 'string') {
        return quote(value);
    }
    if (value instanceof Map) {
        return `{${[...value.entries()]
            .map(([key, member]) => `${quote(key)}:${stringifyJson(member, fromRequest)}`).join(',')}}`;
    }
    if (Array.isArray(value)) {
        return `[${value.map(element => stringifyJson(element, fromRequest)).join(',')}]`;
    }
    throw new Error(`cannot write ${typeof value}`);
}
