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
 * The tests of the example XhtmlHelpAppendable, ported from
 * XhtmlHelpAppendableTest.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { XhtmlHelpAppendable } from './xhtml-help-appendable.mjs';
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

/** A builder the appendable writes to, with the text it collected. */
function setUp() {
    let sb = '';
    const appendable = {
        append(text) { sb += text; return this; },
    };
    const underTest = new XhtmlHelpAppendable(appendable);
    return {
        underTest,
        toString: () => sb,
        setLength: () => { sb = ''; },
    };
}

test('testAppendHeaderTest', () => {
    const sb = setUp();
    sb.underTest.appendHeader(1, 'Hello World');
    assert.equal(sb.toString(), '<h1>Hello World</h1>\n');
    sb.setLength();
    sb.underTest.appendHeader(2, 'Hello World');
    assert.equal(sb.toString(), '<h2>Hello World</h2>\n');
    sb.setLength();
    assertThrows(() => sb.underTest.appendHeader(0, 'Hello World'), IllegalArgumentException);
});

test('testAppendListTest', () => {
    const sb = setUp();
    const entries = ['one', 'two', 'three'];
    sb.underTest.appendList(true, entries);
    assert.equal(sb.toString(), '<ol>\n  <li>one</li>\n  <li>two</li>\n  <li>three</li>\n</ol>\n');
    sb.setLength();
    sb.underTest.appendList(false, entries);
    assert.equal(sb.toString(), '<ul>\n  <li>one</li>\n  <li>two</li>\n  <li>three</li>\n</ul>\n');
});

test('testAppendParagraphFormatTest', () => {
    const sb = setUp();
    sb.underTest.appendParagraphFormat('Hello %s World %,d', ['Joe', new JInteger(309)]);
    assert.equal(sb.toString(), '<p>Hello Joe World 309</p>\n');
});

test('testAppendParagraphTest', () => {
    const sb = setUp();
    sb.underTest.appendParagraph('Hello World');
    assert.equal(sb.toString(), '<p>Hello World</p>\n');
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
        "<table class='commons_cli_table'>",
        "  <caption>The caption</caption>",
        '  <tr>',
        '    <th>one</th>',
        '    <th>two</th>',
        '    <th>three</th>',
        '  </tr>',
        '  <tr>',
        '    <td>uno</td>',
        '    <td>dos</td>',
        '    <td>tres</td>',
        '  </tr>',
        '  <tr>',
        '    <td>aon</td>',
        '    <td>dh&aacute;</td>',
        '    <td>tr&iacute;</td>',
        '  </tr>',
        '  <tr>',
        '    <td>واحد</td>',
        '    <td>اثنين</td>',
        '    <td>ثلاثة</td>',
        '  </tr>',
        '</table>',
    ];
    let table = tableDefinition('The caption', styles, headers, rows);
    sb.underTest.appendTable(table);
    let actual = readLines(sb.toString());
    assert.deepEqual(actual, expected, 'full table failed');
    table = tableDefinition(null, styles, headers, rows);
    expected.splice(1, 1);
    sb.setLength();
    sb.underTest.appendTable(table);
    actual = readLines(sb.toString());
    assert.deepEqual(actual, expected);
    table = tableDefinition(null, styles, headers, []);
    expected = [
        "<table class='commons_cli_table'>",
        '  <tr>',
        '    <th>one</th>',
        '    <th>two</th>',
        '    <th>three</th>',
        '  </tr>',
        '</table>',
    ];
    sb.setLength();
    sb.underTest.appendTable(table);
    actual = readLines(sb.toString());
    assert.deepEqual(actual, expected, 'no rows test failed');
});

test('testAppendTitleTest', () => {
    const sb = setUp();
    sb.underTest.appendTitle('Hello World');
    assert.equal(sb.toString(), "<span class='commons_cli_title'>Hello World</span>\n");
});
