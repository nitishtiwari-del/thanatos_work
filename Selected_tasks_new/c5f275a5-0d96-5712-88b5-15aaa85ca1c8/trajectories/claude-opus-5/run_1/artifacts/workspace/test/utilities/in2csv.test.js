'use strict';

const test = require('node:test');
const assert = require('node:assert');
const fs = require('node:fs');

const { In2CSV } = require('../../lib/utilities/in2csv.js');
const { SystemExit } = require('../../lib/py/argparse.js');
const utils = require('../utils.js');

const { assertLines, assertError, getOutput, getOutputAsList, withStdin, StringStream } = utils;

function assertConverted(inputFormat, inputFilename, outputFilename, additionalArgs = []) {
    const output = getOutput(In2CSV, ['-f', inputFormat, inputFilename].concat(additionalArgs));
    assert.strictEqual(output, fs.readFileSync(outputFilename, 'utf8'));
}

function removeIfExists(path) {
    try {
        fs.unlinkSync(path);
    } catch {
        // The file may not exist.
    }
}

utils.emptyFileTests(test, In2CSV, ['-f', 'csv']);

test('launch_new_instance', () => {
    getOutput(In2CSV, ['examples/dummy.csv']);
});

test('version', () => {
    let code = null;
    try {
        getOutput(In2CSV, ['-V']);
    } catch (err) {
        if (err instanceof SystemExit) code = err.code;
        else throw err;
    }
    assert.strictEqual(code, 0);
});

test('args', () => {
    for (const args of [[], ['-']]) {
        assertError(In2CSV, [], 'You must specify a format when providing input as piped data via STDIN.', args);
    }
});

test('options', () => {
    assertError(
        In2CSV,
        [],
        'Unable to automatically determine the format of the input file. Try specifying a format with --format.',
        ['dummy.unknown']
    );
    assertError(In2CSV, ['-n'], 'You cannot use the -n or --names options with non-Excel files.', ['dummy.csv']);
});

test('locale', () => {
    assertConverted('csv', 'examples/test_locale.csv', 'examples/test_locale_converted.csv', ['--locale', 'de_DE']);
});

test('add_bom', () => {
    assertConverted('csv', 'examples/test_utf8.csv', 'examples/test_utf8_bom.csv', ['--add-bom']);
});

test('no_blanks', () => {
    assertConverted('csv', 'examples/blanks.csv', 'examples/blanks_converted.csv');
});

test('blanks', () => {
    assertConverted('csv', 'examples/blanks.csv', 'examples/blanks.csv', ['--blanks']);
});

test('null_value', () => {
    withStdin('a,b\nn/a,\\N', () => {
        assertLines(In2CSV, ['-f', 'csv', '--null-value', '\\N'], ['a,b', ',']);
    });
});

test('null_value_blanks', () => {
    withStdin('a,b\nn/a,\\N', () => {
        assertLines(In2CSV, ['-f', 'csv', '--null-value', '\\N', '--blanks'], ['a,b', 'n/a,']);
    });
});

test('no_leading_zeroes', () => {
    assertConverted('csv', 'examples/test_no_leading_zeroes.csv', 'examples/test_no_leading_zeroes.csv',
        ['--no-leading-zeroes']);
});

test('date_format', () => {
    assertConverted('csv', 'examples/test_date_format.csv', 'examples/test_date_format_converted.csv',
        ['--date-format', '%d/%m/%Y']);
});

test('date_format_default', () => {
    assertConverted('csv', 'examples/test_date_format.csv', 'examples/test_date_format.csv');
});

test('numeric_date_format', () => {
    assertConverted('csv', 'examples/test_numeric_date_format.csv', 'examples/test_date_format_converted.csv',
        ['--date-format', '%Y%m%d']);
});

test('numeric_date_format_default', () => {
    assertConverted('csv', 'examples/test_numeric_date_format.csv', 'examples/test_numeric_date_format.csv');
});

test('date_like_number', () => {
    assertConverted('csv', 'examples/date_like_number.csv', 'examples/date_like_number.csv');
});

test('convert_csv', () => {
    assertConverted('csv', 'examples/testfixed_converted.csv', 'examples/testfixed_converted.csv');
});

test('convert_csv_with_skip_lines', () => {
    assertConverted('csv', 'examples/test_skip_lines.csv', 'examples/dummy.csv', ['--skip-lines', '3',
        '--no-inference']);
});

test('convert_tsv', () => {
    assertConverted('csv', 'examples/dummy.tsv', 'examples/dummy.csv', ['--no-inference']);
});

