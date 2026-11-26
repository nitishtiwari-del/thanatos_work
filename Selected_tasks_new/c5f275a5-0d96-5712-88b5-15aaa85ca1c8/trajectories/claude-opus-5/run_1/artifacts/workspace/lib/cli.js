'use strict';
// csvkit's shared command line machinery.

const fs = require('node:fs');
const path = require('node:path');

const argparse = require('./py/argparse.js');
const pycsv = require('./py/csv.js');
const textio = require('./py/textio.js');
const warnings = require('./py/warnings.js');
const { PyError, StopIteration_, pyRepr } = require('./py/errors.js');
const agateCsv = require('./agate/csv.js');
const agateTypes = require('./agate/types.js');
const { letterName } = require('./agate/utils.js');
const { ColumnIdentifierError, RequiredHeaderError } = require('./exceptions.js');
const { Decimal } = require('./py/decimal.js');
const { pyFloat } = require('./py/float.js');
const { PyDate, PyDateTime, PyTimeDelta } = require('./py/datetime.js');

const VERSION = '2.2.0';
const QUOTING_CHOICES = [0, 1, 2, 3];

// Buffered output stream writing bytes to a file descriptor.
class OutputStream {
    constructor(fd) {
        this.fd = fd;
        this.chunks = [];
        this.size = 0;
        this.closed = false;
    }

    write(text) {
        if (text === '') return;
        this.chunks.push(text);
        this.size += text.length;
        if (this.size > 65536) this.flush();
    }

    writeBytes(buffer) {
        this.flush();
        this._writeBuffer(buffer);
    }

    flush() {
        if (!this.chunks.length) return;
        const text = this.chunks.join('');
        this.chunks = [];
        this.size = 0;
        this._writeBuffer(Buffer.from(text, 'utf8'));
    }

    _writeBuffer(buffer) {
        let offset = 0;
        while (offset < buffer.length) {
            try {
                offset += fs.writeSync(this.fd, buffer, offset);
            } catch (err) {
                if (err.code === 'EAGAIN') continue;
                if (err.code === 'EPIPE') return;
                throw err;
            }
        }
    }
}

const STDOUT = new OutputStream(1);
const STDERR = new OutputStream(2);

process.on('exit', () => {
    STDOUT.flush();
    STDERR.flush();
});

class CSVKitUtility {
    constructor(args = null, outputFile = null, errorFile = null) {
        this.description = this.constructor.description || '';
        this.epilog = this.constructor.epilog || '';
        this.overrideFlags = this.constructor.overrideFlags || [];

        this.stdout = outputFile || STDOUT;
        this.stderr = errorFile || STDERR;
        this.outputFile = this.stdout;
        this.errorFile = this.stderr;

        warnings.setStderr((text) => this.stderr.write(text));

        if (args === null) args = process.argv.slice(2);

        this._initCommonParser();
        this.addArguments();
        this.args = this.argparser.parseArgs(args);

        this.readerKwargs = this._extractCSVReaderKwargs();
        this.writerKwargs = this._extractCSVWriterKwargs();
    }

    get progName() {
        return this.constructor.progName;
    }

    addArguments() {
        throw new Error('add_arguments must be provided by each subclass of CSVKitUtility.');
    }

    main() {
        throw new Error('main must be provided by each subclass of CSVKitUtility.');
    }

    run() {
        if (!this.overrideFlags.includes('f')) {
            this.inputFile = this._openInputFile(this.args.input_path);
        }

        if (this.args.add_bom) {
            this.outputFile.writeBytes(Buffer.from([0xef, 0xbb, 0xbf]));
        }

        try {
            if (this.args.no_header_row) {
                warnings.filterWarnings({ message: 'Column names not specified', module: 'agate' });
            }
            this.main();
        } finally {
            if (!this.overrideFlags.includes('f') && this.inputFile) this.inputFile.close();
        }
    }

