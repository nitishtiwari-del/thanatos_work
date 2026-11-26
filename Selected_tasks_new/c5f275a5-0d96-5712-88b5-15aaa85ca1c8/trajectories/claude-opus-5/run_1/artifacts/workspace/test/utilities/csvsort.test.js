'use strict';

const test = require('node:test');
const assert = require('node:assert');

const { CSVSort } = require('../../lib/utilities/csvsort.js');
const utils = require('../utils.js');

const { assertRows, assertLines, getOutput, getOutputRows, withStdin } = utils;

utils.columnsTests(test, CSVSort);
utils.emptyFileTests(test, CSVSort);
utils.namesTests(test, CSVSort);

test('launch_new_instance', () => {
    getOutput(CSVSort, ['examples/dummy.csv']);
});

test('runs', () => {
    assertRows(CSVSort, ['examples/test_utf8.csv'], [
        ['foo', 'bar', 'baz'],
        ['1', '2', '3'],
        ['4', '5', 'ʤ'],
    ]);
});

test('encoding', () => {
    assertRows(CSVSort, ['-e', 'latin1', 'examples/test_latin1.csv'], [
        ['a', 'b', 'c'],
        ['1', '2', '3'],
        ['4', '5', '©'],
    ]);
});

test('sort_string_reverse', () => {
    const rows = getOutputRows(CSVSort, ['-c', '1', '-r', 'examples/testxls_converted.csv']);
    const testOrder = [
        'text', 'Unicode! Σ', 'This row has blanks', 'Chicago Tribune', 'Chicago Sun-Times', 'Chicago Reader',
    ];
    assert.deepStrictEqual(testOrder, rows.map((r) => String(r[0])));
});

test('sort_date', () => {
    const rows = getOutputRows(CSVSort, ['-c', '2', 'examples/testxls_converted.csv']);
    const testOrder = [
        'text', 'Chicago Tribune', 'Chicago Sun-Times', 'Chicago Reader', 'This row has blanks', 'Unicode! Σ',
    ];
    assert.deepStrictEqual(testOrder, rows.map((r) => String(r[0])));
});

test('ignore_case', () => {
    assertRows(CSVSort, ['-i', 'examples/test_ignore_case.csv'], [
        ['a', 'b', 'c'],
        ['3', '2009-01-01', 'd'],
        ['20', '2001-01-01', 'c'],
        ['20', '2002-01-01', 'b'],
        ['100', '2003-01-01', 'a'],
        ['100', '2003-01-01', 'A'],
    ]);
});

test('no_blanks', () => {
    const rows = getOutputRows(CSVSort, ['examples/blanks.csv']);
    assert.deepStrictEqual(rows, [
        ['a', 'b', 'c', 'd', 'e', 'f'],
        ['', '', '', '', '', ''],
    ]);
});

test('blanks', () => {
    const rows = getOutputRows(CSVSort, ['--blanks', 'examples/blanks.csv']);
    assert.deepStrictEqual(rows, [
        ['a', 'b', 'c', 'd', 'e', 'f'],
        ['', 'NA', 'N/A', 'NONE', 'NULL', '.'],
    ]);
});

test('no_header_row', () => {
    assertRows(CSVSort, ['--no-header-row', '--no-inference', 'examples/no_header_row.csv'], [
        ['a', 'b', 'c'],
        ['1', '2', '3'],
    ]);
});

test('no_inference', () => {
    const rows = getOutputRows(CSVSort, ['--no-inference', '-c', '1', 'examples/test_literal_order.csv']);
    assert.deepStrictEqual(['a', '192', '27', '3'], rows.map((r) => String(r[0])));
});

test('sort_t_and_nulls', () => {
    const rows = getOutputRows(CSVSort, ['-c', '2', 'examples/sort_ints_nulls.csv']);
    assert.deepStrictEqual(['b', '1', '2', ''], rows.map((r) => String(r[1])));
});

test('stdin', () => {
    withStdin('a,b,c\n4,5,6\n1,2,3\n', () => {
        assertLines(CSVSort, [], ['a,b,c', '1,2,3', '4,5,6']);
    });
});
