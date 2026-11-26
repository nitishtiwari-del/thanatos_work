//! Declarations of every command, its arguments and its options.
//!
//! The text, metavars, defaults and ordering here are what the help pages
//! are rendered from, so they mirror the original program's Click
//! declarations.

use crate::cli::spec::{Arg, Cmd, Opt, Ty};

/// `click.Path(file_okay=True, dir_okay=False, allow_dash=False)`
const FILE_PATH: Ty = Ty::Path {
    exists: false,
    file_okay: true,
    dir_okay: false,
    allow_dash: false,
};

/// The same with `exists=True`.
const EXISTING_FILE_PATH: Ty = Ty::Path {
    exists: true,
    file_okay: true,
    dir_okay: false,
    allow_dash: false,
};

/// The same with `allow_dash=True`, used by `memory`.
const FILE_PATH_OR_STDIN: Ty = Ty::Path {
    exists: false,
    file_okay: true,
    dir_okay: false,
    allow_dash: true,
};

/// `click.Path(file_okay=True, dir_okay=True, allow_dash=True)`
const FILE_OR_DIR_PATH: Ty = Ty::Path {
    exists: false,
    file_okay: true,
    dir_okay: true,
    allow_dash: true,
};

/// `type=(str, click.Path(...))`, used by `--attach`.
const ALIAS_AND_PATH: Ty = Ty::Tuple(&[Ty::Text, FILE_PATH]);

/// `type=(str, str)`
const TEXT_PAIR: Ty = Ty::Tuple(&[Ty::Text, Ty::Text]);

/// `type=(str, str, str)`
const TEXT_TRIPLE: Ty = Ty::Tuple(&[Ty::Text, Ty::Text, Ty::Text]);

/// The column types `add-column` accepts.
const COLUMN_TYPE_CHOICE: Ty = Ty::Choice {
    choices: &["integer", "int", "float", "text", "str", "blob", "bytes"],
    case_sensitive: false,
};

/// The column types `transform --type` accepts, paired with a column name.
const COLUMN_AND_TYPE: Ty = Ty::Tuple(&[
    Ty::Text,
    Ty::Choice {
        choices: &["INTEGER", "TEXT", "FLOAT", "BLOB"],
        case_sensitive: false,
    },
]);

/// The output column types `convert --output-type` accepts.
const OUTPUT_TYPE_CHOICE: Ty = Ty::Choice {
    choices: &["integer", "float", "blob", "text"],
    case_sensitive: true,
};

/// The geometry types `add-geometry-column` accepts.
const GEOMETRY_TYPE_CHOICE: Ty = Ty::Choice {
    choices: &[
        "POINT",
        "LINESTRING",
        "POLYGON",
        "MULTIPOINT",
        "MULTILINESTRING",
        "MULTIPOLYGON",
        "GEOMETRYCOLLECTION",
        "GEOMETRY",
    ],
    case_sensitive: false,
};