    _initCommonParser() {
        const parser = new argparse.ArgumentParser({
            prog: this.progName,
            description: this.description,
            epilog: this.epilog,
            io: {
                stdout: (s) => this.stdout.write(s),
                stderr: (s) => this.stderr.write(s),
            },
        });
        this.argparser = parser;
        parser.version = `${this.progName} ${VERSION}`;

        const omitted = (flag) => this.overrideFlags.includes(flag);

        if (!omitted('f')) {
            parser.addArgument([], {
                metavar: 'FILE',
                nargs: '?',
                dest: 'input_path',
                help: 'The CSV file to operate on. If omitted, will accept input as piped data via STDIN.',
            });
        }
        if (!omitted('d')) {
            parser.addArgument(['-d', '--delimiter'], {
                dest: 'delimiter',
                help: 'Delimiting character of the input CSV file.',
            });
        }
        if (!omitted('t')) {
            parser.addArgument(['-t', '--tabs'], {
                dest: 'tabs',
                action: 'store_true',
                help: 'Specify that the input CSV file is delimited with tabs. Overrides "-d".',
            });
        }
        if (!omitted('q')) {
            parser.addArgument(['-q', '--quotechar'], {
                dest: 'quotechar',
                help: 'Character used to quote strings in the input CSV file.',
            });
        }
        if (!omitted('u')) {
            parser.addArgument(['-u', '--quoting'], {
                dest: 'quoting',
                type: argparse.pyInt,
                choices: QUOTING_CHOICES,
                help:
                    'Quoting style used in the input CSV file: 0 quote minimal, 1 quote all, ' +
                    '2 quote non-numeric, 3 quote none.',
            });
        }
        if (!omitted('b')) {
            parser.addArgument(['-b', '--no-doublequote'], {
                dest: 'doublequote',
                action: 'store_false',
                help: 'Whether or not double quotes are doubled in the input CSV file.',
            });
        }
        if (!omitted('p')) {
            parser.addArgument(['-p', '--escapechar'], {
                dest: 'escapechar',
                help:
                    'Character used to escape the delimiter if --quoting 3 ("quote none") is specified and to escape ' +
                    'the QUOTECHAR if --no-doublequote is specified.',
            });
        }
        if (!omitted('z')) {
            parser.addArgument(['-z', '--maxfieldsize'], {
                dest: 'field_size_limit',
                type: argparse.pyInt,
                help: 'Maximum length of a single field in the input CSV file.',
            });
        }
        if (!omitted('e')) {
            parser.addArgument(['-e', '--encoding'], {
                dest: 'encoding',
                default: process.env.PYTHONIOENCODING || 'utf-8-sig',
                help: 'Specify the encoding of the input CSV file.',
            });
        }
        if (!omitted('L')) {
            parser.addArgument(['-L', '--locale'], {
                dest: 'locale',
                default: 'en_US',
                help: 'Specify the locale (en_US) of any formatted numbers.',
            });
        }
        if (!omitted('S')) {
            parser.addArgument(['-S', '--skipinitialspace'], {
                dest: 'skipinitialspace',
                action: 'store_true',
                help: 'Ignore whitespace immediately following the delimiter.',
            });
        }
        if (!omitted('I')) {
            parser.addArgument(['--blanks'], {
                dest: 'blanks',
                action: 'store_true',
                help: 'Do not convert "", "na", "n/a", "none", "null", "." to NULL.',
            });
            parser.addArgument(['--null-value'], {
                dest: 'null_values',
                nargs: '+',
                default: [],
                help: 'Convert this value to NULL. --null-value can be specified multiple times.',
            });
            parser.addArgument(['--date-format'], {
                dest: 'date_format',
                help: 'Specify a strptime date format string like "%%m/%%d/%%Y".',
            });
            parser.addArgument(['--datetime-format'], {
                dest: 'datetime_format',
                help: 'Specify a strptime datetime format string like "%%m/%%d/%%Y %%I:%%M %%p".',
            });
            parser.addArgument(['--no-leading-zeroes'], {
                dest: 'no_leading_zeroes',
                action: 'store_true',
                help: 'Do not convert a numeric value with leading zeroes to a number.',
            });
        }
        if (!omitted('H')) {
            parser.addArgument(['-H', '--no-header-row'], {
                dest: 'no_header_row',
                action: 'store_true',
                help: 'Specify that the input CSV file has no header row. Will create default headers (a,b,c,...).',
            });
        }
        if (!omitted('K')) {
            parser.addArgument(['-K', '--skip-lines'], {
                dest: 'skip_lines',
                type: argparse.pyInt,
                default: 0,
                help:
                    'Specify the number of initial lines to skip before the header row (e.g. comments, copyright ' +
                    'notices, empty rows).',
            });
        }
        if (!omitted('v')) {
            parser.addArgument(['-v', '--verbose'], {
                dest: 'verbose',
                action: 'store_true',
                help: 'Print detailed tracebacks when errors occur.',
            });
        }

        if (!omitted('l')) {
            parser.addArgument(['-l', '--linenumbers'], {
                dest: 'line_numbers',
                action: 'store_true',
                help:
                    'Insert a column of line numbers at the front of the output. Useful when piping to grep or as a ' +
                    'simple primary key.',
            });
        }
        if (!omitted('add-bom')) {
            parser.addArgument(['--add-bom'], {
                dest: 'add_bom',
                action: 'store_true',
                help: 'Add the UTF-8 byte-order mark (BOM) to the output, for Excel compatibility',
            });
        }

        if (!omitted('zero')) {
            parser.addArgument(['--zero'], {
                dest: 'zero_based',
                action: 'store_true',
                help:
                    'When interpreting or displaying column numbers, use zero-based numbering instead of the default ' +
                    '1-based numbering.',
            });
        }

        parser.addArgument(['-V', '--version'], {
            action: 'version',
            version: `%(prog)s ${VERSION}`,
            help: 'Display version information and exit.',
        });
    }

