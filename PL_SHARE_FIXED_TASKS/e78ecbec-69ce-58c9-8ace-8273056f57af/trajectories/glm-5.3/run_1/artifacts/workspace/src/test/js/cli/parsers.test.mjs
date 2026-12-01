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
 * The parser features AbstractParserTestCase tests, run with every parser that
 * supports them the way the original test classes disable them, and the
 * DefaultParser features DefaultParserTest tests on their own.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { DefaultParser, defaultParserBuilder, NonOptionAction, GnuParser, BasicParser, PosixParser,
    Options, Option, OptionBuilder, OptionGroup, deprecatedAttributesBuilder,
    Properties, UnrecognizedOptionException, MissingArgumentException, AmbiguousOptionException,
    MissingOptionException } from '../../../main/js/index.js';
import { NullPointerException } from '../../../main/js/java/errors.js';

/** The option set most of the tests parse with, the original's setUp(). */
function defaultOptions() {
    return new Options()
        .addOption('a', 'enable-a', false, 'turn [a] on or off')
        .addOption('b', 'bfile', true, 'set the value of [b]')
        .addOption('c', 'copt', false, 'turn [c] on or off');
}

/**
 * Runs the function and returns the exception it throws, asserting its class
 * the way the original's assertThrows does.
 * @param {Function} fn the function expected to throw
 * @param {Function} errorClass the class of the expected exception
 * @returns {Error} the exception the function threw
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
 * The parsers the shared features run with, and the tests the original test
 * classes disable for them, with the original's reasons.
 */
const PARSERS = [
    {
        name: 'DefaultParser',
        factory: () => new DefaultParser(),
        unsupported: {
            testLongOptionWithEqualsQuoteHandling: 'Test case handled in the parameterized tests as "DEFAULT behavior"',
            testShortOptionConcatenatedQuoteHandling: 'Test case handled in the parameterized tests as "DEFAULT behavior"'
        }
    },
    {
        name: 'GnuParser',
        factory: () => new GnuParser(),
        unsupported: {
            testAmbiguousLongWithoutEqualSingleDash: 'not supported by the GnuParser',
            testAmbiguousLongWithoutEqualSingleDash2: 'not supported by the GnuParser',
            testAmbiguousPartialLongOption1: 'not supported by the GnuParser',
            testAmbiguousPartialLongOption2: 'not supported by the GnuParser',
            testAmbiguousPartialLongOption3: 'not supported by the GnuParser',
            testAmbiguousPartialLongOption4: 'not supported by the GnuParser',
            testBursting: 'not supported by the GnuParser',
            testDoubleDash2: 'not supported by the GnuParser',
            testLongWithoutEqualSingleDash: 'not supported by the GnuParser',
            testLongWithUnexpectedArgument1: 'not supported by the GnuParser',
            testLongWithUnexpectedArgument2: 'not supported by the GnuParser',
            testMissingArgWithBursting: 'not supported by the GnuParser',
            testNegativeOption: 'not supported by the GnuParser (CLI-184)',
            testPartialLongOptionSingleDash: 'not supported by the GnuParser',
            testShortWithUnexpectedArgument: 'not supported by the GnuParser',
            testStopBursting: 'not supported by the GnuParser',
            testStopBursting2: 'not supported by the GnuParser',
            testUnambiguousPartialLongOption1: 'not supported by the GnuParser',
            testUnambiguousPartialLongOption2: 'not supported by the GnuParser',
            testUnambiguousPartialLongOption3: 'not supported by the GnuParser',
            testUnambiguousPartialLongOption4: 'not supported by the GnuParser',
            testUnrecognizedOptionWithBursting: 'not supported by the GnuParser'
        }
    },
    {
        name: 'PosixParser',
        factory: () => new PosixParser(),
        unsupported: {
            testAmbiguousLongWithoutEqualSingleDash: 'not supported by the PosixParser',
            testAmbiguousLongWithoutEqualSingleDash2: 'not supported by the PosixParser',
            testAmbiguousPartialLongOption4: 'not supported by the PosixParser',
            testDoubleDash2: 'not supported by the PosixParser',
            testLongWithEqualSingleDash: 'not supported by the PosixParser',
            testLongWithUnexpectedArgument1: 'not supported by the PosixParser',
            testLongWithoutEqualSingleDash: 'not supported by the PosixParser',
            testNegativeOption: 'not supported by the PosixParser',
            testShortWithEqual: 'not supported by the PosixParser',
            testUnambiguousPartialLongOption4: 'not supported by the PosixParser'
        }
    },
    {
        name: 'BasicParser',
        factory: () => new BasicParser(),
        unsupported: {
            testAmbiguousLongWithoutEqualSingleDash: 'not supported by the BasicParser',
            testAmbiguousLongWithoutEqualSingleDash2: 'not supported by the BasicParser',
            testAmbiguousPartialLongOption1: 'not supported by the BasicParser',
            testAmbiguousPartialLongOption2: 'not supported by the BasicParser',
            testAmbiguousPartialLongOption3: 'not supported by the BasicParser',
            testAmbiguousPartialLongOption4: 'not supported by the BasicParser',
            testBursting: 'not supported by the BasicParser',
            testDoubleDash2: 'not supported by the BasicParser',
            testLongOptionWithEqualsQuoteHandling: 'not supported by the BasicParser',
            testLongWithEqualDoubleDash: 'not supported by the BasicParser',
            testLongWithEqualSingleDash: 'not supported by the BasicParser',
            testLongWithoutEqualSingleDash: 'not supported by the BasicParser',
            testMissingArgWithBursting: 'not supported by the BasicParser',
            testNegativeOption: 'not supported by the BasicParser',
            testPartialLongOptionSingleDash: 'not supported by the BasicParser',
            testPropertiesOption1: 'not supported by the BasicParser',
            testPropertiesOption2: 'not supported by the BasicParser',
            testShortOptionConcatenatedQuoteHandling: 'not supported by the BasicParser',
            testShortWithEqual: 'not supported by the BasicParser',
            testShortWithoutEqual: 'not supported by the BasicParser',
            testStopBursting: 'not supported by the BasicParser',
            testStopBursting2: 'not supported by the BasicParser',
            testUnambiguousPartialLongOption1: 'not supported by the BasicParser',
            testUnambiguousPartialLongOption2: 'not supported by the BasicParser',
            testUnambiguousPartialLongOption3: 'not supported by the BasicParser',
            testUnambiguousPartialLongOption4: 'not supported by the BasicParser',
            testUnrecognizedOptionWithBursting: 'not supported by the BasicParser'
        }
    }
];

