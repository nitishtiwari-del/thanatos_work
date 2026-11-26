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
 * The tests of the CommandLine, ported from CommandLineTest: the values,
 * parsed values and option checks of every overload, and the deprecation
 * handling the default handler, no handler and a null handler give.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { CommandLine, commandLineBuilder, DefaultParser, defaultParserBuilder, GnuParser, Option,
    OptionGroup, Options, Properties, ParseException, CLASS_INTEGER, CLASS_NUMBER } from '../../../main/js/index.js';
import { JInteger } from '../../../main/js/java/numbers.js';
import { NumberFormatException, IllegalArgumentException } from '../../../main/js/java/errors.js';
import { PrintStream, setStreams } from '../../../main/js/java/system.js';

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
 * Compares the array the original's assertArrayEquals sees: the parsed option
 * values come back as the Java array object the port models them with.
 * @param {?JArray|?Array} actual the array the call returned
 * @param {?Array} expected the elements expected, or null
 */
function assertArrayEquals(actual, expected) {
    if (expected === null) {
        assert.equal(actual, null);
        return;
    }
    assert.notEqual(actual, null);
    const items = actual.items === undefined ? actual : actual.items;
    assert.deepEqual(items, expected);
}

/** The char of the option's name. */
function asChar(opt) {
    return opt.getOpt().charAt(0);
}

/** A PrintStream over a string buffer, with the buffer. */
function byteArrayStream() {
    let text = '';
    const stream = new PrintStream((s) => { text += s; });
    return {
        stream,
        toString: () => text,
        reset: () => { text = ''; },
    };
}

/** Replaces System.out with the stream, returning the function that restores it. */
function captureSystemOut(baos) {
    const savedOut = new PrintStream((s) => process.stdout.write(s));
    setStreams(baos.stream, undefined);
    return () => setStreams(savedOut, undefined);
}

/**
 * verifies that the deprecation handler has been called only once or not at all.
 * @param {boolean} optDep true if the dependency should have been logged.
 * @param {Option[]} handler the list that the deprecation is logged to.
 * @param {Option} opt the option that triggered the logging, may be null when optDep is false.
 */
function checkHandler(optDep, handler, opt) {
    if (optDep) {
        assert.equal(handler.length, 1);
        // the original's assertEquals compares the options by value, as the
        // option the parser hands to the handler is the clone it parsed
        assert.ok(handler[0].equals(opt), `expected ${opt} but got ${handler[0]}`);
    } else {
        assert.equal(handler.length, 0);
    }
    handler.length = 0;
}

/** The values the hasOption parameterized tests check. */
function createHasOptionParameters() {
    const lst = [];
    const optT = Option.builder().option('T').longOpt('tee').deprecated().optionalArg(true).get();
    const optU = Option.builder('U').longOpt('you').optionalArg(true).get();
    const optionGroup = new OptionGroup().addOption(optT).addOption(optU);

    // T set
    lst.push([['-T'], optT, optionGroup, true, true, true, true, optT]);
    lst.push([['-T', 'foo'], optT, optionGroup, true, true, true, true, optT]);
    lst.push([['--tee'], optT, optionGroup, true, true, true, true, optT]);
    lst.push([['--tee', 'foo'], optT, optionGroup, true, true, true, true, optT]);

    lst.push([['-U'], optT, optionGroup, false, false, false, true, optU]);
    lst.push([['-U', 'foo', 'bar'], optT, optionGroup, false, false, false, true, optU]);
    lst.push([['--you'], optT, optionGroup, false, false, false, true, optU]);
    lst.push([['--you', 'foo', 'bar'], optT, optionGroup, false, false, false, true, optU]);

    // U set
    lst.push([['-T'], optU, optionGroup, false, false, true, true, optT]);
    lst.push([['-T', 'foo', 'bar'], optU, optionGroup, false, false, true, true, optT]);
    lst.push([['--tee'], optU, optionGroup, false, false, true, true, optT]);
    lst.push([['--tee', 'foo', 'bar'], optU, optionGroup, false, false, true, true, optT]);

    lst.push([['-U'], optU, optionGroup, false, true, false, true, optU]);
    lst.push([['-U', 'foo', 'bar'], optU, optionGroup, false, true, false, true, optU]);
    lst.push([['--you'], optU, optionGroup, false, true, false, true, optU]);
    lst.push([['--you', 'foo', 'bar'], optU, optionGroup, false, true, false, true, optU]);

    return lst;
}

/** The values the getOptionValue parameterized tests check. */
function createOptionValueParameters() {
    const lst = [];
    const optT = Option.builder().option('T').longOpt('tee').deprecated().optionalArg(true).get();
    const optU = Option.builder('U').longOpt('you').optionalArg(true).get();
    const optionGroup = new OptionGroup().addOption(optT).addOption(optU);

    // T set
    lst.push([['-T'], optT, optionGroup, true, null, true, null, optT]);
    lst.push([['-T', 'foo'], optT, optionGroup, true, 'foo', true, 'foo', optT]);
    lst.push([['--tee'], optT, optionGroup, true, null, true, null, optT]);
    lst.push([['--tee', 'foo'], optT, optionGroup, true, 'foo', true, 'foo', optT]);

    lst.push([['-U'], optT, optionGroup, false, null, false, null, optU]);
    lst.push([['-U', 'foo'], optT, optionGroup, false, null, false, 'foo', optU]);
    lst.push([['--you'], optT, optionGroup, false, null, false, null, optU]);
    lst.push([['--you', 'foo'], optT, optionGroup, false, null, false, 'foo', optU]);

    // U set
    lst.push([['-T'], optU, optionGroup, false, null, true, null, optT]);
    lst.push([['-T', 'foo'], optU, optionGroup, false, null, true, 'foo', optT]);
    lst.push([['--tee'], optU, optionGroup, false, null, true, null, optT]);
    lst.push([['--tee', 'foo'], optU, optionGroup, false, null, true, 'foo', optT]);

    lst.push([['-U'], optU, optionGroup, false, null, false, null, optU]);
    lst.push([['-U', 'foo'], optU, optionGroup, false, 'foo', false, 'foo', optU]);
    lst.push([['--you'], optU, optionGroup, false, null, false, null, optU]);
    lst.push([['--you', 'foo'], optU, optionGroup, false, 'foo', false, 'foo', optU]);

    return lst;
}

