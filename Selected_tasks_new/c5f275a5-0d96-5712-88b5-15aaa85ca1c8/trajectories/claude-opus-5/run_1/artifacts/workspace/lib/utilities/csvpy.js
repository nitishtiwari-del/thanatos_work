'use strict';

const { CSVKitUtility, launch } = require('../cli.js');
const { Table } = require('../agate/table.js');
const agateCsv = require('../agate/csv.js');
const config = require('../agate/config.js');
const argparse = require('../py/argparse.js');

class CSVPy extends CSVKitUtility {
    addArguments() {
        this.argparser.addArgument(['--dict'], {
            dest: 'as_dict',
            action: 'store_true',
            help: 'Load the CSV file into a DictReader.',
        });
        this.argparser.addArgument(['--agate'], {
            dest: 'as_agate',
            action: 'store_true',
            help: 'Load the CSV file into an agate table.',
        });
        this.argparser.addArgument(['--no-number-ellipsis'], {
            dest: 'no_number_ellipsis',
            action: 'store_true',
            help: 'Disable the ellipsis if the max precision is exceeded.',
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
        if (this.inputFile.isStdin) {
            this.argparser.error('csvpy cannot accept input as piped data via STDIN.');
        }

        if (this.args.no_number_ellipsis) config.setOption('number_truncation_chars', '');

        // Accessing the name opens the file, raising if it does not exist.
        const filename = this.inputFile.name;

        let className;
        let variableName;

        if (this.args.as_dict) {
            className = 'agate.csv.DictReader';
            variableName = 'reader';
            new agateCsv.DictReader(this.skipLines(), this.readerKwargs);
        } else if (this.args.as_agate) {
            className = 'agate.Table';
            variableName = 'table';

            const sniffLimit = this.args.sniff_limit === -1 ? null : this.args.sniff_limit;
            Table.fromCSV(this.inputFile, {
                skipLines: this.args.skip_lines,
                sniffLimit,
                columnTypes: this.getColumnTypes(),
                ...this.readerKwargs,
            });
        } else {
            className = 'agate.csv.reader';
            variableName = 'reader';
            new agateCsv.Reader(this.skipLines(), this.readerKwargs);
        }

        const welcomeMessage =
            `Welcome! "${filename}" has been loaded in an ${className} object named "${variableName}".`;

        // The interactive console: the banner and prompt are written even when
        // standard input is empty.
        this.errorFile.write(`${welcomeMessage}\n`);
        this.outputFile.write('>>> ');
        this.outputFile.flush();
        this.errorFile.write('\n');
        this.errorFile.write('now exiting InteractiveConsole...\n');
    }
}

CSVPy.description = 'Load a CSV file into a CSV reader and then drop into a Python shell.';
CSVPy.overrideFlags = ['l', 'zero', 'add-bom'];
CSVPy.progName = 'csvpy';

module.exports = { CSVPy, launchNewInstance: () => launch(CSVPy) };
