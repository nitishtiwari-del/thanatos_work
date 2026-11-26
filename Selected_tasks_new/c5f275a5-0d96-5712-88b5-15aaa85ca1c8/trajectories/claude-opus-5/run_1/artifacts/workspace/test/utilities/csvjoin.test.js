'use strict';

const test = require('node:test');
const assert = require('node:assert');
const fs = require('node:fs');

const { CSVJoin } = require('../../lib/utilities/csvjoin.js');
const utils = require('../utils.js');

const { assertRows, assertError, getOutput } = utils;

function lineCount(args) {
    return getOutput(CSVJoin, args).split('\n').filter((line) => line !== '').length;
}

utils.emptyFileTests(test, CSVJoin, ['examples/dummy.csv', '-']);

test('launch_new_instance', () => {
    getOutput(CSVJoin, ['examples/join_a.csv', 'examples/join_b.csv']);
});

test('options', () => {
    assertError(
        CSVJoin,
        ['-c1,2'],
        'The number of join column names must match the number of files, or be a single column name that exists in ' +
            'all files.'
    );
    assertError(CSVJoin, ['-c', '1', '--left', '--right'], 'It is not valid to specify both a left and a right join.');
});

test('join_options', () => {
    for (const option of ['--left', '--right', '--outer']) {
        assertError(CSVJoin, [option], 'You must provide join column names when performing an outer join.');
    }
});

test('sequential', () => {
    assert.strictEqual(lineCount(['examples/join_a.csv', 'examples/join_b.csv']), 4);
});

test('inner', () => {
    assert.strictEqual(lineCount(['-c', 'a', 'examples/join_a.csv', 'examples/join_b.csv']), 3);
});

test('left', () => {
    assert.strictEqual(lineCount(['-c', 'a', '--left', 'examples/join_a.csv', 'examples/join_b.csv']), 5);
});

test('right', () => {
    assert.strictEqual(lineCount(['-c', 'a', '--right', 'examples/join_a.csv', 'examples/join_b.csv']), 4);
});

test('right_indices', () => {
    assert.strictEqual(lineCount(['-c', '1,4', '--right', 'examples/join_a.csv', 'examples/blanks.csv']), 2);
});

test('outer', () => {
    assert.strictEqual(lineCount(['-c', 'a', '--outer', 'examples/join_a.csv', 'examples/join_b.csv']), 6);
});

test('left_short_columns', () => {
    const output = getOutput(CSVJoin, ['-c', 'a', 'examples/join_a_short.csv', 'examples/join_b.csv']);
    assert.strictEqual(output, fs.readFileSync('examples/join_short.csv', 'utf8'));
});

test('single', () => {
    assertRows(CSVJoin, ['examples/dummy.csv', '--no-inference'], [
        ['a', 'b', 'c'],
        ['1', '2', '3'],
    ]);
});

test('no_blanks', () => {
    assertRows(CSVJoin, ['examples/blanks.csv', 'examples/blanks.csv'], [
        ['a', 'b', 'c', 'd', 'e', 'f', 'a2', 'b2', 'c2', 'd2', 'e2', 'f2'],
        ['', '', '', '', '', '', '', '', '', '', '', ''],
    ]);
});

test('blanks', () => {
    assertRows(CSVJoin, ['--blanks', 'examples/blanks.csv', 'examples/blanks.csv'], [
        ['a', 'b', 'c', 'd', 'e', 'f', 'a2', 'b2', 'c2', 'd2', 'e2', 'f2'],
        ['', 'NA', 'N/A', 'NONE', 'NULL', '.', '', 'NA', 'N/A', 'NONE', 'NULL', '.'],
    ]);
});

test('no_header_row', () => {
    assert.strictEqual(
        lineCount(['-c', '1', '--no-header-row', 'examples/join_a.csv', 'examples/join_no_header_row.csv']),
        3
    );
});

test('no_inference', () => {
    assertRows(CSVJoin, ['--no-inference', 'examples/join_a.csv', 'examples/join_short.csv'], [
        ['a', 'b', 'c', 'a2', 'b2', 'c2', 'b2_2', 'c2_2'],
        ['1', 'b', 'c', '1', 'b', '', 'b', 'c'],
        ['2', 'b', 'c', '1', 'b', '', 'b', 'c'],
        ['3', 'b', 'c', '', '', '', '', ''],
    ]);
});

test('sniff_limit_no_limit', () => {
    assertRows(CSVJoin, ['examples/join_a.csv', 'examples/sniff_limit.csv'], [
        ['a', 'b', 'c', 'a2', 'b2', 'c2'],
        ['1', 'b', 'c', 'True', '2', '3'],
        ['2', 'b', 'c', '', '', ''],
        ['3', 'b', 'c', '', '', ''],
    ]);
});

test('sniff_limit_zero_limit', () => {
    assertRows(CSVJoin, ['--snifflimit', '0', 'examples/join_a.csv', 'examples/sniff_limit.csv'], [
        ['a', 'b', 'c', 'a;b;c'],
        ['1', 'b', 'c', '1;2;3'],
        ['2', 'b', 'c', ''],
        ['3', 'b', 'c', ''],
    ]);
});
