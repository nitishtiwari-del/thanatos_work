'use strict';

const test = require('node:test');
const assert = require('node:assert');

const { CSVClean } = require('../../lib/utilities/csvclean.js');
const { SystemExitError } = require('../../lib/cli.js');
const pycsv = require('../../lib/py/csv.js');
const utils = require('../utils.js');

const { StringStream, assertError, withStdin, getOutput } = utils;
const defaultArgs = ['--length-mismatch'];

function readRows(text) {
    const lines = [];
    let current = '';
    for (const ch of text) {
        current += ch;
        if (ch === '\n') {
            lines.push(current);
            current = '';
        }
    }
    if (current) lines.push(current);

    const reader = new pycsv.Reader(lines, {});
    const rows = [];
    let row;
    while ((row = reader.nextRow()) !== null) rows.push(row);
    return rows;
}

function assertCleaned(args, outputRows, errorRows = []) {
    const outputFile = new StringStream();
    const errorFile = new StringStream();
    const utility = new CSVClean(args, outputFile, errorFile);

    if (errorRows.length) {
        let code = null;
        try {
            utility.run();
        } catch (err) {
            if (err instanceof SystemExitError) code = err.code;
            else throw err;
        }
        assert.strictEqual(code, 1);
    } else {
        utility.run();
    }

    if (outputRows.length) {
        assert.deepStrictEqual(readRows(outputFile.getValue()), outputRows);
    }
    if (errorRows.length) {
        assert.deepStrictEqual(readRows(errorFile.getValue()), errorRows);
    }
}

utils.emptyFileTests(test, CSVClean, defaultArgs);

test('launch_new_instance', () => {
    getOutput(CSVClean, defaultArgs.concat(['examples/dummy.csv']));
});

test('options', () => {
    assertError(CSVClean, [], 'No checks or fixes were enabled. See available options with: csvclean --help');
    assertError(
        CSVClean,
        ['--join-short-rows', '--fill-short-rows'],
        'The --join-short-rows and --fill-short-rows options are mutually exclusive.'
    );
});

test('skip_lines', () => {
    assertCleaned(
        ['--length-mismatch', '--omit-error-rows', '--skip-lines', '3', 'examples/bad_skip_lines.csv'],
        [
            ['column_a', 'column_b', 'column_c'],
            ['0', 'mixed types.... uh oh', '17'],
        ],
        [
            ['line_number', 'msg', 'column_a', 'column_b', 'column_c'],
            ['1', 'Expected 3 columns, found 4 columns', '1', '27', '', "I'm too long!"],
            ['2', 'Expected 3 columns, found 2 columns', '', "I'm too short!"],
        ]
    );
});

test('simple', () => {
    assertCleaned(
        ['--length-mismatch', '--omit-error-rows', 'examples/bad.csv'],
        [
            ['column_a', 'column_b', 'column_c'],
            ['0', 'mixed types.... uh oh', '17'],
        ],
        [
            ['line_number', 'msg', 'column_a', 'column_b', 'column_c'],
            ['1', 'Expected 3 columns, found 4 columns', '1', '27', '', "I'm too long!"],
            ['2', 'Expected 3 columns, found 2 columns', '', "I'm too short!"],
        ]
    );
});

test('no_header_row', () => {
    assertCleaned(['--length-mismatch', 'examples/no_header_row.csv'], [['1', '2', '3']]);
});

test('header_normalize_space', () => {
    assertCleaned(['--header-normalize-space', 'examples/test_header_newline.csv'], [
        ['start end', 'b', 'c'],
        ['d', 'e', 'f'],
    ]);
});

test('join_short_rows', () => {
    assertCleaned(['--omit-error-rows', '--join-short-rows', 'examples/test_join_short_rows.csv'], [
        ['a', 'b', 'c'],
        ['1', 'cat\ndog', 'c'],
        ['3', 'b', 'c'],
    ]);
});

test('join_short_rows_separator', () => {
    assertCleaned(
        ['--omit-error-rows', '--join-short-rows', '--separator', 'XYZ', 'examples/test_join_short_rows.csv'],
        [
            ['a', 'b', 'c'],
            ['1', 'catXYZdog', 'c'],
            ['3', 'b', 'c'],
        ]
    );
});

test('fill_short_rows', () => {
    assertCleaned(['--fill-short-rows', 'examples/test_join_short_rows.csv'], [
        ['a', 'b', 'c'],
        ['1', 'cat', ''],
        ['dog', 'c', ''],
        ['3', 'b', 'c'],
    ]);
});

test('fill_short_rows_separator', () => {
    assertCleaned(['--fill-short-rows', '--fillvalue', 'XYZ', 'examples/test_join_short_rows.csv'], [
        ['a', 'b', 'c'],
        ['1', 'cat', 'XYZ'],
        ['dog', 'c', 'XYZ'],
        ['3', 'b', 'c'],
    ]);
});

test('empty_columns', () => {
    assertCleaned(
        ['--empty-columns', 'examples/test_empty_columns.csv'],
        [
            ['a', 'b', 'c', '', ''],
            ['a', '', '', '', ''],
            ['', '', 'c', ''],
            ['', '', '', '', ''],
        ],
        [
            ['line_number', 'msg', 'a', 'b', 'c', '', ''],
            ['1', "Empty columns named 'b', '', ''! Try: csvcut -C 2,4,5", '', '', '', '', ''],
        ]
    );
});

