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
 * The tests of the HelpFormatter of the help package, ported from
 * help/HelpFormatterTest. The original's XHTML test lives with the
 * XhtmlHelpAppendable it exercises, in the example package.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { NewHelpFormatter, helpFormatterBuilder, optionFormatterBuilder, TextHelpAppendable, Option,
    OptionGroup, Options, DEFAULT_COMPARATOR, DEFAULT_SYNTAX_PREFIX } from '../../../main/js/index.js';
import { JStringBuilder } from '../../../main/js/java/strings.js';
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

/**
 * Reads the lines the original's IOUtils.readLines gives: the text split at
 * its line breaks, without the empty part a text ending in a line break has.
 * @param {string} text the text
 * @returns {string[]} the lines
 */
function readLines(text) {
    const lines = text.split('\n');
    if (lines.length > 0 && lines[lines.length - 1] === '') {
        lines.pop();
    }
    return lines;
}

/** A formatter that writes to a fresh builder, with the builder and the appendable. */
function setUp() {
    const sb = new JStringBuilder();
    const serializer = new TextHelpAppendable(sb);
    const formatter = helpFormatterBuilder().setHelpAppendable(serializer).get();
    return { sb, serializer, formatter };
}

/** The option groups of the original's getTestGroups(). */
function getTestGroups() {
    return new Options()
        .addOptionGroup(new OptionGroup()
            .addOption(Option.builder('1').longOpt('one').hasArg().desc('English one').get())
            .addOption(Option.builder().longOpt('aon').hasArg().desc('Irish one').get())
            .addOption(Option.builder().longOpt('uno').hasArg().desc('Spanish one').get()))
        .addOptionGroup(new OptionGroup()
            .addOption(Option.builder().longOpt('two').hasArg().desc('English two').get())
            .addOption(Option.builder().longOpt('dó').hasArg().desc('Irish twp').get())
            .addOption(Option.builder().longOpt('dos').hasArg().desc('Spanish two').get()))
        .addOptionGroup(new OptionGroup()
            .addOption(Option.builder().longOpt('three').hasArg().desc('English three').get())
            .addOption(Option.builder().longOpt('trí').hasArg().desc('Irish three').get())
            .addOption(Option.builder().longOpt('tres').hasArg().desc('Spanish three').get()));
}

test('testDefault', () => {
    const { formatter, serializer } = setUp();
    assert.equal(formatter.getSerializer(), serializer,
        'Unexpected helpAppendable tests may fail unexpectedly');
    assert.equal(formatter.getComparator(), DEFAULT_COMPARATOR,
        'Unexpected comparator tests may fail unexpectedly');
    assert.equal(formatter.getSyntaxPrefix(), DEFAULT_SYNTAX_PREFIX,
        'Unexpected syntax prefix tests may fail unexpectedly');
});

test('testPrintHelp', () => {
    const { sb, serializer } = setUp();
    let formatter = helpFormatterBuilder().setHelpAppendable(serializer).get();

    const options = new Options()
        .addOption(Option.builder('a').since('1853').hasArg().desc('aaaa aaaa aaaa aaaa aaaa').get());

    let expected = [
        ' usage:  commandSyntax [-a <arg>]',
        '',
        ' header',
        '',
        ' Options      Since           Description       ',
        ' -a <arg>     1853      aaaa aaaa aaaa aaaa aaaa',
        '',
        ' footer',
        ''
    ];

    formatter.printHelpOptions('commandSyntax', 'header', options, 'footer', true);
    assert.deepEqual(readLines(sb.toString()), expected);

    formatter = helpFormatterBuilder().setShowSince(false).setHelpAppendable(serializer).get();
    expected = [
        ' usage:  commandSyntax [-a <arg>]',
        '',
        ' header',
        '',
        ' Options            Description       ',
        ' -a <arg>     aaaa aaaa aaaa aaaa aaaa',
        '',
        ' footer',
        ''
    ];

    sb.setLength(0);
    formatter.printHelpOptions('commandSyntax', 'header', options, 'footer', true);
    assert.deepEqual(readLines(sb.toString()), expected);

    sb.setLength(0);
    formatter.printHelpOptions('commandSyntax', 'header', options, 'footer', false);
    expected[0] = ' usage:  commandSyntax';
    assert.deepEqual(readLines(sb.toString()), expected);

    sb.setLength(0);
    formatter.printHelpOptions('commandSyntax', '', options, 'footer', false);
    expected.splice(2, 2);
    assert.deepEqual(readLines(sb.toString()), expected);

    sb.setLength(0);
    formatter.printHelpOptions('commandSyntax', null, options, 'footer', false);
    assert.deepEqual(readLines(sb.toString()), expected);

    sb.setLength(0);
    formatter.printHelpOptions('commandSyntax', null, options, '', false);
    expected.splice(4, 2);
    assert.deepEqual(readLines(sb.toString()), expected);

    sb.setLength(0);
    formatter.printHelpOptions('commandSyntax', null, options, null, false);
    assert.deepEqual(readLines(sb.toString()), expected);

    sb.setLength(0);
    const fHelp = formatter;
    assertThrows(() => fHelp.printHelpOptions('', 'header', options, 'footer', true), IllegalArgumentException);
    assert.equal(sb.length(), 0, 'Should not write to output');
    assertThrows(() => fHelp.printHelpOptions(null, 'header', options, 'footer', true), IllegalArgumentException);
    assert.equal(sb.length(), 0, 'Should not write to output');
});

