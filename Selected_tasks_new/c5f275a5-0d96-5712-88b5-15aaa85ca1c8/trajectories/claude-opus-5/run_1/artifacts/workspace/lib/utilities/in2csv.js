'use strict';

const fs = require('node:fs');
const path = require('node:path');

const { CSVKitUtility, launch } = require('../cli.js');
const { Table } = require('../agate/table.js');
const agateCsv = require('../agate/csv.js');
const argparse = require('../py/argparse.js');
const textio = require('../py/textio.js');
const { fixed2csv } = require('../convert/fixed.js');
const { geojson2csv } = require('../convert/geojs.js');
const { ValueError, PyError } = require('../py/errors.js');

const SUPPORTED_FORMATS = ['csv', 'dbf', 'fixed', 'geojson', 'json', 'ndjson', 'xls', 'xlsx'];

// csvkit.convert.guess_format()
function guessFormat(filename) {
    const lastPeriod = filename.lastIndexOf('.');

    if (lastPeriod === -1) return 'fixed';

    const extension = filename.slice(lastPeriod + 1).toLowerCase();

    if (['csv', 'dbf', 'fixed', 'xls', 'xlsx'].includes(extension)) return extension;
    if (['json', 'js'].includes(extension)) return 'json';

    return null;
}

class In2CSV extends CSVKitUtility {
    addArguments() {
        this.argparser.addArgument([], {
            metavar: 'FILE',
            nargs: '?',
            dest: 'input_path',
            help: 'The CSV file to operate on. If omitted, will accept input as piped data via STDIN.',
        });
        this.argparser.addArgument(['-f', '--format'], {
            dest: 'filetype',
            choices: SUPPORTED_FORMATS,
            help: 'The format of the input file. If not specified will be inferred from the file type.',
        });
        this.argparser.addArgument(['-s', '--schema'], {
            dest: 'schema',
            help: 'Specify a CSV-formatted schema file for converting fixed-width files. See web documentation.',
        });
        this.argparser.addArgument(['-k', '--key'], {
            dest: 'key',
            help: 'Specify a top-level key to look within for a list of objects to be converted when processing JSON.',
        });
        this.argparser.addArgument(['-n', '--names'], {
            dest: 'names_only',
            action: 'store_true',
            help: 'Display sheet names from the input Excel file.',
        });
        this.argparser.addArgument(['--sheet'], {
            dest: 'sheet',
            help: 'The name of the Excel sheet to operate on.',
        });
        this.argparser.addArgument(['--write-sheets'], {
            dest: 'write_sheets',
            help: 'The names of the Excel sheets to write to files, or "-" to write all sheets.',
        });
        this.argparser.addArgument(['--use-sheet-names'], {
            dest: 'use_sheet_names',
            action: 'store_true',
            help: 'Use the sheet names as file names when --write-sheets is set.',
        });
        this.argparser.addArgument(['--reset-dimensions'], {
            dest: 'reset_dimensions',
            action: 'store_true',
            default: null,
            help: 'Ignore the sheet dimensions provided by the XLSX file.',
        });
        this.argparser.addArgument(['--encoding-xls'], {
            dest: 'encoding_xls',
            help: 'Specify the encoding of the input XLS file.',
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
                'when parsing CSV input.',
        });
    }

    stdinBytes() {
        if (this._stdinBytes === undefined) this._stdinBytes = textio.readStdinBytes();
        return this._stdinBytes;
    }

    openExcelInputFile(inputPath) {
        if (!inputPath || inputPath === '-') {
            return { bytes: this.stdinBytes(), name: null, close() {} };
        }
        return { bytes: textio.readFileBytes(inputPath), name: inputPath, close() {} };
    }

    sheetNames(inputPath, filetype) {
        const inputFile = this.openExcelInputFile(inputPath);
        let names;
        if (filetype === 'xls') {
            names = require('../excel/xls.js').sheetNames(inputFile.bytes);
        } else {
            names = require('../excel/xlsx.js').sheetNames(inputFile.bytes);
        }
        inputFile.close();
        return names;
    }

