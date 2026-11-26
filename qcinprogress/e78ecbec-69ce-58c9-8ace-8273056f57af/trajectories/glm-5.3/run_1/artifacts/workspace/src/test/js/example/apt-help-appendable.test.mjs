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
 * The tests of the example AptHelpAppendable, ported from
 * AptHelpAppendableTest.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { AptHelpAppendable } from './apt-help-appendable.mjs';
import { tableDefinition } from '../../../main/js/index.js';
import { TextStyle } from '../../../main/js/help/text-style.js';
import { IllegalArgumentException } from '../../../main/js/java/errors.js';
import { JInteger } from '../../../main/js/java/numbers.js';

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
 * Reads the lines the original's IOUtils.readLines gives: the text split at
 * its line breaks, without the empty part a text ending in a line break has.
 * @param {string} text the text
 * @returns {string[]} the lines
 */
function readLines(text) {
    const lines = text.split('\n');
    if (lines.length > 0 && lines[lines.length - 1] === '') {
        lines.pop();
    }
    return lines;
}

/** An appendable the formatter writes to, with the text it collected. */
function setUp() {
    let sb = '';
    const appendable = {
        append(text) { sb += text; return this; },
    };
    const underTest = new AptHelpAppendable(appendable);
    return {
        underTest,
        toString: () => sb,
        setLength: () => { sb = ''; },
    };
}

test('testAppendFormatTest', () => {
    const sb = setUp();
    sb.underTest.appendFormat('Big %s and Phantom %,d', ['Joe', new JInteger(309)]);
    assert.equal(sb.toString(), 'Big Joe and Phantom 309');
});

test('testAppendHeaderTest', () => {
    const sb = setUp();
    sb.underTest.appendHeader(1, 'Hello World');
    assert.equal(sb.toString(), '* Hello World\n\n');
    sb.setLength();
    sb.underTest.appendHeader(2, 'Hello World');
    assert.equal(sb.toString(), '** Hello World\n\n');
    sb.setLength();
    assertThrows(() => sb.underTest.appendHeader(0, 'Hello World'), IllegalArgumentException);
});

test('testAppendListTest', () => {
    const sb = setUp();
    const entries = ['one', 'two', 'three'];
    sb.underTest.appendList(true, entries);
    assert.equal(sb.toString(), '    [[1]] one\n    [[2]] two\n    [[3]] three\n\n');
    sb.setLength();
    sb.underTest.appendList(false, entries);
    assert.equal(sb.toString(), '    * one\n    * two\n    * three\n\n');
});

test('testAppendParagraphFormatTest', () => {
    const sb = setUp();
    sb.underTest.appendParagraphFormat('Hello %s World %,d', ['Big Joe', new JInteger(309)]);
    assert.equal(sb.toString(), '  Hello Big Joe World 309\n\n');
});

test('testAppendParagraphTest', () => {
    const sb = setUp();
    sb.underTest.appendParagraph('Hello World');
    assert.equal(sb.toString(), '  Hello World\n\n');
});

test('testAppendTableTest', () => {
    const sb = setUp();
    const styles = [TextStyle.DEFAULT, TextStyle.DEFAULT, TextStyle.DEFAULT];
    const headers = ['one', 'two', 'three'];
    const rows = [
        ['uno', 'dos', 'tres'],
        ['aon', 'dhá', 'trí'],
        ['واحد', 'اثنين', 'ثلاثة'],
    ];
    let expected = [
        '*-----+-----+-------+',
        '| one | two | three |',
        '*-----+-----+-------+',
        '| uno | dos | tres |',
        '*-----+-----+-------+',
        '| aon | dhá | trí |',
        '*-----+-----+-------+',
        '| واحد | اثنين | ثلاثة |',
        '*-----+-----+-------+',
        'The caption',
        '',
    ];
    let table = tableDefinition('The caption', styles, headers, rows);
    sb.underTest.appendTable(table);
    let actual = readLines(sb.toString());
    assert.deepEqual(actual, expected, 'full table failed');
    table = tableDefinition(null, styles, headers, rows);
    expected.splice(9, 1);
    sb.setLength();
    sb.underTest.appendTable(table);
    actual = readLines(sb.toString());
    assert.deepEqual(actual, expected);
    table = tableDefinition(null, styles, headers, []);
    expected = [
        '*-----+-----+-------+',
        '| one | two | three |',
        '*-----+-----+-------+',
        '',
    ];
    sb.setLength();
    sb.underTest.appendTable(table);
    actual = readLines(sb.toString());
    assert.deepEqual(actual, expected, 'no rows test failed');
});

test('testAppendTitleTest', () => {
    const sb = setUp();
    sb.setLength();
    sb.underTest.appendTitle('Hello World');
    assert.equal(sb.toString(), '        -----\n        Hello World\n        -----\n\nHello World\n\n');
});
