'use strict';

const test = require('node:test');

const { CSVCut } = require('../../lib/utilities/csvcut.js');
const utils = require('../utils.js');

const { assertRows, assertLines, getOutput } = utils;

utils.columnsTests(test, CSVCut);
utils.emptyFileTests(test, CSVCut);
utils.namesTests(test, CSVCut);

test('launch_new_instance', () => {
    getOutput(CSVCut, ['examples/dummy.csv']);
});

test('skip_lines', () => {
    assertRows(CSVCut, ['--skip-lines', '3', '-c', '1,3', 'examples/test_skip_lines.csv'], [
        ['a', 'c'],
        ['1', '3'],
    ]);
});

test('simple', () => {
    assertRows(CSVCut, ['-c', '1,3', 'examples/dummy.csv'], [
        ['a', 'c'],
        ['1', '3'],
    ]);
});

test('linenumbers', () => {
    assertRows(CSVCut, ['-c', '1,3', '-l', 'examples/dummy.csv'], [
        ['line_number', 'a', 'c'],
        ['1', '1', '3'],
    ]);
});

test('unicode', () => {
    assertRows(CSVCut, ['-c', '1,3', 'examples/test_utf8.csv'], [
        ['foo', 'baz'],
        ['1', '3'],
        ['4', 'ʤ'],
    ]);
});

test('with_gzip', () => {
    assertRows(CSVCut, ['-c', '1,3', 'examples/dummy.csv.gz'], [
        ['a', 'c'],
        ['1', '3'],
    ]);
});

test('with_bzip2', () => {
    assertRows(CSVCut, ['-c', '1,3', 'examples/dummy.csv.bz2'], [
        ['a', 'c'],
        ['1', '3'],
    ]);
});

test('exclude', () => {
    assertRows(CSVCut, ['-C', '1,3', 'examples/dummy.csv'], [
        ['b'],
        ['2'],
    ]);
});

test('exclude_unknown_columns', () => {
    assertRows(CSVCut, ['-C', '1,foo,42', 'examples/dummy.csv'], [
        ['b', 'c'],
        ['2', '3'],
    ]);
});

test('include_and_exclude', () => {
    assertRows(CSVCut, ['-c', '1,3', '-C', '3', 'examples/dummy.csv'], [
        ['a'],
        ['1'],
    ]);
});

test('delete_empty', () => {
    assertRows(CSVCut, ['-c', 'column_c', '--delete-empty-rows', 'examples/bad.csv'], [
        ['column_c'],
        ['17'],
    ]);
});

test('no_header_row', () => {
    assertRows(CSVCut, ['-c', '2', '--no-header-row', 'examples/no_header_row.csv'], [
        ['b'],
        ['2'],
    ]);
});

test('ragged', () => {
    // Test that csvcut doesn't error when a row is short.
    getOutput(CSVCut, ['-c', 'column_c', 'examples/bad.csv']);
});

test('truncate', () => {
    // Test that csvcut truncates long rows.
    assertRows(CSVCut, ['-C', 'column_a,column_b', '--delete-empty-rows', 'examples/bad.csv'], [
        ['column_c'],
        ['17'],
    ]);
});

test('names_with_skip_lines', () => {
    assertLines(CSVCut, ['--names', '--skip-lines', '3', 'examples/test_skip_lines.csv'], [
        '  1: a',
        '  2: b',
        '  3: c',
    ]);
});

test('null_byte', () => {
    // Test that csvcut doesn't error on a null byte.
    getOutput(CSVCut, ['-C', '', 'examples/null_byte.csv']);
});
