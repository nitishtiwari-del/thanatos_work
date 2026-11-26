'use strict';
// agate's utility functions and the value ordering Python applies when sorting.

const { Decimal, dec, InvalidOperation } = require('../py/decimal.js');
const { PyDate, PyDateTime, PyTimeDelta } = require('../py/datetime.js');
const warnings = require('../py/warnings.js');

const SITE_PACKAGES = '/opt/csvkit-venv/lib/python3.11/site-packages';

// Locations CPython reports for agate's warnings.
const WARNING_LOCATIONS = {
    duplicateColumn: {
        file: `${SITE_PACKAGES}/agate/utils.py`,
        line: 288,
        source: 'warn_duplicate_column(new_value, final_value)',
    },
    unnamedColumn: {
        file: `${SITE_PACKAGES}/agate/utils.py`,
        line: 272,
        source: 'warn_unnamed_column(i, new_value)',
    },
    columnNamesNotSpecified: {
        file: `${SITE_PACKAGES}/agate/table/__init__.py`,
        line: 88,
        source: "warnings.warn('Column names not specified. \"%s\" will be used as names.' % str(self._column_names),",
    },
    // The warning is reported at the caller's line (stacklevel=2).
    columnNamesNotSpecifiedFromCSV: {
        file: `${SITE_PACKAGES}/agate/table/from_csv.py`,
        line: 104,
        source: 'return Table(rows, column_names, column_types, row_names=row_names)',
    },
    columnNamesNotSpecifiedFromObject: {
        file: `${SITE_PACKAGES}/agate/table/from_object.py`,
        line: 93,
        source: 'return Table(rows, column_names, row_names=row_names, column_types=column_types)',
    },
    sniffError: {
        file: `${SITE_PACKAGES}/agate/table/from_csv.py`,
        line: 83,
        source: "kwargs['dialect'] = csv.Sniffer().sniff(sample)",
    },
};

const LETTERS = 'abcdefghijklmnopqrstuvwxyz';

function letterName(index) {
    const count = LETTERS.length;
    return LETTERS[index % count].repeat(Math.floor(index / count) + 1);
}

class NullOrder {
    constructor() {
        this.isNullOrder = true;
    }
}

const NULL_ORDER = new NullOrder();

// Compares two values the way Python's comparison operators do.
function compareValues(a, b) {
    // Comparing a NaN raises, as Decimal's comparison operators do.
    if ((a instanceof Decimal && a.isNaN()) || (b instanceof Decimal && b.isNaN())) {
        throw new InvalidOperation();
    }
    if (a instanceof NullOrder || b instanceof NullOrder) {
        if (a instanceof NullOrder && b instanceof NullOrder) return 0;
        // NullOrder is greater than everything but other nulls.
        return a instanceof NullOrder ? 1 : -1;
    }
    if (typeof a === 'string' && typeof b === 'string') return compareStrings(a, b);
    if (a instanceof Decimal) return a.compare(b);
    if (a instanceof PyDateTime || a instanceof PyDate) return a.compare(b);
    if (a instanceof PyTimeDelta) return a.compare(b);
    if (typeof a === 'boolean' && typeof b === 'boolean') return a === b ? 0 : a ? 1 : -1;
    if (typeof a === 'number' && typeof b === 'number') return a < b ? -1 : a > b ? 1 : 0;
    if (Array.isArray(a) && Array.isArray(b)) return compareTuples(a, b);
    return 0;
}

// Python compares strings by code point.
function compareStrings(a, b) {
    const ai = [...a];
    const bi = [...b];
    const n = Math.min(ai.length, bi.length);
    for (let i = 0; i < n; i++) {
        const x = ai[i].codePointAt(0);
        const y = bi[i].codePointAt(0);
        if (x !== y) return x < y ? -1 : 1;
    }
    if (ai.length === bi.length) return 0;
    return ai.length < bi.length ? -1 : 1;
}

function compareTuples(a, b) {
    const n = Math.min(a.length, b.length);
    for (let i = 0; i < n; i++) {
        const c = compareValues(a[i], b[i]);
        if (c !== 0) return c;
    }
    return a.length - b.length;
}

function maxPrecision(values) {
    let maxWholePlaces = 1;
    let maxDecimalPlaces = 0;
    const precision = 28;

    for (const value of values) {
        if (value === null || value === undefined) continue;
        if (value.isNaN && (value.isNaN() || value.isInfinity())) continue;
        const normalized = value.normalize();
        const digits = normalized._int;
        const exponent = normalized._exp;

        const exponentPlaces = -exponent;
        const wholePlaces = digits.length - exponentPlaces;

        if (wholePlaces > maxWholePlaces) maxWholePlaces = wholePlaces;
        if (exponentPlaces > maxDecimalPlaces) maxDecimalPlaces = exponentPlaces;
    }

    if (maxWholePlaces + maxDecimalPlaces > precision) {
        maxDecimalPlaces = precision - maxWholePlaces;
    }

    return maxDecimalPlaces;
}

function makeNumberFormatter(decimalPlaces, addEllipsis = false, config = null) {
    const fraction = '0'.repeat(decimalPlaces);
    const ellipsis = addEllipsis ? (config ? config.getOption('number_truncation_chars') : '\u2026') : '';
    return `#,##0.${fraction}${ellipsis};-#,##0.${fraction}${ellipsis}`;
}

function deduplicate(values, { columnNames = false, separator = '_' } = {}) {
    const finalValues = [];

    values.forEach((value, i) => {
        let newValue;
        if (columnNames) {
            if (!value) {
                newValue = letterName(i);
                warnings.warn(
                    `Column ${i} has no name. Using "${newValue}".`,
                    'UnnamedColumnWarning',
                    WARNING_LOCATIONS.unnamedColumn
                );
            } else {
                newValue = value;
            }
        } else {
            newValue = value;
        }

        let finalValue = newValue;
        let duplicates = 0;

        while (finalValues.includes(finalValue)) {
            finalValue = newValue + separator + String(duplicates + 2);
            duplicates += 1;
        }

        if (columnNames && duplicates > 0) {
            warnings.warn(
                `Column name "${newValue}" already exists in Table. Column will be renamed to "${finalValue}".`,
                'DuplicateColumnWarning',
                WARNING_LOCATIONS.duplicateColumn
            );
        }

        finalValues.push(finalValue);
    });

    return finalValues;
}

// Python's repr() of a tuple of strings, as used in warnings and errors.
function reprTuple(values) {
    const { pyRepr } = require('../py/errors.js');
    if (values.length === 1) return `(${pyRepr(values[0])},)`;
    return '(' + values.map(pyRepr).join(', ') + ')';
}

module.exports = {
    letterName,
    NullOrder,
    NULL_ORDER,
    compareValues,
    compareStrings,
    compareTuples,
    maxPrecision,
    makeNumberFormatter,
    deduplicate,
    reprTuple,
    WARNING_LOCATIONS,
};
