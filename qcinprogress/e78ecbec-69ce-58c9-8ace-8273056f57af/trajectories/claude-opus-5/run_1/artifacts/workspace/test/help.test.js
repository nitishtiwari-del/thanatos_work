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
 * Tests the help package: the formatter that lays the options out in a table, the formatter of one option, the
 * appendable that writes the text and the styles they use.
 *
 * @module
 */

import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import * as Util from '../src/help/Util.js';
import { Alignment, TextStyle, UNSET_MAX_WIDTH } from '../src/help/TextStyle.js';
import { Builder as FormatterBuilder, OptionFormatter } from '../src/help/OptionFormatter.js';
import { DEFAULT_COMPARATOR } from '../src/help/AbstractHelpFormatter.js';
import { HelpFormatter } from '../src/help/HelpFormatter.js';
import { Option } from '../src/cli/Option.js';
import { OptionGroup } from '../src/cli/OptionGroup.js';
import { Options } from '../src/cli/Options.js';
import { StringBuilder } from '../src/java/lang.js';
import { TableDefinition } from '../src/help/TableDefinition.js';
import { TextHelpAppendable, indexOfWrap } from '../src/help/TextHelpAppendable.js';

/**
 * Builds a formatter that writes into a buffer.
 *
 * @param {object} [values] the width, the padding and the indent of the appendable.
 * @return {{formatter: HelpFormatter, text: function(): string}} the formatter and the text it wrote.
 */
function intoBuffer(values = {}) {
    const buffer = new StringBuilder();
    const appendable = new TextHelpAppendable(buffer);
    if (values.maxWidth !== undefined) {
        appendable.setMaxWidth(values.maxWidth);
    }
    if (values.leftPad !== undefined) {
        appendable.setLeftPad(values.leftPad);
    }
    if (values.indent !== undefined) {
        appendable.setIndent(values.indent);
    }
    return {
        formatter: HelpFormatter.builder().setHelpAppendable(appendable).get(),
        text: () => buffer.toString(),
    };
}

describe('the help formatter of the help package', () => {
    it('lays the options out in a table of their names, versions and descriptions', () => {
        const { formatter, text } = intoBuffer();
        formatter.printOptions(new Options()
            .addOption(Option.builder('a').longOpt('along').hasArg().desc('the a').since('1.0').get())
            .addOption(new Option('b', 'the b')));
        assert.equal(text(), '      Options          Since     Description\n'
            + ' -a, --along <arg>      1.0      the a      \n'
            + ' -b                     --       the b      \n\n');
    });

    it('leaves the version column out when it is told to', () => {
        const buffer = new StringBuilder();
        const formatter = HelpFormatter.builder()
            .setHelpAppendable(new TextHelpAppendable(buffer))
            .setShowSince(false)
            .get();
        formatter.printOptions(new Options().addOption(new Option('a', 'the a')));
        assert.equal(buffer.toString(), ' Options     Description\n -a          the a      \n\n');
    });

    it('prints the syntax, the header, the options and the footer', () => {
        const { formatter, text } = intoBuffer({ maxWidth: 40 });
        formatter.printHelp('app', 'the header', new Options().addOption(new Option('a', 'the a')), 'the footer',
            true);
        assert.equal(text(), ' usage:  app [-a]\n\n the header\n\n Options     Since     Description\n'
            + ' -a           --       the a      \n\n the footer\n\n');
    });

    it('insists on a syntax to print the help of', () => {
        const { formatter } = intoBuffer();
        assert.throws(() => formatter.printHelp('', null, new Options(), null, false), error => {
            assert.equal(error.javaClass, 'java.lang.IllegalArgumentException');
            assert.equal(error.getMessage(), 'cmdLineSyntax not provided');
            return true;
        });
    });

    it('sorts the options with its comparator', () => {
        const options = new Options().addOption(new Option('b', 'the b')).addOption(new Option('a', 'the a'));
        const { formatter } = intoBuffer();
        assert.deepEqual(formatter.sort(options).map(option => option.getKey()), ['a', 'b']);
        const reversed = HelpFormatter.builder()
            .setComparator((left, right) => DEFAULT_COMPARATOR(right, left))
            .setHelpAppendable(new TextHelpAppendable(new StringBuilder()))
            .get();
        assert.deepEqual(reversed.sort(options).map(option => option.getKey()), ['b', 'a']);
        assert.deepEqual(formatter.sort(null), []);
    });

    it('insists on a comparator', () => {
        assert.throws(() => HelpFormatter.builder().setComparator(null).get(), error => {
            assert.equal(error.javaClass, 'java.lang.NullPointerException');
            assert.equal(error.getMessage(), 'comparator');
            return true;
        });
    });

    it('lays out the syntax of the options, of a group and of a list', () => {
        const group = new OptionGroup().addOption(new Option('x', 'ex')).addOption(new Option('y', 'why'));
        const options = new Options().addOptionGroup(group).addOption(Option.builder('r').required().get());
        const { formatter } = intoBuffer();
        assert.equal(formatter.toSyntaxOptions(options), '-r [-x | -y]');
        assert.equal(formatter.toSyntaxOptions(group), '[-x | -y]');
        assert.equal(formatter.toSyntaxOptions(new OptionGroup()), '');
        assert.equal(formatter.toSyntaxOptions([new Option('a', 'the a')]), '[-a]');
    });

    it('wraps an argument name in the delimiters of its option formatters', () => {
        const { formatter } = intoBuffer();
        assert.equal(formatter.toArgName('VALUE'), '<VALUE>');
        assert.equal(formatter.toArgName(null), '<>');
    });

    it('prints to standard output when it is given no appendable', () => {
        const formatter = HelpFormatter.builder().get();
        assert.notEqual(formatter.getHelpAppendable(), null);
        assert.equal(formatter.getSerializer(), formatter.getHelpAppendable());
    });
});

