/*
  Licensed to the Apache Software Foundation (ASF) under one or more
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
 * Tests the deprecated help formatter: the help it prints, the way it wraps text and the values it may be told to
 * use.
 *
 * @module
 */

import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import { HelpFormatter, PrintWriter, getDescription } from '../src/cli/HelpFormatter.js';
import { DEFAULT_COMPARATOR } from '../src/help/AbstractHelpFormatter.js';
import { Option } from '../src/cli/Option.js';
import { OptionGroup } from '../src/cli/OptionGroup.js';
import { Options } from '../src/cli/Options.js';
import { StringBuilder } from '../src/java/lang.js';

/**
 * Runs a body with a writer and returns what was written to it.
 *
 * @param {function(PrintWriter): void} body the body to run.
 * @return {string} the text written.
 */
function written(body) {
    const buffer = new StringBuilder();
    body(new PrintWriter(buffer));
    return buffer.toString();
}

describe('the deprecated HelpFormatter', () => {
    it('starts with the values the class documents', () => {
        const formatter = new HelpFormatter();
        assert.equal(formatter.getWidth(), 74);
        assert.equal(formatter.getLeftPadding(), 1);
        assert.equal(formatter.getDescPadding(), 3);
        assert.equal(formatter.getSyntaxPrefix(), 'usage: ');
        assert.equal(formatter.getNewLine(), '\n');
        assert.equal(formatter.getOptPrefix(), '-');
        assert.equal(formatter.getLongOptPrefix(), '--');
        assert.equal(formatter.getLongOptSeparator(), ' ');
        assert.equal(formatter.getArgName(), 'arg');
        assert.notEqual(formatter.getOptionComparator(), null);
    });

    it('prints the options with their descriptions', () => {
        const options = new Options()
            .addOption('a', 'all', false, 'do not hide entries starting with .')
            .addOption('b', 'block-size', true, 'use SIZE-byte blocks');
        const text = written(writer => new HelpFormatter().printOptions(writer, 74, options, 1, 3));
        assert.equal(text, ' -a,--all                do not hide entries starting with .\n'
            + ' -b,--block-size <arg>   use SIZE-byte blocks\n');
    });

    it('prints the usage of the options', () => {
        const options = new Options()
            .addOption('a', 'all', false, 'the a')
            .addOption(Option.builder('b').longOpt('bee').hasArg().required().get());
        const text = written(writer => new HelpFormatter().printUsage(writer, 74, 'app', options));
        assert.equal(text, 'usage: app [-a] -b <arg>\n');
    });

    it('prints the options of a group together', () => {
        const group = new OptionGroup().addOption(new Option('x', 'ex')).addOption(new Option('y', 'why'));
        const options = new Options().addOptionGroup(group);
        const text = written(writer => new HelpFormatter().printUsage(writer, 74, 'app', options));
        assert.equal(text, 'usage: app [-x | -y]\n');
    });

    it('prints the whole help, with the header and the footer', () => {
        const options = new Options().addOption('a', 'the a');
        const text = written(writer =>
            new HelpFormatter().printHelp(writer, 74, 'app', 'the header', options, 1, 3, 'the footer'));
        assert.equal(text, 'usage: app\nthe header\n -a   the a\nthe footer\n');
    });

    it('insists on a syntax to print the help of', () => {
        assert.throws(() => written(writer =>
            new HelpFormatter().printHelp(writer, 74, '', null, new Options(), 1, 3, null)), error => {
            assert.equal(error.javaClass, 'java.lang.IllegalArgumentException');
            assert.equal(error.getMessage(), 'cmdLineSyntax not provided');
            return true;
        });
    });

    it('wraps text at the width it is given', () => {
        const formatter = new HelpFormatter();
        const text = written(writer => formatter.printWrapped(writer, 20, 'the quick brown fox jumps over it'));
        assert.equal(text, 'the quick brown fox\njumps over it\n');
        assert.equal(written(writer => formatter.printWrapped(writer, 20, 4, 'the quick brown fox jumps over it')),
            'the quick brown fox\n    jumps over it\n');
    });

    it('breaks a line at a line feed or a tab before the width', () => {
        const formatter = new HelpFormatter();
        assert.equal(formatter.findWrapPos('a\nb', 10, 0), 2);
        assert.equal(formatter.findWrapPos('a\tb', 10, 0), 2);
        assert.equal(formatter.findWrapPos('a b c', 3, 0), 3);
        assert.equal(formatter.findWrapPos('short', 10, 0), -1);
        assert.equal(formatter.findWrapPos('abcdefghij', 3, 0), 3);
    });

    it('removes the trailing white space of a line', () => {
        const formatter = new HelpFormatter();
        assert.equal(formatter.rtrim('a  '), 'a');
        assert.equal(formatter.rtrim('  '), '');
        assert.equal(formatter.rtrim(''), '');
        assert.equal(formatter.rtrim(null), null);
    });

    it('builds the padding of a line and refuses a negative length', () => {
        const formatter = new HelpFormatter();
        assert.equal(formatter.createPadding(3), '   ');
        assert.equal(formatter.createPadding(0), '');
        assert.throws(() => formatter.createPadding(-1), error => {
            assert.equal(error.javaClass, 'java.lang.NegativeArraySizeException');
            assert.equal(error.getMessage(), '-1');
            return true;
        });
    });

    it('sorts the options with the comparator it is given', () => {
        const options = new Options().addOption('b', 'the b').addOption('A', 'the A').addOption('a', 'the a');
        const formatter = new HelpFormatter();
        const sorted = written(writer => formatter.printOptions(writer, 74, options, 1, 3));
        assert.equal(sorted, ' -A   the A\n -a   the a\n -b   the b\n');
        formatter.setOptionComparator((left, right) => DEFAULT_COMPARATOR(right, left));
        assert.equal(written(writer => formatter.printOptions(writer, 74, options, 1, 3)),
            ' -b   the b\n -A   the A\n -a   the a\n');
        formatter.setOptionComparator(null);
        assert.equal(written(writer => formatter.printOptions(writer, 74, options, 1, 3)),
            ' -b   the b\n -A   the A\n -a   the a\n');
    });

    it('shows the version an option was added in when it is told to', () => {
        const options = new Options()
            .addOption(Option.builder('a').longOpt('along').since('1.0').desc('the a').get())
            .addOption(Option.builder('b').longOpt('blong').desc('the b').get());
        const formatter = HelpFormatter.builder().setShowSince(true).get();
        const text = written(writer => formatter.printOptions(writer, 74, options, 1, 3));
        assert.equal(text, 'Options     Since Description\n'
            + ' -a,--along 1.0     the a\n -b,--blong -       the b\n');
    });

    it('fails over the header of the version column when the names of the options are short', () => {
        // The width of the header is computed from the longest option, which may leave it a negative padding.
        const options = new Options().addOption(Option.builder('a').since('1.0').desc('the a').get());
        const formatter = HelpFormatter.builder().setShowSince(true).get();
        assert.throws(() => written(writer => formatter.printOptions(writer, 74, options, 1, 3)), error => {
            assert.equal(error.javaClass, 'java.lang.NegativeArraySizeException');
            assert.equal(error.getMessage(), '-3');
            return true;
        });
    });

    it('marks a deprecated option when it is told to', () => {
        const options = new Options().addOption(Option.builder('d').deprecated().desc('the d').get());
        const formatter = HelpFormatter.builder().setShowDeprecated(true).get();
        const text = written(writer => formatter.printOptions(writer, 74, options, 1, 3));
        assert.equal(text, ' -d   [Deprecated] the d\n');
    });

    it('answers with the description of an option, empty when it has none', () => {
        assert.equal(getDescription(new Option('a', 'the a')), 'the a');
        assert.equal(getDescription(new Option('a', null)), '');
    });

    it('uses the values it is told to use', () => {
        const formatter = new HelpFormatter();
        formatter.setWidth(30);
        formatter.setLeftPadding(2);
        formatter.setDescPadding(1);
        formatter.setArgName('VALUE');
        formatter.setOptPrefix('/');
        formatter.setLongOptPrefix('++');
        formatter.setLongOptSeparator('=');
        formatter.setSyntaxPrefix('use: ');
        assert.equal(formatter.getWidth(), 30);
        const options = new Options().addOption('a', 'along', true, 'the a');
        assert.equal(written(writer => formatter.printOptions(writer, formatter.getWidth(), options,
            formatter.getLeftPadding(), formatter.getDescPadding())), '  /a,++along=<VALUE> the a\n');
        assert.equal(written(writer => formatter.printUsage(writer, 74, 'app')), 'use: app\n');
    });

    it('renders the options into a buffer', () => {
        const buffer = new StringBuilder('before:');
        new HelpFormatter().renderOptions(buffer, 74, new Options().addOption('a', 'the a'), 1, 3);
        assert.equal(buffer.toString(), 'before: -a   the a');
    });
});
