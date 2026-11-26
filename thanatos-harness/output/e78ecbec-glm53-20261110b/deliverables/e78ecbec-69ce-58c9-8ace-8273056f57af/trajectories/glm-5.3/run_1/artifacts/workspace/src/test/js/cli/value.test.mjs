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
 * The tests of the option values a parse reports, ported from ValueTest: the
 * parameterized tests run with both parsers the original runs them with.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { DefaultParser, PosixParser, Options, Option, OptionBuilder } from '../../../main/js/index.js';

/** The option set of the original's setUp(). */
function makeOpts() {
    const opts = new Options();
    opts.addOption('a', false, 'toggle -a');
    opts.addOption('b', true, 'set -b');
    opts.addOption('c', 'c', false, 'toggle -c');
    opts.addOption('d', 'd', true, 'set -d');

    opts.addOption(OptionBuilder.hasOptionalArg().create('e'));
    opts.addOption(OptionBuilder.hasOptionalArg().withLongOpt('fish').create());
    opts.addOption(OptionBuilder.hasOptionalArgs().withLongOpt('gravy').create());
    opts.addOption(OptionBuilder.hasOptionalArgs(2).withLongOpt('hide').create());
    opts.addOption(OptionBuilder.hasOptionalArgs(2).create('i'));
    opts.addOption(OptionBuilder.hasOptionalArgs().create('j'));
    opts.addOption(Option.builder().option('v').hasArg().valueSeparator().get());
    return opts;
}

/** The command line of the original's setUp(), parsed with the PosixParser. */
function setUpCommandLine() {
    const opts = makeOpts();
    const args = ['-a', '-b', 'foo', '--c', '--d', 'bar'];
    return { opts, cl: new PosixParser().parse(opts, args) };
}

/** The parsers the original's parameterized tests run with. */
function parsers() {
    return [new DefaultParser(), new PosixParser()];
}

test('testLongNoArg', () => {
    const { cl } = setUpCommandLine();
    assert.ok(cl.hasOptionByName('c'));
    assert.equal(cl.getOptionValueByName('c'), null);
});

test('testLongNoArgWithOption', () => {
    const { opts, cl } = setUpCommandLine();
    assert.ok(cl.hasOption(opts.getOption('c')));
    assert.equal(cl.getOptionValue(opts.getOption('c')), null);
});

test('testLongOptionalArgValue', () => {
    for (const parser of parsers()) {
        const opts = makeOpts();
        const args = ['--fish', 'face'];
        const cmd = parser.parse(opts, args);
        assert.ok(cmd.hasOptionByName('fish'), parser.constructor.name);
        assert.equal(cmd.getOptionValueByName('fish'), 'face', parser.constructor.name);
    }
});

test('testLongOptionalArgValues', () => {
    for (const parser of parsers()) {
        const opts = makeOpts();
        const args = ['--gravy', 'gold', 'garden'];
        const cmd = parser.parse(opts, args);
        assert.equal(cmd.getOptionValuesOf(null), null);
        assert.equal(cmd.getOptionValuesByName(null), null);
        assert.ok(cmd.hasOptionByName('gravy'), parser.constructor.name);
        assert.equal(cmd.getOptionValueByName('gravy'), 'gold', parser.constructor.name);
        assert.equal(cmd.getOptionValuesByName('gravy')[0], 'gold', parser.constructor.name);
        assert.equal(cmd.getOptionValuesByName('gravy')[1], 'garden', parser.constructor.name);
        assert.equal(cmd.getArgs().length, 0, parser.constructor.name);
    }
});

test('testLongOptionalArgValuesWithOption', () => {
    for (const parser of parsers()) {
        const opts = makeOpts();
        const args = ['--gravy', 'gold', 'garden'];
        const cmd = parser.parse(opts, args);
        assert.equal(cmd.getOptionValuesOf(null), null);
        assert.equal(cmd.getOptionValuesByName(null), null);
        assert.ok(cmd.hasOption(opts.getOption('gravy')), parser.constructor.name);
        assert.equal(cmd.getOptionValue(opts.getOption('gravy')), 'gold', parser.constructor.name);
        assert.equal(cmd.getOptionValuesOf(opts.getOption('gravy'))[0], 'gold', parser.constructor.name);
        assert.equal(cmd.getOptionValuesOf(opts.getOption('gravy'))[1], 'garden', parser.constructor.name);
        assert.equal(cmd.getArgs().length, 0, parser.constructor.name);
    }
});

test('testLongOptionalArgValueWithOption', () => {
    for (const parser of parsers()) {
        const opts = makeOpts();
        const args = ['--fish', 'face'];
        const cmd = parser.parse(opts, args);
        assert.ok(cmd.hasOption(opts.getOption('fish')), parser.constructor.name);
        assert.equal(cmd.getOptionValue(opts.getOption('fish')), 'face', parser.constructor.name);
    }
});

