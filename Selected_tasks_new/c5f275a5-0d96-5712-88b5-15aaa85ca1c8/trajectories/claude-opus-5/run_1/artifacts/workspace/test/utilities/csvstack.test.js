'use strict';

const test = require('node:test');
const fs = require('node:fs');

const { CSVStack } = require('../../lib/utilities/csvstack.js');
const utils = require('../utils.js');

const { assertRows, assertError, getOutput, withStdin } = utils;

utils.emptyFileTests(test, CSVStack, ['-']);

test('launch_new_instance', () => {
    getOutput(CSVStack, ['examples/dummy.csv']);
});

test('options', () => {
    assertError(
        CSVStack,
        ['-g', '1,2'],
        'The number of grouping values must be equal to the number of CSV files being stacked.'
    );
});

test('skip_lines', () => {
    assertRows(CSVStack, ['--skip-lines', '3', 'examples/test_skip_lines.csv', 'examples/test_skip_lines.csv'], [
        ['a', 'b', 'c'],
        ['1', '2', '3'],
        ['1', '2', '3'],
    ]);
});

test('skip_lines_stdin', () => {
    withStdin(fs.readFileSync('examples/test_skip_lines.csv'), () => {
        assertRows(CSVStack, ['--skip-lines', '3', '-', 'examples/test_skip_lines.csv'], [
            ['a', 'b', 'c'],
            ['1', '2', '3'],
            ['1', '2', '3'],
        ]);
    });
});

test('single_file_stack', () => {
    assertRows(CSVStack, ['examples/dummy.csv'], [
        ['a', 'b', 'c'],
        ['1', '2', '3'],
    ]);
});

test('multiple_file_stack', () => {
    assertRows(CSVStack, ['examples/dummy.csv', 'examples/dummy2.csv'], [
        ['a', 'b', 'c'],
        ['1', '2', '3'],
        ['1', '2', '3'],
    ]);
});

test('multiple_file_stack_col', () => {
    assertRows(CSVStack, ['examples/dummy.csv', 'examples/dummy_col_shuffled.csv'], [
        ['a', 'b', 'c'],
        ['1', '2', '3'],
        ['1', '2', '3'],
    ]);

    assertRows(CSVStack, ['examples/dummy_col_shuffled.csv', 'examples/dummy.csv'], [
        ['b', 'c', 'a'],
        ['2', '3', '1'],
        ['2', '3', '1'],
    ]);
});

test('multiple_file_stack_col_ragged', () => {
    assertRows(CSVStack, ['examples/dummy.csv', 'examples/dummy_col_shuffled_ragged.csv'], [
        ['a', 'b', 'c', 'd'],
        ['1', '2', '3', ''],
        ['1', '2', '3', '4'],
    ]);
});

test('multiple_file_stack_col_ragged_stdin', () => {
    withStdin(fs.readFileSync('examples/dummy.csv'), () => {
        assertRows(CSVStack, ['-', 'examples/dummy_col_shuffled_ragged.csv'], [
            ['a', 'b', 'c', 'd'],
            ['1', '2', '3', ''],
            ['1', '2', '3', '4'],
        ]);
    });

    withStdin(fs.readFileSync('examples/dummy.csv'), () => {
        assertRows(CSVStack, ['examples/dummy_col_shuffled_ragged.csv', '-'], [
            ['b', 'c', 'a', 'd'],
            ['2', '3', '1', '4'],
            ['2', '3', '1', ''],
        ]);
    });
});

test('explicit_grouping', () => {
    assertRows(CSVStack, ['--groups', 'asd,sdf', '-n', 'foo', 'examples/dummy.csv', 'examples/dummy2.csv'], [
        ['foo', 'a', 'b', 'c'],
        ['asd', '1', '2', '3'],
        ['sdf', '1', '2', '3'],
    ]);
});

test('filenames_grouping', () => {
    assertRows(CSVStack, ['--filenames', '-n', 'path', 'examples/dummy.csv', 'examples/dummy2.csv'], [
        ['path', 'a', 'b', 'c'],
        ['dummy.csv', '1', '2', '3'],
        ['dummy2.csv', '1', '2', '3'],
    ]);
});

test('no_header_row_basic', () => {
    assertRows(CSVStack, ['--no-header-row', 'examples/no_header_row.csv', 'examples/no_header_row2.csv'], [
        ['a', 'b', 'c'],
        ['1', '2', '3'],
        ['4', '5', '6'],
    ]);
});

test('no_header_row_basic_stdin', () => {
    withStdin(fs.readFileSync('examples/no_header_row.csv'), () => {
        assertRows(CSVStack, ['--no-header-row', '-', 'examples/no_header_row2.csv'], [
            ['a', 'b', 'c'],
            ['1', '2', '3'],
            ['4', '5', '6'],
        ]);
    });

    withStdin(fs.readFileSync('examples/no_header_row.csv'), () => {
        assertRows(CSVStack, ['--no-header-row', 'examples/no_header_row2.csv', '-'], [
            ['a', 'b', 'c'],
            ['4', '5', '6'],
            ['1', '2', '3'],
        ]);
    });
});

test('grouped_manual_and_named_column', () => {
    assertRows(
        CSVStack,
        ['--no-header-row', '--groups', 'foo,bar', '-n', 'hey', 'examples/dummy.csv', 'examples/dummy3.csv'],
        [
            ['hey', 'a', 'b', 'c'],
            ['foo', 'a', 'b', 'c'],
            ['foo', '1', '2', '3'],
            ['bar', 'a', 'b', 'c'],
            ['bar', '1', '2', '3'],
            ['bar', '1', '4', '5'],
        ]
    );
});

test('grouped_filenames', () => {
    assertRows(CSVStack, ['-H', '--filenames', 'examples/no_header_row.csv', 'examples/no_header_row2.csv'], [
        ['group', 'a', 'b', 'c'],
        ['no_header_row.csv', '1', '2', '3'],
        ['no_header_row2.csv', '4', '5', '6'],
    ]);
});

test('grouped_filenames_and_named_column', () => {
    assertRows(
        CSVStack,
        ['-H', '--filenames', '-n', 'hello', 'examples/no_header_row.csv', 'examples/no_header_row2.csv'],
        [
            ['hello', 'a', 'b', 'c'],
            ['no_header_row.csv', '1', '2', '3'],
            ['no_header_row2.csv', '4', '5', '6'],
        ]
    );
});
