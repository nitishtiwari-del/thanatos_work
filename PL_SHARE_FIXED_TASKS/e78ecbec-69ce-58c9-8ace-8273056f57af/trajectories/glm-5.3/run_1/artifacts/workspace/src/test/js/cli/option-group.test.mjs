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
 * The tests of OptionGroup, ported from OptionGroupTest.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { Options, Option, OptionBuilder, OptionGroup, PosixParser, Properties,
    AlreadySelectedException } from '../../../main/js/index.js';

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

/** The option set of the original's setUp(). */
function makeOptions() {
    const options = new Options();
    const file = new Option('f', 'file', false, 'file to process');
    const dir = new Option('d', 'directory', false, 'directory to process');
    const optionGroup1 = new OptionGroup();
    optionGroup1.addOption(file);
    optionGroup1.addOption(dir);
    options.addOptionGroup(optionGroup1);

    const section = new Option('s', 'section', false, 'section to process');
    const chapter = new Option('c', 'chapter', false, 'chapter to process');
    const optionGroup2 = new OptionGroup();
    optionGroup2.addOption(section);
    optionGroup2.addOption(chapter);

    options.addOptionGroup(optionGroup2);

    const importOpt = new Option(null, 'import', false, 'section to process');
    const exportOpt = new Option(null, 'export', false, 'chapter to process');
    const optionGroup3 = new OptionGroup();
    optionGroup3.addOption(importOpt);
    optionGroup3.addOption(exportOpt);
    options.addOptionGroup(optionGroup3);

    options.addOption('r', 'revision', false, 'revision number');
    return options;
}

/** The parser of the original test, a fresh one for every test. */
function parser() {
    return new PosixParser();
}

test('testGetNames', () => {
    const optionGroup = new OptionGroup();
    assert.ok(!optionGroup.isSelected());
    optionGroup.addOption(OptionBuilder.create('a'));
    optionGroup.addOption(OptionBuilder.create('b'));
    assert.notEqual(optionGroup.getNames(), null, 'null names');
    assert.equal(optionGroup.getNames().length, 2);
    assert.ok(optionGroup.getNames().includes('a'));
    assert.ok(optionGroup.getNames().includes('b'));
});

test('testNoOptionsExtraArgs', () => {
    const args = ['arg1', 'arg2'];
    const cl = parser().parse(makeOptions(), args);
    assert.ok(!cl.hasOptionByName('r'), 'Confirm -r is NOT set');
    assert.ok(!cl.hasOptionByName('f'), 'Confirm -f is NOT set');
    assert.ok(!cl.hasOptionByName('d'), 'Confirm -d is NOT set');
    assert.ok(!cl.hasOptionByName('s'), 'Confirm -s is NOT set');
    assert.ok(!cl.hasOptionByName('c'), 'Confirm -c is NOT set');
    assert.equal(cl.getArgList().length, 2, 'Confirm TWO extra args');
});

test('testSingleLongOption', () => {
    const args = ['--file'];
    const cl = parser().parse(makeOptions(), args);
    assert.ok(!cl.hasOptionByName('r'), 'Confirm -r is NOT set');
    assert.ok(cl.hasOptionByName('f'), 'Confirm -f is set');
    assert.ok(!cl.hasOptionByName('d'), 'Confirm -d is NOT set');
    assert.ok(!cl.hasOptionByName('s'), 'Confirm -s is NOT set');
    assert.ok(!cl.hasOptionByName('c'), 'Confirm -c is NOT set');
    assert.equal(cl.getArgList().length, 0, 'Confirm no extra args');
});

test('testSingleOption', () => {
    const args = ['-r'];
    const cl = parser().parse(makeOptions(), args);
    assert.ok(cl.hasOptionByName('r'), 'Confirm -r is set');
    assert.ok(!cl.hasOptionByName('f'), 'Confirm -f is NOT set');
    assert.ok(!cl.hasOptionByName('d'), 'Confirm -d is NOT set');
    assert.ok(!cl.hasOptionByName('s'), 'Confirm -s is NOT set');
    assert.ok(!cl.hasOptionByName('c'), 'Confirm -c is NOT set');
    assert.equal(cl.getArgList().length, 0, 'Confirm no extra args');
});

test('testSingleOptionFromGroup', () => {
    const args = ['-f'];
    const cl = parser().parse(makeOptions(), args);
    assert.ok(!cl.hasOptionByName('r'), 'Confirm -r is NOT set');
    assert.ok(cl.hasOptionByName('f'), 'Confirm -f is set');
    assert.ok(!cl.hasOptionByName('d'), 'Confirm -d is NOT set');
    assert.ok(!cl.hasOptionByName('s'), 'Confirm -s is NOT set');
    assert.ok(!cl.hasOptionByName('c'), 'Confirm -c is NOT set');
    assert.equal(cl.getArgList().length, 0, 'Confirm no extra args');
});

