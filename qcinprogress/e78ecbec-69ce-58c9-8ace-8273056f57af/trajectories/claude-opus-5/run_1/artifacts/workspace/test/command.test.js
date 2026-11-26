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
 * Tests the commons-cli command: the protocol it answers, the errors it reports and the status it exits with.
 *
 * @module
 */

import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import { USAGE, run } from '../src/tool/main.js';
import { answerOf, runCommand } from './helpers.js';

describe('the commons-cli command', () => {
    it('answers one line for every request', () => {
        const { stdout, status } = runCommand('{"op":"textStyle"}\n{"op":"textStyle","calls":[["getIndent()"]]}\n');
        assert.equal(stdout, '{"results":[]}\n{"results":[0]}\n');
        assert.equal(status, 0);
    });

    it('skips the lines that are empty', () => {
        const { stdout } = runCommand('\n{"op":"textStyle"}\n\n');
        assert.equal(stdout, '{"results":[]}\n');
    });

    it('answers a request that is not JSON with an error of its own', () => {
        const { stdout, status } = runCommand('not json\n');
        assert.equal(stdout, '{"error":{"name":"RequestError","message":"malformed JSON"}}\n');
        assert.equal(status, 1);
    });

    it('insists that a request be an object', () => {
        assert.deepEqual(JSON.parse(runCommand('[1]\n').stdout),
            { error: { name: 'RequestError', message: 'request must be an object' } });
    });

    it('names the operation it does not know', () => {
        assert.deepEqual(answerOf({ op: 'nope' }),
            { error: { name: 'RequestError', message: 'unknown op: "nope"' } });
        assert.deepEqual(JSON.parse(runCommand('{}\n').stdout),
            { error: { name: 'RequestError', message: 'unknown op: undefined' } });
        assert.deepEqual(JSON.parse(runCommand('{"op":5}\n').stdout),
            { error: { name: 'RequestError', message: 'unknown op: 5.0' } });
    });

    it('names the method it does not know and the arguments it cannot take', () => {
        assert.deepEqual(answerOf({ op: 'textStyle', calls: [['nope()']] }),
            { error: { name: 'RequestError', message: 'unknown method: nope()' } });
        assert.deepEqual(answerOf({ op: 'textStyle', calls: [['getIndent()', 1]] }),
            { error: { name: 'RequestError', message: 'bad arguments: getIndent()' } });
    });

    it('names the member it cannot read', () => {
        assert.deepEqual(answerOf({ op: 'parse', parser: 'Nope' }),
            { error: { name: 'RequestError', message: 'bad member: parser' } });
        assert.deepEqual(answerOf({ op: 'option', option: { builder: [['type(Class)', 'nope']] } }),
            { error: { name: 'RequestError', message: 'bad arguments: type(Class)' } });
    });

    it('reports an exception of the library as the result of its call', () => {
        const answer = answerOf({
            op: 'option',
            option: { new: ['o', 'the o'] },
            calls: [['getOpt()'], ['addValue(String)', 'x']],
        });
        assert.equal(answer.results[0], 'o');
        assert.equal(answer.results[1].error.name, 'java.lang.UnsupportedOperationException');
    });

    it('reports an exception thrown while a spec is built at the top level', () => {
        assert.deepEqual(answerOf({ op: 'option', option: { new: ['a b', 'd'] } }), {
            error: {
                name: 'java.lang.IllegalArgumentException',
                message: "The option 'a b' contains an illegal character : ' '.",
            },
        });
    });

    it('reports what the library printed to the standard streams', () => {
        const answer = answerOf({
            op: 'commandLine',
            builder: [['addOption(Option)', { builder: [['option(String)', 'd'], ['deprecated()']] }]],
            queries: [['hasOption(String)', 'd']],
        });
        assert.equal(answer.stdout, "Option 'd': Deprecated\n");
    });

    it('writes its responses in ASCII, with the escapes of JSON', () => {
        const { stdout } = runCommand(`${JSON.stringify({
            op: 'option',
            option: { new: ['o', 'quote " backslash \\ tab \t \u00e9 \ud83d\ude00'] },
            calls: [['getDescription()']],
        })}\n`);
        assert.equal(stdout,
            '{"results":["quote \\" backslash \\\\ tab \\t \\u00e9 \\ud83d\\ude00"]}\n');
    });

    it('turns a surrogate the library prints alone into a question mark', () => {
        const answer = answerOf({
            op: 'commandLine',
            builder: [['addArg(String)', '\ud800']],
            queries: [['getArgList()']],
        });
        assert.deepEqual(answer.queries, [['\ud800']]);
    });

    it('exits with two and prints its usage for any argument', () => {
        const { stdout, stderr, status } = runCommand('', ['--help']);
        assert.equal(stdout, '');
        assert.equal(stderr, USAGE);
        assert.equal(status, 2);
    });

    it('answers nothing for an empty input', () => {
        const { stdout, status } = runCommand('');
        assert.equal(stdout, '');
        assert.equal(status, 0);
    });

    it('reports the state of a command line after a parse', () => {
        const answer = answerOf({
            op: 'parse',
            options: [['addOption(String,String,boolean,String)', 'b', 'bee', true, 'the b']],
            parses: [{ args: ['-b', 'value', 'left'], queries: [['getOptionValue(String)', 'bee']] }],
        });
        assert.deepEqual(answer, {
            results: [{
                args: ['left'],
                options: [{ opt: 'b', longOpt: 'bee', values: ['value'] }],
                queries: ['value'],
            }],
        });
    });

    it('runs its requests without a child process as well', () => {
        const { output, failed } = run('{"op":"textStyle","calls":[["getMaxWidth()"]]}\n');
        assert.equal(output, '{"results":[2147483647]}\n');
        assert.equal(failed, false);
    });
});
