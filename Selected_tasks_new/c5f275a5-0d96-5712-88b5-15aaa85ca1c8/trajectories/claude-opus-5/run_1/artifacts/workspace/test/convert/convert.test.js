'use strict';

const test = require('node:test');
const assert = require('node:assert');

const { guessFormat } = require('../../lib/utilities/in2csv.js');

test('guess_fixed', () => {
    assert.strictEqual('fixed', guessFormat('testdata'));
});

test('guess_xls', () => {
    assert.strictEqual('xls', guessFormat('testdata.xls'));
});

test('guess_xls_uppercase', () => {
    assert.strictEqual('xls', guessFormat('testdata.XLS'));
});

test('guess_xlsx', () => {
    assert.strictEqual('xlsx', guessFormat('testdata.xlsx'));
});

test('guess_csv', () => {
    assert.strictEqual('csv', guessFormat('testdata.csv'));
});

test('guess_dbf', () => {
    assert.strictEqual('dbf', guessFormat('testdata.dbf'));
});

test('guess_json', () => {
    assert.strictEqual('json', guessFormat('testdata.json'));
});

test('guess_invalid', () => {
    assert.strictEqual(null, guessFormat('testdata.invalid'));
});
