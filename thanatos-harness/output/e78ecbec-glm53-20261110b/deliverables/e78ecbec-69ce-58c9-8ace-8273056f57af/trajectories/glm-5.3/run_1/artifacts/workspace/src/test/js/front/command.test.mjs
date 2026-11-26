/*
  Licensed to the Apache Software Foundation (ASF) under one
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
 * The tests of the commons-cli command: the JSONL protocol the front end
 * speaks, from the contract the reference command defines in its source's
 * header, and the operations it hands to the library.
 */

import test from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';

const HERE = dirname(fileURLToPath(import.meta.url));
const COMMAND = join(HERE, '..', '..', '..', '..', 'bin', 'commons-cli.js');

/**
 * Runs the command on the request lines and returns the output, the error
 * output and the exit status, the way the fixtures run it.
 * @param {string} input the request lines
 * @param {string[]} [args] the arguments of the command
 * @returns {Object} the standard output, the standard error and the status
 */
function runCommand(input, args = []) {
    const result = spawnSync(process.execPath, [COMMAND, ...args], {
        input: Buffer.from(input, 'utf8'),
        encoding: 'buffer',
        env: { ...process.env, TZ: 'UTC', LANG: 'C', LC_ALL: 'C' },
    });
    return {
        stdout: result.stdout.toString('latin1'),
        stderr: result.stderr.toString('latin1'),
        status: result.status,
    };
}

/** The responses of the request lines, one entry per non-empty response line. */
function responsesOf(result) {
    return result.stdout.split('\n').filter((line) => line.length > 0).map((line) => JSON.parse(line));
}

test('testUsageOnArgument', () => {
    const result = runCommand('', ['an-argument']);
    assert.equal(result.stdout, '');
    assert.equal(result.status, 2);
    assert.ok(result.stderr.startsWith('usage: commons-cli < requests.jsonl\n'));
    assert.ok(result.stderr.endsWith('\n'));
    // the usage text names every operation
    assert.ok(result.stderr.includes(
        'Operations: parse, commandLine, option, options, group, pattern, convert, helpFormatter, help,'));
});

test('testEmptyInput', () => {
    const result = runCommand('');
    assert.equal(result.stdout, '');
    assert.equal(result.stderr, '');
    assert.equal(result.status, 0);
});

test('testEmptyLinesAreSkipped', () => {
    const result = runCommand('\n\n{"op":"options"}\n\n');
    assert.equal(responsesOf(result).length, 1);
    assert.equal(result.status, 0);
});

test('testEveryRequestOneResponse', () => {
    const result = runCommand('{"op":"options"}\n{"op":"options"}\n');
    const lines = result.stdout.split('\n');
    assert.equal(lines.filter((line) => line.length > 0).length, 2);
    assert.equal(lines[lines.length - 1], '', 'the output ends in a line break');
    assert.equal(result.status, 0);
});

test('testTopLevelErrorForNotAnObject', () => {
    const result = runCommand('"a string"\n42\nnull\n[1,2]\ntrue\n');
    for (const response of responsesOf(result)) {
        assert.equal(response.error.name, 'RequestError');
        assert.equal(response.error.message, 'request must be an object');
    }
    assert.equal(result.status, 1);
});

test('testTopLevelErrorForMalformedJson', () => {
    const result = runCommand('{"op": nope}\n');
    const response = responsesOf(result)[0];
    assert.equal(response.error.name, 'RequestError');
    assert.equal(response.error.message, 'malformed JSON');
    assert.equal(result.status, 1);
});

test('testUnknownOperation', () => {
    const result = runCommand('{"op":"noSuchOperation"}\n');
    const response = responsesOf(result)[0];
    assert.equal(response.error.name, 'RequestError');
    assert.equal(response.error.message, 'unknown op: "noSuchOperation"');
    assert.equal(result.status, 1);
});

test('testBadMemberOfASpec', () => {
    const result = runCommand('{"op":"option","new":["a"]}\n');
    const response = responsesOf(result)[0];
    assert.equal(response.error.name, 'RequestError');
    assert.equal(response.error.message, 'bad member: option');
    assert.equal(result.status, 1);
});

