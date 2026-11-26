//! The option, argument and help-text declarations for every command.
//!
//! These mirror the Click decorators in the original `sqlite_utils/cli.py`
//! one-for-one, including the order in which they are declared, because that
//! order determines the layout of the help pages and the order in which
//! parameter errors are reported.

use super::spec::{arg, flag, opt, ArgSpec, Choices, CommandSpec, OptSpec, ValueKind};

/// `"Table format - one of " + ", ".join(tabulate.tabulate_formats)`.
const FMT_HELP: &str = "Table format - one of asciidoc, colon_grid, double_grid, double_outline, \
fancy_grid, fancy_outline, github, grid, heavy_grid, heavy_outline, html, jira, latex, \
latex_booktabs, latex_longtable, latex_raw, mediawiki, mixed_grid, mixed_outline, moinmoin, \
orgtbl, outline, pipe, plain, presto, pretty, psql, rounded_grid, rounded_outline, rst, simple, \
simple_grid, simple_outline, textile, tsv, unsafehtml, youtrack";

const PATH_EXISTS: ValueKind = ValueKind::Path { exists: true };
const PATH_ANY: ValueKind = ValueKind::Path { exists: false };

// ---------------------------------------------------------------------------
// Shared parameters
// ---------------------------------------------------------------------------

const A_PATH_EXISTS: ArgSpec = ArgSpec {
    kind: PATH_EXISTS,
    ..arg("path", "PATH")
};
const A_PATH: ArgSpec = ArgSpec {
    kind: PATH_ANY,
    ..arg("path", "PATH")
};
const A_TABLE: ArgSpec = arg("table", "TABLE");
const A_TABLES: ArgSpec = ArgSpec {
    nargs: -1,
    required: false,
    ..arg("tables", "[TABLES]...")
};

const O_LOAD_EXTENSION: OptSpec = OptSpec {
    multiple: true,
    ..opt(
        "load_extension",
        &["--load-extension"],
        "Path to SQLite extension, with optional :entrypoint",
    )
};

const O_NL_OUT: OptSpec = flag("nl", &["--nl"], "Output newline-delimited JSON");
const O_ARRAYS: OptSpec = flag(
    "arrays",
    &["--arrays"],
    "Output rows as arrays instead of objects",
);
const O_CSV_OUT: OptSpec = flag("csv", &["--csv"], "Output CSV");
const O_TSV_OUT: OptSpec = flag("tsv", &["--tsv"], "Output TSV");
const O_NO_HEADERS_OUT: OptSpec = flag("no_headers", &["--no-headers"], "Omit CSV headers");
const O_TABLE_OUT: OptSpec = flag("table", &["-t", "--table"], "Output as a formatted table");
const O_FMT: OptSpec = opt("fmt", &["--fmt"], FMT_HELP);
const O_JSON_COLS: OptSpec = flag(
    "json_cols",
    &["--json-cols"],
    "Detect JSON cols and output them as JSON, not escaped strings",
);

const O_FLATTEN_IN: OptSpec = flag(
    "flatten",
    &["--flatten"],
    "Flatten nested JSON objects, so {\"a\": {\"b\": 1}} becomes {\"a_b\": 1}",
);
const O_NL_IN: OptSpec = flag("nl", &["--nl"], "Expect newline-delimited JSON");
const O_CSV_IN: OptSpec = flag("csv", &["-c", "--csv"], "Expect CSV input");
const O_TSV_IN: OptSpec = flag("tsv", &["--tsv"], "Expect TSV input");
const O_EMPTY_NULL: OptSpec = flag("empty_null", &["--empty-null"], "Treat empty strings as NULL");
const O_LINES: OptSpec = flag(
    "lines",
    &["--lines"],
    "Treat each line as a single value called 'line'",
);
const O_TEXT_IN: OptSpec = flag(
    "text",
    &["--text"],
    "Treat input as a single value called 'text'",
);
const O_CONVERT: OptSpec = opt("convert", &["--convert"], "Python code to convert each item");
const O_IMPORT: OptSpec = OptSpec {
    multiple: true,
    ..opt("imports", &["--import"], "Python modules to import")
};
const O_DELIMITER: OptSpec = opt("delimiter", &["--delimiter"], "Delimiter to use for CSV files");
const O_QUOTECHAR: OptSpec = opt(
    "quotechar",
    &["--quotechar"],
    "Quote character to use for CSV/TSV",
);
const O_SNIFF: OptSpec = flag("sniff", &["--sniff"], "Detect delimiter and quote character");
const O_NO_HEADERS_IN: OptSpec =
    flag("no_headers", &["--no-headers"], "CSV file has no header row");
const O_ENCODING: OptSpec = opt(
    "encoding",
    &["--encoding"],
    "Character encoding for input, defaults to utf-8",
);

const O_BATCH_SIZE: OptSpec = OptSpec {
    metavar: "INTEGER",
    kind: ValueKind::Integer,
    ..opt("batch_size", &["--batch-size"], "Commit every X records")
};
const O_STOP_AFTER: OptSpec = OptSpec {
    metavar: "INTEGER",
    kind: ValueKind::Integer,
    ..opt("stop_after", &["--stop-after"], "Stop after X records")
};
const O_ALTER: OptSpec = flag(
    "alter",
    &["--alter"],
    "Alter existing table to add any missing columns",
);
const O_NOT_NULL_IN: OptSpec = OptSpec {
    multiple: true,
    ..opt(
        "not_null",
        &["--not-null"],
        "Columns that should be created as NOT NULL",
    )
};
const O_DEFAULT_IN: OptSpec = OptSpec {
    nargs: 2,
    metavar: "<TEXT TEXT>...",
    multiple: true,
    ..opt(
        "default",
        &["--default"],
        "Default value that should be set for a column",
    )
};
const O_DETECT_TYPES: OptSpec = OptSpec {
    envvar: Some("SQLITE_UTILS_DETECT_TYPES"),
    ..flag(
        "detect_types",
        &["-d", "--detect-types"],
        "Detect types for columns in CSV/TSV data",
    )
};
const O_ANALYZE_END: OptSpec = flag(
    "analyze",
    &["--analyze"],
    "Run ANALYZE at the end of this operation",
);
const O_SILENT_INSERT: OptSpec = flag("silent", &["--silent"], "Do not show progress bar");
const O_STRICT: OptSpec = flag("strict", &["--strict"], "Apply STRICT mode to created table");

