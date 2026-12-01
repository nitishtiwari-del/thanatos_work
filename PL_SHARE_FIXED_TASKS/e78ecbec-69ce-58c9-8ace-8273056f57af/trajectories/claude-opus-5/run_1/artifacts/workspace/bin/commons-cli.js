#!/usr/bin/env node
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
 * The commons-cli command, which answers the JSON requests of its standard input.
 *
 * @module
 */

import { readFileSync, writeSync } from 'node:fs';
import { main } from '../src/tool/main.js';

/**
 * Reads all of standard input as UTF-8.
 *
 * @return {string} the input.
 */
function readInput() {
    try {
        return readFileSync(0, 'utf8');
    } catch (error) {
        if (error.code === 'EAGAIN' || error.code === 'EOF') {
            return '';
        }
        throw error;
    }
}

/**
 * Writes text to a file descriptor as UTF-8, however long it is.
 *
 * @param {number} fd the file descriptor.
 * @param {string} text the text to write.
 */
function writeAll(fd, text) {
    const bytes = Buffer.from(text, 'utf8');
    let written = 0;
    while (written < bytes.length) {
        written += writeSync(fd, bytes, written, bytes.length - written);
    }
}

process.exitCode = main(process.argv.slice(2), {
    read: readInput,
    write: text => writeAll(1, text),
    writeError: text => writeAll(2, text),
});