test('testToString', () => {
    const optionGroup1 = new OptionGroup();
    optionGroup1.addOption(new Option(null, 'foo', false, 'Foo'));
    optionGroup1.addOption(new Option(null, 'bar', false, 'Bar'));
    const string1 = optionGroup1.toString();
    assert.ok(string1 === '[--bar Bar, --foo Foo]' || string1 === '[--foo Foo, --bar Bar]',
        'toString of a long-only group: ' + string1);
    const optionGroup2 = new OptionGroup();
    optionGroup2.addOption(new Option('f', 'foo', false, 'Foo'));
    optionGroup2.addOption(new Option('b', 'bar', false, 'Bar'));
    const string2 = optionGroup2.toString();
    assert.ok(string2 === '[-b Bar, -f Foo]' || string2 === '[-f Foo, -b Bar]',
        'toString of a mixed group: ' + string2);
});

test('testTwoLongOptionsFromGroup', () => {
    const args = ['--file', '--directory'];
    const e = assertThrows(() => parser().parse(makeOptions(), args), AlreadySelectedException);
    assert.notEqual(e.getOptionGroup(), null, 'null option group');
    assert.ok(e.getOptionGroup().isSelected());
    assert.equal(e.getOptionGroup().getSelected(), 'f', 'selected option');
    assert.equal(e.getOption().getOpt(), 'd', 'option');
});

test('testTwoOptionsFromDifferentGroup', () => {
    const args = ['-f', '-s'];
    const cl = parser().parse(makeOptions(), args);
    assert.ok(!cl.hasOptionByName('r'), 'Confirm -r is NOT set');
    assert.ok(cl.hasOptionByName('f'), 'Confirm -f is set');
    assert.ok(!cl.hasOptionByName('d'), 'Confirm -d is NOT set');
    assert.ok(cl.hasOptionByName('s'), 'Confirm -s is set');
    assert.ok(!cl.hasOptionByName('c'), 'Confirm -c is NOT set');
    assert.equal(cl.getArgList().length, 0, 'Confirm NO extra args');
});

test('testTwoOptionsFromGroup', () => {
    const args = ['-f', '-d'];
    const e = assertThrows(() => parser().parse(makeOptions(), args), AlreadySelectedException);
    assert.notEqual(e.getOptionGroup(), null, 'null option group');
    assert.ok(e.getOptionGroup().isSelected());
    assert.equal(e.getOptionGroup().getSelected(), 'f', 'selected option');
    assert.equal(e.getOption().getOpt(), 'd', 'option');
});

test('testTwoOptionsFromGroupWithProperties', () => {
    const args = ['-f'];
    const properties = new Properties();
    properties.put('d', 'true');
    const cl = parser().parseWithProperties(makeOptions(), args, properties);
    assert.ok(cl.hasOptionByName('f'));
    assert.ok(!cl.hasOptionByName('d'));
});

test('testTwoValidLongOptions', () => {
    const args = ['--revision', '--file'];
    const cl = parser().parse(makeOptions(), args);
    assert.ok(cl.hasOptionByName('r'), 'Confirm -r is set');
    assert.ok(cl.hasOptionByName('f'), 'Confirm -f is set');
    assert.ok(!cl.hasOptionByName('d'), 'Confirm -d is NOT set');
    assert.ok(!cl.hasOptionByName('s'), 'Confirm -s is NOT set');
    assert.ok(!cl.hasOptionByName('c'), 'Confirm -c is NOT set');
    assert.equal(cl.getArgList().length, 0, 'Confirm no extra args');
});

test('testTwoValidOptions', () => {
    const args = ['-r', '-f'];
    const cl = parser().parse(makeOptions(), args);
    assert.ok(cl.hasOptionByName('r'), 'Confirm -r is set');
    assert.ok(cl.hasOptionByName('f'), 'Confirm -f is set');
    assert.ok(!cl.hasOptionByName('d'), 'Confirm -d is NOT set');
    assert.ok(!cl.hasOptionByName('s'), 'Confirm -s is NOT set');
    assert.ok(!cl.hasOptionByName('c'), 'Confirm -c is NOT set');
    assert.equal(cl.getArgList().length, 0, 'Confirm no extra args');
});

test('testValidLongOnlyOptions', () => {
    const cl1 = parser().parse(makeOptions(), ['--export']);
    assert.ok(cl1.hasOptionByName('export'), 'Confirm --export is set');
    const cl2 = parser().parse(makeOptions(), ['--import']);
    assert.ok(cl2.hasOptionByName('import'), 'Confirm --import is set');
});