/**
 * The parser features the original tests as the methods of
 * AbstractParserTestCase, each taking the parser under test.
 */
const SHARED_TESTS = {
    testAmbiguousArgParsing(parser) {
        assertThrows(() => parser.parse(new Options(), ['-=-']), UnrecognizedOptionException);
    },

    testAmbiguousLongWithoutEqualSingleDash(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('foo').hasOptionalArg().create('f'));
        options.addOption(OptionBuilder.withLongOpt('bar').hasOptionalArg().create('b'));
        const cl = parser.parse(options, ['-b', '-foobar']);
        assert.ok(cl.hasOptionByName('b'), 'Confirm -b is set');
        assert.ok(cl.hasOptionByName('f'), 'Confirm -f is set');
        assert.equal(cl.getOptionValueByName('foo'), 'bar');
    },

    testAmbiguousLongWithoutEqualSingleDash2(parser) {
        const options = new Options();
        options.addOption(Option.builder().longOpt('foo').option('f').optionalArg(true).get());
        options.addOption(Option.builder().longOpt('bar').option('b').optionalArg(false).get());
        const cl = parser.parse(options, ['-b', '-foobar']);
        assert.ok(cl.hasOptionByName('b'), 'Confirm -b is set');
        assert.ok(cl.hasOptionByName('f'), 'Confirm -f is set');
        assert.equal(cl.getOptionValueByName('foo'), 'bar');
    },

    testAmbiguousPartialLongOption1(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('version').create());
        options.addOption(OptionBuilder.withLongOpt('verbose').create());
        const e = assertThrows(() => parser.parse(options, ['--ver']), AmbiguousOptionException);
        assert.equal(e.getOption(), '--ver', 'Partial option');
        assert.notEqual(e.getMatchingOptions(), null, 'Matching options null');
        assert.equal(e.getMatchingOptions().length, 2, 'Matching options size');
    },

    testAmbiguousPartialLongOption2(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('version').create());
        options.addOption(OptionBuilder.withLongOpt('verbose').create());
        const e = assertThrows(() => parser.parse(options, ['-ver']), AmbiguousOptionException);
        assert.equal(e.getOption(), '-ver', 'Partial option');
        assert.notEqual(e.getMatchingOptions(), null, 'Matching options null');
        assert.equal(e.getMatchingOptions().length, 2, 'Matching options size');
    },

    testAmbiguousPartialLongOption3(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('version').create());
        options.addOption(OptionBuilder.withLongOpt('verbose').hasOptionalArg().create());
        const e = assertThrows(() => parser.parse(options, ['--ver=1']), AmbiguousOptionException);
        assert.equal(e.getOption(), '--ver', 'Partial option');
        assert.notEqual(e.getMatchingOptions(), null, 'Matching options null');
        assert.equal(e.getMatchingOptions().length, 2, 'Matching options size');
    },

    testAmbiguousPartialLongOption4(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('version').create());
        options.addOption(OptionBuilder.withLongOpt('verbose').hasOptionalArg().create());
        const e = assertThrows(() => parser.parse(options, ['-ver=1']), AmbiguousOptionException);
        assert.equal(e.getOption(), '-ver', 'Partial option');
        assert.notEqual(e.getMatchingOptions(), null, 'Matching options null');
        assert.equal(e.getMatchingOptions().length, 2, 'Matching options size');
    },

    testArgumentStartingWithHyphen(parser) {
        const cl = parser.parse(defaultOptions(), ['-b', '-foo']);
        assert.equal(cl.getOptionValueByName('b'), '-foo');
    },

    testBursting(parser) {
        const cl = parser.parse(defaultOptions(), ['-acbtoast', 'foo', 'bar']);
        assert.ok(cl.hasOptionByName('a'), 'Confirm -a is set');
        assert.ok(cl.hasOptionByName('b'), 'Confirm -b is set');
        assert.ok(cl.hasOptionByName('c'), 'Confirm -c is set');
        assert.equal(cl.getOptionValueByName('b'), 'toast', 'Confirm arg of -b');
        assert.equal(cl.getArgList().length, 2, 'Confirm size of extra args');
    },

    testDoubleDash1(parser) {
        const cl = parser.parse(defaultOptions(), ['--copt', '--', '-b', 'toast']);
        assert.ok(cl.hasOptionByName('c'), 'Confirm -c is set');
        assert.ok(!cl.hasOptionByName('b'), 'Confirm -b is not set');
        assert.equal(cl.getArgList().length, 2, 'Confirm 2 extra args: ' + cl.getArgList().length);
    },

    testDoubleDash2(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.hasArg().create('n'));
        options.addOption(OptionBuilder.create('m'));
        const e = assertThrows(() => parser.parse(options, ['-n', '--', '-m']), MissingArgumentException);
        assert.notEqual(e.getOption(), null, 'option null');
        assert.equal(e.getOption().getOpt(), 'n');
    },

    testLongOptionQuoteHandling(parser) {
        const cl = parser.parse(defaultOptions(), ['--bfile', '"quoted string"']);
        assert.equal(cl.getOptionValueByName('b'), 'quoted string', 'Confirm --bfile "arg" strips quotes');
    },

    testLongOptionWithEqualsQuoteHandling(parser) {
        const cl = parser.parse(defaultOptions(), ['--bfile="quoted string"']);
        assert.equal(cl.getOptionValueByName('b'), 'quoted string', 'Confirm --bfile="arg" strips quotes');
    },

    testLongWithEqualDoubleDash(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('foo').hasArg().create('f'));
        const cl = parser.parse(options, ['--foo=bar']);
        assert.equal(cl.getOptionValueByName('foo'), 'bar');
    },

    testLongWithEqualSingleDash(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('foo').hasArg().create('f'));
        const cl = parser.parse(options, ['-foo=bar']);
        assert.equal(cl.getOptionValueByName('foo'), 'bar');
    },

    testLongWithoutEqualDoubleDash(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('foo').hasArg().create('f'));
        const cl = parser.parseWithStop(options, ['--foobar'], true);
        assert.ok(!cl.hasOptionByName('foo'), "foo isn't expected to be recognized with a double dash");
    },

    testLongWithoutEqualSingleDash(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('foo').hasArg().create('f'));
        const cl = parser.parse(options, ['-foobar']);
        assert.equal(cl.getOptionValueByName('foo'), 'bar');
    },

    testLongWithUnexpectedArgument1(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('foo').create('f'));
        const e = assertThrows(() => parser.parse(options, ['--foo=bar']), UnrecognizedOptionException);
        assert.equal(e.getOption(), '--foo=bar');
    },

    testLongWithUnexpectedArgument2(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('foo').create('f'));
        const e = assertThrows(() => parser.parse(options, ['-foobar']), UnrecognizedOptionException);
        assert.equal(e.getOption(), '-foobar');
    },

    testMissingArg(parser) {
        const e = assertThrows(() => parser.parse(defaultOptions(), ['-b']), MissingArgumentException);
        assert.equal(e.getOption().getOpt(), 'b', 'option missing an argument');
    },

    testMissingArgWithBursting(parser) {
        const e = assertThrows(() => parser.parse(defaultOptions(), ['-acb']), MissingArgumentException);
        assert.equal(e.getOption().getOpt(), 'b', 'option missing an argument');
    },

    testMissingRequiredGroup(parser) {
        const optionGroup = new OptionGroup();
        optionGroup.addOption(OptionBuilder.create('a'));
        optionGroup.addOption(OptionBuilder.create('b'));
        optionGroup.setRequired(true);
        const options = new Options();
        options.addOptionGroup(optionGroup);
        options.addOption(OptionBuilder.isRequired().create('c'));
        const e = assertThrows(() => parser.parse(options, ['-c']), MissingOptionException);
        assert.equal(e.getMissingOptions().length, 1);
        assert.ok(e.getMissingOptions()[0] instanceof OptionGroup);
    },

    testMissingRequiredOption(parser) {
        const options = new Options();
        options.addOption('a', 'enable-a', false, null);
        options.addOption(OptionBuilder.withLongOpt('bfile').hasArg().isRequired().create('b'));
        const e = assertThrows(() => parser.parse(options, ['-a']), MissingOptionException);
        assert.equal(e.message, 'Missing required option: b', 'Incorrect exception message');
        assert.ok(e.getMissingOptions().includes('b'));
    },

    testMissingRequiredOptions(parser) {
        const options = new Options();
        options.addOption('a', 'enable-a', false, null);
        options.addOption(OptionBuilder.withLongOpt('bfile').hasArg().isRequired().create('b'));
        options.addOption(OptionBuilder.withLongOpt('cfile').hasArg().isRequired().create('c'));
        const e = assertThrows(() => parser.parse(options, ['-a']), MissingOptionException);
        assert.equal(e.message, 'Missing required options: b, c', 'Incorrect exception message');
        assert.ok(e.getMissingOptions().includes('b'));
        assert.ok(e.getMissingOptions().includes('c'));
    },

    testMultiple(parser) {
        let cl = parser.parseWithStop(defaultOptions(), ['-c', 'foobar', '-b', 'toast'], true);
        assert.ok(cl.hasOptionByName('c'), 'Confirm -c is set');
        assert.equal(cl.getArgList().length, 3, 'Confirm  3 extra args: ' + cl.getArgList().length);
        cl = parser.parse(defaultOptions(), cl.getArgs());
        assert.ok(!cl.hasOptionByName('c'), 'Confirm -c is not set');
        assert.ok(cl.hasOptionByName('b'), 'Confirm -b is set');
        assert.equal(cl.getOptionValueByName('b'), 'toast', 'Confirm arg of -b');
        assert.equal(cl.getArgList().length, 1, 'Confirm  1 extra arg: ' + cl.getArgList().length);
        assert.equal(cl.getArgList()[0], 'foobar', 'Confirm  value of extra arg: ' + cl.getArgList()[0]);
    },

    testMultipleWithLong(parser) {
        let cl = parser.parseWithStop(defaultOptions(), ['--copt', 'foobar', '--bfile', 'toast'], true);
        assert.ok(cl.hasOptionByName('c'), 'Confirm -c is set');
        assert.equal(cl.getArgList().length, 3, 'Confirm  3 extra args: ' + cl.getArgList().length);
        cl = parser.parse(defaultOptions(), cl.getArgs());
        assert.ok(!cl.hasOptionByName('c'), 'Confirm -c is not set');
        assert.ok(cl.hasOptionByName('b'), 'Confirm -b is set');
        assert.equal(cl.getOptionValueByName('b'), 'toast', 'Confirm arg of -b');
        assert.equal(cl.getArgList().length, 1, 'Confirm  1 extra arg: ' + cl.getArgList().length);
        assert.equal(cl.getArgList()[0], 'foobar', 'Confirm  value of extra arg: ' + cl.getArgList()[0]);
    },

    testMultipleWithNull(parser) {
        const args = [null, '-c', null, 'foobar', null, '-b', null, 'toast', null];
        let cl = parser.parseWithStop(defaultOptions(), args, true);
        assert.ok(cl.hasOptionByName('c'), 'Confirm -c is set');
        assert.equal(cl.getArgList().length, 3, 'Confirm  3 extra args: ' + cl.getArgList().length);
        cl = parser.parse(defaultOptions(), cl.getArgs());
        assert.ok(!cl.hasOptionByName('c'), 'Confirm -c is not set');
        assert.ok(cl.hasOptionByName('b'), 'Confirm -b is set');
        assert.equal(cl.getOptionValueByName('b'), 'toast', 'Confirm arg of -b');
        assert.equal(cl.getArgList().length, 1, 'Confirm  1 extra arg: ' + cl.getArgList().length);
        assert.equal(cl.getArgList()[0], 'foobar', 'Confirm  value of extra arg: ' + cl.getArgList()[0]);
    },

    testNegativeArgument(parser) {
        const cl = parser.parse(defaultOptions(), ['-b', '-1']);
        assert.equal(cl.getOptionValueByName('b'), '-1');
    },

    testNegativeOption(parser) {
        const options = defaultOptions();
        options.addOption('1', false, null);
        const cl = parser.parse(options, ['-b', '-1']);
        assert.equal(cl.getOptionValueByName('b'), '-1');
    },

    testOptionalArgsOptionBuilder(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.hasOptionalArgs(2).create('i'));
        const properties = new Properties();

        let cmd = parser.parseWithProperties(options, ['-i'], properties);
        assert.ok(cmd.hasOptionByName('i'));
        assert.equal(cmd.getOptionValuesByName('i'), null);

        cmd = parser.parseWithProperties(options, ['-i', 'paper'], properties);
        assert.ok(cmd.hasOptionByName('i'));
        assert.deepEqual(cmd.getOptionValuesByName('i'), ['paper']);

        cmd = parser.parseWithProperties(options, ['-i', 'paper', 'scissors'], properties);
        assert.ok(cmd.hasOptionByName('i'));
        assert.deepEqual(cmd.getOptionValuesByName('i'), ['paper', 'scissors']);

        cmd = parser.parseWithProperties(options, ['-i', 'paper', 'scissors', 'rock'], properties);
        assert.ok(cmd.hasOptionByName('i'));
        assert.deepEqual(cmd.getOptionValuesByName('i'), ['paper', 'scissors']);
        assert.deepEqual(cmd.getArgs(), ['rock']);
    },

    testOptionalArgsOptionDotBuilder(parser) {
        const options = new Options();
        options.addOption(Option.builder('i').numberOfArgs(2).optionalArg(true).get());
        const properties = new Properties();

        let cmd = parser.parseWithProperties(options, ['-i'], properties);
        assert.ok(cmd.hasOptionByName('i'));
        assert.equal(cmd.getOptionValuesByName('i'), null);

        cmd = parser.parseWithProperties(options, ['-i', 'paper'], properties);
        assert.ok(cmd.hasOptionByName('i'));
        assert.deepEqual(cmd.getOptionValuesByName('i'), ['paper']);

        cmd = parser.parseWithProperties(options, ['-i', 'paper', 'scissors'], properties);
        assert.ok(cmd.hasOptionByName('i'));
        assert.deepEqual(cmd.getOptionValuesByName('i'), ['paper', 'scissors']);

        cmd = parser.parseWithProperties(options, ['-i', 'paper', 'scissors', 'rock'], properties);
        assert.ok(cmd.hasOptionByName('i'));
        assert.deepEqual(cmd.getOptionValuesByName('i'), ['paper', 'scissors']);
        assert.deepEqual(cmd.getArgs(), ['rock']);

        options.addOption(Option.builder('j').numberOfArgs(3).optionalArg(true).get());
        parser.parseWithProperties(options, ['-j'], properties);
    },

    testOptionAndRequiredOption(parser) {
        const options = new Options();
        options.addOption('a', 'enable-a', false, null);
        options.addOption(OptionBuilder.withLongOpt('bfile').hasArg().isRequired().create('b'));

        const cl = parser.parse(options, ['-a', '-b', 'file']);

        assert.ok(cl.hasOptionByName('a'), 'Confirm -a is set');
        assert.ok(cl.hasOptionByName('b'), 'Confirm -b is set');
        assert.equal(cl.getOptionValueByName('b'), 'file', 'Confirm arg of -b');
        assert.equal(cl.getArgList().length, 0, 'Confirm NO of extra args');
    },

    testOptionGroup(parser) {
        const optionGroup = new OptionGroup();
        assert.ok(!optionGroup.isSelected());
        optionGroup.addOption(OptionBuilder.create('a'));
        optionGroup.addOption(OptionBuilder.create('b'));

        const options = new Options();
        options.addOptionGroup(optionGroup);

        parser.parse(options, ['-b']);

        assert.ok(optionGroup.isSelected());
        assert.equal(optionGroup.getSelected(), 'b', 'selected option');
    },

    testOptionGroupLong(parser) {
        const optionGroup = new OptionGroup();
        optionGroup.addOption(OptionBuilder.withLongOpt('foo').create());
        optionGroup.addOption(OptionBuilder.withLongOpt('bar').create());

        const options = new Options();
        options.addOptionGroup(optionGroup);

        const cl = parser.parse(options, ['--bar']);

        assert.ok(cl.hasOptionByName('bar'));
        assert.ok(optionGroup.isSelected());
        assert.equal(optionGroup.getSelected(), 'bar', 'selected option');
    },

    testPartialLongOptionSingleDash(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('version').create());
        options.addOption(OptionBuilder.hasArg().create('v'));

        const cl = parser.parse(options, ['-ver']);

        assert.ok(cl.hasOptionByName('version'), 'Confirm --version is set');
        assert.ok(!cl.hasOptionByName('v'), 'Confirm -v is not set');
    },

    testPropertiesOption1(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withValueSeparator().hasArgs(2).create('J'));

        const cl = parser.parse(options, ['-Jsource=1.5', '-J', 'target', '1.5', 'foo']);

        const values = cl.getOptionValuesByName('J');
        assert.notEqual(values, null, 'null values');
        assert.equal(values.length, 4, 'number of values');
        assert.equal(values[0], 'source', 'value 1');
        assert.equal(values[1], '1.5', 'value 2');
        assert.equal(values[2], 'target', 'value 3');
        assert.equal(values[3], '1.5', 'value 4');

        const argsleft = cl.getArgList();
        assert.equal(argsleft.length, 1, 'Should be 1 arg left');
        assert.equal(argsleft[0], 'foo', 'Expecting foo');
    },

    testPropertiesOption2(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withValueSeparator().hasOptionalArgs(2).create('D'));

        const cl = parser.parse(options, ['-Dparam1', '-Dparam2=value2', '-D']);

        const props = cl.getOptionProperties('D');
        assert.notEqual(props, null, 'null properties');
        assert.equal(props.size(), 2, 'number of properties in ' + props);
        assert.equal(props.getProperty('param1'), 'true', 'property 1');
        assert.equal(props.getProperty('param2'), 'value2', 'property 2');

        assert.equal(cl.getArgList().length, 0, 'Should be no arg left');
    },

    testPropertyOptionFlags(parser) {
        const options = new Options();
        options.addOption('a', false, 'toggle -a');
        options.addOption('c', 'c', false, 'toggle -c');
        options.addOption(OptionBuilder.hasOptionalArg().create('e'));

        let properties = new Properties();
        properties.setProperty('a', 'true');
        properties.setProperty('c', 'yes');
        properties.setProperty('e', '1');

        let cmd = parser.parseWithProperties(options, null, properties);
        assert.ok(cmd.hasOptionByName('a'));
        assert.ok(cmd.hasOptionByName('c'));
        assert.ok(cmd.hasOptionByName('e'));

        properties = new Properties();
        properties.setProperty('a', 'false');
        properties.setProperty('c', 'no');
        properties.setProperty('e', '0');

        cmd = parser.parseWithProperties(options, null, properties);
        assert.ok(!cmd.hasOptionByName('a'));
        assert.ok(!cmd.hasOptionByName('c'));
        assert.ok(cmd.hasOptionByName('e')); // this option accepts an argument

        properties = new Properties();
        properties.setProperty('a', 'TRUE');
        properties.setProperty('c', 'nO');
        properties.setProperty('e', 'TrUe');

        cmd = parser.parseWithProperties(options, null, properties);
        assert.ok(cmd.hasOptionByName('a'));
        assert.ok(!cmd.hasOptionByName('c'));
        assert.ok(cmd.hasOptionByName('e'));

        properties = new Properties();
        properties.setProperty('a', 'just a string');
        properties.setProperty('e', '');

        cmd = parser.parseWithProperties(options, null, properties);
        assert.ok(!cmd.hasOptionByName('a'));
        assert.ok(!cmd.hasOptionByName('c'));
        assert.ok(cmd.hasOptionByName('e'));

        properties = new Properties();
        properties.setProperty('a', '0');
        properties.setProperty('c', '1');

        cmd = parser.parseWithProperties(options, null, properties);
        assert.ok(!cmd.hasOptionByName('a'));
        assert.ok(cmd.hasOptionByName('c'));
    },

    testPropertyOptionGroup(parser) {
        const options = new Options();

        const optionGroup1 = new OptionGroup();
        optionGroup1.addOption(new Option('a', null));
        optionGroup1.addOption(new Option('b', null));
        options.addOptionGroup(optionGroup1);

        const optionGroup2 = new OptionGroup();
        optionGroup2.addOption(new Option('x', null));
        optionGroup2.addOption(new Option('y', null));
        options.addOptionGroup(optionGroup2);

        const args = ['-a'];

        const properties = new Properties();
        properties.put('b', 'true');
        properties.put('x', 'true');

        const cmd = parser.parseWithProperties(options, args, properties);

        assert.ok(cmd.hasOptionByName('a'));
        assert.ok(!cmd.hasOptionByName('b'));
        assert.ok(cmd.hasOptionByName('x'));
        assert.ok(!cmd.hasOptionByName('y'));
    },

    testPropertyOptionMultipleValues(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.hasArgs().withValueSeparator(',').create('k'));

        const properties = new Properties();
        properties.setProperty('k', 'one,two');

        const cmd = parser.parseWithProperties(options, null, properties);
        assert.ok(cmd.hasOptionByName('k'));
        assert.deepEqual(cmd.getOptionValuesChar('k'), ['one', 'two']);
    },

    testPropertyOptionRequired(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.isRequired().create('f'));

        const properties = new Properties();
        properties.setProperty('f', 'true');

        const cmd = parser.parseWithProperties(options, null, properties);
        assert.ok(cmd.hasOptionByName('f'));
    },

    testPropertyOptionSingularValue(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.hasOptionalArgs(2).withLongOpt('hide').create());

        const properties = new Properties();
        properties.setProperty('hide', 'seek');

        const cmd = parser.parseWithProperties(options, null, properties);
        assert.ok(cmd.hasOptionByName('hide'));
        assert.equal(cmd.getOptionValueByName('hide'), 'seek');
        assert.ok(!cmd.hasOptionByName('fake'));
    },

    testPropertyOptionUnexpected(parser) {
        const options = new Options();
        const properties = new Properties();
        properties.setProperty('f', 'true');
        assertThrows(() => parser.parseWithProperties(options, null, properties), UnrecognizedOptionException);
    },

    testPropertyOverrideValues(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.hasOptionalArgs(2).create('i'));
        options.addOption(OptionBuilder.hasOptionalArgs().create('j'));

        const args = ['-j', 'found', '-i', 'ink'];

        const properties = new Properties();
        properties.setProperty('j', 'seek');

        const cmd = parser.parseWithProperties(options, args, properties);
        assert.ok(cmd.hasOptionByName('j'));
        assert.equal(cmd.getOptionValueByName('j'), 'found');
        assert.ok(cmd.hasOptionByName('i'));
        assert.equal(cmd.getOptionValueByName('i'), 'ink');
        assert.ok(!cmd.hasOptionByName('fake'));
    },

    testReuseOptionsTwice(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.isRequired().create('v'));
        // first parsing
        parser.parse(options, ['-v']);
        // second parsing, with the same Options instance and an invalid command line
        assertThrows(() => parser.parse(options, []), MissingOptionException);
    },

    testShortOptionConcatenatedQuoteHandling(parser) {
        const cl = parser.parse(defaultOptions(), ['-b"quoted string"']);
        assert.equal(cl.getOptionValueByName('b'), 'quoted string', 'Confirm -b"arg" strips quotes');
    },

    testShortOptionQuoteHandling(parser) {
        const cl = parser.parse(defaultOptions(), ['-b', '"quoted string"']);
        assert.equal(cl.getOptionValueByName('b'), 'quoted string', 'Confirm -b "arg" strips quotes');
    },

    testShortWithEqual(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('foo').hasArg().create('f'));
        const cl = parser.parse(options, ['-f=bar']);
        assert.equal(cl.getOptionValueByName('foo'), 'bar');
    },

    testShortWithoutEqual(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('foo').hasArg().create('f'));
        const cl = parser.parse(options, ['-fbar']);
        assert.equal(cl.getOptionValueByName('foo'), 'bar');
    },

    testShortWithUnexpectedArgument(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('foo').create('f'));
        const e = assertThrows(() => parser.parse(options, ['-f=bar']), UnrecognizedOptionException);
        assert.equal(e.getOption(), '-f=bar');
    },

    testSimpleLong(parser) {
        const cl = parser.parse(defaultOptions(), ['--enable-a', '--bfile', 'toast', 'foo', 'bar']);
        assert.ok(cl.hasOptionByName('a'), 'Confirm -a is set');
        assert.ok(cl.hasOptionByName('b'), 'Confirm -b is set');
        assert.equal(cl.getOptionValueByName('b'), 'toast', 'Confirm arg of -b');
        assert.equal(cl.getOptionValueByName('bfile'), 'toast', 'Confirm arg of --bfile');
        assert.equal(cl.getArgList().length, 2, 'Confirm size of extra args');
    },

    testSimpleShort(parser) {
        const cl = parser.parse(defaultOptions(), ['-a', '-b', 'toast', 'foo', 'bar']);
        assert.ok(cl.hasOptionByName('a'), 'Confirm -a is set');
        assert.ok(cl.hasOptionByName('b'), 'Confirm -b is set');
        assert.equal(cl.getOptionValueByName('b'), 'toast', 'Confirm arg of -b');
        assert.equal(cl.getArgList().length, 2, 'Confirm size of extra args');
    },

    testSingleDash(parser) {
        const cl = parser.parse(defaultOptions(), ['--copt', '-b', '-', '-a', '-']);
        assert.ok(cl.hasOptionByName('a'), 'Confirm -a is set');
        assert.ok(cl.hasOptionByName('b'), 'Confirm -b is set');
        assert.equal(cl.getOptionValueByName('b'), '-', 'Confirm arg of -b');
        assert.equal(cl.getArgList().length, 1, 'Confirm 1 extra arg: ' + cl.getArgList().length);
        assert.equal(cl.getArgList()[0], '-', 'Confirm value of extra arg: ' + cl.getArgList()[0]);
    },

    testStopAtExpectedArg(parser) {
        const cl = parser.parseWithStop(defaultOptions(), ['-b', 'foo'], true);
        assert.ok(cl.hasOptionChar('b'), 'Confirm -b is set');
        assert.equal(cl.getOptionValueChar('b'), 'foo', 'Confirm -b is set');
        assert.equal(cl.getArgList().length, 0, 'Confirm no extra args: ' + cl.getArgList().length);
    },

    testStopAtNonOptionLong(parser) {
        const args = ['--zop==1', '-abtoast', '--b=bar'];
        const cl = parser.parseWithStop(defaultOptions(), args, true);
        assert.ok(!cl.hasOptionByName('a'), 'Confirm -a is not set');
        assert.ok(!cl.hasOptionByName('b'), 'Confirm -b is not set');
        assert.equal(cl.getArgList().length, 3, 'Confirm  3 extra args: ' + cl.getArgList().length);
    },

    testStopAtNonOptionShort(parser) {
        const cl = parser.parseWithStop(defaultOptions(), ['-z', '-a', '-btoast'], true);
        assert.ok(!cl.hasOptionByName('a'), 'Confirm -a is not set');
        assert.equal(cl.getArgList().length, 3, 'Confirm  3 extra args: ' + cl.getArgList().length);
    },

    testStopAtUnexpectedArg(parser) {
        const cl = parser.parseWithStop(defaultOptions(), ['-c', 'foober', '-b', 'toast'], true);
        assert.ok(cl.hasOptionByName('c'), 'Confirm -c is set');
        assert.equal(cl.getArgList().length, 3, 'Confirm  3 extra args: ' + cl.getArgList().length);
    },

    testStopBursting(parser) {
        const cl = parser.parseWithStop(defaultOptions(), ['-azc'], true);
        assert.ok(cl.hasOptionByName('a'), 'Confirm -a is set');
        assert.ok(!cl.hasOptionByName('c'), 'Confirm -c is not set');
        assert.equal(cl.getArgList().length, 1, 'Confirm  1 extra arg: ' + cl.getArgList().length);
        assert.ok(cl.getArgList().includes('zc'));
    },

    testStopBursting2(parser) {
        let cl = parser.parseWithStop(defaultOptions(), ['-c', 'foobar', '-btoast'], true);
        assert.ok(cl.hasOptionByName('c'), 'Confirm -c is set');
        assert.equal(cl.getArgList().length, 2, 'Confirm  2 extra args: ' + cl.getArgList().length);
        cl = parser.parse(defaultOptions(), cl.getArgs());
        assert.ok(!cl.hasOptionByName('c'), 'Confirm -c is not set');
        assert.ok(cl.hasOptionByName('b'), 'Confirm -b is set');
        assert.equal(cl.getOptionValueByName('b'), 'toast', 'Confirm arg of -b');
        assert.equal(cl.getArgList().length, 1, 'Confirm  1 extra arg: ' + cl.getArgList().length);
        assert.equal(cl.getArgList()[0], 'foobar', 'Confirm  value of extra arg: ' + cl.getArgList()[0]);
    },

    testUnambiguousPartialLongOption1(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('version').create());
        options.addOption(OptionBuilder.withLongOpt('help').create());
        const cl = parser.parse(options, ['--ver']);
        assert.ok(cl.hasOptionByName('version'), 'Confirm --version is set');
    },

    testUnambiguousPartialLongOption2(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('version').create());
        options.addOption(OptionBuilder.withLongOpt('help').create());
        const cl = parser.parse(options, ['-ver']);
        assert.ok(cl.hasOptionByName('version'), 'Confirm --version is set');
    },

    testUnambiguousPartialLongOption3(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('verbose').hasOptionalArg().create());
        options.addOption(OptionBuilder.withLongOpt('help').create());
        const cl = parser.parse(options, ['--ver=1']);
        assert.ok(cl.hasOptionByName('verbose'), 'Confirm --verbose is set');
        assert.equal(cl.getOptionValueByName('verbose'), '1');
    },

    testUnambiguousPartialLongOption4(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.withLongOpt('verbose').hasOptionalArg().create());
        options.addOption(OptionBuilder.withLongOpt('help').create());
        const cl = parser.parse(options, ['-ver=1']);
        assert.ok(cl.hasOptionByName('verbose'), 'Confirm --verbose is set');
        assert.equal(cl.getOptionValueByName('verbose'), '1');
    },

    testUnlimitedArgs(parser) {
        const options = new Options();
        options.addOption(OptionBuilder.hasArgs().create('e'));
        options.addOption(OptionBuilder.hasArgs().create('f'));
        const cl = parser.parse(options, ['-e', 'one', 'two', '-f', 'alpha']);
        assert.ok(cl.hasOptionByName('e'), 'Confirm -e is set');
        assert.equal(cl.getOptionValuesByName('e').length, 2, 'number of arg for -e');
        assert.ok(cl.hasOptionByName('f'), 'Confirm -f is set');
        assert.equal(cl.getOptionValuesByName('f').length, 1, 'number of arg for -f');
    },

    testUnrecognizedOption(parser) {
        const e = assertThrows(() => parser.parse(defaultOptions(), ['-a', '-d', '-b', 'toast', 'foo', 'bar']), UnrecognizedOptionException);
        assert.equal(e.getOption(), '-d');
    },

    testUnrecognizedOptionWithBursting(parser) {
        const e = assertThrows(() => parser.parse(defaultOptions(), ['-adbtoast', 'foo', 'bar']), UnrecognizedOptionException);
        assert.equal(e.getOption(), '-adbtoast');
    },

    testWithRequiredOption(parser) {
        const options = new Options();
        options.addOption('a', 'enable-a', false, null);
        options.addOption(OptionBuilder.withLongOpt('bfile').hasArg().isRequired().create('b'));
        const cl = parser.parse(options, ['-b', 'file']);
        assert.ok(!cl.hasOptionByName('a'), 'Confirm -a is NOT set');
        assert.ok(cl.hasOptionByName('b'), 'Confirm -b is set');
        assert.equal(cl.getOptionValueByName('b'), 'file', 'Confirm arg of -b');
        assert.equal(cl.getArgList().length, 0, 'Confirm NO of extra args');
    }
};

