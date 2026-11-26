'use strict';

const { CSVKitUtility, launch } = require('../cli.js');
const agateCsv = require('../agate/csv.js');

class SQL2CSV extends CSVKitUtility {
    addArguments() {
        this.argparser.addArgument(['--db'], {
            dest: 'connection_string',
            default: 'sqlite://',
            help: 'A SQLAlchemy connection string to connect to a database.',
        });
        this.argparser.addArgument(['--engine-option'], {
            dest: 'engine_option',
            nargs: 2,
            action: 'append',
            default: [],
            help:
                "A keyword argument to SQLAlchemy's create_engine(), as a space-separated pair. " +
                'This option can be specified multiple times. For example: thick_mode True',
        });
        this.argparser.addArgument(['--execution-option'], {
            dest: 'execution_option',
            nargs: 2,
            action: 'append',
            default: [['no_parameters', true], ['stream_results', true]],
            help:
                "A keyword argument to SQLAlchemy's execution_options(), as a space-separated pair. " +
                'This option can be specified multiple times. For example: stream_results True',
        });
        this.argparser.addArgument([], {
            metavar: 'FILE',
            nargs: '?',
            dest: 'input_path',
            help: 'The file to use as SQL query. If FILE and --query are omitted, the query is piped data via STDIN.',
        });
        this.argparser.addArgument(['--query'], {
            dest: 'query',
            help: 'The SQL query to execute. Overrides FILE and STDIN.',
        });
        this.argparser.addArgument(['-e', '--encoding'], {
            dest: 'encoding',
            default: 'utf-8',
            help: 'Specify the encoding of the input query file.',
        });
        this.argparser.addArgument(['-H', '--no-header-row'], {
            dest: 'no_header_row',
            action: 'store_true',
            help: 'Do not output column names.',
        });

        this.argparser.setDefaults({
            delimiter: null,
            doublequote: null,
            escapechar: null,
            encoding: 'utf-8',
            field_size_limit: null,
            quotechar: null,
            quoting: null,
            skipinitialspace: null,
            tabs: null,
        });
    }

    main() {
        if (this.additionalInputExpected() && !this.args.query) {
            this.argparser.error('You must provide an input file or piped data.');
        }

        const { Connection } = require('../sql/sqlite.js');
        const connection = new Connection(this.args.connection_string);

        let query;
        if (this.args.query) {
            query = this.args.query.trim();
        } else {
            query = '';
            this.inputFile = this._openInputFile(this.args.input_path);
            for (const line of this.inputFile) query += line;
            this.inputFile.close();
        }

        const rows = connection.execute(query);
        const output = new agateCsv.Writer(this.outputFile, this.writerKwargs);

        if (rows.returnsRows) {
            if (!this.args.no_header_row) output.writerow(rows.columns);
            for (const row of rows.rows) output.writerow(row);
        }

        connection.close();
    }
}

SQL2CSV.description = 'Execute a SQL query on a database and output the result to a CSV file.';
SQL2CSV.overrideFlags = ['f', 'b', 'd', 'e', 'H', 'I', 'K', 'L', 'p', 'q', 'S', 't', 'u', 'z', 'zero', 'add-bom'];
SQL2CSV.progName = 'sql2csv';

module.exports = { SQL2CSV, launchNewInstance: () => launch(SQL2CSV) };
