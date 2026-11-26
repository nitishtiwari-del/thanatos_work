'use strict';
// A port of CPython's `csv` module (the `_csv` reader/writer state machines and
// the pure-Python `Sniffer`).

const { Decimal, floatRepr } = require('./decimal.js');
const { isAlnum } = require('./unicodedata.js');
const { PyError, TypeError_ } = require('./errors.js');

const QUOTE_MINIMAL = 0;
const QUOTE_ALL = 1;
const QUOTE_NONNUMERIC = 2;
const QUOTE_NONE = 3;

class CSVError extends PyError {
    constructor(msg) {
        super(msg);
        this.pyName = 'Error';
    }
}

let fieldSizeLimit = 131072;

function fieldSizeLimitGet() {
    return fieldSizeLimit;
}

function fieldSizeLimitSet(limit) {
    const old = fieldSizeLimit;
    fieldSizeLimit = limit;
    return old;
}

const DEFAULTS = {
    delimiter: ',',
    quotechar: '"',
    escapechar: null,
    doublequote: true,
    skipinitialspace: false,
    lineterminator: '\r\n',
    quoting: QUOTE_MINIMAL,
    strict: false,
};

function typeName(value) {
    if (value === null) return 'NoneType';
    if (typeof value === 'number') return Number.isInteger(value) ? 'int' : 'float';
    if (typeof value === 'boolean') return 'bool';
    if (typeof value === 'string') return 'str';
    return 'object';
}

function setChar(name, value, dflt) {
    if (value === undefined) return dflt;
    if (value === null) return null;
    if (typeof value !== 'string') {
        throw new TypeError_(`"${name}" must be string, not ${typeName(value)}`);
    }
    if ([...value].length !== 1) {
        throw new TypeError_(`"${name}" must be a 1-character string`);
    }
    return value;
}

class Dialect {
    constructor(options = {}) {
        const opts = { ...options };
        for (const key of Object.keys(opts)) {
            if (opts[key] === undefined) delete opts[key];
        }

        // A sniffed dialect can be passed as a base for the other options.
        const base = opts.dialect;
        delete opts.dialect;
        if (base) {
            for (const key of ['delimiter', 'quotechar', 'escapechar', 'doublequote', 'skipinitialspace',
                'lineterminator', 'quoting', 'strict']) {
                if (opts[key] === undefined && base[key] !== undefined) opts[key] = base[key];
            }
        }

        if (opts.delimiter !== undefined && opts.delimiter === null) {
            throw new TypeError_('"delimiter" must be string, not NoneType');
        }
        this.delimiter = setChar('delimiter', opts.delimiter, DEFAULTS.delimiter);
        if (this.delimiter === null) throw new TypeError_('"delimiter" must be string, not NoneType');

        this.escapechar = setChar('escapechar', opts.escapechar, DEFAULTS.escapechar);

        if (opts.lineterminator !== undefined) {
            if (typeof opts.lineterminator !== 'string') {
                throw new TypeError_('"lineterminator" must be a string');
            }
            this.lineterminator = opts.lineterminator;
        } else {
            this.lineterminator = DEFAULTS.lineterminator;
        }

        if (opts.quoting !== undefined) {
            if (typeof opts.quoting !== 'number' || !Number.isInteger(opts.quoting)) {
                throw new TypeError_('"quoting" must be an integer');
            }
            if (opts.quoting < 0 || opts.quoting > 3) {
                throw new TypeError_('bad "quoting" value');
            }
            this.quoting = opts.quoting;
        } else {
            this.quoting = DEFAULTS.quoting;
        }

        const quotecharGiven = opts.quotechar !== undefined;
        const quotingGiven = opts.quoting !== undefined;
        this.quotechar = setChar('quotechar', opts.quotechar, DEFAULTS.quotechar);
        if (this.quotechar === null && quotecharGiven && !quotingGiven) {
            this.quoting = QUOTE_NONE;
        }
        if (this.quotechar === null && this.quoting !== QUOTE_NONE) {
            throw new TypeError_('quotechar must be set if quoting enabled');
        }

        this.doublequote = opts.doublequote === undefined ? DEFAULTS.doublequote : Boolean(opts.doublequote);
        this.skipinitialspace =
            opts.skipinitialspace === undefined ? DEFAULTS.skipinitialspace : Boolean(opts.skipinitialspace);
        this.strict = opts.strict === undefined ? DEFAULTS.strict : Boolean(opts.strict);
    }
}

