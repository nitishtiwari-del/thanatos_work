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
 * The tests of the TextHelpAppendable of the help package, ported from
 * help/TextHelpAppendableTest.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { TextHelpAppendable, TextHelpAppendable as Appendable, TextStyle, Alignment, textStyleBuilder,
    HELP_DEFAULT_WIDTH, HELP_DEFAULT_LEFT_PAD, HELP_DEFAULT_INDENT, indexOfWrap, tableDefinition } from
    '../../../main/js/index.js';
import { JStringBuilder } from '../../../main/js/java/strings.js';
import { JInteger } from '../../../main/js/java/numbers.js';
import { IllegalArgumentException } from '../../../main/js/java/errors.js';

/** The whitespace and the non-breaking spaces of help/UtilTest. */
function charArgs() {
    const cases = [];
    const whitespace = [' ', '\t', '\n', '\f', '\r',
        String.fromCharCode(0x2028), // Character.LINE_SEPARATOR
        String.fromCharCode(0x2029), // Character.PARAGRAPH_SEPARATOR
        '\u000B', '\u001C', '\u001D', '\u001E', '\u001F'
    ];
    const nonBreakingSpace = ['\u00A0', '\u2007', '\u202F'];
    for (const c of whitespace) {
        cases.push([c, true]);
    }
    for (const c of nonBreakingSpace) {
        cases.push([c, false]);
    }
    return cases;
}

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

/** A fresh TextHelpAppendable over a fresh builder, with the builder. */
function setUp() {
    const sb = new JStringBuilder();
    return { sb, underTest: new TextHelpAppendable(sb) };
}

test('testAdjustTableFormat', () => {
    // test width smaller than header
    const table = tableDefinition('Testing',
        [textStyleBuilder().setMaxWidth(3).get()],
        ['header'],
        // "data" shorter than "header"
        [['data']]);
    const { underTest } = setUp();
    const actual = underTest.adjustTableFormat(table);
    assert.equal(actual.columnTextStyles()[0].getMaxWidth(), 'header'.length);
    assert.equal(actual.columnTextStyles()[0].getMinWidth(), 'header'.length);
});

test('testAppend', () => {
    const { sb, underTest } = setUp();
    const c = String.fromCharCode(0x1F44D);
    underTest.append(c);
    assert.equal(sb.length(), 1);
    assert.equal(sb.toString(), c);

    sb.setLength(0);
    underTest.append('Hello');
    assert.equal(sb.toString(), 'Hello');
});

test('testAppendHeader', () => {
    const expected = [' Hello World', ' ===========', ''];

    let writer = setUp();
    writer.underTest.appendHeader(1, 'Hello World');
    assert.deepEqual(readLines(writer.sb.toString()), expected, 'header 1 failed');

    writer = setUp();
    writer.underTest.appendHeader(2, 'Hello World');
    assert.deepEqual(readLines(writer.sb.toString()), [' Hello World', ' %%%%%%%%%%%', ''], 'header 2 failed');

    writer = setUp();
    writer.underTest.appendHeader(3, 'Hello World');
    assert.deepEqual(readLines(writer.sb.toString()), [' Hello World', ' +++++++++++', ''], 'header 3 failed');

    writer = setUp();
    writer.underTest.appendHeader(4, 'Hello World');
    assert.deepEqual(readLines(writer.sb.toString()), [' Hello World', ' ___________', ''], 'header 4 failed');

    writer = setUp();
    writer.underTest.appendHeader(5, 'Hello World');
    assert.deepEqual(readLines(writer.sb.toString()), [' Hello World', ' ___________', ''], 'header 5 failed');

    writer = setUp();
    assertThrows(() => writer.underTest.appendHeader(0, 'Hello World'), IllegalArgumentException);

    writer = setUp();
    writer.underTest.appendHeader(5, '');
    assert.equal(writer.sb.length(), 0, 'empty string test failed');

    writer = setUp();
    writer.underTest.appendHeader(5, null);
    assert.equal(writer.sb.length(), 0, 'null test failed');
});

