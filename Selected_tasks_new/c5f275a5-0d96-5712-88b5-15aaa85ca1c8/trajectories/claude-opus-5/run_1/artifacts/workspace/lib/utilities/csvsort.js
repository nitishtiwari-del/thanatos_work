'use strict';

const { CSVKitUtility, launch, parseColumnIdentifiers } = require('../cli.js');
const { Table } = require('../agate/table.js');
const { NULL_ORDER } = require('../agate/utils.js');
const argparse = require('../py/argparse.js');

function ignoreCaseSort(key) {
    return (row) =>
        key.map((n) => {
            const value = row[n];
            if (value === null || value === undefined) return NULL_ORDER;
            return typeof value === 'string' ? value.toUpperCase() : value;
        });
}

class CSVSort extends CSVKitUtility {
    addArguments() {
        this.argparser.addArgument(['-n', '--names'], {
            dest: 'names_only',
            action: 'store_true',
            help: 'Display column names and indices from the input CSV and exit.',
        });
        this.argparser.addArgument(['-c', '--columns'], {
            dest: 'columns',
            help:
                'A comma-separated list of column indices, names or ranges to sort by, e.g. "1,id,3-5". ' +
                'Defaults to all columns.',
        });
        this.argparser.addArgument(['-r', '--reverse'], {
            dest: 'reverse',
            action: 'store_true',
            help: 'Sort in descending order.',
        });
        this.argparser.addArgument(['-i', '--ignore-case'], {
            dest: 'ignore_case',
            action: 'store_true',
            help: 'Perform case-independent sorting.',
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
        if (this.args.names_only) {
            this.printColumnNames();
            return;
        }

        if (this.additionalInputExpected()) {
            this.argparser.error('You must provide an input file or piped data.');
        }

        const sniffLimit = this.args.sniff_limit === -1 ? null : this.args.sniff_limit;
        let table = Table.fromCSV(this.inputFile, {
            skipLines: this.args.skip_lines,
            sniffLimit,
            columnTypes: this.getColumnTypes(),
            ...this.readerKwargs,
        });

        let key = parseColumnIdentifiers(this.args.columns, table.columnNames, this.getColumnOffset());

        if (this.args.ignore_case) key = ignoreCaseSort(key);

        table = table.orderBy(key, this.args.reverse);
        table.toCSV(this.outputFile, this.writerKwargs);
    }
}

CSVSort.description = 'Sort CSV files. Like the Unix "sort" command, but for tabular data.';
CSVSort.progName = 'csvsort';

module.exports = { CSVSort, launchNewInstance: () => launch(CSVSort) };
