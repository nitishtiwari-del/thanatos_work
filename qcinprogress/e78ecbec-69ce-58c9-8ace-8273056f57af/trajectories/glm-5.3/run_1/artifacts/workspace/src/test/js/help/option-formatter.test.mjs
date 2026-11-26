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
 * The tests of the OptionFormatter of the help package, ported from
 * help/OptionFormatterTest.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { Option, OptionFormatter, SIMPLE_DEPRECATED_FORMAT, COMPLEX_DEPRECATED_FORMAT,
    optionFormatterBuilder, optionFormatterFrom, deprecatedAttributesBuilder } from '../../../main/js/index.js';
import { IllegalStateException } from '../../../main/js/java/errors.js';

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

/** The deprecated attributes the original's parameterized test formats. */
function deprecatedAttributesData() {
    const cases = [];

    const daBuilder = deprecatedAttributesBuilder();
    cases.push([daBuilder.get(), '[Deprecated]']);

    daBuilder.setSince('now');
    cases.push([daBuilder.get(), '[Deprecated since now]']);

    daBuilder.setForRemoval(true);
    cases.push([daBuilder.get(), '[Deprecated for removal since now]']);

    daBuilder.setSince(null);
    cases.push([daBuilder.get(), '[Deprecated for removal]']);

    daBuilder.setForRemoval(false);
    daBuilder.setDescription('Use something else');
    cases.push([daBuilder.get(), '[Deprecated. Use something else]']);

    daBuilder.setForRemoval(true);
    cases.push([daBuilder.get(), '[Deprecated for removal. Use something else]']);

    daBuilder.setForRemoval(false);
    daBuilder.setSince('then');
    cases.push([daBuilder.get(), '[Deprecated since then. Use something else]']);

    daBuilder.setForRemoval(true);
    cases.push([daBuilder.get(), '[Deprecated for removal since then. Use something else]']);

    return cases;
}

/**
 * Asserts the two formatters format the same way, the original's helper.
 */
function assertEquivalent(formatter, formatter2) {
    assert.equal(formatter.toSyntaxOption(), formatter2.toSyntaxOption());
    assert.equal(formatter.toSyntaxOptionWithRequired(true), formatter2.toSyntaxOptionWithRequired(true));
    assert.equal(formatter.toSyntaxOptionWithRequired(false), formatter2.toSyntaxOptionWithRequired(false));
    assert.equal(formatter.getOpt(), formatter2.getOpt());
    assert.equal(formatter.getLongOpt(), formatter2.getLongOpt());
    assert.equal(formatter.getBothOpt(), formatter2.getBothOpt());
    assert.equal(formatter.getDescription(), formatter2.getDescription());
    assert.equal(formatter.getArgName(), formatter2.getArgName());
    assert.equal(formatter.toOptional('foo'), formatter2.toOptional('foo'));
}

test('testAsOptional', () => {
    let underTest;
    const option = Option.builder().option('o').longOpt('opt').hasArg().get();

    underTest = optionFormatterFrom(option);
    assert.equal(underTest.toOptional('what'), '[what]');
    assert.equal(underTest.toOptional(''), '', 'enpty string should return empty string');
    assert.equal(underTest.toOptional(null), '', 'null should return empty string');

    underTest = optionFormatterBuilder().setOptionalDelimiters('-> ', ' <-').build(option);
    assert.equal(underTest.toOptional('what'), '-> what <-');
});

test('testAsSyntaxOption', () => {
    let underTest;

    let option = Option.builder().option('o').longOpt('opt').hasArg().get();
    underTest = optionFormatterFrom(option);
    assert.equal(underTest.toSyntaxOption(), '[-o <arg>]', 'optional arg failed');

    option = Option.builder().option('o').longOpt('opt').hasArg().argName('other').get();
    underTest = optionFormatterFrom(option);
    assert.equal(underTest.toSyntaxOption(), '[-o <other>]', "optional 'other' arg failed");

    option = Option.builder().option('o').longOpt('opt').hasArg().required().argName('other').get();
    underTest = optionFormatterFrom(option);
    assert.equal(underTest.toSyntaxOption(), '-o <other>', "required 'other' arg failed");

    option = Option.builder().option('o').longOpt('opt').required().argName('other').get();
    underTest = optionFormatterFrom(option);
    assert.equal(underTest.toSyntaxOption(), '-o', 'required no arg failed');

    option = Option.builder().option('o').argName('other').get();
    underTest = optionFormatterFrom(option);
    assert.equal(underTest.toSyntaxOption(), '[-o]', 'optional no arg arg failed');

    option = Option.builder().longOpt('opt').hasArg().argName('other').get();
    underTest = optionFormatterFrom(option);
    assert.equal(underTest.toSyntaxOption(), '[--opt <other>]', "optional longOpt 'other' arg failed");

    option = Option.builder().longOpt('opt').required().hasArg().argName('other').get();
    underTest = optionFormatterFrom(option);
    assert.equal(underTest.toSyntaxOption(), '--opt <other>', "required longOpt 'other' arg failed");

    option = Option.builder().option('ot').longOpt('opt').hasArg().get();
    underTest = optionFormatterFrom(option);
    assert.equal(underTest.toSyntaxOption(), '[-ot <arg>]', 'optional multi char opt arg failed');
});

