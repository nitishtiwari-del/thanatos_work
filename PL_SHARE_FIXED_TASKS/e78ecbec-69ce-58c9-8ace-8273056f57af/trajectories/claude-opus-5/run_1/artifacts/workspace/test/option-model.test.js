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
 * Tests the option model: an option and its builders, a group of options, a set of options and the attributes of a
 * deprecated option.
 *
 * @module
 */

import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import { DeprecatedAttributes } from '../src/cli/DeprecatedAttributes.js';
import { INTEGER, STRING } from '../src/java/classes.js';
import { Option, UNINITIALIZED, UNLIMITED_VALUES } from '../src/cli/Option.js';
import { OptionGroup } from '../src/cli/OptionGroup.js';
import { Options } from '../src/cli/Options.js';
import { validate } from '../src/cli/OptionValidator.js';
import { withOptionBuilder } from './helpers.js';

describe('Option', () => {
    it('takes a short name, a long name, an argument flag and a description', () => {
        const option = new Option('o', 'opt', true, 'the description');
        assert.equal(option.getOpt(), 'o');
        assert.equal(option.getLongOpt(), 'opt');
        assert.equal(option.getDescription(), 'the description');
        assert.equal(option.hasArg(), true);
        assert.equal(option.getArgs(), 1);
        assert.equal(option.getKey(), 'o');
        assert.equal(option.getId(), 'o'.charCodeAt(0));
        assert.equal(option.getType(), STRING);
    });

    it('takes the long name as its key when it has no short name', () => {
        const option = new Option(null, 'opt', false, 'd');
        assert.equal(option.getKey(), 'opt');
        assert.equal(option.hasLongOpt(), true);
    });

    it('refuses a name that is not valid', () => {
        assert.throws(() => new Option('a b', 'd'), error => {
            assert.equal(error.javaClass, 'java.lang.IllegalArgumentException');
            assert.equal(error.getMessage(), "The option 'a b' contains an illegal character : ' '.");
            return true;
        });
        assert.throws(() => new Option('', 'd'), error => {
            assert.equal(error.getMessage(), 'Empty option name.');
            return true;
        });
        assert.equal(validate(null), null);
    });

    it('insists on a name of some kind when it is built', () => {
        assert.throws(() => Option.builder().get(), error => {
            assert.equal(error.javaClass, 'java.lang.IllegalStateException');
            assert.equal(error.getMessage(), 'Either opt or longOpt must be specified');
            return true;
        });
    });

    it('collects the attributes its builder is given', () => {
        const option = Option.builder('o')
            .longOpt('opt')
            .desc('the description')
            .argName('ARG')
            .hasArgs()
            .required()
            .since('1.2')
            .type(INTEGER)
            .valueSeparator(';')
            .get();
        assert.equal(option.getArgName(), 'ARG');
        assert.equal(option.hasArgs(), true);
        assert.equal(option.getArgs(), UNLIMITED_VALUES);
        assert.equal(option.isRequired(), true);
        assert.equal(option.getSince(), '1.2');
        assert.equal(option.getType(), INTEGER);
        assert.equal(option.getValueSeparator(), ';');
        assert.equal(option.hasValueSeparator(), true);
        assert.equal(option.hasArgName(), true);
    });

    it('turns an optional argument into one argument', () => {
        const option = Option.builder('o').optionalArg(true).get();
        assert.equal(option.hasOptionalArg(), true);
        assert.equal(option.getArgs(), 1);
        assert.equal(Option.builder('o').get().getArgs(), UNINITIALIZED);
    });

    it('splits a value at the separator and stops at the number of arguments', () => {
        const option = Option.builder('o').numberOfArgs(2).valueSeparator('=').get();
        option.processValue('key=value=more');
        assert.deepEqual(option.getValuesList(), ['key', 'value=more']);
        assert.equal(option.getValue(), 'key');
        assert.equal(option.getValue(1), 'value=more');
        assert.equal(option.getValue('fallback'), 'key');
        assert.equal(option.acceptsArg(), false);
        assert.throws(() => option.processValue('one more'), error => {
            assert.equal(error.getMessage(), 'Cannot add value, list full.');
            return true;
        });
    });

    it('refuses a value when it takes none', () => {
        assert.throws(() => new Option('o', 'd').processValue('x'), error => {
            assert.equal(error.javaClass, 'java.lang.IllegalStateException');
            assert.equal(error.getMessage(), 'NO_ARGS_ALLOWED');
            return true;
        });
    });

    it('is not for a client to add a value to', () => {
        assert.throws(() => new Option('o', 'd').addValue('x'), error => {
            assert.equal(error.javaClass, 'java.lang.UnsupportedOperationException');
            return true;
        });
    });

    it('compares and hashes by its names', () => {
        const option = new Option('o', 'opt', false, 'one');
        assert.equal(option.equals(new Option('o', 'opt', true, 'another')), true);
        assert.equal(option.equals(new Option('o', 'other', false, 'one')), false);
        assert.equal(option.equals('o'), false);
        assert.equal(option.hashCode(), new Option('o', 'opt', true, 'another').hashCode());
    });

    it('clones its values', () => {
        const option = Option.builder('o').hasArgs().get();
        option.processValue('one');
        const copy = option.clone();
        copy.processValue('two');
        assert.deepEqual(option.getValuesList(), ['one']);
        assert.deepEqual(copy.getValuesList(), ['one', 'two']);
        assert.deepEqual(option.getValues(), ['one']);
        assert.equal(new Option('o', 'd').getValues(), null);
    });

    it('prints itself with its name, its arguments, its description and its type', () => {
        assert.equal(new Option('o', 'd').toString(), '[ Option o :: d :: class java.lang.String ]');
        assert.equal(new Option('o', true, 'd').toString(), '[ Option o [ARG] :: d :: class java.lang.String ]');
        assert.equal(Option.builder('o').hasArgs().get().toString(),
            '[ Option o[ARG...] :: null :: class java.lang.String ]');
        assert.equal(Option.builder('o').longOpt('opt').type(INTEGER).get().toString(),
            '[ Option o opt :: null :: class java.lang.Integer ]');
    });

    it('tells of its deprecation', () => {
        const plain = Option.builder('o').deprecated().get();
        assert.equal(plain.isDeprecated(), true);
        assert.equal(String(plain.getDeprecated()), 'Deprecated');
        assert.equal(plain.toDeprecatedString(), "Option 'o': Deprecated");
        const attributes = DeprecatedAttributes.builder()
            .setDescription('use -p')
            .setSince('1.1')
            .setForRemoval(true)
            .get();
        const described = Option.builder('o').longOpt('opt').deprecated(attributes).get();
        assert.equal(String(described.getDeprecated()), 'Deprecated for removal since 1.1: use -p');
        assert.equal(described.toDeprecatedString(), "Option 'o''opt': Deprecated for removal since 1.1: use -p");
        assert.equal(new Option('o', 'd').isDeprecated(), false);
        assert.equal(new Option('o', 'd').toDeprecatedString(), '');
    });
});