const O_FUNCTIONS: OptSpec = OptSpec {
    multiple: true,
    ..opt(
        "functions",
        &["--functions"],
        "Python code or file path defining custom SQL functions",
    )
};
const O_ATTACH: OptSpec = OptSpec {
    nargs: 2,
    metavar: "<TEXT FILE>...",
    multiple: true,
    ..opt(
        "attach",
        &["--attach"],
        "Additional databases to attach - specify alias and filepath",
    )
};
const O_RAW: OptSpec = flag("raw", &["-r", "--raw"], "Raw output, first column of first row");
const O_RAW_LINES: OptSpec = flag(
    "raw_lines",
    &["--raw-lines"],
    "Raw output, first column of each row",
);
const O_PARAM_SQL: OptSpec = OptSpec {
    nargs: 2,
    metavar: "<TEXT TEXT>...",
    multiple: true,
    ..opt("param", &["-p", "--param"], "Named :parameters for SQL query")
};

const COLUMN_TYPE_CHOICES: Choices = Choices {
    values: &["integer", "int", "float", "text", "str", "blob", "bytes"],
    case_insensitive: true,
};
const TRANSFORM_TYPE_CHOICES: Choices = Choices {
    values: &["INTEGER", "TEXT", "FLOAT", "BLOB"],
    case_insensitive: true,
};
const GEOMETRY_TYPE_CHOICES: Choices = Choices {
    values: &[
        "POINT",
        "LINESTRING",
        "POLYGON",
        "MULTIPOINT",
        "MULTILINESTRING",
        "MULTIPOLYGON",
        "GEOMETRYCOLLECTION",
        "GEOMETRY",
    ],
    case_insensitive: true,
};
const OUTPUT_TYPE_CHOICES: Choices = Choices {
    values: &["integer", "float", "blob", "text"],
    case_insensitive: false,
};

// ---------------------------------------------------------------------------
// Commands
// ---------------------------------------------------------------------------

pub const TABLES: CommandSpec = CommandSpec {
    name: "tables",
    help: "List the tables in the database\n\nExample:\n\n\u{8}\n    sqlite-utils tables trees.db",
    short_help: None,
    args: &[A_PATH_EXISTS],
    options: &[
        flag("fts4", &["--fts4"], "Just show FTS4 enabled tables"),
        flag("fts5", &["--fts5"], "Just show FTS5 enabled tables"),
        flag("counts", &["--counts"], "Include row counts per table"),
        O_NL_OUT,
        O_ARRAYS,
        O_CSV_OUT,
        O_TSV_OUT,
        O_NO_HEADERS_OUT,
        O_TABLE_OUT,
        O_FMT,
        O_JSON_COLS,
        flag(
            "columns",
            &["--columns"],
            "Include list of columns for each table",
        ),
        flag("schema", &["--schema"], "Include schema for each table"),
        O_LOAD_EXTENSION,
    ],
};

pub const VIEWS: CommandSpec = CommandSpec {
    name: "views",
    help: "List the views in the database\n\nExample:\n\n\u{8}\n    sqlite-utils views trees.db",
    short_help: None,
    args: &[A_PATH_EXISTS],
    options: &[
        flag("counts", &["--counts"], "Include row counts per view"),
        O_NL_OUT,
        O_ARRAYS,
        O_CSV_OUT,
        O_TSV_OUT,
        O_NO_HEADERS_OUT,
        O_TABLE_OUT,
        O_FMT,
        O_JSON_COLS,
        flag(
            "columns",
            &["--columns"],
            "Include list of columns for each view",
        ),
        flag("schema", &["--schema"], "Include schema for each view"),
        O_LOAD_EXTENSION,
    ],
};

pub const OPTIMIZE: CommandSpec = CommandSpec {
    name: "optimize",
    help: "Optimize all full-text search tables and then run VACUUM - should shrink the database \
file\n\nExample:\n\n\u{8}\n    sqlite-utils optimize chickens.db",
    short_help: None,
    args: &[A_PATH_EXISTS, A_TABLES],
    options: &[
        flag("no_vacuum", &["--no-vacuum"], "Don't run VACUUM"),
        O_LOAD_EXTENSION,
    ],
};

pub const REBUILD_FTS: CommandSpec = CommandSpec {
    name: "rebuild-fts",
    help: "Rebuild all or specific full-text search tables\n\nExample:\n\n\u{8}\n    sqlite-utils \
rebuild-fts chickens.db chickens",
    short_help: None,
    args: &[A_PATH_EXISTS, A_TABLES],
    options: &[O_LOAD_EXTENSION],
};

pub const ANALYZE: CommandSpec = CommandSpec {
    name: "analyze",
    help: "Run ANALYZE against the whole database, or against specific named indexes and \
tables\n\nExample:\n\n\u{8}\n    sqlite-utils analyze chickens.db",
    short_help: None,
    args: &[
        A_PATH_EXISTS,
        ArgSpec {
            nargs: -1,
            required: false,
            ..arg("names", "[NAMES]...")
        },
    ],
    options: &[],
};

pub const VACUUM: CommandSpec = CommandSpec {
    name: "vacuum",
    help: "Run VACUUM against the database\n\nExample:\n\n\u{8}\n    sqlite-utils vacuum \
chickens.db",
    short_help: None,
    args: &[A_PATH_EXISTS],
    options: &[],
};

pub const DUMP: CommandSpec = CommandSpec {
    name: "dump",
    help: "Output a SQL dump of the schema and full contents of the database\n\nExample:\n\n\u{8}\
\n    sqlite-utils dump chickens.db",
    short_help: None,
    args: &[A_PATH_EXISTS],
    options: &[O_LOAD_EXTENSION],
};

pub const ADD_COLUMN: CommandSpec = CommandSpec {
    name: "add-column",
    help: "Add a column to the specified table\n\nExample:\n\n\u{8}\n    sqlite-utils add-column \
chickens.db chickens weight float",
    short_help: None,
    args: &[
        A_PATH_EXISTS,
        A_TABLE,
        arg("col_name", "COL_NAME"),
        ArgSpec {
            required: false,
            choices: Some(COLUMN_TYPE_CHOICES),
            ..arg("col_type", "[integer|int|float|text|str|blob|bytes]")
        },
    ],
    options: &[
        opt("fk", &["--fk"], "Table to reference as a foreign key"),
        opt(
            "fk_col",
            &["--fk-col"],
            "Referenced column on that foreign key table - if omitted will automatically use the \
primary key",
        ),
        opt(
            "not_null_default",
            &["--not-null-default"],
            "Add NOT NULL DEFAULT 'TEXT' constraint",
        ),
        flag("ignore", &["--ignore"], "If column already exists, do nothing"),
        O_LOAD_EXTENSION,
    ],
};

