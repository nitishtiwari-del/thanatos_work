'use strict';

const { CSVKitUtility, launch } = require('../cli.js');
const { Table } = require('../agate/table.js');
const config = require('../agate/config.js');
const argparse = require('../py/argparse.js');

class CSVLook extends CSVKitUtility {
    addArguments() {
        this.argparser.addArgument(['--max-rows'], {
            dest: 'max_rows',
            type: argparse.pyInt,
            help: 'The maximum number of rows to display before truncating the data.',
        });
        this.argparser.addArgument(['--max-columns'], {
            dest: 'max_columns',
            type: argparse.pyInt,
            help: 'The maximum number of columns to display before truncating the data.',
        });
        this.argparser.addArgument(['--max-column-width'], {
            dest: 'max_column_width',
            type: argparse.pyInt,
            help: 'Truncate all columns to at most this width. The remainder will be replaced with ellipsis.',
        });
        this.argparser.addArgument(['--max-precision'], {
            dest: 'max_precision',
            type: argparse.pyInt,
            help: 'The maximum number of decimal places to display. The remainder will be replaced with ellipsis.',
        });
        this.argparser.addArgument(['--no-number-ellipsis'], {
            dest: 'no_number_ellipsis',
            action: 'store_true',
            help: 'Disable the ellipsis if --max-precision is exceeded.',
        });
        this.argparser.addArgument(['-y', '--snifflimit'], {
            dest: 'sniff_limit',
            type: argparse.pyInt,
            default: 1024,
            help:
                'Limit CSV dialect sniffing to the specified number of bytes. ' +
                'Specify "0" to disable sniffing entirely, or "-1" to sniff the entire file.',
        });
        this.argparser.addArgument(['-I', '--no-inference'], {
            dest: 'no_inference',
            action: 'store_true',
            help:
                'Disable type inference (and --locale, --date-format, --datetime-format, --no-leading-zeroes) ' +
                'when parsing the input.',
        });
    }

    main() {
        if (this.additionalInputExpected()) {
            this.argparser.error('You must provide an input file or piped data.');
        }

        const kwargs = {};
        if (this.args.max_precision !== null && this.args.max_precision !== undefined) {
            kwargs.maxPrecision = this.args.max_precision;
        }

        if (this.args.no_number_ellipsis) config.setOption('number_truncation_chars', '');

        const sniffLimit = this.args.sniff_limit === -1 ? null : this.args.sniff_limit;
        const table = Table.fromCSV(this.inputFile, {
            skipLines: this.args.skip_lines,
            sniffLimit,
            rowLimit: this.args.max_rows,
            columnTypes: this.getColumnTypes(),
            lineNumbers: this.args.line_numbers,
            ...this.readerKwargs,
        });

        table.printTable({
            output: this.outputFile,
            maxRows: this.args.max_rows,
            maxColumns: this.args.max_columns,
            maxColumnWidth: this.args.max_column_width,
            ...kwargs,
        });
    }
}

CSVLook.description = 'Render a CSV file in the console as a Markdown-compatible, fixed-width table.';
CSVLook.progName = 'csvlook';

module.exports = { CSVLook, launchNewInstance: () => launch(CSVLook) };
