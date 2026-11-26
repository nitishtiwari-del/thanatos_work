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
 * Helpers the tests share: the static option builder, the streams of the library and the command itself.
 *
 * @module
 */

import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import * as OptionBuilder from '../src/cli/OptionBuilder.js';
import { setCollecting, takeOutput } from '../src/java/system.js';

/** The file of the command, as the package names it in its bin entry. */
export const COMMAND = fileURLToPath(new URL('../bin/commons-cli.js', import.meta.url));

/**
 * Runs a body with the static option builder, whose state the next option it creates resets.
 *
 * @param {function(object): void} body the body to run.
 */
export function withOptionBuilder(body) {
    body(OptionBuilder.OptionBuilder);
}

/**
 * Runs a body and returns what the library printed to the standard streams while it ran.
 *
 * @param {function(): void} body the body to run.
 * @return {{out: string, err: string}} the text printed to standard output and standard error.
 */
export function printed(body) {
    setCollecting(true);
    try {
        body();
        return takeOutput();
    } finally {
        setCollecting(false);
    }
}

/**
 * Runs the command over an input and returns what it answered.
 *
 * @param {string} input the requests, one JSON text per line.
 * @param {string[]} [args] the arguments of the command, none by default.
 * @return {{stdout: string, stderr: string, status: number}} the output of the command.
 */
export function runCommand(input, args = []) {
    try {
        const stdout = execFileSync(process.execPath, [COMMAND, ...args], {
            input,
            encoding: 'utf8',
            env: { ...process.env, TZ: 'UTC', LANG: 'C', LC_ALL: 'C' },
            stdio: ['pipe', 'pipe', 'pipe'],
        });
        return { stdout, stderr: '', status: 0 };
    } catch (error) {
        if (error.status === undefined) {
            throw error;
        }
        return { stdout: error.stdout ?? '', stderr: error.stderr ?? '', status: error.status };
    }
}

/**
 * Runs the command over one request and parses the response.
 *
 * @param {object} request the request.
 * @return {object} the response.
 */
export function answerOf(request) {
    const { stdout } = runCommand(`${JSON.stringify(request)}\n`);
    return JSON.parse(stdout);
}