/** The values the getOptionValues parameterized tests check. */
function createOptionValuesParameters() {
    const lst = [];
    const optT = Option.builder().option('T').longOpt('tee').numberOfArgs(2).deprecated().optionalArg(true)
        .get();
    const optU = Option.builder('U').longOpt('you').numberOfArgs(2).optionalArg(true).get();
    const optionGroup = new OptionGroup().addOption(optT).addOption(optU);

    const foobar = ['foo', 'bar'];
    // T set
    lst.push([['-T'], optT, optionGroup, true, null, true, null, optT]);
    lst.push([['-T', 'foo', 'bar'], optT, optionGroup, true, foobar, true, foobar, optT]);
    lst.push([['--tee'], optT, optionGroup, true, null, true, null, optT]);
    lst.push([['--tee', 'foo', 'bar'], optT, optionGroup, true, foobar, true, foobar, optT]);

    lst.push([['-U'], optT, optionGroup, false, null, false, null, optU]);
    lst.push([['-U', 'foo', 'bar'], optT, optionGroup, false, null, false, foobar, optU]);
    lst.push([['--you'], optT, optionGroup, false, null, false, null, optU]);
    lst.push([['--you', 'foo', 'bar'], optT, optionGroup, false, null, false, foobar, optU]);

    // U set
    lst.push([['-T'], optU, optionGroup, false, null, true, null, optT]);
    lst.push([['-T', 'foo', 'bar'], optU, optionGroup, false, null, true, foobar, optT]);
    lst.push([['--tee'], optU, optionGroup, false, null, true, null, optT]);
    lst.push([['--tee', 'foo', 'bar'], optU, optionGroup, false, null, true, foobar, optT]);

    lst.push([['-U'], optU, optionGroup, false, null, false, null, optU]);
    lst.push([['-U', 'foo', 'bar'], optU, optionGroup, false, foobar, false, foobar, optU]);
    lst.push([['--you'], optU, optionGroup, false, null, false, null, optU]);
    lst.push([['--you', 'foo', 'bar'], optU, optionGroup, false, foobar, false, foobar, optU]);

    return lst;
}

/** The values the getParsedOptionValue parameterized tests check. */
function createParsedOptionValueParameters() {
    const lst = [];
    const optT = Option.builder().option('T').longOpt('tee').deprecated().type(CLASS_INTEGER)
        .optionalArg(true).get();
    const optU = Option.builder('U').longOpt('you').type(CLASS_INTEGER).optionalArg(true).get();
    const optionGroup = new OptionGroup().addOption(optT).addOption(optU);
    const expected = new JInteger(1);

    // T set
    lst.push([['-T'], optT, optionGroup, true, null, true, null, optT]);
    lst.push([['-T', '1'], optT, optionGroup, true, expected, true, expected, optT]);
    lst.push([['--tee'], optT, optionGroup, true, null, true, null, optT]);
    lst.push([['--tee', '1'], optT, optionGroup, true, expected, true, expected, optT]);

    lst.push([['-U'], optT, optionGroup, false, null, false, null, optU]);
    lst.push([['-U', '1'], optT, optionGroup, false, null, false, expected, optU]);
    lst.push([['--you'], optT, optionGroup, false, null, false, null, optU]);
    lst.push([['--you', '1'], optT, optionGroup, false, null, false, expected, optU]);

    // U set
    lst.push([['-T'], optU, optionGroup, false, null, true, null, optT]);
    lst.push([['-T', '1'], optU, optionGroup, false, null, true, expected, optT]);
    lst.push([['--tee'], optU, optionGroup, false, null, true, null, optT]);
    lst.push([['--tee', '1'], optU, optionGroup, false, null, true, expected, optT]);

    lst.push([['-U'], optU, optionGroup, false, null, false, null, optU]);
    lst.push([['-U', '1'], optU, optionGroup, false, expected, false, expected, optU]);
    lst.push([['--you'], optU, optionGroup, false, null, false, null, optU]);
    lst.push([['--you', '1'], optU, optionGroup, false, expected, false, expected, optU]);

    return lst;
}