test('testCli343Part1', () => {
    assertThrows(() => Option.builder().required(false).build(), IllegalStateException);
    assertThrows(() => Option.builder().required(false).get(), IllegalStateException);
});

test('testCli343Part2', () => {
    assertThrows(() => Option.builder().desc('description').build(), IllegalStateException);
    assertThrows(() => Option.builder().desc('description').get(), IllegalStateException);
});

deprecatedAttributesData().forEach(([da, expected], index) => {
    test(`testComplexDeprecationFormat: ${index}`, () => {
        const builder = Option.builder('o').deprecated(da);
        const builderWithDesc = Option.builder('o').desc('The description').deprecated(da);

        assert.equal(COMPLEX_DEPRECATED_FORMAT(builder.get()), expected);
        assert.equal(COMPLEX_DEPRECATED_FORMAT(builderWithDesc.get()), `${expected} The description`);
    });
});

test('testCopyConstructor', () => {
    const depFunc = (o) => 'Ooo Deprecated';
    const fmtFunc = (o, b) => 'Yep, it worked';
    const builder = optionFormatterBuilder()
        .setLongOptPrefix('l')
        .setOptPrefix('s')
        .setArgumentNameDelimiters('{', '}')
        .setDefaultArgName('Some Argument')
        .setOptSeparator(' and ')
        .setOptionalDelimiters('?>', '<?')
        .setSyntaxFormatFunction(fmtFunc)
        .setDeprecatedFormatFunction(depFunc);

    let option = Option.builder('o').longOpt('opt').get();

    let formatter = builder.build(option);
    let builder2 = new OptionFormatter.Builder(formatter);
    assertEquivalent(formatter, builder2.build(option));

    option = Option.builder('o').longOpt('opt').deprecated().required().get();
    formatter = builder.build(option);
    builder2 = new OptionFormatter.Builder(formatter);
    assertEquivalent(formatter, builder2.build(option));
});

test('testDefaultSyntaxFormat', () => {
    let option = Option.builder().option('o').longOpt('opt').hasArg().get();
    let formatter = optionFormatterFrom(option);
    assert.equal(formatter.toSyntaxOption(), '[-o <arg>]');
    assert.equal(formatter.toSyntaxOptionWithRequired(true), '-o <arg>');

    option = Option.builder().option('o').longOpt('opt').hasArg().required().get();
    formatter = optionFormatterFrom(option);
    assert.equal(formatter.toSyntaxOption(), '-o <arg>');
    assert.equal(formatter.toSyntaxOptionWithRequired(false), '[-o <arg>]');
});

test('testGetBothOpt', () => {
    let underTest;

    let option = Option.builder().option('o').longOpt('opt').hasArg().get();
    underTest = optionFormatterFrom(option);
    assert.equal(underTest.getBothOpt(), '-o, --opt');

    option = Option.builder().longOpt('opt').hasArg().get();
    underTest = optionFormatterFrom(option);
    assert.equal(underTest.getBothOpt(), '--opt');

    option = Option.builder().option('o').hasArg().get();
    underTest = optionFormatterFrom(option);
    assert.equal(underTest.getBothOpt(), '-o');
});