// The end of a line chunk, which the state machine treats as a record
// separator; it is distinct from a NUL character in the data.
const EOL = Symbol('EOL');

const START_RECORD = 0;
const START_FIELD = 1;
const ESCAPED_CHAR = 2;
const IN_FIELD = 3;
const IN_QUOTED_FIELD = 4;
const ESCAPE_IN_QUOTED_FIELD = 5;
const QUOTE_IN_QUOTED_FIELD = 6;
const EAT_CRNL = 7;
const AFTER_ESCAPED_CRNL = 8;

class Reader {
    // `lines` is an iterator over strings, each normally ending in '\n'.
    constructor(lines, options = {}) {
        this.dialect = options instanceof Dialect ? options : new Dialect(options);
        this.lines = lines[Symbol.iterator] ? lines[Symbol.iterator]() : lines;
        this.lineNum = 0;
        this.state = START_RECORD;
        this.fields = [];
        this.field = '';
        this.numericField = false;
    }

    [Symbol.iterator]() {
        return {
            next: () => {
                const row = this.nextRow();
                if (row === null) return { done: true, value: undefined };
                return { done: false, value: row };
            },
            [Symbol.iterator]() {
                return this;
            },
        };
    }

    _addChar(c) {
        if (this.field.length >= fieldSizeLimit) {
            throw new CSVError(`field larger than field limit (${fieldSizeLimit})`);
        }
        this.field += c;
    }

    _saveField() {
        let field = this.field;
        this.field = '';
        if (this.numericField) {
            this.numericField = false;
            const value = Number(field);
            if (Number.isNaN(value) && field.trim().toLowerCase() !== 'nan') {
                throw new PyError(`could not convert string to float: '${field}'`, 'ValueError');
            }
            this.fields.push(value);
            return;
        }
        this.fields.push(field);
    }

    // Returns the next row, or null at the end of the input.
    nextRow() {
        this.fields = [];
        this.field = '';
        this.state = START_RECORD;

        for (;;) {
            const item = this.lines.next();
            if (item.done) {
                if (this.field.length !== 0 || this.state === IN_QUOTED_FIELD) {
                    if (this.dialect.strict) throw new CSVError('unexpected end of data');
                    this._saveField();
                    return this.fields;
                }
                return null;
            }
            const line = item.value;
            if (typeof line !== 'string') {
                throw new CSVError(
                    'iterator should return strings, not ' + typeName(line) + ' (the file should be opened in text mode)'
                );
            }
            this.lineNum += 1;

            for (const ch of line) {
                this._processChar(ch);
            }
            this._processChar(EOL);

            if (this.state === START_RECORD) break;
        }

        return this.fields;
    }