for (const parser of PARSERS) {
    for (const [name, run] of Object.entries(SHARED_TESTS)) {
        test(`${parser.name} ${name}`, { skip: parser.unsupported[name] ?? false },
            () => run(parser.factory()));
    }
}

test('DefaultParser testBuilder', () => {
    const builder = defaultParserBuilder()
        .setStripLeadingAndTrailingQuotes(false)
        .setAllowPartialMatching(false)
        .setDeprecatedHandler(null);
    let parser = builder.build();
    assert.ok(parser instanceof DefaultParser);
    parser = builder.get();
    assert.ok(parser instanceof DefaultParser);
});

test('DefaultParser testDeprecated', () => {
    const handler = [];
    const parser = defaultParserBuilder().setDeprecatedHandler((o) => handler.push(o)).build();
    const opt1 = Option.builder().option('d1').deprecated().get();
    const opt2 = Option.builder().option('d2').deprecated(deprecatedAttributesBuilder()
        .setForRemoval(true)
        .setSince('1.0')
        .setDescription('Do this instead.').get()).get();
    const opt3 = Option.builder().option('a').get();
    const cl = parser.parse(new Options()
        .addOption(opt1)
        .addOption(opt2)
        .addOption(opt3),
    ['-d1', '-d2', '-a']);
    // Trigger handler:
    assert.ok(cl.hasOptionByName(opt1.getOpt()));
    assert.ok(cl.hasOptionByName(opt2.getOpt()));
    assert.ok(cl.hasOptionByName(opt3.getOpt()));
    // Assert handler was triggered; the command line holds clones of the
    // options, so the handler's options compare by value, the way the original's
    // Set<Option> does.
    assert.ok(handler.some((o) => o.equals(opt1)));
    assert.ok(handler.some((o) => o.equals(opt2)));
    assert.ok(!handler.some((o) => o.equals(opt3)));
});