test('testGetDescription', () => {
    const normalOption = Option.builder().option('o').longOpt('one').hasArg().desc('The description').get();

    const deprecatedOption = Option.builder().option('o').longOpt('one').hasArg().desc('The description')
        .deprecated().get();

    const deprecatedOptionWithAttributes = Option.builder().option('o').longOpt('one').hasArg()
        .desc('The description')
        .deprecated(deprecatedAttributesBuilder().setForRemoval(true).setSince('now')
            .setDescription('Use something else').get()).get();

    assert.equal(optionFormatterFrom(normalOption).getDescription(), 'The description', 'normal option failure');
    assert.equal(optionFormatterFrom(deprecatedOption).getDescription(), 'The description',
        'deprecated option failure');
    assert.equal(optionFormatterFrom(deprecatedOptionWithAttributes).getDescription(), 'The description',
        'complex deprecated option failure');

    let builder = optionFormatterBuilder().setDeprecatedFormatFunction(SIMPLE_DEPRECATED_FORMAT);

    assert.equal(builder.build(normalOption).getDescription(), 'The description', 'normal option failure');
    assert.equal(builder.build(deprecatedOption).getDescription(), '[Deprecated] The description',
        'deprecated option failure');
    assert.equal(builder.build(deprecatedOptionWithAttributes).getDescription(), '[Deprecated] The description',
        'complex deprecated option failure');

    builder = optionFormatterBuilder().setDeprecatedFormatFunction(COMPLEX_DEPRECATED_FORMAT);

    assert.equal(builder.build(normalOption).getDescription(), 'The description', 'normal option failure');
    assert.equal(builder.build(deprecatedOption).getDescription(), '[Deprecated] The description',
        'deprecated option failure');
    assert.equal(builder.build(deprecatedOptionWithAttributes).getDescription(),
        '[Deprecated for removal since now. Use something else] The description',
        'complex deprecated option failure');
});

test('testSetArgumentNameDelimiters', () => {
    const option = Option.builder().option('o').longOpt('opt').hasArg().get();
    let builder = optionFormatterBuilder().setArgumentNameDelimiters('with argument named ', '.');
    assert.equal(builder.build(option).getArgName(), 'with argument named arg.');

    builder = optionFormatterBuilder().setArgumentNameDelimiters(null, '');
    assert.equal(builder.build(option).getArgName(), 'arg');

    builder = optionFormatterBuilder().setArgumentNameDelimiters('', null);
    assert.equal(builder.build(option).getArgName(), 'arg');
});

test('testSetDefaultArgName', () => {
    const option = Option.builder().option('o').longOpt('opt').hasArg().get();
    let builder = optionFormatterBuilder().setDefaultArgName('foo');
    assert.equal(builder.build(option).getArgName(), '<foo>');

    builder = optionFormatterBuilder().setDefaultArgName('');
    assert.equal(builder.build(option).getArgName(), '<arg>');

    builder = optionFormatterBuilder().setDefaultArgName(null);
    assert.equal(builder.build(option).getArgName(), '<arg>');
});

test('testSetLongOptPrefix', () => {
    const option = Option.builder().option('o').longOpt('opt').hasArg().get();
    let builder = optionFormatterBuilder().setLongOptPrefix('fo');
    assert.equal(builder.build(option).getLongOpt(), 'foopt');

    builder = optionFormatterBuilder().setLongOptPrefix('');
    assert.equal(builder.build(option).getLongOpt(), 'opt');

    builder = optionFormatterBuilder().setLongOptPrefix(null);
    assert.equal(builder.build(option).getLongOpt(), 'opt');
});

test('testSetOptArgumentSeparator', () => {
    const option = Option.builder().option('o').longOpt('opt').hasArg().get();
    let builder = optionFormatterBuilder().setOptArgSeparator(' with argument named ');
    assert.equal(builder.build(option).toSyntaxOption(), '[-o with argument named <arg>]');

    builder = optionFormatterBuilder().setOptArgSeparator(null);
    assert.equal(builder.build(option).toSyntaxOption(), '[-o<arg>]');

    builder = optionFormatterBuilder().setOptArgSeparator('=');
    assert.equal(builder.build(option).toSyntaxOption(), '[-o=<arg>]');
});

test('testSetOptSeparator', () => {
    const option = Option.builder().option('o').longOpt('opt').hasArg().get();
    let builder = optionFormatterBuilder().setOptSeparator(' and ');
    assert.equal(builder.build(option).getBothOpt(), '-o and --opt');

    builder = optionFormatterBuilder().setOptSeparator('');
    assert.equal(builder.build(option).getBothOpt(), '-o--opt', 'Empty string should return default');

    builder = optionFormatterBuilder().setOptSeparator(null);
    assert.equal(builder.build(option).getBothOpt(), '-o--opt', 'null string should return default');
});

test('testSetSyntaxFormatFunction', () => {
    const func = (o, b) => 'Yep, it worked';
    const option = Option.builder().option('o').longOpt('opt').hasArg().get();

    let builder = optionFormatterBuilder().setSyntaxFormatFunction(func);
    assert.equal(builder.build(option).toSyntaxOption(), 'Yep, it worked');

    builder = optionFormatterBuilder().setSyntaxFormatFunction(null);
    assert.equal(builder.build(option).toSyntaxOption(), '[-o <arg>]');
});
