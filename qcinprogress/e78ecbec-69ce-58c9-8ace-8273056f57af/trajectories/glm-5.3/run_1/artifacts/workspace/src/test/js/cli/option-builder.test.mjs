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
 * The tests of the static OptionBuilder, ported from OptionBuilderTest.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { OptionBuilder, CLASS_STRING, CLASS_FLOAT } from '../../../main/js/index.js';
import { IllegalArgumentException, IllegalStateException } from '../../../main/js/java/errors.js';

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

test('testBaseOptionCharOpt', () => {
    OptionBuilder.withDescription('option description');
    const base = OptionBuilder.create('o');
    assert.equal(base.getOpt(), 'o');
    assert.equal(base.getDescription(), 'option description');
    assert.ok(!base.hasArg());
});

test('testBaseOptionStringOpt', () => {
    OptionBuilder.withDescription('option description');
    const base = OptionBuilder.create('o');
    assert.equal(base.getOpt(), 'o');
    assert.equal(base.getDescription(), 'option description');
    assert.ok(!base.hasArg());
});

test('testBuilderIsResettedAlways', () => {
    OptionBuilder.withDescription('JUnit');
    assertThrows(() => OptionBuilder.create('"'), IllegalArgumentException);
    assert.equal(OptionBuilder.create('x').getDescription(), null, 'we inherited a description');
    assertThrows(() => OptionBuilder.create(), IllegalStateException);
    assert.equal(OptionBuilder.create('x').getDescription(), null, 'we inherited a description');
});

test('testCompleteOption', () => {
    OptionBuilder.withLongOpt('simple option');
    OptionBuilder.hasArg();
    OptionBuilder.isRequired();
    OptionBuilder.hasArgs();
    OptionBuilder.withType(CLASS_FLOAT);
    OptionBuilder.withDescription('this is a simple option');
    const simple = OptionBuilder.create('s');
    assert.equal(simple.getOpt(), 's');
    assert.equal(simple.getLongOpt(), 'simple option');
    assert.equal(simple.getDescription(), 'this is a simple option');
    assert.equal(simple.getType(), CLASS_FLOAT);
    assert.ok(simple.hasArg());
    assert.ok(simple.isRequired());
    assert.ok(simple.hasArgs());
});

test('testCreateIncompleteOption', () => {
    assertThrows(() => OptionBuilder.create(), IllegalStateException);
    // implicitly reset the builder
    OptionBuilder.create('opt');
});

test('testIllegalOptions', () => {
    OptionBuilder.withDescription('option description');
    // bad single character option
    assertThrows(() => OptionBuilder.create('"'), IllegalArgumentException);
    // bad character in option string
    assertThrows(() => OptionBuilder.create('opt`'), IllegalArgumentException);
    // valid option
    OptionBuilder.create('opt');
});

test('testOptionArgNumbers', () => {
    OptionBuilder.withDescription('option description');
    OptionBuilder.hasArgs(2);
    const opt = OptionBuilder.create('o');
    assert.equal(opt.getArgs(), 2);
});

test('testSpecialOptChars', () => {
    OptionBuilder.withDescription('help options');
    // '?'
    const opt1 = OptionBuilder.create('?');
    assert.equal(opt1.getOpt(), '?');
    OptionBuilder.withDescription('read from stdin');
    // '@'
    const opt2 = OptionBuilder.create('@');
    assert.equal(opt2.getOpt(), '@');
    // ' '
    assertThrows(() => OptionBuilder.create(' '), IllegalArgumentException);
});

test('testTwoCompleteOptions', () => {
    OptionBuilder.withLongOpt('simple option');
    OptionBuilder.hasArg();
    OptionBuilder.isRequired();
    OptionBuilder.hasArgs();
    OptionBuilder.withType(CLASS_FLOAT);
    OptionBuilder.withDescription('this is a simple option');
    let simple = OptionBuilder.create('s');
    assert.equal(simple.getOpt(), 's');
    assert.equal(simple.getLongOpt(), 'simple option');
    assert.equal(simple.getDescription(), 'this is a simple option');
    assert.equal(simple.getType(), CLASS_FLOAT);
    assert.ok(simple.hasArg());
    assert.ok(simple.isRequired());
    assert.ok(simple.hasArgs());
    OptionBuilder.withLongOpt('dimple option');
    OptionBuilder.hasArg();
    OptionBuilder.withDescription('this is a dimple option');
    simple = OptionBuilder.create('d');
    assert.equal(simple.getOpt(), 'd');
    assert.equal(simple.getLongOpt(), 'dimple option');
    assert.equal(simple.getDescription(), 'this is a dimple option');
    assert.equal(simple.getType(), CLASS_STRING);
    assert.ok(simple.hasArg());
    assert.ok(!simple.isRequired());
    assert.ok(!simple.hasArgs());
});
