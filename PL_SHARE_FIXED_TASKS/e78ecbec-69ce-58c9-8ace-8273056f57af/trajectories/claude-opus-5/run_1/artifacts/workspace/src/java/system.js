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
 * The standard output and error streams the library prints to, as the print streams of {@code System}.
 *
 * <p>
 * The streams collect what is printed so that a caller may read it back. They encode their text as UTF-8, which turns
 * a surrogate that is not part of a pair into a question mark, the replacement byte of the encoder.
 * </p>
 *
 * @module
 */

import { LINE_SEPARATOR } from './format.js';

/** What has been printed to standard output while the streams collect. */
let outText = '';

/** What has been printed to standard error while the streams collect. */
let errText = '';

/** Whether the streams collect what is printed instead of writing it out. */
let collecting = false;

/**
 * Tells the streams to collect what is printed, so that a caller may read it back, or to write it out again.
 *
 * @param {boolean} collect whether to collect.
 */
export function setCollecting(collect) {
    collecting = collect;
    outText = '';
    errText = '';
}

/**
 * Replaces the surrogates that are not part of a pair, which an encoder cannot represent, with question marks.
 *
 * @param {string} text the text to encode.
 * @return {string} the text as it reads back from its UTF-8 bytes.
 */
function encodeUtf8(text) {
    let result = '';
    for (let i = 0; i < text.length; i++) {
        const code = text.charCodeAt(i);
        if (code >= 0xd800 && code <= 0xdbff) {
            const next = i + 1 < text.length ? text.charCodeAt(i + 1) : 0;
            if (next >= 0xdc00 && next <= 0xdfff) {
                result += text.charAt(i) + text.charAt(i + 1);
                i++;
                continue;
            }
            result += '?';
        } else if (code >= 0xdc00 && code <= 0xdfff) {
            result += '?';
        } else {
            result += text.charAt(i);
        }
    }
    return result;
}

/**
 * Prints text to standard output, as {@code System.out.print} does.
 *
 * @param {string} text the text to print.
 */
export function print(text) {
    if (collecting) {
        outText += encodeUtf8(text);
    } else {
        process.stdout.write(encodeUtf8(text));
    }
}

/**
 * Prints a line to standard output, as {@code System.out.println} does.
 *
 * @param {?string} text the line to print.
 */
export function println(text) {
    print(`${text === null ? 'null' : text}${LINE_SEPARATOR}`);
}

/**
 * Prints a line to standard error, as {@code System.err.println} does.
 *
 * @param {?string} text the line to print.
 */
export function printlnErr(text) {
    const line = encodeUtf8(`${text === null ? 'null' : text}${LINE_SEPARATOR}`);
    if (collecting) {
        errText += line;
    } else {
        process.stderr.write(line);
    }
}

/**
 * Takes what has been printed since the last call and empties the streams.
 *
 * @return {{out: string, err: string}} the text printed to standard output and standard error.
 */
export function takeOutput() {
    const taken = { out: outText, err: errText };
    outText = '';
    errText = '';
    return taken;
}
