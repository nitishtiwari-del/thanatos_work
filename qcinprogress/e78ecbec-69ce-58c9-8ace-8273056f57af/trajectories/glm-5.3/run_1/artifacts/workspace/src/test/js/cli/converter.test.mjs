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
 * The tests of the standard converters, ported from ConverterTests. The
 * original's Class and Object conversions load Java classes; here they run
 * with the classes the package knows.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { Converter, CLASS_STRING } from '../../../main/js/index.js';
import { JDouble, JLong } from '../../../main/js/java/numbers.js';
import { File } from '../../../main/js/java/file.js';
import { JDate } from '../../../main/js/java/date.js';
import { URL } from '../../../main/js/java/url.js';
import { ClassNotFoundException, NumberFormatException } from '../../../main/js/java/errors.js';

/** The java.text.ParseException the date converter throws. */
class TextParseException extends Error {
}

/**
 * Runs the function and returns the exception it throws, asserting its Java
 * class name the way the original's assertThrows does.
 */
function assertThrowsNamed(fn, className) {
    let e;
    try {
        fn();
    } catch (caught) {
        e = caught;
    }
    assert.notEqual(e, undefined, `expected ${className} to be thrown`);
    assert.equal(e.className ?? e.name, className);
    return e;
}

test('ConverterTests testClass', () => {
    assert.equal(Converter.CLASS('java.lang.String'), CLASS_STRING);
    assertThrowsNamed(() => Converter.CLASS('foo.bar'), 'java.lang.ClassNotFoundException');
});

test('ConverterTests testDate', () => {
    assertThrowsNamed(() => Converter.DATE('whatever'), 'java.text.ParseException');

    /*
     * Dates calculated from strings are dependent upon configuration and environment settings for the
     * machine on which the test is running.  To avoid this problem, convert the time into a string
     * and then unparse that using the converter.  This produces strings that always match the correct
     * time zone.
     */
    const expected = new JDate(1023400137000);
    const formatted = expected.toString();
    assert.deepEqual(Converter.DATE(formatted), expected);

    assertThrowsNamed(() => Converter.DATE('Jun 06 17:48:57 EDT 2002'), 'java.text.ParseException');
});

test('ConverterTests testFile', () => {
    assert.deepEqual(Converter.FILE('some.txt'), new File('some.txt'));
});

/** The number cases the original's parameterized testNumber runs. */
const NUMBER_CASES = [
    ['123', new JLong(123n)],
    ['12.3', new JDouble(12.3)],
    ['-123', new JLong(-123n)],
    ['-12.3', new JDouble(-12.3)],
    ['.3', new JDouble(0.3)],
    ['-.3', new JDouble(-0.3)],
    ['0x5F', null],
    ['2,3', null],
    ['1.2.3', null]
];

for (const [str, expected] of NUMBER_CASES) {
    test(`ConverterTests testNumber: ${JSON.stringify(str)}`, () => {
        if (expected !== null) {
            assert.deepEqual(Converter.NUMBER(str), expected);
        } else {
            assertThrowsNamed(() => Converter.NUMBER(str), 'java.lang.NumberFormatException');
        }
    });
}

test('ConverterTests testObject', () => {
    assertThrowsNamed(() => Converter.OBJECT('foo.bar'), 'java.lang.ClassNotFoundException');
});

test('ConverterTests testUrl', () => {
    assert.deepEqual(Converter.URL('http://apache.org'), new URL('http://apache.org'));
    assertThrowsNamed(() => Converter.URL('foo.bar'), 'java.net.MalformedURLException');
});
