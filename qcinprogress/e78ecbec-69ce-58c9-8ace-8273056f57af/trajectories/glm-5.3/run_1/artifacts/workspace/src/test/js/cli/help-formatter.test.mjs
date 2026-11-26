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
 * The tests of the deprecated HelpFormatter, ported from HelpFormatterTest.
 * The original mocks the protected render methods to throw an IOException;
 * here a subclass throws one instead.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { HelpFormatter, deprecatedHelpFormatterBuilder, getHelpDescription, Option, OptionGroup, Options,
    PrintWriter, StringBuffer, StringWriter, deprecatedAttributesBuilder } from '../../../main/js/index.js';
import { JStringBuilder } from '../../../main/js/java/strings.js';
import { IllegalArgumentException, IOException, UncheckedIOException } from '../../../main/js/java/errors.js';

/** The line separator of the platform, "\n". */
const EOL = '\n';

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

/** A PrintWriter over a fresh StringWriter, with the writer. */
function stringWriter() {
    const out = new StringWriter();
    return { out, pw: new PrintWriter(out) };
}

/**
 * Splits the text the way String.split does in the original: the trailing
 * empty strings the JavaScript split keeps are removed.
 * @param {string} text the text
 * @param {string} separator the separator
 * @returns {string[]} the parts
 */
function javaSplit(text, separator) {
    const parts = text.split(separator);
    while (parts.length > 0 && parts[parts.length - 1] === '') {
        parts.pop();
    }
    return parts;
}

/** The deprecated options the original's parameterized test prints. */
function deprecatedOptionsProvider() {
    const cases = [];
    let option = Option.builder('a').longOpt('aaa').desc('dddd dddd dddd')
        .deprecated(deprecatedAttributesBuilder().setForRemoval(true).setSince('now')
            .setDescription('Why why why').get()).get();

    let hf = deprecatedHelpFormatterBuilder().get();
    cases.push([hf, option, '[Deprecated] dddd dddd dddd']);

    hf = deprecatedHelpFormatterBuilder().setShowDeprecated(false).get();
    cases.push([hf, option, 'dddd dddd dddd']);

    hf = deprecatedHelpFormatterBuilder().setShowDeprecated(true).get();
    cases.push([hf, option, '[Deprecated] dddd dddd dddd']);

    hf = deprecatedHelpFormatterBuilder().setShowDeprecated(
        (o) => `${getHelpDescription(o)} [${o.getDeprecated()}]`).get();
    cases.push([hf, option, 'dddd dddd dddd [Deprecated for removal since now: Why why why]']);

    option = Option.builder('a').longOpt('aaa')
        .deprecated(deprecatedAttributesBuilder().setForRemoval(true).setSince('now')
            .setDescription('Why why why').get()).get();

    hf = deprecatedHelpFormatterBuilder().get();
    cases.push([hf, option, '[Deprecated]']);

    hf = deprecatedHelpFormatterBuilder().setShowDeprecated(false).get();
    cases.push([hf, option, '']);

    hf = deprecatedHelpFormatterBuilder().setShowDeprecated(true).get();
    cases.push([hf, option, '[Deprecated]']);

    hf = deprecatedHelpFormatterBuilder().setShowDeprecated(
        (o) => `${getHelpDescription(o)} [${o.getDeprecated()}]`).get();
    cases.push([hf, option, '[Deprecated for removal since now: Why why why]']);

    return cases;
}

test('testAccessors', () => {
    const formatter = new HelpFormatter();

    formatter.setArgName('argname');
    assert.equal(formatter.getArgName(), 'argname', 'arg name');

    formatter.setDescPadding(3);
    assert.equal(formatter.getDescPadding(), 3, 'desc padding');

    formatter.setLeftPadding(7);
    assert.equal(formatter.getLeftPadding(), 7, 'left padding');

    formatter.setLongOptPrefix('~~');
    assert.equal(formatter.getLongOptPrefix(), '~~', 'long opt prefix');

    formatter.setNewLine('\n');
    assert.equal(formatter.getNewLine(), '\n', 'new line');

    formatter.setOptPrefix('~');
    assert.equal(formatter.getOptPrefix(), '~', 'opt prefix');

    formatter.setSyntaxPrefix('-> ');
    assert.equal(formatter.getSyntaxPrefix(), '-> ', 'syntax prefix');

    formatter.setWidth(80);
    assert.equal(formatter.getWidth(), 80, 'width');
});

