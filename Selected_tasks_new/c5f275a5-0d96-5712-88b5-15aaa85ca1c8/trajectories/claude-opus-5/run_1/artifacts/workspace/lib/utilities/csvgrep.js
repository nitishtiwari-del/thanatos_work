'use strict';

const { CSVKitUtility, launch } = require('../cli.js');
const agateCsv = require('../agate/csv.js');
const { FilteringCSVReader } = require('../grep.js');
const re = require('../py/re.js');
const textio = require('../py/textio.js');
const { FileNotFoundError } = require('../py/errors.js');
const warnings = require('../py/warnings.js');

// Where CPython reports warnings raised while compiling the pattern.
const COMPILE_WARNING = {
    file: '/opt/csvkit-venv/lib/python3.11/site-packages/csvkit/utilities/csvgrep.py',
    line: 64,
    source: 'pattern = re.compile(self.args.regex)',
};

// argparse.FileType('r')
function fileType(value) {
    if (value === '-') return new textio.TextFile({ encoding: 'utf-8', isStdin: true });
    const file = new textio.TextFile({ path: value, encoding: 'utf-8' });
    try {
        file.text;
    } catch (err) {
        const error = new Error(err.pyMessage || err.message);
        error.argparseMessage = `can't open '${value}': ${err.pyMessage || err.message}`;
        throw error;
    }
    return file;
}
fileType.typeName = 'FileType';

class CSVGrep extends CSVKitUtility {
    addArguments() {
        this.argparser.addArgument(['-n', '--names'], {
            dest: 'names_only',
            action: 'store_true',
            help: 'Display column names and indices from the input CSV and exit.',
        });
        this.argparser.addArgument(['-c', '--columns'], {
            dest: 'columns',
            help: 'A comma-separated list of column indices, names or ranges to be searched, e.g. "1,id,3-5".',
        });
        this.argparser.addArgument(['-m', '--match'], {
            dest: 'pattern',
            action: 'store',
            help: 'A string to search for.',
        });
        this.argparser.addArgument(['-r', '--regex'], {
            dest: 'regex',
            action: 'store',
            help: 'A regular expression to match.',
        });
        this.argparser.addArgument(['-f', '--file'], {
            dest: 'matchfile',
            type: fileType,
            action: 'store',
            help:
                'A path to a file. For each row, if any line in the file (stripped of line separators) is an exact ' +
                'match of the cell value, the row matches.',
        });
        this.argparser.addArgument(['-i', '--invert-match'], {
            dest: 'inverse',
            action: 'store_true',
            help: 'Select non-matching rows, instead of matching rows.',
        });
        this.argparser.addArgument(['-a', '--any-match'], {
            dest: 'any_match',
            action: 'store_true',
            help: 'Select rows in which any column matches, instead of all columns.',
        });
    }

    main() {
        if (this.args.names_only) {
            this.printColumnNames();
            return;
        }

        if (this.additionalInputExpected()) {
            this.errorFile.write('No input file or piped data provided. Waiting for standard input:\n');
        }

        if (!this.args.columns) {
            this.argparser.error('You must specify at least one column to search using the -c option.');
        }

        if (this.args.regex === null && this.args.pattern === null && this.args.matchfile === null) {
            this.argparser.error('One of -r, -m or -f must be specified, unless using the -n option.');
        }

        const readerKwargs = this.readerKwargs;
        const writerKwargs = { ...this.writerKwargs };
        if (writerKwargs.lineNumbers) {
            delete writerKwargs.lineNumbers;
            readerKwargs.lineNumbers = true;
        }

        const [rows, columnNames, columnIds] = this.getRowsAndColumnNamesAndColumnIds(readerKwargs);

        let pattern;
        if (this.args.regex) {
            pattern = re.compile(this.args.regex, 0, (message, category) => {
                warnings.warn(message, category, COMPILE_WARNING);
            });
        } else if (this.args.matchfile) {
            const lines = new Set();
            for (const line of this.args.matchfile) {
                lines.add(line.replace(/[\s\u001c-\u001f\u0085]+$/, ''));
            }
            this.args.matchfile.close();
            pattern = (x) => lines.has(x);
        } else {
            pattern = this.args.pattern;
        }

        const patterns = new Map();
        for (const columnId of columnIds) patterns.set(columnId, pattern);

        const filterReader = new FilteringCSVReader(rows, {
            header: false,
            patterns,
            inverse: this.args.inverse,
            anyMatch: this.args.any_match,
        });

        const output = new agateCsv.Writer(this.outputFile, writerKwargs);
        output.writerow(columnNames);

        for (const row of filterReader) {
            output.writerow(row);
        }
    }
}

CSVGrep.description = 'Search CSV files. Like the Unix "grep" command, but for tabular data.';
CSVGrep.overrideFlags = ['L', 'I'];
CSVGrep.progName = 'csvgrep';

module.exports = { CSVGrep, launchNewInstance: () => launch(CSVGrep) };
