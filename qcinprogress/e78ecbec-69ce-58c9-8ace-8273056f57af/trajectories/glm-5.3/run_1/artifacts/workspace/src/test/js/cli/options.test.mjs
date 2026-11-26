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
 * The tests of Options, ported from OptionsTest.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { Options, Option, OptionBuilder, OptionGroup, PosixParser, CLASS_INTEGER,
    deprecatedAttributesBuilder, MissingOptionException } from '../../../main/js/index.js';
import { IllegalArgumentException } from '../../../main/js/java/errors.js';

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

/** The original's assertToStrings: the two toString forms never throw and are not null. */
function assertToStrings(option) {
    assert.notEqual(option.toString(), null);
    assert.notEqual(option.toDeprecatedString(), null);
}

test('testAddConflictingOptions', () => {
    const options1 = new Options();
    const optionGroup1 = new OptionGroup();
    optionGroup1.addOption(Option.builder('a').get());
    optionGroup1.addOption(Option.builder('b').get());
    options1.addOptionGroup(optionGroup1);
    options1.addOption(Option.builder('x').get());
    options1.addOption(Option.builder('y').get());
    const options2 = new Options();
    const optionGroup2 = new OptionGroup();
    optionGroup2.addOption(Option.builder('x').type(CLASS_INTEGER).get());
    optionGroup2.addOption(Option.builder('b').type(CLASS_INTEGER).get());
    options2.addOptionGroup(optionGroup2);
    options2.addOption(Option.builder('c').get());
    assertThrows(() => options1.addOptions(options2), IllegalArgumentException);
});

test('testAddNonConflictingOptions', () => {
    const options1 = new Options();
    const optionGroup1 = new OptionGroup();
    optionGroup1.addOption(Option.builder('a').get());
    optionGroup1.addOption(Option.builder('b').get());
    options1.addOptionGroup(optionGroup1);
    options1.addOption(Option.builder('x').get());
    options1.addOption(Option.builder('y').get());

    const options2 = new Options();
    const group2 = new OptionGroup();
    group2.addOption(Option.builder('c').type(CLASS_INTEGER).get());
    group2.addOption(Option.builder('d').type(CLASS_INTEGER).get());
    options2.addOptionGroup(group2);
    options1.addOption(Option.builder('e').get());
    options1.addOption(Option.builder('f').get());

    const underTest = new Options();
    underTest.addOptions(options1);
    underTest.addOptions(options2);

    const expected = [optionGroup1, group2];
    assert.ok(expected.length === underTest.getOptionGroups().length
        && underTest.getOptionGroups().every((g) => expected.includes(g)));
    const expectOpt = new Set(options1.getOptions());
    for (const option of options2.getOptions()) {
        expectOpt.add(option);
    }
    assert.equal(expectOpt.size, 8);
    assert.ok(expectOpt.size === underTest.getOptions().length
        && underTest.getOptions().every((o) => expectOpt.has(o)));
});

test('testAddOptions', () => {
    const options = new Options();

    const optionGroup1 = new OptionGroup();
    optionGroup1.addOption(Option.builder('a').get());
    optionGroup1.addOption(Option.builder('b').get());

    options.addOptionGroup(optionGroup1);

    options.addOption(Option.builder('X').get());
    options.addOption(Option.builder('y').get());

    const underTest = new Options();
    underTest.addOptions(options);

    assert.deepEqual(options.getOptionGroups(), underTest.getOptionGroups());
    assert.deepEqual(options.getOptions(), underTest.getOptions());
});

test('testAddOptions2X', () => {
    const options = new Options();

    const optionGroup1 = new OptionGroup();
    optionGroup1.addOption(Option.builder('a').get());
    optionGroup1.addOption(Option.builder('b').get());

    options.addOptionGroup(optionGroup1);

    options.addOption(Option.builder('X').get());
    options.addOption(Option.builder('y').get());

    assertThrows(() => options.addOptions(options), IllegalArgumentException);
});

test('testDeprecated', () => {
    const options = new Options();
    options.addOption(Option.builder().option('a').get());
    options.addOption(Option.builder().option('b').deprecated().get());
    options.addOption(Option.builder().option('c')
        .deprecated(deprecatedAttributesBuilder().setForRemoval(true).setSince('2.0').setDescription('Use X.')
            .get()).get());
    options.addOption(Option.builder().option('d').deprecated().longOpt('longD').hasArgs().get());
    // toString()
    assert.ok(options.getOption('a').toString().startsWith('[ Option a'));
    assert.ok(options.getOption('b').toString().startsWith('[ Option b'));
    assert.ok(options.getOption('c').toString().startsWith('[ Option c'));
    // toDeprecatedString()
    assert.ok(!options.getOption('a').toDeprecatedString().startsWith('Option a'));
    assert.equal(options.getOption('b').toDeprecatedString(), 'Option \'b\': Deprecated');
    assert.equal(options.getOption('c').toDeprecatedString(), 'Option \'c\': Deprecated for removal since 2.0: Use X.');
    assertToStrings(options.getOption('a'));
    assertToStrings(options.getOption('b'));
    assertToStrings(options.getOption('c'));
    assertToStrings(options.getOption('d'));
});