test('testAutomaticUsage', () => {
    const hf = new HelpFormatter();
    let expected = 'usage: app [-a]';
    let writer = stringWriter();

    let options = new Options().addOption('a', false, 'aaaa aaaa aaaa aaaa aaaa');
    hf.printUsageWithOptions(writer.pw, 60, 'app', options);
    writer.pw.flush();
    assert.equal(writer.out.toString().trim(), expected, 'simple auto usage');

    expected = 'usage: app [-a] [-b]';
    options = new Options().addOption('a', false, 'aaaa aaaa aaaa aaaa aaaa')
        .addOption('b', false, 'bbb');
    writer = stringWriter();
    hf.printUsageWithOptions(writer.pw, 60, 'app', options);
    writer.pw.flush();
    assert.equal(writer.out.toString().trim(), expected, 'simple auto usage');
});

test('testDefaultArgName', () => {
    const option = Option.builder('f').hasArg().required(true).get();

    const options = new Options();
    options.addOption(option);

    const { out, pw } = stringWriter();

    const formatter = new HelpFormatter();
    formatter.setArgName('argument');
    formatter.printUsageWithOptions(pw, 80, 'app', options);

    assert.equal(out.toString(), `usage: app -f <argument>${EOL}`);
});

for (const width of [-100, -1, 0]) {
    test(`testDeprecatedFindWrapPosZeroWidth: ${width}`, () => {
        const pos = new HelpFormatter().findWrapPos('Hello World', width, 0);
        assert.equal(pos, width);
    });

    test(`testDeprecatedPrintOptionsZeroWidth: ${width}`, () => {
        const options = new Options();
        options.addOption('h', 'help', false, 'Show help');
        const { out, pw } = stringWriter();
        new HelpFormatter().printOptionsPads(pw, width, options, 1, 3);
        const result = out.toString();
        assert.notEqual(result, undefined);
    });
}

test('testFindWrapPos', () => {
    const hf = new HelpFormatter();

    let text = 'This is a test.';
    // text width should be max 8; the wrap position is 7
    assert.equal(hf.findWrapPos(text, 8, 0), 7, 'wrap position');

    // starting from 8 must give -1 - the wrap pos is after end
    assert.equal(hf.findWrapPos(text, 8, 8), -1, 'wrap position 2');

    // words longer than the width are cut
    text = 'aaaa aa';
    assert.equal(hf.findWrapPos(text, 3, 0), 3, 'wrap position 3');

    // last word length is equal to the width
    text = 'aaaaaa aaaaaa';
    assert.equal(hf.findWrapPos(text, 6, 0), 6, 'wrap position 4');
    assert.equal(hf.findWrapPos(text, 6, 7), -1, 'wrap position 4');

    text = 'aaaaaa\n aaaaaa';
    assert.equal(hf.findWrapPos(text, 6, 0), 7, 'wrap position 5');

    text = 'aaaaaa\t aaaaaa';
    assert.equal(hf.findWrapPos(text, 6, 0), 7, 'wrap position 6');
});

test('testHeaderStartingWithLineSeparator0', () => {
    // related to Bugzilla #21215
    const options = new Options();
    const formatter = new HelpFormatter();
    const header = `${EOL}Header`;
    const footer = 'Footer';
    const { out, pw } = stringWriter();
    formatter.printHelpPadsUsage(pw, 80, 'foobar', header, options, 2, 2, footer, true);
    assert.equal(out.toString(), `usage: foobar${EOL}${EOL}Header${EOL}${EOL}Footer${EOL}`);
});