test('empty_columns_short_row', () => {
    assertCleaned(
        ['--empty-columns', 'examples/test_empty_columns_short_row.csv'],
        [
            ['a', 'b', 'c'],
            ['', ''],
        ],
        [
            ['line_number', 'msg', 'a', 'b', 'c'],
            ['1', "Empty columns named 'a', 'b', 'c'! Try: csvcut -C 1,2,3", '', '', ''],
        ]
    );
});

test('empty_columns_long_row', () => {
    assertCleaned(
        ['--empty-columns', 'examples/test_empty_columns_long_row.csv'],
        [
            ['a', 'b', 'c'],
            ['', '', '', ''],
        ],
        [
            ['line_number', 'msg', 'a', 'b', 'c'],
            ['1', "Empty columns named 'a', 'b', 'c'! Try: csvcut -C 1,2,3", '', '', ''],
        ]
    );
});

test('empty_columns_zero', () => {
    assertCleaned(
        ['--empty-columns', '--zero', 'examples/test_empty_columns.csv'],
        [
            ['a', 'b', 'c', '', ''],
            ['a', '', '', '', ''],
            ['', '', 'c', ''],
            ['', '', '', '', ''],
        ],
        [
            ['line_number', 'msg', 'a', 'b', 'c', '', ''],
            ['1', "Empty columns named 'b', '', ''! Try: csvcut -C 1,3,4", '', '', '', '', ''],
        ]
    );
});

test('enable_all_checks', () => {
    assertCleaned(
        ['-a', 'examples/test_empty_columns.csv'],
        [
            ['a', 'b', 'c', '', ''],
            ['a', '', '', '', ''],
            ['', '', 'c', ''],
            ['', '', '', '', ''],
        ],
        [
            ['line_number', 'msg', 'a', 'b', 'c', '', ''],
            ['2', 'Expected 5 columns, found 4 columns', '', '', 'c', ''],
            ['1', "Empty columns named 'b', '', ''! Try: csvcut -C 2,4,5", '', '', '', '', ''],
        ]
    );
});

test('label', () => {
    assertCleaned(
        ['-a', '--label', 'xyz', 'examples/test_empty_columns.csv'],
        [
            ['a', 'b', 'c', '', ''],
            ['a', '', '', '', ''],
            ['', '', 'c', ''],
            ['', '', '', '', ''],
        ],
        [
            ['label', 'line_number', 'msg', 'a', 'b', 'c', '', ''],
            ['xyz', '2', 'Expected 5 columns, found 4 columns', '', '', 'c', ''],
            ['xyz', '1', "Empty columns named 'b', '', ''! Try: csvcut -C 2,4,5", '', '', '', '', ''],
        ]
    );
});

test('label_default', () => {
    assertCleaned(
        ['-a', '--label', '-', 'examples/test_empty_columns.csv'],
        [
            ['a', 'b', 'c', '', ''],
            ['a', '', '', '', ''],
            ['', '', 'c', ''],
            ['', '', '', '', ''],
        ],
        [
            ['label', 'line_number', 'msg', 'a', 'b', 'c', '', ''],
            ['examples/test_empty_columns.csv', '2', 'Expected 5 columns, found 4 columns', '', '', 'c', ''],
            [
                'examples/test_empty_columns.csv',
                '1',
                "Empty columns named 'b', '', ''! Try: csvcut -C 2,4,5",
                '', '', '', '', '',
            ],
        ]
    );
});

test('label_default_stdin', () => {
    withStdin('a,b,c\n,\n', () => {
        assertCleaned(
            ['-a', '--label', '-'],
            [
                ['a', 'b', 'c'],
                ['', ''],
            ],
            [
                ['label', 'line_number', 'msg', 'a', 'b', 'c'],
                ['stdin', '1', 'Expected 3 columns, found 2 columns', '', ''],
                ['stdin', '1', "Empty columns named 'a', 'b', 'c'! Try: csvcut -C 1,2,3", '', '', ''],
            ]
        );
    });
});

test('removes_optional_quote_characters', () => {
    assertCleaned(['--length-mismatch', 'examples/optional_quote_characters.csv'], [
        ['a', 'b', 'c'],
        ['1', '2', '3'],
    ]);
});

test('changes_line_endings', () => {
    assertCleaned(['--length-mismatch', 'examples/mac_newlines.csv'], [
        ['a', 'b', 'c'],
        ['1', '2', '3'],
        ['Once upon\na time', '5', '6'],
    ]);
});

test('changes_character_encoding', () => {
    assertCleaned(['--length-mismatch', '-e', 'latin1', 'examples/test_latin1.csv'], [
        ['a', 'b', 'c'],
        ['1', '2', '3'],
        ['4', '5', '©'],
    ]);
});

test('removes_bom', () => {
    assertCleaned(['--length-mismatch', 'examples/test_utf8_bom.csv'], [
        ['foo', 'bar', 'baz'],
        ['1', '2', '3'],
        ['4', '5', 'ʤ'],
    ]);
});