    _processChar(c) {
        const d = this.dialect;
        const isEol = c === EOL || c === '\n' || c === '\r';

        switch (this.state) {
            case START_RECORD:
                if (c === EOL) return;
                if (c === '\n' || c === '\r') {
                    this.state = EAT_CRNL;
                    return;
                }
                this.state = START_FIELD;
            // fallthrough
            case START_FIELD:
                if (isEol) {
                    this._saveField();
                    this.state = c === EOL ? START_RECORD : EAT_CRNL;
                } else if (c === d.quotechar && d.quoting !== QUOTE_NONE) {
                    this.state = IN_QUOTED_FIELD;
                } else if (c === d.escapechar) {
                    this.state = ESCAPED_CHAR;
                } else if (c === ' ' && d.skipinitialspace) {
                    // skip
                } else if (c === d.delimiter) {
                    this._saveField();
                } else {
                    if (d.quoting === QUOTE_NONNUMERIC) this.numericField = true;
                    this._addChar(c);
                    this.state = IN_FIELD;
                }
                return;

            case ESCAPED_CHAR:
                if (c === '\n' || c === '\r') {
                    this._addChar(c);
                    this.state = AFTER_ESCAPED_CRNL;
                    return;
                }
                if (c === EOL) c = '\n';
                this._addChar(c);
                this.state = IN_FIELD;
                return;

            case AFTER_ESCAPED_CRNL:
                if (c === EOL) return;
                this.state = IN_FIELD;
                this._processChar(c);
                return;

            case IN_FIELD:
                if (isEol) {
                    this._saveField();
                    this.state = c === EOL ? START_RECORD : EAT_CRNL;
                } else if (c === d.escapechar) {
                    this.state = ESCAPED_CHAR;
                } else if (c === d.delimiter) {
                    this._saveField();
                    this.state = START_FIELD;
                } else {
                    this._addChar(c);
                }
                return;

            case IN_QUOTED_FIELD:
                if (c === EOL) {
                    // end of line inside a quoted field: keep going
                } else if (c === d.escapechar) {
                    this.state = ESCAPE_IN_QUOTED_FIELD;
                } else if (c === d.quotechar && d.quoting !== QUOTE_NONE) {
                    this.state = d.doublequote ? QUOTE_IN_QUOTED_FIELD : IN_FIELD;
                } else {
                    this._addChar(c);
                }
                return;

            case ESCAPE_IN_QUOTED_FIELD:
                if (c === EOL) c = '\n';
                this._addChar(c);
                this.state = IN_QUOTED_FIELD;
                return;

            case QUOTE_IN_QUOTED_FIELD:
                if (d.quoting !== QUOTE_NONE && c === d.quotechar) {
                    this._addChar(c);
                    this.state = IN_QUOTED_FIELD;
                } else if (c === d.delimiter) {
                    this._saveField();
                    this.state = START_FIELD;
                } else if (isEol) {
                    this._saveField();
                    this.state = c === EOL ? START_RECORD : EAT_CRNL;
                } else if (!d.strict) {
                    this._addChar(c);
                    this.state = IN_FIELD;
                } else {
                    throw new CSVError(`'${d.delimiter}' expected after '${d.quotechar}'`);
                }
                return;

            case EAT_CRNL:
                if (c === '\n' || c === '\r') return;
                if (c === EOL) {
                    this.state = START_RECORD;
                    return;
                }
                throw new CSVError(
                    'new-line character seen in unquoted field - do you need to open the file in universal-newline mode?'
                );

            default:
                throw new Error('unreachable csv reader state');
        }
    }
}

class Writer {
    constructor(output, options = {}) {
        this.dialect = options instanceof Dialect ? options : new Dialect(options);
        this.output = output;
    }

    _appendField(record, field, quoted, copyPhase) {
        const d = this.dialect;
        let out = '';

        if (record.numFields > 0) out += d.delimiter;
        if (copyPhase && quoted.value) out += d.quotechar;

        if (field !== null) {
            for (const c of field) {
                let wantEscape = false;
                if (
                    c === d.delimiter ||
                    (d.escapechar !== null && c === d.escapechar) ||
                    (d.quotechar !== null && c === d.quotechar) ||
                    d.lineterminator.includes(c)
                ) {
                    if (d.quoting === QUOTE_NONE) {
                        wantEscape = true;
                    } else {
                        if (c === d.quotechar) {
                            if (d.doublequote) {
                                if (copyPhase) out += d.quotechar;
                            } else {
                                wantEscape = true;
                            }
                        } else if (d.escapechar !== null && c === d.escapechar) {
                            wantEscape = true;
                        }
                        if (!wantEscape) quoted.value = true;
                    }
                    if (wantEscape) {
                        if (d.escapechar === null) {
                            throw new CSVError('need to escape, but no escapechar set');
                        }
                        if (copyPhase) out += d.escapechar;
                    }
                }
                if (copyPhase) out += c;
            }
        }

        if (quoted.value && copyPhase) out += d.quotechar;

        if (copyPhase) record.text += out;
        record.numFields += 1;
    }

