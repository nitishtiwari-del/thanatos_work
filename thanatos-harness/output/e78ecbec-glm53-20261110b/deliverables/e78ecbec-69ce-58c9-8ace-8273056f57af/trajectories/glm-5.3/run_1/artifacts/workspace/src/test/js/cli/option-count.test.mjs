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
 * The tests of the number of times an option is set, ported from
 * OptionCountTest.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { DefaultParser, Option, Options } from '../../../main/js/index.js';

const VERBOSITY = new Option('v', 'verbosity: use multiple times for more');
const OPTIONS = new Options().addOption(VERBOSITY);

test('testFiveSwitchesMixed', () => {
    const cmdLine = new DefaultParser().parse(OPTIONS, ['-v', '-vvv', '-v']);
    assert.equal(cmdLine.getOptionCount(VERBOSITY), 5);
});

test('testNoSwitch', () => {
    const cmdLine = new DefaultParser().parse(OPTIONS, []);
    assert.equal(cmdLine.getOptionCount(VERBOSITY), 0);
});

test('testOneSwitch', () => {
    const cmdLine = new DefaultParser().parse(OPTIONS, ['-v']);
    assert.equal(cmdLine.getOptionCount(VERBOSITY), 1);
    assert.equal(cmdLine.getOptionCountByName('v'), 1);
    assert.equal(cmdLine.getOptionCountChar('v'), 1);
});

test('testThreeSwitches', () => {
    const cmdLine = new DefaultParser().parse(OPTIONS, ['-v', '-v', '-v']);
    assert.equal(cmdLine.getOptionCount(VERBOSITY), 3);
});

test('testThreeSwitchesCompact', () => {
    const cmdLine = new DefaultParser().parse(OPTIONS, ['-vvv']);
    assert.equal(cmdLine.getOptionCount(VERBOSITY), 3);
});