pub fn all_commands() -> Vec<Cmd> {
    vec![
        // add-column
        Cmd::new(
            "add-column",
            "Add a column to the specified table\n\nExample:\n\n\u{8}\n    sqlite-utils add-column chickens.db chickens weight float",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH))
        .arg(Arg::new("table"))
        .arg(Arg::new("col_name"))
        .arg(
            Arg::new("col_type")
                .ty(COLUMN_TYPE_CHOICE)
                .optional(),
        )
        .opt(Opt::new(&["--fk"], "fk", "Table to reference as a foreign key"))
        .opt(Opt::new(
            &["--fk-col"],
            "fk_col",
            "Referenced column on that foreign key table - if omitted will automatically use the primary key",
        ))
        .opt(Opt::new(
            &["--not-null-default"],
            "not_null_default",
            "Add NOT NULL DEFAULT 'TEXT' constraint",
        ))
        .opt(Opt::new(&["--ignore"], "ignore", "If column already exists, do nothing").flag())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // add-foreign-key
        Cmd::new(
            "add-foreign-key",
            "Add a new foreign key constraint to an existing table\n\nExample:\n\n    sqlite-utils add-foreign-key my.db books author_id authors id",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH))
        .arg(Arg::new("table"))
        .arg(Arg::new("column"))
        .arg(Arg::new("other_table").optional())
        .arg(Arg::new("other_column").optional())
        .opt(Opt::new(&["--ignore"], "ignore", "If foreign key already exists, do nothing").flag())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // add-foreign-keys
        Cmd::new(
            "add-foreign-keys",
            "Add multiple new foreign key constraints to a database\n\nExample:\n\n\u{8}\n    sqlite-utils add-foreign-keys my.db \\\n        books author_id authors id \\\n        authors country_id countries id",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH))
        .arg(Arg::new("foreign_key").variadic())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // add-geometry-column
        Cmd::new(
            "add-geometry-column",
            "Add a SpatiaLite geometry column to an existing table. Requires SpatiaLite extension.\n\n\n\nBy default, this command will try to load the SpatiaLite extension from usual paths.\nTo load it from a specific path, use --load-extension.",
        )
        .arg(Arg::new("db_path").ty(FILE_PATH))
        .arg(Arg::new("table"))
        .arg(Arg::new("column_name"))
        .opt(
            Opt::new(
                &["-t", "--type"],
                "geometry_type",
                "Specify a geometry type for this column.",
            )
            .ty(GEOMETRY_TYPE_CHOICE)
            .default("GEOMETRY")
            .show_default(),
        )
        .opt(
            Opt::new(
                &["--srid"],
                "srid",
                "Spatial Reference ID. See https://spatialreference.org for details on specific projections.",
            )
            .ty(Ty::Int).default("4326").show_default(),        )
        .opt(
            Opt::new(
                &["--dimensions"],
                "coord_dimension",
                "Coordinate dimensions. Use XYZ for three-dimensional geometries.",
            )
            .default("XY"),        )
        .opt(Opt::new(&["--not-null"], "not_null", "Add a NOT NULL constraint.").flag())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // analyze
        Cmd::new(
            "analyze",
            "Run ANALYZE against the whole database, or against specific named indexes and tables\n\nExample:\n\n\u{8}\n    sqlite-utils analyze chickens.db",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH))
        .arg(Arg::new("names").variadic()),
        // analyze-tables
        Cmd::new(
            "analyze-tables",
            "Analyze the columns in one or more tables\n\nExample:\n\n\u{8}\n    sqlite-utils analyze-tables data.db trees",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH))
        .arg(Arg::new("tables").variadic())
        .opt(Opt::new(&["-c", "--column"], "columns", "Specific columns to analyze"))
        .opt(Opt::new(&["--save"], "save", "Save results to _analyze_tables table").flag())
        .opt(
            Opt::new(
                &["--common-limit"],
                "common_limit",
                "How many common values",
            )
            .ty(Ty::Int).default("10"),        )
        .opt(Opt::new(&["--no-most"], "no_most", "Skip most common values").flag())
        .opt(Opt::new(&["--no-least"], "no_least", "Skip least common values").flag())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // bulk
        Cmd::new(
            "bulk",
            "Execute parameterized SQL against the provided list of documents.\n\nExample:\n\n\u{8}\n    echo '[\n        {\"id\": 1, \"name\": \"Lila2\"},\n        {\"id\": 2, \"name\": \"Suna2\"}\n    ]' | sqlite-utils bulk data.db '\n        update chickens set name = :name where id = :id\n    ' -",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("sql"))
        .arg(Arg::new("file").ty(Ty::File))
        .opt(
            Opt::new(
                &["--batch-size"],
                "batch_size",
                "Commit every X records",
            )
            .ty(Ty::Int).default("100"),        )
        .opt(
            Opt::new(
                &["--functions"],
                "functions",
                "Python code or file path defining custom SQL functions",
            ),
        )
        .opt(
            Opt::new(
                &["--flatten"],
                "flatten",
                "Flatten nested JSON objects, so {\"a\": {\"b\": 1}} becomes {\"a_b\": 1}",
            )
            .flag(),        )
        .opt(Opt::new(&["--nl"], "nl", "Expect newline-delimited JSON").flag())
        .opt(Opt::new(&["-c", "--csv"], "csv", "Expect CSV input").flag())
        .opt(Opt::new(&["--tsv"], "tsv", "Expect TSV input").flag())
        .opt(Opt::new(&["--empty-null"], "empty_null", "Treat empty strings as NULL").flag())
        .opt(
            Opt::new(
                &["--lines"],
                "lines",
                "Treat each line as a single value called 'line'",
            )
            .flag(),        )
        .opt(Opt::new(&["--text"], "text", "Treat input as a single value called 'text'").flag())
        .opt(Opt::new(&["--convert"], "convert", "Python code to convert each item"))
        .opt(Opt::new(&["--import"], "imports", "Python modules to import"))
        .opt(Opt::new(&["--delimiter"], "delimiter", "Delimiter to use for CSV files"))
        .opt(Opt::new(&["--quotechar"], "quotechar", "Quote character to use for CSV/TSV"))
        .opt(Opt::new(&["--sniff"], "sniff", "Detect delimiter and quote character").flag())
        .opt(Opt::new(&["--no-headers"], "no_headers", "CSV file has no header row").flag())
        .opt(Opt::new(
            &["--encoding"],
            "encoding",
            "Character encoding for input, defaults to utf-8",
        ))
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // convert
        Cmd::new(
            "convert",
            "Convert columns using Python code you supply. For example:\n\n\u{8}\nsqlite-utils convert my.db mytable mycolumn \\\n    '\"\\n\".join(textwrap.wrap(value, 10))' \\\n    --import=textwrap\n\n\"value\" is a variable with the column value to be converted.\n\nUse \"-\" for CODE to read Python code from standard input.\n\nThe following common operations are available as recipe functions:\n\nr.jsonsplit(value, delimiter=',', type=<class 'str'>)\n\n\u{8}\nConvert a string like a,b,c into a JSON array [\"a\", \"b\", \"c\"]\n\nr.parsedate(value, dayfirst=False, yearfirst=False, errors=None)\n\n\u{8}\nParse a date and convert it to ISO date format: yyyy-mm-dd\n\u{8}\n- dayfirst=True: treat xx as the day in xx/yy/zz\n- yearfirst=True: treat xx as the year in xx/yy/zz\n- errors=r.IGNORE to ignore values that cannot be parsed\n- errors=r.SET_NULL to set values that cannot be parsed to null\n\nr.parsedatetime(value, dayfirst=False, yearfirst=False, errors=None)\n\n\u{8}\nParse a datetime and convert it to ISO datetime format: yyyy-mm-ddTHH:MM:SS\n\u{8}\n- dayfirst=True: treat xx as the day in xx/yy/zz\n- yearfirst=True: treat xx as the year in xx/yy/zz\n- errors=r.IGNORE to ignore values that cannot be parsed\n- errors=r.SET_NULL to set values that cannot be parsed to null\n\nYou can use these recipes like so:\n\n\u{8}\nsqlite-utils convert my.db mytable mycolumn \\\n    'r.jsonsplit(value, delimiter=\":\")'",
        )
        .arg(Arg::new("db_path").ty(FILE_PATH))
        .arg(Arg::new("table"))
        .arg(Arg::new("columns").variadic_required())
        .arg(Arg::new("code"))
        .opt(Opt::new(&["--import"], "imports", "Python modules to import"))
        .opt(
            Opt::new(
                &["--dry-run"],
                "dry_run",
                "Show results of running this against first 10 rows",
            )
            .flag(),        )
        .opt(
            Opt::new(
                &["--multi"],
                "multi",
                "Populate columns for keys in returned dictionary",
            )
            .flag(),        )
        .opt(Opt::new(&["--where"], "where", "Optional where clause"))
        .opt(
            Opt::new(
                &["-p", "--param"],
                "param",
                "Named :parameters for where clause",
            )
            .ty(TEXT_PAIR),        )
        .opt(Opt::new(
            &["--output"],
            "output",
            "Optional separate column to populate with the output",
        ))
        .opt(
            Opt::new(
                &["--output-type"],
                "output_type",
                "Column type to use for the output column",
            )
            .ty(OUTPUT_TYPE_CHOICE)
            .default("text"),
        )
        .opt(Opt::new(&["--drop"], "drop", "Drop original column afterwards").flag())
        .opt(Opt::new(&["--no-skip-false"], "no_skip_false", "Don't skip falsey values").flag())
        .opt(Opt::new(&["-s", "--silent"], "silent", "Don't show a progress bar").flag())
        .opt(Opt::new(&["--pdb"], "pdb_", "Open pdb debugger on first error").flag()),
        // create-database
        Cmd::new(
            "create-database",
            "Create a new empty database file\n\nExample:\n\n\u{8}\n    sqlite-utils create-database trees.db",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .opt(
            Opt::new(
                &["--enable-wal"],
                "enable_wal",
                "Enable WAL mode on the created database",
            )
            .flag(),        )
        .opt(
            Opt::new(
                &["--init-spatialite"],
                "init_spatialite",
                "Enable SpatiaLite on the created database",
            )
            .flag(),        )
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // create-index
        Cmd::new(
            "create-index",
            "Add an index to the specified table for the specified columns\n\nExample:\n\n\u{8}\n    sqlite-utils create-index chickens.db chickens name\n\nTo create an index in descending order:\n\n\u{8}\n    sqlite-utils create-index chickens.db chickens -- -name",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH))
        .arg(Arg::new("table"))
        .arg(Arg::new("column").variadic_required())
        .opt(Opt::new(&["--name"], "name", "Explicit name for the new index"))
        .opt(Opt::new(&["--unique"], "unique", "Make this a unique index").flag())
        .opt(
            Opt::new(
                &["--if-not-exists", "--ignore"],
                "if_not_exists",
                "Ignore if index already exists",
            )
            .flag(),        )
        .opt(Opt::new(&["--analyze"], "analyze", "Run ANALYZE after creating the index").flag())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // create-spatial-index
        Cmd::new(
            "create-spatial-index",
            "Create a spatial index on a SpatiaLite geometry column.\nThe table and geometry column must already exist before trying to add a spatial index.\n\n\n\nBy default, this command will try to load the SpatiaLite extension from usual paths.\nTo load it from a specific path, use --load-extension.",
        )
        .arg(Arg::new("db_path").ty(FILE_PATH))
        .arg(Arg::new("table"))
        .arg(Arg::new("column_name"))
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // create-table
        Cmd::new(
            "create-table",
            "Add a table with the specified columns. Columns should be specified using\nname, type pairs, for example:\n\n\u{8}\n    sqlite-utils create-table my.db people \\\n        id integer \\\n        name text \\\n        height float \\\n        photo blob --pk id\n\nValid column types are text, integer, float and blob.",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("table"))
        .arg(Arg::new("columns").variadic_required())
        .opt(Opt::new(&["--pk"], "pks", "Column to use as primary key"))
        .opt(
            Opt::new(
                &["--not-null"],
                "not_null",
                "Columns that should be created as NOT NULL",
            ),
        )
        .opt(
            Opt::new(
                &["--default"],
                "default",
                "Default value that should be set for a column",
            )
            .ty(TEXT_PAIR),        )
        .opt(
            Opt::new(
                &["--fk"],
                "fk",
                "Column, other table, other column to set as a foreign key",
            )
            .ty(TEXT_TRIPLE),        )
        .opt(Opt::new(&["--ignore"], "ignore", "If table already exists, do nothing").flag())
        .opt(Opt::new(&["--replace"], "replace", "If table already exists, replace it").flag())
        .opt(
            Opt::new(
                &["--transform"],
                "transform",
                "If table already exists, try to transform the schema",
            )
            .flag(),        )
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        )
        .opt(Opt::new(&["--strict"], "strict", "Apply STRICT mode to created table").flag()),
        // create-view
        Cmd::new(
            "create-view",
            "Create a view for the provided SELECT query\n\nExample:\n\n\u{8}\n    sqlite-utils create-view chickens.db heavy_chickens \\\n      'select * from chickens where weight > 3'",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("view"))
        .arg(Arg::new("select"))
        .opt(Opt::new(&["--ignore"], "ignore", "If view already exists, do nothing").flag())
        .opt(Opt::new(&["--replace"], "replace", "If view already exists, replace it").flag())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // disable-fts
        Cmd::new(
            "disable-fts",
            "Disable full-text search for specific table\n\nExample:\n\n\u{8}\n    sqlite-utils disable-fts chickens.db chickens",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH))
        .arg(Arg::new("table"))
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // disable-wal
        Cmd::new(
            "disable-wal",
            "Disable WAL for database files\n\nExample:\n\n\u{8}\n    sqlite-utils disable-wal chickens.db",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH).variadic_required())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // drop-table
        Cmd::new(
            "drop-table",
            "Drop the specified table\n\nExample:\n\n\u{8}\n    sqlite-utils drop-table chickens.db chickens",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("table"))
        .opt(Opt::new(&["--ignore"], "ignore", "If table does not exist, do nothing").flag())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // drop-view
        Cmd::new(
            "drop-view",
            "Drop the specified view\n\nExample:\n\n\u{8}\n    sqlite-utils drop-view chickens.db heavy_chickens",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("view"))
        .opt(Opt::new(&["--ignore"], "ignore", "If view does not exist, do nothing").flag())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // dump
        Cmd::new(
            "dump",
            "Output a SQL dump of the schema and full contents of the database\n\nExample:\n\n\u{8}\n    sqlite-utils dump chickens.db",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH))
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // duplicate
        Cmd::new(
            "duplicate",
            "Create a duplicate of this table, copying across the schema and all row data.",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("table"))
        .arg(Arg::new("new_table"))
        .opt(Opt::new(&["--ignore"], "ignore", "If table does not exist, do nothing").flag())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // enable-counts
        Cmd::new(
            "enable-counts",
            "Configure triggers to update a _counts table with row counts\n\nExample:\n\n\u{8}\n    sqlite-utils enable-counts chickens.db",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH))
        .arg(Arg::new("tables").variadic())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // enable-fts
        Cmd::new(
            "enable-fts",
            "Enable full-text search for specific table and columns\"\n\nExample:\n\n\u{8}\n    sqlite-utils enable-fts chickens.db chickens name",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH))
        .arg(Arg::new("table"))
        .arg(Arg::new("column").variadic_required())
        .opt(Opt::new(&["--fts4"], "fts4", "Use FTS4").flag())
        .opt(Opt::new(&["--fts5"], "fts5", "Use FTS5").flag())
        .opt(Opt::new(&["--tokenize"], "tokenize", "Tokenizer to use, e.g. porter"))
        .opt(
            Opt::new(
                &["--create-triggers"],
                "create_triggers",
                "Create triggers to update the FTS tables when the parent table changes.",
            )
            .flag(),        )
        .opt(
            Opt::new(
                &["--replace"],
                "replace",
                "Replace existing FTS configuration if it exists",
            )
            .flag(),        )
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // enable-wal
        Cmd::new(
            "enable-wal",
            "Enable WAL for database files\n\nExample:\n\n\u{8}\n    sqlite-utils enable-wal chickens.db",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH).variadic_required())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // extract
        Cmd::new(
            "extract",
            "Extract one or more columns into a separate table\n\nExample:\n\n\u{8}\n    sqlite-utils extract trees.db Street_Trees species",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("table"))
        .arg(Arg::new("columns").variadic_required())
        .opt(Opt::new(&["--table"], "other_table", "Name of the other table to extract columns to"))
        .opt(Opt::new(
            &["--fk-column"],
            "fk_column",
            "Name of the foreign key column to add to the table",
        ))
        .opt(
            Opt::new(
                &["--rename"],
                "rename",
                "Rename this column in extracted table",
            )
            .ty(TEXT_PAIR),        )
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // index-foreign-keys
        Cmd::new(
            "index-foreign-keys",
            "Ensure every foreign key column has an index on it\n\nExample:\n\n\u{8}\n    sqlite-utils index-foreign-keys chickens.db",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH))
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // indexes
        Cmd::new(
            "indexes",
            "Show indexes for the whole database or specific tables\n\nExample:\n\n\u{8}\n    sqlite-utils indexes trees.db Trees",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("tables").variadic())
        .opt(Opt::new(&["--aux"], "aux", "Include auxiliary columns").flag())
        .opt(Opt::new(&["--nl"], "nl", "Output newline-delimited JSON").flag())
        .opt(Opt::new(&["--arrays"], "arrays", "Output rows as arrays instead of objects").flag())
        .opt(Opt::new(&["--csv"], "csv", "Output CSV").flag())
        .opt(Opt::new(&["--tsv"], "tsv", "Output TSV").flag())
        .opt(Opt::new(&["--no-headers"], "no_headers", "Omit CSV headers").flag())
        .opt(Opt::new(&["-t", "--table"], "table", "Output as a formatted table").flag())
        .opt(Opt::new(
            &["--fmt"],
            "fmt",
            "Table format - one of asciidoc, colon_grid, double_grid, double_outline, fancy_grid, fancy_outline, github, grid, heavy_grid, heavy_outline, html, jira, latex, latex_booktabs, latex_longtable, latex_raw, mediawiki, mixed_grid, mixed_outline, moinmoin, orgtbl, outline, pipe, plain, presto, pretty, psql, rounded_grid, rounded_outline, rst, simple, simple_grid, simple_outline, textile, tsv, unsafehtml, youtrack",
        ))
        .opt(
            Opt::new(
                &["--json-cols"],
                "json_cols",
                "Detect JSON cols and output them as JSON, not escaped strings",
            )
            .flag(),        )
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // insert
        Cmd::new(
            "insert",
            "Insert records from FILE into a table, creating the table if it\ndoes not already exist.\n\nExample:\n\n    echo '{\"name\": \"Lila\"}' | sqlite-utils insert data.db chickens -\n\nBy default the input is expected to be a JSON object or array of objects.\n\n\u{8}\n- Use --nl for newline-delimited JSON objects\n- Use --csv or --tsv for comma-separated or tab-separated input\n- Use --lines to write each incoming line to a column called \"line\"\n- Use --text to write the entire input to a column called \"text\"\n\nYou can also use --convert to pass a fragment of Python code that will\nbe used to convert each input.\n\nYour Python code will be passed a \"row\" variable representing the\nimported row, and can return a modified row.\n\nThis example uses just the name, latitude and longitude columns from\na CSV file, converting name to upper case and latitude and longitude\nto floating point numbers:\n\n\u{8}\n    sqlite-utils insert plants.db plants plants.csv --csv --convert '\n      return {\n        \"name\": row[\"name\"].upper(),\n        \"latitude\": float(row[\"latitude\"]),\n        \"longitude\": float(row[\"longitude\"]),\n      }'\n\nIf you are using --lines your code will be passed a \"line\" variable,\nand for --text a \"text\" variable.\n\nWhen using --text your function can return an iterator of rows to\ninsert. This example inserts one record per word in the input:\n\n\u{8}\n    echo 'A bunch of words' | sqlite-utils insert words.db words - \\\n      --text --convert '({\"word\": w} for w in text.split())'",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("table"))
        .arg(Arg::new("file").ty(Ty::File))
        .opt(Opt::new(&["--pk"], "pk", "Columns to use as the primary key, e.g. id"))
        .opt(
            Opt::new(
                &["--flatten"],
                "flatten",
                "Flatten nested JSON objects, so {\"a\": {\"b\": 1}} becomes {\"a_b\": 1}",
            )
            .flag(),        )
        .opt(Opt::new(&["--nl"], "nl", "Expect newline-delimited JSON").flag())
        .opt(Opt::new(&["-c", "--csv"], "csv", "Expect CSV input").flag())
        .opt(Opt::new(&["--tsv"], "tsv", "Expect TSV input").flag())
        .opt(Opt::new(&["--empty-null"], "empty_null", "Treat empty strings as NULL").flag())
        .opt(
            Opt::new(
                &["--lines"],
                "lines",
                "Treat each line as a single value called 'line'",
            )
            .flag(),        )
        .opt(Opt::new(&["--text"], "text", "Treat input as a single value called 'text'").flag())
        .opt(Opt::new(&["--convert"], "convert", "Python code to convert each item"))
        .opt(Opt::new(&["--import"], "imports", "Python modules to import"))
        .opt(Opt::new(&["--delimiter"], "delimiter", "Delimiter to use for CSV files"))
        .opt(Opt::new(&["--quotechar"], "quotechar", "Quote character to use for CSV/TSV"))
        .opt(Opt::new(&["--sniff"], "sniff", "Detect delimiter and quote character").flag())
        .opt(Opt::new(&["--no-headers"], "no_headers", "CSV file has no header row").flag())
        .opt(Opt::new(
            &["--encoding"],
            "encoding",
            "Character encoding for input, defaults to utf-8",
        ))
        .opt(
            Opt::new(
                &["--batch-size"],
                "batch_size",
                "Commit every X records",
            )
            .ty(Ty::Int).default("100"),        )
        .opt(Opt::new(&["--stop-after"], "stop_after", "Stop after X records").ty(Ty::Int))
        .opt(
            Opt::new(
                &["--alter"],
                "alter",
                "Alter existing table to add any missing columns",
            )
            .flag(),        )
        .opt(
            Opt::new(
                &["--not-null"],
                "not_null",
                "Columns that should be created as NOT NULL",
            ),
        )
        .opt(
            Opt::new(
                &["--default"],
                "default",
                "Default value that should be set for a column",
            )
            .ty(TEXT_PAIR),        )
        .opt(
            Opt::new(
                &["-d", "--detect-types"],
                "detect_types",
                "Detect types for columns in CSV/TSV data",
            )
            .flag().envvar("SQLITE_UTILS_DETECT_TYPES"),        )
        .opt(Opt::new(&["--analyze"], "analyze", "Run ANALYZE at the end of this operation").flag())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        )
        .opt(Opt::new(&["--silent"], "silent", "Do not show progress bar").flag())
        .opt(Opt::new(&["--strict"], "strict", "Apply STRICT mode to created table").flag())
        .opt(Opt::new(&["--ignore"], "ignore", "Ignore records if pk already exists").flag())
        .opt(Opt::new(&["--replace"], "replace", "Replace records if pk already exists").flag())
        .opt(
            Opt::new(
                &["--truncate"],
                "truncate",
                "Truncate table before inserting records, if table already exists",
            )
            .flag(),        ),
        // insert-files
        Cmd::new(
            "insert-files",
            "Insert one or more files using BLOB columns in the specified table\n\nExample:\n\n\u{8}\n    sqlite-utils insert-files pics.db images *.gif \\\n        -c name:name \\\n        -c content:content \\\n        -c content_hash:sha256 \\\n        -c created:ctime_iso \\\n        -c modified:mtime_iso \\\n        -c size:size \\\n        --pk name",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("table"))
        .arg(Arg::new("file_or_dir").ty(FILE_OR_DIR_PATH).variadic_required())
        .opt(Opt::new(&["-c", "--column"], "column", "Column definitions for the table"))
        .opt(Opt::new(&["--pk"], "pks", "Column to use as primary key"))
        .opt(Opt::new(&["--alter"], "alter", "Alter table to add missing columns").flag())
        .opt(Opt::new(&["--replace"], "replace", "Replace files with matching primary key").flag())
        .opt(Opt::new(&["--upsert"], "upsert", "Upsert files with matching primary key").flag())
        .opt(Opt::new(&["--name"], "name", "File name to use"))
        .opt(Opt::new(&["--text"], "text", "Store file content as TEXT, not BLOB").flag())
        .opt(Opt::new(
            &["--encoding"],
            "encoding",
            "Character encoding for input, defaults to utf-8",
        ))
        .opt(Opt::new(&["-s", "--silent"], "silent", "Don't show a progress bar").flag())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // install
        Cmd::new("install", "Install packages from PyPI into the same environment as sqlite-utils")
        .arg(Arg::new("packages").variadic())
        .opt(Opt::new(&["-U", "--upgrade"], "upgrade", "Upgrade packages to latest version").flag())
        .opt(Opt::new(
            &["-e", "--editable"],
            "editable",
            "Install a project in editable mode from this path",
        )),
        // memory
        Cmd::new(
            "memory",
            "Execute SQL query against an in-memory database, optionally populated by imported data\n\nTo import data from CSV, TSV or JSON files pass them on the command-line:\n\n\u{8}\n    sqlite-utils memory one.csv two.json \\\n        \"select * from one join two on one.two_id = two.id\"\n\nFor data piped into the tool from standard input, use \"-\" or \"stdin\":\n\n\u{8}\n    cat animals.csv | sqlite-utils memory - \\\n        \"select * from stdin where species = 'dog'\"\n\nThe format of the data will be automatically detected. You can specify the format\nexplicitly using :json, :csv, :tsv or :nl (for newline-delimited JSON) - for example:\n\n\u{8}\n    cat animals.csv | sqlite-utils memory stdin:csv places.dat:nl \\\n        \"select * from stdin where place_id in (select id from places)\"\n\nUse --schema to view the SQL schema of any imported files:\n\n\u{8}\n    sqlite-utils memory animals.csv --schema",
        )
        .arg(Arg::new("paths").ty(FILE_PATH_OR_STDIN).variadic())
        .arg(Arg::new("sql"))
        .opt(
            Opt::new(
                &["--functions"],
                "functions",
                "Python code or file path defining custom SQL functions",
            ),
        )
        .opt(
            Opt::new(
                &["--attach"],
                "attach",
                "Additional databases to attach - specify alias and filepath",
            )
            .ty(ALIAS_AND_PATH),        )
        .opt(
            Opt::new(
                &["--flatten"],
                "flatten",
                "Flatten nested JSON objects, so {\"foo\": {\"bar\": 1}} becomes {\"foo_bar\": 1}",
            )
            .flag(),        )
        .opt(Opt::new(&["--nl"], "nl", "Output newline-delimited JSON").flag())
        .opt(Opt::new(&["--arrays"], "arrays", "Output rows as arrays instead of objects").flag())
        .opt(Opt::new(&["--csv"], "csv", "Output CSV").flag())
        .opt(Opt::new(&["--tsv"], "tsv", "Output TSV").flag())
        .opt(Opt::new(&["--no-headers"], "no_headers", "Omit CSV headers").flag())
        .opt(Opt::new(&["-t", "--table"], "table", "Output as a formatted table").flag())
        .opt(Opt::new(
            &["--fmt"],
            "fmt",
            "Table format - one of asciidoc, colon_grid, double_grid, double_outline, fancy_grid, fancy_outline, github, grid, heavy_grid, heavy_outline, html, jira, latex, latex_booktabs, latex_longtable, latex_raw, mediawiki, mixed_grid, mixed_outline, moinmoin, orgtbl, outline, pipe, plain, presto, pretty, psql, rounded_grid, rounded_outline, rst, simple, simple_grid, simple_outline, textile, tsv, unsafehtml, youtrack",
        ))
        .opt(
            Opt::new(
                &["--json-cols"],
                "json_cols",
                "Detect JSON cols and output them as JSON, not escaped strings",
            )
            .flag(),        )
        .opt(Opt::new(&["-r", "--raw"], "raw", "Raw output, first column of first row").flag())
        .opt(Opt::new(&["--raw-lines"], "raw_lines", "Raw output, first column of each row").flag())
        .opt(
            Opt::new(
                &["-p", "--param"],
                "param",
                "Named :parameters for SQL query",
            )
            .ty(TEXT_PAIR),        )
        .opt(Opt::new(
            &["--encoding"],
            "encoding",
            "Character encoding for CSV input, defaults to utf-8",
        ))
        .opt(
            Opt::new(
                &["-n", "--no-detect-types"],
                "no_detect_types",
                "Treat all CSV/TSV columns as TEXT",
            )
            .flag(),        )
        .opt(Opt::new(&["--schema"], "schema", "Show SQL schema for in-memory database").flag())
        .opt(Opt::new(&["--dump"], "dump", "Dump SQL for in-memory database").flag())
        .opt(Opt::new(&["--save"], "save", "Save in-memory database to this file").ty(FILE_PATH))
        .opt(
            Opt::new(
                &["--analyze"],
                "analyze",
                "Analyze resulting tables and output results",
            )
            .flag(),        )
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // optimize
        Cmd::new(
            "optimize",
            "Optimize all full-text search tables and then run VACUUM - should shrink the database file\n\nExample:\n\n\u{8}\n    sqlite-utils optimize chickens.db",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH))
        .arg(Arg::new("tables").variadic())
        .opt(Opt::new(&["--no-vacuum"], "no_vacuum", "Don't run VACUUM").flag())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // plugins
        Cmd::new("plugins", "List installed plugins"),
        // populate-fts
        Cmd::new(
            "populate-fts",
            "Re-populate full-text search for specific table and columns\n\nExample:\n\n\u{8}\n    sqlite-utils populate-fts chickens.db chickens name",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH))
        .arg(Arg::new("table"))
        .arg(Arg::new("column").variadic_required())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // query
        Cmd::new(
            "query",
            "Execute SQL query and return the results as JSON\n\nExample:\n\n\u{8}\n    sqlite-utils data.db \\\n        \"select * from chickens where age > :age\" \\\n        -p age 1",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("sql"))
        .opt(
            Opt::new(
                &["--attach"],
                "attach",
                "Additional databases to attach - specify alias and filepath",
            )
            .ty(ALIAS_AND_PATH),        )
        .opt(Opt::new(&["--nl"], "nl", "Output newline-delimited JSON").flag())
        .opt(Opt::new(&["--arrays"], "arrays", "Output rows as arrays instead of objects").flag())
        .opt(Opt::new(&["--csv"], "csv", "Output CSV").flag())
        .opt(Opt::new(&["--tsv"], "tsv", "Output TSV").flag())
        .opt(Opt::new(&["--no-headers"], "no_headers", "Omit CSV headers").flag())
        .opt(Opt::new(&["-t", "--table"], "table", "Output as a formatted table").flag())
        .opt(Opt::new(
            &["--fmt"],
            "fmt",
            "Table format - one of asciidoc, colon_grid, double_grid, double_outline, fancy_grid, fancy_outline, github, grid, heavy_grid, heavy_outline, html, jira, latex, latex_booktabs, latex_longtable, latex_raw, mediawiki, mixed_grid, mixed_outline, moinmoin, orgtbl, outline, pipe, plain, presto, pretty, psql, rounded_grid, rounded_outline, rst, simple, simple_grid, simple_outline, textile, tsv, unsafehtml, youtrack",
        ))
        .opt(
            Opt::new(
                &["--json-cols"],
                "json_cols",
                "Detect JSON cols and output them as JSON, not escaped strings",
            )
            .flag(),        )
        .opt(Opt::new(&["-r", "--raw"], "raw", "Raw output, first column of first row").flag())
        .opt(Opt::new(&["--raw-lines"], "raw_lines", "Raw output, first column of each row").flag())
        .opt(
            Opt::new(
                &["-p", "--param"],
                "param",
                "Named :parameters for SQL query",
            )
            .ty(TEXT_PAIR),        )
        .opt(
            Opt::new(
                &["--functions"],
                "functions",
                "Python code or file path defining custom SQL functions",
            ),
        )
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // rebuild-fts
        Cmd::new(
            "rebuild-fts",
            "Rebuild all or specific full-text search tables\n\nExample:\n\n\u{8}\n    sqlite-utils rebuild-fts chickens.db chickens",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH))
        .arg(Arg::new("tables").variadic())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // rename-table
        Cmd::new("rename-table", "Rename this table.")
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("table"))
        .arg(Arg::new("new_name"))
        .opt(Opt::new(&["--ignore"], "ignore", "If table does not exist, do nothing").flag())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // reset-counts
        Cmd::new(
            "reset-counts",
            "Reset calculated counts in the _counts table\n\nExample:\n\n\u{8}\n    sqlite-utils reset-counts chickens.db",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH))
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // rows
        Cmd::new(
            "rows",
            "Output all rows in the specified table\n\nExample:\n\n\u{8}\n    sqlite-utils rows trees.db Trees",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("dbtable"))
        .opt(Opt::new(&["-c", "--column"], "column", "Columns to return"))
        .opt(Opt::new(&["--where"], "where", "Optional where clause"))
        .opt(Opt::new(&["-o", "--order"], "order", "Order by ('column' or 'column desc')"))
        .opt(
            Opt::new(
                &["-p", "--param"],
                "param",
                "Named :parameters for where clause",
            )
            .ty(TEXT_PAIR),        )
        .opt(
            Opt::new(
                &["--limit"],
                "limit",
                "Number of rows to return - defaults to everything",
            )
            .ty(Ty::Int),        )
        .opt(Opt::new(&["--offset"], "offset", "SQL offset to use").ty(Ty::Int))
        .opt(Opt::new(&["--nl"], "nl", "Output newline-delimited JSON").flag())
        .opt(Opt::new(&["--arrays"], "arrays", "Output rows as arrays instead of objects").flag())
        .opt(Opt::new(&["--csv"], "csv", "Output CSV").flag())
        .opt(Opt::new(&["--tsv"], "tsv", "Output TSV").flag())
        .opt(Opt::new(&["--no-headers"], "no_headers", "Omit CSV headers").flag())
        .opt(Opt::new(&["-t", "--table"], "table", "Output as a formatted table").flag())
        .opt(Opt::new(
            &["--fmt"],
            "fmt",
            "Table format - one of asciidoc, colon_grid, double_grid, double_outline, fancy_grid, fancy_outline, github, grid, heavy_grid, heavy_outline, html, jira, latex, latex_booktabs, latex_longtable, latex_raw, mediawiki, mixed_grid, mixed_outline, moinmoin, orgtbl, outline, pipe, plain, presto, pretty, psql, rounded_grid, rounded_outline, rst, simple, simple_grid, simple_outline, textile, tsv, unsafehtml, youtrack",
        ))
        .opt(
            Opt::new(
                &["--json-cols"],
                "json_cols",
                "Detect JSON cols and output them as JSON, not escaped strings",
            )
            .flag(),        )
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // schema
        Cmd::new(
            "schema",
            "Show full schema for this database or for specified tables\n\nExample:\n\n\u{8}\n    sqlite-utils schema trees.db",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("tables").variadic())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // search
        Cmd::new(
            "search",
            "Execute a full-text search against this table\n\nExample:\n\n    sqlite-utils search data.db chickens lila",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("dbtable"))
        .arg(Arg::new("q"))
        .opt(Opt::new(&["-o", "--order"], "order", "Order by ('column' or 'column desc')"))
        .opt(Opt::new(&["-c", "--column"], "column", "Columns to return"))
        .opt(
            Opt::new(
                &["--limit"],
                "limit",
                "Number of rows to return - defaults to everything",
            )
            .ty(Ty::Int),        )
        .opt(Opt::new(&["--sql"], "show_sql", "Show SQL query that would be run").flag())
        .opt(Opt::new(&["--quote"], "quote", "Apply FTS quoting rules to search term").flag())
        .opt(Opt::new(&["--nl"], "nl", "Output newline-delimited JSON").flag())
        .opt(Opt::new(&["--arrays"], "arrays", "Output rows as arrays instead of objects").flag())
        .opt(Opt::new(&["--csv"], "csv", "Output CSV").flag())
        .opt(Opt::new(&["--tsv"], "tsv", "Output TSV").flag())
        .opt(Opt::new(&["--no-headers"], "no_headers", "Omit CSV headers").flag())
        .opt(Opt::new(&["-t", "--table"], "table", "Output as a formatted table").flag())
        .opt(Opt::new(
            &["--fmt"],
            "fmt",
            "Table format - one of asciidoc, colon_grid, double_grid, double_outline, fancy_grid, fancy_outline, github, grid, heavy_grid, heavy_outline, html, jira, latex, latex_booktabs, latex_longtable, latex_raw, mediawiki, mixed_grid, mixed_outline, moinmoin, orgtbl, outline, pipe, plain, presto, pretty, psql, rounded_grid, rounded_outline, rst, simple, simple_grid, simple_outline, textile, tsv, unsafehtml, youtrack",
        ))
        .opt(
            Opt::new(
                &["--json-cols"],
                "json_cols",
                "Detect JSON cols and output them as JSON, not escaped strings",
            )
            .flag(),        )
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // tables
        Cmd::new(
            "tables",
            "List the tables in the database\n\nExample:\n\n\u{8}\n    sqlite-utils tables trees.db",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH))
        .opt(Opt::new(&["--fts4"], "fts4", "Just show FTS4 enabled tables").flag())
        .opt(Opt::new(&["--fts5"], "fts5", "Just show FTS5 enabled tables").flag())
        .opt(Opt::new(&["--counts"], "counts", "Include row counts per table").flag())
        .opt(Opt::new(&["--nl"], "nl", "Output newline-delimited JSON").flag())
        .opt(Opt::new(&["--arrays"], "arrays", "Output rows as arrays instead of objects").flag())
        .opt(Opt::new(&["--csv"], "csv", "Output CSV").flag())
        .opt(Opt::new(&["--tsv"], "tsv", "Output TSV").flag())
        .opt(Opt::new(&["--no-headers"], "no_headers", "Omit CSV headers").flag())
        .opt(Opt::new(&["-t", "--table"], "table", "Output as a formatted table").flag())
        .opt(Opt::new(
            &["--fmt"],
            "fmt",
            "Table format - one of asciidoc, colon_grid, double_grid, double_outline, fancy_grid, fancy_outline, github, grid, heavy_grid, heavy_outline, html, jira, latex, latex_booktabs, latex_longtable, latex_raw, mediawiki, mixed_grid, mixed_outline, moinmoin, orgtbl, outline, pipe, plain, presto, pretty, psql, rounded_grid, rounded_outline, rst, simple, simple_grid, simple_outline, textile, tsv, unsafehtml, youtrack",
        ))
        .opt(
            Opt::new(
                &["--json-cols"],
                "json_cols",
                "Detect JSON cols and output them as JSON, not escaped strings",
            )
            .flag(),        )
        .opt(Opt::new(&["--columns"], "columns", "Include list of columns for each table").flag())
        .opt(Opt::new(&["--schema"], "schema", "Include schema for each table").flag())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // transform
        Cmd::new(
            "transform",
            "Transform a table beyond the capabilities of ALTER TABLE\n\nExample:\n\n\u{8}\n    sqlite-utils transform mydb.db mytable \\\n        --drop column1 \\\n        --rename column2 column_renamed",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("table"))
        .opt(
            Opt::new(
                &["--type"],
                "type",
                "Change column type to INTEGER, TEXT, FLOAT or BLOB",
            )
            .ty(COLUMN_AND_TYPE),
        )
        .opt(Opt::new(&["--drop"], "drop", "Drop this column"))
        .opt(Opt::new(&["--rename"], "rename", "Rename this column to X").ty(TEXT_PAIR))
        .opt(Opt::new(&["-o", "--column-order"], "column_order", "Reorder columns"))
        .opt(Opt::new(&["--not-null"], "not_null", "Set this column to NOT NULL"))
        .opt(
            Opt::new(
                &["--not-null-false"],
                "not_null_false",
                "Remove NOT NULL from this column",
            ),
        )
        .opt(Opt::new(&["--pk"], "pk", "Make this column the primary key"))
        .opt(
            Opt::new(
                &["--pk-none"],
                "pk_none",
                "Remove primary key (convert to rowid table)",
            )
            .flag(),        )
        .opt(
            Opt::new(
                &["--default"],
                "default",
                "Set default value for this column",
            )
            .ty(TEXT_PAIR),        )
        .opt(
            Opt::new(
                &["--default-none"],
                "default_none",
                "Remove default from this column",
            ),
        )
        .opt(
            Opt::new(
                &["--add-foreign-key"],
                "add_foreign_keys",
                "Add a foreign key constraint from a column to another table with another column",
            )
            .ty(TEXT_TRIPLE),        )
        .opt(
            Opt::new(
                &["--drop-foreign-key"],
                "drop_foreign_keys",
                "Drop foreign key constraint for this column",
            ),
        )
        .opt(Opt::new(&["--sql"], "sql", "Output SQL without executing it").flag())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // triggers
        Cmd::new(
            "triggers",
            "Show triggers configured in this database\n\nExample:\n\n\u{8}\n    sqlite-utils triggers trees.db",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("tables").variadic())
        .opt(Opt::new(&["--nl"], "nl", "Output newline-delimited JSON").flag())
        .opt(Opt::new(&["--arrays"], "arrays", "Output rows as arrays instead of objects").flag())
        .opt(Opt::new(&["--csv"], "csv", "Output CSV").flag())
        .opt(Opt::new(&["--tsv"], "tsv", "Output TSV").flag())
        .opt(Opt::new(&["--no-headers"], "no_headers", "Omit CSV headers").flag())
        .opt(Opt::new(&["-t", "--table"], "table", "Output as a formatted table").flag())
        .opt(Opt::new(
            &["--fmt"],
            "fmt",
            "Table format - one of asciidoc, colon_grid, double_grid, double_outline, fancy_grid, fancy_outline, github, grid, heavy_grid, heavy_outline, html, jira, latex, latex_booktabs, latex_longtable, latex_raw, mediawiki, mixed_grid, mixed_outline, moinmoin, orgtbl, outline, pipe, plain, presto, pretty, psql, rounded_grid, rounded_outline, rst, simple, simple_grid, simple_outline, textile, tsv, unsafehtml, youtrack",
        ))
        .opt(
            Opt::new(
                &["--json-cols"],
                "json_cols",
                "Detect JSON cols and output them as JSON, not escaped strings",
            )
            .flag(),        )
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
        // uninstall
        Cmd::new("uninstall", "Uninstall Python packages from the sqlite-utils environment")
        .arg(Arg::new("packages").variadic_required())
        .opt(Opt::new(&["-y", "--yes"], "yes", "Don't ask for confirmation").flag()),
        // upsert
        Cmd::new(
            "upsert",
            "Upsert records based on their primary key. Works like 'insert' but if\nan incoming record has a primary key that matches an existing record\nthe existing record will be updated.\n\nExample:\n\n\u{8}\n    echo '[\n        {\"id\": 1, \"name\": \"Lila\"},\n        {\"id\": 2, \"name\": \"Suna\"}\n    ]' | sqlite-utils upsert data.db chickens - --pk id",
        )
        .arg(Arg::new("path").ty(FILE_PATH))
        .arg(Arg::new("table"))
        .arg(Arg::new("file").ty(Ty::File))
        .opt(
            Opt::new(
                &["--pk"],
                "pk",
                "Columns to use as the primary key, e.g. id",
            )
            .required(),        )
        .opt(
            Opt::new(
                &["--flatten"],
                "flatten",
                "Flatten nested JSON objects, so {\"a\": {\"b\": 1}} becomes {\"a_b\": 1}",
            )
            .flag(),        )
        .opt(Opt::new(&["--nl"], "nl", "Expect newline-delimited JSON").flag())
        .opt(Opt::new(&["-c", "--csv"], "csv", "Expect CSV input").flag())
        .opt(Opt::new(&["--tsv"], "tsv", "Expect TSV input").flag())
        .opt(Opt::new(&["--empty-null"], "empty_null", "Treat empty strings as NULL").flag())
        .opt(
            Opt::new(
                &["--lines"],
                "lines",
                "Treat each line as a single value called 'line'",
            )
            .flag(),        )
        .opt(Opt::new(&["--text"], "text", "Treat input as a single value called 'text'").flag())
        .opt(Opt::new(&["--convert"], "convert", "Python code to convert each item"))
        .opt(Opt::new(&["--import"], "imports", "Python modules to import"))
        .opt(Opt::new(&["--delimiter"], "delimiter", "Delimiter to use for CSV files"))
        .opt(Opt::new(&["--quotechar"], "quotechar", "Quote character to use for CSV/TSV"))
        .opt(Opt::new(&["--sniff"], "sniff", "Detect delimiter and quote character").flag())
        .opt(Opt::new(&["--no-headers"], "no_headers", "CSV file has no header row").flag())
        .opt(Opt::new(
            &["--encoding"],
            "encoding",
            "Character encoding for input, defaults to utf-8",
        ))
        .opt(
            Opt::new(
                &["--batch-size"],
                "batch_size",
                "Commit every X records",
            )
            .ty(Ty::Int).default("100"),        )
        .opt(Opt::new(&["--stop-after"], "stop_after", "Stop after X records").ty(Ty::Int))
        .opt(
            Opt::new(
                &["--alter"],
                "alter",
                "Alter existing table to add any missing columns",
            )
            .flag(),        )
        .opt(
            Opt::new(
                &["--not-null"],
                "not_null",
                "Columns that should be created as NOT NULL",
            ),
        )
        .opt(
            Opt::new(
                &["--default"],
                "default",
                "Default value that should be set for a column",
            )
            .ty(TEXT_PAIR),        )
        .opt(
            Opt::new(
                &["-d", "--detect-types"],
                "detect_types",
                "Detect types for columns in CSV/TSV data",
            )
            .flag().envvar("SQLITE_UTILS_DETECT_TYPES"),        )
        .opt(Opt::new(&["--analyze"], "analyze", "Run ANALYZE at the end of this operation").flag())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        )
        .opt(Opt::new(&["--silent"], "silent", "Do not show progress bar").flag())
        .opt(Opt::new(&["--strict"], "strict", "Apply STRICT mode to created table").flag()),
        // vacuum
        Cmd::new(
            "vacuum",
            "Run VACUUM against the database\n\nExample:\n\n\u{8}\n    sqlite-utils vacuum chickens.db",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH)),
        // views
        Cmd::new(
            "views",
            "List the views in the database\n\nExample:\n\n\u{8}\n    sqlite-utils views trees.db",
        )
        .arg(Arg::new("path").ty(EXISTING_FILE_PATH))
        .opt(Opt::new(&["--counts"], "counts", "Include row counts per view").flag())
        .opt(Opt::new(&["--nl"], "nl", "Output newline-delimited JSON").flag())
        .opt(Opt::new(&["--arrays"], "arrays", "Output rows as arrays instead of objects").flag())
        .opt(Opt::new(&["--csv"], "csv", "Output CSV").flag())
        .opt(Opt::new(&["--tsv"], "tsv", "Output TSV").flag())
        .opt(Opt::new(&["--no-headers"], "no_headers", "Omit CSV headers").flag())
        .opt(Opt::new(&["-t", "--table"], "table", "Output as a formatted table").flag())
        .opt(Opt::new(
            &["--fmt"],
            "fmt",
            "Table format - one of asciidoc, colon_grid, double_grid, double_outline, fancy_grid, fancy_outline, github, grid, heavy_grid, heavy_outline, html, jira, latex, latex_booktabs, latex_longtable, latex_raw, mediawiki, mixed_grid, mixed_outline, moinmoin, orgtbl, outline, pipe, plain, presto, pretty, psql, rounded_grid, rounded_outline, rst, simple, simple_grid, simple_outline, textile, tsv, unsafehtml, youtrack",
        ))
        .opt(
            Opt::new(
                &["--json-cols"],
                "json_cols",
                "Detect JSON cols and output them as JSON, not escaped strings",
            )
            .flag(),        )
        .opt(Opt::new(&["--columns"], "columns", "Include list of columns for each view").flag())
        .opt(Opt::new(&["--schema"], "schema", "Include schema for each view").flag())
        .opt(
            Opt::new(
                &["--load-extension"],
                "load_extension",
                "Path to SQLite extension, with optional :entrypoint",
            ),
        ),
    ]
}
