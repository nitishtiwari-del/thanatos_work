'use strict';

const { CSVKitUtility, launch, parseColumnIdentifiers, defaultFloatDecimal } = require('../cli.js');
const { Table, pyStrValue } = require('../agate/table.js');
const agateCsv = require('../agate/csv.js');
const aggregations = require('../agate/aggregations.js');
const types = require('../agate/types.js');
const argparse = require('../py/argparse.js');
const json = require('../py/json.js');
const { Decimal, dec } = require('../py/decimal.js');
const { localeFormatString } = require('../py/format.js');
const { compareValues } = require('../agate/utils.js');

const OPERATIONS = [
    ['type', 'Type of data: '],
    ['nulls', 'Contains null values: '],
    ['nonnulls', 'Non-null values: '],
    ['unique', 'Unique values: '],
    ['min', 'Smallest value: '],
    ['max', 'Largest value: '],
    ['sum', 'Sum: '],
    ['mean', 'Mean: '],
    ['median', 'Median: '],
    ['stdev', 'StDev: '],
    ['len', 'Longest value: '],
    ['maxprecision', 'Most decimal places: '],
    ['freq', 'Most common values: '],
];

const OPERATION_NAMES = OPERATIONS.map(([name]) => name);

class CSVStat extends CSVKitUtility {
    addArguments() {
        this.argparser.addArgument(['--csv'], {
            dest: 'csv_output',
            action: 'store_true',
            help: 'Output results as a CSV table, rather than plain text.',
        });
        this.argparser.addArgument(['--json'], {
            dest: 'json_output',
            action: 'store_true',
            help: 'Output results as JSON text, rather than plain text.',
        });
        this.argparser.addArgument(['-i', '--indent'], {
            dest: 'indent',
            type: argparse.pyInt,
            help: 'Indent the output JSON this many spaces. Disabled by default.',
        });
        this.argparser.addArgument(['-n', '--names'], {
            dest: 'names_only',
            action: 'store_true',
            help: 'Display column names and indices from the input CSV and exit.',
        });
        this.argparser.addArgument(['-c', '--columns'], {
            dest: 'columns',
            help:
                'A comma-separated list of column indices, names or ranges to be examined, e.g. "1,id,3-5". ' +
                'Defaults to all columns.',
        });
        this.argparser.addArgument(['--type'], {
            dest: 'type_only',
            action: 'store_true',
            help: 'Only output data type.',
        });
        this.argparser.addArgument(['--nulls'], {
            dest: 'nulls_only',
            action: 'store_true',
            help: 'Only output whether columns contains nulls.',
        });
        this.argparser.addArgument(['--non-nulls'], {
            dest: 'nonnulls_only',
            action: 'store_true',
            help: 'Only output counts of non-null values.',
        });
        this.argparser.addArgument(['--unique'], {
            dest: 'unique_only',
            action: 'store_true',
            help: 'Only output counts of unique values.',
        });
        this.argparser.addArgument(['--min'], {
            dest: 'min_only',
            action: 'store_true',
            help: 'Only output smallest values.',
        });
        this.argparser.addArgument(['--max'], {
            dest: 'max_only',
            action: 'store_true',
            help: 'Only output largest values.',
        });
        this.argparser.addArgument(['--sum'], {
            dest: 'sum_only',
            action: 'store_true',
            help: 'Only output sums.',
        });
        this.argparser.addArgument(['--mean'], {
            dest: 'mean_only',
            action: 'store_true',
            help: 'Only output means.',
        });
        this.argparser.addArgument(['--median'], {
            dest: 'median_only',
            action: 'store_true',
            help: 'Only output medians.',
        });
        this.argparser.addArgument(['--stdev'], {
            dest: 'stdev_only',
            action: 'store_true',
            help: 'Only output standard deviations.',
        });
        this.argparser.addArgument(['--len'], {
            dest: 'len_only',
            action: 'store_true',
            help: 'Only output the length of the longest values.',
        });
        this.argparser.addArgument(['--max-precision'], {
            dest: 'maxprecision_only',
            action: 'store_true',
            help: 'Only output the most decimal places.',
        });
        this.argparser.addArgument(['--freq'], {
            dest: 'freq_only',
            action: 'store_true',
            help: 'Only output lists of frequent values.',
        });
        this.argparser.addArgument(['--freq-count'], {
            dest: 'freq_count',
            type: argparse.pyInt,
            help: 'The maximum number of frequent values to display.',
        });
        this.argparser.addArgument(['--count'], {
            dest: 'count_only',
            action: 'store_true',
            help: 'Only output total row count.',
        });
        this.argparser.addArgument(['--decimal-format'], {
            dest: 'decimal_format',
            type: (value) => value,
            default: '%.3f',
            help:
                '%%-format specification for printing decimal numbers. ' +
                'Defaults to locale-specific formatting with "%%.3f".',
        });
        this.argparser.addArgument(['-G', '--no-grouping-separator'], {
            dest: 'no_grouping_separator',
            action: 'store_true',
            help: 'Do not use grouping separators in decimal numbers.',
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

        const operations = OPERATION_NAMES.filter((op) => this.args[`${op}_only`]);

        if (operations.length > 1) {
            this.argparser.error('Only one operation argument may be specified (--mean, --median, etc).');
        }

        if (operations.length && this.args.csv_output) {
            this.argparser.error('You may not specify --csv and an operation (--mean, --median, etc) at the same time.');
        }
        if (operations.length && this.args.json_output) {
            this.argparser.error(
                'You may not specify --json and an operation (--mean, --median, etc) at the same time.'
            );
        }
        if (operations.length && this.args.count_only) {
            this.argparser.error(
                'You may not specify --count and an operation (--mean, --median, etc) at the same time.'
            );
        }

        if (this.args.count_only) {
            const reader = new agateCsv.Reader(this.skipLines(), this.readerKwargs);
            let count = 0;
            while (reader.nextRow() !== null) count += 1;

            if (!this.args.no_header_row) count -= 1;

            this.outputFile.write(`${count}\n`);
            return;
        }

        const sniffLimit = this.args.sniff_limit === -1 ? null : this.args.sniff_limit;
        const table = Table.fromCSV(this.inputFile, {
            skipLines: this.args.skip_lines,
            sniffLimit,
            columnTypes: this.getColumnTypes(),
            ...this.readerKwargs,
        });

        const columnIds = parseColumnIdentifiers(this.args.columns, table.columnNames, this.getColumnOffset());

        const kwargs = {};
        if (this.args.freq_count) kwargs.freqCount = this.args.freq_count;

        if (operations.length) {
            if (columnIds.length === 1) {
                this.printOne(table, columnIds[0], operations[0], false, kwargs);
            } else {
                for (const columnId of columnIds) {
                    this.printOne(table, columnId, operations[0], true, kwargs);
                }
            }
        } else {
            const stats = new Map();

            for (const columnId of columnIds) {
                stats.set(columnId, this.calculateStats(table, columnId, kwargs));
            }

            if (this.args.csv_output) this.printCsv(table, columnIds, stats);
            else if (this.args.json_output) this.printJson(table, columnIds, stats);
            else this.printStats(table, columnIds, stats);
        }
    }

    isFiniteDecimal(value) {
        return value instanceof Decimal && value.isFinite();
    }

    _calculateStat(table, columnId, opName, kwargs) {
        try {
            if (opName === 'type') return table.columnTypes[columnId].constructor.typeName;
            if (opName === 'unique') return getUnique(table, columnId);
            if (opName === 'freq') return getFreq(table, columnId, kwargs.freqCount === undefined ? 5 : kwargs.freqCount);

            let value;
            switch (opName) {
                case 'nulls': value = aggregations.hasNulls(table, columnId); break;
                case 'nonnulls': value = aggregations.count(table, columnId); break;
                case 'min': value = aggregations.min(table, columnId); break;
                case 'max': value = aggregations.max(table, columnId); break;
                case 'sum': value = aggregations.sum(table, columnId); break;
                case 'mean': value = aggregations.mean(table, columnId); break;
                case 'median': value = aggregations.median(table, columnId); break;
                case 'stdev': value = aggregations.stdev(table, columnId); break;
                case 'len': value = aggregations.maxLength(table, columnId); break;
                case 'maxprecision': value = aggregations.maxPrecision(table, columnId); break;
                default: value = null; break;
            }

            if (this.isFiniteDecimal(value) && !this.args.json_output) {
                return formatDecimal(value, this.args.decimal_format, this.args.no_grouping_separator);
            }

            return value;
        } catch (err) {
            if (err && err.argparseMessage) throw err;
            return undefined;
        }
    }

    printOne(table, columnId, opName, label = true, kwargs = {}) {
        const columnName = table.columnNames[columnId];

        let stat = this._calculateStat(table, columnId, opName, kwargs);

        if (opName === 'freq') {
            const parts = stat.map((row) => `"${pyStrValue(row.get('value'))}": ${row.get('count')}`);
            stat = `{ ${parts.join(', ')} }`;
        }

        if (label) {
            this.outputFile.write(`${String(columnId + 1).padStart(3)}. ${columnName}: ${statToString(stat)}\n`);
        } else {
            this.outputFile.write(`${statToString(stat)}\n`);
        }
    }

    calculateStats(table, columnId, kwargs) {
        const stats = new Map();
        for (const [opName] of OPERATIONS) {
            stats.set(opName, this._calculateStat(table, columnId, opName, kwargs));
        }
        return stats;
    }

    printStats(table, columnIds, stats) {
        const labelColumnWidth = Math.max(...OPERATIONS.map(([, label]) => label.length));

        for (const columnId of columnIds) {
            const columnName = table.columnNames[columnId];
            const columnType = table.columnTypes[columnId];
            const columnStats = stats.get(columnId);

            this.outputFile.write(`${String(columnId + 1).padStart(3)}. "${columnName}"\n\n`);

            for (const [opName, opLabel] of OPERATIONS) {
                const value = columnStats.get(opName);
                if (value === null || value === undefined) continue;

                const label = opLabel.padEnd(labelColumnWidth);

                if (opName === 'freq') {
                    value.forEach((row, i) => {
                        if (i === 0) this.outputFile.write(`\t${label} `);
                        else this.outputFile.write(`\t${''.padEnd(labelColumnWidth)} `);

                        let v;
                        if (columnType instanceof types.Number) {
                            v = row.get('value');
                            if (this.isFiniteDecimal(v)) {
                                v = formatDecimal(v, this.args.decimal_format, this.args.no_grouping_separator);
                            } else {
                                v = pyStrValue(v);
                            }
                        } else {
                            v = pyStrValue(row.get('value'));
                        }

                        this.outputFile.write(`${v} (${row.get('count')}x)\n`);
                    });
                    continue;
                }

                let v = value;

                if (opName === 'nulls' && v) v = `${pyStrValue(v)} (excluded from calculations)`;
                else if (opName === 'len') v = `${statToString(v)} characters`;

                this.outputFile.write(`\t${label} ${statToString(v)}\n`);
            }

            this.outputFile.write('\n');
        }

        this.outputFile.write(`Row count: ${table.rows.length}\n`);
    }

    printCsv(table, columnIds, stats) {
        const header = ['column_id', 'column_name'].concat(OPERATION_NAMES);

        const writer = new agateCsv.DictWriter(this.outputFile, header, {});
        writer.writeheader();

        for (const row of this._rows(table, columnIds, stats)) {
            if (row.has('freq')) {
                row.set('freq', row.get('freq').map((r) => pyStrValue(r.get('value'))).join(', '));
            }
            writer.writerow(row);
        }
    }

    printJson(table, columnIds, stats) {
        const data = [...this._rows(table, columnIds, stats)];

        this.outputFile.write(
            json.dumps(data, { ensureAscii: false, defaultFn: defaultFloatDecimal, indent: this.args.indent })
        );
    }

    *_rows(table, columnIds, stats) {
        for (const columnId of columnIds) {
            const columnName = table.columnNames[columnId];
            const columnStats = stats.get(columnId);

            const outputRow = new Map();
            outputRow.set('column_id', columnId + 1);
            outputRow.set('column_name', columnName);

            for (const [opName] of OPERATIONS) {
                const value = columnStats.get(opName);
                if (value !== null && value !== undefined) outputRow.set(opName, value);
            }

            yield outputRow;
        }
    }
}

function statToString(value) {
    if (value === null || value === undefined) return 'None';
    if (typeof value === 'boolean') return value ? 'True' : 'False';
    return String(value);
}

function getUnique(table, columnId) {
    const seen = new Set();
    for (const value of table.columnValues(columnId)) {
        seen.add(valueKey(value));
    }
    return seen.size;
}

function valueKey(value) {
    if (value === null || value === undefined) return 'None';
    if (value instanceof Decimal) return 'n:' + value.normalize().toString();
    if (typeof value === 'boolean') return 'b:' + String(value);
    if (typeof value === 'string') return 's:' + value;
    return 'o:' + String(value);
}

// collections.Counter(values).most_common(n)
function getFreq(table, columnId, freqCount = 5) {
    const counts = new Map();
    const values = new Map();
    for (const value of table.columnValues(columnId)) {
        const key = valueKey(value);
        if (!counts.has(key)) {
            counts.set(key, 0);
            values.set(key, value);
        }
        counts.set(key, counts.get(key) + 1);
    }

    const entries = [...counts.entries()].map(([key, count], index) => ({ key, count, index }));
    // Counter.most_common uses a stable sort by count, descending.
    entries.sort((a, b) => (b.count - a.count) || (a.index - b.index));

    return entries.slice(0, freqCount).map((entry) => {
        const row = new Map();
        row.set('value', values.get(entry.key));
        row.set('count', entry.count);
        return row;
    });
}

function formatDecimal(d, format = '%.3f', noGroupingSeparator = false) {
    const formatted = localeFormatString(format, d);
    return formatted.replace(/0+$/, '').replace(/\.$/, '');
}

CSVStat.description = 'Print descriptive statistics for each column in a CSV file.';
CSVStat.progName = 'csvstat';

module.exports = { CSVStat, launchNewInstance: () => launch(CSVStat) };