pub const ADD_FOREIGN_KEY: CommandSpec = CommandSpec {
    name: "add-foreign-key",
    help: "Add a new foreign key constraint to an existing table\n\nExample:\n\n    sqlite-utils \
add-foreign-key my.db books author_id authors id",
    short_help: None,
    args: &[
        A_PATH_EXISTS,
        A_TABLE,
        arg("column", "COLUMN"),
        ArgSpec {
            required: false,
            ..arg("other_table", "[OTHER_TABLE]")
        },
        ArgSpec {
            required: false,
            ..arg("other_column", "[OTHER_COLUMN]")
        },
    ],
    options: &[
        flag(
            "ignore",
            &["--ignore"],
            "If foreign key already exists, do nothing",
        ),
        O_LOAD_EXTENSION,
    ],
};

pub const ADD_FOREIGN_KEYS: CommandSpec = CommandSpec {
    name: "add-foreign-keys",
    help: "Add multiple new foreign key constraints to a database\n\nExample:\n\n\u{8}\n    \
sqlite-utils add-foreign-keys my.db \\\n        books author_id authors id \\\n        authors \
country_id countries id",
    short_help: None,
    args: &[
        A_PATH_EXISTS,
        ArgSpec {
            nargs: -1,
            required: false,
            ..arg("foreign_key", "[FOREIGN_KEY]...")
        },
    ],
    options: &[O_LOAD_EXTENSION],
};

pub const INDEX_FOREIGN_KEYS: CommandSpec = CommandSpec {
    name: "index-foreign-keys",
    help: "Ensure every foreign key column has an index on it\n\nExample:\n\n\u{8}\n    \
sqlite-utils index-foreign-keys chickens.db",
    short_help: None,
    args: &[A_PATH_EXISTS],
    options: &[O_LOAD_EXTENSION],
};

pub const CREATE_INDEX: CommandSpec = CommandSpec {
    name: "create-index",
    help: "Add an index to the specified table for the specified columns\n\nExample:\n\n\u{8}\n    \
sqlite-utils create-index chickens.db chickens name\n\nTo create an index in descending \
order:\n\n\u{8}\n    sqlite-utils create-index chickens.db chickens -- -name",
    short_help: None,
    args: &[
        A_PATH_EXISTS,
        A_TABLE,
        ArgSpec {
            nargs: -1,
            ..arg("column", "COLUMN...")
        },
    ],
    options: &[
        opt("name", &["--name"], "Explicit name for the new index"),
        flag("unique", &["--unique"], "Make this a unique index"),
        flag(
            "if_not_exists",
            &["--if-not-exists", "--ignore"],
            "Ignore if index already exists",
        ),
        flag("analyze", &["--analyze"], "Run ANALYZE after creating the index"),
        O_LOAD_EXTENSION,
    ],
};

pub const ENABLE_FTS: CommandSpec = CommandSpec {
    name: "enable-fts",
    help: "Enable full-text search for specific table and columns\"\n\nExample:\n\n\u{8}\n    \
sqlite-utils enable-fts chickens.db chickens name",
    short_help: None,
    args: &[
        A_PATH_EXISTS,
        A_TABLE,
        ArgSpec {
            nargs: -1,
            ..arg("column", "COLUMN...")
        },
    ],
    options: &[
        flag("fts4", &["--fts4"], "Use FTS4"),
        flag("fts5", &["--fts5"], "Use FTS5"),
        opt("tokenize", &["--tokenize"], "Tokenizer to use, e.g. porter"),
        flag(
            "create_triggers",
            &["--create-triggers"],
            "Create triggers to update the FTS tables when the parent table changes.",
        ),
        flag(
            "replace",
            &["--replace"],
            "Replace existing FTS configuration if it exists",
        ),
        O_LOAD_EXTENSION,
    ],
};

pub const POPULATE_FTS: CommandSpec = CommandSpec {
    name: "populate-fts",
    help: "Re-populate full-text search for specific table and columns\n\nExample:\n\n\u{8}\n    \
sqlite-utils populate-fts chickens.db chickens name",
    short_help: None,
    args: &[
        A_PATH_EXISTS,
        A_TABLE,
        ArgSpec {
            nargs: -1,
            ..arg("column", "COLUMN...")
        },
    ],
    options: &[O_LOAD_EXTENSION],
};

pub const DISABLE_FTS: CommandSpec = CommandSpec {
    name: "disable-fts",
    help: "Disable full-text search for specific table\n\nExample:\n\n\u{8}\n    sqlite-utils \
disable-fts chickens.db chickens",
    short_help: None,
    args: &[A_PATH_EXISTS, A_TABLE],
    options: &[O_LOAD_EXTENSION],
};

pub const ENABLE_WAL: CommandSpec = CommandSpec {
    name: "enable-wal",
    help: "Enable WAL for database files\n\nExample:\n\n\u{8}\n    sqlite-utils enable-wal \
chickens.db",
    short_help: None,
    args: &[ArgSpec {
        nargs: -1,
        kind: PATH_EXISTS,
        ..arg("path", "PATH...")
    }],
    options: &[O_LOAD_EXTENSION],
};

pub const DISABLE_WAL: CommandSpec = CommandSpec {
    name: "disable-wal",
    help: "Disable WAL for database files\n\nExample:\n\n\u{8}\n    sqlite-utils disable-wal \
chickens.db",
    short_help: None,
    args: &[ArgSpec {
        nargs: -1,
        kind: PATH_EXISTS,
        ..arg("path", "PATH...")
    }],
    options: &[O_LOAD_EXTENSION],
};

pub const ENABLE_COUNTS: CommandSpec = CommandSpec {
    name: "enable-counts",
    help: "Configure triggers to update a _counts table with row counts\n\nExample:\n\n\u{8}\n    \
sqlite-utils enable-counts chickens.db",
    short_help: None,
    args: &[A_PATH_EXISTS, A_TABLES],
    options: &[O_LOAD_EXTENSION],
};

pub const RESET_COUNTS: CommandSpec = CommandSpec {
    name: "reset-counts",
    help: "Reset calculated counts in the _counts table\n\nExample:\n\n\u{8}\n    sqlite-utils \
reset-counts chickens.db",
    short_help: None,
    args: &[A_PATH_EXISTS],
    options: &[O_LOAD_EXTENSION],
};