    writerow(row) {
        const d = this.dialect;
        const record = { text: '', numFields: 0 };
        const fields = [];

        for (const field of row) {
            let quoted;
            switch (d.quoting) {
                case QUOTE_NONNUMERIC:
                    quoted = !isNumberLike(field);
                    break;
                case QUOTE_ALL:
                    quoted = true;
                    break;
                default:
                    quoted = false;
                    break;
            }
            fields.push({ value: toWritableString(field), quoted: { value: quoted } });
        }

        // Dry run: determines whether fields need quoting.
        let probe = { text: '', numFields: 0 };
        for (const f of fields) {
            this._appendField(probe, f.value, f.quoted, false);
        }

        for (const f of fields) {
            this._appendField(record, f.value, f.quoted, true);
        }

        if (fields.length > 0 && record.text === '') {
            if (d.quoting === QUOTE_NONE) {
                throw new CSVError('single empty field record must be quoted');
            }
            record.text = d.quotechar + d.quotechar;
        }

        this.output.write(record.text + d.lineterminator);
        return record.text.length + d.lineterminator.length;
    }

    writerows(rows) {
        for (const row of rows) this.writerow(row);
    }
}

function isNumberLike(field) {
    return typeof field === 'number' || typeof field === 'bigint' || field instanceof Decimal;
}

function toWritableString(field) {
    if (field === null || field === undefined) return null;
    if (typeof field === 'string') return field;
    if (typeof field === 'number') {
        if (Number.isInteger(field)) return String(field);
        return floatRepr(field);
    }
    if (typeof field === 'boolean') return field ? 'True' : 'False';
    return String(field);
}

// ---------------------------------------------------------------------------
// Sniffer

const PREFERRED = [',', '\t', ';', ' ', ':'];

function isWordChar(ch) {
    const cp = ch.codePointAt(0);
    return ch === '_' || isAlnum(cp);
}

function scanBody(data, start, quote) {
    // Possessive body scan: (?:(?P=quote){2}|(?!(?P=quote)).)*+
    let i = start;
    for (;;) {
        if (data[i] === quote && data[i + 1] === quote) {
            i += 2;
        } else if (i < data.length && data[i] !== quote) {
            i += 1;
        } else {
            return i;
        }
    }
}

function findQuoteDelimMatches(data, patternIndex) {
    const matches = [];
    let i = 0;
    const atLineStart = (pos) => pos === 0 || data[pos - 1] === '\n';

    while (i <= data.length) {
        let m = null;
        if (patternIndex === 0) {
            // (?P<delim>[^\w\n"'])(?P<space> ?)(?P<quote>["'])BODY(?P=quote)(?P=delim)
            const delim = data[i];
            if (delim !== undefined && delim !== '\n' && delim !== '"' && delim !== "'" && !isWordChar(delim)) {
                let j = i + 1;
                let space = '';
                if (data[j] === ' ') {
                    space = ' ';
                    j += 1;
                }
                const quote = data[j];
                if (quote === '"' || quote === "'") {
                    const end = scanBody(data, j + 1, quote);
                    if (data[end] === quote && data[end + 1] === delim) {
                        m = { groups: { delim, space, quote }, end: end + 2 };
                    }
                }
            }
        } else if (patternIndex === 1) {
            // (?:^|\n)(?P<quote>["'])BODY(?P=quote)(?P<delim>[^\w\n"'])(?P<space> ?)
            const starts = [];
            if (atLineStart(i)) starts.push(i);
            if (data[i] === '\n') starts.push(i + 1);
            for (const s of starts) {
                const quote = data[s];
                if (quote !== '"' && quote !== "'") continue;
                const end = scanBody(data, s + 1, quote);
                if (data[end] !== quote) continue;
                const delim = data[end + 1];
                if (delim === undefined || delim === '\n' || delim === '"' || delim === "'" || isWordChar(delim)) {
                    continue;
                }
                let j = end + 2;
                let space = '';
                if (data[j] === ' ') {
                    space = ' ';
                    j += 1;
                }
                m = { groups: { quote, delim, space }, end: j };
                break;
            }
        } else if (patternIndex === 2) {
            // (?P<delim>[^\w\n"'])(?P<space> ?)(?P<quote>["'])BODY(?P=quote)(?:$|\n)
            const delim = data[i];
            if (delim !== undefined && delim !== '\n' && delim !== '"' && delim !== "'" && !isWordChar(delim)) {
                let j = i + 1;
                let space = '';
                if (data[j] === ' ') {
                    space = ' ';
                    j += 1;
                }
                const quote = data[j];
                if (quote === '"' || quote === "'") {
                    const end = scanBody(data, j + 1, quote);
                    if (data[end] === quote) {
                        const p = end + 1;
                        if (p === data.length || data[p] === '\n') {
                            m = { groups: { delim, space, quote }, end: p };
                        }
                    }
                }
            }
        } else {
            // (?:^|\n)(?P<quote>["'])BODY(?P=quote)(?:$|\n)
            const starts = [];
            if (atLineStart(i)) starts.push(i);
            if (data[i] === '\n') starts.push(i + 1);
            for (const s of starts) {
                const quote = data[s];
                if (quote !== '"' && quote !== "'") continue;
                const end = scanBody(data, s + 1, quote);
                if (data[end] !== quote) continue;
                const p = end + 1;
                if (p === data.length || data[p] === '\n') {
                    m = { groups: { quote }, end: p };
                    break;
                }
            }
        }

        if (m) {
            matches.push(m.groups);
            i = m.end > i ? m.end : i + 1;
        } else {
            i += 1;
        }
    }

    return matches;
}