test('testHeaderStartingWithLineSeparator1', () => {
    // related to Bugzilla #21215
    const options = new Options();
    const header = `${EOL}Header`;
    const footer = 'Footer';
    const builder = deprecatedHelpFormatterBuilder();
    let out = new StringWriter();
    builder.setPrintWriter(new PrintWriter(out)).get()
        .printHelpPadsUsage(new PrintWriter(out), 80, 'foobar', header, options, 2, 2, footer, true);
    assert.equal(out.toString(), `usage: foobar${EOL}${EOL}Header${EOL}${EOL}Footer${EOL}`);

    out = new StringWriter();
    builder.setPrintWriter(new PrintWriter(out)).get().printHelpAll('foobar', header, options, footer);
    assert.equal(out.toString(), `usage: foobar${EOL}${EOL}Header${EOL}${EOL}Footer${EOL}`);

    out = new StringWriter();
    builder.setPrintWriter(new PrintWriter(out)).get().printHelpWidth(80, 'foobar', header, options, footer);
    assert.equal(out.toString(), `usage: foobar${EOL}${EOL}Header${EOL}${EOL}Footer${EOL}`);

    out = new StringWriter();
    builder.setPrintWriter(new PrintWriter(out)).get().printHelpAllUsage('foobar', header, options, footer, false);
    assert.equal(out.toString(), `usage: foobar${EOL}${EOL}Header${EOL}${EOL}Footer${EOL}`);

    out = new StringWriter();
    builder.setPrintWriter(new PrintWriter(out)).get().printHelpAllUsage('foobar', header, options, footer, true);
    assert.equal(out.toString(), `usage: foobar${EOL}${EOL}Header${EOL}${EOL}Footer${EOL}`);

    out = new StringWriter();
    builder.setPrintWriter(new PrintWriter(out)).get().printHelpWithUsage('foobar', options, false);
    assert.equal(out.toString(), `usage: foobar${EOL}${EOL}`);
});

test('testHelpWithLongOptSeparator', () => {
    const options = new Options();
    options.addOption('f', true, 'the file');
    options.addOption(Option.builder('s').longOpt('size').desc('the size').hasArg().argName('SIZE').get());
    options.addOption(Option.builder().longOpt('age').desc('the age').hasArg().get());

    const formatter = new HelpFormatter();
    assert.equal(HelpFormatter.DEFAULT_LONG_OPT_SEPARATOR, formatter.getLongOptSeparator());
    formatter.setLongOptSeparator('=');
    assert.equal('=', formatter.getLongOptSeparator());

    const { out, pw } = stringWriter();

    formatter.printHelpPads(pw, 80, 'create', 'header', options, 2, 2, 'footer');

    assert.equal(out.toString(),
        `usage: create${EOL}`
        + `header${EOL}`
        + `     --age=<arg>    the age${EOL}`
        + `  -f <arg>          the file${EOL}`
        + `  -s,--size=<SIZE>  the size${EOL}`
        + `footer${EOL}`);
});

test('testIndentedHeaderAndFooter', () => {
    // related to CLI-207
    const options = new Options();
    const formatter = new HelpFormatter();
    const header = '  Header1\n  Header2';
    const footer = '  Footer1\n  Footer2';
    const { out, pw } = stringWriter();
    formatter.printHelpPadsUsage(pw, 80, 'foobar', header, options, 2, 2, footer, true);
    assert.equal(out.toString(),
        `usage: foobar${EOL}`
        + `  Header1${EOL}`
        + `  Header2${EOL}`
        + `${EOL}`
        + `  Footer1${EOL}`
        + `  Footer2${EOL}`);
});

test('testOptionWithoutShortFormat', () => {
    // related to Bugzilla #19383 (CLI-67)
    const options = new Options();
    options.addOption(new Option('a', 'aaa', false, 'aaaaaaa'));
    options.addOption(new Option(null, 'bbb', false, 'bbbbbbb'));
    options.addOption(new Option('c', null, false, 'ccccccc'));

    const formatter = new HelpFormatter();
    const { out, pw } = stringWriter();
    formatter.printHelpPadsUsage(pw, 80, 'foobar', '', options, 2, 2, '', true);
    assert.equal(out.toString(),
        `usage: foobar [-a] [--bbb] [-c]${EOL}`
        + `  -a,--aaa  aaaaaaa${EOL}`
        + `     --bbb  bbbbbbb${EOL}`
        + `  -c        ccccccc${EOL}`);
});