const INSERT_HELP: &str = "Insert records from FILE into a table, creating the table if it\ndoes \
not already exist.\n\nExample:\n\n    echo '{\"name\": \"Lila\"}' | sqlite-utils insert data.db \
chickens -\n\nBy default the input is expected to be a JSON object or array of objects.\n\n\u{8}\n\
- Use --nl for newline-delimited JSON objects\n- Use --csv or --tsv for comma-separated or \
tab-separated input\n- Use --lines to write each incoming line to a column called \"line\"\n- Use \
--text to write the entire input to a column called \"text\"\n\nYou can also use --convert to pass \
a fragment of Python code that will\nbe used to convert each input.\n\nYour Python code will be \
passed a \"row\" variable representing the\nimported row, and can return a modified row.\n\nThis \
example uses just the name, latitude and longitude columns from\na CSV file, converting name to \
upper case and latitude and longitude\nto floating point numbers:\n\n\u{8}\n    sqlite-utils \
insert plants.db plants plants.csv --csv --convert '\n      return {\n        \"name\": \
row[\"name\"].upper(),\n        \"latitude\": float(row[\"latitude\"]),\n        \"longitude\": \
float(row[\"longitude\"]),\n      }'\n\nIf you are using --lines your code will be passed a \
\"line\" variable,\nand for --text a \"text\" variable.\n\nWhen using --text your function can \
return an iterator of rows to\ninsert. This example inserts one record per word in the \
input:\n\n\u{8}\n    echo 'A bunch of words' | sqlite-utils insert words.db words - \\\n      \
--text --convert '({\"word\": w} for w in text.split())'";

const A_INSERT_PATH: ArgSpec = ArgSpec {
    kind: PATH_ANY,
    ..arg("path", "PATH")
};
const A_INSERT_FILE: ArgSpec = ArgSpec {
    kind: ValueKind::File,
    ..arg("file", "FILE")
};

pub const INSERT: CommandSpec = CommandSpec {
    name: "insert",
    help: INSERT_HELP,
    short_help: None,
    args: &[A_INSERT_PATH, A_TABLE, A_INSERT_FILE],
    options: &[
        OptSpec {
            multiple: true,
            ..opt("pk", &["--pk"], "Columns to use as the primary key, e.g. id")
        },
        O_FLATTEN_IN,
        O_NL_IN,
        O_CSV_IN,
        O_TSV_IN,
        O_EMPTY_NULL,
        O_LINES,
        O_TEXT_IN,
        O_CONVERT,
        O_IMPORT,
        O_DELIMITER,
        O_QUOTECHAR,
        O_SNIFF,
        O_NO_HEADERS_IN,
        O_ENCODING,
        O_BATCH_SIZE,
        O_STOP_AFTER,
        O_ALTER,
        O_NOT_NULL_IN,
        O_DEFAULT_IN,
        O_DETECT_TYPES,
        O_ANALYZE_END,
        O_LOAD_EXTENSION,
        O_SILENT_INSERT,
        O_STRICT,
        flag("ignore", &["--ignore"], "Ignore records if pk already exists"),
        flag("replace", &["--replace"], "Replace records if pk already exists"),
        flag(
            "truncate",
            &["--truncate"],
            "Truncate table before inserting records, if table already exists",
        ),
    ],
};

pub const UPSERT: CommandSpec = CommandSpec {
    name: "upsert",
    help: "Upsert records based on their primary key. Works like 'insert' but if\nan incoming \
record has a primary key that matches an existing record\nthe existing record will be \
updated.\n\nExample:\n\n\u{8}\n    echo '[\n        {\"id\": 1, \"name\": \"Lila\"},\n        \
{\"id\": 2, \"name\": \"Suna\"}\n    ]' | sqlite-utils upsert data.db chickens - --pk id",
    short_help: None,
    args: &[A_INSERT_PATH, A_TABLE, A_INSERT_FILE],
    options: &[
        OptSpec {
            multiple: true,
            required: true,
            ..opt("pk", &["--pk"], "Columns to use as the primary key, e.g. id")
        },
        O_FLATTEN_IN,
        O_NL_IN,
        O_CSV_IN,
        O_TSV_IN,
        O_EMPTY_NULL,
        O_LINES,
        O_TEXT_IN,
        O_CONVERT,
        O_IMPORT,
        O_DELIMITER,
        O_QUOTECHAR,
        O_SNIFF,
        O_NO_HEADERS_IN,
        O_ENCODING,
        O_BATCH_SIZE,
        O_STOP_AFTER,
        O_ALTER,
        O_NOT_NULL_IN,
        O_DEFAULT_IN,
        O_DETECT_TYPES,
        O_ANALYZE_END,
        O_LOAD_EXTENSION,
        O_SILENT_INSERT,
        O_STRICT,
    ],
};

pub const BULK: CommandSpec = CommandSpec {
    name: "bulk",
    help: "Execute parameterized SQL against the provided list of \
documents.\n\nExample:\n\n\u{8}\n    echo '[\n        {\"id\": 1, \"name\": \"Lila2\"},\n        \
{\"id\": 2, \"name\": \"Suna2\"}\n    ]' | sqlite-utils bulk data.db '\n        update chickens \
set name = :name where id = :id\n    ' -",
    short_help: None,
    args: &[A_INSERT_PATH, arg("sql", "SQL"), A_INSERT_FILE],
    options: &[
        O_BATCH_SIZE,
        O_FUNCTIONS,
        O_FLATTEN_IN,
        O_NL_IN,
        O_CSV_IN,
        O_TSV_IN,
        O_EMPTY_NULL,
        O_LINES,
        O_TEXT_IN,
        O_CONVERT,
        O_IMPORT,
        O_DELIMITER,
        O_QUOTECHAR,
        O_SNIFF,
        O_NO_HEADERS_IN,
        O_ENCODING,
        O_LOAD_EXTENSION,
    ],
};

pub const CREATE_DATABASE: CommandSpec = CommandSpec {
    name: "create-database",
    help: "Create a new empty database file\n\nExample:\n\n\u{8}\n    sqlite-utils \
create-database trees.db",
    short_help: None,
    args: &[A_PATH],
    options: &[
        flag(
            "enable_wal",
            &["--enable-wal"],
            "Enable WAL mode on the created database",
        ),
        flag(
            "init_spatialite",
            &["--init-spatialite"],
            "Enable SpatiaLite on the created database",
        ),
        O_LOAD_EXTENSION,
    ],
};

