'use strict';

const { CSVKitUtility, launch } = require('../cli.js');
const agateCsv = require('../agate/csv.js');

class CSVCut extends CSVKitUtility {
    addArguments() {
        this.argparser.addArgument(['-n', '--names'], {
            dest: 'names_only',
            action: 'store_true',
            help: 'Display column names and indices from the input CSV and exit.',
        });
        this.argparser.addArgument(['-c', '--columns'], {
            dest: 'columns',
            help:
                'A comma-separated list of column indices, names or ranges to be extracted, e.g. "1,id,3-5". ' +
                'Defaults to all columns.',
        });
        this.argparser.addArgument(['-C', '--not-columns'], {
            dest: 'not_columns',
            help:
                'A comma-separated list of column indices, names or ranges to be excluded, e.g. "1,id,3-5". ' +
                'Defaults to no columns.',
        });
        this.argparser.addArgument(['-x', '--delete-empty-rows'], {
            dest: 'delete_empty',
            action: 'store_true',
            help: 'After cutting, delete rows which are completely empty.',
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

        const [rows, columnNames, columnIds] = this.getRowsAndColumnNamesAndColumnIds(this.readerKwargs);

        const output = new agateCsv.Writer(this.outputFile, this.writerKwargs);
        output.writerow(columnIds.map((columnId) => columnNames[columnId]));

        for (const row of rows) {
            const outRow = columnIds.map((columnId) => (columnId < row.length ? row[columnId] : null));

            if (!this.args.delete_empty || outRow.some((v) => v)) {
                output.writerow(outRow);
            }
        }
    }
}

CSVCut.description = 'Filter and truncate CSV files. Like the Unix "cut" command, but for tabular data.';
CSVCut.overrideFlags = ['L', 'I'];
CSVCut.progName = 'csvcut';

module.exports = { CSVCut, launchNewInstance: () => launch(CSVCut) };