test('testOptionWithoutShortFormat2', () => {
    // related to Bugzilla #27635 (CLI-26)
    const help = new Option('h', 'help', false, 'print this message');
    const version = new Option('v', 'version', false, 'print version information');
    const newRun = new Option('n', 'new', false, 'Create NLT cache entries only for new items');
    const trackerRun = new Option('t', 'tracker', false, 'Create NLT cache entries only for tracker items');
    const timeLimit = Option.builder('l').longOpt('limit').hasArg().valueSeparator()
        .desc('Set time limit for execution, in mintues').get();
    const age = Option.builder('a').longOpt('age').hasArg().valueSeparator()
        .desc('Age (in days) of cache item before being recomputed').get();
    const server = Option.builder('s').longOpt('server').hasArg().valueSeparator()
        .desc('The NLT server address').get();
    const numResults = Option.builder('r').longOpt('results').hasArg().valueSeparator()
        .desc('Number of results per item').get();
    const configFile = Option.builder().longOpt('config').hasArg().valueSeparator()
        .desc('Use the specified configuration file').get();

    const mOptions = new Options();
    mOptions.addOption(help);
    mOptions.addOption(version);
    mOptions.addOption(newRun);
    mOptions.addOption(trackerRun);
    mOptions.addOption(timeLimit);
    mOptions.addOption(age);
    mOptions.addOption(server);
    mOptions.addOption(numResults);
    mOptions.addOption(configFile);

    const formatter = new HelpFormatter();
    const { out, pw } = stringWriter();
    formatter.printHelpPadsUsage(pw, 80, 'commandline', 'header', mOptions, 2, 2, 'footer', true);
    assert.equal(out.toString(),
        `usage: commandline [-a <arg>] [--config <arg>] [-h] [-l <arg>] [-n] [-r <arg>]${EOL}`
        + `       [-s <arg>] [-t] [-v]${EOL}`
        + `header${EOL}`
        + `  -a,--age <arg>      Age (in days) of cache item before being recomputed${EOL}`
        + `     --config <arg>   Use the specified configuration file${EOL}`
        + `  -h,--help           print this message${EOL}`
        + `  -l,--limit <arg>    Set time limit for execution, in mintues${EOL}`
        + `  -n,--new            Create NLT cache entries only for new items${EOL}`
        + `  -r,--results <arg>  Number of results per item${EOL}`
        + `  -s,--server <arg>   The NLT server address${EOL}`
        + `  -t,--tracker        Create NLT cache entries only for tracker items${EOL}`
        + `  -v,--version        print version information${EOL}`
        + `footer${EOL}`);
});

for (const [hf, option, expectedTxt] of deprecatedOptionsProvider()) {
    test(`testPrintDeprecatedOptions: ${JSON.stringify(expectedTxt)}`, () => {
        const sb = new StringBuffer();

        const leftPad = 1;
        const descPad = 3;
        const lpad = hf.createPadding(leftPad);
        const dpad = hf.createPadding(descPad);
        let expected = `${lpad}-a,--aaa`;

        const options = new Options().addOption(option);
        if (expectedTxt.length > 0) {
            expected += dpad + expectedTxt;
        }
        hf.renderOptions(sb, 160, options, leftPad, descPad);
        assert.equal(sb.toString(), expected);
    });
}

test('testPrintHelpNewlineFooter', () => {
    const formatter = new HelpFormatter();
    const { out, pw } = stringWriter();

    const options = new Options();
    options.addOption('a', 'b');

    formatter.printHelpPads(pw, 80, `test${EOL}`, `header${EOL}`, options, 0, 0, EOL);
    const expected = `usage: test${EOL}header${EOL}-ab${EOL}${EOL}`;
    pw.flush();
    assert.equal(out.toString(), expected, 'footer newline');
});

test('testPrintHelpNewlineHeader', () => {
    const formatter = new HelpFormatter();
    const { out, pw } = stringWriter();

    const options = new Options();
    options.addOption('a', 'b');

    formatter.printHelpPads(pw, 80, `test${EOL}`, EOL, options, 0, 0, `footer${EOL}`);
    const expected = `usage: test${EOL}${EOL}-ab${EOL}footer${EOL}`;
    pw.flush();
    assert.equal(out.toString(), expected, 'header newline');
});