pub const CREATE_TABLE: CommandSpec = CommandSpec {
    name: "create-table",
    help: "Add a table with the specified columns. Columns should be specified using\nname, type \
pairs, for example:\n\n\u{8}\n    sqlite-utils create-table my.db people \\\n        id integer \
\\\n        name text \\\n        height float \\\n        photo blob --pk id\n\nValid column types \
are text, integer, float and blob.",
    short_help: None,
    args: &[
        A_PATH,
        A_TABLE,
        ArgSpec {
            nargs: -1,
            ..arg("columns", "COLUMNS...")
        },
    ],
    options: &[
        OptSpec {
            multiple: true,
            ..opt("pks", &["--pk"], "Column to use as primary key")
        },
        O_NOT_NULL_IN,
        O_DEFAULT_IN,
        OptSpec {
            nargs: 3,
            metavar: "<TEXT TEXT TEXT>...",
            multiple: true,
            ..opt(
                "fk",
                &["--fk"],
                "Column, other table, other column to set as a foreign key",
            )
        },
        flag("ignore", &["--ignore"], "If table already exists, do nothing"),
        flag("replace", &["--replace"], "If table already exists, replace it"),
        flag(
            "transform",
            &["--transform"],
            "If table already exists, try to transform the schema",
        ),
        O_LOAD_EXTENSION,
        O_STRICT,
    ],
};

pub const DUPLICATE: CommandSpec = CommandSpec {
    name: "duplicate",
    help: "Create a duplicate of this table, copying across the schema and all row data.",
    short_help: None,
    args: &[A_PATH, A_TABLE, arg("new_table", "NEW_TABLE")],
    options: &[
        flag("ignore", &["--ignore"], "If table does not exist, do nothing"),
        O_LOAD_EXTENSION,
    ],
};

pub const RENAME_TABLE: CommandSpec = CommandSpec {
    name: "rename-table",
    help: "Rename this table.",
    short_help: None,
    args: &[A_PATH, A_TABLE, arg("new_name", "NEW_NAME")],
    options: &[
        flag("ignore", &["--ignore"], "If table does not exist, do nothing"),
        O_LOAD_EXTENSION,
    ],
};

pub const DROP_TABLE: CommandSpec = CommandSpec {
    name: "drop-table",
    help: "Drop the specified table\n\nExample:\n\n\u{8}\n    sqlite-utils drop-table chickens.db \
chickens",
    short_help: None,
    args: &[A_PATH, A_TABLE],
    options: &[
        flag("ignore", &["--ignore"], "If table does not exist, do nothing"),
        O_LOAD_EXTENSION,
    ],
};

pub const CREATE_VIEW: CommandSpec = CommandSpec {
    name: "create-view",
    help: "Create a view for the provided SELECT query\n\nExample:\n\n\u{8}\n    sqlite-utils \
create-view chickens.db heavy_chickens \\\n      'select * from chickens where weight > 3'",
    short_help: None,
    args: &[A_PATH, arg("view", "VIEW"), arg("select", "SELECT")],
    options: &[
        flag("ignore", &["--ignore"], "If view already exists, do nothing"),
        flag("replace", &["--replace"], "If view already exists, replace it"),
        O_LOAD_EXTENSION,
    ],
};

pub const DROP_VIEW: CommandSpec = CommandSpec {
    name: "drop-view",
    help: "Drop the specified view\n\nExample:\n\n\u{8}\n    sqlite-utils drop-view chickens.db \
heavy_chickens",
    short_help: None,
    args: &[A_PATH, arg("view", "VIEW")],
    options: &[
        flag("ignore", &["--ignore"], "If view does not exist, do nothing"),
        O_LOAD_EXTENSION,
    ],
};

pub const QUERY: CommandSpec = CommandSpec {
    name: "query",
    help: "Execute SQL query and return the results as JSON\n\nExample:\n\n\u{8}\n    sqlite-utils \
data.db \\\n        \"select * from chickens where age > :age\" \\\n        -p age 1",
    short_help: None,
    args: &[A_PATH, arg("sql", "SQL")],
    options: &[
        O_ATTACH,
        O_NL_OUT,
        O_ARRAYS,
        O_CSV_OUT,
        O_TSV_OUT,
        O_NO_HEADERS_OUT,
        O_TABLE_OUT,
        O_FMT,
        O_JSON_COLS,
        O_RAW,
        O_RAW_LINES,
        O_PARAM_SQL,
        O_FUNCTIONS,
        O_LOAD_EXTENSION,
    ],
};

pub const MEMORY: CommandSpec = CommandSpec {
    name: "memory",
    help: "Execute SQL query against an in-memory database, optionally populated by imported \
data\n\nTo import data from CSV, TSV or JSON files pass them on the command-line:\n\n\u{8}\n    \
sqlite-utils memory one.csv two.json \\\n        \"select * from one join two on one.two_id = \
two.id\"\n\nFor data piped into the tool from standard input, use \"-\" or \
\"stdin\":\n\n\u{8}\n    cat animals.csv | sqlite-utils memory - \\\n        \"select * from stdin \
where species = 'dog'\"\n\nThe format of the data will be automatically detected. You can specify \
the format\nexplicitly using :json, :csv, :tsv or :nl (for newline-delimited JSON) - for \
example:\n\n\u{8}\n    cat animals.csv | sqlite-utils memory stdin:csv places.dat:nl \\\n        \
\"select * from stdin where place_id in (select id from places)\"\n\nUse --schema to view the SQL \
schema of any imported files:\n\n\u{8}\n    sqlite-utils memory animals.csv --schema",
    short_help: None,
    args: &[
        ArgSpec {
            nargs: -1,
            required: false,
            kind: ValueKind::Text,
            ..arg("paths", "[PATHS]...")
        },
        arg("sql", "SQL"),
    ],
    options: &[
        O_FUNCTIONS,
        O_ATTACH,
        flag(
            "flatten",
            &["--flatten"],
            "Flatten nested JSON objects, so {\"foo\": {\"bar\": 1}} becomes {\"foo_bar\": 1}",
        ),
        O_NL_OUT,
        O_ARRAYS,
        O_CSV_OUT,
        O_TSV_OUT,
        O_NO_HEADERS_OUT,
        O_TABLE_OUT,
        O_FMT,
        O_JSON_COLS,
        O_RAW,
        O_RAW_LINES,
        O_PARAM_SQL,
        opt(
            "encoding",
            &["--encoding"],
            "Character encoding for CSV input, defaults to utf-8",
        ),
        flag(
            "no_detect_types",
            &["-n", "--no-detect-types"],
            "Treat all CSV/TSV columns as TEXT",
        ),
        flag("schema", &["--schema"], "Show SQL schema for in-memory database"),
        flag("dump", &["--dump"], "Dump SQL for in-memory database"),
        OptSpec {
            metavar: "FILE",
            kind: PATH_ANY,
            ..opt("save", &["--save"], "Save in-memory database to this file")
        },
        flag(
            "analyze",
            &["--analyze"],
            "Analyze resulting tables and output results",
        ),
        O_LOAD_EXTENSION,
    ],
};