test('DefaultParser testLegacyStopAtNonOption', () => {
    const a = Option.builder().option('a').longOpt('first-letter').get();
    const b = Option.builder().option('b').longOpt('second-letter').get();
    const c = Option.builder().option('c').longOpt('third-letter').get();

    const options = new Options();
    options.addOption(a);
    options.addOption(b);
    options.addOption(c);

    const args = ['-a', '-b', '-c', '-d', 'arg1', 'arg2']; // -d is rogue option

    const parser = new DefaultParser();

    const commandLine = parser.parseWithPropertiesAndStop(options, args, null, true);
    assert.equal(commandLine.getOptions().length, 3);
    assert.equal(commandLine.getArgs().length, 3);
    assert.ok(commandLine.getArgList().includes('-d'));
    assert.ok(commandLine.getArgList().includes('arg1'));
    assert.ok(commandLine.getArgList().includes('arg2'));

    const e = assertThrows(() => parser.parseWithPropertiesAndStop(options, args, null, false), UnrecognizedOptionException);
    assert.ok(e.message.includes('-d'));
});

/**
 * The quote handling cases the original's parameterized test runs: the parser
 * configuration, the arguments, the expected value and the assertion message.
 */
const QUOTE_HANDLING_CASES = [
    ['Long option quote handling DEFAULT behavior', () => defaultParserBuilder().get(),
        ['--bfile', '"quoted string"'], 'quoted string', 'Confirm --bfile="arg" strips quotes'],
    ['Long option with equals quote handling DEFAULT behavior', () => defaultParserBuilder().get(),
        ['--bfile="quoted string"'], '"quoted string"', 'Confirm --bfile="arg" keeps quotes'],
    ['Short option quote handling DEFAULT behavior', () => defaultParserBuilder().get(),
        ['-b', '"quoted string"'], 'quoted string', 'Confirm -b"arg" strips quotes'],
    ['Short option concatenated quote handling DEFAULT behavior', () => defaultParserBuilder().get(),
        ['-b"quoted string"'], '"quoted string"', 'Confirm -b"arg" keeps quotes'],
    ['Long option quote handling WITHOUT strip', () => defaultParserBuilder().setStripLeadingAndTrailingQuotes(false).get(),
        ['--bfile', '"quoted string"'], '"quoted string"', 'Confirm --bfile "arg" keeps quotes'],
    ['Long option with equals quote handling WITHOUT strip',
        () => defaultParserBuilder().setStripLeadingAndTrailingQuotes(false).get(),
        ['--bfile="quoted string"'], '"quoted string"', 'Confirm --bfile="arg" keeps quotes'],
    ['Short option quote handling WITHOUT strip', () => defaultParserBuilder().setStripLeadingAndTrailingQuotes(false).get(),
        ['-b', '"quoted string"'], '"quoted string"', 'Confirm -b "arg" keeps quotes'],
    ['Short option concatenated quote handling WITHOUT strip',
        () => defaultParserBuilder().setStripLeadingAndTrailingQuotes(false).get(),
        ['-b"quoted string"'], '"quoted string"', 'Confirm -b"arg" keeps quotes'],
    ['Long option quote handling WITH strip', () => defaultParserBuilder().setStripLeadingAndTrailingQuotes(true).get(),
        ['--bfile', '"quoted string"'], 'quoted string', 'Confirm --bfile "arg" strips quotes'],
    ['Long option With Equals Quote Handling WITH Strip',
        () => defaultParserBuilder().setStripLeadingAndTrailingQuotes(true).get(),
        ['--bfile="quoted string"'], 'quoted string', 'Confirm --bfile="arg" strips quotes'],
    ['Short option quote handling WITH strip', () => defaultParserBuilder().setStripLeadingAndTrailingQuotes(true).get(),
        ['-b', '"quoted string"'], 'quoted string', 'Confirm -b "arg" strips quotes'],
    ['Short option concatenated quote handling WITH strip',
        () => defaultParserBuilder().setStripLeadingAndTrailingQuotes(true).get(),
        ['-b"quoted string"'], 'quoted string', 'Confirm -b"arg" strips quotes']
];

