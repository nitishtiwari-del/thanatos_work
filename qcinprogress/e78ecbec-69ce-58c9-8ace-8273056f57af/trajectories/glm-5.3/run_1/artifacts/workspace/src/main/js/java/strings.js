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
 * The string builders the runtime gives the library: a growing buffer whose
 * value toString reports. A null argument is appended as the text "null", the
 * way AbstractStringBuilder.append does.
 */

import { IndexOutOfBoundsException, NullPointerException, StringIndexOutOfBoundsException } from './errors.js';
import { CLASS_STRING_BUILDER } from './numbers.js';
import { toLowerCase, toUpperCase } from './character.js';

/**
 * The character at the index, the way String.charAt does: a null string has no
 * character, so the exception the JVM raises for it is a NullPointerException.
 * @param {?string} s the string
 * @param {number} index the index of the character
 * @returns {string} the character
 * @throws {NullPointerException} when the string is null
 * @throws {StringIndexOutOfBoundsException} when the index is out of bounds
 */
export function charAt(s, index) {
    if (s === null || s === undefined) {
        throw new NullPointerException(null);
    }
    if (index < 0 || index >= s.length) {
        throw new StringIndexOutOfBoundsException(`Index ${index} out of bounds for length ${s.length}`);
    }
    return s[index];
}

/**
 * Compares two strings ignoring case, the way String.compareToIgnoreCase
 * does: characters that differ are compared by their upper case, then by
 * their lower case.
 * @param {string} a the first string
 * @param {string} b the second string
 * @returns {number} the order of the two strings
 */
export function compareToIgnoreCase(a, b) {
    const n = Math.min(a.length, b.length);
    for (let i = 0; i < n; i++) {
        let c1 = a[i];
        let c2 = b[i];
        if (c1 !== c2) {
            c1 = toUpperCase(c1);
            c2 = toUpperCase(c2);
            if (c1 !== c2) {
                c1 = toLowerCase(c1);
                c2 = toLowerCase(c2);
                if (c1 !== c2) {
                    return c1 < c2 ? -1 : 1;
                }
            }
        }
    }
    return a.length - b.length;
}

/**
 * Builds text the way java.lang.StringBuilder does.
 */
export class JStringBuilder {
    /**
     * @param {?string} text the initial content
     */
    constructor(text) {
        this.value = text === null || text === undefined ? '' : text;
    }

    /**
     * Appends the text, or the part of the text from start to end.
     * @param {*} text the text to append, may be null
     * @param {number} [start] the index the part starts at
     * @param {number} [end] the index the part ends at
     * @returns {JStringBuilder} this builder
     */
    append(text, start, end) {
        if (start === undefined) {
            this.value += text === null || text === undefined ? 'null' : String(text);
            return this;
        }
        return this.appendRange(text, start, end);
    }

    /**
     * Appends the part of the text from start to end, the way
     * StringBuilder.append(CharSequence,int,int) does: a null text is the
     * text "null", whose range is appended.
     * @param {?string} text the text
     * @param {number} start the index the part starts at
     * @param {number} end the index the part ends at
     * @returns {JStringBuilder} this builder
     * @throws {IndexOutOfBoundsException} when the range is not within the text
     */
    appendRange(text, start, end) {
        const value = text === null || text === undefined ? 'null' : text;
        if (start < 0 || end < 0 || start > end || end > value.length) {
            throw new IndexOutOfBoundsException(
                `Range [${start}, ${end}) out of bounds for length ${value.length}`);
        }
        this.value += value.substring(start, end);
        return this;
    }

    /**
     * Sets the length, cutting the builder short or padding it with spaces.
     * @param {number} length the new length
     * @returns {JStringBuilder} this builder
     */
    setLength(length) {
        if (length < 0) {
            throw new IndexOutOfBoundsException(`length ${length}`);
        }
        if (length < this.value.length) {
            this.value = this.value.substring(0, length);
        } else {
            this.value += ' '.repeat(length - this.value.length);
        }
        return this;
    }

    /**
     * Deletes the character at the index, or does nothing when the range is empty.
     * @param {number} start the index the deletion starts at
     * @param {number} end the index the deletion ends at
     * @returns {JStringBuilder} this builder
     */
    delete(start, end) {
        if (start < 0) {
            throw new IndexOutOfBoundsException(`start ${start}`);
        }
        if (end > this.value.length) {
            end = this.value.length;
        }
        if (start > end) {
            throw new IndexOutOfBoundsException(`start ${start}, end ${end}, length ${this.value.length}`);
        }
        if (start < end) {
            this.value = this.value.substring(0, start) + this.value.substring(end);
        }
        return this;
    }

    /** @returns {number} the number of characters */
    length() {
        return this.value.length;
    }

    /** @returns {string} the content */
    toString() {
        return this.value;
    }

    getClass() {
        return CLASS_STRING_BUILDER;
    }
}
