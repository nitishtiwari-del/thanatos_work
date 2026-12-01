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
 * The tests of Util, ported from UtilTest, and of the option counts a parse
 * reports, ported from OptionCountTest, of an argument that looks like an
 * option, ported from ArgumentIsOptionTest, and of the partial matching
 * switch of the DefaultParser, ported from DisablePartialMatchingTest.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { stripLeadingAndTrailingQuotes, stripLeadingHyphens, DefaultParser, Options, Option,
    PosixParser } from '../../../main/js/index.js';

test('UtilTest testStripLeadingAndTrailingQuotes', () => {
    assert.equal(stripLeadingAndTrailingQuotes(null), null);
    assert.equal(stripLeadingAndTrailingQuotes(''), '');
    assert.equal(stripLeadingAndTrailingQuotes('"foo"'), 'foo');
    assert.equal(stripLeadingAndTrailingQuotes('foo "bar"'), 'foo "bar"');
    assert.equal(stripLeadingAndTrailingQuotes('"foo" bar'), '"foo" bar');
    assert.equal(stripLeadingAndTrailingQuotes('"foo" and "bar"'), '"foo" and "bar"');
    assert.equal(stripLeadingAndTrailingQuotes('"'), '"');
});

test('UtilTest testStripLeadingHyphens', () => {
    assert.equal(stripLeadingHyphens('-f'), 'f');
    assert.equal(stripLeadingHyphens('--foo'), 'foo');
    assert.equal(stripLeadingHyphens('---foo'), '-foo');
    assert.equal(stripLeadingHyphens(null), null);
});

const VERBOSITY = new Option('v', 'verbosity: use multiple times for more');
const OPTIONS = new Options().addOption(VERBOSITY);

test('OptionCountTest testFiveSwitchesMixed', () => {
    const cmdLine = new DefaultParser().parse(OPTIONS, ['-v', '-vvv', '-v']);
    assert.equal(cmdLine.getOptionCount(VERBOSITY), 5);
});

test('OptionCountTest testNoSwitch', () => {
    const cmdLine = new DefaultParser().parse(OPTIONS, []);
    assert.equal(cmdLine.getOptionCount(VERBOSITY), 0);
});

test('OptionCountTest testOneSwitch', () => {
    const cmdLine = new DefaultParser().parse(OPTIONS, ['-v']);
    assert.equal(cmdLine.getOptionCount(VERBOSITY), 1);
    assert.equal(cmdLine.getOptionCountByName('v'), 1);
    assert.equal(cmdLine.getOptionCountChar('v'), 1);
});

test('OptionCountTest testThreeSwitches', () => {
    const cmdLine = new DefaultParser().parse(OPTIONS, ['-v', '-v', '-v']);
    assert.equal(cmdLine.getOptionCount(VERBOSITY), 3);
});

test('OptionCountTest testThreeSwitchesCompact', () => {
    const cmdLine = new DefaultParser().parse(OPTIONS, ['-vvv']);
    assert.equal(cmdLine.getOptionCount(VERBOSITY), 3);
});

/** The option set of ArgumentIsOptionTest's setUp(). */
function argumentIsOptionOptions() {
    return new Options().addOption('p', false, 'Option p').addOption('attr', true, 'Option accepts argument');
}

test('ArgumentIsOptionTest testOption', () => {
    const cl = new PosixParser().parse(argumentIsOptionOptions(), ['-p']);
    assert.ok(cl.hasOptionByName('p'), 'Confirm -p is set');
    assert.ok(!cl.hasOptionByName('attr'), 'Confirm -attr is not set');
    assert.equal(cl.getArgs().length, 0, 'Confirm all arguments recognized');
});

test('ArgumentIsOptionTest testOptionAndOptionWithArgument', () => {
    const cl = new PosixParser().parse(argumentIsOptionOptions(), ['-p', '-attr', 'p']);
    assert.ok(cl.hasOptionByName('p'), 'Confirm -p is set');
    assert.ok(cl.hasOptionByName('attr'), 'Confirm -attr is set');
    assert.equal(cl.getOptionValueByName('attr'), 'p', 'Confirm arg of -attr');
    assert.equal(cl.getArgs().length, 0, 'Confirm all arguments recognized');
});

test('ArgumentIsOptionTest testOptionWithArgument', () => {
    const cl = new PosixParser().parse(argumentIsOptionOptions(), ['-attr', 'p']);
    assert.ok(!cl.hasOptionByName('p'), 'Confirm -p is set');
    assert.ok(cl.hasOptionByName('attr'), 'Confirm -attr is set');
    assert.equal(cl.getOptionValueByName('attr'), 'p', 'Confirm arg of -attr');
    assert.equal(cl.getArgs().length, 0, 'Confirm all arguments recognized');
});

/** The option set of DisablePartialMatchingTest. */
function partialMatchingOptions() {
    const options = new Options();
    options.addOption(new Option('d', 'debug', false, 'Turn on debug.'));
    options.addOption(new Option('e', 'extract', false, 'Turn on extract.'));
    options.addOption(new Option('o', 'option', true, 'Turn on option with argument.'));
    return options;
}

test('DisablePartialMatchingTest testDisablePartialMatching', () => {
    const parser = new DefaultParser(false);
    const line = parser.parse(partialMatchingOptions(), ['-de', '--option=foobar']);
    assert.ok(line.hasOptionByName('debug'), 'There should be an option debug in any case...');
    assert.ok(line.hasOptionByName('extract'),
        'There should be an extract option because partial matching is off');
    assert.ok(line.hasOptionByName('option'), 'There should be an option option with a argument value');
});

test('DisablePartialMatchingTest testRegularPartialMatching', () => {
    const parser = new DefaultParser();
    const line = parser.parse(partialMatchingOptions(), ['-de', '--option=foobar']);
    assert.ok(line.hasOptionByName('debug'), 'There should be an option debug in any case...');
    assert.ok(!line.hasOptionByName('extract'),
        'There should not be an extract option because partial matching only selects debug');
    assert.ok(line.hasOptionByName('option'), 'There should be an option option with a argument value');
});