test('testAppendList', () => {
    const entries = ['one', 'two', 'three'];
    let { sb, underTest } = setUp();
    let expected = ['  1. one', '  2. two', '  3. three', ''];
    underTest.appendList(true, entries);
    assert.deepEqual(readLines(sb.toString()), expected, 'ordered list failed');

    ({ sb, underTest } = setUp());
    expected = ['  * one', '  * two', '  * three', ''];
    underTest.appendList(false, entries);
    assert.deepEqual(readLines(sb.toString()), expected, 'unordered list failed');

    ({ sb, underTest } = setUp());
    underTest.appendList(false, []);
    assert.deepEqual(readLines(sb.toString()), [], 'empty list failed');

    ({ sb, underTest } = setUp());
    underTest.appendList(false, null);
    assert.deepEqual(readLines(sb.toString()), [], 'null list failed');
});

test('testAppendParagraph', () => {
    const expected = [' Hello World', ''];

    let { sb, underTest } = setUp();
    underTest.appendParagraph('Hello World');
    assert.deepEqual(readLines(sb.toString()), expected);

    ({ sb, underTest } = setUp());
    underTest.appendParagraph('');
    assert.equal(sb.length(), 0, 'empty string test failed');

    ({ sb, underTest } = setUp());
    underTest.appendParagraph(null);
    assert.equal(sb.length(), 0, 'null test failed');
});

test('testAppendParagraphFormat', () => {
    const expected = [' Hello Joe World 309', ''];

    let { sb, underTest } = setUp();
    // the original passes the int as an Integer
    underTest.appendParagraphFormat('Hello %s World %,d', ['Joe', new JInteger(309)]);
    assert.deepEqual(readLines(sb.toString()), expected);

    ({ sb, underTest } = setUp());
    underTest.appendParagraphFormat('', []);
    assert.equal(sb.length(), 0, 'empty string test failed');
});

test('testAppendTable', () => {
    const styleBuilder = textStyleBuilder();
    const styles = [
        styleBuilder.setIndent(2).get(),
        styleBuilder.setIndent(0).setLeftPad(5).setAlignment(Alignment.RIGHT).get()
    ];
    const headers = ['fox', 'time'];
    const rows = [
        ['The quick brown fox jumps over the lazy dog',
            'Now is the time for all good people to come to the aid of their country'],
        ['Léimeann an sionnach donn gasta thar an madra leisciúil',
            'Anois an t-am do na daoine maithe go léir teacht i gcabhair ar a dtír']
    ];

    let expected = [
        ' Common Phrases',
        '',
        '               fox                                       time                   ',
        ' The quick brown fox jumps over           Now is the time for all good people to',
        '   the lazy dog                                 come to the aid of their country',
        ' Léimeann an sionnach donn gasta       Anois an t-am do na daoine maithe go léir',
        '   thar an madra leisciúil                           teacht i gcabhair ar a dtír',
        ''
    ];

    let table = tableDefinition('Common Phrases', styles, headers, rows);
    let { sb, underTest } = setUp();
    underTest.setMaxWidth(80);
    underTest.appendTable(table);
    assert.deepEqual(readLines(sb.toString()), expected, 'full table failed');

    table = tableDefinition(null, styles, headers, rows);
    expected = expected.slice(2);
    ({ sb, underTest } = setUp());
    underTest.setMaxWidth(80);
    underTest.appendTable(table);
    assert.deepEqual(readLines(sb.toString()), expected);

    table = tableDefinition(null, styles, headers, []);
    expected = [' fox     time', ''];
    ({ sb, underTest } = setUp());
    underTest.setMaxWidth(80);
    underTest.appendTable(table);
    assert.deepEqual(readLines(sb.toString()), expected, 'no rows test failed');
});

test('testAppendTitle', () => {
    const expected = [' Hello World', ' ###########', ''];

    let { sb, underTest } = setUp();
    underTest.appendTitle('Hello World');
    assert.deepEqual(readLines(sb.toString()), expected);

    ({ sb, underTest } = setUp());
    underTest.appendTitle('');
    assert.equal(sb.length(), 0, 'empty string test failed');

    ({ sb, underTest } = setUp());
    underTest.appendTitle(null);
    assert.equal(sb.length(), 0, 'null test failed');
});