    _openInputFile(inputPath, opened = false) {
        if (!inputPath || inputPath === '-') {
            // Standard input is a single stream: reopening it must continue
            // where the previous reader stopped.
            if (!this._stdinFile) {
                this._stdinFile = textio.openTextFile(inputPath, this.args.encoding);
            }
            return this._stdinFile;
        }
        return new textio.LazyFile(textio.openTextFile(inputPath, this.args.encoding));
    }

    _extractCSVReaderKwargs() {
        const kwargs = {};

        const fieldSizeLimit = this.args.field_size_limit;
        if (fieldSizeLimit !== null && fieldSizeLimit !== undefined) {
            pycsv.setFieldSizeLimit(fieldSizeLimit);
        }

        if (this.args.tabs) kwargs.delimiter = '\t';
        else if (this.args.delimiter) kwargs.delimiter = this.args.delimiter;

        for (const arg of ['quotechar', 'quoting', 'doublequote', 'escapechar', 'skipinitialspace']) {
            const value = this.args[arg];
            if (value !== null && value !== undefined) kwargs[arg] = value;
        }

        if (this.args.no_header_row) kwargs.header = !this.args.no_header_row;

        return kwargs;
    }

    _extractCSVWriterKwargs() {
        const kwargs = {};
        if (this.args.line_numbers) kwargs.lineNumbers = true;
        return kwargs;
    }

    getColumnTypes() {
        const typeKwargs = {};
        if (this.args.blanks) typeKwargs.nullValues = [];
        else typeKwargs.nullValues = agateTypes.DEFAULT_NULL_VALUES.slice();

        for (const nullValue of this.args.null_values || []) {
            typeKwargs.nullValues.push(nullValue);
        }

        const textType = new agateTypes.Text(typeKwargs);

        let typeList;
        if (this.args.no_inference) {
            typeList = [textType];
        } else {
            const numberType = new agateTypes.Number({
                locale: this.args.locale,
                noLeadingZeroes: this.args.no_leading_zeroes,
                ...typeKwargs,
            });

            if (this.args.out_quoting === 2) {
                typeList = [numberType, textType];
            } else {
                typeList = [
                    new agateTypes.Boolean(typeKwargs),
                    new agateTypes.TimeDelta(typeKwargs),
                    new agateTypes.Date({ dateFormat: this.args.date_format, ...typeKwargs }),
                    new agateTypes.DateTime({ datetimeFormat: this.args.datetime_format, ...typeKwargs }),
                    textType,
                ];

                if (this.args.datetime_format) typeList.splice(typeList.length - 1, 0, numberType);
                else if (this.args.date_format) typeList.splice(typeList.length - 2, 0, numberType);
                else typeList.splice(1, 0, numberType);
            }
        }

        return new agateTypes.TypeTester({ types: typeList });
    }

    getColumnOffset() {
        return this.args.zero_based ? 0 : 1;
    }

    skipLines() {
        if (typeof this.args.skip_lines === 'number') {
            while (this.args.skip_lines > 0) {
                this.inputFile.readline();
                this.args.skip_lines -= 1;
            }
        } else {
            throw new PyError('skip_lines argument must be an int', 'ValueError');
        }

        return this.inputFile;
    }