/** The values the getParsedOptionValues parameterized tests check. */
function createParsedOptionValuesParameters() {
    const lst = [];
    const optT = Option.builder().option('T').longOpt('tee').deprecated().type(CLASS_INTEGER)
        .optionalArg(true).hasArgs().get();
    const optU = Option.builder('U').longOpt('you').type(CLASS_INTEGER).optionalArg(true).hasArgs().get();
    const optionGroup = new OptionGroup().addOption(optT).addOption(optU);
    const expected = [new JInteger(1), new JInteger(2)];

    // T set
    lst.push([['-T'], optT, optionGroup, true, null, true, null, optT]);
    lst.push([['-T', '1', '2'], optT, optionGroup, true, expected, true, expected, optT]);
    lst.push([['--tee'], optT, optionGroup, true, null, true, null, optT]);
    lst.push([['--tee', '1', '2'], optT, optionGroup, true, expected, true, expected, optT]);

    lst.push([['-U'], optT, optionGroup, false, null, false, null, optU]);
    lst.push([['-U', '1', '2'], optT, optionGroup, false, null, false, expected, optU]);
    lst.push([['--you'], optT, optionGroup, false, null, false, null, optU]);
    lst.push([['--you', '1', '2'], optT, optionGroup, false, null, false, expected, optU]);

    // U set
    lst.push([['-T'], optU, optionGroup, false, null, true, null, optT]);
    lst.push([['-T', '1', '2'], optU, optionGroup, false, null, true, expected, optT]);
    lst.push([['--tee'], optU, optionGroup, false, null, true, null, optT]);
    lst.push([['--tee', '1', '2'], optU, optionGroup, false, null, true, expected, optT]);

    lst.push([['-U'], optU, optionGroup, false, null, false, null, optU]);
    lst.push([['-U', '1', '2'], optU, optionGroup, false, expected, false, expected, optU]);
    lst.push([['--you'], optU, optionGroup, false, null, false, null, optU]);
    lst.push([['--you', '1', '2'], optU, optionGroup, false, expected, false, expected, optU]);

    return lst;
}

test('testBadGetParsedOptionValue', () => {
    const options = new Options();
    options.addOption(Option.builder('i').hasArg().type(CLASS_NUMBER).get());
    options.addOption(Option.builder('c').hasArg().converter((s) => countValueOf(s.toUpperCase())).get());

    const parser = new DefaultParser();
    const cmd = parser.parse(options, ['-i', 'foo', '-c', 'bar']);

    assert.equal(assertThrows(() => cmd.getParsedOptionValueByName('i'), ParseException)
        .getCause() instanceof NumberFormatException, true);
    assert.equal(assertThrows(() => cmd.getParsedOptionValueByName('c'), ParseException)
        .getCause() instanceof IllegalArgumentException, true);
});

/** The Count enum of the original, as the values its converter returns. */
const COUNT = { ONE: 'ONE', TWO: 'TWO', THREE: 'THREE' };

/** Count.valueOf. */
function countValueOf(name) {
    if (Object.prototype.hasOwnProperty.call(COUNT, name)) {
        return COUNT[name];
    }
    throw new IllegalArgumentException(`No enum constant Count.${name}`);
}

test('testBuilderBuild', () => {
    const cmd = commandLineBuilder()
        .addArg('foo')
        .addArg('bar')
        .addOption(Option.builder('T').get())
        .build();
    assert.equal(cmd.getArgs()[0], 'foo');
    assert.equal(cmd.getArgList()[1], 'bar');
    assert.equal(cmd.getOptions()[0].getOpt(), 'T');
});

test('testBuilderGet', () => {
    const cmd = commandLineBuilder()
        .addArg('foo')
        .addArg('bar')
        .addOption(Option.builder('T').get())
        .get();
    assert.equal(cmd.getArgs()[0], 'foo');
    assert.equal(cmd.getArgList()[1], 'bar');
    assert.equal(cmd.getOptions()[0].getOpt(), 'T');
});

test('testBuilderNullArgs', () => {
    const builder = commandLineBuilder();
    builder.addArg(null).addArg(null);
    builder.addOption(Option.builder('T').get());
    const cmd = builder.build();

    assert.equal(cmd.getArgs().length, 0);
    assert.equal(cmd.getOptions()[0].getOpt(), 'T');
});

test('testBuilderNullOption', () => {
    const builder = commandLineBuilder();
    builder.addArg('foo').addArg('bar');
    builder.addOption(null);
    builder.addOption(null);
    builder.addOption(null);
    const cmd = builder.build();

    assert.equal(cmd.getArgs()[0], 'foo');
    assert.equal(cmd.getArgList()[1], 'bar');
    assert.equal(cmd.getOptions().length, 0);
});

test('testGetOptionProperties', () => {
    const args = ['-Dparam1=value1', '-Dparam2=value2', '-Dparam3', '-Dparam4=value4', '-D', '--property',
        'foo=bar'];

    const options = new Options();
    options.addOption(Option.builder('D').valueSeparator().optionalArg(true).numberOfArgs(2).get());
    options.addOption(Option.builder().valueSeparator().numberOfArgs(2).longOpt('property').get());

    const parser = new GnuParser();
    const cl = parser.parse(options, args);

    const props = cl.getOptionProperties('D');
    assert.notEqual(props, null, 'null properties');
    assert.equal(props.size(), 4, `number of properties in ${props}`);
    assert.equal(props.getProperty('param1'), 'value1', 'property 1');
    assert.equal(props.getProperty('param2'), 'value2', 'property 2');
    assert.equal(props.getProperty('param3'), 'true', 'property 3');
    assert.equal(props.getProperty('param4'), 'value4', 'property 4');

    assert.equal(cl.getOptionProperties('property').getProperty('foo'), 'bar',
        'property with long format');
});

test('testGetOptionPropertiesWithOption', () => {
    const args = ['-Dparam1=value1', '-Dparam2=value2', '-Dparam3', '-Dparam4=value4', '-D', '--property',
        'foo=bar'];

    const options = new Options();
    const optionD = Option.builder('D').valueSeparator().numberOfArgs(2).optionalArg(true).get();
    const optionProperty = Option.builder().valueSeparator().numberOfArgs(2).longOpt('property').get();
    options.addOption(optionD);
    options.addOption(optionProperty);

    const parser = new GnuParser();
    const cl = parser.parse(options, args);

    const props = cl.getOptionPropertiesOf(optionD);
    assert.notEqual(props, null, 'null properties');
    assert.equal(props.size(), 4, `number of properties in ${props}`);
    assert.equal(props.getProperty('param1'), 'value1', 'property 1');
    assert.equal(props.getProperty('param2'), 'value2', 'property 2');
    assert.equal(props.getProperty('param3'), 'true', 'property 3');
    assert.equal(props.getProperty('param4'), 'value4', 'property 4');

    assert.equal(cl.getOptionPropertiesOf(optionProperty).getProperty('foo'), 'bar',
        'property with long format');
});