describe('OptionFormatter', () => {
    it('describes the names, the argument and the description of an option', () => {
        const option = Option.builder('o').longOpt('opt').hasArg().argName('ARG').desc('the opt').since('1.2').get();
        const formatter = OptionFormatter.from(option);
        assert.equal(formatter.getOpt(), '-o');
        assert.equal(formatter.getLongOpt(), '--opt');
        assert.equal(formatter.getBothOpt(), '-o, --opt');
        assert.equal(formatter.getArgName(), '<ARG>');
        assert.equal(formatter.getDescription(), 'the opt');
        assert.equal(formatter.getSince(), '1.2');
        assert.equal(formatter.isRequired(), false);
        assert.equal(formatter.toSyntaxOption(), '[-o <ARG>]');
        assert.equal(formatter.toSyntaxOption(true), '-o <ARG>');
        assert.equal(formatter.toOptional('x'), '[x]');
        assert.equal(formatter.toOptional(''), '');
    });

    it('falls back on the default argument name and the long option prefix', () => {
        const formatter = OptionFormatter.from(Option.builder('o').hasArg().get());
        assert.equal(formatter.getArgName(), '<arg>');
        assert.equal(formatter.getSince(), '--');
        assert.equal(formatter.getDescription(), '');
        assert.equal(formatter.getLongOpt(), '');
    });

    it('takes the delimiters and the prefixes its builder is given', () => {
        const formatter = OptionFormatter.builder()
            .setArgumentNameDelimiters('{', '}')
            .setDefaultArgName('VALUE')
            .setLongOptPrefix('++')
            .setOptPrefix('/')
            .setOptSeparator(' ')
            .setOptArgSeparator('=')
            .setOptionalDelimiters('(', ')')
            .build(Option.builder('o').longOpt('opt').hasArg().get());
        assert.equal(formatter.getBothOpt(), '/o ++opt');
        assert.equal(formatter.getArgName(), '{VALUE}');
        assert.equal(formatter.toSyntaxOption(), '(/o={VALUE})');
    });

    it('describes a deprecated option as it is told to', () => {
        const option = Option.builder('d').deprecated().desc('the d').get();
        assert.equal(OptionFormatter.from(option).getDescription(), 'the d');
        assert.equal(OptionFormatter.builder()
            .setDeprecatedFormatFunction(each => `[Deprecated] ${each.getDescription()}`)
            .build(option).getDescription(), '[Deprecated] the d');
    });

    it('keeps the values of the formatter it copies', () => {
        const option = Option.builder('o').hasArg().get();
        const source = OptionFormatter.builder().setOptPrefix('/').build(option);
        const copy = new FormatterBuilder(source).build(option);
        assert.equal(copy.getOpt(), '/o');
        assert.equal(copy.toSyntaxOption(), '[/o <arg>]');
    });

    it('builds nothing without an option', () => {
        assert.equal(OptionFormatter.builder().get(), null);
    });
});