test('testExitStatusOneWhenError', () => {
    const result = runCommand('{"op":"options"}\n{"op":"noSuchOperation"}\n');
    assert.equal(result.status, 1);
});

test('testAsciiResponses', () => {
    const request = '{"op":"option","option":{"new":["é","The é option"]},"calls":[["getOpt()"],["getDescription()"]]}';
    const result = runCommand(request);
    for (const line of result.stdout.split('\n')) {
        for (const ch of line) {
            assert.ok(ch.charCodeAt(0) < 128, `the response is ASCII: ${line}`);
        }
    }
    const response = responsesOf(result)[0];
    assert.deepEqual(response.results, ['\u00e9', 'The \u00e9 option']);
});

test('testStdoutOfTheLibrary', () => {
    // the deprecated HelpFormatter prints to System.out when it has no writer
    const request = '{"op":"helpFormatter","calls":[["printHelp(String,Options)","app",'
        + '[["addOption(String,String,boolean,String)","a","alpha",true,"The a"]]]]}';
    const result = runCommand(request);
    const response = responsesOf(result)[0];
    assert.equal(response.stdout, 'usage: app\n -a,--alpha <arg>   The a\n');
});

test('testHelpFormatterWriterMember', () => {
    // the writer the builder supplies is reported as the "writer" member
    const request = '{"op":"helpFormatter","builder":{"printWriter":true},"calls":'
        + '[["printHelp(String,Options)","app",'
        + '[["addOption(String,String,boolean,String)","a","alpha",true,"The a"]]]]}';
    const result = runCommand(request);
    const response = responsesOf(result)[0];
    assert.equal(response.writer, 'usage: app\n -a,--alpha <arg>   The a\n');
    assert.equal(response.stdout, undefined, 'nothing is printed to System.out');
});

test('testHelpOperation', () => {
    const request = '{"op":"help","builder":{"helpAppendable":{"maxWidth":40}},"calls":'
        + '[["printOptions(Options)",[["addOption(String,String,boolean,String)","a","alpha",true,"The a description"]]]]}';
    const result = runCommand(request);
    const response = responsesOf(result)[0];
    assert.equal(response.text, '      Options          Since     Description\n'
        + ' -a, --alpha <arg>      --       The a      \n'
        + '                                  descripti \n'
        + '                                  on        \n'
        + '\n');
});

test('testTextHelpOperation', () => {
    const request = '{"op":"textHelp","appendable":{"maxWidth":40,"leftPad":1,"indent":1},"calls":'
        + '[["appendParagraph(CharSequence)","Hello"],["getTextStyleBuilder()"],["getMaxWidth()"]]}';
    const result = runCommand(request);
    const response = responsesOf(result)[0];
    assert.deepEqual(response.results, [null, 'TextStyle{LEFT, l:1, i:1, true, min:0, max:40}', 40]);
    assert.equal(response.text, ' Hello\n\n');
});

test('testOptionFormatterOperation', () => {
    const request = '{"op":"optionFormatter","option":{"builder":[["option(String)","a"]]},'
        + '"calls":[["getOpt()"],["toSyntaxOption()"]]}';
    const result = runCommand(request);
    const response = responsesOf(result)[0];
    assert.deepEqual(response.results, ['-a', '[-a]']);
});

test('testNoStderrOnSuccess', () => {
    const result = runCommand('{"op":"options"}');
    assert.equal(result.stderr, '');
});

test('testParseOperation', () => {
    const request = '{"op":"parse","parser":"DefaultParser",'
        + '"options":[["addOption(Option)",{"builder":[["option(String)","a"],["hasArg()"],["desc(String)","The a"]]}]],'
        + '"parses":[{"args":["-a","value"],"queries":[["getOptionValue(String)","a"]]}]}';
    const result = runCommand(request);
    const response = responsesOf(result)[0];
    assert.equal(response.results[0].queries[0], 'value');
    assert.deepEqual(response.results[0].options[0], { opt: 'a', longOpt: null, values: ['value'] });
});