test('testGetOptionsBuilder', () => {
    const cmd = commandLineBuilder().build();
    assert.notEqual(cmd.getOptions(), null);
    assert.equal(cmd.getOptions().length, 0);

    cmd.addOption(null);
    cmd.addOption(new Option('a', null));
    cmd.addOption(new Option('b', null));
    cmd.addOption(new Option('c', null));

    assert.equal(cmd.getOptions().length, 3);
});

test('testGetOptionsCtor', () => {
    const cmd = new CommandLine();
    assert.notEqual(cmd.getOptions(), null);
    assert.equal(cmd.getOptions().length, 0);

    cmd.addOption(new Option('a', null));
    cmd.addOption(new Option('b', null));
    cmd.addOption(new Option('c', null));
    cmd.addOption(null);

    assert.equal(cmd.getOptions().length, 3);
});

/** The other group and the null group the parameterized tests use. */
function testGroups() {
    const otherGroup = new OptionGroup()
        .addOption(Option.builder('o').longOpt('other').hasArg().get())
        .addOption(Option.builder().option('p').longOpt('part').hasArg().get());
    return { otherGroup, nullGroup: null };
}

for (const [args, opt, optionGroup, optDep, optValue, grpDep, grpValue, grpOpt] of
    createOptionValueParameters()) {
    test(`testGetOptionValue: ${JSON.stringify(args)}, ${opt.getOpt()}`, () => {
        const options = new Options().addOptionGroup(optionGroup);
        const handler = [];
        const commandLine = defaultParserBuilder().setDeprecatedHandler((o) => handler.push(o)).get()
            .parse(options, args);
        const thinger = () => 'thing';
        const { otherGroup, nullGroup } = testGroups();

        // test char option
        assert.equal(commandLine.getOptionValueChar(asChar(opt)), optValue);
        checkHandler(optDep, handler, opt);

        assert.equal(commandLine.getOptionValueCharDefault(asChar(opt), 'thing'),
            optValue === null ? 'thing' : optValue);
        checkHandler(optDep, handler, opt);

        assert.equal(commandLine.getOptionValueCharSupplier(asChar(opt), thinger),
            optValue === null ? 'thing' : optValue);
        checkHandler(optDep, handler, opt);

        // test short option arg
        assert.equal(commandLine.getOptionValueByName(opt.getOpt()), optValue);
        checkHandler(optDep, handler, opt);

        assert.equal(commandLine.getOptionValueByNameDefault(opt.getOpt(), 'thing'),
            optValue === null ? 'thing' : optValue);
        checkHandler(optDep, handler, opt);

        assert.equal(commandLine.getOptionValueByNameSupplier(opt.getOpt(), thinger),
            optValue === null ? 'thing' : optValue);
        checkHandler(optDep, handler, opt);

        // test long option arg
        assert.equal(commandLine.getOptionValueByName(opt.getLongOpt()), optValue);
        checkHandler(optDep, handler, opt);

        assert.equal(commandLine.getOptionValueByNameDefault(opt.getLongOpt(), 'thing'),
            optValue === null ? 'thing' : optValue);
        checkHandler(optDep, handler, opt);

        assert.equal(commandLine.getOptionValueByNameSupplier(opt.getLongOpt(), thinger),
            optValue === null ? 'thing' : optValue);
        checkHandler(optDep, handler, opt);

        // test Option arg
        assert.equal(commandLine.getOptionValue(opt), optValue);
        checkHandler(optDep, handler, opt);

        assert.equal(commandLine.getOptionValueDefault(opt, 'thing'), optValue === null ? 'thing' : optValue);
        checkHandler(optDep, handler, opt);

        assert.equal(commandLine.getOptionValueSupplier(opt, thinger), optValue === null ? 'thing' : optValue);
        checkHandler(optDep, handler, opt);

        // test option group  arg
        assert.equal(commandLine.getOptionValueOfGroup(optionGroup), grpValue);
        checkHandler(grpDep, handler, grpOpt);

        assert.equal(commandLine.getOptionValueOfGroupDefault(optionGroup, 'thing'),
            grpValue === null ? 'thing' : grpValue);
        checkHandler(grpDep, handler, grpOpt);

        assert.equal(commandLine.getOptionValueOfGroupSupplier(optionGroup, thinger),
            grpValue === null ? 'thing' : grpValue);
        checkHandler(grpDep, handler, grpOpt);

        // test other group arg
        assert.equal(commandLine.getOptionValueOfGroup(otherGroup), null);
        checkHandler(false, handler, grpOpt);

        assert.equal(commandLine.getOptionValueOfGroupDefault(otherGroup, 'thing'), 'thing');
        checkHandler(false, handler, grpOpt);

        assert.equal(commandLine.getOptionValueOfGroupSupplier(otherGroup, thinger), 'thing');
        checkHandler(false, handler, grpOpt);

        // test null Group arg
        assert.equal(commandLine.getOptionValueOfGroup(nullGroup), null);
        checkHandler(false, handler, grpOpt);

        assert.equal(commandLine.getOptionValueOfGroupDefault(nullGroup, 'thing'), 'thing');
        checkHandler(false, handler, grpOpt);

        assert.equal(commandLine.getOptionValueOfGroupSupplier(nullGroup, thinger), 'thing');
        checkHandler(false, handler, grpOpt);

        // test not an option
        assert.equal(commandLine.getOptionValueByName('Nope'), null);
        checkHandler(false, handler, opt);

        assert.equal(commandLine.getOptionValueByNameDefault('Nope', 'thing'), 'thing');
        checkHandler(false, handler, opt);

        assert.equal(commandLine.getOptionValueByNameSupplier('Nope', thinger), 'thing');
        checkHandler(false, handler, opt);
    });
}

