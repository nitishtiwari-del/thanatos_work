'use strict';

const test = require('node:test');
const assert = require('node:assert');

const { joinRows } = require('../lib/cleanup.js');

test('fix_rows', () => {
    // Test to ensure that row merging yields correct results.
    const start = [['1', '2', '3'], [''], ['abc'], ['4', '5']];
    const fixed = joinRows(start, ' ');
    assert.strictEqual(4, fixed.length);
    assert.strictEqual(start[0][0], fixed[0]);
    assert.strictEqual(start[0][1], fixed[1]);
    assert.strictEqual([start[0][start[0].length - 1], start[1][0], start[2][0], start[3][0]].join(' '), fixed[2]);
    assert.strictEqual(start[3][1], fixed[3]);
});

test('real_world_join_fail', () => {
    const start = [
        ['168772', '1102', '$0.23 TO $0.72', 'HOUR', '1.5%'],
        ['GROSS', '1.5% '],
        ['GROSS', '430938'],
    ];
    const fixed = joinRows(start, ' ');
    assert.strictEqual(7, fixed.length);
    assert.strictEqual(start[0][0], fixed[0]);
    assert.strictEqual(start[0][1], fixed[1]);
    assert.strictEqual(start[0][2], fixed[2]);
    assert.strictEqual(start[0][3], fixed[3]);
    assert.strictEqual([start[0][start[0].length - 1], start[1][0]].join(' '), fixed[4]);
    assert.strictEqual([start[1][1], start[2][0]].join(' '), fixed[5]);
    assert.strictEqual(start[2][1], fixed[6]);
});
