'use strict';
// CREATE TABLE statements as SQLAlchemy 2.1 compiles them for the dialects
// csvsql accepts.

const fs = require('node:fs');
const path = require('node:path');

const types = require('../agate/types.js');
const aggregations = require('../agate/aggregations.js');
const { Decimal, dec } = require('../py/decimal.js');
const { ValueError, PyError } = require('../py/errors.js');

class ConstraintColumnNotFoundError extends PyError {
    constructor(msg) {
        super(msg);
        this.pyName = 'ConstraintColumnNotFoundError';
    }
}

const DIALECTS = ['mssql', 'mysql', 'oracle', 'postgresql', 'sqlite'];

let RESERVED = null;

function reservedWords(dialect) {
    if (RESERVED === null) {
        RESERVED = JSON.parse(fs.readFileSync(path.join(__dirname, '..', 'data', 'sql-reserved-words.json'), 'utf8'));
        for (const key of Object.keys(RESERVED)) RESERVED[key] = new Set(RESERVED[key]);
    }
    return RESERVED[dialect] || RESERVED.default;
}

const QUOTES = {
    default: ['"', '"', '"'],
    sqlite: ['"', '"', '"'],
    postgresql: ['"', '"', '"'],
    oracle: ['"', '"', '"'],
    mysql: ['`', '`', '`'],
    mssql: ['[', ']', '"'],
};

const LEGAL_CHARACTERS = /^[A-Za-z0-9_$]+$/;

function requiresQuotes(value, dialect) {
    const lower = value.toLowerCase();
    return (
        reservedWords(dialect).has(lower) ||
        '0123456789$'.includes(value[0]) ||
        !LEGAL_CHARACTERS.test(value) ||
        lower !== value
    );
}

function quoteIdentifier(value, dialect) {
    const [initial, final, escape] = QUOTES[dialect] || QUOTES.default;
    return initial + value.split(escape).join(escape + escape) + final;
}

function formatIdentifier(value, dialect) {
    if (requiresQuotes(value, dialect)) return quoteIdentifier(value, dialect);
    return value;
}

// The SQL type SQLAlchemy renders for an agate column type.
function sqlType(columnType, dialect, { length = null, precision = null, scale = null } = {}) {
    if (columnType instanceof types.Boolean) {
        if (dialect === 'mssql') return 'BIT';
        if (dialect === 'mysql') return 'BOOL';
        return 'BOOLEAN';
    }

    if (columnType instanceof types.Number) {
        if (dialect === 'sqlite' || dialect === 'crate') return 'FLOAT';
        if (precision !== null) {
            return `DECIMAL(${precision}, ${scale})`;
        }
        return 'DECIMAL';
    }

    if (columnType instanceof types.Date) return 'DATE';

    if (columnType instanceof types.DateTime) {
        if (dialect === 'mssql') return 'DATETIME';
        if (dialect === 'postgresql') return 'TIMESTAMP WITHOUT TIME ZONE';
        return 'TIMESTAMP';
    }

    if (columnType instanceof types.TimeDelta) {
        if (dialect === 'postgresql') return 'INTERVAL';
        if (dialect === 'oracle') return 'INTERVAL DAY TO SECOND';
        return 'DATETIME';
    }

    if (columnType instanceof types.Text) {
        if (length !== null) return `VARCHAR(${length})`;
        if (dialect === 'mssql') return 'VARCHAR(max)';
        return 'VARCHAR';
    }

    throw new ValueError(`Unsupported column type: ${columnType}`);
}

// agatesql.make_sql_table() + CreateTable compilation.
function makeCreateStatement(table, tableName, {
    dialect = null,
    dbSchema = null,
    constraints = true,
    uniqueConstraint = [],
    minColLen = 1,
    colLenMultiplier = 1,
} = {}) {
    const lines = [];

    table.columnNames.forEach((columnName, i) => {
        const columnType = table.columnTypes[i];
        const options = {};
        let nullable = true;
        let explicitNullable = false;

        if (constraints) {
            if (columnType instanceof types.Text && (dialect === 'ingres' || dialect === 'mysql')) {
                const maxLength = aggregations.maxLength(table, i).mul(dec(colLenMultiplier));
                const lengthValue = Number(maxLength.toString());
                if (
                    (dialect === 'mysql' && lengthValue > 21844) ||
                    (dialect === 'ingres' && lengthValue > 10666)
                ) {
                    options.text = true;
                } else {
                    options.length = lengthValue >= minColLen ? trimDecimal(maxLength) : minColLen;
                }
            }

            if (
                columnType instanceof types.Number &&
                ['ingres', 'mssql', 'mysql', 'oracle'].includes(dialect)
            ) {
                options.precision = 38;
                options.scale = Number(aggregations.maxPrecision(table, i).toString());
            }

            if (!(columnType instanceof types.DateTime)) {
                nullable = aggregations.hasNulls(table, i);
                explicitNullable = true;
            }
        }

        let rendered = options.text ? 'TEXT' : sqlType(columnType, dialect, options);

        let spec = `${formatIdentifier(columnName, dialect || 'default')} ${rendered}`;

        if (dialect === 'mssql') {
            spec += nullable ? ' NULL' : ' NOT NULL';
        } else if (!nullable) {
            spec += ' NOT NULL';
        } else if (dialect === 'mysql' && columnType instanceof types.DateTime) {
            spec += ' NULL';
        }

        lines.push(spec);
    });

    if (uniqueConstraint && uniqueConstraint.length) {
        for (const column of uniqueConstraint) {
            if (!table.columnNames.includes(column)) {
                throw new ConstraintColumnNotFoundError(
                    `Can't create UniqueConstraint on table '${tableName}': ` +
                        `no column named '${column}' is present.`
                );
            }
        }
        lines.push(`UNIQUE (${uniqueConstraint.map((c) => formatIdentifier(c, dialect || 'default')).join(', ')})`);
    }

    const qualifiedName = dbSchema
        ? `${formatIdentifier(dbSchema, dialect || 'default')}.${formatIdentifier(tableName, dialect || 'default')}`
        : formatIdentifier(tableName, dialect || 'default');

    return `CREATE TABLE ${qualifiedName} (\n\t${lines.join(', \n\t')}\n)`;
}

function trimDecimal(value) {
    const text = value.normalize().toString();
    if (text.includes('.') || text.includes('E')) return value.toString();
    return text;
}

module.exports = { makeCreateStatement, sqlType, formatIdentifier, DIALECTS, ConstraintColumnNotFoundError };