test('testGetStyleBuilder', () => {
    const { underTest } = setUp();
    const builder = underTest.getTextStyleBuilder();
    assert.equal(builder.getIndent(), Appendable.DEFAULT_INDENT,
        'Default indent value was changed, some tests may fail');
    assert.equal(builder.getLeftPad(), Appendable.DEFAULT_LEFT_PAD,
        'Default left pad value was changed, some tests may fail');
    assert.equal(builder.getMaxWidth(), Appendable.DEFAULT_WIDTH,
        'Default width value was changed, some tests may fail');
});

test('testindexOfWrapPos', () => {
    const testString = 'The quick brown fox jumps over\tthe lazy dog';

    assert.equal(indexOfWrap(testString, 10, 0), 9, 'did not find end of word');
    assert.equal(indexOfWrap(testString, 14, 0), 9, 'did not backup to end of word');
    assert.equal(indexOfWrap(testString, 15, 0), 15, 'did not find word at 15');
    assert.equal(indexOfWrap(testString, 16, 0), 15);
    assert.equal(indexOfWrap(testString, 15, 20), 30, 'did not find break character');
    assert.equal(indexOfWrap(testString, 150, 0), 30, 'did not handle text shorter than width');

    assertThrows(() => indexOfWrap('', 0, 0), IllegalArgumentException);
    assert.equal(indexOfWrap('Hello', 4, 0), 3);
});

for (const [c, isWhitespace] of charArgs()) {
    test(`testindexOfWrapPosWithWhitespace: 0x${c.codePointAt(0).toString(16)}`, () => {
        const text = `Hello${c}World`;
        assert.equal(indexOfWrap(text, 7, 0), isWhitespace ? 5 : 6);
    });
}

test('testMakeColumnQueue', () => {
    const text = 'The quick brown fox jumps over the lazy dog';
    const styleBuilder = textStyleBuilder().setMaxWidth(10).setIndent(0).setLeftPad(0);

    const { underTest } = setUp();
    let expected = ['The quick ', 'brown fox ', 'jumps over', 'the lazy  ', 'dog       '];

    let result = underTest.makeColumnQueue(text, styleBuilder.get());
    assert.deepEqual([...result], expected, 'left aligned failed');

    expected = [' The quick', ' brown fox', 'jumps over', '  the lazy', '       dog'];
    styleBuilder.setAlignment(Alignment.RIGHT);

    result = underTest.makeColumnQueue(text, styleBuilder.get());
    assert.deepEqual([...result], expected, 'right aligned failed');

    expected = ['The quick ', 'brown fox ', 'jumps over', ' the lazy ', '   dog    '];
    styleBuilder.setAlignment(Alignment.CENTER);

    result = underTest.makeColumnQueue(text, styleBuilder.get());
    assert.deepEqual([...result], expected, 'center aligned failed');

    expected = ['      The quick', '          brown', '            fox', '          jumps',
        '       over the', '       lazy dog'];
    styleBuilder.setAlignment(Alignment.RIGHT).setLeftPad(5).setIndent(2);

    result = underTest.makeColumnQueue(text, styleBuilder.get());
    assert.deepEqual([...result], expected, 'right aligned failed');
});

test('testMakeColumnQueueWithMultipleTrailingLineBreaks', () => {
    // this test should work with any n>1 multiple trailing characters from TestHelpAppendable.BREAK_CHAR_SET.
    const text = `Header\t${String.fromCharCode(0x2029)}`;
    const styleBuilder = textStyleBuilder().setMaxWidth(10).setIndent(0).setLeftPad(0);

    const expected = ['Header    ', '          '];

    const { underTest } = setUp();
    const result = underTest.makeColumnQueue(text, styleBuilder.get());
    assert.deepEqual([...result], expected, 'left aligned failed');
});

