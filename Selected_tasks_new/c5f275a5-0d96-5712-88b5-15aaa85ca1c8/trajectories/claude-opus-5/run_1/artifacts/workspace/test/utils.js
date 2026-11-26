'use strict';
// Helpers for the ported csvkit tests.

const assert = require('node:assert');

const textio = require('../lib/py/textio.js');
const warnings = require('../lib/py/warnings.js');
const pycsv = require('../lib/py/csv.js');
const { SystemExit } = require('../lib/py/argparse.js');
const { SystemExitError } = require('../lib/cli.js');

// An in-memory output stream with the interface the utilities expect.
class StringStream {
    constructor() {
        this.parts = [];
    }

    write(text) {
        this.parts.push(text);
    }

    writeBytes(buffer) {
        this.parts.push(buffer.toString('utf8'));
    }

    flush() {}

    getValue() {
        return this.parts.join('');
    }
}

function getOutput(Utility, args) {
    const outputFile = new StringStream();
    const errorFile = new StringStream();
    const utility = new Utility(args, outputFile, errorFile);
    utility.run();
    return outputFile.getValue();
}

function getOutputAsList(Utility, args) {
    return getOutput(Utility, args).split('\n');
}

function getOutputRows(Utility, args) {
    const text = getOutput(Utility, args);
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

function assertRows(Utility, args, rows) {
    const output = getOutputRows(Utility, args);
    rows.forEach((row, i) => {
        assert.deepStrictEqual(output[i], row);
    });
    assert.strictEqual(output.length, rows.length);
}

function assertLines(Utility, args, rows, newlineAtEof = true) {
    const lines = getOutputAsList(Utility, args);
    const expected = newlineAtEof ? rows.concat(['']) : rows;

    expected.forEach((row, i) => {
        assert.strictEqual(lines[i], row);
    });
    assert.strictEqual(lines.length, expected.length);
}

// Runs a utility that is expected to exit with a usage error.
function assertError(Utility, options, message, args = ['examples/dummy.csv']) {
    const command = Utility.progName;
    const outputFile = new StringStream();
    const errorFile = new StringStream();

    let code = null;
    try {
        const utility = new Utility(options.concat(args), outputFile, errorFile);
        utility.run();
    } catch (err) {
        if (err instanceof SystemExit || err instanceof SystemExitError) code = err.code;
        else throw err;
    }

    assert.strictEqual(code, 2);
    const lines = errorFile.getValue().split('\n').filter((line) => line !== '');
    assert.strictEqual(lines[lines.length - 1], `${command}: error: ${message}`);
}

// The mixins from tests/utils.py, as reusable test registrations.
function emptyFileTests(test, Utility, defaultArgs = []) {
    test('empty', () => {
        withStdin(readExampleBytes('examples/empty.csv'), () => {
            const utility = new Utility(defaultArgs, new StringStream(), new StringStream());
            utility.run();
        });
    });
}

function namesTests(test, Utility) {
    test('names', () => {
        const output = getOutputAsList(Utility, ['-n', 'examples/dummy.csv']);
        assert.strictEqual(output[0], '  1: a');
        assert.strictEqual(output[1], '  2: b');
        assert.strictEqual(output[2], '  3: c');
    });

    test('invalid_options', () => {
        const { RequiredHeaderError } = require('../lib/exceptions.js');
        assert.throws(() => {
            const utility = new Utility(
                ['-n', '--no-header-row', 'examples/dummy.csv'],
                new StringStream(),
                new StringStream()
            );
            utility.run();
        }, RequiredHeaderError);
    });
}

function columnsTests(test, Utility, columnsArgs = []) {
    test('invalid_column', () => {
        const { ColumnIdentifierError } = require('../lib/exceptions.js');
        assert.throws(() => {
            const utility = new Utility(
                columnsArgs.concat(['-c', '0', 'examples/dummy.csv']),
                new StringStream(),
                new StringStream()
            );
            utility.run();
        }, ColumnIdentifierError);
    });
}

function readExampleBytes(name) {
    return require('node:fs').readFileSync(name);
}

// Replaces standard input with the given content for the duration of `fn`.
function withStdin(content, fn) {
    const buffer = Buffer.isBuffer(content) ? content : Buffer.from(content, 'utf8');
    textio.setStdinBytes(buffer);
    try {
        return fn();
    } finally {
        textio.setStdinBytes(null);
    }
}

function readExample(name) {
    return require('node:fs').readFileSync(name, 'utf8');
}

// The upstream test suite silences agate's warnings.
warnings.filterWarnings({ module: 'agate' });

module.exports = {
    StringStream,
    emptyFileTests,
    namesTests,
    columnsTests,
    readExampleBytes,
    getOutput,
    getOutputAsList,
    getOutputRows,
    assertRows,
    assertLines,
    assertError,
    withStdin,
    readExample,
};