function hasDoubledQuote(data, delim, quotechar) {
    const space = delim !== ' ';
    let i = 0;
    while (i <= data.length) {
        let matched = false;
        if ((i > 0 && data[i - 1] === delim) || i === 0 || data[i - 1] === '\n') {
            let p = i;
            if (space) {
                while (data[p] === ' ') p += 1;
            }
            if (data[p] === quotechar) {
                p += 1;
                const bodyStart = p;
                for (;;) {
                    if (data[p] === quotechar && data[p + 1] === quotechar) {
                        p += 2;
                    } else if (p < data.length && data[p] !== quotechar) {
                        while (p < data.length && data[p] !== quotechar) p += 1;
                    } else {
                        break;
                    }
                }
                const body = data.slice(bodyStart, p);
                if (data[p] === quotechar) {
                    p += 1;
                    let ok = false;
                    let end = p;
                    if (data[p] === delim) {
                        ok = true;
                        end = p + 1;
                    } else if (p === data.length || data[p] === '\n') {
                        ok = true;
                        end = p;
                    }
                    if (ok) {
                        if (body.includes(quotechar + quotechar)) return true;
                        matched = true;
                        i = end > i ? end : i + 1;
                    }
                }
            }
        }
        if (!matched) i += 1;
    }
    return false;
}

function maxByValue(map) {
    let bestKey;
    let bestValue;
    for (const [k, v] of map) {
        if (bestValue === undefined || v > bestValue) {
            bestKey = k;
            bestValue = v;
        }
    }
    return bestKey;
}

function countOccurrences(s, sub) {
    if (sub === '') return s.length + 1;
    let count = 0;
    let pos = 0;
    for (;;) {
        const i = s.indexOf(sub, pos);
        if (i === -1) return count;
        count += 1;
        pos = i + sub.length;
    }
}

class Sniffer {
    constructor() {
        this.preferred = PREFERRED.slice();
    }

    sniff(sample, delimiters = null) {
        sample = sample.split('\r\n').join('\n').split('\r').join('\n');

        let [quotechar, doublequote, delimiter, skipinitialspace] = this._guessQuoteAndDelimiter(sample, delimiters);
        if (!delimiter) {
            [delimiter, skipinitialspace] = this._guessDelimiter(sample, delimiters);
        }

        if (!delimiter) throw new CSVError('Could not determine delimiter');

        return new Dialect({
            lineterminator: '\r\n',
            quoting: QUOTE_MINIMAL,
            doublequote,
            delimiter,
            quotechar: quotechar || '"',
            skipinitialspace: Boolean(skipinitialspace),
        });
    }

    _guessQuoteAndDelimiter(data, delimiters) {
        let matches = [];
        let patternIndex = -1;
        for (let p = 0; p < 4; p++) {
            matches = findQuoteDelimMatches(data, p);
            if (matches.length) {
                patternIndex = p;
                break;
            }
        }

        if (!matches.length) return ['', false, null, 0];

        const quotes = new Map();
        const delims = new Map();
        let spaces = 0;

        for (const m of matches) {
            if (m.quote) quotes.set(m.quote, (quotes.get(m.quote) || 0) + 1);
            if (!('delim' in m)) continue;
            const key = m.delim;
            if (key && (delimiters === null || delimiters.includes(key))) {
                delims.set(key, (delims.get(key) || 0) + 1);
            }
            if (!('space' in m)) continue;
            if (m.space) spaces += 1;
        }

        const quotechar = maxByValue(quotes);

        let delim;
        let skipinitialspace;
        if (delims.size) {
            delim = maxByValue(delims);
            skipinitialspace = delims.get(delim) === spaces ? 1 : 0;
            if (delim === '\n') delim = '';
        } else {
            delim = '';
            skipinitialspace = 0;
        }

        let doublequote = false;
        if (delim) {
            doublequote = hasDoubledQuote(data, delim, quotechar);
        }

        return [quotechar, doublequote, delim, skipinitialspace];
    }