test('convert_tsv_streaming', () => {
    assertConverted('csv', 'examples/dummy.tsv', 'examples/dummy.csv',
        ['--no-inference', '--snifflimit', '0', '--tabs']);
});

test('convert_dbf', () => {
    assertConverted('dbf', 'examples/testdbf.dbf', 'examples/testdbf_converted.csv');
});

test('convert_json', () => {
    assertConverted('json', 'examples/testjson.json', 'examples/testjson_converted.csv');
});

test('convert_geojson', () => {
    assertConverted('geojson', 'examples/test_geojson.json', 'examples/test_geojson.csv');
});

test('convert_ndjson', () => {
    assertConverted('ndjson', 'examples/testjson_multiline.json', 'examples/testjson_multiline_converted.csv');
});

test('convert_nested_json', () => {
    assertConverted('json', 'examples/testjson_nested.json', 'examples/testjson_nested_converted.csv');
});

test('convert_xls', () => {
    assertConverted('xls', 'examples/test.xls', 'examples/testxls_converted.csv');
});

test('convert_xls_with_sheet', () => {
    assertConverted('xls', 'examples/sheets.xls', 'examples/testxls_converted.csv', ['--sheet', 'data']);
});

test('convert_xls_with_unicode_sheet', () => {
    assertLines(In2CSV, ['--sheet', 'ʤ', 'examples/sheets.xls'], ['a,b,c', '1.0,2.0,3.0']);
});

test('convert_xls_with_skip_lines', () => {
    assertConverted('xls', 'examples/test_skip_lines.xls', 'examples/testxls_converted.csv', ['--skip-lines', '3']);
});

test('convert_xlsx', () => {
    assertConverted('xlsx', 'examples/test.xlsx', 'examples/testxlsx_converted.csv');
});

test('convert_xlsx_with_sheet', () => {
    assertConverted('xlsx', 'examples/sheets.xlsx', 'examples/testxlsx_converted.csv', ['--sheet', 'data']);
});

test('convert_xlsx_with_unicode_sheet', () => {
    assertLines(In2CSV, ['--sheet', 'ʤ', '--no-inference', 'examples/sheets.xlsx'], ['a,b,c', '1,2,3']);
});

test('convert_xlsx_with_skip_lines', () => {
    assertConverted('xlsx', 'examples/test_skip_lines.xlsx', 'examples/testxlsx_converted.csv', ['--skip-lines', '3']);
});

test('names', () => {
    assertLines(In2CSV, ['--names', 'examples/sheets.xlsx'], ['not this one', 'data', 'ʤ']);
});

test('csv_no_headers', () => {
    assertConverted('csv', 'examples/no_header_row.csv', 'examples/dummy.csv', ['--no-header-row', '--no-inference']);
});

test('csv_no_headers_streaming', () => {
    assertConverted('csv', 'examples/no_header_row.csv', 'examples/dummy.csv',
        ['--no-header-row', '--no-inference', '--snifflimit', '0']);
});

test('csv_datetime_inference', () => {
    withStdin('a\n2015-01-01T00:00:00Z', () => {
        assertLines(In2CSV, ['-f', 'csv'], ['a', '2015-01-01T00:00:00+00:00']);
    });
});

test('csv_no_inference', () => {
    assertLines(In2CSV, ['--no-inference', 'examples/dummy.csv'], ['a,b,c', '1,2,3']);
});

test('xls_no_inference', () => {
    assertLines(In2CSV, ['--no-inference', 'examples/dummy.xls'], ['a,b,c', '1.0,2.0,3.0']);
});

test('xlsx_no_inference', () => {
    assertLines(In2CSV, ['--no-inference', 'examples/dummy.xlsx'], ['a,b,c', '1,2,3']);
});

test('geojson_no_inference', () => {
    const input =
        '{"a": 1, "b": 2, "type": "FeatureCollection", "features": [{"geometry": {}, "properties": ' +
        '{"a": 1, "b": 2, "c": 3}}]}';
    withStdin(input, () => {
        assertLines(In2CSV, ['--no-inference', '-f', 'geojson'], [
            'id,a,b,c,geojson,type,longitude,latitude',
            ',1,2,3,{},,,',
        ]);
    });
});

test('json_no_inference', () => {
    withStdin('[{"a": 1, "b": 2, "c": 3}]', () => {
        assertLines(In2CSV, ['--no-inference', '-f', 'json'], ['a,b,c', '1,2,3']);
    });
});

