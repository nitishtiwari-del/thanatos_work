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
 * The commons-cli command: it reads one JSON request per line on standard
 * input and answers every non-empty line with one JSON response per line on
 * standard output.
 */

import { readFileSync } from 'node:fs';
import { readJson, writeJson, RequestError } from '../src/main/js/front/json.js';
import { Request, Wrapped } from '../src/main/js/front/request.js';
import { handle } from '../src/main/js/front/ops.js';
import { PrintStream, setStreams } from '../src/main/js/java/system.js';

/** The usage text, on standard error when arguments are given. */
const USAGE = 'usage: commons-cli < requests.jsonl\n'
    + '\n'
    + 'Reads one JSON request per line on standard input and writes one JSON response per line.\n'
    + 'Operations: parse, commandLine, option, options, group, pattern, convert, helpFormatter, help,\n'
    + '            optionFormatter, textHelp, textStyle.\n';

/**
 * The main: one request per line, one response per line, the exit status of
 * the failures.
 */
function main() {
    if (process.argv.length > 2) {
        process.stderr.write(USAGE);
        process.exitCode = 2;
        return;
    }
    const input = readFileSync(0, 'utf8');
    const output = [];
    let failed = false;
    for (const line of input.split('\n')) {
        if (line.length === 0) {
            continue;
        }
        let outText = '';
        let errText = '';
        const capOut = new PrintStream((s) => {
            outText += s;
        });
        const capErr = new PrintStream((s) => {
            errText += s;
        });
        setStreams(capOut, capErr);
        const request = new Request();
        let response;
        try {
            const parsed = readJson(line);
            if (!(parsed instanceof Map)) {
                throw new RequestError('request must be an object');
            }
            response = handle(request, parsed);
        } catch (e) {
            if (e instanceof Wrapped) {
                response = request.error(e.cause);
            } else {
                response = request.error(e);
            }
        }
        if (outText.length > 0) {
            response.set('stdout', outText);
        }
        if (errText.length > 0) {
            response.set('stderr', errText);
        }
        failed ||= request.failed;
        writeJson({ append(s) { output.push(s); } }, response);
        output.push('\n');
    }
    process.stdout.write(output.join(''), 'latin1');
    process.exitCode = failed ? 1 : 0;
}

main();
