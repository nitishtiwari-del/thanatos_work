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
 * The tests of the options built from patterns, ported from
 * PatternOptionBuilderTest. The original's Class and Object conversions load
 * Java classes and its file conversions read files; here the class cases run
 * with the classes the package knows and the readable-file case is not ported.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { parsePattern, Options, PosixParser, MissingOptionException, CLASS_STRING } from '../../../main/js/index.js';
import { JDouble, JLong } from '../../../main/js/java/numbers.js';
import { File } from '../../../main/js/java/file.js';
import { JDate } from '../../../main/js/java/date.js';
import { URL } from '../../../main/js/java/url.js';
import { PrintStream, setStreams } from '../../../main/js/java/system.js';
import { UnsupportedOperationException } from '../../../main/js/java/errors.js';

/**
 * Runs the function and returns the exception it throws, asserting its class
 * the way the original's assertThrows does.
 */
function assertThrows(fn, errorClass) {
    try {
        fn();
    } catch (e) {
        assert.ok(e instanceof errorClass, `expected ${errorClass.name}, got ${e}`);
        return e;
    }
    assert.fail(`expected ${errorClass.name} to be thrown`);
    return null;
}

/**
 * Runs the function with System.err captured, so the message the library
 * prints does not leak into the test output.
 * @param {Function} fn the function to run
 * @returns {string} the text written to System.err
 */
function captureStderr(fn) {
    let captured = '';
    const stream = new PrintStream((s) => { captured += s; });
    const savedOut = undefined;
    setStreams(savedOut, stream);
    try {
        fn();
    } finally {
        setStreams(new PrintStream((s) => process.stdout.write(s)),
            new PrintStream((s) => process.stderr.write(s)));
    }
    return captured;
}

test('testClassPattern', () => {
    const options = parsePattern('c+d+');
    const parser = new PosixParser();
    const line = parser.parse(options, ['-c', 'java.lang.String', '-d', 'System.DateTime']);
    assert.equal(line.getOptionObject('c'), CLASS_STRING, 'c value');
    assert.equal(line.getOptionObject('d'), null, 'd value');
});

test('testEmptyPattern', () => {
    const options = parsePattern('');
    assert.ok(options.getOptions().length === 0);
});

test('testExistingFilePatternFileNotExist', () => {
    const options = parsePattern('f<');
    const parser = new PosixParser();
    const line = parser.parse(options, ['-f', 'non-existing.file']);
    const object = captureStderr(() => assert.equal(line.getOptionObject('f'), null, 'option f parsed'));
    assert.ok(object.includes('Exception found converting f to desired type:'), 'stderr: ' + object);
});

test('testNumberPattern', () => {
    const options = parsePattern('n%d%x%');
    const parser = new PosixParser();
    // 3,5 fails validation.
    const line = parser.parse(options, ['-n', '1', '-d', '2.1', '-x', '3,5']);
    assert.equal(line.getOptionObject('n').getClass().getName(), 'java.lang.Long', 'n object class');
    assert.deepEqual(line.getOptionObject('n'), new JLong(1n), 'n value');
    assert.equal(line.getOptionObject('d').getClass().getName(), 'java.lang.Double', 'd object class');
    assert.deepEqual(line.getOptionObject('d'), new JDouble(2.1), 'd value');
    assert.equal(line.getOptionObject('x'), null, 'x object');
});

test('testObjectPattern', () => {
    const options = parsePattern('o@i@n@');
    const parser = new PosixParser();
    const line = parser.parse(options, ['-o', 'java.lang.String', '-i', 'java.util.Calendar', '-n', 'System.DateTime']);
    // The port knows no Calendar class, so it fails the object conversion the
    // same way the original's class without a no-arg constructor does.
    const captured = captureStderr(() => {
        assert.equal(line.getOptionObject('o'), '', 'o value');
        assert.equal(line.getOptionObject('i'), null, 'i value');
        assert.equal(line.getOptionObject('n'), null, 'n value');
    });
    assert.ok(captured.includes('Exception found converting i to desired type:'), 'stderr: ' + captured);
});