test('ndjson_no_inference', () => {
    withStdin('{"a": 1, "b": 2, "c": 3}', () => {
        assertLines(In2CSV, ['--no-inference', '-f', 'ndjson'], ['a,b,c', '1,2,3']);
    });
});

test('names_xls', () => {
    const output = getOutputAsList(In2CSV, ['-n', 'examples/sheets.xls']);
    assert.strictEqual(output[0], 'not this one');
    assert.strictEqual(output[1], 'data');
});

test('names_xlsx', () => {
    const output = getOutputAsList(In2CSV, ['-n', 'examples/sheets.xlsx']);
    assert.strictEqual(output[0], 'not this one');
    assert.strictEqual(output[1], 'data');
});

test('convert_xls_with_write_sheets', () => {
    try {
        assertConverted('xls', 'examples/sheets.xls', 'examples/testxls_converted.csv',
            ['--sheet', 'data', '--write-sheets', 'ʤ,1']);
        assert.strictEqual(
            fs.readFileSync('examples/sheets_0.csv', 'utf8'),
            fs.readFileSync('examples/testxls_unicode_converted.csv', 'utf8')
        );
        assert.strictEqual(
            fs.readFileSync('examples/sheets_1.csv', 'utf8'),
            fs.readFileSync('examples/testxls_converted.csv', 'utf8')
        );
        assert.ok(!fs.existsSync('examples/sheets_2.csv'));
    } finally {
        for (const suffix of [0, 1]) removeIfExists(`examples/sheets_${suffix}.csv`);
    }
});

test('convert_xlsx_with_write_sheets', () => {
    try {
        assertConverted('xlsx', 'examples/sheets.xlsx', 'examples/testxlsx_noinference_converted.csv',
            ['--no-inference', '--sheet', 'data', '--write-sheets', 'ʤ,1']);
        assert.strictEqual(
            fs.readFileSync('examples/sheets_0.csv', 'utf8'),
            fs.readFileSync('examples/testxlsx_unicode_converted.csv', 'utf8')
        );
        assert.strictEqual(
            fs.readFileSync('examples/sheets_1.csv', 'utf8'),
            fs.readFileSync('examples/testxlsx_noinference_converted.csv', 'utf8')
        );
        assert.ok(!fs.existsSync('examples/sheets_2.csv'));
    } finally {
        for (const suffix of [0, 1]) removeIfExists(`examples/sheets_${suffix}.csv`);
    }
});

test('convert_xls_with_write_sheets_with_names', () => {
    try {
        assertConverted('xls', 'examples/sheets.xls', 'examples/testxls_converted.csv',
            ['--sheet', 'data', '--write-sheets', 'ʤ,1', '--use-sheet-names']);
        assert.strictEqual(
            fs.readFileSync('examples/sheets_ʤ.csv', 'utf8'),
            fs.readFileSync('examples/testxls_unicode_converted.csv', 'utf8')
        );
        assert.strictEqual(
            fs.readFileSync('examples/sheets_data.csv', 'utf8'),
            fs.readFileSync('examples/testxls_converted.csv', 'utf8')
        );
        assert.ok(!fs.existsSync('examples/sheets_0.csv'));
        assert.ok(!fs.existsSync('examples/sheets_1.csv'));
        assert.ok(!fs.existsSync('examples/sheets_2.csv'));
    } finally {
        for (const suffix of ['ʤ', 'data']) removeIfExists(`examples/sheets_${suffix}.csv`);
    }
});

test('convert_xlsx_with_write_sheets_with_names', () => {
    try {
        assertConverted('xlsx', 'examples/sheets.xlsx', 'examples/testxlsx_noinference_converted.csv',
            ['--no-inference', '--sheet', 'data', '--write-sheets', 'ʤ,1', '--use-sheet-names']);
        assert.strictEqual(
            fs.readFileSync('examples/sheets_ʤ.csv', 'utf8'),
            fs.readFileSync('examples/testxlsx_unicode_converted.csv', 'utf8')
        );
        assert.strictEqual(
            fs.readFileSync('examples/sheets_data.csv', 'utf8'),
            fs.readFileSync('examples/testxlsx_noinference_converted.csv', 'utf8')
        );
        assert.ok(!fs.existsSync('examples/sheets_0.csv'));
        assert.ok(!fs.existsSync('examples/sheets_1.csv'));
        assert.ok(!fs.existsSync('examples/sheets_2.csv'));
    } finally {
        for (const suffix of ['ʤ', 'data']) removeIfExists(`examples/sheets_${suffix}.csv`);
    }
});
