'use strict';

const test = require('node:test');
const assert = require('node:assert');
const fs = require('node:fs');

const fixed = require('../../lib/convert/fixed.js');
const { In2CSV } = require('../../lib/utilities/in2csv.js');
const { StringFile } = require('../../lib/py/textio.js');
const { assertLines, withStdin, StringStream } = require('../utils.js');

function openExample(name) {
    return new StringFile(fs.readFileSync(name, 'utf8'), name);
}

test('fixed', () => {
    const output = fixed.fixed2csv(openExample('examples/testfixed'), openExample('examples/testfixed_schema.csv'));
    assert.strictEqual(fs.readFileSync('examples/testfixed_converted.csv', 'utf8'), output);
});

test('fixed_skip_lines', () => {
    const output = fixed.fixed2csv(
        openExample('examples/testfixed_skip_lines'),
        openExample('examples/testfixed_schema.csv'),
        { skipLines: 3 }
    );
    assert.strictEqual(fs.readFileSync('examples/testfixed_converted.csv', 'utf8'), output);
});

test('fixed_no_inference', () => {
    withStdin('     1   2 3', () => {
        assertLines(
            In2CSV,
            ['--no-inference', '-f', 'fixed', '--schema', 'examples/testfixed_schema_no_inference.csv'],
            ['a,b,c', '1,2,3']
        );
    });
});

test('fixed_streaming', () => {
    const outputFile = new StringStream();
    fixed.fixed2csv(openExample('examples/testfixed'), openExample('examples/testfixed_schema.csv'), {
        output: outputFile,
    });
    assert.strictEqual(fs.readFileSync('examples/testfixed_converted.csv', 'utf8'), outputFile.getValue());
});

test('schema_decoder_init', () => {
    const rd = new fixed.SchemaDecoder(['column', 'start', 'length']);
    assert.strictEqual(1, rd.start);
    assert.strictEqual(2, rd.length);
    assert.strictEqual(0, rd.column);
});

test('schema_decoder_in_action', () => {
    const rd = new fixed.SchemaDecoder(['comment', 'start', 'length', 'column']);

    let field = rd.decode(['This is a comment', '0', '1', 'column_name']);
    assert.strictEqual(false, rd.oneBased);
    assert.strictEqual('column_name', field.name);
    assert.strictEqual(0, field.start);
    assert.strictEqual(1, field.length);

    field = rd.decode(['This is another comment', '1', '5', 'column_name2']);
    assert.strictEqual(false, rd.oneBased);
    assert.strictEqual('column_name2', field.name);
    assert.strictEqual(1, field.start);
    assert.strictEqual(5, field.length);

    field = rd.decode(['yet another comment', '9', '14', 'column_name3']);
    assert.strictEqual(false, rd.oneBased);
    assert.strictEqual('column_name3', field.name);
    assert.strictEqual(9, field.start);
    assert.strictEqual(14, field.length);
});

test('one_based_row_decoder', () => {
    const rd = new fixed.SchemaDecoder(['column', 'start', 'length']);

    let field = rd.decode(['LABEL', '1', '5']);
    assert.strictEqual(true, rd.oneBased);
    assert.strictEqual('LABEL', field.name);
    assert.strictEqual(0, field.start);
    assert.strictEqual(5, field.length);

    field = rd.decode(['LABEL2', '6', '15']);
    assert.strictEqual('LABEL2', field.name);
    assert.strictEqual(5, field.start);
    assert.strictEqual(15, field.length);
});

test('schematic_line_parser', () => {
    const schema = 'column,start,length\nfoo,1,5\nbar,6,2\nbaz,8,5';

    const parser = new fixed.FixedWidthRowParser(new StringFile(schema));

    assert.strictEqual('foo', parser.headers[0]);
    assert.strictEqual('bar', parser.headers[1]);
    assert.strictEqual('baz', parser.headers[2]);

    let parsed = parser.parse('111112233333');
    assert.strictEqual('11111', parsed[0]);
    assert.strictEqual('22', parsed[1]);
    assert.strictEqual('33333', parsed[2]);

    parsed = parser.parse('    1 2    3');
    assert.strictEqual('1', parsed[0]);
    assert.strictEqual('2', parsed[1]);
    assert.strictEqual('3', parsed[2]);

    parsed = parser.parse('1  1  233  3');
    assert.strictEqual('1  1', parsed[0]);
    assert.strictEqual('2', parsed[1]);
    assert.strictEqual('33  3', parsed[2]);
});