test('testPrintHelpWithEmptySyntax', () => {
    const formatter = new HelpFormatter();
    assertThrows(() => formatter.printHelp(null, new Options()), IllegalArgumentException,
        'null command line syntax should be rejected');
    assertThrows(() => formatter.printHelpWithUsage(null, new Options(), true), IllegalArgumentException,
        'null command line syntax should be rejected');
    assertThrows(() => formatter.printHelpWithUsage(null, new Options(), false), IllegalArgumentException,
        'null command line syntax should be rejected');
    assertThrows(() => formatter.printHelpWithUsage('', new Options(), true), IllegalArgumentException,
        'null command line syntax should be rejected');
    assertThrows(() => formatter.printHelpWithUsage('', new Options(), false), IllegalArgumentException,
        'null command line syntax should be rejected');
});

test('testPrintHelpWithSince', () => {
    const expected = ['usage: Command syntax', 'Header', 'Options            Since   Description',
        '  -n,--no-since    -          Description for n', '  -W,--with-since  1.19.0     Descripton for W',
        'footer'];
    const options = new Options()
        .addOption(Option.builder('W').longOpt('with-since').since('1.19.0').desc('Descripton for W').get())
        .addOption(Option.builder('n').longOpt('no-since').desc('Description for n').get());

    const formatter = deprecatedHelpFormatterBuilder().setShowSince(true).get();
    const { out, pw } = stringWriter();
    formatter.printHelpPadsUsage(pw, 80, 'Command syntax', 'Header', options, 2, 5, 'footer', false);
    pw.flush();
    assert.deepEqual(javaSplit(out.toString(), EOL), expected);
});

test('testPrintOptionGroupUsage', () => {
    const optionGroup = new OptionGroup();
    optionGroup.addOption(Option.builder('a').get());
    optionGroup.addOption(Option.builder('b').get());
    optionGroup.addOption(Option.builder('c').get());

    const options = new Options();
    options.addOptionGroup(optionGroup);

    const { out, pw } = stringWriter();

    const formatter = new HelpFormatter();
    formatter.printUsageWithOptions(pw, 80, 'app', options);

    assert.equal(out.toString(), `usage: app [-a | -b | -c]${EOL}`);
});

test('testPrintOptions', () => {
    const sb = new StringBuffer();
    const hf = new HelpFormatter();
    const leftPad = 1;
    const descPad = 3;
    const lpad = hf.createPadding(leftPad);
    const dpad = hf.createPadding(descPad);
    let options;
    let expected;

    options = new Options().addOption('a', false, 'aaaa aaaa aaaa aaaa aaaa');
    expected = `${lpad}-a${dpad}aaaa aaaa aaaa aaaa aaaa`;
    hf.renderOptions(sb, 60, options, leftPad, descPad);
    assert.equal(sb.toString(), expected, 'simple non-wrapped option');

    let nextLineTabStop = leftPad + descPad + '-a'.length;
    expected = `${lpad}-a${dpad}aaaa aaaa aaaa${EOL}${hf.createPadding(nextLineTabStop)}aaaa aaaa`;
    sb.builder.setLength(0);
    hf.renderOptions(sb, nextLineTabStop + 17, options, leftPad, descPad);
    assert.equal(sb.toString(), expected, 'simple wrapped option');

    options = new Options().addOption('a', 'aaa', false, 'dddd dddd dddd dddd');
    expected = `${lpad}-a,--aaa${dpad}dddd dddd dddd dddd`;
    sb.builder.setLength(0);
    hf.renderOptions(sb, 60, options, leftPad, descPad);
    assert.equal(sb.toString(), expected, 'long non-wrapped option');

    nextLineTabStop = leftPad + descPad + '-a,--aaa'.length;
    expected = `${lpad}-a,--aaa${dpad}dddd dddd${EOL}${hf.createPadding(nextLineTabStop)}dddd dddd`;
    sb.builder.setLength(0);
    hf.renderOptions(sb, 25, options, leftPad, descPad);
    assert.equal(sb.toString(), expected, 'long wrapped option');

    options = new Options().addOption('a', 'aaa', false, 'dddd dddd dddd dddd')
        .addOption('b', false, 'feeee eeee eeee eeee');
    expected = `${lpad}-a,--aaa${dpad}dddd dddd${EOL}${hf.createPadding(nextLineTabStop)}dddd dddd${EOL}`
        + `${lpad}-b      ${dpad}feeee eeee${EOL}${hf.createPadding(nextLineTabStop)}eeee eeee`;
    sb.builder.setLength(0);
    hf.renderOptions(sb, 25, options, leftPad, descPad);
    assert.equal(sb.toString(), expected, 'multiple wrapped options');
});

