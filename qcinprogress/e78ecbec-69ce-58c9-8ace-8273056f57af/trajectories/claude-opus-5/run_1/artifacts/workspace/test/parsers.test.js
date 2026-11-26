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
 * Tests the four parsers: the cases every parser shares, as the abstract parser test case of the Java suite has
 * them, and the cases of each parser on its own.
 *
 * @module
 */

import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import { BasicParser } from '../src/cli/BasicParser.js';
import { DefaultParser, NonOptionAction } from '../src/cli/DefaultParser.js';
import { GnuParser } from '../src/cli/GnuParser.js';
import { JavaProperties } from '../src/java/collections.js';
import { Option } from '../src/cli/Option.js';
import { OptionGroup } from '../src/cli/OptionGroup.js';
import { Options } from '../src/cli/Options.js';
import { PosixParser } from '../src/cli/PosixParser.js';
import { withOptionBuilder } from './helpers.js';

/** The parsers under test, by name. */
const PARSERS = [
    ['DefaultParser', () => new DefaultParser()],
    ['PosixParser', () => new PosixParser()],
    ['GnuParser', () => new GnuParser()],
    ['BasicParser', () => new BasicParser()],
];

/**
 * Builds the options every shared case uses.
 *
 * @return {Options} the options.
 */
function simpleOptions() {
    return new Options()
        .addOption('a', 'enable-a', false, 'turn [a] on or off')
        .addOption('b', 'bfile', true, 'set the value of [b]')
        .addOption('c', 'copt', false, 'turn [c] on or off');
}