for (const [args, opt, optionGroup, optDep, optValue, grpDep, grpValue, grpOpt] of
    createOptionValuesParameters()) {
    test(`testGetOptionValues: ${JSON.stringify(args)}, ${opt.getOpt()}`, () => {
        const options = new Options().addOptionGroup(optionGroup);
        const handler = [];
        const commandLine = defaultParserBuilder().setDeprecatedHandler((o) => handler.push(o)).get()
            .parse(options, args);
        const { otherGroup, nullGroup } = testGroups();

        // test char option arg
        assert.deepEqual(commandLine.getOptionValuesChar(asChar(opt)), optValue);
        checkHandler(optDep, handler, opt);

        // test short option arg
        assert.deepEqual(commandLine.getOptionValuesByName(opt.getOpt()), optValue);
        checkHandler(optDep, handler, opt);

        // test long option arg
        assert.deepEqual(commandLine.getOptionValuesByName(opt.getLongOpt()), optValue);
        checkHandler(optDep, handler, opt);

        // test Option arg
        assert.deepEqual(commandLine.getOptionValuesOf(opt), optValue);
        checkHandler(optDep, handler, opt);

        // test OptionGroup arg
        assert.deepEqual(commandLine.getOptionValuesOfGroup(optionGroup), grpValue);
        checkHandler(grpDep, handler, grpOpt);

        // test not an option
        assert.equal(commandLine.getOptionValuesByName('Nope'), null);
        checkHandler(false, handler, opt);

        // test other group arg
        assert.equal(commandLine.getOptionValuesOfGroup(otherGroup), null);
        checkHandler(false, handler, grpOpt);

        // test null group arg
        assert.equal(commandLine.getOptionValuesOfGroup(nullGroup), null);
        checkHandler(false, handler, grpOpt);
    });
}

for (const [args, opt, optionGroup, optDep, optValue, grpDep, grpValue, grpOpt] of
    createParsedOptionValueParameters()) {
    test(`testGetParsedOptionValue: ${JSON.stringify(args)}, ${opt.getOpt()}`, () => {
        const options = new Options().addOptionGroup(optionGroup);
        const handler = [];
        const commandLine = defaultParserBuilder().setDeprecatedHandler((o) => handler.push(o)).get()
            .parse(options, args);
        const thinger = () => new JInteger(2);
        const { otherGroup, nullGroup } = testGroups();
        const thing = new JInteger(2);

        // test char option arg
        assert.deepEqual(commandLine.getParsedOptionValueChar(asChar(opt)), optValue);
        checkHandler(optDep, handler, opt);

        assert.deepEqual(commandLine.getParsedOptionValueCharDefault(asChar(opt), thing),
            optValue === null ? thing : optValue);
        checkHandler(optDep, handler, opt);

        assert.deepEqual(commandLine.getParsedOptionValueCharSupplier(asChar(opt), thinger),
            optValue === null ? thing : optValue);
        checkHandler(optDep, handler, opt);

        // test short option arg
        assert.deepEqual(commandLine.getParsedOptionValueByName(opt.getOpt()), optValue);
        checkHandler(optDep, handler, opt);

        assert.deepEqual(commandLine.getParsedOptionValueByNameDefault(opt.getOpt(), thing),
            optValue === null ? thing : optValue);
        checkHandler(optDep, handler, opt);

        assert.deepEqual(commandLine.getParsedOptionValueByNameSupplier(opt.getOpt(), thinger),
            optValue === null ? thing : optValue);
        checkHandler(optDep, handler, opt);

        // test long option arg
        assert.deepEqual(commandLine.getParsedOptionValueByName(opt.getLongOpt()), optValue);
        checkHandler(optDep, handler, opt);

        assert.deepEqual(commandLine.getParsedOptionValueByNameDefault(opt.getLongOpt(), thing),
            optValue === null ? thing : optValue);
        checkHandler(optDep, handler, opt);

        assert.deepEqual(commandLine.getParsedOptionValueByNameSupplier(opt.getLongOpt(), thinger),
            optValue === null ? thing : optValue);
        checkHandler(optDep, handler, opt);

        // test Option arg
        assert.deepEqual(commandLine.getParsedOptionValue(opt), optValue);
        checkHandler(optDep, handler, opt);

        assert.deepEqual(commandLine.getParsedOptionValueDefault(opt, thing),
            optValue === null ? thing : optValue);
        checkHandler(optDep, handler, opt);

        assert.deepEqual(commandLine.getParsedOptionValueSupplier(opt, thinger),
            optValue === null ? thing : optValue);
        checkHandler(optDep, handler, opt);

        // test OptionGroup arg
        assert.deepEqual(commandLine.getParsedOptionValueOfGroup(optionGroup), grpValue);
        checkHandler(grpDep, handler, grpOpt);

        assert.deepEqual(commandLine.getParsedOptionValueOfGroupDefault(optionGroup, thing),
            grpValue === null ? thing : grpValue);
        checkHandler(grpDep, handler, grpOpt);

        assert.deepEqual(commandLine.getParsedOptionValueOfGroupSupplier(optionGroup, thinger),
            grpValue === null ? thing : grpValue);
        checkHandler(grpDep, handler, grpOpt);

        // test other Group arg
        assert.equal(commandLine.getParsedOptionValueOfGroup(otherGroup), null);
        checkHandler(false, handler, grpOpt);

        assert.deepEqual(commandLine.getParsedOptionValueOfGroupDefault(otherGroup, thing), thing);
        checkHandler(false, handler, grpOpt);

        assert.deepEqual(commandLine.getParsedOptionValueOfGroupSupplier(otherGroup, thinger), thing);
        checkHandler(false, handler, grpOpt);

        // test null Group arg
        assert.equal(commandLine.getParsedOptionValueOfGroup(nullGroup), null);
        checkHandler(false, handler, grpOpt);

        assert.deepEqual(commandLine.getParsedOptionValueOfGroupDefault(nullGroup, thing), thing);
        checkHandler(false, handler, grpOpt);

        assert.deepEqual(commandLine.getParsedOptionValueOfGroupSupplier(nullGroup, thinger), thing);
        checkHandler(false, handler, grpOpt);

        // test not an option
        assert.equal(commandLine.getParsedOptionValueByName('Nope'), null);
        checkHandler(false, handler, opt);

        assert.deepEqual(commandLine.getParsedOptionValueByNameDefault('Nope', thing), thing);
        checkHandler(false, handler, opt);

        assert.deepEqual(commandLine.getParsedOptionValueByNameSupplier('Nope', thinger), thing);
        checkHandler(false, handler, opt);
    });
}