test('testParseErrorReported', () => {
    const request = '{"op":"parse","parser":"DefaultParser",'
        + '"options":[["addOption(Option)",{"builder":[["option(String)","a"],["hasArg()"]]}]],'
        + '"parses":[{"args":["-b"],"queries":[["hasOption(String)","a"]]}]}';
    const result = runCommand(request);
    const response = responsesOf(result)[0];
    assert.deepEqual(response.results[0].error, {
        name: 'org.apache.commons.cli.UnrecognizedOptionException',
        message: 'Unrecognized option: -b',
        option: '-b',
    });
    assert.equal(result.status, 1, 'an error reported in a query makes the exit status 1');
});

test('testCommandLineOperation', () => {
    const request = '{"op":"commandLine","builder":[["addArg(String)","rest"],["addOption(Option)",'
        + '{"builder":[["option(String)","a"],["hasArg()"],["argName(String)","letter"]]}]],'
        + '"terminal":"build","queries":[["getArgs()"],["hasOption(String)","a"]]}';
    const result = runCommand(request);
    const response = responsesOf(result)[0];
    assert.deepEqual(response.args, ['rest']);
    assert.deepEqual(response.queries[0], ['rest']);
    assert.equal(response.queries[1], true);
});

test('testOptionOperation', () => {
    const request = '{"op":"option","option":{"builder":[["option(String)","a"],["numberOfArgs(int)",2],'
        + '["valueSeparator()"]],"id":"myOption"},'
        + '"calls":[["getValues()"],["hasArg()"],["getArgName()"]]}';
    const result = runCommand(request);
    const response = responsesOf(result)[0];
    // an option built but not parsed has no values, and its arg name defaults
    assert.deepEqual(response.results, [null, true, null]);
});

test('testOptionsOperation', () => {
    const request = '{"op":"options","options":[["addOption(String,String)","a","alpha"]],'
        + '"calls":[["hasOption(String)","a"],["getOption(String)","a"],["toString()"]]}';
    const result = runCommand(request);
    const response = responsesOf(result)[0];
    assert.equal(response.results[0], true);
    assert.equal(response.results[1].opt, 'a');
    assert.equal(response.results[1].description, 'alpha');
    assert.equal(response.results[2],
        '[ Options: [ short {a=[ Option a :: alpha :: class java.lang.String ]} ] [ long {} ]');
});

test('testGroupOperation', () => {
    const request = '{"op":"group","group":{"id":"g","calls":[["addOption(Option)",'
        + '{"builder":[["option(String)","a"]]}],["addOption(Option)",{"builder":[["option(String)","b"]]}]]},'
        + '"calls":[["getNames()"],["toString()"]]}';
    const result = runCommand(request);
    const response = responsesOf(result)[0];
    assert.deepEqual(response.results, [['a', 'b'], '[-a, -b]']);
});

test('testPatternOperation', () => {
    const request = '{"op":"pattern","calls":[["parsePattern(String)","a:b@cde>f+n%t/m*z#"]]}';
    const result = runCommand(request);
    const response = responsesOf(result)[0];
    const options = response.results[0].options;
    assert.equal(options.length, 10);
    // the codes of the pattern: a String arg, an Object arg, two flags, a File
    // arg, a Class arg, a Number arg, a URL arg, a File[] arg, a Date arg
    assert.equal(options[0].opt, 'a');
    assert.equal(options[0].type, 'class java.lang.String');
    assert.equal(options[1].opt, 'b');
    assert.equal(options[1].type, 'class java.lang.Object');
    assert.equal(options[4].opt, 'e');
    assert.equal(options[4].type, 'class java.io.File');
    assert.equal(options[8].opt, 'm');
    assert.equal(options[8].type, 'class [Ljava.io.File;');
    assert.equal(options[9].opt, 'z');
    assert.equal(options[9].type, 'class java.util.Date');
});

test('testConvertOperation', () => {
    const request = '{"op":"convert","calls":[["createNumber(String)","42"],["createURL(String)","https://example.com/path"]]}';
    const result = runCommand(request);
    const response = responsesOf(result)[0];
    assert.deepEqual(response.results[0], { class: 'java.lang.Long', string: '42' });
    assert.deepEqual(response.results[1], { class: 'java.net.URL', string: 'https://example.com/path' });
});
