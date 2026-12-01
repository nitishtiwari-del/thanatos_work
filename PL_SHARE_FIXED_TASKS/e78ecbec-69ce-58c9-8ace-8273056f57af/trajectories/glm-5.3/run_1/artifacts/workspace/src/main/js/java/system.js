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
 * The java.lang.System behaviour the library relies on: System.out and
 * System.err are PrintStreams the front end can swap for buffers, and
 * System.lineSeparator() is the platform separator, "\n" on this platform.
 */

import { StringIndexOutOfBoundsException } from './errors.js';

/**
 * A PrintStream writing UTF-8 text to a sink function.
 */
export class PrintStream {
    /**
     * @param {function(string): void} sink receives the decoded text
     */
    constructor(sink) {
        this.sink = sink;
        this.closed = false;
    }
    print(s) {
        this.write(String(s));
    }
    println(s) {
        this.write(s === undefined ? '\n' : `${s}\n`);
    }
    write(s) {
        if (this.closed) {
            return;
        }
        this.sink(s);
    }
    close() {
        this.closed = true;
    }

    /**
     * Appends the character or the text, the way the append methods of a
     * PrintStream do.
     * @param {string} text the character or the text
     * @param {number} [start] the first index of the part to append
     * @param {number} [end] the index after the last index of the part
     * @returns {PrintStream} this stream
     * @throws {StringIndexOutOfBoundsException} when the range is not within the text
     */
    append(text, start, end) {
        const value = text === null || text === undefined ? 'null' : String(text);
        if (start === undefined) {
            this.write(value);
            return this;
        }
        if (start < 0 || end < 0 || start > end || end > value.length) {
            throw new StringIndexOutOfBoundsException(
                `Range [${start}, ${end}) out of bounds for length ${value.length}`);
        }
        this.write(value.substring(start, end));
        return this;
    }
}

/** The current System.out. */
export let out = new PrintStream((s) => process.stdout.write(s));
/** The current System.err. */
export let err = new PrintStream((s) => process.stderr.write(s));

/**
 * Replaces System.out and System.err.
 * @param {PrintStream} newOut the new standard output
 * @param {PrintStream} newErr the new standard error
 */
export function setStreams(newOut, newErr) {
    out = newOut;
    err = newErr;
}

/**
 * Writes to System.out.
 * @param {string} s the text to print
 */
export function stdout(s) {
    out.print(s);
}

/**
 * Writes a line to System.out.
 * @param {string} s the text to print
 */
export function stdoutln(s) {
    out.println(s);
}

/**
 * Writes a line to System.err.
 * @param {string} s the text to print
 */
export function stderrln(s) {
    err.println(s);
}

/** The platform line separator, "\n". */
export const lineSeparator = '\n';
