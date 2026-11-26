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
 * The tests of the parse exceptions, ported from AlreadySelectedExceptionTest,
 * MissingOptionExceptionTest, ParseExceptionTest and
 * UnrecognizedOptionExceptionTest.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { AlreadySelectedException, MissingOptionException, ParseException, UnrecognizedOptionException,
    Option, OptionGroup } from '../../../main/js/index.js';
import { NamedError } from '../../../main/js/java/errors.js';

test('AlreadySelectedExceptionTest testConstructor', () => {
    assert.equal(new AlreadySelectedException('a').message, 'a');
    assert.equal(new AlreadySelectedException('a').getOption(), null);
    const option = new Option('a', 'd');
    const optionGroup = new OptionGroup();
    assert.notEqual(new AlreadySelectedException(optionGroup, option).message, null);
    assert.equal(new AlreadySelectedException(optionGroup, option).getOption(), option);
    assert.equal(new AlreadySelectedException(optionGroup, option).getOptionGroup(), optionGroup);
});

test('MissingOptionExceptionTest testGetMessage', () => {
    const originalList = ['optA', 'optB'];
    const exception = new MissingOptionException(originalList);
    assert.equal(exception.message, 'Missing required options: optA, optB');
    assert.equal(new MissingOptionException([]).message, 'Missing required options: ');
});

test('MissingOptionExceptionTest testGetMissingOptions', () => {
    const originalList = ['optA', 'optB'];
    const exception = new MissingOptionException(originalList);
    assert.deepEqual(exception.getMissingOptions(), ['optA', 'optB']);
});

test('ParseExceptionTest testConstructor', () => {
    assert.equal(new ParseException('a').message, 'a');
    const t = new NamedError('java.io.IOException', null);
    assert.equal(new ParseException(t).getCause(), t);
    assert.equal(ParseException.wrap(t).getCause(), t);
    const pe = new ParseException('A');
    assert.equal(ParseException.wrap(pe), pe);
});

test('UnrecognizedOptionExceptionTest testConstructor', () => {
    assert.equal(new UnrecognizedOptionException('a').message, 'a');
    assert.equal(new UnrecognizedOptionException('a', 'b').message, 'a');
    assert.equal(new UnrecognizedOptionException('a', 'b').getOption(), 'b');
});