pub const SEARCH: CommandSpec = CommandSpec {
    name: "search",
    help: "Execute a full-text search against this table\n\nExample:\n\n    sqlite-utils search \
data.db chickens lila",
    short_help: None,
    args: &[A_PATH, arg("dbtable", "DBTABLE"), arg("q", "Q")],
    options: &[
        opt(
            "order",
            &["-o", "--order"],
            "Order by ('column' or 'column desc')",
        ),
        OptSpec {
            multiple: true,
            ..opt("column", &["-c", "--column"], "Columns to return")
        },
        OptSpec {
            metavar: "INTEGER",
            kind: ValueKind::Integer,
            ..opt(
                "limit",
                &["--limit"],
                "Number of rows to return - defaults to everything",
            )
        },
        flag("show_sql", &["--sql"], "Show SQL query that would be run"),
        flag("quote", &["--quote"], "Apply FTS quoting rules to search term"),
        O_NL_OUT,
        O_ARRAYS,
        O_CSV_OUT,
        O_TSV_OUT,
        O_NO_HEADERS_OUT,
        O_TABLE_OUT,
        O_FMT,
        O_JSON_COLS,
        O_LOAD_EXTENSION,
    ],
};

pub const ROWS: CommandSpec = CommandSpec {
    name: "rows",
    help: "Output all rows in the specified table\n\nExample:\n\n\u{8}\n    sqlite-utils rows \
trees.db Trees",
    short_help: None,
    args: &[A_PATH, arg("dbtable", "DBTABLE")],
    options: &[
        OptSpec {
            multiple: true,
            ..opt("column", &["-c", "--column"], "Columns to return")
        },
        opt("where", &["--where"], "Optional where clause"),
        opt(
            "order",
            &["-o", "--order"],
            "Order by ('column' or 'column desc')",
        ),
        OptSpec {
            nargs: 2,
            metavar: "<TEXT TEXT>...",
            multiple: true,
            ..opt(
                "param",
                &["-p", "--param"],
                "Named :parameters for where clause",
            )
        },
        OptSpec {
            metavar: "INTEGER",
            kind: ValueKind::Integer,
            ..opt(
                "limit",
                &["--limit"],
                "Number of rows to return - defaults to everything",
            )
        },
        OptSpec {
            metavar: "INTEGER",
            kind: ValueKind::Integer,
            ..opt("offset", &["--offset"], "SQL offset to use")
        },
        O_NL_OUT,
        O_ARRAYS,
        O_CSV_OUT,
        O_TSV_OUT,
        O_NO_HEADERS_OUT,
        O_TABLE_OUT,
        O_FMT,
        O_JSON_COLS,
        O_LOAD_EXTENSION,
    ],
};

pub const TRIGGERS: CommandSpec = CommandSpec {
    name: "triggers",
    help: "Show triggers configured in this database\n\nExample:\n\n\u{8}\n    sqlite-utils \
triggers trees.db",
    short_help: None,
    args: &[A_PATH, A_TABLES],
    options: &[
        O_NL_OUT,
        O_ARRAYS,
        O_CSV_OUT,
        O_TSV_OUT,
        O_NO_HEADERS_OUT,
        O_TABLE_OUT,
        O_FMT,
        O_JSON_COLS,
        O_LOAD_EXTENSION,
    ],
};

pub const INDEXES: CommandSpec = CommandSpec {
    name: "indexes",
    help: "Show indexes for the whole database or specific tables\n\nExample:\n\n\u{8}\n    \
sqlite-utils indexes trees.db Trees",
    short_help: None,
    args: &[A_PATH, A_TABLES],
    options: &[
        flag("aux", &["--aux"], "Include auxiliary columns"),
        O_NL_OUT,
        O_ARRAYS,
        O_CSV_OUT,
        O_TSV_OUT,
        O_NO_HEADERS_OUT,
        O_TABLE_OUT,
        O_FMT,
        O_JSON_COLS,
        O_LOAD_EXTENSION,
    ],
};

pub const SCHEMA: CommandSpec = CommandSpec {
    name: "schema",
    help: "Show full schema for this database or for specified tables\n\nExample:\n\n\u{8}\n    \
sqlite-utils schema trees.db",
    short_help: None,
    args: &[A_PATH, A_TABLES],
    options: &[O_LOAD_EXTENSION],
};

pub const TRANSFORM: CommandSpec = CommandSpec {
    name: "transform",
    help: "Transform a table beyond the capabilities of ALTER TABLE\n\nExample:\n\n\u{8}\n    \
sqlite-utils transform mydb.db mytable \\\n        --drop column1 \\\n        --rename column2 \
column_renamed",
    short_help: None,
    args: &[A_PATH, A_TABLE],
    options: &[
        OptSpec {
            nargs: 2,
            metavar: "<TEXT CHOICE>...",
            multiple: true,
            choices: Some(TRANSFORM_TYPE_CHOICES),
            ..opt(
                "type",
                &["--type"],
                "Change column type to INTEGER, TEXT, FLOAT or BLOB",
            )
        },
        OptSpec {
            multiple: true,
            ..opt("drop", &["--drop"], "Drop this column")
        },
        OptSpec {
            nargs: 2,
            metavar: "<TEXT TEXT>...",
            multiple: true,
            ..opt("rename", &["--rename"], "Rename this column to X")
        },
        OptSpec {
            multiple: true,
            ..opt("column_order", &["-o", "--column-order"], "Reorder columns")
        },
        OptSpec {
            multiple: true,
            ..opt("not_null", &["--not-null"], "Set this column to NOT NULL")
        },
        OptSpec {
            multiple: true,
            ..opt(
                "not_null_false",
                &["--not-null-false"],
                "Remove NOT NULL from this column",
            )
        },
        OptSpec {
            multiple: true,
            ..opt("pk", &["--pk"], "Make this column the primary key")
        },
        flag(
            "pk_none",
            &["--pk-none"],
            "Remove primary key (convert to rowid table)",
        ),
        OptSpec {
            nargs: 2,
            metavar: "<TEXT TEXT>...",
            multiple: true,
            ..opt("default", &["--default"], "Set default value for this column")
        },
        OptSpec {
            multiple: true,
            ..opt(
                "default_none",
                &["--default-none"],
                "Remove default from this column",
            )
        },
        OptSpec {
            nargs: 3,
            metavar: "<TEXT TEXT TEXT>...",
            multiple: true,
            ..opt(
                "add_foreign_keys",
                &["--add-foreign-key"],
                "Add a foreign key constraint from a column to another table with another column",
            )
        },
        OptSpec {
            multiple: true,
            ..opt(
                "drop_foreign_keys",
                &["--drop-foreign-key"],
                "Drop foreign key constraint for this column",
            )
        },
        flag("sql", &["--sql"], "Output SQL without executing it"),
        O_LOAD_EXTENSION,
    ],
};

