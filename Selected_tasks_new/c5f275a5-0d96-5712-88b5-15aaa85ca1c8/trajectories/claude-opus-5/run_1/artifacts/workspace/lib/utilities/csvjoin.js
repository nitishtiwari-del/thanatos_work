'use strict';

const { CSVKitUtility, launch, isatty, matchColumnIdentifier } = require('../cli.js');
const { Table } = require('../agate/table.js');
const argparse = require('../py/argparse.js');

class CSVJoin extends CSVKitUtility {
    addArguments() {
        this.argparser.addArgument([], {
            metavar: 'FILE',
            nargs: '*',
            dest: 'input_paths',
            default: ['-'],
            help: 'The CSV files to operate on. If only one is specified, it will be copied to STDOUT.',
        });
        this.argparser.addArgument(['-c', '--columns'], {
            dest: 'columns',
            help:
                'The column name(s) on which to join. Should be either one name (or index) or a comma-separated list ' +
                'with one name (or index) per file, in the same order in which the files were specified. If not ' +
                'specified, the two files will be joined sequentially without matching.',
        });
        this.argparser.addArgument(['--outer'], {
            dest: 'outer_join',
            action: 'store_true',
            help: 'Perform a full outer join, rather than the default inner join.',
        });
        this.argparser.addArgument(['--left'], {
            dest: 'left_join',
            action: 'store_true',
            help:
                'Perform a left outer join, rather than the default inner join. If more than two files are provided ' +
                'this will be executed as a sequence of left outer joins, starting at the left.',
        });
        this.argparser.addArgument(['--right'], {
            dest: 'right_join',
            action: 'store_true',
            help:
                'Perform a right outer join, rather than the default inner join. If more than two files are provided ' +
                'this will be executed as a sequence of right outer joins, starting at the right.',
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
        if (isatty(0) && this.args.input_paths.length === 1 && this.args.input_paths[0] === '-') {
            this.argparser.error('You must provide an input file or piped data.');
        }

        this.inputFiles = [];

        for (const inputPath of this.args.input_paths) {
            this.inputFiles.push(this._openInputFile(inputPath));
        }

        let joinColumnNames = null;
        if (this.args.columns) {
            joinColumnNames = this._parseJoinColumnNames(this.args.columns);

            if (joinColumnNames.length === 1) {
                joinColumnNames = new Array(this.inputFiles.length).fill(joinColumnNames[0]);
            }

            if (joinColumnNames.length !== this.inputFiles.length) {
                this.argparser.error(
                    'The number of join column names must match the number of files, or be a single ' +
                        'column name that exists in all files.'
                );
            }
        }

        if ((this.args.left_join || this.args.right_join || this.args.outer_join) && !this.args.columns) {
            this.argparser.error('You must provide join column names when performing an outer join.');
        }

        if (this.args.left_join && this.args.right_join) {
            this.argparser.error('It is not valid to specify both a left and a right join.');
        }

        const tables = [];
        const sniffLimit = this.args.sniff_limit === -1 ? null : this.args.sniff_limit;
        const columnTypes = this.getColumnTypes();

        for (const f of this.inputFiles) {
            tables.push(
                Table.fromCSV(f, {
                    skipLines: this.args.skip_lines,
                    sniffLimit,
                    columnTypes,
                    ...this.readerKwargs,
                })
            );
            f.close();
        }

        const joinColumnIds = [];

        if (this.args.columns) {
            tables.forEach((table, i) => {
                joinColumnIds.push(matchColumnIdentifier(table.columnNames, joinColumnNames[i]));
            });
        }

        let jointab = tables[0];

        if (this.args.left_join) {
            tables.slice(1).forEach((table, i) => {
                jointab = Table.join(jointab, table, joinColumnIds[0], joinColumnIds[i + 1]);
            });
        } else if (this.args.right_join) {
            jointab = tables[tables.length - 1];
            const remaining = tables.slice(0, -1).reverse();
            remaining.forEach((table, i) => {
                jointab = Table.join(
                    jointab,
                    table,
                    joinColumnIds[joinColumnIds.length - 1],
                    joinColumnIds[joinColumnIds.length - (i + 2)]
                );
            });
        } else if (this.args.outer_join) {
            tables.slice(1).forEach((table, i) => {
                jointab = Table.join(jointab, table, joinColumnIds[0], joinColumnIds[i + 1], { fullOuter: true });
            });
        } else if (this.args.columns) {
            tables.slice(1).forEach((table, i) => {
                jointab = Table.join(jointab, table, joinColumnIds[0], joinColumnIds[i + 1], { inner: true });
            });
        } else {
            for (const table of tables.slice(1)) {
                jointab = Table.join(jointab, table, null, null, { fullOuter: true });
            }
        }

        jointab.toCSV(this.outputFile, this.writerKwargs);
    }

    _parseJoinColumnNames(joinString) {
        return joinString.split(',').map((s) => s.trim());
    }
}

CSVJoin.description = 'Execute a SQL-like join to merge CSV files on a specified column or columns.';
CSVJoin.epilog =
    "Note that the join operation requires reading all files into memory. Don't try this on very large files.";
CSVJoin.overrideFlags = ['f'];
CSVJoin.progName = 'csvjoin';

module.exports = { CSVJoin, launchNewInstance: () => launch(CSVJoin) };
