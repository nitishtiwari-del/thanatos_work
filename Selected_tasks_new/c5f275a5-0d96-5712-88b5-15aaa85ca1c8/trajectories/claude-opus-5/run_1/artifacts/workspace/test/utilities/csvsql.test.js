'use strict';

const test = require('node:test');
const assert = require('node:assert');
const fs = require('node:fs');

const { CSVSQL } = require('../../lib/utilities/csvsql.js');
const { SQL2CSV } = require('../../lib/utilities/sql2csv.js');
const utils = require('../utils.js');

const { assertError, getOutput, withStdin, StringStream } = utils;

const DB_FILE = 'foo_csvsql.db';

function removeDb() {
    try {
        fs.unlinkSync(DB_FILE);
    } catch {
        // The database may not exist.
    }
}

test.beforeEach(removeDb);
test.afterEach(removeDb);

utils.emptyFileTests(test, CSVSQL);

test('launch_new_instance', () => {
    getOutput(CSVSQL, ['examples/dummy.csv']);
});

test('options', () => {
    const cases = [
        [
            ['--db', 'sqlite:///:memory:', '--dialect', 'sqlite'],
            'The --dialect option is only valid when neither --db nor --query are specified.',
        ],
        [['--insert'], 'The --insert option is only valid when either --db or --query is specified.'],
        [
            ['--db', 'sqlite:///:memory:', '--insert', '--no-create', '--overwrite'],
            'The --overwrite option is only valid if --no-create is not specified.',
        ],
        [
            ['--db', 'sqlite:///:memory:', '--insert', '--no-create', '--create-if-not-exists'],
            'The --no-create and --create-if-not-exists options are mutually exclusive.',
        ],
    ];
    for (const [args, message] of cases) {
        assertError(CSVSQL, args, message);
    }
});

test('insert_options', () => {
    const cases = [
        ['--no-create'],
        ['--create-if-not-exists'],
        ['--overwrite'],
        ['--before-insert'],
        ['--after-insert'],
        ['--chunk-size', '1'],
    ];
    for (const args of cases) {
        assertError(CSVSQL, args, `The ${args[0]} option is only valid if --insert is also specified.`);
    }
});

test('create_table', () => {
    const sql = getOutput(CSVSQL, ['--tables', 'foo', 'examples/testfixed_converted.csv']);

    assert.strictEqual(
        sql.split('\t').join('  '),
        'CREATE TABLE foo (\n' +
            '  text VARCHAR NOT NULL, \n' +
            '  date DATE, \n' +
            '  integer DECIMAL, \n' +
            '  boolean BOOLEAN, \n' +
            '  float DECIMAL, \n' +
            '  time DATETIME, \n' +
            '  datetime TIMESTAMP, \n' +
            '  empty_column BOOLEAN\n' +
            ');\n'
    );
});

test('no_blanks', () => {
    const sql = getOutput(CSVSQL, ['--tables', 'foo', 'examples/blanks.csv']);

    assert.strictEqual(
        sql.split('\t').join('  '),
        'CREATE TABLE foo (\n' +
            '  a BOOLEAN, \n' +
            '  b BOOLEAN, \n' +
            '  c BOOLEAN, \n' +
            '  d BOOLEAN, \n' +
            '  e BOOLEAN, \n' +
            '  f BOOLEAN\n' +
            ');\n'
    );
});

test('blanks', () => {
    const sql = getOutput(CSVSQL, ['--tables', 'foo', '--blanks', 'examples/blanks.csv']);

    assert.strictEqual(
        sql.split('\t').join('  '),
        'CREATE TABLE foo (\n' +
            '  a VARCHAR NOT NULL, \n' +
            '  b VARCHAR NOT NULL, \n' +
            '  c VARCHAR NOT NULL, \n' +
            '  d VARCHAR NOT NULL, \n' +
            '  e VARCHAR NOT NULL, \n' +
            '  f VARCHAR NOT NULL\n' +
            ');\n'
    );
});

test('no_inference', () => {
    const sql = getOutput(CSVSQL, ['--tables', 'foo', '--no-inference', 'examples/testfixed_converted.csv']);

    assert.strictEqual(
        sql.split('\t').join('  '),
        'CREATE TABLE foo (\n' +
            '  text VARCHAR NOT NULL, \n' +
            '  date VARCHAR, \n' +
            '  integer VARCHAR, \n' +
            '  boolean VARCHAR, \n' +
            '  float VARCHAR, \n' +
            '  time VARCHAR, \n' +
            '  datetime VARCHAR, \n' +
            '  empty_column VARCHAR\n' +
            ');\n'
    );
});

test('no_header_row', () => {
    const sql = getOutput(CSVSQL, ['--tables', 'foo', '--no-header-row', 'examples/no_header_row.csv']);

    assert.strictEqual(
        sql.split('\t').join('  '),
        'CREATE TABLE foo (\n' +
            '  a BOOLEAN NOT NULL, \n' +
            '  b DECIMAL NOT NULL, \n' +
            '  c DECIMAL NOT NULL\n' +
            ');\n'
    );
});

test('linenumbers', () => {
    const sql = getOutput(CSVSQL, ['--tables', 'foo', '--linenumbers', 'examples/dummy.csv']);

    assert.strictEqual(
        sql.split('\t').join('  '),
        'CREATE TABLE foo (\n' +
            '  a BOOLEAN NOT NULL, \n' +
            '  b DECIMAL NOT NULL, \n' +
            '  c DECIMAL NOT NULL\n' +
            ');\n'
    );
});

