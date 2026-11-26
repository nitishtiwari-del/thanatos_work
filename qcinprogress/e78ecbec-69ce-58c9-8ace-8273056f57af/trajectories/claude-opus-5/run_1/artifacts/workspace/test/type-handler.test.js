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
 * Tests the conversion of the text of an option value into a value of its type: the type handler, the converters and
 * the options a pattern describes.
 *
 * @module
 */

import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import * as Converter from '../src/cli/Converter.js';
import * as PatternOptionBuilder from '../src/cli/PatternOptionBuilder.js';
import * as TypeHandler from '../src/cli/TypeHandler.js';
import {
    BIG_DECIMAL,
    BIG_INTEGER,
    BYTE,
    CHARACTER,
    DATE,
    DOUBLE,
    FILE,
    FLOAT,
    INTEGER,
    LONG,
    NUMBER,
    PATH,
    SHORT,
    STRING,
    URL,
} from '../src/java/classes.js';

/**
 * Converts a value and returns its printed form.
 *
 * @param {?string} value the value to convert.
 * @param {import('../src/java/classes.js').JavaClass} type the type to convert to.
 * @return {string} the printed value.
 */
function converted(value, type) {
    return String(TypeHandler.createValue(value, type));
}

describe('TypeHandler', () => {
    it('leaves a string alone', () => {
        assert.equal(converted('x', STRING), 'x');
    });

    it('converts the integral types', () => {
        assert.equal(converted('12', BYTE), '12');
        assert.equal(converted('1234', SHORT), '1234');
        assert.equal(converted('-5', INTEGER), '-5');
        assert.equal(converted('9223372036854775807', LONG), '9223372036854775807');
        assert.equal(converted('123456789012345678901234567890', BIG_INTEGER), '123456789012345678901234567890');
    });

    it('converts the floating-point types', () => {
        assert.equal(converted('1.5', FLOAT), '1.5');
        assert.equal(converted('0.1', DOUBLE), '0.1');
        assert.equal(converted('1e400', DOUBLE), 'Infinity');
        assert.equal(converted('1.500', BIG_DECIMAL), '1.500');
        assert.equal(converted('1e3', BIG_DECIMAL), '1E+3');
    });

    it('converts a number to a long or a double by its decimal point', () => {
        assert.equal(TypeHandler.createValue('12', NUMBER).javaClass, 'java.lang.Long');
        assert.equal(TypeHandler.createValue('1.5', NUMBER).javaClass, 'java.lang.Double');
        assert.equal(String(TypeHandler.createNumber('1.5')), '1.5');
    });

    it('converts a character, which may be a hexadecimal escape', () => {
        assert.equal(converted('A', CHARACTER), 'A');
        assert.equal(converted('ABC', CHARACTER), 'A');
        assert.equal(converted('\\u0041', CHARACTER), 'A');
    });

    it('converts a file and a path, normalizing the name', () => {
        assert.equal(converted('/a//b/', FILE), '/a/b');
        assert.equal(converted('/a//b/', PATH), '/a/b');
        assert.equal(TypeHandler.createValue('/a/b', PATH).javaClass, 'sun.nio.fs.UnixPath');
        assert.equal(String(TypeHandler.createFile('x/')), 'x');
    });

    it('converts a URL and rejects one without a protocol', () => {
        assert.equal(converted('http://example.com/a?b#c', URL), 'http://example.com/a?b#c');
        assert.throws(() => TypeHandler.createURL('nope'), error => {
            assert.equal(error.javaClass, 'org.apache.commons.cli.ParseException');
            assert.equal(error.getMessage(), 'java.net.MalformedURLException: no protocol: nope');
            return true;
        });
    });

    it('converts a date in the format of the default converter', () => {
        assert.equal(converted('Mon Jan 02 03:04:05 UTC 2017', DATE), 'Mon Jan 02 03:04:05 UTC 2017');
        assert.equal(String(TypeHandler.createDate('Mon Jan 02 03:04:05 GMT+01:00 2017')),
            'Mon Jan 02 02:04:05 UTC 2017');
        assert.throws(() => TypeHandler.createDate('nope'), error => {
            assert.equal(error.javaClass, 'java.lang.IllegalArgumentException');
            assert.equal(error.getMessage(),
                'org.apache.commons.cli.ParseException: java.text.ParseException: Unparseable date: "nope"');
            return true;
        });
    });

    it('wraps the failure of a conversion in a parse exception', () => {
        assert.throws(() => TypeHandler.createValue('x', INTEGER), error => {
            assert.equal(error.javaClass, 'org.apache.commons.cli.ParseException');
            assert.equal(error.getMessage(), 'java.lang.NumberFormatException: For input string: "x"');
            return true;
        });
        assert.throws(() => TypeHandler.createValue('1234', BYTE), error => {
            assert.equal(error.getMessage(),
                'java.lang.NumberFormatException: Value out of range. Value:"1234" Radix:10');
            return true;
        });
    });

    it('has no conversion to an array of files', () => {
        assert.throws(() => TypeHandler.createFiles('a,b'), error => {
            assert.equal(error.javaClass, 'java.lang.UnsupportedOperationException');
            assert.equal(error.getMessage(), 'Not yet implemented');
            return true;
        });
    });

    it('answers with the default converter for a type it does not know', () => {
        assert.equal(TypeHandler.getDefault().getConverter(null), Converter.DEFAULT);
        assert.equal(TypeHandler.getDefault().getConverter(STRING), Converter.DEFAULT);
    });

    it('takes a converter map of its own', () => {
        const handler = new TypeHandler.TypeHandler(new Map([[STRING, Converter.NUMBER]]));
        assert.equal(String(handler.getConverter(STRING)('12')), '12');
        assert.equal(handler.getConverter(INTEGER), Converter.DEFAULT);
        assert.throws(() => new TypeHandler.TypeHandler(null), error => {
            assert.equal(error.javaClass, 'java.lang.NullPointerException');
            assert.equal(error.getMessage(), 'converterMap');
            return true;
        });
    });
});

