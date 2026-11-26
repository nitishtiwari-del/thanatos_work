'use strict';

const path = require('node:path');
const fs = require('node:fs');

const { CSVKitUtility, launch, isatty } = require('../cli.js');
const { Table } = require('../agate/table.js');
const agateCsv = require('../agate/csv.js');
const argparse = require('../py/argparse.js');
const { makeCreateStatement, formatIdentifier, DIALECTS } = require('../sql/ddl.js');
const { PyError } = require('../py/errors.js');

class CSVSQL extends CSVKitUtility {
    addArguments() {
        this.argparser.addArgument([], {
            metavar: 'FILE',
            nargs: '*',
            dest: 'input_paths',
            default: ['-'],
            help: 'The CSV file(s) to operate on. If omitted, will accept input as piped data via STDIN.',
        });
        this.argparser.addArgument(['-i', '--dialect'], {
            dest: 'dialect',
            choices: DIALECTS,
            help: 'Dialect of SQL to generate. Cannot be used with --db.',
        });
        this.argparser.addArgument(['--db'], {
            dest: 'connection_string',
            help: 'If present, a SQLAlchemy connection string to use to directly execute generated SQL on a database.',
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
        this.argparser.addArgument(['--query'], {
            dest: 'queries',
            action: 'append',
            help:
                'Execute one or more SQL queries delimited by --sql-delimiter, and output the result of the last ' +
                'query as CSV. QUERY may be a filename. --query may be specified multiple times.',
        });
        this.argparser.addArgument(['--insert'], {
            dest: 'insert',
            action: 'store_true',
            help: 'Insert the data into the table. Requires --db.',
        });
        this.argparser.addArgument(['--prefix'], {
            action: 'append',
            default: [],
            help: 'Add an expression following the INSERT keyword, like OR IGNORE or OR REPLACE.',
        });
        this.argparser.addArgument(['--before-insert'], {
            dest: 'before_insert',
            help:
                'Before the INSERT command, execute one or more SQL queries delimited by --sql-delimiter. ' +
                'Requires --insert.',
        });
        this.argparser.addArgument(['--after-insert'], {
            dest: 'after_insert',
            help:
                'After the INSERT command, execute one or more SQL queries delimited by --sql-delimiter. ' +
                'Requires --insert.',
        });
        this.argparser.addArgument(['--sql-delimiter'], {
            dest: 'sql_delimiter',
            default: ';',
            help: 'Delimiter separating SQL queries in --query, --before-insert, and --after-insert.',
        });
        this.argparser.addArgument(['--tables'], {
            dest: 'table_names',
            help:
                'A comma-separated list of names of tables to be created. By default, the tables will be named after ' +
                'the filenames without extensions or "stdin".',
        });
        this.argparser.addArgument(['--no-constraints'], {
            dest: 'no_constraints',
            action: 'store_true',
            help: 'Generate a schema without length limits or null checks. Useful when sampling big tables.',
        });
        this.argparser.addArgument(['--unique-constraint'], {
            dest: 'unique_constraint',
            help: 'A column-separated list of names of columns to include in a UNIQUE constraint.',
        });
        this.argparser.addArgument(['--no-create'], {
            dest: 'no_create',
            action: 'store_true',
            help: 'Skip creating the table. Requires --insert.',
        });
        this.argparser.addArgument(['--create-if-not-exists'], {
            dest: 'create_if_not_exists',
            action: 'store_true',
            help: 'Create the table if it does not exist, otherwise keep going. Requires --insert.',
        });
        this.argparser.addArgument(['--overwrite'], {
            dest: 'overwrite',
            action: 'store_true',
            help: 'Drop the table if it already exists. Requires --insert. Cannot be used with --no-create.',
        });
        this.argparser.addArgument(['--db-schema'], {
            dest: 'db_schema',
            help: 'Optional name of database schema to create table(s) in.',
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
        this.argparser.addArgument(['--chunk-size'], {
            dest: 'chunk_size',
            type: argparse.pyInt,
            help: 'Chunk size for batch insert into the table. Requires --insert.',
        });
        this.argparser.addArgument(['--min-col-len'], {
            dest: 'min_col_len',
            type: argparse.pyInt,
            default: 1,
            help: 'The minimum length of text columns.',
        });
        this.argparser.addArgument(['--col-len-multiplier'], {
            dest: 'col_len_multiplier',
            type: argparse.pyInt,
            default: 1,
            help: 'Multiply the maximum column length by this multiplier to accomodate larger values in later runs.',
        });
    }

    main() {
        if (isatty(0) && this.args.input_paths.length === 1 && this.args.input_paths[0] === '-') {
            this.argparser.error('You must provide an input file or piped data.');
        }

        this.inputFiles = [];
        this.connection = null;
        this.tableNames = [];
        this.uniqueConstraint = [];

        if (this.args.table_names) this.tableNames = this.args.table_names.split(',');
        if (this.args.unique_constraint) this.uniqueConstraint = this.args.unique_constraint.split(',');

        if (this.args.queries && !this.args.connection_string) {
            this.args.connection_string = 'sqlite:///:memory:';
            this.args.insert = true;
        }

        if (this.args.dialect && this.args.connection_string) {
            this.argparser.error('The --dialect option is only valid when neither --db nor --query are specified.');
        }
        if (this.args.insert && !this.args.connection_string) {
            this.argparser.error('The --insert option is only valid when either --db or --query is specified.');
        }

        if (this.args.no_create && !this.args.insert) {
            this.argparser.error('The --no-create option is only valid if --insert is also specified.');
        }
        if (this.args.create_if_not_exists && !this.args.insert) {
            this.argparser.error('The --create-if-not-exists option is only valid if --insert is also specified.');
        }
        if (this.args.overwrite && !this.args.insert) {
            this.argparser.error('The --overwrite option is only valid if --insert is also specified.');
        }
        if (this.args.overwrite && this.args.no_create) {
            this.argparser.error('The --overwrite option is only valid if --no-create is not specified.');
        }
        if (this.args.before_insert && !this.args.insert) {
            this.argparser.error('The --before-insert option is only valid if --insert is also specified.');
        }
        if (this.args.after_insert && !this.args.insert) {
            this.argparser.error('The --after-insert option is only valid if --insert is also specified.');
        }
        if (this.args.chunk_size && !this.args.insert) {
            this.argparser.error('The --chunk-size option is only valid if --insert is also specified.');
        }

        if (this.args.no_create && this.args.create_if_not_exists) {
            this.argparser.error('The --no-create and --create-if-not-exists options are mutually exclusive.');
        }

        for (const inputPath of this.args.input_paths) {
            this.inputFiles.push(this._openInputFile(inputPath));
        }

        if (this.args.connection_string) {
            const { Connection } = require('../sql/sqlite.js');
            this.connection = new Connection(this.args.connection_string);
        }

        try {
            this._failsafeMain();
        } finally {
            for (const f of this.inputFiles) f.close();
            if (this.connection) this.connection.close();
        }
    }

    _failsafeMain() {
        for (const f of this.inputFiles) {
            let tableName;
            if (this.tableNames.length) {
                tableName = this.tableNames.shift();
            } else if (f.isStdin) {
                tableName = 'stdin';
            } else {
                tableName = path.basename(f.name).replace(/\.[^.]*$/, '');
            }

            const sniffLimit = this.args.sniff_limit === -1 ? null : this.args.sniff_limit;

            const table = Table.fromCSV(f, {
                skipLines: this.args.skip_lines,
                sniffLimit,
                columnTypes: this.getColumnTypes(),
                ...this.readerKwargs,
            });

            // agate tables with no rows are falsy, and csvkit skips them.
            if (table.rows.length === 0) continue;

            if (this.connection) {
                if (this.args.before_insert) {
                    for (const query of this.args.before_insert.split(this.args.sql_delimiter)) {
                        this.connection.exec(query);
                    }
                }

                this._toSql(table, tableName);

                if (this.args.after_insert) {
                    for (const query of this.args.after_insert.split(this.args.sql_delimiter)) {
                        this.connection.exec(query);
                    }
                }
            } else {
                const statement = makeCreateStatement(table, tableName, {
                    dialect: this.args.dialect,
                    dbSchema: this.args.db_schema,
                    constraints: !this.args.no_constraints,
                    uniqueConstraint: this.uniqueConstraint,
                    minColLen: this.args.min_col_len,
                    colLenMultiplier: this.args.col_len_multiplier,
                });

                this.outputFile.write(`${statement};\n`);
            }
        }

        if (this.connection) {
            if (this.args.queries) {
                const queries = [];
                for (let query of this.args.queries) {
                    if (fs.existsSync(query)) query = fs.readFileSync(query, 'utf8');
                    queries.push(...query.split(this.args.sql_delimiter));
                }

                let rows = null;
                for (const query of queries) {
                    if (query.trim()) rows = this.connection.execute(query);
                }

                if (rows && rows.returnsRows) {
                    const output = new agateCsv.Writer(this.outputFile, this.writerKwargs);
                    output.writerow(rows.columns);
                    for (const row of rows.rows) output.writerow(row);
                }
            }
        }
    }

    _toSql(table, tableName) {
        const quote = (name) => formatIdentifier(name, 'sqlite');
        const qualified = this.args.db_schema ? `${quote(this.args.db_schema)}.${quote(tableName)}` : quote(tableName);

        if (!this.args.no_create) {
            if (this.args.overwrite) {
                this.connection.exec(`DROP TABLE IF EXISTS ${qualified}`);
            }

            if (!this.args.create_if_not_exists || !this._tableExists(tableName)) {
                const statement = makeCreateStatement(table, tableName, {
                    dialect: 'sqlite',
                    dbSchema: this.args.db_schema,
                    constraints: !this.args.no_constraints,
                    uniqueConstraint: this.uniqueConstraint,
                    minColLen: this.args.min_col_len,
                    colLenMultiplier: this.args.col_len_multiplier,
                });
                this.connection.exec(statement);
            }
        }

        if (this.args.insert && table.rows.length > 0) {
            const chunkSize = this.args.chunk_size;
            const rows = table.rows;
            if (chunkSize === null || chunkSize === undefined) {
                this.connection.insertRows(tableName, table.columnNames, table.columnTypes, rows, this.args.prefix, quote);
            } else {
                for (let index = 0; index * chunkSize < rows.length; index++) {
                    const end = Math.min((index + 1) * chunkSize, rows.length);
                    this.connection.insertRows(
                        tableName,
                        table.columnNames,
                        table.columnTypes,
                        rows.slice(index * chunkSize, end),
                        this.args.prefix,
                        quote
                    );
                }
            }
        }
    }

    _tableExists(tableName) {
        const result = this.connection.execute(
            `SELECT name FROM sqlite_master WHERE type='table' AND name='${tableName.replace(/'/g, "''")}'`
        );
        return result.rows.length > 0;
    }
}

CSVSQL.description =
    'Generate SQL statements for one or more CSV files, or execute those statements directly on a database, and ' +
    'execute one or more SQL queries.';
CSVSQL.overrideFlags = ['f'];
CSVSQL.progName = 'csvsql';

module.exports = { CSVSQL, launchNewInstance: () => launch(CSVSQL) };