pub const EXTRACT: CommandSpec = CommandSpec {
    name: "extract",
    help: "Extract one or more columns into a separate table\n\nExample:\n\n\u{8}\n    \
sqlite-utils extract trees.db Street_Trees species",
    short_help: None,
    args: &[
        A_PATH,
        A_TABLE,
        ArgSpec {
            nargs: -1,
            ..arg("columns", "COLUMNS...")
        },
    ],
    options: &[
        opt(
            "other_table",
            &["--table"],
            "Name of the other table to extract columns to",
        ),
        opt(
            "fk_column",
            &["--fk-column"],
            "Name of the foreign key column to add to the table",
        ),
        OptSpec {
            nargs: 2,
            metavar: "<TEXT TEXT>...",
            multiple: true,
            ..opt("rename", &["--rename"], "Rename this column in extracted table")
        },
        O_LOAD_EXTENSION,
    ],
};

pub const INSERT_FILES: CommandSpec = CommandSpec {
    name: "insert-files",
    help: "Insert one or more files using BLOB columns in the specified \
table\n\nExample:\n\n\u{8}\n    sqlite-utils insert-files pics.db images *.gif \\\n        -c \
name:name \\\n        -c content:content \\\n        -c content_hash:sha256 \\\n        -c \
created:ctime_iso \\\n        -c modified:mtime_iso \\\n        -c size:size \\\n        --pk name",
    short_help: None,
    args: &[
        A_PATH,
        A_TABLE,
        ArgSpec {
            nargs: -1,
            ..arg("file_or_dir", "FILE_OR_DIR...")
        },
    ],
    options: &[
        OptSpec {
            multiple: true,
            ..opt(
                "column",
                &["-c", "--column"],
                "Column definitions for the table",
            )
        },
        OptSpec {
            multiple: true,
            ..opt("pks", &["--pk"], "Column to use as primary key")
        },
        flag("alter", &["--alter"], "Alter table to add missing columns"),
        flag(
            "replace",
            &["--replace"],
            "Replace files with matching primary key",
        ),
        flag("upsert", &["--upsert"], "Upsert files with matching primary key"),
        opt("name", &["--name"], "File name to use"),
        flag("text", &["--text"], "Store file content as TEXT, not BLOB"),
        O_ENCODING,
        flag("silent", &["-s", "--silent"], "Don't show a progress bar"),
        O_LOAD_EXTENSION,
    ],
};

pub const ANALYZE_TABLES: CommandSpec = CommandSpec {
    name: "analyze-tables",
    help: "Analyze the columns in one or more tables\n\nExample:\n\n\u{8}\n    sqlite-utils \
analyze-tables data.db trees",
    short_help: None,
    args: &[A_PATH_EXISTS, A_TABLES],
    options: &[
        OptSpec {
            multiple: true,
            ..opt("columns", &["-c", "--column"], "Specific columns to analyze")
        },
        flag("save", &["--save"], "Save results to _analyze_tables table"),
        OptSpec {
            metavar: "INTEGER",
            kind: ValueKind::Integer,
            ..opt("common_limit", &["--common-limit"], "How many common values")
        },
        flag("no_most", &["--no-most"], "Skip most common values"),
        flag("no_least", &["--no-least"], "Skip least common values"),
        O_LOAD_EXTENSION,
    ],
};

pub const INSTALL: CommandSpec = CommandSpec {
    name: "install",
    help: "Install packages from PyPI into the same environment as sqlite-utils",
    short_help: None,
    args: &[ArgSpec {
        nargs: -1,
        required: false,
        ..arg("packages", "[PACKAGES]...")
    }],
    options: &[
        flag(
            "upgrade",
            &["-U", "--upgrade"],
            "Upgrade packages to latest version",
        ),
        opt(
            "editable",
            &["-e", "--editable"],
            "Install a project in editable mode from this path",
        ),
    ],
};

pub const UNINSTALL: CommandSpec = CommandSpec {
    name: "uninstall",
    help: "Uninstall Python packages from the sqlite-utils environment",
    short_help: None,
    args: &[ArgSpec {
        nargs: -1,
        ..arg("packages", "PACKAGES...")
    }],
    options: &[flag("yes", &["-y", "--yes"], "Don't ask for confirmation")],
};

/// The text `_generate_convert_help()` builds from the recipe functions.
const CONVERT_HELP: &str = "Convert columns using Python code you supply. For \
example:\n\n\u{8}\nsqlite-utils convert my.db mytable mycolumn \\\n    \
'\"\\n\".join(textwrap.wrap(value, 10))' \\\n    --import=textwrap\n\n\"value\" is a variable with \
the column value to be converted.\n\nUse \"-\" for CODE to read Python code from standard \
input.\n\nThe following common operations are available as recipe \
functions:\n\nr.jsonsplit(value, delimiter=',', type=<class 'str'>)\n\n\u{8}\nConvert a string \
like a,b,c into a JSON array [\"a\", \"b\", \"c\"]\n\nr.parsedate(value, dayfirst=False, \
yearfirst=False, errors=None)\n\n\u{8}\nParse a date and convert it to ISO date format: \
yyyy-mm-dd\n\u{8}\n- dayfirst=True: treat xx as the day in xx/yy/zz\n- yearfirst=True: treat xx as \
the year in xx/yy/zz\n- errors=r.IGNORE to ignore values that cannot be parsed\n- \
errors=r.SET_NULL to set values that cannot be parsed to null\n\nr.parsedatetime(value, \
dayfirst=False, yearfirst=False, errors=None)\n\n\u{8}\nParse a datetime and convert it to ISO \
datetime format: yyyy-mm-ddTHH:MM:SS\n\u{8}\n- dayfirst=True: treat xx as the day in xx/yy/zz\n- \
yearfirst=True: treat xx as the year in xx/yy/zz\n- errors=r.IGNORE to ignore values that cannot \
be parsed\n- errors=r.SET_NULL to set values that cannot be parsed to null\n\nYou can use these \
recipes like so:\n\n\u{8}\nsqlite-utils convert my.db mytable mycolumn \\\n    \
'r.jsonsplit(value, delimiter=\":\")'";

