'use strict';

const path = require('node:path');

const { CSVKitUtility, launch, isatty, makeDefaultHeaders } = require('../cli.js');
const agateCsv = require('../agate/csv.js');

function skipLinesIn(f, args) {
    let skipLines = args.skip_lines;
    while (skipLines > 0) {
        f.readline();
        skipLines -= 1;
    }
    return skipLines;
}

class CSVStack extends CSVKitUtility {
    addArguments() {
        this.argparser.addArgument([], {
            metavar: 'FILE',
            nargs: '*',
            dest: 'input_paths',
            default: ['-'],
            help: 'The CSV file(s) to operate on. If omitted, will accept input as piped data via STDIN.',
        });
        this.argparser.addArgument(['-g', '--groups'], {
            dest: 'groups',
            help:
                'A comma-separated list of values to add as "grouping factors", one per CSV being stacked. These are ' +
                'added to the output as a new column. You may specify a name for the new column using the -n flag.',
        });
        this.argparser.addArgument(['-n', '--group-name'], {
            dest: 'group_name',
            help: 'A name for the grouping column, e.g. "year". Only used when also specifying -g.',
        });
        this.argparser.addArgument(['--filenames'], {
            dest: 'group_by_filenames',
            action: 'store_true',
            help: 'Use the filename of each input file as its grouping value. When specified, -g will be ignored.',
        });
    }

    main() {
        if (isatty(0) && this.args.input_paths.length === 1 && this.args.input_paths[0] === '-') {
            this.errorFile.write('No input file or piped data provided. Waiting for standard input:\n');
        }

        const hasGroups = this.args.groups !== null || this.args.group_by_filenames;

        let groups = null;
        if (this.args.groups !== null && !this.args.group_by_filenames) {
            groups = this.args.groups.split(',');

            if (groups.length !== this.args.input_paths.length) {
                this.argparser.error(
                    'The number of grouping values must be equal to the number of CSV files being stacked.'
                );
            }
        }

        const groupName = this.args.group_name ? this.args.group_name : 'group';
        const useFieldnames = !this.args.no_header_row;

        let headers = [];
        let stdinFieldnames = [];
        let stdinFirstRow = [];

        for (const inputPath of this.args.input_paths) {
            const f = this._openInputFile(inputPath);
            const fileIsStdin = inputPath === '-';

            skipLinesIn(f, this.args);

            if (useFieldnames) {
                const rows = new agateCsv.DictReader(f, this.readerKwargs);
                const fieldnames = rows.fieldnames;
                if (fieldnames) {
                    for (const field of fieldnames) {
                        if (!headers.includes(field)) headers.push(field);
                    }
                }

                if (fileIsStdin) stdinFieldnames = fieldnames;
                else f.close();
            } else {
                const rows = new agateCsv.Reader(f, this.readerKwargs);
                const row = rows.nextRow() || [];
                headers = makeDefaultHeaders(row.length);

                if (fileIsStdin) stdinFirstRow = row;
                else f.close();

                break;
            }
        }

        if (hasGroups) headers.unshift(groupName);

        let output;
        if (useFieldnames) {
            output = new agateCsv.DictWriter(this.outputFile, headers, this.writerKwargs);
            output.writeheader();
        } else {
            output = new agateCsv.Writer(this.outputFile, this.writerKwargs);
            output.writerow(headers);
        }

        this.args.input_paths.forEach((inputPath, i) => {
            const f = this._openInputFile(inputPath, true);
            const fileIsStdin = inputPath === '-';

            let group = null;
            if (hasGroups) {
                if (groups) group = groups[i];
                else group = path.basename(f.name);
            }

            if (!fileIsStdin) skipLinesIn(f, this.args);

            const kwargs = { ...this.readerKwargs };
            if (fileIsStdin && useFieldnames) kwargs.fieldnames = stdinFieldnames;

            const rows = useFieldnames ? new agateCsv.DictReader(f, kwargs) : new agateCsv.Reader(f, kwargs);

            if (fileIsStdin && stdinFirstRow.length) {
                output.writerow(stdinFirstRow);
            }

            let row;
            while ((row = rows.nextRow()) !== null) {
                if (hasGroups) {
                    if (useFieldnames) row.set(groupName, group);
                    else row.unshift(group);
                }
                output.writerow(row);
            }

            f.close();
        });
    }
}

CSVStack.description = 'Stack up the rows from multiple CSV files, optionally adding a grouping value.';
CSVStack.overrideFlags = ['f', 'L', 'I'];
CSVStack.progName = 'csvstack';

module.exports = { CSVStack, launchNewInstance: () => launch(CSVStack) };