for (const [testName, makeParser, args, expected, message] of QUOTE_HANDLING_CASES) {
    test(`DefaultParser ${testName}`, () => {
        const cl = makeParser().parse(defaultOptions(), args);
        assert.equal(cl.getOptionValueByName('b'), expected, message);
    });
}

/** The options of the NonOptionAction tests: some of the options a to d. */
function letterOptions(...names) {
    const longNames = { a: 'first-letter', b: 'second-letter', c: 'third-letter', d: 'fourth-letter' };
    const options = new Options();
    for (const name of names) {
        options.addOption(Option.builder().option(name).longOpt(longNames[name]).get());
    }
    return options;
}

test('DefaultParser testParseIgnoreHappyPath', () => {
    const baseOptions = letterOptions('a', 'b');
    const specificOptions = letterOptions('a', 'b', 'c', 'd');

    const args = ['-a', '-b', '-c', '-d', 'arg1', 'arg2'];

    const parser = new DefaultParser();

    const baseCommandLine = parser.parseWithAction(baseOptions, null, NonOptionAction.IGNORE, args);
    assert.equal(baseCommandLine.getOptions().length, 2);
    assert.equal(baseCommandLine.getArgs().length, 2);
    assert.ok(baseCommandLine.hasOptionByName('a'));
    assert.ok(baseCommandLine.hasOptionByName('b'));
    assert.ok(!baseCommandLine.hasOptionByName('c'));
    assert.ok(!baseCommandLine.hasOptionByName('d'));
    assert.ok(!baseCommandLine.getArgList().includes('-a'));
    assert.ok(!baseCommandLine.getArgList().includes('-b'));
    assert.ok(!baseCommandLine.getArgList().includes('-c'));
    assert.ok(!baseCommandLine.getArgList().includes('-d'));
    assert.ok(baseCommandLine.getArgList().includes('arg1'));
    assert.ok(baseCommandLine.getArgList().includes('arg2'));

    const specificCommandLine = parser.parseWithAction(specificOptions, null, NonOptionAction.THROW, args);
    assert.equal(specificCommandLine.getOptions().length, 4);
    assert.equal(specificCommandLine.getArgs().length, 2);
    assert.ok(specificCommandLine.hasOptionByName('a'));
    assert.ok(specificCommandLine.hasOptionByName('b'));
    assert.ok(specificCommandLine.hasOptionByName('c'));
    assert.ok(specificCommandLine.hasOptionByName('d'));
    assert.ok(!specificCommandLine.getArgList().includes('-a'));
    assert.ok(!specificCommandLine.getArgList().includes('-b'));
    assert.ok(!specificCommandLine.getArgList().includes('-c'));
    assert.ok(!specificCommandLine.getArgList().includes('-d'));
    assert.ok(specificCommandLine.getArgList().includes('arg1'));
    assert.ok(specificCommandLine.getArgList().includes('arg2'));
});

