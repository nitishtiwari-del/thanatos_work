'use strict';

const test = require('node:test');
const assert = require('node:assert');

const re = require('../lib/py/re.js');
const { FilteringCSVReader } = require('../lib/grep.js');
const { ColumnIdentifierError } = require('../lib/exceptions.js');

const tab1 = [
    ['id', 'name', 'i_work_here'],
    ['1', 'Chicago Reader', 'first'],
    ['2', 'Chicago Sun-Times', 'only'],
    ['3', 'Chicago Tribune', 'only'],
    ['1', 'Chicago Reader', 'second'],
];

const tab2 = [
    ['id', 'age', 'i_work_here'],
    ['1', 'first', '0'],
    ['4', 'only', '0'],
    ['1', 'second', '0'],
    ['2', 'only', '0', '0'], // Note extra value in this column
];

function rows(table) {
    return table[Symbol.iterator]();
}

function next(fcr) {
    const result = fcr.next();
    return result.done ? undefined : result.value;
}

function assertExhausted(fcr) {
    assert.strictEqual(fcr.next().done, true, 'Should be no more rows left.');
}

test('pattern', () => {
    const fcr = new FilteringCSVReader(rows(tab1), { patterns: ['1'] });
    assert.deepStrictEqual(tab1[0], next(fcr));
    assert.deepStrictEqual(tab1[1], next(fcr));
    assert.deepStrictEqual(tab1[4], next(fcr));
    assertExhausted(fcr);
});

test('no_header', () => {
    const fcr = new FilteringCSVReader(rows(tab1), { patterns: new Map([[2, 'only']]), header: false });
    assert.deepStrictEqual(tab1[2], next(fcr));
    assert.deepStrictEqual(tab1[3], next(fcr));
    assertExhausted(fcr);
});

test('regex', () => {
    const pattern = re.compile('.*(Reader|Tribune).*');
    const fcr = new FilteringCSVReader(rows(tab1), { patterns: new Map([[1, pattern]]) });

    assert.deepStrictEqual(tab1[0], next(fcr));
    assert.deepStrictEqual(tab1[1], next(fcr));
    assert.deepStrictEqual(tab1[3], next(fcr));
    assert.deepStrictEqual(tab1[4], next(fcr));
    assertExhausted(fcr);
});

test('inverse', () => {
    const fcr = new FilteringCSVReader(rows(tab2), { patterns: ['1'], inverse: true });
    assert.deepStrictEqual(tab2[0], next(fcr));
    assert.deepStrictEqual(tab2[2], next(fcr));
    assert.deepStrictEqual(tab2[4], next(fcr));
    assertExhausted(fcr);
});

test('column_names_in_patterns', () => {
    const fcr = new FilteringCSVReader(rows(tab2), { patterns: new Map([['age', 'only']]) });
    assert.deepStrictEqual(tab2[0], next(fcr));
    assert.deepStrictEqual(tab2[2], next(fcr));
    assert.deepStrictEqual(tab2[4], next(fcr));
    assertExhausted(fcr);
});

test('mixed_indices_and_column_names_in_patterns', () => {
    const fcr = new FilteringCSVReader(rows(tab2), { patterns: new Map([['age', 'only'], [0, '2']]) });
    assert.deepStrictEqual(tab2[0], next(fcr));
    assert.deepStrictEqual(tab2[4], next(fcr));
    assertExhausted(fcr);
});

test('duplicate_column_ids_in_patterns', () => {
    assert.throws(
        () => new FilteringCSVReader(rows(tab2), { patterns: new Map([['age', 'only'], [1, 'second']]) }),
        ColumnIdentifierError
    );
});

test('index_out_of_range', () => {
    const fcr = new FilteringCSVReader(rows(tab2), { patterns: new Map([[3, '0']]) });
    assert.deepStrictEqual(tab2[0], next(fcr));
    assert.deepStrictEqual(tab2[4], next(fcr));
    assertExhausted(fcr);
});

test('any_match', () => {
    const fcr = new FilteringCSVReader(rows(tab2), {
        patterns: new Map([['age', 'only'], [0, '2']]),
        anyMatch: true,
    });
    assert.deepStrictEqual(tab2[0], next(fcr));
    assert.deepStrictEqual(tab2[2], next(fcr));
    assert.deepStrictEqual(tab2[4], next(fcr));
    assertExhausted(fcr);
});

test('any_match_and_inverse', () => {
    const fcr = new FilteringCSVReader(rows(tab2), {
        patterns: new Map([['age', 'only'], [0, '2']]),
        anyMatch: true,
        inverse: true,
    });
    assert.deepStrictEqual(tab2[0], next(fcr));
    assert.deepStrictEqual(tab2[1], next(fcr));
    assert.deepStrictEqual(tab2[3], next(fcr));
    assertExhausted(fcr);
});

test('multiline', () => {
    const table = [
        ['a', 'b'],
        ['1', 'foo\nbar'],
    ];
    const fcr = new FilteringCSVReader(rows(table), { patterns: new Map([['b', re.compile('bar')]]) });
    assert.deepStrictEqual(table[0], next(fcr));
    assert.deepStrictEqual(table[1], next(fcr));
    assertExhausted(fcr);
});