/**
 * Tests example from the mailing list that caused an infinite loop.
 *
 * @see https://issues.apache.org/jira/browse/CLI-351 Multiple traililng BREAK_CHAR_SET
 *      characters cause infinite loop in HelpFormatter
 */
test('testPrintHelpHeader', () => {
    // the original prints these to the system output; the port writes it to
    // the same place, so the two prints only need to finish
    helpFormatterBuilder().get().printHelpIterable('CL syntax', 'Header', [], 'Footer', true);
    helpFormatterBuilder().get().printHelpIterable('CL syntax', 'Header\n\n', // This makes printHelp enter into an infinite loop
        [], 'Footer', true);
});

test('testPrintHelpWithIterableOptions', () => {
    const { sb, serializer } = setUp();
    let formatter = helpFormatterBuilder().setHelpAppendable(serializer).get();

    const options = [Option.builder('a').since('1853').hasArg().desc('aaaa aaaa aaaa aaaa aaaa').build()];

    let expected = [
        ' usage:  commandSyntax [-a <arg>]',
        '',
        ' header',
        '',
        ' Options      Since           Description       ',
        ' -a <arg>     1853      aaaa aaaa aaaa aaaa aaaa',
        '',
        ' footer',
        ''
    ];

    formatter.printHelpIterable('commandSyntax', 'header', options, 'footer', true);
    assert.deepEqual(readLines(sb.toString()), expected);

    formatter = helpFormatterBuilder().setShowSince(false).setHelpAppendable(serializer).get();
    expected = [
        ' usage:  commandSyntax [-a <arg>]',
        '',
        ' header',
        '',
        ' Options            Description       ',
        ' -a <arg>     aaaa aaaa aaaa aaaa aaaa',
        '',
        ' footer',
        ''
    ];

    sb.setLength(0);
    formatter.printHelpIterable('commandSyntax', 'header', options, 'footer', true);
    assert.deepEqual(readLines(sb.toString()), expected);

    sb.setLength(0);
    formatter.printHelpIterable('commandSyntax', 'header', options, 'footer', false);
    expected[0] = ' usage:  commandSyntax';
    assert.deepEqual(readLines(sb.toString()), expected);

    sb.setLength(0);
    formatter.printHelpIterable('commandSyntax', '', options, 'footer', false);
    expected.splice(2, 2);
    assert.deepEqual(readLines(sb.toString()), expected);

    sb.setLength(0);
    formatter.printHelpIterable('commandSyntax', null, options, 'footer', false);
    assert.deepEqual(readLines(sb.toString()), expected);

    sb.setLength(0);
    formatter.printHelpIterable('commandSyntax', null, options, '', false);
    expected.splice(4, 2);
    assert.deepEqual(readLines(sb.toString()), expected);

    sb.setLength(0);
    formatter.printHelpIterable('commandSyntax', null, options, null, false);
    assert.deepEqual(readLines(sb.toString()), expected);

    sb.setLength(0);
    const fHelp = formatter;
    assertThrows(() => fHelp.printHelpIterable('', 'header', options, 'footer', true), IllegalArgumentException);
    assert.equal(sb.length(), 0, 'Should not write to output');
    assertThrows(() => fHelp.printHelpIterable(null, 'header', options, 'footer', true), IllegalArgumentException);
    assert.equal(sb.length(), 0, 'Should not write to output');
});