test('testLongOptionalNArgValues', () => {
    for (const parser of parsers()) {
        const opts = makeOpts();
        const args = ['--hide', 'house', 'hair', 'head'];
        const cmd = parser.parse(opts, args);
        assert.ok(cmd.hasOptionByName('hide'), parser.constructor.name);
        assert.equal(cmd.getOptionValueByName('hide'), 'house', parser.constructor.name);
        assert.equal(cmd.getOptionValuesByName('hide')[0], 'house', parser.constructor.name);
        assert.equal(cmd.getOptionValuesByName('hide')[1], 'hair', parser.constructor.name);
        assert.equal(cmd.getArgs().length, 1, parser.constructor.name);
        assert.equal(cmd.getArgs()[0], 'head', parser.constructor.name);
    }
});

test('testLongOptionalNArgValuesWithOption', () => {
    for (const parser of parsers()) {
        const opts = makeOpts();
        const cmd = parser.parse(opts, ['--hide', 'house', 'hair', 'head']);
        assert.equal(cmd.getOptionValuesOf(null), null);
        assert.equal(cmd.getOptionValuesByName(null), null);
        assert.ok(cmd.hasOption(opts.getOption('hide')), parser.constructor.name);
        assert.equal(cmd.getOptionValue(opts.getOption('hide')), 'house', parser.constructor.name);
        assert.equal(cmd.getOptionValuesOf(opts.getOption('hide'))[0], 'house', parser.constructor.name);
        assert.equal(cmd.getOptionValuesOf(opts.getOption('hide'))[1], 'hair', parser.constructor.name);
        assert.equal(cmd.getArgs().length, 1, parser.constructor.name);
        assert.equal(cmd.getArgs()[0], 'head', parser.constructor.name);
    }
});

test('testLongOptionalNoValue', () => {
    for (const parser of parsers()) {
        const opts = makeOpts();
        const args = ['--fish'];
        const cmd = parser.parse(opts, args);
        assert.ok(cmd.hasOptionByName('fish'), parser.constructor.name);
        assert.equal(cmd.getOptionValueByName('fish'), null, parser.constructor.name);
    }
});

test('testLongOptionalNoValueWithOption', () => {
    for (const parser of parsers()) {
        const opts = makeOpts();
        const args = ['--fish'];
        const cmd = parser.parse(opts, args);
        assert.ok(cmd.hasOption(opts.getOption('fish')), parser.constructor.name);
        assert.equal(cmd.getOptionValue(opts.getOption('fish')), null, parser.constructor.name);
    }
});

test('testLongWithArg', () => {
    const { cl } = setUpCommandLine();
    assert.ok(cl.hasOptionByName('d'));
    assert.notEqual(cl.getOptionValueByName('d'), null);
    assert.equal(cl.getOptionValueByName('d'), 'bar');
});

test('testLongWithArgWithOption', () => {
    const { opts, cl } = setUpCommandLine();
    assert.ok(cl.hasOption(opts.getOption('d')));
    assert.notEqual(cl.getOptionValue(opts.getOption('d')), null);
    assert.equal(cl.getOptionValue(opts.getOption('d')), 'bar');
});

test('testShortNoArg', () => {
    const { cl } = setUpCommandLine();
    assert.ok(cl.hasOptionByName('a'));
    assert.equal(cl.getOptionValueByName('a'), null);
});

test('testShortNoArgWithOption', () => {
    const { opts, cl } = setUpCommandLine();
    assert.ok(cl.hasOption(opts.getOption('a')));
    assert.equal(cl.getOptionValue(opts.getOption('a')), null);
});

test('testShortOptionalArgNoValue', () => {
    for (const parser of parsers()) {
        const opts = makeOpts();
        const args = ['-e'];
        const cmd = parser.parse(opts, args);
        assert.ok(cmd.hasOptionByName('e'), parser.constructor.name);
        assert.equal(cmd.getOptionValueByName('e'), null, parser.constructor.name);
    }
});

test('testShortOptionalArgNoValueWithOption', () => {
    for (const parser of parsers()) {
        const opts = makeOpts();
        const args = ['-e'];
        const cmd = parser.parse(opts, args);
        assert.ok(cmd.hasOption(opts.getOption('e')), parser.constructor.name);
        assert.equal(cmd.getOptionValue(opts.getOption('e')), null, parser.constructor.name);
    }
});

test('testShortOptionalArgValue', () => {
    for (const parser of parsers()) {
        const opts = makeOpts();
        const args = ['-e', 'everything'];
        const cmd = parser.parse(opts, args);
        assert.ok(cmd.hasOptionByName('e'), parser.constructor.name);
        assert.equal(cmd.getOptionValueByName('e'), 'everything', parser.constructor.name);
    }
});

test('testShortOptionalArgValues', () => {
    for (const parser of parsers()) {
        const opts = makeOpts();
        const args = ['-j', 'ink', 'idea'];
        const cmd = parser.parse(opts, args);
        assert.ok(cmd.hasOptionByName('j'), parser.constructor.name);
        assert.equal(cmd.getOptionValueByName('j'), 'ink', parser.constructor.name);
        assert.equal(cmd.getOptionValuesByName('j')[0], 'ink', parser.constructor.name);
        assert.equal(cmd.getOptionValuesByName('j')[1], 'idea', parser.constructor.name);
        assert.equal(cmd.getArgs().length, 0, parser.constructor.name);
    }
});