test('DefaultParser testParseIgnoreNonHappyPath', () => {
    const baseOptions = letterOptions('a', 'b');
    const specificOptions = letterOptions('a', 'b', 'c');

    const args = ['-a', '-b', '-c', '-d', 'arg1', 'arg2']; // -d is rogue option

    const parser = new DefaultParser();

    const baseCommandLine = parser.parseWithAction(baseOptions, null, NonOptionAction.IGNORE, args);
    assert.equal(baseCommandLine.getOptions().length, 2);
    assert.equal(baseCommandLine.getArgs().length, 2);

    const e = assertThrows(() => parser.parseWithAction(specificOptions, null, NonOptionAction.THROW, args), UnrecognizedOptionException);
    assert.ok(e.message.includes('-d'));
});

test('DefaultParser testParseNullOption', () => {
    // Edge case
    const e = assertThrows(() => new DefaultParser().parseWithAction(null, null, NonOptionAction.IGNORE, ['-a']),
        NullPointerException);
    assert.equal(e.message, 'options');
});

test('DefaultParser testParseSkipHappyPath', () => {
    const baseOptions = letterOptions('a', 'b');
    const specificOptions = letterOptions('a', 'b', 'c', 'd');

    const args = ['-a', '-b', '-c', '-d', 'arg1', 'arg2'];

    const parser = new DefaultParser();

    const baseCommandLine = parser.parseWithAction(baseOptions, null, NonOptionAction.SKIP, args);
    assert.equal(baseCommandLine.getOptions().length, 2);
    assert.equal(baseCommandLine.getArgs().length, 4);
    assert.ok(baseCommandLine.hasOptionByName('a'));
    assert.ok(baseCommandLine.hasOptionByName('b'));
    assert.ok(!baseCommandLine.hasOptionByName('c'));
    assert.ok(!baseCommandLine.hasOptionByName('d'));
    assert.ok(!baseCommandLine.getArgList().includes('-a'));
    assert.ok(!baseCommandLine.getArgList().includes('-b'));
    assert.ok(baseCommandLine.getArgList().includes('-c'));
    assert.ok(baseCommandLine.getArgList().includes('-d'));
    assert.ok(baseCommandLine.getArgList().includes('arg1'));
    assert.ok(baseCommandLine.getArgList().includes('arg2'));

    const specificCommandLine = parser.parseWithAction(specificOptions, null, NonOptionAction.THROW, args);
    assert.equal(specificCommandLine.getOptions().length, 4);
    assert.equal(specificCommandLine.getArgs().length, 2);
    assert.ok(specificCommandLine.hasOptionByName('a'));
    assert.ok(specificCommandLine.hasOptionByName('b'));
    assert.ok(specificCommandLine.hasOptionByName('c'));
    assert.ok(specificCommandLine.hasOptionByName('d'));
    assert.ok(!specificCommandLine.getArgList().includes('-a'));
    assert.ok(!specificCommandLine.getArgList().includes('-b'));
    assert.ok(!specificCommandLine.getArgList().includes('-c'));
    assert.ok(!specificCommandLine.getArgList().includes('-d'));
    assert.ok(specificCommandLine.getArgList().includes('arg1'));
    assert.ok(specificCommandLine.getArgList().includes('arg2'));
});

test('DefaultParser testParseSkipNonHappyPath', () => {
    const baseOptions = letterOptions('a', 'b');
    const specificOptions = letterOptions('a', 'b', 'c');

    const args = ['-a', '-b', '-c', '-d', 'arg1', 'arg2']; // -d is rogue option

    const parser = new DefaultParser();

    const baseCommandLine = parser.parseWithAction(baseOptions, null, NonOptionAction.SKIP, args);
    assert.equal(baseCommandLine.getOptions().length, 2);
    assert.equal(baseCommandLine.getArgs().length, 4);

    const e = assertThrows(() => parser.parseWithAction(specificOptions, null, NonOptionAction.THROW, args), UnrecognizedOptionException);
    assert.ok(e.message.includes('-d'));
});
