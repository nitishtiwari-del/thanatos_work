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
 * The tests of the values a parse reports for every option shape, ported from
 * ValuesTest.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { Options, OptionBuilder, PosixParser } from '../../../main/js/index.js';

/** The command line of the original's setUp(). */
function setUp() {
    const options = new Options();

    options.addOption('a', false, 'toggle -a');
    options.addOption('b', true, 'set -b');
    options.addOption('c', 'c', false, 'toggle -c');
    options.addOption('d', 'd', true, 'set -d');

    options.addOption(OptionBuilder.withLongOpt('e').hasArgs().withDescription('set -e ').create('e'));
    options.addOption('f', 'f', false, 'jk');
    options.addOption(OptionBuilder.withLongOpt('g').hasArgs(2).withDescription('set -g').create('g'));
    options.addOption(OptionBuilder.withLongOpt('h').hasArg().withDescription('set -h').create('h'));
    options.addOption(OptionBuilder.withLongOpt('i').withDescription('set -i').create('i'));
    options.addOption(OptionBuilder.withLongOpt('j').hasArgs().withDescription('set -j').withValueSeparator('=')
        .create('j'));
    options.addOption(OptionBuilder.withLongOpt('k').hasArgs().withDescription('set -k').withValueSeparator('=')
        .create('k'));
    options.addOption(OptionBuilder.withLongOpt('m').hasArgs().withDescription('set -m').withValueSeparator()
        .create('m'));

    const args = [
        '-a',
        '-b', 'foo',
        '--c',
        '--d', 'bar',
        '-e', 'one', 'two',
        '-f',
        'arg1', 'arg2',
        '-g', 'val1', 'val2', 'arg3',
        '-h', 'val1', '-i',
        '-h', 'val2',
        '-jkey=value',
        '-j', 'key=value',
        '-kkey1=value1',
        '-kkey2=value2',
        '-mkey=value'
    ];

    return new PosixParser().parse(options, args);
}

test('testCharSeparator', () => {
    const cmd = setUp();
    // tests the char methods of CommandLine that delegate to the String methods
    assert.ok(cmd.hasOptionByName('j'), 'Option j is not set');
    assert.ok(cmd.hasOptionChar('j'), 'Option j is not set');
    assert.deepEqual(cmd.getOptionValuesByName('j'), ['key', 'value', 'key', 'value']);
    assert.deepEqual(cmd.getOptionValuesChar('j'), ['key', 'value', 'key', 'value']);

    assert.ok(cmd.hasOptionByName('k'), 'Option k is not set');
    assert.ok(cmd.hasOptionChar('k'), 'Option k is not set');
    assert.deepEqual(cmd.getOptionValuesByName('k'), ['key1', 'value1', 'key2', 'value2']);
    assert.deepEqual(cmd.getOptionValuesChar('k'), ['key1', 'value1', 'key2', 'value2']);

    assert.ok(cmd.hasOptionByName('m'), 'Option m is not set');
    assert.ok(cmd.hasOptionChar('m'), 'Option m is not set');
    assert.deepEqual(cmd.getOptionValuesByName('m'), ['key', 'value']);
    assert.deepEqual(cmd.getOptionValuesChar('m'), ['key', 'value']);
});

test('testComplexValues', () => {
    const cmd = setUp();
    assert.ok(cmd.hasOptionByName('i'), 'Option i is not set');
    assert.ok(cmd.hasOptionByName('h'), 'Option h is not set');
    assert.deepEqual(cmd.getOptionValuesByName('h'), ['val1', 'val2']);
});

test('testExtraArgs', () => {
    const cmd = setUp();
    assert.deepEqual(cmd.getArgs(), ['arg1', 'arg2', 'arg3'], 'Extra args');
});

test('testMultipleArgValues', () => {
    const cmd = setUp();
    assert.ok(cmd.hasOptionByName('e'), 'Option e is not set');
    assert.deepEqual(cmd.getOptionValuesByName('e'), ['one', 'two']);
});

test('testShortArgs', () => {
    const cmd = setUp();
    assert.ok(cmd.hasOptionByName('a'), 'Option a is not set');
    assert.ok(cmd.hasOptionByName('c'), 'Option c is not set');

    assert.equal(cmd.getOptionValuesByName('a'), null);
    assert.equal(cmd.getOptionValuesByName('c'), null);
});

test('testShortArgsWithValue', () => {
    const cmd = setUp();
    assert.ok(cmd.hasOptionByName('b'), 'Option b is not set');
    assert.equal(cmd.getOptionValueByName('b'), 'foo');
    assert.equal(cmd.getOptionValuesByName('b').length, 1);

    assert.ok(cmd.hasOptionByName('b'), 'Option b is not set');
    assert.equal(cmd.getOptionValueByName('d'), 'bar');
    assert.equal(cmd.getOptionValuesByName('d').length, 1);
});

test('testTwoArgValues', () => {
    const cmd = setUp();
    assert.ok(cmd.hasOptionByName('g'), 'Option g is not set');
    assert.deepEqual(cmd.getOptionValuesByName('g'), ['val1', 'val2']);
});
