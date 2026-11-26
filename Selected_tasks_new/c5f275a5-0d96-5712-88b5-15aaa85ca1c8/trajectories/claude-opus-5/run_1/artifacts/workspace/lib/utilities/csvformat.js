'use strict';

const { CSVKitUtility, launch, QUOTING_CHOICES, makeDefaultHeaders } = require('../cli.js');
const agateCsv = require('../agate/csv.js');
const { Table } = require('../agate/table.js');
const argparse = require('../py/argparse.js');
const { StopIteration_ } = require('../py/errors.js');

class CSVFormat extends CSVKitUtility {
    addArguments() {
        this.argparser.addArgument(['-E', '--skip-header'], {
            dest: 'skip_header',
            action: 'store_true',
            help: 'Do not output a header row.',
        });
        this.argparser.addArgument(['-D', '--out-delimiter'], {
            dest: 'out_delimiter',
            help: 'Delimiting character of the output file.',
        });
        this.argparser.addArgument(['-T', '--out-tabs'], {
            dest: 'out_tabs',
            action: 'store_true',
            help: 'Specify that the output file is delimited with tabs. Overrides "-D".',
        });
        this.argparser.addArgument(['-A', '--out-asv'], {
            dest: 'out_asv',
            action: 'store_true',
            help:
                'Specify that the output file is delimited with the ASCII unit separator and record separator. ' +
                'Overrides "-T", "-D" and "-M".',
        });
        this.argparser.addArgument(['-Q', '--out-quotechar'], {
            dest: 'out_quotechar',
            help: 'Character used to quote strings in the output file.',
        });
        this.argparser.addArgument(['-U', '--out-quoting'], {
            dest: 'out_quoting',
            type: argparse.pyInt,
            choices: QUOTING_CHOICES,
            help:
                'Quoting style used in the output file: 0 quote minimal, 1 quote all, ' +
                '2 quote non-numeric, 3 quote none.',
        });
        this.argparser.addArgument(['-B', '--out-no-doublequote'], {
            dest: 'out_doublequote',
            action: 'store_false',
            help: 'Whether or not double quotes are doubled in the output file.',
        });
        this.argparser.addArgument(['-P', '--out-escapechar'], {
            dest: 'out_escapechar',
            help:
                'Character used to escape the delimiter in the output file if --quoting 3 ("Quote None") is ' +
                'specified and to escape the QUOTECHAR if --out-no-doublequote is specified.',
        });
        this.argparser.addArgument(['-M', '--out-lineterminator'], {
            dest: 'out_lineterminator',
            help: 'Character used to terminate lines in the output file.',
        });
    }

    _extractCSVWriterKwargs() {
        const kwargs = {};

        if (this.args.line_numbers) kwargs.lineNumbers = true;

        if (this.args.out_asv) kwargs.delimiter = '\x1f';
        else if (this.args.out_tabs) kwargs.delimiter = '\t';
        else if (this.args.out_delimiter) kwargs.delimiter = this.args.out_delimiter;

        if (this.args.out_asv) kwargs.lineterminator = '\x1e';
        else if (this.args.out_lineterminator) kwargs.lineterminator = this.args.out_lineterminator;

        for (const arg of ['quotechar', 'quoting', 'doublequote', 'escapechar']) {
            const value = this.args[`out_${arg}`];
            if (value !== null && value !== undefined) kwargs[arg] = value;
        }

        return kwargs;
    }

    main() {
        if (this.additionalInputExpected()) {
            this.errorFile.write('No input file or piped data provided. Waiting for standard input:\n');
        }

        const writer = new agateCsv.Writer(this.outputFile, this.writerKwargs);

        if (this.args.out_quoting === 2) {
            const table = Table.fromCSV(this.inputFile, {
                skipLines: this.args.skip_lines,
                columnTypes: this.getColumnTypes(),
                ...this.readerKwargs,
            });

            if (!this.args.skip_header) writer.writerow(table.columnNames);

            writer.writerows(table.rows);
        } else {
            const reader = new agateCsv.Reader(this.skipLines(), this.readerKwargs);
            const buffered = [];
            if (this.args.no_header_row) {
                const row = reader.nextRow();
                if (row === null) throw new StopIteration_('');
                buffered.push(makeDefaultHeaders(row.length), row);
            }

            let rows = [];
            for (const row of buffered) rows.push(row);

            let skipped = !this.args.skip_header;
            const writeRow = (row) => {
                if (!skipped) {
                    skipped = true;
                    return;
                }
                writer.writerow(row);
            };

            for (const row of rows) writeRow(row);
            let row;
            while ((row = reader.nextRow()) !== null) writeRow(row);
        }
    }
}

CSVFormat.description = 'Convert a CSV file to a custom output format.';
CSVFormat.overrideFlags = ['I'];
CSVFormat.progName = 'csvformat';

module.exports = { CSVFormat, launchNewInstance: () => launch(CSVFormat) };
