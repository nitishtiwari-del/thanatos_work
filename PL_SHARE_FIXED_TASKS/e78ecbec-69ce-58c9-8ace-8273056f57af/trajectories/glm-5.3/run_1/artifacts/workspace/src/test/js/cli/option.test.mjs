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
 * The tests of Option, ported from OptionTest. The original's serialization
 * test is not ported: the JavaScript package has no Java serialization.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { Option, UNINITIALIZED, UNLIMITED_VALUES, deprecatedAttributesBuilder,
    CLASS_STRING, CLASS_INTEGER, CLASS_CHAR_SEQUENCE } from '../../../main/js/index.js';
import { UnsupportedOperationException, IllegalStateException, IllegalArgumentException,
    NullPointerException } from '../../../main/js/java/errors.js';

/**
 * An Option with a default value, the original test's DefaultOption.
 */
class DefaultOption extends Option {
    constructor(opt, description, defaultValue) {
        super(opt, true, description);
        this.defaultValue = defaultValue;
    }

    getValue() {
        return super.getValue() !== null && super.getValue() !== undefined ? super.getValue() : this.defaultValue;
    }
}

/**
 * An Option that lets addValue add the value, the original test's TestOption.
 */
class TestOption extends Option {
    addValue(value) {
        this.processValue(value);
        return true;
    }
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
 * Asserts all the properties of the option the original's checkOption does.
 */
function checkOption(option, opt, description, longOpt, numArgs, argName, required, optionalArg, valueSeparator,
    cls, deprecatedDesc, deprecatedForRemoval, deprecatedSince) {
    assert.equal(option.getOpt(), opt);
    assert.equal(option.getDescription(), description);
    assert.equal(option.getLongOpt(), longOpt);
    assert.equal(option.getArgs(), numArgs);
    assert.equal(option.getArgName(), argName);
    assert.equal(option.isRequired(), required);
    assert.equal(option.hasOptionalArg(), optionalArg);
    assert.equal(option.hasArg(), numArgs > 0);
    assert.equal(option.acceptsArg(), numArgs > 0);
    assert.equal(option.getValueSeparator(), valueSeparator);
    assert.equal(option.getType(), cls);
    if (deprecatedDesc !== null) {
        assert.equal(option.getDeprecated().getDescription(), deprecatedDesc);
    }
    if (deprecatedForRemoval !== null) {
        assert.equal(option.getDeprecated().isForRemoval(), deprecatedForRemoval);
    }
    if (deprecatedSince !== null) {
        assert.equal(option.getDeprecated().getSince(), deprecatedSince);
    }
}

test('testAddValue', () => {
    const option = new Option('f', null);
    assertThrows(() => option.addValue(''), UnsupportedOperationException);
    assertThrows(() => option.processValue(''), IllegalStateException);
});

test('testBuilderDeprecatedBuildEmpty', () => {
    assertThrows(() => Option.builder().build(), IllegalStateException);
});

test('testBuilderEmpty', () => {
    assertThrows(() => Option.builder().get(), IllegalStateException);
});

test('testBuilderInsufficientParams1', () => {
    assertThrows(() => Option.builder().desc('desc').get(), IllegalStateException);
});

test('testBuilderInsufficientParams2', () => {
    assertThrows(() => Option.builder(null).desc('desc').get(), IllegalStateException);
});

test('testBuilderInvalidOptionName0', () => {
    assertThrows(() => Option.builder().option(null).get(), IllegalStateException);
    assertThrows(() => Option.builder().option(''), IllegalArgumentException);
    assertThrows(() => Option.builder().option(' '), IllegalArgumentException);
});

test('testBuilderInvalidOptionName1', () => {
    assertThrows(() => Option.builder().option('invalid?'), IllegalArgumentException);
});

test('testBuilderInvalidOptionName2', () => {
    assertThrows(() => Option.builder().option('invalid@'), IllegalArgumentException);
});

test('testBuilderInvalidOptionName3', () => {
    assertThrows(() => Option.builder('invalid?'), IllegalArgumentException);
});

test('testBuilderInvalidOptionName4', () => {
    assertThrows(() => Option.builder('invalid@'), IllegalArgumentException);
});

test('testBuilderMethods', () => {
    const defaultSeparator = '\u0000';

    checkOption(Option.builder('a').desc('desc').get(), 'a', 'desc', null, UNINITIALIZED, null, false, false,
        defaultSeparator, CLASS_STRING, null, null, null);
    checkOption(Option.builder('a').desc('desc').get(), 'a', 'desc', null, UNINITIALIZED, null, false, false,
        defaultSeparator, CLASS_STRING, null, null, null);
    checkOption(Option.builder('a').desc('desc').longOpt('aaa').get(), 'a', 'desc', 'aaa', UNINITIALIZED, null,
        false, false, defaultSeparator, CLASS_STRING, null, null, null);
    checkOption(Option.builder('a').desc('desc').hasArg(true).get(), 'a', 'desc', null, 1, null, false, false,
        defaultSeparator, CLASS_STRING, null, null, null);
    checkOption(Option.builder('a').desc('desc').hasArg(false).get(), 'a', 'desc', null, UNINITIALIZED, null,
        false, false, defaultSeparator, CLASS_STRING, null, null, null);
    checkOption(Option.builder('a').desc('desc').hasArg(true).get(), 'a', 'desc', null, 1, null, false, false,
        defaultSeparator, CLASS_STRING, null, null, null);
    checkOption(Option.builder('a').desc('desc').numberOfArgs(3).get(), 'a', 'desc', null, 3, null, false, false,
        defaultSeparator, CLASS_STRING, null, null, null);
    checkOption(Option.builder('a').desc('desc').required(true).get(), 'a', 'desc', null, UNINITIALIZED, null,
        true, false, defaultSeparator, CLASS_STRING, null, null, null);
    checkOption(Option.builder('a').desc('desc').required(false).get(), 'a', 'desc', null, UNINITIALIZED, null,
        false, false, defaultSeparator, CLASS_STRING, null, null, null);
    checkOption(Option.builder('a').desc('desc').optionalArg(true).get(), 'a', 'desc', null, 1, null, false, true,
        defaultSeparator, CLASS_STRING, null, null, null);
    checkOption(Option.builder('a').desc('desc').valueSeparator(':').get(), 'a', 'desc', null, UNINITIALIZED, null,
        false, false, ':', CLASS_STRING, null, null, null);
    checkOption(Option.builder('a').desc('desc').type(CLASS_INTEGER).get(), 'a', 'desc', null, UNINITIALIZED, null,
        false, false, defaultSeparator, CLASS_INTEGER, null, null, null);
    checkOption(Option.builder('a').desc('desc').type(null).get(), 'a', 'desc', null, UNINITIALIZED, null, false,
        false, defaultSeparator, CLASS_STRING, null, null, null);
    checkOption(Option.builder().option('a').desc('desc').type(CLASS_INTEGER).get(), 'a', 'desc', null,
        UNINITIALIZED, null, false, false, defaultSeparator, CLASS_INTEGER, null, null, null);
    // Deprecated
    checkOption(Option.builder().option('a').desc('desc').type(CLASS_INTEGER).deprecated().get(), 'a', 'desc',
        null, UNINITIALIZED, null, false, false, defaultSeparator, CLASS_INTEGER, '', false, '');
    checkOption(Option.builder().option('a').desc('desc').type(CLASS_INTEGER)
        .deprecated(deprecatedAttributesBuilder().get()).get(), 'a', 'desc', null, UNINITIALIZED, null, false,
        false, defaultSeparator, CLASS_INTEGER, '', false, '');
    checkOption(Option.builder().option('a').desc('desc').type(CLASS_INTEGER)
        .deprecated(deprecatedAttributesBuilder().setDescription('X').get()).get(), 'a', 'desc', null,
        UNINITIALIZED, null, false, false, defaultSeparator, CLASS_INTEGER, 'X', false, '');
    checkOption(Option.builder().option('a').desc('desc').type(CLASS_INTEGER)
        .deprecated(deprecatedAttributesBuilder().setDescription('X').setForRemoval(true).get()).get(), 'a',
        'desc', null, UNINITIALIZED, null, false, false, defaultSeparator, CLASS_INTEGER, 'X', true, '');
    checkOption(Option.builder().option('a').desc('desc').type(CLASS_INTEGER)
        .deprecated(deprecatedAttributesBuilder().setDescription('X').setForRemoval(true).setSince('2.0').get())
        .get(), 'a', 'desc', null, UNINITIALIZED, null, false, false, defaultSeparator, CLASS_INTEGER, 'X', true,
        '2.0');
});

test('testClear', () => {
    const option = new TestOption('x', true, '');
    assert.ok(option.getValuesList().length === 0);
    option.addValue('a');
    assert.equal(option.getValuesList().length, 1);
    option.clearValues();
    assert.ok(option.getValuesList().length === 0);
});

// See https://issues.apache.org/jira/browse/CLI-21
test('testClone', () => {
    const a = new TestOption('a', true, '');
    const b = a.clone();
    assert.ok(a.equals(b));
    assert.notEqual(a, b);
    a.setDescription('a');
    assert.equal(b.getDescription(), '');
    b.setArgs(2);
    b.addValue('b1');
    b.addValue('b2');
    assert.equal(a.getArgs(), 1);
    assert.ok(a.getValuesList().length === 0);
    assert.equal(b.getValues().length, 2);
});

test('testEquals', () => {
    const option1a = new Option('1', null);
    const option1b = new Option('1', null);
    const option2 = new Option('2', null);
    assert.ok(option1a.equals(option1a));
    assert.ok(option1a.equals(option1b));
    assert.ok(option1b.equals(option1a));
    assert.ok(!option1a.equals(option2));
    assert.ok(!option1b.equals(option2));
    assert.ok(!option2.equals(option1a));
    assert.ok(!option2.equals(''));
});

test('testGetValue', () => {
    const option = new Option('f', null);
    option.setArgs(UNLIMITED_VALUES);

    assert.equal(option.getValue('default'), 'default');
    assert.equal(option.getValue(0), null);

    option.processValue('foo');

    assert.equal(option.getValue(), 'foo');
    assert.equal(option.getValue(0), 'foo');
    assert.equal(option.getValue('default'), 'foo');
});

test('testHasArgName', () => {
    const option = new Option('f', null);

    option.setArgName(null);
    assert.ok(!option.hasArgName());

    option.setArgName('');
    assert.ok(!option.hasArgName());

    option.setArgName('file');
    assert.ok(option.hasArgName());
});

test('testHasArgs', () => {
    const option = new Option('f', null);

    option.setArgs(0);
    assert.ok(!option.hasArgs());

    option.setArgs(1);
    assert.ok(!option.hasArgs());

    option.setArgs(10);
    assert.ok(option.hasArgs());

    option.setArgs(UNLIMITED_VALUES);
    assert.ok(option.hasArgs());

    option.setArgs(UNINITIALIZED);
    assert.ok(!option.hasArgs());
});

test('testHashCode', () => {
    assert.notEqual(Option.builder('test').get().hashCode(), Option.builder('test2').get().hashCode());
    assert.notEqual(Option.builder('test').get().hashCode(), Option.builder().longOpt('test').get().hashCode());
    assert.notEqual(Option.builder('test').get().hashCode(),
        Option.builder('test').longOpt('long test').get().hashCode());
});

test('testProcessValue', () => {
    const option = new Option('D', true, 'Define property');
    option.setValueSeparator('=');
    const exception = assertThrows(() => option.processValue(null), NullPointerException);
    assert.ok(exception.message.includes('value'));
});

test('testSubclass', () => {
    const option = new DefaultOption('f', 'file', 'myfile.txt');
    const clone = option.clone();
    assert.equal(clone.getValue(), 'myfile.txt');
    assert.ok(clone instanceof DefaultOption);
});

test('testTypeClass', () => {
    const option = new Option('f', null);
    assert.equal(option.getType(), CLASS_STRING);
    option.setType(CLASS_CHAR_SEQUENCE);
    assert.equal(option.getType(), CLASS_CHAR_SEQUENCE);
});

test('testTypeObject', () => {
    const option = new Option('f', null);
    assert.equal(option.getType(), CLASS_STRING);
    const type = CLASS_CHAR_SEQUENCE;
    option.setType(type);
    assert.equal(option.getType(), CLASS_CHAR_SEQUENCE);
});
