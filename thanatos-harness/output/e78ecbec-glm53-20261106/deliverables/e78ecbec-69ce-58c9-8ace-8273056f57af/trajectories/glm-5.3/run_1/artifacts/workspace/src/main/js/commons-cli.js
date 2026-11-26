#!/usr/bin/env node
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
 * The command: it reads the JSON requests of standard input, answers each one and writes the responses of standard
 * output, as the reference command does.
 */

import { read as readJson, write as writeJson, stringBuilder } from './internal/front/json.js';
import { RequestError } from './internal/front/protocol.js';
import { Request } from './internal/front/request.js';
import { printStream, printWriter, stringWriter } from './internal/front/protocol.js';
import { setSystemOutput as setHelpSystemOutput } from './org/apache/commons/cli/help/TextHelpAppendable.js';
import { setSystemOutput as setFormatterSystemOutput } from './org/apache/commons/cli/HelpFormatter.js';
import { setDeprecatedHandlerOutput, setStderr } from './org/apache/commons/cli/CommandLine.js';

/** The text the command writes when it is given an argument. */
const USAGE = 'usage: commons-cli < requests.jsonl\n'
  + '\n'
  + 'Reads one JSON request per line on standard input and writes one JSON response per line.\n'
  + 'Operations: parse, commandLine, option, options, group, pattern, convert, helpFormatter, help,\n'
  + '            optionFormatter, textHelp, textStyle.\n';

/**
 * Runs the command.
 *
 * @param {Array<string>} argv the arguments the command was given
 */
async function main(argv) {
  const realErr = process.stderr;
  if (argv.length > 0) {
    realErr.write(USAGE);
    process.exitCode = 2;
    return;
  }
  const input = await readInput();
  const output = stringBuilder();
  let failed = false;
  for (const line of input.split('\n')) {
    if (line === '') {
      continue;
    }
    const out = printStream();
    const err = printStream();
    setHelpSystemOutput(text => out.print(text));
    setFormatterSystemOutput(text => out.print(text));
    setDeprecatedHandlerOutput(text => out.print(text));
    setStderr(text => err.print(text));
    const request = new Request();
    let response;
    try {
      const parsed = readJson(line);
      if (!(parsed instanceof Map)) {
        throw new RequestError('request must be an object');
      }
      response = request.handle(parsed);
    } catch (e) {
      response = request.error(e);
    }
    const outText = out.toString();
    const errText = err.toString();
    if (outText !== '') {
      response.set('stdout', outText);
    }
    if (errText !== '') {
      response.set('stderr', errText);
    }
    failed = failed || request.failed;
    writeJson(output, response);
    output.append('\n');
  }
  process.stdout.write(Buffer.from(output.toString(), 'latin1'));
  process.exitCode = failed ? 1 : 0;
}

/**
 * Reads standard input as UTF-8, whose malformed bytes become replacement characters.
 *
 * @returns {Promise<string>} the text of standard input
 */
function readInput() {
  return new Promise(resolve => {
    const chunks = [];
    process.stdin.on('data', chunk => chunks.push(chunk));
    process.stdin.on('end', () => resolve(Buffer.concat(chunks).toString('utf8')));
    process.stdin.on('error', () => resolve(''));
  });
}

await main(process.argv.slice(2));