test('testRequiredOption', () => {
    const options = parsePattern('!n%m%');
    const parser = new PosixParser();
    const e = assertThrows(() => parser.parse(options, ['']), MissingOptionException);
    assert.equal(e.getMissingOptions().length, 1);
    assert.ok(e.getMissingOptions().includes('n'));
});

test('testSimplePattern', () => {
    /*
     * Dates calculated from strings are dependent upon configuration and environment settings for the
     * machine on which the test is running.  To avoid this problem, convert the time into a string
     * and then unparse that using the converter.  This produces strings that always match the correct
     * time zone.
     */
    const options = parsePattern('a:b@cde>f+n%t/m*z#');
    const expectedDate = new JDate(1023400137000);
    const args = ['-c', '-a', 'foo', '-b', 'java.lang.String', '-e', 'build.xml', '-f', 'java.lang.String',
        '-n', '4.5', '-t', 'https://commons.apache.org', '-z', expectedDate.toString(), '-m', 'test*'];
    const parser = new PosixParser();
    const line = parser.parse(options, args);
    const objectOf = (name) => line.getOptionObject(name);
    const objectOfChar = (name) => line.getOptionObjectChar(name);
    captureStderr(() => {
        // tests the String methods and the char methods that delegate to them
        assert.equal(line.getOptionValueByName('a'), 'foo', 'flag a');
        assert.equal(objectOf('a'), 'foo', 'string flag a');
        assert.ok(line.hasOptionByName('c'), 'boolean true flag c');
        assert.ok(!line.hasOptionByName('d'), 'boolean false flag d');
        assert.deepEqual(objectOf('e'), new File('build.xml'), 'file flag e');
        assert.equal(objectOf('f'), CLASS_STRING, 'class flag f');
        assert.deepEqual(objectOf('n'), new JDouble(4.5), 'number flag n');
        assert.deepEqual(objectOf('t'), new URL('https://commons.apache.org'), 'url flag t');
        assert.equal(line.getOptionValueChar('a'), 'foo', 'flag a');
        assert.equal(objectOfChar('a'), 'foo', 'string flag a');
        assert.ok(line.hasOptionChar('c'), 'boolean true flag c');
        assert.ok(!line.hasOptionChar('d'), 'boolean false flag d');
        assert.deepEqual(objectOfChar('e'), new File('build.xml'), 'file flag e');
        assert.equal(objectOfChar('f'), CLASS_STRING, 'class flag f');
        assert.deepEqual(objectOfChar('n'), new JDouble(4.5), 'number flag n');
        assert.deepEqual(objectOfChar('t'), new URL('https://commons.apache.org'), 'url flag t');
        // FILES NOT SUPPORTED YET
        assertThrows(() => objectOfChar('m'), UnsupportedOperationException);
        assert.deepEqual(objectOfChar('z'), expectedDate, 'date flag z');
    });
});

test('testUntypedPattern', () => {
    const options = parsePattern('abc');
    const parser = new PosixParser();
    const line = parser.parse(options, ['-abc']);
    assert.ok(line.hasOptionChar('a'));
    assert.equal(line.getOptionObjectChar('a'), null, 'value a');
    assert.ok(line.hasOptionChar('b'));
    assert.equal(line.getOptionObjectChar('b'), null, 'value b');
    assert.ok(line.hasOptionChar('c'));
    assert.equal(line.getOptionObjectChar('c'), null, 'value c');
});

test('testURLPattern', () => {
    const options = parsePattern('u/v/');
    const parser = new PosixParser();
    const line = parser.parse(options, ['-u', 'https://commons.apache.org', '-v', 'foo://commons.apache.org']);
    assert.deepEqual(line.getOptionObject('u'), new URL('https://commons.apache.org'), 'u value');
    assert.equal(line.getOptionObject('v'), null, 'v value');
});