test('testDuplicateLong', () => {
    const options = new Options();
    options.addOption('a', '--a', false, 'toggle -a');
    options.addOption('a', '--a', false, 'toggle -a*');
    assert.equal(options.getOption('a').getDescription(), 'toggle -a*', 'last one in wins');
    assertToStrings(options.getOption('a'));
});

test('testDuplicateSimple', () => {
    const options = new Options();
    options.addOption('a', false, 'toggle -a');
    assertToStrings(options.getOption('a'));
    options.addOption('a', true, 'toggle -a*');
    assert.equal(options.getOption('a').getDescription(), 'toggle -a*', 'last one in wins');
    assertToStrings(options.getOption('a'));
});

test('testGetMatchingOpts', () => {
    const options = new Options();
    OptionBuilder.withLongOpt('version');
    options.addOption(OptionBuilder.create());
    OptionBuilder.withLongOpt('verbose');
    options.addOption(OptionBuilder.create());
    assert.ok(options.getMatchingOptions('foo').length === 0);
    assert.equal(options.getMatchingOptions('version').length, 1);
    assert.equal(options.getMatchingOptions('ver').length, 2);
    assertToStrings(options.getOption('version'));
    assertToStrings(options.getOption('verbose'));
});

test('testGetOptionsGroups', () => {
    const options = new Options();

    const optionGroup1 = new OptionGroup();
    optionGroup1.addOption(OptionBuilder.create('a'));
    optionGroup1.addOption(OptionBuilder.create('b'));

    const optionGroup2 = new OptionGroup();
    optionGroup2.addOption(OptionBuilder.create('x'));
    optionGroup2.addOption(OptionBuilder.create('y'));

    options.addOptionGroup(optionGroup1);
    options.addOptionGroup(optionGroup2);

    assert.notEqual(options.getOptionGroups(), null);
    assert.equal(options.getOptionGroups().length, 2);
});

test('testHelpOptions', () => {
    OptionBuilder.withLongOpt('long-only1');
    const longOnly1 = OptionBuilder.create();
    OptionBuilder.withLongOpt('long-only2');
    const longOnly2 = OptionBuilder.create();
    const shortOnly1 = OptionBuilder.create('1');
    const shortOnly2 = OptionBuilder.create('2');
    OptionBuilder.withLongOpt('bothA');
    const bothA = OptionBuilder.create('a');
    OptionBuilder.withLongOpt('bothB');
    const bothB = OptionBuilder.create('b');

    const options = new Options();
    options.addOption(longOnly1);
    options.addOption(longOnly2);
    options.addOption(shortOnly1);
    options.addOption(shortOnly2);
    options.addOption(bothA);
    options.addOption(bothB);

    const allOptions = [longOnly1, longOnly2, shortOnly1, shortOnly2, bothA, bothB];

    const helpOptions = options.helpOptions();

    assert.ok(allOptions.every((o) => helpOptions.includes(o)), 'Everything in all should be in help');
    assert.ok(helpOptions.every((o) => allOptions.includes(o)), 'Everything in help should be in all');
});

test('testLong', () => {
    const options = new Options();
    options.addOption('a', '--a', false, 'toggle -a');
    options.addOption('b', '--b', true, 'set -b');
    assert.ok(options.hasOption('a'));
    assert.ok(options.hasOption('b'));
});

test('testMissingOptionException', () => {
    const options = new Options();
    OptionBuilder.isRequired();
    options.addOption(OptionBuilder.create('f'));
    const e = assertThrows(() => new PosixParser().parse(options, []), MissingOptionException);
    assert.equal(e.message, 'Missing required option: f');
});

test('testMissingOptionsException', () => {
    const options = new Options();
    OptionBuilder.isRequired();
    options.addOption(OptionBuilder.create('f'));
    OptionBuilder.isRequired();
    options.addOption(OptionBuilder.create('x'));
    const e = assertThrows(() => new PosixParser().parse(options, []), MissingOptionException);
    assert.equal(e.message, 'Missing required options: f, x');
});

test('testRequiredOptionInGroupShouldNotBeInRequiredList', () => {
    const key = 'a';
    const option = new Option(key, 'along', false, 'Option A');
    option.setRequired(true);
    const options = new Options();
    options.addOption(option);
    assert.ok(options.getRequiredOptions().includes(key));
    const optionGroup = new OptionGroup();
    optionGroup.addOption(option);
    options.addOptionGroup(optionGroup);
    assert.ok(!options.getOption(key).isRequired());
    assert.ok(!options.getRequiredOptions().includes(key), "Option in group shouldn't be in required options list.");
});

test('testSimple', () => {
    const options = new Options();
    options.addOption('a', false, 'toggle -a');
    options.addOption('b', true, 'toggle -b');
    assert.ok(options.hasOption('a'));
    assert.ok(options.hasOption('b'));
});

test('testToString', () => {
    const options = new Options();
    options.addOption('f', 'foo', true, 'Foo');
    options.addOption('b', 'bar', false, 'Bar');
    const s = options.toString();
    assert.notEqual(s, null, 'null string returned');
    assert.ok(s.toLowerCase().includes('foo'), 'foo option missing');
    assert.ok(s.toLowerCase().includes('bar'), 'bar option missing');
});
