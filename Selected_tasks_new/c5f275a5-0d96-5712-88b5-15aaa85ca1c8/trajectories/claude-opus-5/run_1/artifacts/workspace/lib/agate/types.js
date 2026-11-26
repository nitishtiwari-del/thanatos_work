'use strict';
// agate 1.14.2's data types.

const { Decimal, dec, InvalidOperation } = require('../py/decimal.js');
const { PyDate, PyDateTime, PyTime, PyTimeDelta, ZERO_DT } = require('../py/datetime.js');
const { strptime } = require('../py/strptime.js');
const { PyError, ValueError } = require('../py/errors.js');
const { Locale } = require('../babel.js');
const { pyFloat, PyFloat } = require('../py/float.js');
const { floatRepr } = require('../py/decimal.js');
const { Calendar } = require('./parsedatetime.js');
const isodate = require('./isodate.js');
const pytimeparse = require('./pytimeparse.js');

const DEFAULT_NULL_VALUES = ['', 'na', 'n/a', 'none', 'null', '.'];
const DEFAULT_TRUE_VALUES = ['yes', 'y', 'true', 't', '1'];
const DEFAULT_FALSE_VALUES = ['no', 'n', 'false', 'f', '0'];

const DEFAULT_CURRENCY_SYMBOLS = [
    '\u060b', '$', '\u0192', '\u17db', '\u00a5', '\u20a1', '\u20b1', '\u00a3', '\u20ac', '\u00a2',
    '\ufdfc', '\u20aa', '\u20a9', '\u20ad', '\u20ae', '\u20a6', '\u0e3f', '\u20a4', '\u20ab',
];

class CastError extends PyError {
    constructor(msg) {
        super(msg);
        this.pyName = 'CastError';
    }
}

// Python's str.strip(): removes whitespace from both ends.
const { isSpace } = require('../py/unicodedata.js');

function pyStrip(s, chars = null) {
    let start = 0;
    let end = s.length;
    const matches = (ch) => (chars === null ? isSpace(ch.codePointAt(0)) : chars.includes(ch));
    while (start < end && matches(s[start])) start += 1;
    while (end > start && matches(s[end - 1])) end -= 1;
    return s.slice(start, end);
}

class DataType {
    constructor({ nullValues = DEFAULT_NULL_VALUES } = {}) {
        this.nullValues = nullValues.map((v) => v.toLowerCase());
    }

    get name() {
        return this.constructor.typeName;
    }

    test(d) {
        try {
            this.cast(d);
        } catch (err) {
            if (err instanceof CastError) return false;
            throw err;
        }
        return true;
    }

    cast(d) {
        throw new Error('not implemented');
    }

    csvify(d) {
        if (d === null) return null;
        return pyValue(d);
    }

    jsonify(d) {
        if (d === null) return null;
        return pyValue(d);
    }
}

class Text extends DataType {
    constructor({ castNulls = true, ...options } = {}) {
        super(options);
        this.castNulls = castNulls;
    }

    cast(d) {
        if (d === null || d === undefined) return null;
        if (typeof d === 'string') {
            if (this.castNulls && this.nullValues.includes(pyStrip(d).toLowerCase())) return null;
            return d;
        }
        if (d instanceof Decimal) return d.toString();
        if (d instanceof PyFloat) return floatRepr(d.value);
        if (typeof d === 'boolean') return d ? 'True' : 'False';
        return String(d);
    }
}
Text.typeName = 'Text';

class Boolean extends DataType {
    constructor({ trueValues = DEFAULT_TRUE_VALUES, falseValues = DEFAULT_FALSE_VALUES, ...options } = {}) {
        super(options);
        this.trueValues = trueValues;
        this.falseValues = falseValues;
    }

    cast(d) {
        if (d === null || d === undefined) return null;
        if (typeof d === 'boolean') return d;
        if (d instanceof PyFloat) throw new CastError(`Can not convert value ${pyValue(d)} to bool.`);
        if (typeof d === 'number' || d instanceof Decimal) {
            const value = d instanceof Decimal ? d : dec(d);
            if (value.equals(dec(1))) return true;
            if (value.equals(dec(0))) return false;
        }
        if (typeof d === 'string') {
            const stripped = pyStrip(d.split(',').join(''));
            const lower = stripped.toLowerCase();
            if (this.nullValues.includes(lower)) return null;
            if (this.trueValues.includes(lower)) return true;
            if (this.falseValues.includes(lower)) return false;
        }
        throw new CastError(`Can not convert value ${pyValue(d)} to bool.`);
    }