test('testPrintOptions', () => {
    const { sb, serializer } = setUp();
    const formatter = helpFormatterBuilder().setHelpAppendable(serializer).setShowSince(false).get();

    // help format default column styles
    // col options description helpAppendable
    // styl FIXED VARIABLE VARIABLE
    // LPad 0 5 1
    // indent 1 1 3
    //
    // default helpAppendable

    let expected = [
        ' Options           Description       ',
        ' -a          aaaa aaaa aaaa aaaa aaaa',
        ''
    ];

    const options = new Options().addOption('a', false, 'aaaa aaaa aaaa aaaa aaaa');

    formatter.printOptions(options);
    assert.deepEqual(readLines(sb.toString()), expected);

    sb.setLength(0);
    serializer.setMaxWidth(30);
    expected = [
        ' Options        Description    ',
        ' -a          aaaa aaaa aaaa    ',
        '              aaaa aaaa        ',
        ''
    ];
    formatter.printOptions(options);
    const actual = readLines(sb.toString());
    assert.equal(actual[0].length, 31);
    assert.deepEqual(actual, expected);

    sb.setLength(0);
    serializer.setLeftPad(5);
    expected = [
        '     Options        Description    ',
        '     -a          aaaa aaaa aaaa    ',
        '                  aaaa aaaa        ',
        ''
    ];
    formatter.printOptions(options);
    assert.deepEqual(readLines(sb.toString()), expected);
});

test('testSetOptionFormatBuilderTest', () => {
    const underTest = helpFormatterBuilder();
    const ofBuilder = optionFormatterBuilder().setOptPrefix('Just Another ');
    underTest.setOptionFormatBuilder(ofBuilder);
    const formatter = underTest.get();
    const oFormatter = formatter.getOptionFormatter(Option.builder('thing').get());
    assert.equal(oFormatter.getOpt(), 'Just Another thing');
});

test('testSetOptionGroupSeparatorTest', () => {
    const underTest = helpFormatterBuilder().setOptionGroupSeparator(' and ');
    const formatter = underTest.get();
    const result = formatter.toSyntaxOptionsOfGroup(new OptionGroup()
        .addOption(Option.builder('this').get())
        .addOption(Option.builder('that').get()));
    assert.ok(result.includes('-that and -this'));
});

test('testSortOptionGroupsTest', () => {
    const options = getTestGroups();
    const optList = [...options.getOptions()];
    const underTest = helpFormatterBuilder().get();
    const expected = [
        optList[0], // because 1 sorts before all long values
        optList[1],
        optList[5],
        optList[4],
        optList[6],
        optList[8],
        optList[7],
        optList[3],
        optList[2]
    ];
    assert.deepEqual(underTest.sort(options), expected);
});

test('testSortOptionsTest', () => {
    const options = new Options()
        .addOption(Option.builder('a').longOpt('optA').hasArg().desc('The description of A').get())
        .addOption(Option.builder('b').longOpt('BOpt').hasArg().desc('B description').get())
        .addOption(Option.builder().longOpt('COpt').hasArg().desc('A COpt description').get());

    let underTest = helpFormatterBuilder().get();
    const expected = [options.getOption('a'), options.getOption('b'), options.getOption('COpt')];

    assert.deepEqual(underTest.sort(options), expected);

    const reversed = [expected[2], expected[1], options.getOption('a')];
    // the original reverses its default comparator
    underTest = helpFormatterBuilder().setComparator((opt1, opt2) => DEFAULT_COMPARATOR(opt2, opt1)).get();
    assert.deepEqual(underTest.sort(options), reversed);

    assert.equal(underTest.sort([]).length, 0, 'empty colleciton should return empty list');
    assert.equal(underTest.sortIterable(null).length, 0, 'null iterable should return empty list');
    assert.equal(underTest.sort(null).length, 0, 'null Options should return empty list');
});

test('testSyntaxPrefix', () => {
    const { sb, formatter } = setUp();
    formatter.setSyntaxPrefix('Something new');
    assert.equal(formatter.getSyntaxPrefix(), 'Something new');
    assert.equal(sb.length(), 0, 'Should not write to output');
});

test('testToArgNameTest', () => {
    const { formatter } = setUp();

    assert.equal(formatter.toArgName('some Arg'), '<some Arg>');
    assert.equal(formatter.toArgName(''), '<>');
    assert.equal(formatter.toArgName(null), '<>');
});

test('testToSyntaxOptionGroupTest', () => {
    const underTest = helpFormatterBuilder().get();
    const optionGroup = new OptionGroup()
        .addOption(Option.builder().option('o').longOpt('one').hasArg().get())
        .addOption(Option.builder().option('t').longOpt('two').hasArg().required().argName('other').get())
        .addOption(Option.builder().option('th').longOpt('three').required().argName('other').get())
        .addOption(Option.builder().option('f').argName('other').get())
        .addOption(Option.builder().longOpt('five').hasArg().argName('other').get())
        .addOption(Option.builder().longOpt('six').required().hasArg().argName('other').get())
        .addOption(Option.builder().option('s').longOpt('sevem').hasArg().get());
    assert.equal(underTest.toSyntaxOptionsOfGroup(optionGroup),
        '[-f | --five <other> | -o <arg> | -s <arg> | --six <other> | -t <other> | -th]');

    optionGroup.setRequired(true);
    assert.equal(underTest.toSyntaxOptionsOfGroup(optionGroup),
        '-f | --five <other> | -o <arg> | -s <arg> | --six <other> | -t <other> | -th');

    assert.equal(underTest.toSyntaxOptionsOfGroup(new OptionGroup()), '', 'empty group should return empty string');
});