describe('DeprecatedAttributes', () => {
    it('leaves out what it was not told', () => {
        const attributes = DeprecatedAttributes.builder().get();
        assert.equal(attributes.getDescription(), '');
        assert.equal(attributes.getSince(), '');
        assert.equal(attributes.isForRemoval(), false);
        assert.equal(String(attributes), 'Deprecated');
    });

    it('prints what it was told', () => {
        assert.equal(String(DeprecatedAttributes.builder().setSince('2.0').get()), 'Deprecated since 2.0');
        assert.equal(String(DeprecatedAttributes.builder().setDescription('why').get()), 'Deprecated: why');
        assert.equal(String(DeprecatedAttributes.builder().setForRemoval(true).get()), 'Deprecated for removal');
    });
});

describe('OptionBuilder', () => {
    it('builds an option from the state it collected and resets itself', () => {
        withOptionBuilder(builder => {
            const option = builder.withLongOpt('opt').withDescription('d').hasArg()
                .withArgName('ARG').isRequired().create('o');
            assert.equal(option.getLongOpt(), 'opt');
            assert.equal(option.getArgName(), 'ARG');
            assert.equal(option.isRequired(), true);
            const next = builder.create('n');
            assert.equal(next.getLongOpt(), null);
            assert.equal(next.isRequired(), false);
            assert.equal(next.getArgs(), UNINITIALIZED);
        });
    });

    it('insists on a long name when it creates an option without a short one', () => {
        withOptionBuilder(builder => {
            assert.throws(() => builder.create(), error => {
                assert.equal(error.javaClass, 'java.lang.IllegalStateException');
                assert.equal(error.getMessage(), 'longopt missing');
                return true;
            });
        });
    });

    it('builds an option of optional arguments', () => {
        withOptionBuilder(builder => {
            const option = builder.hasOptionalArgs(2).create('o');
            assert.equal(option.getArgs(), 2);
            assert.equal(option.hasOptionalArg(), true);
        });
    });
});