pub const CONVERT: CommandSpec = CommandSpec {
    name: "convert",
    help: CONVERT_HELP,
    short_help: None,
    args: &[
        ArgSpec {
            kind: PATH_ANY,
            ..arg("db_path", "DB_PATH")
        },
        A_TABLE,
        ArgSpec {
            nargs: -1,
            ..arg("columns", "COLUMNS...")
        },
        arg("code", "CODE"),
    ],
    options: &[
        O_IMPORT,
        flag(
            "dry_run",
            &["--dry-run"],
            "Show results of running this against first 10 rows",
        ),
        flag(
            "multi",
            &["--multi"],
            "Populate columns for keys in returned dictionary",
        ),
        opt("where", &["--where"], "Optional where clause"),
        OptSpec {
            nargs: 2,
            metavar: "<TEXT TEXT>...",
            multiple: true,
            ..opt(
                "param",
                &["-p", "--param"],
                "Named :parameters for where clause",
            )
        },
        opt(
            "output",
            &["--output"],
            "Optional separate column to populate with the output",
        ),
        OptSpec {
            metavar: "[integer|float|blob|text]",
            choices: Some(OUTPUT_TYPE_CHOICES),
            ..opt(
                "output_type",
                &["--output-type"],
                "Column type to use for the output column",
            )
        },
        flag("drop", &["--drop"], "Drop original column afterwards"),
        flag("no_skip_false", &["--no-skip-false"], "Don't skip falsey values"),
        flag("silent", &["-s", "--silent"], "Don't show a progress bar"),
        flag("pdb_", &["--pdb"], "Open pdb debugger on first error"),
    ],
};

pub const ADD_GEOMETRY_COLUMN: CommandSpec = CommandSpec {
    name: "add-geometry-column",
    help: "Add a SpatiaLite geometry column to an existing table. Requires SpatiaLite \
extension.\n\n\n\nBy default, this command will try to load the SpatiaLite extension from usual \
paths.\nTo load it from a specific path, use --load-extension.",
    short_help: None,
    args: &[
        ArgSpec {
            kind: PATH_ANY,
            ..arg("db_path", "DB_PATH")
        },
        A_TABLE,
        arg("column_name", "COLUMN_NAME"),
    ],
    options: &[
        OptSpec {
            metavar: "[point|linestring|polygon|multipoint|multilinestring|multipolygon|\
geometrycollection|geometry]",
            choices: Some(GEOMETRY_TYPE_CHOICES),
            extra: Some("default: GEOMETRY"),
            ..opt(
                "geometry_type",
                &["-t", "--type"],
                "Specify a geometry type for this column.",
            )
        },
        OptSpec {
            metavar: "INTEGER",
            kind: ValueKind::Integer,
            extra: Some("default: 4326"),
            ..opt(
                "srid",
                &["--srid"],
                "Spatial Reference ID. See https://spatialreference.org for details on specific \
projections.",
            )
        },
        opt(
            "coord_dimension",
            &["--dimensions"],
            "Coordinate dimensions. Use XYZ for three-dimensional geometries.",
        ),
        flag("not_null", &["--not-null"], "Add a NOT NULL constraint."),
        O_LOAD_EXTENSION,
    ],
};

pub const CREATE_SPATIAL_INDEX: CommandSpec = CommandSpec {
    name: "create-spatial-index",
    help: "Create a spatial index on a SpatiaLite geometry column.\nThe table and geometry column \
must already exist before trying to add a spatial index.\n\n\n\nBy default, this command will try \
to load the SpatiaLite extension from usual paths.\nTo load it from a specific path, use \
--load-extension.",
    short_help: None,
    args: &[
        ArgSpec {
            kind: PATH_ANY,
            ..arg("db_path", "DB_PATH")
        },
        A_TABLE,
        arg("column_name", "COLUMN_NAME"),
    ],
    options: &[O_LOAD_EXTENSION],
};

pub const PLUGINS: CommandSpec = CommandSpec {
    name: "plugins",
    help: "List installed plugins",
    short_help: None,
    args: &[],
    options: &[],
};

/// Every command, in the alphabetical order `click.Group.list_commands` uses.
pub const ALL: &[&CommandSpec] = &[
    &ADD_COLUMN,
    &ADD_FOREIGN_KEY,
    &ADD_FOREIGN_KEYS,
    &ADD_GEOMETRY_COLUMN,
    &ANALYZE,
    &ANALYZE_TABLES,
    &BULK,
    &CONVERT,
    &CREATE_DATABASE,
    &CREATE_INDEX,
    &CREATE_SPATIAL_INDEX,
    &CREATE_TABLE,
    &CREATE_VIEW,
    &DISABLE_FTS,
    &DISABLE_WAL,
    &DROP_TABLE,
    &DROP_VIEW,
    &DUMP,
    &DUPLICATE,
    &ENABLE_COUNTS,
    &ENABLE_FTS,
    &ENABLE_WAL,
    &EXTRACT,
    &INDEX_FOREIGN_KEYS,
    &INDEXES,
    &INSERT,
    &INSERT_FILES,
    &INSTALL,
    &MEMORY,
    &OPTIMIZE,
    &PLUGINS,
    &POPULATE_FTS,
    &QUERY,
    &REBUILD_FTS,
    &RENAME_TABLE,
    &RESET_COUNTS,
    &ROWS,
    &SCHEMA,
    &SEARCH,
    &TABLES,
    &TRANSFORM,
    &TRIGGERS,
    &UNINSTALL,
    &UPSERT,
    &VACUUM,
    &VIEWS,
];

pub fn find(name: &str) -> Option<&'static CommandSpec> {
    ALL.iter().copied().find(|c| c.name == name)
}

#[cfg(test)]
mod tests {
    use super::*;

    /// The table formats supported by `--fmt`, in the order `tabulate` lists them.
    const TABULATE_FORMATS: &[&str] = &[
    "asciidoc",
    "colon_grid",
    "double_grid",
    "double_outline",
    "fancy_grid",
    "fancy_outline",
    "github",
    "grid",
    "heavy_grid",
    "heavy_outline",
    "html",
    "jira",
    "latex",
    "latex_booktabs",
    "latex_longtable",
    "latex_raw",
    "mediawiki",
    "mixed_grid",
    "mixed_outline",
    "moinmoin",
    "orgtbl",
    "outline",
    "pipe",
    "plain",
    "presto",
    "pretty",
    "psql",
    "rounded_grid",
    "rounded_outline",
    "rst",
    "simple",
    "simple_grid",
    "simple_outline",
    "textile",
    "tsv",
    "unsafehtml",
    "youtrack",
    ];

    #[test]
    fn fmt_help_lists_every_format() {
        assert_eq!(
            FMT_HELP,
            format!("Table format - one of {}", TABULATE_FORMATS.join(", "))
        );
    }

    #[test]
    fn commands_are_sorted() {
        let names: Vec<&str> = ALL.iter().map(|c| c.name).collect();
        let mut sorted = names.clone();
        sorted.sort();
        assert_eq!(names, sorted);
    }
}