for (const [args, opt, optionGroup, optDep, optValue, grpDep, grpValue, grpOpt] of
    createParsedOptionValuesParameters()) {
    test(`testGetParsedOptionValues: ${JSON.stringify(args)}, ${opt.getOpt()}`, () => {
        const options = new Options().addOptionGroup(optionGroup);
        const handler = [];
        const commandLine = defaultParserBuilder().setDeprecatedHandler((o) => handler.push(o)).get()
            .parse(options, args);
        const thinger = () => [new JInteger(2), new JInteger(3)];
        const { otherGroup, nullGroup } = testGroups();
        const thing = [new JInteger(2), new JInteger(3)];

        // test char option arg
        assertArrayEquals(commandLine.getParsedOptionValuesChar(asChar(opt)), optValue);
        checkHandler(optDep, handler, opt);

        assertArrayEquals(commandLine.getParsedOptionValuesCharDefault(asChar(opt), thing),
            optValue === null ? thing : optValue);
        checkHandler(optDep, handler, opt);

        assertArrayEquals(commandLine.getParsedOptionValuesCharSupplier(asChar(opt), thinger),
            optValue === null ? thing : optValue);
        checkHandler(optDep, handler, opt);

        // test short option arg
        assertArrayEquals(commandLine.getParsedOptionValuesByName(opt.getOpt()), optValue);
        checkHandler(optDep, handler, opt);

        assertArrayEquals(commandLine.getParsedOptionValuesByNameDefault(opt.getOpt(), thing),
            optValue === null ? thing : optValue);
        checkHandler(optDep, handler, opt);

        assertArrayEquals(commandLine.getParsedOptionValuesByNameSupplier(opt.getOpt(), thinger),
            optValue === null ? thing : optValue);
        checkHandler(optDep, handler, opt);

        // test long option arg
        assertArrayEquals(commandLine.getParsedOptionValuesByName(opt.getLongOpt()), optValue);
        checkHandler(optDep, handler, opt);

        assertArrayEquals(commandLine.getParsedOptionValuesByNameDefault(opt.getLongOpt(), thing),
            optValue === null ? thing : optValue);
        checkHandler(optDep, handler, opt);

        assertArrayEquals(commandLine.getParsedOptionValuesByNameSupplier(opt.getLongOpt(), thinger),
            optValue === null ? thing : optValue);
        checkHandler(optDep, handler, opt);

        // test Option arg
        assertArrayEquals(commandLine.getParsedOptionValues(opt), optValue);
        checkHandler(optDep, handler, opt);

        assertArrayEquals(commandLine.getParsedOptionValuesDefault(opt, thing),
            optValue === null ? thing : optValue);
        checkHandler(optDep, handler, opt);

        assertArrayEquals(commandLine.getParsedOptionValuesSupplier(opt, thinger),
            optValue === null ? thing : optValue);
        checkHandler(optDep, handler, opt);

        // test OptionGroup arg
        assertArrayEquals(commandLine.getParsedOptionValuesOfGroup(optionGroup), grpValue);
        checkHandler(grpDep, handler, grpOpt);

        assertArrayEquals(commandLine.getParsedOptionValuesOfGroupDefault(optionGroup, thing),
            grpValue === null ? thing : grpValue);
        checkHandler(grpDep, handler, grpOpt);

        assertArrayEquals(commandLine.getParsedOptionValuesOfGroupSupplier(optionGroup, thinger),
            grpValue === null ? thing : grpValue);
        checkHandler(grpDep, handler, grpOpt);

        // test other Group arg
        assert.equal(commandLine.getParsedOptionValuesOfGroup(otherGroup), null);
        checkHandler(false, handler, grpOpt);

        assertArrayEquals(commandLine.getParsedOptionValuesOfGroupDefault(otherGroup, thing), thing);
        checkHandler(false, handler, grpOpt);

        assertArrayEquals(commandLine.getParsedOptionValuesOfGroupSupplier(otherGroup, thinger), thing);
        checkHandler(false, handler, grpOpt);

        // test null Group arg
        assert.equal(commandLine.getParsedOptionValuesOfGroup(nullGroup), null);
        checkHandler(false, handler, grpOpt);

        assertArrayEquals(commandLine.getParsedOptionValuesOfGroupDefault(nullGroup, thing), thing);
        checkHandler(false, handler, grpOpt);

        assertArrayEquals(commandLine.getParsedOptionValuesOfGroupSupplier(nullGroup, thinger), thing);
        checkHandler(false, handler, grpOpt);

        // test not an option
        assert.equal(commandLine.getParsedOptionValuesByName('Nope'), null);
        checkHandler(false, handler, opt);

        assertArrayEquals(commandLine.getParsedOptionValuesByNameDefault('Nope', thing), thing);
        checkHandler(false, handler, opt);

        assertArrayEquals(commandLine.getParsedOptionValuesByNameSupplier('Nope', thinger), thing);
        checkHandler(false, handler, opt);
    });
}