    main() {
        const inputPath = this.args.input_path;

        let filetype;
        if (this.args.filetype) {
            filetype = this.args.filetype;
        } else if (this.args.schema) {
            filetype = 'fixed';
        } else if (this.args.key) {
            filetype = 'json';
        } else {
            if (!inputPath || inputPath === '-') {
                this.argparser.error('You must specify a format when providing input as piped data via STDIN.');
            }
            filetype = guessFormat(inputPath);
            if (!filetype) {
                this.argparser.error(
                    'Unable to automatically determine the format of the input file. Try specifying a format with ' +
                        '--format.'
                );
            }
        }

        if (this.args.names_only) {
            if (filetype === 'xls' || filetype === 'xlsx') {
                for (const sheet of this.sheetNames(inputPath, filetype)) {
                    this.outputFile.write(`${sheet}\n`);
                }
            } else {
                this.argparser.error('You cannot use the -n or --names options with non-Excel files.');
            }
            return;
        }

        let excelInput = null;
        if (filetype === 'xls' || filetype === 'xlsx') {
            excelInput = this.openExcelInputFile(inputPath);
            this.inputFile = excelInput;
        } else {
            this.inputFile = this._openInputFile(inputPath);
        }

        const kwargs = {};
        const sniffLimit = this.args.sniff_limit === -1 ? null : this.args.sniff_limit;

        let schema = null;
        if (this.args.schema) {
            schema = this._openInputFile(this.args.schema);
        } else if (filetype === 'fixed') {
            throw new ValueError('schema must not be null when format is "fixed"');
        }

        if (filetype === 'csv') {
            Object.assign(kwargs, this.readerKwargs);
            kwargs.sniffLimit = sniffLimit;
        }

        if (filetype === 'xls' || filetype === 'xlsx') {
            kwargs.header = !this.args.no_header_row;
        }

        if (!['dbf', 'geojson', 'json', 'ndjson'].includes(filetype)) {
            kwargs.skipLines = this.args.skip_lines;
        }

        if (filetype !== 'dbf') {
            kwargs.columnTypes = this.getColumnTypes();
        }

        if (
            filetype === 'csv' &&
            this.args.no_inference &&
            !this.args.no_header_row &&
            !this.args.skip_lines &&
            sniffLimit === 0
        ) {
            const reader = new agateCsv.Reader(this.inputFile, this.readerKwargs);
            const writer = new agateCsv.Writer(this.outputFile, this.writerKwargs);
            let row;
            while ((row = reader.nextRow()) !== null) writer.writerow(row);
        } else if (filetype === 'fixed') {
            this.outputFile.write(
                fixed2csv(this.inputFile, schema, { output: this.outputFile, skipLines: kwargs.skipLines })
            );
        } else if (filetype === 'geojson') {
            this.outputFile.write(geojson2csv(this.inputFile));
        } else {
            let table;
            if (filetype === 'csv') {
                table = Table.fromCSV(this.inputFile, kwargs);
            } else if (filetype === 'json') {
                table = Table.fromJSON(this.inputFile, { key: this.args.key, ...kwargs });
            } else if (filetype === 'ndjson') {
                table = Table.fromJSON(this.inputFile, { key: this.args.key, newline: true, ...kwargs });
            } else if (filetype === 'xls') {
                table = require('../excel/xls.js').fromXLS(this.inputFile.bytes, {
                    sheet: this.args.sheet,
                    encodingOverride: this.args.encoding_xls,
                    ...kwargs,
                });
            } else if (filetype === 'xlsx') {
                table = require('../excel/xlsx.js').fromXLSX(this.inputFile.bytes, {
                    sheet: this.args.sheet,
                    resetDimensions: this.args.reset_dimensions,
                    ...kwargs,
                });
            } else if (filetype === 'dbf') {
                if (!this.inputFile.name) {
                    throw new ValueError('DBF files can not be converted from stdin. You must pass a filename.');
                }
                table = require('../convert/dbf.js').fromDBF(this.inputFile.name);
            }
            table.toCSV(this.outputFile, this.writerKwargs);
        }

        if (this.args.write_sheets) {
            this.inputFile.close();
            excelInput = this.openExcelInputFile(inputPath);
            this.inputFile = excelInput;

            let sheets;
            if (this.args.write_sheets === '-') {
                sheets = this.sheetNames(inputPath, filetype);
            } else {
                sheets = this.args.write_sheets.split(',').map((sheet) => (/^\d+$/.test(sheet) ? parseInt(sheet, 10) : sheet));
            }

            let tables;
            if (filetype === 'xls') {
                tables = require('../excel/xls.js').fromXLS(this.inputFile.bytes, {
                    sheet: sheets,
                    encodingOverride: this.args.encoding_xls,
                    ...kwargs,
                });
            } else if (filetype === 'xlsx') {
                tables = require('../excel/xlsx.js').fromXLSX(this.inputFile.bytes, {
                    sheet: sheets,
                    resetDimensions: this.args.reset_dimensions,
                    ...kwargs,
                });
            }

            let base;
            if (!inputPath || inputPath === '-') base = 'stdin';
            else base = inputPath.replace(/\.[^./]*$/, '');

            let i = 0;
            for (const [sheetName, table] of tables) {
                const filename = this.args.use_sheet_names ? `${base}_${sheetName}.csv` : `${base}_${i}.csv`;
                const chunks = [];
                table.toCSV({ write: (text) => chunks.push(text) }, this.writerKwargs);
                fs.writeFileSync(filename, chunks.join(''), 'utf8');
                i += 1;
            }
        }

        this.inputFile.close();

        if (schema) schema.close();
    }
}

In2CSV.description = 'Convert common, but less awesome, tabular data formats to CSV.';
In2CSV.epilog = 'Some command-line flags only pertain to specific input formats.';
In2CSV.overrideFlags = ['f'];
In2CSV.progName = 'in2csv';

module.exports = { In2CSV, guessFormat, launchNewInstance: () => launch(In2CSV) };
