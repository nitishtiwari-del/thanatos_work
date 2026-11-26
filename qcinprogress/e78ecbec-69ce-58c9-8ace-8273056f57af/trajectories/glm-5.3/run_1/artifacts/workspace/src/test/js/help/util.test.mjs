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
 * The tests of the help package's Util, ported from help/UtilTest, and of the
 * text styles the tables are laid out with, ported from TextStyleTests.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { indexOfNonWhitespace, isEmpty, ltrim, rtrim } from '../../../main/js/help/util.js';
import { TextStyle, Alignment, textStyleBuilder } from '../../../main/js/index.js';

/** The whitespace and the non-breaking spaces the original's parameterized tests run over. */
function charArgs() {
    const cases = [];
    const whitespace = [' ', '\t', '\n', '\f', '\r',
        String.fromCharCode(0x0020), // Character.SPACE_SEPARATOR
        String.fromCharCode(0x2028), // Character.LINE_SEPARATOR
        String.fromCharCode(0x2029), // Character.PARAGRAPH_SEPARATOR
        '\u000B', // VERTICAL TABULATION.
        '\u001C', // FILE SEPARATOR.
        '\u001D', // GROUP SEPARATOR.
        '\u001E', // RECORD SEPARATOR.
        '\u001F' // UNIT SEPARATOR.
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

test('UtilTest testFindNonWhitespacePos', () => {
    assert.equal(indexOfNonWhitespace(null, 0), -1);
    assert.equal(indexOfNonWhitespace('', 0), -1);
});

for (const [c, isWhitespace] of charArgs()) {
    test(`UtilTest testFindNonWhitespacePos: 0x${c.codePointAt(0).toString(16)}`, () => {
        let text = `${c}World`;
        assert.equal(indexOfNonWhitespace(text, 0), isWhitespace ? 1 : 0);
        text = `${c}${c}${c}`;
        assert.equal(indexOfNonWhitespace(text, 0), isWhitespace ? -1 : 0);
    });
}

test('UtilTest testIsEmpty', () => {
    assert.ok(isEmpty(null), 'null string should be empty');
    assert.ok(isEmpty(''), 'empty string should be empty');
    assert.ok(!isEmpty(' '), 'string with whitespace should not be empty');
});

for (const [c, isWhitespace] of charArgs()) {
    test(`UtilTest testRtrim: 0x${c.codePointAt(0).toString(16)}`, () => {
        if (isWhitespace) {
            assert.equal(rtrim(`worx${c}`), 'worx', `Did not process character 0x${c.codePointAt(0).toString(16)}`);
        } else {
            assert.notEqual(rtrim(`worx${c}`), 'worx', `Did not process character 0x${c.codePointAt(0).toString(16)}`);
        }
        const text = `${c}${c}${c}`;
        assert.equal(ltrim(text), isWhitespace ? '' : text);
    });
}

/** The styles the original's parameterized testPad runs over, with both results. */
function padTestData() {
    const cases = [];
    const builder = textStyleBuilder();
    builder.setIndent(5);
    builder.setLeftPad(5);
    builder.setMinWidth(4);
    builder.setScalable(true);

    // undefined creates result of original text + indent
    builder.setMaxWidth(TextStyle.UNSET_MAX_WIDTH);
    builder.setAlignment(Alignment.LEFT);
    cases.push([builder.get(), 'Hello world', '     Hello world']);

    builder.setAlignment(Alignment.RIGHT);
    cases.push([builder.get(), 'Hello world', '     Hello world']);

    builder.setAlignment(Alignment.CENTER);
    cases.push([builder.get(), 'Hello world', '  Hello world   ']);

    // width less than text length creates result of original text
    builder.setMaxWidth(5);
    builder.setAlignment(Alignment.LEFT);
    cases.push([builder.get(), 'Hello world', 'Hello world']);

    builder.setAlignment(Alignment.RIGHT);
    cases.push([builder.get(), 'Hello world', 'Hello world']);

    builder.setAlignment(Alignment.CENTER);
    cases.push([builder.get(), 'Hello world', 'Hello world']);

    // width greater than text length + indent creates result of text length with indent
    builder.setMaxWidth(20);
    builder.setAlignment(Alignment.LEFT);
    cases.push([builder.get(), 'Hello world         ', '     Hello world    ']);

    builder.setAlignment(Alignment.RIGHT);
    cases.push([builder.get(), '         Hello world', '         Hello world']);

    builder.setAlignment(Alignment.CENTER);
    cases.push([builder.get(), '    Hello world     ', '    Hello world     ']);

    // width greater than text length and less than text length + indent creates result of text length + pad
    builder.setMaxWidth(14);
    builder.setAlignment(Alignment.LEFT);
    cases.push([builder.get(), 'Hello world   ', 'Hello world   ']);

    builder.setAlignment(Alignment.RIGHT);
    cases.push([builder.get(), '   Hello world', '   Hello world']);

    builder.setAlignment(Alignment.CENTER);
    cases.push([builder.get(), ' Hello world  ', ' Hello world  ']);

    return cases;
}

test('TextStyleTests testDefaultStyle', () => {
    const underTest = TextStyle.DEFAULT;
    assert.equal(underTest.getAlignment(), Alignment.LEFT);
    assert.ok(underTest.isScalable());
    assert.equal(underTest.getLeftPad(), 0);
    assert.equal(underTest.getMinWidth(), 0);
    assert.equal(underTest.getMaxWidth(), TextStyle.UNSET_MAX_WIDTH);
});

padTestData().forEach(([underTest, unindentedString, indentedString], index) => {
    test(`TextStyleTests testPad: ${index}`, () => {
        assert.equal(underTest.pad(false, 'Hello world'), unindentedString, 'Unindented string test failed');
        assert.equal(underTest.pad(true, 'Hello world'), indentedString, 'Indented string test failed');
    });
});
