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
 * The commons-cli command: it reads one JSON request per line on standard input and writes one JSON response per line
 * on standard output.
 *
 * @module
 */

import { asJavaThrowable } from '../java/errors.js';
import { RequestError, Wrapped } from './errors.js';
import { Request } from './request.js';
import { handle } from './operations.js';
import { parseJson, stringifyJson } from './json.js';
import { setCollecting, takeOutput } from '../java/system.js';

/** The usage of the command, which any argument makes it print. */
export const USAGE = 'usage: commons-cli < requests.jsonl\n'
    + '\n'
    + 'Reads one JSON request per line on standard input and writes one JSON response per line.\n'
    + 'Operations: parse, commandLine, option, options, group, pattern, convert, helpFormatter, help,\n'
    + '            optionFormatter, textHelp, textStyle.\n';

/**
 * Answers one request.
 *
 * @param {string} line the request, one JSON text.
 * @return {{response: Map<string, *>, failed: boolean}} the response and whether an error was reported.
 */
export function answer(line) {
    const request = new Request();
    let response;
    setCollecting(true);
    try {
        const parsed = parseJson(line);
        if (!(parsed instanceof Map)) {
            throw new RequestError('request must be an object');
        }
        response = handle(request, parsed);
    } catch (error) {
        const thrown = error instanceof Wrapped ? error.cause : asJavaThrowable(error);
        if (thrown === null) {
            throw error;
        }
        response = request.error(thrown);
    }
    const printed = takeOutput();
    if (printed.out.length > 0) {
        response.set('stdout', printed.out);
    }
    if (printed.err.length > 0) {
        response.set('stderr', printed.err);
    }
    return { response, failed: request.failed };
}

/**
 * Answers every request of an input.
 *
 * @param {string} input the requests, one per line.
 * @return {{output: string, failed: boolean}} the responses and whether any error was reported.
 */
export function run(input) {
    let output = '';
    let failed = false;
    for (const line of input.split('\n')) {
        if (line.length === 0) {
            continue;
        }
        const answered = answer(line);
        failed = failed || answered.failed;
        output += `${stringifyJson(answered.response)}\n`;
    }
    return { output, failed };
}

/**
 * Runs the command: it reads standard input, writes the responses to standard output and returns the exit status.
 *
 * @param {string[]} argv the arguments of the command, which it takes none of.
 * @param {{read: function(): string, write: function(string): void, writeError: function(string): void}} streams the
 *        streams of the command.
 * @return {number} the exit status.
 */
export function main(argv, streams) {
    if (argv.length > 0) {
        streams.writeError(USAGE);
        return 2;
    }
    const { output, failed } = run(streams.read());
    streams.write(output);
    return failed ? 1 : 0;
}