test('testShortOptionalArgValuesWithOption', () => {
    for (const parser of parsers()) {
        const opts = makeOpts();
        const args = ['-j', 'ink', 'idea'];
        const cmd = parser.parse(opts, args);
        assert.equal(cmd.getOptionValuesOf(null), null);
        assert.equal(cmd.getOptionValuesByName(null), null);
        assert.ok(cmd.hasOption(opts.getOption('j')), parser.constructor.name);
        assert.equal(cmd.getOptionValue(opts.getOption('j')), 'ink', parser.constructor.name);
        assert.equal(cmd.getOptionValuesOf(opts.getOption('j'))[0], 'ink', parser.constructor.name);
        assert.equal(cmd.getOptionValuesOf(opts.getOption('j'))[1], 'idea', parser.constructor.name);
        assert.equal(cmd.getArgs().length, 0, parser.constructor.name);
    }
});

test('testShortOptionalArgValueWithOption', () => {
    for (const parser of parsers()) {
        const opts = makeOpts();
        const args = ['-e', 'everything'];
        const cmd = parser.parse(opts, args);
        assert.equal(cmd.getOptionValuesOf(null), null);
        assert.equal(cmd.getOptionValuesByName(null), null);
        assert.ok(cmd.hasOption(opts.getOption('e')), parser.constructor.name);
        assert.equal(cmd.getOptionValue(opts.getOption('e')), 'everything', parser.constructor.name);
    }
});

test('testShortOptionalNArgValues', () => {
    for (const parser of parsers()) {
        const opts = makeOpts();
        const args = ['-i', 'ink', 'idea', 'isotope', 'ice'];
        const cmd = parser.parse(opts, args);
        assert.equal(cmd.getOptionValuesOf(null), null);
        assert.equal(cmd.getOptionValuesByName(null), null);
        assert.ok(cmd.hasOptionByName('i'), parser.constructor.name);
        assert.equal(cmd.getOptionValueByName('i'), 'ink', parser.constructor.name);
        assert.equal(cmd.getOptionValuesByName('i')[0], 'ink', parser.constructor.name);
        assert.equal(cmd.getOptionValuesByName('i')[1], 'idea', parser.constructor.name);
        assert.equal(cmd.getArgs().length, 2, parser.constructor.name);
        assert.equal(cmd.getArgs()[0], 'isotope', parser.constructor.name);
        assert.equal(cmd.getArgs()[1], 'ice', parser.constructor.name);
    }
});

test('testShortOptionalNArgValuesSeparated', () => {
    const opts = makeOpts();
    const args = ['-v=ink', '-v=idea', '-v=isotope', '-v=ice'];
    const parser = new DefaultParser();
    const cmd = parser.parse(opts, args);
    assert.equal(cmd.getOptionValuesOf(null), null);
    assert.equal(cmd.getOptionValuesByName(null), null);
    assert.ok(cmd.hasOptionByName('v'));
    assert.equal(cmd.getOptionValueByName('v'), 'ink');
    assert.equal(cmd.getOptionValuesByName('v')[0], 'ink');
    assert.equal(cmd.getOptionValuesByName('v')[1], 'idea');
    assert.equal(cmd.getOptionValuesByName('v')[2], 'isotope');
    assert.equal(cmd.getOptionValuesByName('v')[3], 'ice');
});

test('testShortOptionalNArgValuesWithOption', () => {
    const opts = makeOpts();
    const args = ['-i', 'ink', 'idea', 'isotope', 'ice'];
    const parser = new PosixParser();
    const cmd = parser.parse(opts, args);
    assert.equal(cmd.getOptionValuesOf(null), null);
    assert.equal(cmd.getOptionValuesByName(null), null);
    assert.ok(cmd.hasOptionByName('i'));
    assert.equal(cmd.getOptionValue(opts.getOption('i')), 'ink');
    assert.equal(cmd.getOptionValuesOf(opts.getOption('i'))[0], 'ink');
    assert.equal(cmd.getOptionValuesOf(opts.getOption('i'))[1], 'idea');
    assert.equal(cmd.getArgs().length, 2);
    assert.equal(cmd.getArgs()[0], 'isotope');
    assert.equal(cmd.getArgs()[1], 'ice');
});

test('testShortWithArg', () => {
    const { cl } = setUpCommandLine();
    assert.ok(cl.hasOptionByName('b'));
    assert.notEqual(cl.getOptionValueByName('b'), null);
    assert.equal(cl.getOptionValueByName('b'), 'foo');
});

test('testShortWithArgWithOption', () => {
    const { opts, cl } = setUpCommandLine();
    assert.ok(cl.hasOption(opts.getOption('b')));
    assert.notEqual(cl.getOptionValue(opts.getOption('b')), null);
    assert.equal(cl.getOptionValue(opts.getOption('b')), 'foo');
});
