'use strict';
// Executing SQL against SQLite, storing values the way SQLAlchemy does.

// node:sqlite reports itself as experimental; csvkit's output must not change.
const warningListeners = process.listeners('warning');
process.removeAllListeners('warning');
const { DatabaseSync } = require('node:sqlite');
process.removeAllListeners('warning');
for (const listener of warningListeners) {
    if (listener.name !== 'onWarning') process.on('warning', listener);
}

const types = require('../agate/types.js');
const { Decimal } = require('../py/decimal.js');
const { PyDate, PyDateTime, PyTimeDelta } = require('../py/datetime.js');
const { PyFloat } = require('../py/float.js');
const { PyError } = require('../py/errors.js');

class OperationalError extends PyError {
    constructor(statement, message) {
        super(
            `(sqlite3.OperationalError) ${message}\n[SQL: ${statement}]\n` +
                '(Background on this error at: https://sqlalche.me/e/21/e3q8)'
        );
        this.pyName = 'OperationalError';
    }
}

class IntegrityError extends PyError {
    constructor(statement, message, parameters) {
        super(
            `(sqlite3.IntegrityError) ${message}\n[SQL: ${statement}]\n[parameters: ${parameters}]\n` +
                '(Background on this error at: https://sqlalche.me/e/21/gkpj)'
        );
        this.pyName = 'IntegrityError';
    }
}

// Python's repr() of the parameter tuple SQLAlchemy reports.
function formatParameters(row, values) {
    const parts = values.map((value, i) => {
        if (value === null) return 'None';
        if (typeof value === 'string') return `'${value.split("'").join("\\'")}'`;
        if (typeof value === 'number') {
            if (row[i] instanceof Decimal || !Number.isInteger(value)) {
                return require('../py/decimal.js').floatRepr(value);
            }
            return String(value);
        }
        return String(value);
    });
    return parts.length === 1 ? `(${parts[0]},)` : `(${parts.join(', ')})`;
}

class ProgrammingError extends PyError {
    constructor(statement, message) {
        super(
            `(sqlite3.ProgrammingError) ${message}\n[SQL: ${statement}]\n` +
                '(Background on this error at: https://sqlalche.me/e/21/f405)'
        );
        this.pyName = 'ProgrammingError';
    }
}

// SQLAlchemy's SQLite bind processors.
function bindValue(value, columnType) {
    if (value === null || value === undefined) return null;
    if (value instanceof Decimal) return value.toNumber();
    if (value instanceof PyFloat) return value.value;
    if (typeof value === 'boolean') return value ? 1 : 0;
    if (value instanceof PyDateTime) {
        return (
            `${pad(value.year, 4)}-${pad(value.month)}-${pad(value.day)} ` +
            `${pad(value.hour)}:${pad(value.minute)}:${pad(value.second)}.${pad(value.microsecond, 6)}`
        );
    }
    if (value instanceof PyDate) {
        return `${pad(value.year, 4)}-${pad(value.month)}-${pad(value.day)}`;
    }
    if (value instanceof PyTimeDelta) {
        // The Interval type is stored as a datetime offset from the epoch.
        const epoch = new PyDateTime(1970, 1, 1);
        const dt = epoch.addMicroseconds(value.totalMicroseconds());
        return bindValue(dt, columnType);
    }
    if (typeof value === 'number') return value;
    return String(value);
}

function pad(value, width = 2) {
    return String(Math.abs(value)).padStart(width, '0');
}

class Connection {
    constructor(connectionString) {
        this.path = parseConnectionString(connectionString);
        this.db = new DatabaseSync(this.path, { enableDoubleQuotedStringLiterals: true });
    }