describe('TextHelpAppendable', () => {
    /**
     * Builds an appendable over a buffer.
     *
     * @param {number} [maxWidth] the width of a line.
     * @return {{appendable: TextHelpAppendable, text: function(): string}} the appendable and its text.
     */
    const over = maxWidth => {
        const buffer = new StringBuilder();
        const appendable = new TextHelpAppendable(buffer);
        if (maxWidth !== undefined) {
            appendable.setMaxWidth(maxWidth);
        }
        return { appendable, text: () => buffer.toString() };
    };

    it('starts with the values the class documents', () => {
        const { appendable } = over();
        assert.equal(appendable.getMaxWidth(), 74);
        assert.equal(appendable.getLeftPad(), 1);
        assert.equal(appendable.getIndent(), 3);
    });

    it('writes a paragraph, wrapped and indented', () => {
        const { appendable, text } = over(20);
        appendable.appendParagraph('the quick brown fox jumps over the lazy dog');
        assert.equal(text(), ' the quick brown fox\n    jumps over the\n    lazy dog\n\n');
    });

    it('writes nothing for an empty paragraph', () => {
        const { appendable, text } = over();
        appendable.appendParagraph('');
        appendable.appendParagraph(null);
        assert.equal(text(), '');
    });

    it('underlines a title and a header', () => {
        const { appendable, text } = over();
        appendable.appendTitle('The title');
        appendable.appendHeader(1, 'The header');
        assert.equal(text(), ' The title\n #########\n\n The header\n ==========\n\n');
    });

    it('insists on a level of at least one for a header', () => {
        const { appendable } = over();
        assert.throws(() => appendable.appendHeader(0, 'x'), error => {
            assert.equal(error.javaClass, 'java.lang.IllegalArgumentException');
            assert.equal(error.getMessage(), 'level must be at least 1');
            return true;
        });
    });

    it('writes a list, numbered when it is told to', () => {
        const { appendable, text } = over();
        appendable.appendList(true, ['one', 'two']);
        appendable.appendList(false, ['three']);
        assert.equal(text(), '  1. one\n  2. two\n\n  * three\n\n');
    });

    it('writes a table with its caption, its headers and its rows', () => {
        const { appendable, text } = over(30);
        appendable.appendTable(TableDefinition.from('The caption',
            [TextStyle.builder().setMaxWidth(6).get(), TextStyle.builder().setLeftPad(1).get()],
            ['One', 'Two'],
            [['a', 'b'], ['c', 'd']]));
        assert.equal(text(), ' The caption\n\n  One   Two\n a      b  \n c      d  \n\n');
    });

    it('finds the position a text wraps at', () => {
        assert.equal(indexOfWrap('abc def', 5, 0), 3);
        assert.equal(indexOfWrap('abc def', 100, 0), 7);
        assert.equal(indexOfWrap('abcdef', 3, 0), 2);
        assert.equal(indexOfWrap('ab\ncd', 5, 0), 2);
        assert.throws(() => indexOfWrap('abc', 0, 0), error => {
            assert.equal(error.javaClass, 'java.lang.IllegalArgumentException');
            assert.equal(error.getMessage(), 'Width must be greater than 0');
            return true;
        });
    });

    it('breaks a column into the lines of its width', () => {
        const { appendable } = over();
        const style = TextStyle.builder().setMaxWidth(10).setIndent(2).get();
        assert.deepEqual(appendable.makeColumnQueue('the quick brown fox', style),
            ['the quick ', '  brown   ', '  fox     ']);
    });

    it('scales a column to a fraction of its width', () => {
        const { appendable } = over();
        const builder = TextStyle.builder().setMaxWidth(10).setIndent(4).setMinWidth(2);
        const scaled = appendable.resize(builder, 0.5);
        assert.equal(scaled.getMaxWidth(), 5);
        assert.equal(scaled.getIndent(), 1);
    });

    it('writes what it is appended', () => {
        const { appendable, text } = over();
        appendable.append('a');
        appendable.append('bcd', 1, 3);
        appendable.appendFormat('%s-%s', ['x', 'y']);
        assert.equal(text(), 'acdx-y');
    });
});

