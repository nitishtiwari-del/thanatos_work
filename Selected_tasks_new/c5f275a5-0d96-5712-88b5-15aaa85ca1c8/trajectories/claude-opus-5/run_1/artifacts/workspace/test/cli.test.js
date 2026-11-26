'use strict';

const test = require('node:test');
const assert = require('node:assert');

const { matchColumnIdentifier, parseColumnIdentifiers } = require('../lib/cli.js');

const headers = ['id', 'name', 'i_work_here', '1', 'more-header-values', 'stuff', 'blueberry'];

test('match_column_identifier_string', () => {
    assert.strictEqual(2, matchColumnIdentifier(headers, 'i_work_here'));
    assert.strictEqual(2, matchColumnIdentifier(headers, 'i_work_here', 0));
});

test('match_column_identifier_numeric', () => {
    assert.strictEqual(2, matchColumnIdentifier(headers, 3));
    assert.strictEqual(3, matchColumnIdentifier(headers, 3, 0));
});

test('match_column_which_could_be_integer_name_is_treated_as_positional_id', () => {
    assert.strictEqual(0, matchColumnIdentifier(headers, '1'));
    assert.strictEqual(1, matchColumnIdentifier(headers, '1', 0));
});

test('parse_column_identifiers', () => {
    assert.deepStrictEqual([2, 0, 1], parseColumnIdentifiers('i_work_here,1,name', headers));
    assert.deepStrictEqual([2, 1, 1], parseColumnIdentifiers('i_work_here,1,name', headers, 0));
    assert.deepStrictEqual(
        [1, 1],
        parseColumnIdentifiers('i_work_here,1,name', headers, 0, 'i_work_here,foobar')
    );
});

test('range_notation', () => {
    assert.deepStrictEqual([0, 1, 2], parseColumnIdentifiers('1:3', headers));
    assert.deepStrictEqual([1, 2, 3], parseColumnIdentifiers('1:3', headers, 0));
    assert.deepStrictEqual([1, 2, 3], parseColumnIdentifiers('2-4', headers));
    assert.deepStrictEqual([2, 3, 4], parseColumnIdentifiers('2-4', headers, 0));
    assert.deepStrictEqual([0, 1, 2, 3], parseColumnIdentifiers('1,2:4', headers));
    assert.deepStrictEqual([1, 2, 3, 4], parseColumnIdentifiers('1,2:4', headers, 0));
    assert.deepStrictEqual([4, 2, 5], parseColumnIdentifiers('more-header-values,3,stuff', headers));
    assert.deepStrictEqual([4, 3, 5], parseColumnIdentifiers('more-header-values,3,stuff', headers, 0));
});

test('range_notation_open_ended', () => {
    assert.deepStrictEqual([0, 1, 2], parseColumnIdentifiers(':3', headers));

    const target = [];
    for (let i = 3; i < headers.length; i++) target.push(i);
    target.unshift(0);
    assert.deepStrictEqual(target, parseColumnIdentifiers('1,4:', headers));

    const all = headers.map((_, i) => i);
    assert.deepStrictEqual(all, parseColumnIdentifiers('1:', headers));
});