describe('PatternOptionBuilder', () => {
    it('names the type of every value code', () => {
        assert.equal(PatternOptionBuilder.getValueType(':'), STRING);
        assert.equal(PatternOptionBuilder.getValueType('%'), NUMBER);
        assert.equal(PatternOptionBuilder.getValueType('#'), DATE);
        assert.equal(PatternOptionBuilder.getValueType('>'), FILE);
        assert.equal(PatternOptionBuilder.getValueType('/'), URL);
        assert.equal(PatternOptionBuilder.getValueType('a'), null);
        assert.equal(PatternOptionBuilder.isValueCode('!'), true);
        assert.equal(PatternOptionBuilder.isValueCode('a'), false);
    });

    it('builds the options a pattern describes', () => {
        const options = PatternOptionBuilder.parsePattern('a:b%c!d');
        assert.deepEqual(options.getOptions().map(option => option.getKey()), ['a', 'b', 'c', 'd']);
        assert.equal(options.getOption('a').hasArg(), true);
        assert.equal(options.getOption('a').getType(), STRING);
        assert.equal(options.getOption('b').getType(), NUMBER);
        assert.equal(options.getOption('c').hasArg(), false);
        assert.equal(options.getOption('c').isRequired(), true);
        assert.equal(options.getOption('d').hasArg(), false);
    });

    it('builds no options from an empty pattern', () => {
        assert.deepEqual(PatternOptionBuilder.parsePattern('').getOptions(), []);
    });

    it('has no conversion for the code of an array of files', () => {
        const option = PatternOptionBuilder.parsePattern('f*x').getOption('f');
        assert.throws(() => option.getConverter()('a'), error => {
            assert.equal(error.javaClass, 'java.lang.UnsupportedOperationException');
            assert.equal(error.getMessage(), 'Not yet implemented');
            return true;
        });
    });

    it('leaves the last option of a pattern without the converter of its type', () => {
        // The option the pattern ends with is built without the converter the loop collected, as in Java.
        const option = PatternOptionBuilder.parsePattern('f*').getOption('f');
        assert.equal(option.getType().getName(), '[Ljava.io.File;');
        assert.equal(option.getConverter()('a'), 'a');
    });
});

describe('the converters', () => {
    it('keeps the string it is given by default', () => {
        assert.equal(Converter.DEFAULT('x'), 'x');
    });

    it('reads a number as a long or a double', () => {
        assert.equal(String(Converter.NUMBER('12')), '12');
        assert.equal(String(Converter.NUMBER('1.5')), '1.5');
        assert.throws(() => Converter.NUMBER('x'), error => {
            assert.equal(error.javaClass, 'java.lang.NumberFormatException');
            return true;
        });
    });

    it('raises for a null string where Java dereferences one', () => {
        assert.throws(() => Converter.NUMBER(null), error => {
            assert.equal(error.javaClass, 'java.lang.NullPointerException');
            assert.equal(error.getMessage(), null);
            return true;
        });
    });
});