test('testPrintOptionWithEmptyArgNameUsage', () => {
    const option = new Option('f', true, null);
    option.setArgName('');
    option.setRequired(true);

    const options = new Options();
    options.addOption(option);

    const { out, pw } = stringWriter();

    const formatter = new HelpFormatter();
    formatter.printUsageWithOptions(pw, 80, 'app', options);

    assert.equal(out.toString(), `usage: app -f${EOL}`);
});

test('testPrintRequiredOptionGroupUsage', () => {
    const optionGroup = new OptionGroup();
    optionGroup.addOption(Option.builder('a').get());
    optionGroup.addOption(Option.builder('b').get());
    optionGroup.addOption(Option.builder('c').get());
    optionGroup.setRequired(true);

    const options = new Options();
    options.addOptionGroup(optionGroup);

    const { out, pw } = stringWriter();

    const formatter = new HelpFormatter();
    formatter.printUsageWithOptions(pw, 80, 'app', options);

    assert.equal(out.toString(), `usage: app -a | -b | -c${EOL}`);
});

// uses the test for CLI-131 to implement CLI-155
test('testPrintSortedUsage', () => {
    const opts = new Options();
    opts.addOption(new Option('a', 'first'));
    opts.addOption(new Option('b', 'second'));
    opts.addOption(new Option('c', 'third'));

    const helpFormatter = new HelpFormatter();
    helpFormatter.setOptionComparator((opt1, opt2) => opt2.getKey().localeCompare(opt1.getKey(), undefined,
        { sensitivity: 'base' }));

    const { out, pw } = stringWriter();
    helpFormatter.printUsageWithOptions(pw, 80, 'app', opts);

    assert.equal(out.toString(), `usage: app [-c] [-b] [-a]${EOL}`);
});

test('testPrintSortedUsageWithNullComparator', () => {
    const opts = new Options();
    opts.addOption(new Option('c', 'first'));
    opts.addOption(new Option('b', 'second'));
    opts.addOption(new Option('a', 'third'));

    const helpFormatter = new HelpFormatter();
    helpFormatter.setOptionComparator(null);

    const { out, pw } = stringWriter();
    helpFormatter.printUsageWithOptions(pw, 80, 'app', opts);

    assert.equal(out.toString(), `usage: app [-c] [-b] [-a]${EOL}`);
});

// This test ensures the options are properly sorted
// See https://issues.apache.org/jira/browse/CLI-131
test('testPrintUsage', () => {
    const optionA = new Option('a', 'first');
    const optionB = new Option('b', 'second');
    const optionC = new Option('c', 'third');
    const opts = new Options();
    opts.addOption(optionA);
    opts.addOption(optionB);
    opts.addOption(optionC);
    const helpFormatter = new HelpFormatter();
    const { out, pw } = stringWriter();
    helpFormatter.printUsageWithOptions(pw, 80, 'app', opts);
    pw.flush();
    assert.equal(out.toString(), `usage: app [-a] [-b] [-c]${EOL}`);
});

test('testRenderSince', () => {
    const expected = ['Options            Since   Description', '  -n,--no-since    -          Description for n',
        '  -W,--with-since  1.19.0     Descripton for W'];
    const options = new Options()
        .addOption(Option.builder('W').longOpt('with-since').since('1.19.0').desc('Descripton for W').get())
        .addOption(Option.builder('n').longOpt('no-since').desc('Description for n').get());
    const formatter = deprecatedHelpFormatterBuilder().setShowSince(true).get();

    const sb = new StringBuffer();
    formatter.renderOptions(sb, 50, options, 2, 5);
    assert.deepEqual(javaSplit(sb.toString(), EOL), expected);
    // check internal exception handling for coverage: the original mocks the
    // protected method; a subclass that throws does the same
    class ThrowingFormatter extends HelpFormatter {
        appendOptions(sb, width, options, leftPad, descPad) {
            throw new IOException('boom');
        }
    }
    assertThrows(() => new ThrowingFormatter().renderOptions(sb, 50, options, 2, 5), UncheckedIOException);
});