for (const [args, opt, optionGroup, optDep, has, grpDep, hasGrp, grpOpt] of
    createHasOptionParameters()) {
    test(`testHasOption: ${JSON.stringify(args)}, ${opt.getOpt()}`, () => {
        const options = new Options().addOptionGroup(optionGroup);
        const handler = [];
        const commandLine = defaultParserBuilder().setDeprecatedHandler((o) => handler.push(o)).get()
            .parse(options, args);
        const { otherGroup, nullGroup } = testGroups();

        // test char option arg
        assert.equal(commandLine.hasOptionChar(asChar(opt)), has);
        checkHandler(optDep, handler, opt);

        // test short option arg
        assert.equal(commandLine.hasOptionByName(opt.getOpt()), has);
        checkHandler(optDep, handler, opt);

        // test long option arg
        assert.equal(commandLine.hasOptionByName(opt.getLongOpt()), has);
        checkHandler(optDep, handler, opt);

        // test Option arg
        assert.equal(commandLine.hasOption(opt), has);
        checkHandler(optDep, handler, opt);

        // test OptionGroup arg
        assert.equal(commandLine.hasOptionGroup(optionGroup), hasGrp);
        checkHandler(grpDep, handler, grpOpt);

        // test other group arg
        assert.equal(commandLine.hasOptionGroup(otherGroup), false);
        checkHandler(false, handler, grpOpt);

        // test null group arg
        assert.equal(commandLine.hasOptionGroup(nullGroup), false);
        checkHandler(false, handler, grpOpt);

        // test not an option
        assert.equal(commandLine.hasOptionByName('Nope'), false);
        checkHandler(false, handler, opt);
    });
}

for (const [args, opt, optionGroup, optDep, has, grpDep, hasGrp] of createHasOptionParameters()) {
    test(`testHasOptionNoDeprecationHandler: ${JSON.stringify(args)}, ${opt.getOpt()}`, () => {
        const options = new Options().addOptionGroup(optionGroup);
        const baos = byteArrayStream();
        const commandLine = defaultParserBuilder().get().parse(options, args);
        const restore = captureSystemOut(baos);
        try {
            // test char option arg
            assert.equal(commandLine.hasOptionChar(asChar(opt)), has);
            assertWritten(optDep, baos);

            // test short option arg
            assert.equal(commandLine.hasOptionByName(opt.getOpt()), has);
            assertWritten(optDep, baos);

            // test long option arg
            assert.equal(commandLine.hasOptionByName(opt.getLongOpt()), has);
            assertWritten(optDep, baos);

            // test Option arg
            assert.equal(commandLine.hasOption(opt), has);
            assertWritten(optDep, baos);

            // test OptionGroup arg
            assert.equal(commandLine.hasOptionGroup(optionGroup), hasGrp);
            assertWritten(grpDep, baos);

            // test not an option
            assert.equal(commandLine.hasOptionByName('Nope'), false);
            assertWritten(false, baos);
        } finally {
            restore();
        }
    });

    test(`testHasOptionNullDeprecationHandler: ${JSON.stringify(args)}, ${opt.getOpt()}`, () => {
        const options = new Options().addOptionGroup(optionGroup);
        const baos = byteArrayStream();
        const commandLine = defaultParserBuilder().setDeprecatedHandler(null).get().parse(options, args);
        const restore = captureSystemOut(baos);
        try {
            // test char option arg
            assert.equal(commandLine.hasOptionChar(asChar(opt)), has);
            assertWritten(false, baos);

            // test short option arg
            assert.equal(commandLine.hasOptionByName(opt.getOpt()), has);
            assertWritten(false, baos);

            // test long option arg
            assert.equal(commandLine.hasOptionByName(opt.getLongOpt()), has);
            assertWritten(false, baos);

            // test Option arg
            assert.equal(commandLine.hasOption(opt), has);
            assertWritten(false, baos);

            // test OptionGroup arg
            assert.equal(commandLine.hasOptionGroup(optionGroup), hasGrp);
            assertWritten(false, baos);

            // test not an option
            assert.equal(commandLine.hasOptionByName('Nope'), false);
            assertWritten(false, baos);
        } finally {
            restore();
        }
    });
}

/**
 * verifies that the deprecation message has been written once or not at all.
 * @param {boolean} optDep true if the deprecation should have been logged.
 * @param {Object} baos the stream System.out was replaced with.
 */
function assertWritten(optDep, baos) {
    if (optDep) {
        assert.equal(baos.toString().trim(), "Option 'T''tee': Deprecated");
    } else {
        assert.equal(baos.toString(), '');
    }
    baos.reset();
}

