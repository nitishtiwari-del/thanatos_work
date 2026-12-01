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
 * The java.io behaviour the library and its front end rely on: writers and
 * the line splitting a BufferedReader makes.
 */

import { JStringBuilder } from './strings.js';
import { lineSeparator } from './system.js';

/**
 * A writer the text is collected in, the way java.io.StringWriter does.
 */
export class StringWriter {
    /**
     * Constructs a new writer.
     */
    constructor() {
        /** The collected text. */
        this.buf = '';
        /** Whether the writer is closed. */
        this.closed = false;
    }

    /**
     * Appends the text.
     * @param {?string} text the text
     * @returns {StringWriter} this writer
     */
    append(text) {
        if (this.closed) {
            throw new Error('Writer is closed');
        }
        this.buf += text === null || text === undefined ? 'null' : String(text);
        return this;
    }

    /**
     * Writes the text.
     * @param {?string} text the text
     */
    write(text) {
        this.append(text);
    }

    /**
     * Flushes the writer; there is nothing to flush.
     */
    flush() {
    }

    /**
     * Closes the writer.
     */
    close() {
        this.closed = true;
    }

    /**
     * The collected text.
     * @returns {string} the text
     */
    toString() {
        return this.buf;
    }
}

/**
 * A writer that prints lines to the writer it is given, the way
 * java.io.PrintWriter does: print, println and the flush after a line.
 */
export class PrintWriter {
    /**
     * @param {Object} writer the writer the text goes to
     */
    constructor(writer) {
        /** The writer the text goes to. */
        this.writer = writer;
        /** Whether the writer has been closed. */
        this.closed = false;
    }

    /**
     * Prints the text, null as "null".
     * @param {?string} text the text
     */
    print(text) {
        if (this.closed) {
            throw new Error('Writer is closed');
        }
        this.writer.append(text === undefined ? 'null' : String(text));
    }

    /**
     * Prints the text and the line separator.
     * @param {?string} text the text
     */
    println(text) {
        this.print(text === undefined ? null : text);
        this.writer.append(lineSeparator);
        this.flush();
    }

    /**
     * Writes the text.
     * @param {?string} text the text
     */
    write(text) {
        this.print(text);
    }

    /**
     * Appends the text.
     * @param {?string} text the text
     * @returns {PrintWriter} this writer
     */
    append(text) {
        this.print(text);
        return this;
    }

    /**
     * Flushes the writer this writer writes to.
     */
    flush() {
        this.writer.flush();
    }

    /**
     * Closes the writer this writer writes to.
     */
    close() {
        this.closed = true;
        this.writer.close();
    }
}

/**
 * The lines of the text, the way a BufferedReader over a StringReader
 * returns them: lines end at a line feed, a carriage return or both, and the
 * last line may have no end.
 * @param {string} text the text
 * @returns {string[]} the lines
 */
export function readLines(text) {
    const lines = [];
    let line = '';
    let i = 0;
    while (i < text.length) {
        const c = text[i];
        if (c === '\n') {
            lines.push(line);
            line = '';
            i++;
        } else if (c === '\r') {
            lines.push(line);
            line = '';
            i++;
            if (text[i] === '\n') {
                i++;
            }
        } else {
            line += c;
            i++;
        }
    }
    if (line.length > 0) {
        lines.push(line);
    }
    return lines;
}

/**
 * A buffer of text with the methods the library calls on a StringBuffer.
 */
export class StringBuffer {
    /**
     * @param {?string} text the initial content
     */
    constructor(text) {
        this.builder = new JStringBuilder(text);
    }

    /**
     * Appends the text.
     * @param {?string} text the text
     * @returns {StringBuffer} this buffer
     */
    append(text) {
        this.builder.append(text);
        return this;
    }

    /**
     * The number of characters.
     * @returns {number} the number of characters
     */
    length() {
        return this.builder.length();
    }

    /**
     * The content.
     * @returns {string} the content
     */
    toString() {
        return this.builder.toString();
    }
}
