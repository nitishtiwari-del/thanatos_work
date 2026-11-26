'use strict';

const test = require('node:test');
const assert = require('node:assert');
const fs = require('node:fs');

const { SQL2CSV } = require('../../lib/utilities/sql2csv.js');
const { CSVSQL } = require('../../lib/utilities/csvsql.js');
const utils = require('../utils.js');

const { getOutput, withStdin, StringStream } = utils;

const DB_FILE = 'foo_sql2csv.db';

function removeDb() {
    try {
        fs.unlinkSync(DB_FILE);
    } catch {
        // The database may not exist.
    }
}

// Loads test data into the database and returns it as a string for comparison.
function csvsql(csvFile, db = null) {
    if (!db) db = 'sqlite:///' + DB_FILE;

    const args = ['--db', db, '--tables', 'foo', '--insert', csvFile, '--no-inference'];
    const utility = new CSVSQL(args, new StringStream(), new StringStream());
    utility.run();

    return fs.readFileSync(csvFile, 'utf8').trim();
}

test.beforeEach(removeDb);
test.afterEach(removeDb);

utils.emptyFileTests(test, SQL2CSV);

test('launch_new_instance', () => {
    getOutput(SQL2CSV, ['--query', 'select 1']);
});

test('encoding', () => {
    getOutput(SQL2CSV, ['-e', 'latin1', 'examples/test.sql']);
});

test('query', () => {
    const csv = getOutput(SQL2CSV, ['--query', 'select 6*9 as question']);
    assert.ok(csv.includes('question'));
    assert.ok(csv.includes('54'));
});

test('file', () => {
    const csv = getOutput(SQL2CSV, ['examples/test.sql']);
    assert.ok(csv.includes('question'));
    assert.ok(csv.includes('36'));
});

test('file_with_query', () => {
    const csv = getOutput(SQL2CSV, ['examples/test.sql', '--query', 'select 6*9 as question']);
    assert.ok(csv.includes('question'));
    assert.ok(csv.includes('54'));
});

test('stdin', () => {
    withStdin('select cast(3.1415 * 13.37 as integer) as answer', () => {
        const csv = getOutput(SQL2CSV, []);
        assert.ok(csv.includes('answer'));
        assert.ok(csv.includes('42'));
    });
});

test('stdin_with_query', () => {
    withStdin('select cast(3.1415 * 13.37 as integer) as answer', () => {
        const csv = getOutput(SQL2CSV, ['--query', 'select 6*9 as question']);
        assert.ok(csv.includes('question'));
        assert.ok(csv.includes('54'));
    });
});

test('stdin_with_file', () => {
    withStdin('select cast(3.1415 * 13.37 as integer) as answer', () => {
        const csv = getOutput(SQL2CSV, ['examples/test.sql']);
        assert.ok(csv.includes('question'));
        assert.ok(csv.includes('36'));
    });
});

test('stdin_with_file_and_query', () => {
    withStdin('select cast(3.1415 * 13.37 as integer) as answer', () => {
        const csv = getOutput(SQL2CSV, ['examples/test.sql', '--query', 'select 6*9 as question']);
        assert.ok(csv.includes('question'));
        assert.ok(csv.includes('54'));
    });
});

test('unicode', () => {
    const expected = csvsql('examples/test_utf8.csv');
    const csv = getOutput(SQL2CSV, ['--db', 'sqlite:///' + DB_FILE, '--query', 'select * from foo']);
    assert.strictEqual(csv.trim(), expected);
});

test('no_header_row', () => {
    csvsql('examples/dummy.csv');
    const csv = getOutput(SQL2CSV, [
        '--db', 'sqlite:///' + DB_FILE, '--no-header-row', '--query', 'select * from foo',
    ]);

    assert.ok(!csv.includes('a,b,c'));
    assert.ok(csv.includes('1,2,3'));
});

test('linenumbers', () => {
    csvsql('examples/dummy.csv');
    const csv = getOutput(SQL2CSV, [
        '--db', 'sqlite:///' + DB_FILE, '--linenumbers', '--query', 'select * from foo',
    ]);

    assert.ok(csv.includes('line_number,a,b,c'));
    assert.ok(csv.includes('1,1,2,3'));
});

test('wildcard_on_sqlite', () => {
    csvsql('examples/iris.csv');
    const csv = getOutput(SQL2CSV, [
        '--db', 'sqlite:///' + DB_FILE, '--query', "select * from foo where species LIKE '%'",
    ]);

    assert.ok(csv.includes('sepal_length,sepal_width,petal_length,petal_width,species'));
    assert.ok(csv.includes('5.1,3.5,1.4,0.2,Iris-setosa'));
});