    jsonify(d) {
        return d;
    }
}
Boolean.typeName = 'Boolean';

function pyValue(d) {
    if (d === null || d === undefined) return 'None';
    if (typeof d === 'boolean') return d ? 'True' : 'False';
    if (d instanceof PyFloat) return floatRepr(d.value);
    return String(d);
}

class NumberType extends DataType {
    constructor({
        locale = 'en_US',
        groupSymbol = null,
        decimalSymbol = null,
        currencySymbols = DEFAULT_CURRENCY_SYMBOLS,
        noLeadingZeroes = null,
        ...options
    } = {}) {
        super(options);
        this.locale = Locale.parse(locale);
        this.currencySymbols = currencySymbols;
        this.noLeadingZeroes = noLeadingZeroes;

        const numberSymbols = this.locale.numberSymbols.latn;
        this.groupSymbol = groupSymbol || numberSymbols.group || ',';
        this.decimalSymbol = decimalSymbol || numberSymbols.decimal || '.';
    }

    cast(d) {
        if (d instanceof Decimal || d === null || d === undefined) return d === undefined ? null : d;
        if (typeof d === 'boolean') return dec(d ? 1 : 0);
        // Python's Decimal(repr(float)) keeps the float's representation.
        if (d instanceof PyFloat) return dec(floatRepr(d.value));
        if (typeof d === 'number') return dec(d);
        if (typeof d !== 'string') {
            throw new CastError(`Can not parse value "${pyValue(d)}" as Decimal.`);
        }

        let value = pyStrip(d);

        if (this.nullValues.includes(value.toLowerCase())) return null;

        value = pyStrip(value, '%');

        let sign = 1;
        if (value.length > 0 && value[0] === '-') {
            value = value.slice(1);
            sign = -1;
        }

        for (const symbol of this.currencySymbols) {
            value = pyStrip(value, symbol);
        }

        value = value.split(this.groupSymbol).join('');
        value = value.split(this.decimalSymbol).join('.');

        if (this.noLeadingZeroes && value.length > 1 && value[0] === '0' && value[1] !== '.') {
            throw new CastError(`Can not parse value "${value}" as Decimal without leading zeroes`);
        }

        try {
            const parsed = dec(value);
            if (parsed.isNaN() || parsed.isInfinity()) {
                // Decimal() accepts these, and so does agate.
            }
            return sign === -1 ? parsed.mul(dec(-1)) : parsed.mul(dec(1));
        } catch (err) {
            if (!(err instanceof InvalidOperation)) throw err;
        }

        throw new CastError(`Can not parse value "${value}" as Decimal.`);
    }

    csvify(d) {
        return d;
    }

    jsonify(d) {
        if (d === null) return null;
        return pyFloat(d.toNumber());
    }
}
NumberType.typeName = 'Number';

class TimeDelta extends DataType {
    cast(d) {
        if (d instanceof PyTimeDelta || d === null || d === undefined) return d === undefined ? null : d;
        if (typeof d === 'string') {
            const value = pyStrip(d);
            if (this.nullValues.includes(value.toLowerCase())) return null;
            const seconds = pytimeparse.parse(value);
            if (seconds === null) throw new CastError(`Can not parse value "${value}" to as timedelta.`);
            return new PyTimeDelta({ seconds });
        }
        throw new CastError(`Can not parse value "${pyValue(d)}" as timedelta.`);
    }
}
TimeDelta.typeName = 'TimeDelta';

const calendar = new Calendar();

class DateType extends DataType {
    constructor({ dateFormat = null, locale = null, ...options } = {}) {
        super(options);
        this.dateFormat = dateFormat;
        this.locale = locale;
    }

    cast(d) {
        if (d instanceof PyDate && !(d instanceof PyDateTime)) return d;
        if (d === null || d === undefined) return null;

        let value;
        if (typeof d === 'string') {
            value = pyStrip(d);
            if (this.nullValues.includes(value.toLowerCase())) return null;
        } else {
            throw new CastError(`Can not parse value "${pyValue(d)}" as date.`);
        }

        if (this.dateFormat) {
            let dt;
            try {
                dt = strptime(value, this.dateFormat);
            } catch (err) {
                throw new CastError(`Value "${value}" does not match date format.`);
            }
            return dt.date();
        }

        let results;
        try {
            results = calendar.nlp(value, ZERO_DT);
        } catch (err) {
            throw new CastError(`Value "${value}" does not match date format.`);
        }
        if (results === null || results.length !== 1) {
            throw new CastError(`Value "${value}" does not match date format.`);
        }
        const [parsed, ctx, , , matchedText] = results[0];
        if (matchedText === value && ctx.hasDate && !ctx.hasTime) {
            return parsed.date();
        }

        throw new CastError(`Can not parse value "${value}" as date.`);
    }