    execute(statement) {
        if (statement.trim() === '') return { returnsRows: false, columns: [], rows: [] };
        if (countStatements(statement) > 1) {
            throw new ProgrammingError(statement, 'You can only execute one statement at a time.');
        }
        try {
            const prepared = this.db.prepare(statement);
            if (prepared.all === undefined) return { returnsRows: false, columns: [], rows: [] };
            let rows;
            let columns = [];
            try {
                rows = prepared.all();
                const info = prepared.columns();
                if (info.length === 0) return { returnsRows: false, columns: [], rows: [] };
                columns = info.map((c) => c.name);
                // Columns declared as floating point produce Python floats.
                const floatColumns = info.map((c) => /FLOAT|REAL|DOUBLE/i.test(c.type || ''));
                return {
                    returnsRows: true,
                    columns,
                    rows: rows.map((row) =>
                        columns.map((name, i) => {
                            const value = row[name];
                            if (typeof value === 'number' && (floatColumns[i] || !Number.isInteger(value))) {
                                return new PyFloat(value);
                            }
                            return value;
                        })
                    ),
                };
            } catch (err) {
                if (String(err.message).includes('does not return data')) {
                    prepared.run();
                    return { returnsRows: false, columns: [], rows: [] };
                }
                throw err;
            }
            return { returnsRows: true, columns, rows: [] };
        } catch (err) {
            if (err instanceof PyError) throw err;
            throw new OperationalError(statement, cleanMessage(err.message));
        }
    }

    exec(statement) {
        try {
            this.db.exec(statement);
        } catch (err) {
            throw new OperationalError(statement, cleanMessage(err.message));
        }
    }

    insertRows(tableName, columnNames, columnTypes, rows, prefixes = [], quoteName = (n) => n) {
        if (!rows.length) return;
        const prefix = prefixes.length ? ' ' + prefixes.join(' ') : '';
        const placeholders = columnNames.map(() => '?').join(', ');
        const statement =
            `INSERT${prefix} INTO ${quoteName(tableName)} (${columnNames.map(quoteName).join(', ')}) ` +
            `VALUES (${placeholders})`;
        const prepared = this.db.prepare(statement);
        for (const row of rows) {
            const values = row.map((value, i) => bindValue(value, columnTypes[i]));
            try {
                prepared.run(...values);
            } catch (err) {
                const message = cleanMessage(err.message);
                if (/constraint failed/i.test(message)) {
                    throw new IntegrityError(statement, message, formatParameters(row, values));
                }
                throw new OperationalError(statement, message);
            }
        }
    }

    close() {
        this.db.close();
    }
}

function cleanMessage(message) {
    return String(message).replace(/^SQLite error: /, '');
}

// Counts the SQL statements in a string, ignoring strings and comments.
function countStatements(sql) {
    let count = 0;
    let trailing = false;
    let i = 0;
    while (i < sql.length) {
        const ch = sql[i];
        if (ch === "'" || ch === '"' || ch === '`') {
            const quote = ch;
            i += 1;
            while (i < sql.length && sql[i] !== quote) i += 1;
            i += 1;
            trailing = true;
            continue;
        }
        if (ch === '-' && sql[i + 1] === '-') {
            while (i < sql.length && sql[i] !== '\n') i += 1;
            continue;
        }
        if (ch === '/' && sql[i + 1] === '*') {
            i += 2;
            while (i < sql.length && !(sql[i] === '*' && sql[i + 1] === '/')) i += 1;
            i += 2;
            continue;
        }
        if (ch === ';') {
            if (trailing) count += 1;
            trailing = false;
            i += 1;
            continue;
        }
        if (!/\s/.test(ch)) trailing = true;
        i += 1;
    }
    if (trailing) count += 1;
    return count;
}

function parseConnectionString(connectionString) {
    // sqlite://, sqlite:///path, sqlite:///:memory:
    const m = /^sqlite:\/\/(.*)$/.exec(connectionString);
    if (!m) throw new PyError(`Could not parse SQLAlchemy URL from string '${connectionString}'`, 'ArgumentError');
    const rest = m[1];
    if (rest === '' || rest === '/:memory:') return ':memory:';
    if (rest.startsWith('/')) return rest.slice(1);
    return rest;
}

module.exports = { Connection, bindValue, OperationalError, ProgrammingError, IntegrityError };