for (const [args, opt, optionGroup, optDep, optValue, grpDep, grpValue] of
    createOptionValueParameters()) {
    test(`testNoDeprecationHandler: ${JSON.stringify(args)}, ${opt.getOpt()}`, () => {
        const options = new Options().addOptionGroup(optionGroup);
        const commandLine = defaultParserBuilder().get().parse(options, args);
        const thinger = () => 'thing';
        const nullSupplier = null;
        const baos = byteArrayStream();
        const restore = captureSystemOut(baos);
        try {
            const { otherGroup, nullGroup } = testGroups();

            // test char option
            assert.equal(commandLine.getOptionValueChar(asChar(opt)), optValue);
            assertWritten(optDep, baos);

            assert.equal(commandLine.getOptionValueCharDefault(asChar(opt), 'thing'),
                optValue === null ? 'thing' : optValue);
            assertWritten(optDep, baos);

            assert.equal(commandLine.getOptionValueCharSupplier(asChar(opt), thinger),
                optValue === null ? 'thing' : optValue);
            assertWritten(optDep, baos);

            assert.equal(commandLine.getOptionValueCharSupplier(asChar(opt), nullSupplier), optValue);
            assertWritten(optDep, baos);

            // test short option arg
            assert.equal(commandLine.getOptionValueByName(opt.getOpt()), optValue);
            assertWritten(optDep, baos);

            assert.equal(commandLine.getOptionValueByNameDefault(opt.getOpt(), 'thing'),
                optValue === null ? 'thing' : optValue);
            assertWritten(optDep, baos);

            assert.equal(commandLine.getOptionValueByNameSupplier(opt.getOpt(), thinger),
                optValue === null ? 'thing' : optValue);
            assertWritten(optDep, baos);

            assert.equal(commandLine.getOptionValueByNameSupplier(opt.getOpt(), nullSupplier), optValue);
            assertWritten(optDep, baos);

            // test long option arg
            assert.equal(commandLine.getOptionValueByName(opt.getLongOpt()), optValue);
            assertWritten(optDep, baos);

            assert.equal(commandLine.getOptionValueByNameDefault(opt.getLongOpt(), 'thing'),
                optValue === null ? 'thing' : optValue);
            assertWritten(optDep, baos);

            assert.equal(commandLine.getOptionValueByNameSupplier(opt.getLongOpt(), thinger),
                optValue === null ? 'thing' : optValue);
            assertWritten(optDep, baos);

            assert.equal(commandLine.getOptionValueByNameSupplier(opt.getLongOpt(), nullSupplier), optValue);
            assertWritten(optDep, baos);

            // test Option arg
            assert.equal(commandLine.getOptionValue(opt), optValue);
            assertWritten(optDep, baos);

            assert.equal(commandLine.getOptionValueDefault(opt, 'thing'),
                optValue === null ? 'thing' : optValue);
            assertWritten(optDep, baos);

            assert.equal(commandLine.getOptionValueSupplier(opt, thinger),
                optValue === null ? 'thing' : optValue);
            assertWritten(optDep, baos);

            assert.equal(commandLine.getOptionValueSupplier(opt, nullSupplier), optValue);
            assertWritten(optDep, baos);

            // test optionGroup  arg
            assert.equal(commandLine.getOptionValueOfGroup(optionGroup), grpValue);
            assertWritten(grpDep, baos);

            assert.equal(commandLine.getOptionValueOfGroupDefault(optionGroup, 'thing'),
                grpValue === null ? 'thing' : grpValue);
            assertWritten(grpDep, baos);

            assert.equal(commandLine.getOptionValueOfGroupSupplier(optionGroup, thinger),
                grpValue === null ? 'thing' : grpValue);
            assertWritten(grpDep, baos);

            assert.equal(commandLine.getOptionValueOfGroupSupplier(optionGroup, nullSupplier), grpValue);
            assertWritten(grpDep, baos);

            // test other group arg
            assert.equal(commandLine.getOptionValueOfGroup(otherGroup), null);
            assertWritten(false, baos);

            assert.equal(commandLine.getOptionValueOfGroupDefault(otherGroup, 'thing'), 'thing');
            assertWritten(false, baos);

            assert.equal(commandLine.getOptionValueOfGroupSupplier(otherGroup, thinger), 'thing');
            assertWritten(false, baos);

            assert.equal(commandLine.getOptionValueOfGroupSupplier(otherGroup, nullSupplier), null);
            assertWritten(false, baos);

            // test null Group arg
            assert.equal(commandLine.getOptionValueOfGroup(nullGroup), null);
            assertWritten(false, baos);

            assert.equal(commandLine.getOptionValueOfGroupDefault(nullGroup, 'thing'), 'thing');
            assertWritten(false, baos);

            assert.equal(commandLine.getOptionValueOfGroupSupplier(nullGroup, thinger), 'thing');
            assertWritten(false, baos);

            assert.equal(commandLine.getOptionValueOfGroupSupplier(nullGroup, nullSupplier), null);
            assertWritten(false, baos);

            // test not an option
            assert.equal(commandLine.getOptionValueByName('Nope'), null);
            assertWritten(false, baos);

            assert.equal(commandLine.getOptionValueByNameDefault('Nope', 'thing'), 'thing');
            assertWritten(false, baos);

            assert.equal(commandLine.getOptionValueByNameSupplier('Nope', thinger), 'thing');
            assertWritten(false, baos);

            assert.equal(commandLine.getOptionValueByNameSupplier('Nope', nullSupplier), null);
            assertWritten(false, baos);
        } finally {
            restore();
        }
    });
}

test('testNullOption', () => {
    const options = new Options();
    const optI = Option.builder('i').hasArg().type(CLASS_NUMBER).get();
    const optF = Option.builder('f').hasArg().get();
    options.addOption(optI);
    options.addOption(optF);
    const parser = new DefaultParser();
    const cmd = parser.parse(options, ['-i', '123', '-f', 'foo']);
    assert.equal(cmd.getOptionValue(null), null);
    assert.equal(cmd.getParsedOptionValue(null), null);
    assert.equal(cmd.getOptionValueOfGroup(null), null);
    assert.equal(cmd.getParsedOptionValueOfGroup(null), null);
});
