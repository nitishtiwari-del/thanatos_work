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
 * The tests of the arguments that look like options, ported from
 * ArgumentIsOptionTest.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { Options, PosixParser } from '../../../main/js/index.js';

/** The options and the parser of the original's setUp. */
function setUp() {
    const options = new Options()
        .addOption('p', false, 'Option p')
        .addOption('attr', true, 'Option accepts argument');
    const parser = new PosixParser();
    return { options, parser };
}

test('testOption', () => {
    const { options, parser } = setUp();
    const args = ['-p'];
    const cl = parser.parse(options, args);
    assert.ok(cl.hasOptionByName('p'), 'Confirm -p is set');
    assert.ok(!cl.hasOptionByName('attr'), 'Confirm -attr is not set');
    assert.equal(cl.getArgs().length, 0, 'Confirm all arguments recognized');
});

test('testOptionAndOptionWithArgument', () => {
    const { options, parser } = setUp();
    const args = ['-p', '-attr', 'p'];
    const cl = parser.parse(options, args);
    assert.ok(cl.hasOptionByName('p'), 'Confirm -p is set');
    assert.ok(cl.hasOptionByName('attr'), 'Confirm -attr is set');
    assert.equal(cl.getOptionValueByName('attr'), 'p', 'Confirm arg of -attr');
    assert.equal(cl.getArgs().length, 0, 'Confirm all arguments recognized');
});

test('testOptionWithArgument', () => {
    const { options, parser } = setUp();
    const args = ['-attr', 'p'];
    const cl = parser.parse(options, args);
    assert.ok(!cl.hasOptionByName('p'), 'Confirm -p is set');
    assert.ok(cl.hasOptionByName('attr'), 'Confirm -attr is set');
    assert.equal(cl.getOptionValueByName('attr'), 'p', 'Confirm arg of -attr');
    assert.equal(cl.getArgs().length, 0, 'Confirm all arguments recognized');
});
