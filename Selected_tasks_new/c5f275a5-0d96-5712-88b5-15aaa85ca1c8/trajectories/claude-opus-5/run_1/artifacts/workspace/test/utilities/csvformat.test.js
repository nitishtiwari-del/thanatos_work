'use strict';

const test = require('node:test');

const { CSVFormat } = require('../../lib/utilities/csvformat.js');
const utils = require('../utils.js');

const { assertLines, withStdin, getOutput } = utils;

utils.emptyFileTests(test, CSVFormat);

test('launch_new_instance', () => {
    getOutput(CSVFormat, ['examples/dummy.csv']);
});

test('skip_lines', () => {
    assertLines(CSVFormat, ['--skip-lines', '3', '-D', '|', 'examples/test_skip_lines.csv'], ['a|b|c', '1|2|3']);
});

test('skip_header', () => {
    assertLines(CSVFormat, ['--skip-header', 'examples/dummy.csv'], ['1,2,3']);
});

test('skip_header_no_header_row', () => {
    assertLines(CSVFormat, ['--no-header-row', '--skip-header', 'examples/no_header_row.csv'], ['1,2,3']);
});

test('no_header_row', () => {
    assertLines(CSVFormat, ['--no-header-row', 'examples/no_header_row.csv'], ['a,b,c', '1,2,3']);
});

test('linenumbers', () => {
    assertLines(CSVFormat, ['--linenumbers', 'examples/dummy.csv'], ['line_number,a,b,c', '1,1,2,3']);
});

test('delimiter', () => {
    assertLines(CSVFormat, ['-D', '|', 'examples/dummy.csv'], ['a|b|c', '1|2|3']);
});

test('tabs', () => {
    assertLines(CSVFormat, ['-T', 'examples/dummy.csv'], ['a\tb\tc', '1\t2\t3']);
});

test('asv', () => {
    assertLines(CSVFormat, ['-A', 'examples/dummy.csv'], ['a\x1fb\x1fc\x1e1\x1f2\x1f3\x1e'], false);
});

test('quotechar', () => {
    withStdin('a,b,c\n1#2,3,4\n', () => {
        assertLines(CSVFormat, ['-Q', '#'], ['a,b,c', '#1##2#,3,4']);
    });
});

test('doublequote', () => {
    withStdin('a\n"a ""quoted"" string"', () => {
        assertLines(CSVFormat, ['-P', '#', '-B'], ['a', 'a #"quoted#" string']);
    });
});

test('escapechar', () => {
    withStdin('a,b,c\n1"2,3,4\n', () => {
        assertLines(CSVFormat, ['-P', '#', '-U', '3'], ['a,b,c', '1#"2,3,4']);
    });
});

test('lineterminator', () => {
    assertLines(CSVFormat, ['-M', 'XYZ', 'examples/dummy.csv'], ['a,b,cXYZ1,2,3XYZ'], false);
});

// Quote non-numeric output
test('quote_non_numeric: locale', () => {
    assertLines(CSVFormat, ['-U', '2', '--locale', 'de_DE', 'examples/test_locale.csv'], [
        '"a","b","c"',
        '1.7,200000000,""',
    ]);
});

test('quote_non_numeric: skip_lines', () => {
    assertLines(CSVFormat, ['-U', '2', '--skip-lines', '3', '-D', '|', 'examples/test_skip_lines.csv'], [
        '"a"|"b"|"c"',
        '1|2|3',
    ]);
});

test('quote_non_numeric: skip_header', () => {
    assertLines(CSVFormat, ['-U', '2', '--skip-header', 'examples/dummy.csv'], ['1,2,3']);
});

test('quote_non_numeric: skip_header_no_header_row', () => {
    assertLines(
        CSVFormat,
        ['-U', '2', '--no-header-row', '--skip-header', 'examples/no_header_row.csv'],
        ['1,2,3']
    );
});

test('quote_non_numeric: no_header_row', () => {
    assertLines(CSVFormat, ['-U', '2', '--no-header-row', 'examples/no_header_row.csv'], [
        '"a","b","c"',
        '1,2,3',
    ]);
});

test('quote_non_numeric: linenumbers', () => {
    assertLines(CSVFormat, ['-U', '2', '--linenumbers', 'examples/dummy.csv'], [
        '"line_number","a","b","c"',
        '1,1,2,3',
    ]);
});

test('quote_non_numeric: delimiter', () => {
    assertLines(CSVFormat, ['-U', '2', '-D', '|', 'examples/dummy.csv'], ['"a"|"b"|"c"', '1|2|3']);
});

test('quote_non_numeric: tabs', () => {
    assertLines(CSVFormat, ['-U', '2', '-T', 'examples/dummy.csv'], ['"a"\t"b"\t"c"', '1\t2\t3']);
});

test('quote_non_numeric: asv', () => {
    assertLines(CSVFormat, ['-U', '2', '-A', 'examples/dummy.csv'], ['"a"\x1f"b"\x1f"c"\x1e1\x1f2\x1f3\x1e'], false);
});

test('quote_non_numeric: quotechar', () => {
    withStdin('a,b,c\n1#2,3,4\n', () => {
        assertLines(CSVFormat, ['-U', '2', '-Q', '#'], ['#a#,#b#,#c#', '#1##2#,3,4']);
    });
});

test('quote_non_numeric: doublequote', () => {
    withStdin('a\n"a ""quoted"" string"', () => {
        assertLines(CSVFormat, ['-U', '2', '-P', '#', '-B'], ['"a"', '"a #"quoted#" string"']);
    });
});

test('quote_non_numeric: escapechar', () => {
    withStdin('a,b,c\n1"2,3,4\n', () => {
        assertLines(CSVFormat, ['-U', '2', '-P', '#', '-U', '3'], ['a,b,c', '1#"2,3,4']);
    });
});

test('quote_non_numeric: lineterminator', () => {
    assertLines(CSVFormat, ['-U', '2', '-M', 'XYZ', 'examples/dummy.csv'], ['"a","b","c"XYZ1,2,3XYZ'], false);
});