describe('the parsers', () => {
    for (const [name, create] of PARSERS) {
        describe(name, () => {
            it('parses a simple short option', () => {
                const line = create().parse(simpleOptions(), ['-a']);
                assert.equal(line.hasOption('a'), true);
                assert.equal(line.hasOption('b'), false);
                assert.deepEqual(line.getArgList(), []);
            });

            it('parses a short option with an argument', () => {
                const line = create().parse(simpleOptions(), ['-b', 'value']);
                assert.equal(line.getOptionValue('b'), 'value');
                assert.equal(line.getOptionValue('bfile'), 'value');
            });

            it('keeps the arguments that are not options', () => {
                const line = create().parse(simpleOptions(), ['-a', 'one', 'two']);
                assert.deepEqual(line.getArgs(), ['one', 'two']);
            });

            it('stops reading options after a double hyphen', () => {
                const line = create().parse(simpleOptions(), ['-a', '--', '-b', 'left']);
                assert.equal(line.hasOption('a'), true);
                assert.equal(line.hasOption('b'), false);
                assert.deepEqual(line.getArgList(), ['-b', 'left']);
            });

            it('reads a long option and its argument', () => {
                const line = create().parse(simpleOptions(), ['--bfile', 'value']);
                assert.equal(line.getOptionValue('b'), 'value');
            });

            it('reads a long option with an equal sign, which the basic parser leaves whole', () => {
                if (name === 'BasicParser') {
                    assert.throws(() => create().parse(simpleOptions(), ['--bfile=value']), error => {
                        assert.equal(error.getMessage(), 'Unrecognized option: --bfile=value');
                        return true;
                    });
                    return;
                }
                const line = create().parse(simpleOptions(), ['--bfile=value']);
                assert.equal(line.getOptionValue('b'), 'value');
            });

            it('throws for an option that is not defined', () => {
                assert.throws(() => create().parse(simpleOptions(), ['-x']), error => {
                    assert.equal(error.javaClass, 'org.apache.commons.cli.UnrecognizedOptionException');
                    assert.equal(error.getOption(), '-x');
                    return true;
                });
            });

            it('throws when an option is missing its argument', () => {
                assert.throws(() => create().parse(simpleOptions(), ['-b']), error => {
                    assert.equal(error.javaClass, 'org.apache.commons.cli.MissingArgumentException');
                    assert.equal(error.getOption().getOpt(), 'b');
                    return true;
                });
            });

            it('throws when a required option is absent', () => {
                const options = simpleOptions().addOption(Option.builder('r').required().get());
                assert.throws(() => create().parse(options, ['-a']), error => {
                    assert.equal(error.javaClass, 'org.apache.commons.cli.MissingOptionException');
                    assert.deepEqual(error.getMissingOptions(), ['r']);
                    assert.equal(error.getMessage(), 'Missing required option: r');
                    return true;
                });
            });

            it('accepts null arguments', () => {
                const line = create().parse(simpleOptions(), null);
                assert.deepEqual(line.getArgList(), []);
                assert.deepEqual(line.getOptions(), []);
            });

            it('clears the values of the options between parses', () => {
                const parser = create();
                const options = simpleOptions();
                assert.equal(parser.parse(options, ['-b', 'first']).getOptionValue('b'), 'first');
                assert.equal(parser.parse(options, ['-b', 'second']).getOptionValue('b'), 'second');
            });

            it('selects an option of a group and refuses a second one', () => {
                const group = new OptionGroup()
                    .addOption(new Option('x', 'ex'))
                    .addOption(new Option('y', 'why'));
                const options = new Options().addOptionGroup(group);
                const line = create().parse(options, ['-x']);
                assert.equal(line.hasOption('x'), true);
                assert.equal(group.getSelected(), 'x');
                assert.throws(() => create().parse(options, ['-x', '-y']), error => {
                    assert.equal(error.javaClass, 'org.apache.commons.cli.AlreadySelectedException');
                    assert.equal(error.getOption().getOpt(), 'y');
                    return true;
                });
            });

            it('reads the properties of the options the arguments leave unset', () => {
                const properties = new JavaProperties();
                properties.setProperty('a', 'true');
                properties.setProperty('b', 'from properties');
                const line = create().parse(simpleOptions(), [], properties);
                assert.equal(line.hasOption('a'), true);
                assert.equal(line.getOptionValue('b'), 'from properties');
            });

            it('leaves an option alone when a property does not mean yes', () => {
                const properties = new JavaProperties();
                properties.setProperty('a', 'no');
                assert.equal(create().parse(simpleOptions(), [], properties).hasOption('a'), false);
            });

            it('throws for a property that names no option', () => {
                const properties = new JavaProperties();
                properties.setProperty('nope', 'true');
                assert.throws(() => create().parse(simpleOptions(), [], properties), error => {
                    assert.equal(error.javaClass, 'org.apache.commons.cli.UnrecognizedOptionException');
                    assert.equal(error.getMessage(), "Default option wasn't defined");
                    return true;
                });
            });
        });
    }

    describe('DefaultParser', () => {
        it('reads an option that is given by a prefix of its long name', () => {
            const options = new Options().addOption(null, 'version', false, 'the version');
            assert.equal(new DefaultParser().parse(options, ['--ver']).hasOption('version'), true);
        });

        it('refuses a prefix when partial matching is off', () => {
            const options = new Options().addOption(null, 'version', false, 'the version');
            const line = new DefaultParser(false).parse(options, ['--ver'], true);
            assert.equal(line.hasOption('version'), false);
            assert.deepEqual(line.getArgList(), ['--ver']);
        });

        it('throws when a prefix matches more than one long option', () => {
            const options = new Options()
                .addOption(null, 'version', false, 'the version')
                .addOption(null, 'verbose', false, 'be verbose');
            assert.throws(() => new DefaultParser().parse(options, ['--ver']), error => {
                assert.equal(error.javaClass, 'org.apache.commons.cli.AmbiguousOptionException');
                assert.deepEqual(error.getMatchingOptions(), ['version', 'verbose']);
                return true;
            });
        });

        it('splits the values of a Java property', () => {
            const options = new Options().addOption(Option.builder('D').hasArgs().valueSeparator().get());
            const line = new DefaultParser().parse(options, ['-Dkey=value']);
            assert.deepEqual(line.getOptionValues('D'), ['key', 'value']);
        });

        it('reads a negative number as the value of an option', () => {
            const options = new Options().addOption('n', true, 'a number');
            assert.equal(new DefaultParser().parse(options, ['-n', '-42']).getOptionValue('n'), '-42');
        });

        it('bursts a token of several short options', () => {
            const options = simpleOptions();
            const line = new DefaultParser().parse(options, ['-ac']);
            assert.equal(line.hasOption('a'), true);
            assert.equal(line.hasOption('c'), true);
        });

        it('strips the quotes of a value by default and leaves them when told to', () => {
            const options = new Options().addOption('b', true, 'a value');
            assert.equal(new DefaultParser().parse(options, ['-b', '"quoted"']).getOptionValue('b'), 'quoted');
            const parser = DefaultParser.builder().setStripLeadingAndTrailingQuotes(false).get();
            assert.equal(parser.parse(options, ['-b', '"quoted"']).getOptionValue('b'), '"quoted"');
        });

        it('ignores an argument that looks like an option when the action says so', () => {
            const options = simpleOptions();
            const parser = new DefaultParser();
            const ignored = parser.parseArguments(options, null, NonOptionAction.IGNORE, ['-x', 'left']);
            assert.deepEqual(ignored.getArgList(), ['left']);
            const skipped = parser.parseArguments(options, null, NonOptionAction.SKIP, ['-x', 'left']);
            assert.deepEqual(skipped.getArgList(), ['-x', 'left']);
            const stopped = parser.parseArguments(options, null, NonOptionAction.STOP, ['-x', '-a']);
            assert.deepEqual(stopped.getArgList(), ['-x', '-a']);
            assert.throws(() => parser.parseArguments(options, null, NonOptionAction.THROW, ['-x']), error => {
                assert.equal(error.javaClass, 'org.apache.commons.cli.UnrecognizedOptionException');
                return true;
            });
        });

        it('hands a deprecated option to the handler of the command line', () => {
            const seen = [];
            const parser = DefaultParser.builder().setDeprecatedHandler(option => seen.push(option.getKey())).get();
            const options = new Options().addOption(Option.builder('d').deprecated().hasArg().get());
            const line = parser.parse(options, ['-d', 'x']);
            assert.equal(line.getOptionValue('d'), 'x');
            assert.deepEqual(seen, ['d']);
        });
    });

    describe('PosixParser', () => {
        it('bursts a token until it meets a character that is no option', () => {
            const options = simpleOptions();
            const line = new PosixParser().parse(options, ['-acbvalue']);
            assert.equal(line.hasOption('a'), true);
            assert.equal(line.hasOption('c'), true);
            assert.equal(line.getOptionValue('b'), 'value');
        });

        it('leaves a token it cannot burst whole, which then names no option', () => {
            assert.throws(() => new PosixParser().parse(simpleOptions(), ['-azb']), error => {
                assert.equal(error.javaClass, 'org.apache.commons.cli.UnrecognizedOptionException');
                assert.equal(error.getOption(), '-azb');
                return true;
            });
        });

        it('reads the value that follows a short option in the same token', () => {
            const line = new PosixParser().parse(simpleOptions(), ['-bvalue']);
            assert.equal(line.getOptionValue('b'), 'value');
        });
    });

    describe('GnuParser', () => {
        it('splits a token of two characters from its value', () => {
            const options = new Options().addOption('D', true, 'a property');
            assert.equal(new GnuParser().parse(options, ['-Dvalue']).getOptionValue('D'), 'value');
        });

        it('leaves a token it does not know whole', () => {
            const line = new GnuParser().parse(simpleOptions(), ['-zz'], true);
            assert.deepEqual(line.getArgList(), ['-zz']);
        });
    });

    describe('BasicParser', () => {
        it('passes the arguments through untouched', () => {
            const line = new BasicParser().parse(simpleOptions(), ['-a', '-b', 'value']);
            assert.equal(line.hasOption('a'), true);
            assert.equal(line.getOptionValue('b'), 'value');
        });

        it('does not burst a token of several options', () => {
            assert.throws(() => new BasicParser().parse(simpleOptions(), ['-ac']), error => {
                assert.equal(error.javaClass, 'org.apache.commons.cli.UnrecognizedOptionException');
                return true;
            });
        });
    });

    describe('the applications of the Java test suite', () => {
        it('reads the command line of Ant', () => {
            const options = new Options()
                .addOption('help', false, 'print this message')
                .addOption('projecthelp', false, 'print project help information')
                .addOption('buildfile', true, 'use given buildfile');
            withOptionBuilder(builder => {
                options.addOption(builder.withDescription('use value for given property').hasArgs()
                    .withValueSeparator().create('D'));
            });
            const line = new GnuParser().parse(options,
                ['-buildfile', 'mybuild.xml', '-Dproperty=value', '-Dproperty1=value1', '-projecthelp']);
            assert.deepEqual(line.getOptionValues('D'), ['property', 'value', 'property1', 'value1']);
            assert.equal(line.getOptionValue('buildfile'), 'mybuild.xml');
            assert.equal(line.hasOption('projecthelp'), true);
        });

        it('reads the command line of Groovy', () => {
            const options = new Options();
            withOptionBuilder(builder => {
                options.addOption(builder.withArgName('script').hasArg()
                    .withDescription('specify a command line script').create('e'));
            });
            const line = new PosixParser().parse(options, ['-e', "println 'hello'"], true);
            assert.equal(line.hasOption('e'), true);
            assert.equal(line.getOptionValue('e'), "println 'hello'");
        });

        it('reads the command line of ls', () => {
            const options = new Options().addOption('a', 'all', false, 'do not hide entries starting with .');
            withOptionBuilder(builder => {
                options.addOption(builder.withLongOpt('block-size').withDescription('use SIZE-byte blocks')
                    .hasArg().withArgName('SIZE').create());
            });
            const line = new PosixParser().parse(options, ['--block-size=10']);
            assert.equal(line.hasOption('block-size'), true);
            assert.equal(line.getOptionValue('block-size'), '10');
        });
    });
});