    csvify(d) {
        if (d === null) return null;
        return d.isoformat();
    }

    jsonify(d) {
        return this.csvify(d);
    }
}
DateType.typeName = 'Date';

class DateTimeType extends DataType {
    constructor({ datetimeFormat = null, timezone = null, locale = null, ...options } = {}) {
        super(options);
        this.datetimeFormat = datetimeFormat;
        this.timezone = timezone;
        this.locale = locale;
        const now = new Date();
        this.sourceTime = new PyDateTime(now.getFullYear(), now.getMonth() + 1, now.getDate(), 0, 0, 0, 0);
    }

    cast(d) {
        if (d instanceof PyDateTime || d === null || d === undefined) return d === undefined ? null : d;
        if (d instanceof PyDate) return PyDateTime.combine(d, new PyTime(0, 0, 0));

        let value;
        if (typeof d === 'string') {
            value = pyStrip(d);
            if (this.nullValues.includes(value.toLowerCase())) return null;
        } else {
            throw new CastError(`Can not parse value "${pyValue(d)}" as datetime.`);
        }

        if (this.datetimeFormat) {
            try {
                return strptime(value, this.datetimeFormat);
            } catch (err) {
                throw new CastError(`Value "${value}" does not match date format.`);
            }
        }

        let matchedText = null;
        let results = null;
        try {
            results = calendar.nlp(value, this.sourceTime);
            if (results === null || results.length !== 1) throw new Error('no single match');
            matchedText = results[0][4];
        } catch (err) {
            matchedText = null;
        }

        if (matchedText !== null) {
            const [parsed, ctx] = calendar.parseDT(value, this.sourceTime);
            if (matchedText === value && ctx.hasDate && ctx.hasTime) return parsed;
            if (matchedText === value && ctx.hasDate && !ctx.hasTime) {
                return PyDateTime.combine(parsed.date(), new PyTime(0, 0, 0));
            }
        }

        try {
            return isodate.parseDatetime(value);
        } catch (err) {
            // fall through
        }

        throw new CastError(`Can not parse value "${value}" as datetime.`);
    }

    csvify(d) {
        if (d === null) return null;
        return d.isoformat();
    }

    jsonify(d) {
        return this.csvify(d);
    }
}
DateTimeType.typeName = 'DateTime';

class TypeTester {
    constructor({ force = {}, limit = null, types = null, nullValues = DEFAULT_NULL_VALUES } = {}) {
        this.force = force;
        this.limit = limit;
        if (types) {
            this.possibleTypes = types;
        } else {
            this.possibleTypes = [
                new Boolean({ nullValues }),
                new NumberType({ nullValues }),
                new TimeDelta({ nullValues }),
                new DateType({ nullValues }),
                new DateTimeType({ nullValues }),
                new Text({ nullValues }),
            ];
        }
    }

    run(rows, columnNames) {
        const numColumns = columnNames.length;
        const hypotheses = [];
        for (let i = 0; i < numColumns; i++) hypotheses.push(new Set(this.possibleTypes));

        let sampleRows = rows;
        if (this.limit) sampleRows = rows.slice(0, this.limit);
        else if (this.limit === 0) return new Array(numColumns).fill(new Text());

        for (const row of sampleRows) {
            for (let i = 0; i < numColumns; i++) {
                const h = hypotheses[i];
                if (h.size === 1) continue;
                for (const columnType of [...h]) {
                    if (row.length > i && !columnType.test(row[i])) h.delete(columnType);
                }
            }
        }

        const columnTypes = [];
        for (let i = 0; i < numColumns; i++) {
            const h = hypotheses[i];
            for (const t of this.possibleTypes) {
                if (h.has(t)) {
                    columnTypes.push(t);
                    break;
                }
            }
        }

        return columnTypes;
    }
}

module.exports = {
    DataType,
    Text,
    Boolean,
    Number: NumberType,
    TimeDelta,
    Date: DateType,
    DateTime: DateTimeType,
    TypeTester,
    CastError,
    DEFAULT_NULL_VALUES,
    DEFAULT_TRUE_VALUES,
    DEFAULT_FALSE_VALUES,
    pyStrip,
};