    getRowsAndColumnNamesAndColumnIds(kwargs = {}) {
        const rows = new agateCsv.Reader(this.skipLines(), kwargs);

        const nextRow = rows.nextRow();
        if (nextRow === null) return [[], [], []];

        let columnNames;
        const buffered = [];
        if (this.args.no_header_row) {
            buffered.push(nextRow);
            columnNames = makeDefaultHeaders(nextRow.length);
        } else {
            columnNames = nextRow;
        }

        let columnOffset = this.getColumnOffset();
        if (kwargs.lineNumbers) columnOffset -= 1;

        const columnIds = parseColumnIdentifiers(
            this.args.columns,
            columnNames,
            columnOffset,
            this.args.not_columns
        );

        const iterator = {
            [Symbol.iterator]() {
                return this;
            },
            next() {
                if (buffered.length) return { done: false, value: buffered.shift() };
                const row = rows.nextRow();
                if (row === null) return { done: true, value: undefined };
                return { done: false, value: row };
            },
        };

        return [iterator, columnNames, columnIds];
    }

    printColumnNames() {
        if (this.args.no_header_row) {
            throw new RequiredHeaderError('You cannot use --no-header-row with the -n or --names options.');
        }

        const start = this.args.zero_based ? 0 : 1;

        const rows = new agateCsv.Reader(this.skipLines(), this.readerKwargs);
        const columnNames = rows.nextRow();
        if (columnNames === null) throw new StopIteration_('');

        columnNames.forEach((c, i) => {
            this.outputFile.write(`${String(i + start).padStart(3)}: ${c}\n`);
        });
    }

    additionalInputExpected() {
        return isatty(0) && !this.args.input_path;
    }
}

function isatty(fd) {
    try {
        return process.stdin.isTTY === true && fd === 0;
    } catch {
        return false;
    }
}

function defaultStrDecimal(obj) {
    if (obj instanceof PyDate || obj instanceof PyDateTime) return obj.isoformat();
    if (obj instanceof Decimal) return obj.toString();
    throw new PyError(`${pyRepr(obj)} is not JSON serializable`, 'TypeError');
}

function defaultFloatDecimal(obj) {
    if (obj instanceof PyTimeDelta) return pyFloat(obj.totalSeconds());
    if (obj instanceof Decimal) return pyFloat(obj.toNumber());
    return defaultStrDecimal(obj);
}

function makeDefaultHeaders(n) {
    const headers = [];
    for (let i = 0; i < n; i++) headers.push(letterName(i));
    return headers;
}

const { isDigitChar } = require('./py/unicodedata.js');

function isDigitString(s) {
    if (s.length === 0) return false;
    for (const ch of s) {
        if (!isDigitChar(ch.codePointAt(0))) return false;
    }
    return true;
}

function matchColumnIdentifier(columnNames, c, columnOffset = 1) {
    if (typeof c === 'string' && !isDigitString(c) && columnNames.includes(c)) {
        return columnNames.indexOf(c);
    }

    let index;
    try {
        index = (typeof c === 'number' ? c : argparse.pyInt(c)) - columnOffset;
    } catch {
        throw new ColumnIdentifierError(
            `Column '${c}' is invalid. It is neither an integer nor a column name. ` +
                `Column names are: ${reprList(columnNames)}`
        );
    }

    if (index < 0) {
        throw new ColumnIdentifierError(`Column ${index + columnOffset} is invalid. Columns are 1-based.`);
    }

    if (index >= columnNames.length) {
        throw new ColumnIdentifierError(
            `Column ${index + columnOffset} is invalid. The last column is '${columnNames[columnNames.length - 1]}' ` +
                `at index ${columnNames.length - 1 + columnOffset}.`
        );
    }

    return index;
}

// repr(list)[1:-1]
function reprList(values) {
    return values.map((v) => pyRepr(v)).join(', ');
}

