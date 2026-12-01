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
 * The tests of the value conversion, ported from TypeHandlerTest and
 * ConverterTests. The original's Class and Object conversions rely on the
 * Java runtime loading the named classes, and its file conversions on a file
 * system, so those cases run with the classes the package knows instead, and
 * the conversions that open files are not ported.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { Converter, TypeHandler, createClass, createDate, createFile, createFiles, createNumber,
    createURL, createValue, createValueAsObject, createDefaultMap, CLASS_BYTE, CLASS_CHARACTER, CLASS_CHAR_SEQUENCE, CLASS_CLASS,
    CLASS_DATE, CLASS_DOUBLE, CLASS_FILE, CLASS_FLOAT, CLASS_INTEGER, CLASS_LONG, CLASS_NUMBER,
    CLASS_PATH, CLASS_SHORT, CLASS_STRING, CLASS_URL, CLASS_VALUE, DATE_VALUE, EXISTING_FILE_VALUE,
    FILE_VALUE, FILES_VALUE, NUMBER_VALUE, STRING_VALUE, URL_VALUE, ParseException } from
    '../../../main/js/index.js';
import { JByte, JCharacter, JDouble, JFloat, JInteger, JLong, JShort } from '../../../main/js/java/numbers.js';
import { CLASS_BIGINTEGER, CLASS_BIGDECIMAL, JBigInteger, JBigDecimal } from '../../../main/js/java/bignum.js';
import { CLASS_PATH_INTERFACE } from '../../../main/js/java/classes.js';
import { File, getPath } from '../../../main/js/java/file.js';
import { JDate } from '../../../main/js/java/date.js';
import { URL } from '../../../main/js/java/url.js';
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

/** The class of the value the port built. */
function className(value) {
    return value.getClass().getName();
}

test('testCreateClass', () => {
    assert.equal(createClass('java.lang.String'), CLASS_STRING);
});

test('testCreateDate', () => {
    for (const time of [0, 0, 40000 * 1000]) {
        const date = new JDate(time);
        assert.equal(createDate(date.toString()).time, date.time);
    }
});

test('testCreateFile', () => {
    assert.deepEqual(createFile('some-file.txt'), new File('some-file.txt'));
});

test('testCreateFiles', () => {
    assertThrows(() => createFiles(null), UnsupportedOperationException);
});

test('testCreateNumber', () => {
    assert.deepEqual(createNumber('0'), new JLong(0n));
    assert.deepEqual(createNumber('0.0'), new JDouble(0));
});

test('testCreateURL', () => {
    const url = createURL('https://commons.apache.org');
    assert.equal(className(url), 'java.net.URL');
    assert.equal(url.toString(), 'https://commons.apache.org');
});

/**
 * The conversion cases the original's parameterized testCreateValue runs: the
 * value, the type to convert to, and the value expected or the exception. The
 * date is formatted from the fixture the way the original formats it, so the
 * string matches the zone the dates print in.
 */
const DATE_FIXTURE = new JDate(1023400137000);

const CASES = [
    ['what ever', CLASS_VALUE, ParseException],
    ['java.lang.String', CLASS_VALUE, CLASS_STRING],

    ['what ever', DATE_VALUE, ParseException],
    [DATE_FIXTURE.toString(), DATE_VALUE, DATE_FIXTURE],

    ['non-existing.file', EXISTING_FILE_VALUE, ParseException],

    ['some-file.txt', FILE_VALUE, new File('some-file.txt')],

    ['some-path.txt', CLASS_PATH_INTERFACE, getPath('some-path.txt')],

    // the PatternOptionBuilder.FILES_VALUE is not registered so it should just return the string
    ['some.files', FILES_VALUE, 'some.files'],

    ['just-a-string', CLASS_INTEGER, ParseException],
    ['5', CLASS_INTEGER, new JInteger(5)],
    ['5.5', CLASS_INTEGER, ParseException],
    ['9223372036854775807', CLASS_INTEGER, ParseException],

    ['just-a-string', CLASS_LONG, ParseException],
    ['5', CLASS_LONG, new JLong(5n)],
    ['5.5', CLASS_LONG, ParseException],

    ['just-a-string', CLASS_SHORT, ParseException],
    ['5', CLASS_SHORT, new JShort(5)],
    ['5.5', CLASS_SHORT, ParseException],
    ['2147483647', CLASS_SHORT, ParseException],

    ['just-a-string', CLASS_BYTE, ParseException],
    ['5', CLASS_BYTE, new JByte(5)],
    ['5.5', CLASS_BYTE, ParseException],
    ['32767', CLASS_BYTE, ParseException],

    ['just-a-string', CLASS_CHARACTER, new JCharacter('j')],
    ['5', CLASS_CHARACTER, new JCharacter('5')],
    ['5.5', CLASS_CHARACTER, new JCharacter('5')],
    ['\\u0124', CLASS_CHARACTER, new JCharacter('Ĥ')],

    ['just-a-string', CLASS_DOUBLE, ParseException],
    ['5', CLASS_DOUBLE, new JDouble(5)],
    ['5.5', CLASS_DOUBLE, new JDouble(5.5)],

    ['just-a-string', CLASS_FLOAT, ParseException],
    ['5', CLASS_FLOAT, new JFloat(5)],
    ['5.5', CLASS_FLOAT, new JFloat(5.5)],
    ['1.7976931348623157E308', CLASS_FLOAT, new JFloat(Number.POSITIVE_INFINITY)],

    ['just-a-string', CLASS_BIGINTEGER, ParseException],
    ['5', CLASS_BIGINTEGER, new JBigInteger(5n)],
    ['5.5', CLASS_BIGINTEGER, ParseException],

    ['just-a-string', CLASS_BIGDECIMAL, ParseException],
    ['5', CLASS_BIGDECIMAL, new JBigDecimal(5n, 0)],
    ['5.5', CLASS_BIGDECIMAL, new JBigDecimal(55n, 1)],

    ['1.5', NUMBER_VALUE, new JDouble(1.5)],
    ['15', NUMBER_VALUE, new JLong(15n)],
    ['not a number', NUMBER_VALUE, ParseException],

    ['String', STRING_VALUE, 'String'],

    ['https://commons.apache.org', URL_VALUE, new URL('https://commons.apache.org')],
    ['Malformed-url', URL_VALUE, ParseException]
];

for (const [str, type, expected] of CASES) {
    test(`testCreateValue: ${JSON.stringify(str)} as ${type.name}`, () => {
        if (typeof expected === 'function') {
            assertThrows(() => createValue(str, type), expected);
            assertThrows(() => createValueAsObject(str, type), expected);
        } else {
            assert.deepEqual(createValue(str, type), expected);
            assert.deepEqual(createValueAsObject(str, type), expected);
        }
    });
}

test('testRegister', () => {
    const map = createDefaultMap();
    const typeHandler = new TypeHandler(map);
    assert.equal(typeHandler.getConverter(CLASS_PATH_INTERFACE), Converter.PATH);
    try {
        const pathConverter = () => getPath('foo');
        map.set(CLASS_PATH_INTERFACE, pathConverter);
        assert.equal(typeHandler.getConverter(CLASS_PATH_INTERFACE), pathConverter);
    } finally {
        map.delete(CLASS_PATH_INTERFACE);
        assert.equal(typeHandler.getConverter(CLASS_PATH_INTERFACE), Converter.DEFAULT);
    }
});
