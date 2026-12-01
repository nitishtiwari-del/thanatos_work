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
 * The tests of the example WeirdOptionFormat, which builds a table with a
 * column for every property of the options. The original has no test of its
 * own; these check the table the example's apply builds and that the APT
 * example renders it.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { WeirdOptionFormat } from './weird-option-format.mjs';
import { AptHelpAppendable } from './apt-help-appendable.mjs';
import { Option, Options, DefaultParser, CLASS_INTEGER } from '../../../main/js/index.js';

test('testWeirdOptionFormat', () => {
    const underTest = new WeirdOptionFormat();
    // the original builds the table of the options a parse has filled the
    // values of, as the Type column shows the option's value
    const options = new Options()
        .addOption(Option.builder('a').longOpt('alpha').required().hasArg().argName('letter')
            .type(CLASS_INTEGER).desc('The first').get())
        .addOption(Option.builder().longOpt('beta').deprecated().desc('The second').get());
    const cmd = new DefaultParser().parse(options, ['-a', '1']);
    const table = underTest.apply(cmd.getOptions());
    assert.deepEqual(table.headers(),
        ['Opt', 'Since', 'Required', 'LongOpt', 'Deprecated', 'Arg Name', 'Type', 'Description']);
    assert.equal(table.rows().length, 1);
    assert.deepEqual(table.rows()[0], ['a', '--', 'T', 'alpha', 'F', 'letter', '1', 'The first']);
    assert.equal(table.caption(), '');
});

test('testWeirdOptionFormatInHelp', () => {
    let sb = '';
    const apt = new AptHelpAppendable({ append(text) { sb += text; return this; } });
    const underTest = new WeirdOptionFormat();
    const options = new Options().addOption(Option.builder('a').longOpt('alpha').hasArg()
        .argName('letter').desc('The first').get());
    const cmd = new DefaultParser().parse(options, ['-a', '1']);
    apt.appendTable(underTest.apply(cmd.getOptions()));
    assert.ok(sb.includes('| a | -- | F | alpha | F | letter | 1 | The first |'));
});