test('testRenderWrappedTextMultiLine', () => {
    // multi line text
    const width = 16;
    const padding = 0;
    const expected = `aaaa aaaa aaaa${EOL}aaaaaa${EOL}aaaaa`;

    const sb = new StringBuffer();
    new HelpFormatter().renderWrappedText(sb, width, padding, expected);
    assert.equal(sb.toString(), expected, 'multi line text');
});

test('testRenderWrappedTextMultiLinePadded', () => {
    // multi-line padded text
    const width = 16;
    const padding = 4;
    const text = `aaaa aaaa aaaa${EOL}aaaaaa${EOL}aaaaa`;
    const expected = `aaaa aaaa aaaa${EOL}    aaaaaa${EOL}    aaaaa`;

    const sb = new StringBuffer();
    new HelpFormatter().renderWrappedText(sb, width, padding, text);
    assert.equal(sb.toString(), expected, 'multi-line padded text');
});

test('testRenderWrappedTextSingleLine', () => {
    // single line text
    const width = 12;
    const padding = 0;
    const text = 'This is a test.';
    const expected = `This is a${EOL}test.`;

    const sb = new StringBuffer();
    new HelpFormatter().renderWrappedText(sb, width, padding, text);
    assert.equal(sb.toString(), expected, 'single line text');
    // check internal exception handling for coverage
    class ThrowingFormatter extends HelpFormatter {
        appendWrappedText(sb, width, padding, text) {
            throw new IOException('boom');
        }
    }
    assertThrows(() => new ThrowingFormatter().renderWrappedText(sb, width, padding, text),
        UncheckedIOException);
});

test('testRenderWrappedTextSingleLinePadded', () => {
    // single line padded text
    const width = 12;
    const padding = 4;
    const text = 'This is a test.';
    const expected = `This is a${EOL}    test.`;

    const sb = new StringBuffer();
    new HelpFormatter().renderWrappedText(sb, width, padding, text);
    assert.equal(sb.toString(), expected, 'single line padded text');
});

test('testRenderWrappedTextSingleLinePadded2', () => {
    // single line padded text 2
    const width = 53;
    const padding = 24;
    const text = '  -p,--period <PERIOD>  PERIOD is time duration of form '
        + 'DATE[-DATE] where DATE has form YYYY[MM[DD]]';
    const expected = '  -p,--period <PERIOD>  PERIOD is time duration of'
        + `${EOL}                        form DATE[-DATE] where DATE`
        + `${EOL}                        has form YYYY[MM[DD]]`;

    const sb = new StringBuffer();
    new HelpFormatter().renderWrappedText(sb, width, padding, text);
    assert.equal(sb.toString(), expected, 'single line padded text 2');
});

test('testRenderWrappedTextWordCut', () => {
    const width = 7;
    const padding = 0;
    const text = 'Thisisatest.';
    const expected = `Thisisa${EOL}test.`;

    const sb = new StringBuffer();
    new HelpFormatter().renderWrappedText(sb, width, padding, text);
    assert.equal(sb.toString(), expected, 'cut and wrap');
});

test('testRtrim', () => {
    const formatter = new HelpFormatter();

    assert.equal(formatter.rtrim(null), null);
    assert.equal(formatter.rtrim(''), '');
    assert.equal(formatter.rtrim('  foo  '), '  foo');
});

test('testUsageWithLongOptSeparator', () => {
    const options = new Options();
    options.addOption('f', true, 'the file');
    options.addOption(Option.builder('s').longOpt('size').desc('the size').hasArg().argName('SIZE').get());
    options.addOption(Option.builder().longOpt('age').desc('the age').hasArg().get());

    const formatter = new HelpFormatter();
    formatter.setLongOptSeparator('=');

    const { out, pw } = stringWriter();

    formatter.printUsageWithOptions(pw, 80, 'create', options);

    assert.equal(out.toString().trim(), 'usage: create [--age=<arg>] [-f <arg>] [-s <SIZE>]');
});