describe('OptionGroup', () => {
    it('holds its options by their key', () => {
        const group = new OptionGroup()
            .addOption(new Option('x', 'ex'))
            .addOption(new Option(null, 'why', false, 'the why'));
        assert.deepEqual(group.getNames(), ['x', 'why']);
        assert.equal(group.getOptions().length, 2);
        assert.equal(group.isRequired(), false);
        assert.equal(group.isSelected(), false);
        assert.equal(String(group), '[-x ex, --why the why]');
    });

    it('selects one option and refuses another', () => {
        const group = new OptionGroup().addOption(new Option('x', 'ex')).addOption(new Option('y', 'why'));
        group.setSelected(new Option('x', 'ex'));
        assert.equal(group.getSelected(), 'x');
        assert.equal(group.isSelected(), true);
        assert.throws(() => group.setSelected(new Option('y', 'why')), error => {
            assert.equal(error.javaClass, 'org.apache.commons.cli.AlreadySelectedException');
            assert.equal(error.getMessage(),
                "The option 'y' was specified but an option from this group has already been selected: 'x'");
            assert.equal(error.getOptionGroup(), group);
            return true;
        });
        group.setSelected(null);
        assert.equal(group.isSelected(), false);
    });
});

describe('Options', () => {
    it('holds the options by their short and long names', () => {
        const options = new Options()
            .addOption('a', 'along', true, 'the a')
            .addOption('b', 'the b')
            .addOption(null, 'conly', false, 'the c');
        assert.equal(options.hasOption('a'), true);
        assert.equal(options.hasOption('-a'), true);
        assert.equal(options.hasOption('--along'), true);
        assert.equal(options.hasShortOption('a'), true);
        assert.equal(options.hasShortOption('along'), false);
        assert.equal(options.hasLongOption('along'), true);
        assert.equal(options.hasLongOption('a'), false);
        assert.equal(options.getOption('along').getOpt(), 'a');
        assert.equal(options.getOption('conly').getLongOpt(), 'conly');
        assert.equal(options.getOption('nope'), null);
        assert.deepEqual(options.getOptions().map(option => option.getKey()), ['a', 'b', 'conly']);
    });

    it('finds the long options a partial name matches', () => {
        const options = new Options()
            .addOption(null, 'version', false, 'the version')
            .addOption(null, 'verbose', false, 'be verbose');
        assert.deepEqual(options.getMatchingOptions('ver'), ['version', 'verbose']);
        assert.deepEqual(options.getMatchingOptions('--version'), ['version']);
        assert.deepEqual(options.getMatchingOptions('nope'), []);
    });

    it('collects the options that are required', () => {
        const options = new Options()
            .addRequiredOption('r', 'req', true, 'required')
            .addOption('o', 'optional');
        assert.deepEqual(options.getRequiredOptions(), ['r']);
    });

    it('takes the options of a group and makes them optional', () => {
        const group = new OptionGroup()
            .addOption(Option.builder('x').required().get())
            .addOption(new Option('y', 'why'));
        group.setRequired(true);
        const options = new Options().addOptionGroup(group);
        assert.deepEqual(options.getRequiredOptions(), [group]);
        assert.equal(options.getOption('x').isRequired(), false);
        assert.equal(options.getOptionGroup(options.getOption('y')), group);
    });

    it('takes the options of another instance and refuses a duplicate', () => {
        const options = new Options().addOption('a', 'the a');
        options.addOptions(new Options().addOption('b', 'the b'));
        assert.equal(options.hasOption('b'), true);
        assert.throws(() => options.addOptions(new Options().addOption('a', 'again')), error => {
            assert.equal(error.javaClass, 'java.lang.IllegalArgumentException');
            assert.equal(error.getMessage(), 'Duplicate key: a');
            return true;
        });
    });

    it('prints its short and its long options', () => {
        const options = new Options().addOption('a', 'along', false, 'the a');
        assert.equal(String(options), '[ Options: [ short {a=[ Option a along :: the a :: class java.lang.String ]} ]'
            + ' [ long {along=[ Option a along :: the a :: class java.lang.String ]} ]');
    });
});
