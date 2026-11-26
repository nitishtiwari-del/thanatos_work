'use strict';

const { isSpace } = require('./py/unicodedata.js');
const { pyRepr } = require('./py/errors.js');

class CleanupError {
    constructor(lineNumber, row, msg) {
        this.lineNumber = lineNumber;
        this.row = row;
        this.msg = msg;
    }
}

function joinRows(rows, separator) {
    const fixedRow = rows[0].slice();

    for (let row of rows.slice(1)) {
        if (row.length === 0) row = [''];
        fixedRow[fixedRow.length - 1] += `${separator}${row[0]}`;
        fixedRow.push(...row.slice(1));
    }

    return fixedRow;
}

// Python's ' '.join(value.split())
function normalizeSpace(value) {
    const parts = [];
    let current = '';
    for (const ch of value) {
        if (isSpace(ch.codePointAt(0))) {
            if (current !== '') {
                parts.push(current);
                current = '';
            }
        } else {
            current += ch;
        }
    }
    if (current !== '') parts.push(current);
    return parts.join(' ');
}

class RowChecker {
    constructor(reader, {
        lengthMismatch = false,
        emptyColumns = false,
        headerNormalizeSpace = false,
        joinShortRows = false,
        separator = '\n',
        fillShortRows = false,
        fillvalue = null,
        zeroBased = false,
        omitErrorRows = false,
    } = {}) {
        this.reader = reader;
        this.lengthMismatch = lengthMismatch;
        this.emptyColumns = emptyColumns;
        this.joinShortRows = joinShortRows;
        this.separator = separator;
        this.fillShortRows = fillShortRows;
        this.fillvalue = fillvalue;
        this.zeroBased = zeroBased;
        this.omitErrorRows = omitErrorRows;

        const first = reader.nextRow();
        if (first === null) {
            this.columnNames = [];
        } else {
            this.columnNames = headerNormalizeSpace ? first.map(normalizeSpace) : first;
        }

        this.errors = [];
    }

    *checkedRows() {
        const lenColumnNames = this.columnNames.length;
        let joinableRowErrors = [];

        let rowCount = 0;
        const emptyCounts = new Array(lenColumnNames).fill(0);

        let row;
        while ((row = this.reader.nextRow()) !== null) {
            const lineNumber = this.reader.lineNum - 1;
            rowCount += 1;

            const lengthError = new CleanupError(
                lineNumber,
                row,
                `Expected ${lenColumnNames} columns, found ${row.length} columns`
            );

            if (this.fillShortRows) {
                if (row.length < lenColumnNames) {
                    row = row.concat(new Array(lenColumnNames - row.length).fill(this.fillvalue));
                }
            } else if (this.joinShortRows) {
                if (row.length >= lenColumnNames) {
                    joinableRowErrors = [];
                } else {
                    joinableRowErrors.push(lengthError);

                    if (joinableRowErrors.length > 1) {
                        while (joinableRowErrors.length) {
                            const fixedRow = joinRows(
                                joinableRowErrors.map((e) => e.row),
                                this.separator
                            );

                            if (fixedRow.length < lenColumnNames) break;

                            if (fixedRow.length === lenColumnNames) {
                                row = fixedRow;

                                if (this.lengthMismatch) {
                                    for (const fixed of joinableRowErrors) {
                                        const index = this.errors.indexOf(fixed);
                                        if (index !== -1) this.errors.splice(index, 1);
                                    }
                                }

                                joinableRowErrors = [];
                                break;
                            }

                            joinableRowErrors = joinableRowErrors.slice(1);
                        }
                    }
                }
            }

            if (this.lengthMismatch) {
                if (row.length !== lenColumnNames) this.errors.push(lengthError);
            }

            if (this.emptyColumns) {
                for (let i = 0; i < lenColumnNames; i++) {
                    if (i >= row.length || row[i] === '') emptyCounts[i] += 1;
                }
            }

            if (!this.omitErrorRows || row.length === lenColumnNames) {
                yield row;
            }
        }

        if (rowCount) {
            const emptyColumns = [];
            emptyCounts.forEach((count, i) => {
                if (count === rowCount) emptyColumns.push(i);
            });

            if (emptyColumns.length) {
                const offset = this.zeroBased ? 0 : 1;
                this.errors.push(
                    new CleanupError(
                        1,
                        new Array(lenColumnNames).fill(''),
                        `Empty columns named ${emptyColumns.map((i) => pyRepr(this.columnNames[i])).join(', ')}! ` +
                            `Try: csvcut -C ${emptyColumns.map((i) => String(i + offset)).join(',')}`
                    )
                );
            }
        }
    }
}

module.exports = { RowChecker, CleanupError, joinRows, normalizeSpace };
