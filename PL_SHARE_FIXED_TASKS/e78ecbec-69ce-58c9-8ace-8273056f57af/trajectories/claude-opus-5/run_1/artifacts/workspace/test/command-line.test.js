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
 * Tests the command line: the values it reports, plain, typed and with defaults.
 *
 * @module
 */

import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import { CommandLine } from '../src/cli/CommandLine.js';
import { INTEGER } from '../src/java/classes.js';
import { Option } from '../src/cli/Option.js';
import { OptionGroup } from '../src/cli/OptionGroup.js';
import { printed } from './helpers.js';

/**
 * Builds an option with values.
 *
 * @param {string} opt the short name of the option.
 * @param {string[]} values the values of the option.
 * @param {import('../src/java/classes.js').JavaClass} [type] the type of the option.
 * @return {Option} the option.
 */
function withValues(opt, values, type) {
    const option = Option.builder(opt).hasArgs().type(type).get();
    values.forEach(value => option.processValue(value));
    return option;
}

describe('CommandLine', () => {
    it('reports the arguments it was given', () => {
        const line = CommandLine.builder().addArg('one').addArg(null).addArg('two').get();
        assert.deepEqual(line.getArgList(), ['one', 'two']);
        assert.deepEqual(line.getArgs(), ['one', 'two']);
    });

    it('reports an option by its short name, its long name and itself', () => {
        const option = Option.builder('o').longOpt('opt').hasArg().get();
        option.processValue('value');
        const line = CommandLine.builder().addOption(option).get();
        assert.equal(line.hasOption('o'), true);
        assert.equal(line.hasOption('-o'), true);
        assert.equal(line.hasOption('opt'), true);
        assert.equal(line.hasOption(option), true);
        assert.equal(line.hasOption('nope'), false);
        assert.equal(line.hasOption(null), false);
        assert.equal(line.getOptionValue('o'), 'value');
        assert.equal(line.getOptionValue(option), 'value');
        assert.deepEqual(line.getOptions().map(each => each.getKey()), ['o']);
        assert.deepEqual([...line.iterator()].map(each => each.getKey()), ['o']);
    });

    it('falls back on a default value or a supplier of one', () => {
        const line = CommandLine.builder().get();
        assert.equal(line.getOptionValue('nope'), null);
        assert.equal(line.getOptionValue('nope', 'fallback'), 'fallback');
        assert.equal(line.getOptionValue('nope', () => 'supplied'), 'supplied');
        assert.equal(line.getOptionValue('nope', null), null);
    });

    it('counts the times an option was given', () => {
        const first = withValues('o', ['one']);
        const second = withValues('o', ['two']);
        const line = CommandLine.builder().addOption(first).addOption(second).get();
        assert.equal(line.getOptionCount('o'), 2);
        assert.equal(line.getOptionCount(first), 2);
        assert.equal(line.getOptionCount('nope'), 0);
        assert.deepEqual(line.getOptionValues('o'), ['one', 'two']);
    });

    it('converts a value to the type of its option', () => {
        const line = CommandLine.builder().addOption(withValues('n', ['42', '7'], INTEGER)).get();
        assert.equal(String(line.getParsedOptionValue('n')), '42');
        assert.equal(line.getParsedOptionValue('n').javaClass, 'java.lang.Integer');
        assert.deepEqual(line.getParsedOptionValues('n').items.map(String), ['42', '7']);
        assert.equal(line.getParsedOptionValues('n').javaClass, '[Ljava.lang.Integer;');
    });

    it('wraps the failure of a conversion in a parse exception', () => {
        const line = CommandLine.builder().addOption(withValues('n', ['x'], INTEGER)).get();
        assert.throws(() => line.getParsedOptionValue('n'), error => {
            assert.equal(error.javaClass, 'org.apache.commons.cli.ParseException');
            assert.equal(error.getMessage(), 'java.lang.NumberFormatException: For input string: "x"');
            return true;
        });
    });

    it('reports a failed conversion of the deprecated query on standard error', () => {
        const line = CommandLine.builder().addOption(withValues('n', ['x'], INTEGER)).get();
        const output = printed(() => assert.equal(line.getOptionObject('n'), null));
        assert.equal(output.err, 'Exception found converting n to desired type:'
            + ' java.lang.NumberFormatException: For input string: "x"\n');
    });

    it('reads the values of an option as properties', () => {
        const line = CommandLine.builder().addOption(withValues('D', ['key', 'value', 'flag'])).get();
        const properties = line.getOptionProperties('D');
        assert.equal(properties.getProperty('key'), 'value');
        assert.equal(properties.getProperty('flag'), 'true');
        // The properties print in the order of the buckets of the hash map that holds them.
        assert.equal(String(properties), '{flag=true, key=value}');
    });

    it('answers for the option a group selected', () => {
        const option = withValues('o', ['value']);
        const group = new OptionGroup().addOption(option);
        const line = CommandLine.builder().addOption(option).get();
        assert.equal(line.hasOption(group), false);
        group.setSelected(option);
        assert.equal(line.hasOption(group), true);
        assert.equal(line.getOptionValue(group), 'value');
        assert.deepEqual(line.getOptionValues(group), ['value']);
        assert.equal(line.getOptionValue(new OptionGroup(), 'fallback'), 'fallback');
    });

    it('hands a deprecated option to its handler', () => {
        const option = Option.builder('d').deprecated().hasArg().get();
        option.processValue('value');
        const seen = [];
        const line = CommandLine.builder().addOption(option).setDeprecatedHandler(each => seen.push(each.getKey()))
            .get();
        assert.equal(line.getOptionValue('d'), 'value');
        assert.deepEqual(seen, ['d']);
    });

    it('prints the notice of a deprecated option to standard output by default', () => {
        const option = Option.builder('d').deprecated().get();
        const line = CommandLine.builder().addOption(option).get();
        const output = printed(() => assert.equal(line.hasOption('d'), true));
        assert.equal(output.out, "Option 'd': Deprecated\n");
    });

    it('says nothing when it has no handler', () => {
        const option = Option.builder('d').deprecated().get();
        const line = CommandLine.builder().addOption(option).setDeprecatedHandler(null).get();
        const output = printed(() => assert.equal(line.hasOption('d'), true));
        assert.equal(output.out, '');
    });
});