    _guessDelimiter(data, delimiters) {
        const lines = data.split('\n').filter((line) => line !== '');

        const ascii = [];
        for (let c = 0; c < 127; c++) ascii.push(String.fromCharCode(c));

        const chunkLength = Math.min(10, lines.length);
        let iteration = 0;
        const charFrequency = new Map();
        const modes = new Map();
        const delims = new Map();
        let start = 0;
        let end = chunkLength;

        while (start < lines.length) {
            iteration += 1;
            for (const line of lines.slice(start, end)) {
                for (const char of ascii) {
                    let metaFrequency = charFrequency.get(char);
                    if (metaFrequency === undefined) {
                        metaFrequency = new Map();
                        charFrequency.set(char, metaFrequency);
                    }
                    const freq = countOccurrences(line, char);
                    metaFrequency.set(freq, (metaFrequency.get(freq) || 0) + 1);
                }
            }

            for (const char of charFrequency.keys()) {
                const items = [...charFrequency.get(char).entries()];
                if (items.length === 1 && items[0][0] === 0) continue;
                if (items.length > 1) {
                    let best = items[0];
                    for (const item of items) {
                        if (item[1] > best[1]) best = item;
                    }
                    const rest = items.filter((item) => item !== best);
                    let sum = 0;
                    for (const item of rest) sum += item[1];
                    modes.set(char, [best[0], best[1] - sum]);
                } else {
                    modes.set(char, items[0]);
                }
            }

            const total = Math.min(chunkLength * iteration, lines.length);
            let consistency = 1.0;
            const threshold = 0.9;
            while (delims.size === 0 && consistency >= threshold) {
                for (const [k, v] of modes) {
                    if (v[0] > 0 && v[1] > 0) {
                        if (v[1] / total >= consistency && (delimiters === null || delimiters.includes(k))) {
                            delims.set(k, v);
                        }
                    }
                }
                consistency -= 0.01;
            }

            if (delims.size === 1) {
                const delim = [...delims.keys()][0];
                const skipinitialspace = countOccurrences(lines[0], delim) === countOccurrences(lines[0], delim + ' ');
                return [delim, skipinitialspace ? 1 : 0];
            }

            start = end;
            end += chunkLength;
        }

        if (delims.size === 0) return ['', 0];

        if (delims.size > 1) {
            for (const d of this.preferred) {
                if (delims.has(d)) {
                    const skipinitialspace = countOccurrences(lines[0], d) === countOccurrences(lines[0], d + ' ');
                    return [d, skipinitialspace ? 1 : 0];
                }
            }
        }

        // Pick the character that dominates: sorted() on (value, key) tuples.
        const items = [...delims.entries()].map(([k, v]) => [v, k]);
        items.sort((a, b) => {
            if (a[0][0] !== b[0][0]) return a[0][0] - b[0][0];
            if (a[0][1] !== b[0][1]) return a[0][1] - b[0][1];
            return a[1] < b[1] ? -1 : a[1] > b[1] ? 1 : 0;
        });
        const delim = items[items.length - 1][1];
        const skipinitialspace = countOccurrences(lines[0], delim) === countOccurrences(lines[0], delim + ' ');
        return [delim, skipinitialspace ? 1 : 0];
    }
}

module.exports = {
    QUOTE_MINIMAL,
    QUOTE_ALL,
    QUOTE_NONNUMERIC,
    QUOTE_NONE,
    CSVError,
    Dialect,
    Reader,
    Writer,
    Sniffer,
    fieldSizeLimit: fieldSizeLimitGet,
    setFieldSizeLimit: fieldSizeLimitSet,
};