test('testToSyntaxOptionIterableTest', () => {
    const underTest = helpFormatterBuilder().get();
    const options = [];

    options.push(Option.builder().option('o').longOpt('one').hasArg().get());
    options.push(Option.builder().option('t').longOpt('two').hasArg().required().argName('other').get());
    options.push(Option.builder().option('th').longOpt('three').required().argName('other').get());
    options.push(Option.builder().option('f').argName('other').get());
    options.push(Option.builder().longOpt('five').hasArg().argName('other').get());
    options.push(Option.builder().longOpt('six').required().hasArg().argName('other').get());
    options.push(Option.builder().option('s').longOpt('sevem').hasArg().get());
    assert.equal(underTest.toSyntaxOptions(options),
        '[-f] [--five <other>] [-o <arg>] [-s <arg>] --six <other> -t <other> -th');
});

test('testToSyntaxOptionOptionsTest', () => {
    const underTest = helpFormatterBuilder().get();
    let options = getTestGroups();
    assert.equal(underTest.toSyntaxOptions(options),
        '[-1 <arg> | --aon <arg> | --uno <arg>] [--dos <arg> | --dó <arg> | --two <arg>]'
        + ' [--three <arg> | --tres <arg> | --trí <arg>]',
    'getTestGroup options failed');

    options = new Options()
        .addOption(Option.builder().option('o').longOpt('one').hasArg().get())
        .addOption(Option.builder().option('t').longOpt('two').hasArg().required().argName('other').get())
        .addOption(Option.builder().option('th').longOpt('three').required().argName('other').get())
        .addOption(Option.builder().option('f').argName('other').get())
        .addOption(Option.builder().longOpt('five').hasArg().argName('other').get())
        .addOption(Option.builder().longOpt('six').required().hasArg().argName('other').get())
        .addOption(Option.builder().option('s').longOpt('seven').hasArg().get());
    assert.equal(underTest.toSyntaxOptions(options),
        '[-f] [--five <other>] [-o <arg>] [-s <arg>] --six <other> -t <other> -th', 'assorted options failed');

    options = new Options()
        .addOption(Option.builder().option('o').longOpt('one').hasArg().get())
        .addOptionGroup(new OptionGroup()
            .addOption(Option.builder().option('t').longOpt('two').hasArg().required().argName('other').get())
            .addOption(Option.builder().option('th').longOpt('three').required().argName('other').get()))
        .addOption(Option.builder().option('f').argName('other').get())
        .addOption(Option.builder().longOpt('five').hasArg().argName('other').get())
        .addOption(Option.builder().longOpt('six').required().hasArg().argName('other').get())
        .addOption(Option.builder().option('s').longOpt('seven').hasArg().get());
    assert.equal(underTest.toSyntaxOptions(options),
        '[-f] [--five <other>] [-o <arg>] [-s <arg>] --six <other> [-t <other> | -th]',
    'option with group failed');

    const group1 = new OptionGroup()
        .addOption(Option.builder().option('t').longOpt('two').hasArg().required().argName('other').get())
        .addOption(Option.builder().option('th').longOpt('three').required().argName('other').get());
    group1.setRequired(true);
    options = new Options()
        .addOption(Option.builder().option('o').longOpt('one').hasArg().get())
        .addOptionGroup(group1)
        .addOption(Option.builder().option('f').argName('other').get())
        .addOption(Option.builder().longOpt('five').hasArg().argName('other').get())
        .addOption(Option.builder().longOpt('six').required().hasArg().argName('other').get())
        .addOption(Option.builder().option('s').longOpt('seven').hasArg().get());
    assert.equal(underTest.toSyntaxOptions(options),
        '[-f] [--five <other>] [-o <arg>] [-s <arg>] --six <other> -t <other> | -th',
    'options with required group failed');
});

test('verifyOptionGroupingOutput', () => {
    // create options and groups
    const o1 = new Option('o1', 'Descr');
    const o2 = new Option('o2', 'Descr');

    const options = new Options();
    options.addOption(o1);
    options.addOption(o2);

    const group = new OptionGroup();
    group.addOption(o1);
    group.addOption(o2);
    options.addOptionGroup(group);

    const output = new JStringBuilder();
    // format options with new formatter
    const newFormatter = helpFormatterBuilder().setShowSince(false)
        .setHelpAppendable(new TextHelpAppendable(output)).get();
    newFormatter.printHelpOptions('Command', null, options, null, true);
    assert.ok(output.toString().includes('[-o1 | -o2]'));
});
