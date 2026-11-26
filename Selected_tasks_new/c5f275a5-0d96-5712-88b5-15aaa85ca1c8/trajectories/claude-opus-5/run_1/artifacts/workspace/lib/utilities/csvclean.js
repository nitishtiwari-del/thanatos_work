'use strict';

const { CSVKitUtility, launch, SystemExitError } = require('../cli.js');
const agateCsv = require('../agate/csv.js');
const { RowChecker } = require('../cleanup.js');

class CSVClean extends CSVKitUtility {
    addArguments() {
        this.argparser.addArgument(['--length-mismatch'], {
            dest: 'length_mismatch',
            action: 'store_true',
            help: 'Report data rows that are shorter or longer than the header row.',
        });
        this.argparser.addArgument(['--empty-columns'], {
            dest: 'empty_columns',
            action: 'store_true',
            help: 'Report empty columns as errors.',
        });
        this.argparser.addArgument(['-a', '--enable-all-checks'], {
            dest: 'enable_all_checks',
            action: 'store_true',
            help: 'Enable all error reporting.',
        });
        this.argparser.addArgument(['--omit-error-rows'], {
            dest: 'omit_error_rows',
            action: 'store_true',
            help: 'Omit data rows that contain errors, from standard output.',
        });
        this.argparser.addArgument(['--label'], {
            dest: 'label',
            help:
                'Add a "label" column to standard error. Useful in automated workflows. ' +
                'Use "-" to default to the input filename.',
        });
        this.argparser.addArgument(['--header-normalize-space'], {
            dest: 'header_normalize_space',
            action: 'store_true',
            help:
                'Strip leading and trailing whitespace and replace sequences of whitespace characters by a single ' +
                'space in the header.',
        });
        this.argparser.addArgument(['--join-short-rows'], {
            dest: 'join_short_rows',
            action: 'store_true',
            help: 'Merges short rows into a single row.',
        });
        this.argparser.addArgument(['--separator'], {
            dest: 'separator',
            default: '\n',
            help: 'The string with which to join short rows. Defaults to a newline.',
        });
        this.argparser.addArgument(['--fill-short-rows'], {
            dest: 'fill_short_rows',
            action: 'store_true',
            help: 'Fill short rows with the missing cells.',
        });
        this.argparser.addArgument(['--fillvalue'], {
            dest: 'fillvalue',
            help: 'The value with which to fill short rows. Defaults to none.',
        });
    }

    main() {
        if (this.additionalInputExpected()) {
            this.errorFile.write('No input file or piped data provided. Waiting for standard input:\n');
        }

        if (
            !this.args.length_mismatch &&
            !this.args.empty_columns &&
            !this.args.enable_all_checks &&
            !this.args.header_normalize_space &&
            !this.args.join_short_rows &&
            !this.args.fill_short_rows
        ) {
            this.argparser.error('No checks or fixes were enabled. See available options with: csvclean --help');
        }

        if (this.args.join_short_rows && this.args.fill_short_rows) {
            this.argparser.error('The --join-short-rows and --fill-short-rows options are mutually exclusive.');
        }

        const def = this.args.enable_all_checks;

        const reader = new agateCsv.Reader(this.skipLines(), this.readerKwargs);

        const checker = new RowChecker(reader, {
            lengthMismatch: def || this.args.length_mismatch,
            emptyColumns: def || this.args.empty_columns,
            headerNormalizeSpace: this.args.header_normalize_space,
            joinShortRows: this.args.join_short_rows,
            separator: this.args.separator,
            fillShortRows: this.args.fill_short_rows,
            fillvalue: this.args.fillvalue,
            zeroBased: this.args.zero_based,
            omitErrorRows: this.args.omit_error_rows,
        });

        let label = this.args.label;
        if (label === '-') {
            label = this.inputFile.isStdin ? 'stdin' : this.inputFile.name;
        }

        const outputWriter = new agateCsv.Writer(this.outputFile, this.writerKwargs);
        outputWriter.writerow(checker.columnNames);
        for (const row of checker.checkedRows()) {
            outputWriter.writerow(row);
        }

        if (checker.errors.length) {
            const errorWriter = new agateCsv.Writer(this.errorFile, this.writerKwargs);

            const fieldnames = ['line_number', 'msg'].concat(checker.columnNames);
            if (this.args.label) fieldnames.unshift('label');
            errorWriter.writerow(fieldnames);

            for (const error of checker.errors) {
                const row = [error.lineNumber, error.msg].concat(error.row);
                if (this.args.label) row.unshift(label);
                errorWriter.writerow(row);
            }

            throw new SystemExitError(1);
        }
    }
}

CSVClean.description = 'Report and fix common errors in a CSV file.';
CSVClean.overrideFlags = ['L', 'I'];
CSVClean.progName = 'csvclean';

module.exports = { CSVClean, launchNewInstance: () => launch(CSVClean) };