test('stdin', () => {
    withStdin('a,b,c\n4,2,3\n', () => {
        const sql = getOutput(CSVSQL, ['--tables', 'foo']);

        assert.strictEqual(
            sql.split('\t').join('  '),
            'CREATE TABLE foo (\n' +
                '  a DECIMAL NOT NULL, \n' +
                '  b DECIMAL NOT NULL, \n' +
                '  c DECIMAL NOT NULL\n' +
                ');\n'
        );
    });
});

test('stdin_and_filename', () => {
    withStdin('a,b,c\n1,2,3\n', () => {
        const sql = getOutput(CSVSQL, ['-', 'examples/dummy.csv']);

        assert.ok(sql.includes('CREATE TABLE stdin'));
        assert.ok(sql.includes('CREATE TABLE dummy'));
    });
});

test('query', () => {
    withStdin('a,b,c\n1,2,3\n', () => {
        const sql = getOutput(CSVSQL, [
            '--query',
            'SELECT m.usda_id, avg(i.sepal_length) AS mean_sepal_length FROM iris AS i JOIN irismeta AS m ON ' +
                '(i.species = m.species) GROUP BY m.species',
            'examples/iris.csv',
            'examples/irismeta.csv',
        ]);

        assert.ok(sql.includes('usda_id,mean_sepal_length'));
        assert.ok(sql.includes('IRSE,5.00'));
        assert.ok(sql.includes('IRVE2,5.936'));
        assert.ok(sql.includes('IRVI,6.58'));
    });
});

test('query_empty', () => {
    withStdin('', () => {
        const output = getOutput(CSVSQL, ['--query', 'SELECT 1']);
        assert.strictEqual(output, '1\n1\n');
    });
});

test('query_text', () => {
    const sql = getOutput(CSVSQL, [
        '--query', 'SELECT text FROM testfixed_converted WHERE text LIKE "Chicago%"',
        'examples/testfixed_converted.csv',
    ]);

    assert.strictEqual(sql, 'text\nChicago Reader\nChicago Sun-Times\nChicago Tribune\n');
});

test('query_file', () => {
    const sql = getOutput(CSVSQL, ['--query', 'examples/test_query.sql', 'examples/testfixed_converted.csv']);

    assert.strictEqual(sql, 'question,text\n36,©\n');
});

test('query_update', () => {
    const sql = getOutput(CSVSQL, ['--query', 'UPDATE dummy SET a=10 WHERE a=1', '--no-inference',
        'examples/dummy.csv']);

    assert.strictEqual(sql, '');
});

test('before_after_insert', () => {
    getOutput(CSVSQL, [
        '--db', 'sqlite:///' + DB_FILE, '--insert', 'examples/dummy.csv', '--before-insert',
        'SELECT 1; CREATE TABLE foobar (date DATE)', '--after-insert', 'INSERT INTO dummy VALUES (0, 5, 6)',
    ]);

    let output = getOutput(SQL2CSV, ['--db', 'sqlite:///' + DB_FILE, '--query', 'SELECT * FROM foobar']);
    assert.strictEqual(output, 'date\n');

    output = getOutput(SQL2CSV, ['--db', 'sqlite:///' + DB_FILE, '--query', 'SELECT * FROM dummy']);
    assert.strictEqual(output, 'a,b,c\n1,2.0,3.0\n0,5.0,6.0\n');
});

test('no_prefix_unique_constraint', () => {
    getOutput(CSVSQL, ['--db', 'sqlite:///' + DB_FILE, '--insert', 'examples/dummy.csv', '--unique-constraint', 'a']);
    assert.throws(() => {
        getOutput(CSVSQL, ['--db', 'sqlite:///' + DB_FILE, '--insert', 'examples/dummy.csv', '--no-create']);
    }, (err) => err.pyName === 'IntegrityError');
});

test('prefix_unique_constraint', () => {
    getOutput(CSVSQL, ['--db', 'sqlite:///' + DB_FILE, '--insert', 'examples/dummy.csv', '--unique-constraint', 'a']);
    getOutput(CSVSQL, [
        '--db', 'sqlite:///' + DB_FILE, '--insert', 'examples/dummy.csv', '--no-create', '--prefix', 'OR IGNORE',
    ]);
});

test('no_create_if_not_exists', () => {
    getOutput(CSVSQL, ['--db', 'sqlite:///' + DB_FILE, '--insert', '--tables', 'foo', 'examples/foo1.csv']);
    assert.throws(() => {
        getOutput(CSVSQL, ['--db', 'sqlite:///' + DB_FILE, '--insert', '--tables', 'foo', 'examples/foo2.csv']);
    }, (err) => err.pyName === 'OperationalError');
});

test('create_if_not_exists', () => {
    getOutput(CSVSQL, ['--db', 'sqlite:///' + DB_FILE, '--insert', '--tables', 'foo', 'examples/foo1.csv']);
    getOutput(CSVSQL, [
        '--db', 'sqlite:///' + DB_FILE, '--insert', '--tables', 'foo', 'examples/foo2.csv', '--create-if-not-exists',
    ]);
});
