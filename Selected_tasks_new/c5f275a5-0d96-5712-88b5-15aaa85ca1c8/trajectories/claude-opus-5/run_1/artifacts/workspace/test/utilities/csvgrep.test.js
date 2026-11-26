'use strict';

const test = require('node:test');

const { CSVGrep } = require('../../lib/utilities/csvgrep.js');
const utils = require('../utils.js');

const { assertRows, assertError, getOutput } = utils;
const defaultArgs = ['-c', '1', '-m', '1'];

utils.columnsTests(test, CSVGrep, ['-m', '1']);
utils.emptyFileTests(test, CSVGrep, defaultArgs);
utils.namesTests(test, CSVGrep);

test('launch_new_instance', () => {
    getOutput(CSVGrep, defaultArgs.concat(['examples/dummy.csv']));
});

test('options', () => {
    assertError(CSVGrep, [], 'You must specify at least one column to search using the -c option.');
    assertError(CSVGrep, ['-c', '1'], 'One of -r, -m or -f must be specified, unless using the -n option.');
});

test('skip_lines', () => {
    assertRows(CSVGrep, ['--skip-lines', '3', '-c', '1', '-m', '1', 'examples/test_skip_lines.csv'], [
        ['a', 'b', 'c'],
        ['1', '2', '3'],
    ]);
});

test('match', () => {
    assertRows(CSVGrep, ['-c', '1', '-m', '1', 'examples/dummy.csv'], [
        ['a', 'b', 'c'],
        ['1', '2', '3'],
    ]);
});

test('any_match', () => {
    assertRows(CSVGrep, ['-c', '1,2,3', '-a', '-m', '1', 'examples/dummy.csv'], [
        ['a', 'b', 'c'],
        ['1', '2', '3'],
    ]);
});

test('match_utf8', () => {
    assertRows(CSVGrep, ['-c', '3', '-m', 'ʤ', 'examples/test_utf8.csv'], [
        ['foo', 'bar', 'baz'],
        ['4', '5', 'ʤ'],
    ]);
});

test('match_utf8_bom', () => {
    assertRows(CSVGrep, ['-c', '3', '-m', 'ʤ', 'examples/test_utf8_bom.csv'], [
        ['foo', 'bar', 'baz'],
        ['4', '5', 'ʤ'],
    ]);
});

test('no_match', () => {
    assertRows(CSVGrep, ['-c', '1', '-m', 'NO MATCH', 'examples/dummy.csv'], [['a', 'b', 'c']]);
});

test('invert_match', () => {
    assertRows(CSVGrep, ['-c', '1', '-i', '-m', 'NO MATCH', 'examples/dummy.csv'], [
        ['a', 'b', 'c'],
        ['1', '2', '3'],
    ]);
});

test('re_match', () => {
    assertRows(CSVGrep, ['-c', '3', '-r', '^(3|9)$', 'examples/dummy.csv'], [
        ['a', 'b', 'c'],
        ['1', '2', '3'],
    ]);
});

test('re_match_utf8', () => {
    assertRows(CSVGrep, ['-c', '3', '-r', 'ʤ', 'examples/test_utf8.csv'], [
        ['foo', 'bar', 'baz'],
        ['4', '5', 'ʤ'],
    ]);
});

test('string_match', () => {
    assertRows(CSVGrep, ['-c', '1', '-m', 'ILLINOIS', 'examples/realdata/FY09_EDU_Recipients_by_State.csv'], [
        [
            'State Name', 'State Abbreviate', 'Code', 'Montgomery GI Bill-Active Duty',
            'Montgomery GI Bill- Selective Reserve', "Dependents' Educational Assistance",
            'Reserve Educational Assistance Program',
            "Post-Vietnam Era Veteran's Educational Assistance Program", 'TOTAL', '',
        ],
        ['ILLINOIS', 'IL', '17', '15,659', '2,491', '2,025', '1,770', '19', '21,964', ''],
    ]);
});

test('match_with_line_numbers', () => {
    assertRows(
        CSVGrep,
        ['-c', '1', '-m', 'ILLINOIS', '--linenumbers', 'examples/realdata/FY09_EDU_Recipients_by_State.csv'],
        [
            [
                'line_numbers', 'State Name', 'State Abbreviate', 'Code', 'Montgomery GI Bill-Active Duty',
                'Montgomery GI Bill- Selective Reserve', "Dependents' Educational Assistance",
                'Reserve Educational Assistance Program',
                "Post-Vietnam Era Veteran's Educational Assistance Program", 'TOTAL', '',
            ],
            ['14', 'ILLINOIS', 'IL', '17', '15,659', '2,491', '2,025', '1,770', '19', '21,964', ''],
        ]
    );
});

test('kwargs_with_line_numbers', () => {
    assertRows(CSVGrep, ['-t', '-c', '1', '-m', '1', '--linenumbers', 'examples/dummy.tsv'], [
        ['line_numbers', 'a', 'b', 'c'],
        ['1', '1', '2', '3'],
    ]);
});