function parseColumnIdentifiers(ids, columnNames, columnOffset = 1, excludedColumns = null) {
    if (!columnNames.length) return [];

    if (!ids && !excludedColumns) {
        return columnNames.map((_, i) => i);
    }

    let columns = [];

    if (ids) {
        for (const c of ids.split(',')) {
            try {
                columns.push(matchColumnIdentifier(columnNames, c, columnOffset));
            } catch (err) {
                if (!(err instanceof ColumnIdentifierError)) throw err;

                let a;
                let b;
                if (c.includes(':')) {
                    const idx = c.indexOf(':');
                    a = c.slice(0, idx);
                    b = c.slice(idx + 1);
                } else if (c.includes('-')) {
                    const idx = c.indexOf('-');
                    a = c.slice(0, idx);
                    b = c.slice(idx + 1);
                } else {
                    throw err;
                }

                let start;
                let end;
                try {
                    start = a ? argparse.pyInt(a) : 1;
                    end = b ? argparse.pyInt(b) + 1 : columnNames.length + 1;
                } catch {
                    throw new ColumnIdentifierError(
                        'Invalid range %s. Ranges must be two integers separated by a - or : character.'
                    );
                }

                for (let x = start; x < end; x++) {
                    columns.push(matchColumnIdentifier(columnNames, x, columnOffset));
                }
            }
        }
    } else {
        columns = columnNames.map((_, i) => i);
    }

    const excludes = [];

    if (excludedColumns) {
        for (const c of excludedColumns.split(',')) {
            try {
                excludes.push(matchColumnIdentifier(columnNames, c, columnOffset));
            } catch (err) {
                if (!(err instanceof ColumnIdentifierError)) throw err;

                let a;
                let b;
                if (c.includes(':')) {
                    const idx = c.indexOf(':');
                    a = c.slice(0, idx);
                    b = c.slice(idx + 1);
                } else if (c.includes('-')) {
                    const idx = c.indexOf('-');
                    a = c.slice(0, idx);
                    b = c.slice(idx + 1);
                } else {
                    continue;
                }

                let start;
                let end;
                try {
                    start = a ? argparse.pyInt(a) : 1;
                    end = b ? argparse.pyInt(b) + 1 : columnNames.length;
                } catch {
                    throw new ColumnIdentifierError(
                        'Invalid range %s. Ranges must be two integers separated by a - or : character.'
                    );
                }

                for (let x = start; x < end; x++) {
                    excludes.push(matchColumnIdentifier(columnNames, x, columnOffset));
                }
            }
        }
    }

    return columns.filter((c) => !excludes.includes(c));
}

// Runs a utility, reproducing csvkit's exception handling and exit codes.
function launch(UtilityClass) {
    let utility = null;
    let verbose = false;
    try {
        utility = new UtilityClass();
        verbose = Boolean(utility.args.verbose);
        utility.run();
        utility.stdout.flush();
        utility.stderr.flush();
        process.exitCode = 0;
    } catch (err) {
        if (err instanceof argparse.SystemExit) {
            if (utility) {
                utility.stdout.flush();
                utility.stderr.flush();
            }
            process.exitCode = err.code;
            return;
        }
        if (err instanceof SystemExitError) {
            if (utility) {
                utility.stdout.flush();
                utility.stderr.flush();
            }
            process.exitCode = err.code;
            return;
        }

        const stdout = utility ? utility.stdout : new OutputStream(1);
        const stderr = utility ? utility.stderr : new OutputStream(2);
        stdout.flush();

        if (!(err instanceof PyError)) {
            // An internal error: report it like an unexpected Python exception.
            stderr.write(`${err.stack}\n`);
            stderr.flush();
            process.exitCode = 1;
            return;
        }

        if (verbose) {
            stderr.write('Traceback (most recent call last):\n');
            stderr.write(`${err.pyName}: ${err.pyStr()}\n`);
        } else if (err.pyName === 'UnicodeDecodeError') {
            stderr.write(
                `Your file is not "${utility.args.encoding}" encoded. Please specify the correct encoding with the ` +
                    '--encoding flag. Use the -v flag to see the complete error.\n'
            );
        } else {
            stderr.write(`${err.pyName}: ${err.pyStr()}\n`);
        }
        stderr.flush();
        process.exitCode = 1;
    }
}

class SystemExitError extends Error {
    constructor(code) {
        super(`exit ${code}`);
        this.code = code;
    }
}

module.exports = {
    CSVKitUtility,
    OutputStream,
    QUOTING_CHOICES,
    VERSION,
    launch,
    SystemExitError,
    isatty,
    makeDefaultHeaders,
    matchColumnIdentifier,
    parseColumnIdentifiers,
    defaultStrDecimal,
    defaultFloatDecimal,
};