test('testPrintWrapped', () => {
    let text = 'The quick brown fox jumps over the lazy dog';
    const styleBuilder = textStyleBuilder().setMaxWidth(10).setIndent(0).setLeftPad(0);

    let { sb, underTest } = setUp();
    let expected = ['The quick', 'brown fox', 'jumps over', 'the lazy', 'dog'];
    underTest.printWrappedWithStyle(text, styleBuilder.get());
    assert.deepEqual(readLines(sb.toString()), expected, 'left aligned failed');

    ({ sb, underTest } = setUp());
    expected = [' The quick', ' brown fox', 'jumps over', '  the lazy', '       dog'];
    styleBuilder.setAlignment(Alignment.RIGHT);

    underTest.printWrappedWithStyle(text, styleBuilder.get());
    assert.deepEqual(readLines(sb.toString()), expected, 'right aligned failed');

    ({ sb, underTest } = setUp());
    expected = ['The quick', 'brown fox', 'jumps over', ' the lazy', '   dog'];
    styleBuilder.setAlignment(Alignment.CENTER);

    underTest.printWrappedWithStyle(text, styleBuilder.get());
    assert.deepEqual(readLines(sb.toString()), expected, 'center aligned failed');

    ({ sb, underTest } = setUp());
    expected = [' The quick brown fox jumps over the lazy dog'];

    assert.equal(underTest.getLeftPad(), HELP_DEFAULT_LEFT_PAD, 'unexpected page left pad');
    assert.equal(underTest.getIndent(), HELP_DEFAULT_INDENT, 'unexpected page indent');
    assert.equal(underTest.getMaxWidth(), HELP_DEFAULT_WIDTH, 'unexpected page width');
    underTest.printWrapped(text);
    assert.deepEqual(readLines(sb.toString()), expected, 'default format aligned failed');

    ({ sb, underTest } = setUp());
    text += '.\nNow is the time for all good people to come to the aid of their country.';
    expected = [' The quick brown fox jumps over the lazy dog.',
        '    Now is the time for all good people to come to the aid of their',
        '    country.'];
    underTest.printWrapped(text);
    assert.deepEqual(readLines(sb.toString()), expected, 'default format aligned failed');
});

test('testResize', () => {
    const { underTest } = setUp();
    let tsBuilder = textStyleBuilder().setIndent(2).setMaxWidth(3);
    underTest.resizeBuilder(tsBuilder, 0.5);
    assert.equal(tsBuilder.getIndent(), 0);

    tsBuilder = textStyleBuilder().setIndent(4).setMaxWidth(6);
    underTest.resizeBuilder(tsBuilder, 0.5);
    assert.equal(tsBuilder.getIndent(), 1);
});

test('testResizeTableFormat', () => {
    const { underTest } = setUp();
    underTest.setMaxWidth(150);
    const table = tableDefinition('Caption',
        [textStyleBuilder().setMinWidth(20).setMaxWidth(100).get()], ['header'], [['one']]);
    const result = underTest.adjustTableFormat(table);
    assert.equal(result.columnTextStyles()[0].getMinWidth(), 20, 'Minimum width should not be reset');
    assert.equal(result.columnTextStyles()[0].getMaxWidth(), 100, 'Maximum width should not be reset');
});

test('testSetIndent', () => {
    const { underTest } = setUp();
    assert.equal(underTest.getIndent(), HELP_DEFAULT_INDENT,
        'Default indent value was changed, some tests may fail');
    underTest.setIndent(HELP_DEFAULT_INDENT + 2);
    assert.equal(underTest.getIndent(), HELP_DEFAULT_INDENT + 2);
});

test('testWriteColumnQueues', () => {
    const queues = [
        ['The quick ', 'brown fox ', 'jumps over', 'the lazy  ', 'dog       '],
        ['     Now is the', '     time for  ', '     all good  ', '     people to ',
            '     come to   ', '     the aid of', '     their     ', '     country   ']
    ];

    const styleBuilder = textStyleBuilder().setMaxWidth(10).setIndent(0).setLeftPad(0);

    const columns = [styleBuilder.get(), styleBuilder.setLeftPad(5).get()];

    const expected = [
        ' The quick      Now is the',
        ' brown fox      time for  ',
        ' jumps over     all good  ',
        ' the lazy       people to ',
        ' dog            come to   ',
        '                the aid of',
        '                their     ',
        '                country   '
    ];

    const { sb, underTest } = setUp();
    underTest.writeColumnQueues(queues, columns);
    assert.deepEqual(readLines(sb.toString()), expected);
});