describe('TextStyle', () => {
    it('starts aligned to the left, scalable and without a maximum width', () => {
        const style = TextStyle.builder().get();
        assert.equal(style.getAlignment(), Alignment.LEFT);
        assert.equal(style.getIndent(), 0);
        assert.equal(style.getLeftPad(), 0);
        assert.equal(style.getMinWidth(), 0);
        assert.equal(style.getMaxWidth(), UNSET_MAX_WIDTH);
        assert.equal(style.isScalable(), true);
        assert.equal(String(style), 'TextStyle{LEFT, l:0, i:0, true, min:0, max:unset}');
    });

    it('pads a text to its width on the side its alignment names', () => {
        const left = TextStyle.builder().setMaxWidth(6).get();
        assert.equal(left.pad(false, 'ab'), 'ab    ');
        const right = TextStyle.builder().setMaxWidth(6).setAlignment(Alignment.RIGHT).get();
        assert.equal(right.pad(false, 'ab'), '    ab');
        const centre = TextStyle.builder().setMaxWidth(6).setAlignment(Alignment.CENTER).get();
        assert.equal(centre.pad(false, 'ab'), '  ab  ');
    });

    it('adds the indent of a wrapped line when it is asked to', () => {
        const style = TextStyle.builder().setMaxWidth(8).setIndent(2).get();
        assert.equal(style.pad(true, 'ab'), '  ab    ');
        assert.equal(style.pad(false, 'ab'), 'ab      ');
    });

    it('leaves a text that is as wide as its width alone', () => {
        assert.equal(TextStyle.builder().setMaxWidth(2).get().pad(true, 'abc'), 'abc');
    });

    it('copies the values of another style', () => {
        const style = TextStyle.builder().setMaxWidth(7).setIndent(1).setLeftPad(2).setMinWidth(3)
            .setScalable(false).setAlignment(Alignment.RIGHT).get();
        assert.equal(String(TextStyle.builder().setTextStyle(style).get()), String(style));
    });
});

describe('the helpers of the help package', () => {
    it('answers with a default value for a text that is empty', () => {
        assert.equal(Util.defaultValue('x', 'y'), 'x');
        assert.equal(Util.defaultValue('', 'y'), 'y');
        assert.equal(Util.defaultValue(null, 'y'), 'y');
    });

    it('trims the white space of a text', () => {
        assert.equal(Util.rtrim('a  '), 'a');
        assert.equal(Util.ltrim('  a'), 'a');
        assert.equal(Util.ltrim('   '), '');
        assert.equal(Util.rtrim(null), null);
    });

    it('finds the first character that is not white space', () => {
        assert.equal(Util.indexOfNonWhitespace('  a', 0), 2);
        assert.equal(Util.indexOfNonWhitespace('   ', 0), -1);
        assert.equal(Util.indexOfNonWhitespace('', 0), -1);
    });

    it('counts the paragraph separator as white space', () => {
        assert.equal(Util.isWhitespace(' '), true);
        assert.equal(Util.isWhitespace('\u000e'), true);
        assert.equal(Util.isWhitespace('a'), false);
    });

    it('repeats a character', () => {
        assert.equal(Util.repeat(3, '='), '===');
        assert.equal(Util.repeatSpace(2), '  ');
    });
});
