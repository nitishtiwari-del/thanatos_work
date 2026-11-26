'use strict';

const test = require('node:test');

const { CSVLook } = require('../../lib/utilities/csvlook.js');
const config = require('../../lib/agate/config.js');
const utils = require('../utils.js');

const { assertLines, getOutput, withStdin } = utils;

function restoreConfig() {
    config.setOption('number_truncation_chars', '\u2026');
}

utils.emptyFileTests(test, CSVLook);

test('launch_new_instance', () => {
    getOutput(CSVLook, ['examples/dummy.csv']);
});

test('runs', () => {
    assertLines(CSVLook, ['examples/test_utf8.csv'], [
        '| foo | bar | baz |',
        '| --- | --- | --- |',
        '|   1 |   2 | 3   |',
        '|   4 |   5 | ʤ   |',
    ]);
});

test('encoding', () => {
    assertLines(CSVLook, ['-e', 'latin1', 'examples/test_latin1.csv'], [
        '| a | b | c |',
        '| - | - | - |',
        '| 1 | 2 | 3 |',
        '| 4 | 5 | © |',
    ]);
});

test('simple', () => {
    assertLines(CSVLook, ['examples/dummy3.csv'], [
        '|    a | b | c |',
        '| ---- | - | - |',
        '| True | 2 | 3 |',
        '| True | 4 | 5 |',
    ]);
});

test('no_blanks', () => {
    assertLines(CSVLook, ['examples/blanks.csv'], [
        '| a | b | c | d | e | f |',
        '| - | - | - | - | - | - |',
        '|   |   |   |   |   |   |',
    ]);
});

test('blanks', () => {
    assertLines(CSVLook, ['--blanks', 'examples/blanks.csv'], [
        '| a | b  | c   | d    | e    | f |',
        '| - | -- | --- | ---- | ---- | - |',
        '|   | NA | N/A | NONE | NULL | . |',
    ]);
});

test('no_header_row', () => {
    assertLines(CSVLook, ['--no-header-row', 'examples/no_header_row3.csv'], [
        '| a | b | c |',
        '| - | - | - |',
        '| 1 | 2 | 3 |',
        '| 4 | 5 | 6 |',
    ]);
});

test('unicode', () => {
    assertLines(CSVLook, ['examples/test_utf8.csv'], [
        '| foo | bar | baz |',
        '| --- | --- | --- |',
        '|   1 |   2 | 3   |',
        '|   4 |   5 | ʤ   |',
    ]);
});

test('unicode_bom', () => {
    assertLines(CSVLook, ['examples/test_utf8_bom.csv'], [
        '| foo | bar | baz |',
        '| --- | --- | --- |',
        '|   1 |   2 | 3   |',
        '|   4 |   5 | ʤ   |',
    ]);
});

test('linenumbers', () => {
    assertLines(CSVLook, ['--linenumbers', 'examples/dummy3.csv'], [
        '| line_numbers |    a | b | c |',
        '| ------------ | ---- | - | - |',
        '|            1 | True | 2 | 3 |',
        '|            2 | True | 4 | 5 |',
    ]);
});

test('no_inference', () => {
    assertLines(CSVLook, ['--no-inference', 'examples/dummy3.csv'], [
        '| a | b | c |',
        '| - | - | - |',
        '| 1 | 2 | 3 |',
        '| 1 | 4 | 5 |',
    ]);
});

test('sniff_limit_no_limit', () => {
    assertLines(CSVLook, ['examples/sniff_limit.csv'], [
        '|    a | b | c |',
        '| ---- | - | - |',
        '| True | 2 | 3 |',
    ]);
});

test('sniff_limit_zero_limit', () => {
    assertLines(CSVLook, ['--snifflimit', '0', 'examples/sniff_limit.csv'], [
        '| a;b;c |',
        '| ----- |',
        '| 1;2;3 |',
    ]);
});

test('max_rows', () => {
    assertLines(CSVLook, ['--max-rows', '0', 'examples/dummy.csv'], ['| a | b | c |', '| - | - | - |']);
});

test('max_columns', () => {
    assertLines(CSVLook, ['--max-columns', '1', 'examples/dummy.csv'], [
        '|    a | ... |',
        '| ---- | --- |',
        '| True | ... |',
    ]);
});

test('max_column_width', () => {
    assertLines(CSVLook, ['--max-column-width', '1', 'examples/dummy.csv'], [
        '|     a | b | c |',
        '| ----- | - | - |',
        '| Tr... | 2 | 3 |',
    ]);
});

test('max_precision', () => {
    assertLines(CSVLook, ['--max-precision', '0', 'examples/test_precision.csv'], ['|  a |', '| -- |', '| 1… |']);
});

test('no_number_ellipsis', () => {
    assertLines(CSVLook, ['--no-number-ellipsis', 'examples/test_precision.csv'], [
        '|     a |',
        '| ----- |',
        '| 1.235 |',
    ]);
    restoreConfig();
});

test('max_precision_no_number_ellipsis', () => {
    assertLines(CSVLook, ['--max-precision', '0', '--no-number-ellipsis', 'examples/test_precision.csv'], [
        '| a |',
        '| - |',
        '| 1 |',
    ]);
    restoreConfig();
});

test('stdin', () => {
    withStdin('a,b,c\n1,2,3\n4,5,6\n', () => {
        assertLines(CSVLook, [], [
            '| a | b | c |',
            '| - | - | - |',
            '| 1 | 2 | 3 |',
            '| 4 | 5 | 6 |',
        ]);
    });
});
