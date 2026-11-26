// Port of Python 3.11's csv module: reader, writer, sniffer and dialects,
// reproducing the semantics of CPython's Modules/_csv.c.

export const QUOTE_MINIMAL = 0;
export const QUOTE_ALL = 1;
export const QUOTE_NONNUMERIC = 2;
export const QUOTE_NONE = 3;

export class Error_ extends Error {
  constructor(msg) {
    super(msg);
    this.name = '_csv.Error';
  }
}

let _field_size_limit = 131072;
export function field_size_limit(limit) {
  if (limit === undefined) return _field_size_limit;
  if (typeof limit !== 'number' || !Number.isInteger(limit) || limit < 0) {
    throw new Error_(`field_size_limit must be a positive integer, got ${limit}`);
  }
  const old = _field_size_limit;
  _field_size_limit = limit;
  return old;
}

// ---------------------------------------------------------------------------
// Dialects

function validateDialect(dialect) {
  const checkChar = (name, value, allowNone) => {
    if (value === null) {
      if (allowNone) return null;
      throw new TypeError(`"${name}" must be string, not NoneType`);
    }
    if (typeof value !== 'string') {
      throw new TypeError(`"${name}" must be string, not ${typeNameOf(value)}`);
    }
    if (value.length !== 1) {
      throw new TypeError(`"${name}" must be a 1-character string`);
    }
    return value;
  };

  dialect.delimiter = checkChar('delimiter', dialect.delimiter, false);
  dialect.quotechar = checkChar('quotechar', dialect.quotechar, true);
  dialect.escapechar = checkChar('escapechar', dialect.escapechar, true);

  const lt = dialect.lineterminator;
  if (typeof lt !== 'string') {
    throw new TypeError(`"lineterminator" must be a string`);
  }
  if (lt.length === 0) {
    throw new Error_('lineterminator must be set');
  }

  dialect.skipinitialspace = dialect.skipinitialspace ? true : false;
  dialect.doublequote = dialect.doublequote ? true : false;
  dialect.strict = dialect.strict ? true : false;

  const q = dialect.quoting;
  if (typeof q === 'number' && Number.isInteger(q)) {
    if (q < QUOTE_MINIMAL || q > QUOTE_NONE) {
      throw new TypeError(`bad "quoting" value`);
    }
  } else if (typeof q === 'boolean') {
    dialect.quoting = q ? QUOTE_ALL : QUOTE_MINIMAL;
  } else {
    throw new TypeError(`"quoting" must be an integer`);
  }
}

function typeNameOf(v) {
  if (v === null) return 'NoneType';
  const t = typeof v;
  if (t === 'string') return 'str';
  if (t === 'number') return Number.isInteger(v) ? 'int' : 'float';
  if (t === 'boolean') return 'bool';
  if (v && v.__name__) return v.__name__;
  return t;
}

export class Dialect {
  constructor(opts = {}) {
    this._name = opts._name || '';
    this.delimiter = opts.delimiter !== undefined ? opts.delimiter : null;
    this.quotechar = opts.quotechar !== undefined ? opts.quotechar : null;
    this.escapechar = opts.escapechar !== undefined ? opts.escapechar : null;
    this.doublequote = opts.doublequote !== undefined ? opts.doublequote : null;
    this.skipinitialspace = opts.skipinitialspace !== undefined ? opts.skipinitialspace : null;
    this.lineterminator = opts.lineterminator !== undefined ? opts.lineterminator : null;
    this.quoting = opts.quoting !== undefined ? opts.quoting : null;
    this.strict = opts.strict !== undefined ? opts.strict : null;
    validateDialect(this);
  }
}

export const excel = new Dialect({
  delimiter: ',',
  quotechar: '"',
  doublequote: true,
  skipinitialspace: false,
  lineterminator: '\r\n',
  quoting: QUOTE_MINIMAL,
});

export const excel_tab = new Dialect(
  Object.assign({}, excel, { delimiter: '\t', _name: 'excel-tab' })
);

const _dialects = { excel, 'excel-tab': excel_tab };
export function register_dialect(name, dialect) {
  _dialects[name] = dialect;
}
export function get_dialect(name) {
  if (!(name in _dialects)) {
    throw new Error_('unknown dialect');
  }
  return _dialects[name];
}
export function list_dialects() {
  return Object.keys(_dialects);
}

export function makeDialect(dialect, fmtparams) {
  const base = dialect instanceof Dialect ? dialect : get_dialect(dialect);
  const d = Object.assign({}, base);
  for (const [k, v] of Object.entries(fmtparams || {})) {
    if (!(k in d) && k !== '_name') {
      throw new TypeError(`${k} is an invalid keyword argument for csv dialect`);
    }
    d[k] = v;
  }
  return new Dialect(d);
}

// ---------------------------------------------------------------------------
// Helpers for Python semantics

// Length in code points (Python str length).
export function pyLen(s) {
  if (s === null || s === undefined) return 0;
  let n = 0;
  for (const _ of s) n++;
  return n;
}

// Python's re \w (Unicode): alphanumeric or underscore.
const WORD_RE = /[\p{L}\p{Nd}\p{Nl}\p{No}_]/u;
export function isWordChar(c) {
  return WORD_RE.test(c);
}

// ---------------------------------------------------------------------------
// Reader

const START_RECORD = 0;
const START_FIELD = 1;
const ESCAPED_CHAR = 2;
const IN_FIELD = 3;
const IN_QUOTED_FIELD = 4;
const ESCAPE_IN_QUOTED_FIELD = 5;
const QUOTE_IN_QUOTED_FIELD = 6;

// The end-of-line marker CPython feeds after each line's characters.
const EOL = Symbol('eol');

export class Reader {
  constructor(iterable, dialect = 'excel', fmtparams = {}) {
    this.dialect = makeDialect(dialect, fmtparams);
    this._iter = iterable[Symbol.iterator] ? iterable[Symbol.iterator]() : iterable;
    // When quoting is QUOTE_NONE the quotechar has no special meaning.
    this._quotechar =
      this.dialect.quoting === QUOTE_NONE || this.dialect.quotechar === null
        ? null
        : this.dialect.quotechar;
    this._state = START_RECORD;
    this._fields = [];
    this._field = '';
    this._fieldLen = 0;
    this.line_num = 0;
    this._eof = false;
  }

  _saveField() {
    this._fields.push(this._field);
    this._field = '';
    this._fieldLen = 0;
  }

  _addChar(c) {
    if (this._fieldLen >= _field_size_limit) {
      throw new Error_(`field larger than field limit (${_field_size_limit})`);
    }
    this._field += c;
    this._fieldLen++;
  }

  /**
   * Process one character. `c` is a code point string, or the EOL symbol fed
   * after each line's characters. `lineArr`/`restIdx` give the remainder of
   * the line, used to detect a new-line character embedded mid-line.
   * Returns true to continue processing this line, false when the record is
   * complete.
   */
  _processChar(c, lineArr, restIdx) {
    const d = this.dialect;
    switch (this._state) {
      case START_RECORD:
        if (c === EOL || c === '\n' || c === '\r') {
          if (c !== EOL && !restOnlyTerminators(lineArr, restIdx)) {
            throw new Error_(
              'new-line character seen in unquoted field - do you need to open the file in universal-newline mode?'
            );
          }
          // empty line - return []
          return false;
        }
        this._state = START_FIELD;
        return this._processChar(c, lineArr, restIdx);
      case START_FIELD:
        if (c === EOL || c === '\n' || c === '\r') {
          if (c !== EOL && !restOnlyTerminators(lineArr, restIdx)) {
            throw new Error_(
              'new-line character seen in unquoted field - do you need to open the file in universal-newline mode?'
            );
          }
          this._saveField();
          this._state = START_RECORD;
          return false;
        }
        if (this._quotechar !== null && c === this._quotechar) {
          this._state = IN_QUOTED_FIELD;
          return true;
        }
        if (d.escapechar !== null && c === d.escapechar) {
          this._state = ESCAPED_CHAR;
          return true;
        }
        if (c === d.delimiter) {
          this._saveField();
          return true;
        }
        this._addChar(c);
        this._state = IN_FIELD;
        return true;
      case ESCAPED_CHAR:
        if (c === EOL) {
          // The escaped character is the line terminator itself.
          this._addChar('\n');
          this._state = IN_FIELD;
          return true;
        }
        this._addChar(c);
        this._state = IN_FIELD;
        return true;
      case IN_FIELD:
        if (c === EOL || c === '\n' || c === '\r') {
          if (c !== EOL && !restOnlyTerminators(lineArr, restIdx)) {
            throw new Error_(
              'new-line character seen in unquoted field - do you need to open the file in universal-newline mode?'
            );
          }
          this._saveField();
          this._state = START_RECORD;
          return false;
        }
        if (d.escapechar !== null && c === d.escapechar) {
          this._state = ESCAPED_CHAR;
          return true;
        }
        if (c === d.delimiter) {
          this._saveField();
          this._state = START_FIELD;
          return true;
        }
        this._addChar(c);
        return true;
      case IN_QUOTED_FIELD:
        if (c === EOL) {
          // Multiline quoted field: keep reading.
          return true;
        }
        if (d.escapechar !== null && c === d.escapechar) {
          this._state = ESCAPE_IN_QUOTED_FIELD;
          return true;
        }
        if (this._quotechar !== null && c === this._quotechar) {
          if (d.doublequote) {
            this._state = QUOTE_IN_QUOTED_FIELD;
          } else {
            // The field is *not* saved; it continues accumulating.
            this._state = IN_FIELD;
          }
          return true;
        }
        this._addChar(c);
        return true;
      case ESCAPE_IN_QUOTED_FIELD:
        if (c === EOL) {
          this._addChar('\n');
          this._state = IN_QUOTED_FIELD;
          return true;
        }
        this._addChar(c);
        this._state = IN_QUOTED_FIELD;
        return true;
      case QUOTE_IN_QUOTED_FIELD:
        if (this._quotechar !== null && c === this._quotechar) {
          this._addChar(c);
          this._state = IN_QUOTED_FIELD;
          return true;
        }
        if (c === d.delimiter) {
          this._saveField();
          this._state = START_FIELD;
          return true;
        }
        if (c === EOL || c === '\n' || c === '\r') {
          if (c !== EOL && !restOnlyTerminators(lineArr, restIdx)) {
            throw new Error_(
              'new-line character seen in unquoted field - do you need to open the file in universal-newline mode?'
            );
          }
          this._saveField();
          this._state = START_RECORD;
          return false;
        }
        if (!d.strict) {
          this._addChar(c);
          this._state = IN_FIELD;
          return true;
        }
        throw new Error_(`'${d.delimiter}' expected after '${d.quotechar}'`);
      default:
        return true;
    }
  }

  next() {
    if (this._eof) {
      return { done: true };
    }
    for (;;) {
      const res = this._iter.next();
      if (res.done) {
        // End of input.
        if (this._fieldLen !== 0 || this._state !== START_RECORD) {
          if (this.dialect.strict) {
            throw new Error_('unexpected end of data');
          }
          this._saveField();
          this._state = START_RECORD;
          this._eof = true;
          const rec = this._fields;
          this._fields = [];
          return { done: false, value: rec };
        }
        this._eof = true;
        return { done: true };
      }
      this.line_num++;
      const line = res.value;
      const chars = Array.from(line);
      let i = 0;
      let cont = true;
      while (i < chars.length && cont) {
        const c = chars[i];
        // skipinitialspace: skip spaces at the start of a field (including the
        // start of the line).
        if (
          this.dialect.skipinitialspace &&
          (this._state === START_FIELD || this._state === START_RECORD) &&
          c === ' '
        ) {
          i++;
          continue;
        }
        cont = this._processChar(c, chars, i + 1);
        i++;
      }
      if (cont) {
        this._processChar(EOL, chars, chars.length);
      }
      if (this._state === START_RECORD) {
        const rec = this._fields;
        this._fields = [];
        return { done: false, value: rec };
      }
      // Otherwise the record continues on the next line.
    }
  }

  [Symbol.iterator]() {
    return this;
  }

  *rows() {
    for (;;) {
      const res = this.next();
      if (res.done) return;
      yield res.value;
    }
  }
}

function restOnlyTerminators(lineArr, from) {
  for (let i = from; i < lineArr.length; i++) {
    const c = lineArr[i];
    if (c !== '\r' && c !== '\n') return false;
  }
  return true;
}

export function reader(iterable, dialect = 'excel', fmtparams = {}) {
  return new Reader(iterable, dialect, fmtparams);
}

// ---------------------------------------------------------------------------
// Writer

// "Numeric" for QUOTE_NONNUMERIC: CPython uses PyNumber_Check semantics, so
// Decimal and bool are numeric; dates and strings are not.
export function isNumericValue(v) {
  if (typeof v === 'number') return true;
  if (typeof v === 'boolean') return true;
  if (typeof v === 'bigint') return true;
  if (v && typeof v === 'object' && v.__numeric__ === true) return true;
  return false;
}

function containsChar(s, c) {
  return s.indexOf(c) !== -1;
}

export class Writer {
  constructor(fileobj, dialect = 'excel', fmtparams = {}) {
    this.dialect = makeDialect(dialect, fmtparams);
    this.file = fileobj;
  }

  _stringify(field) {
    if (field === null || field === undefined) return null;
    if (typeof field === 'string') return field;
    if (typeof field === 'number') return pyFloatStr(field);
    if (typeof field === 'bigint') return field.toString();
    if (typeof field === 'boolean') return field ? 'True' : 'False';
    if (field && typeof field === 'object') {
      if (typeof field.__str__ === 'function') return field.__str__();
      return String(field);
    }
    return String(field);
  }

  writerow(fields) {
    const d = this.dialect;
    if (fields.length === 0) {
      this.file.write(d.lineterminator);
      return;
    }

    const rendered = [];
    for (let i = 0; i < fields.length; i++) {
      if (i > 0) rendered.push(d.delimiter);
      rendered.push(this._renderField(fields[i], fields.length));
    }
    this.file.write(rendered.join('') + d.lineterminator);
  }

  _renderField(field, numFields) {
    const d = this.dialect;
    const isNull = field === null || field === undefined;
    const s = this._stringify(field);

    // First pass: determine whether the field is quoted.
    let quoted;
    if (d.quoting === QUOTE_ALL) {
      quoted = true;
    } else if (d.quoting === QUOTE_NONNUMERIC) {
      quoted = !isNumericValue(field);
    } else {
      quoted = false;
    }

    if (numFields === 1 && (isNull || s === '') && !quoted) {
      if (d.quoting === QUOTE_NONE) {
        throw new Error_('single empty field record must be quoted');
      }
      quoted = true;
    }

    let needScan = !quoted;
    if (needScan && s !== null) {
      for (const c of s) {
        if (
          c === d.delimiter ||
          (d.escapechar !== null && c === d.escapechar) ||
          (d.quotechar !== null && c === d.quotechar) ||
          containsChar(d.lineterminator, c)
        ) {
          if (d.quoting === QUOTE_NONE) {
            // Escape required; handled in the render pass.
          } else if (d.quotechar !== null && c === d.quotechar) {
            if (d.doublequote) quoted = true;
          } else if (c === d.escapechar) {
            // Escaping the escapechar does not quote the field.
          } else {
            quoted = true;
          }
        }
      }
    }

    // Second pass: render.
    let buf = '';
    if (quoted) {
      buf += d.quotechar;
    }
    if (s !== null) {
      for (const c of s) {
        const wantEscape =
          c === d.delimiter ||
          (d.escapechar !== null && c === d.escapechar) ||
          (d.quotechar !== null && c === d.quotechar) ||
          containsChar(d.lineterminator, c);
        if (wantEscape) {
          if (d.quoting === QUOTE_NONE) {
            if (d.escapechar !== null) {
              buf += d.escapechar;
            } else {
              throw new Error_('need to escape, but no escapechar set');
            }
          } else if (c === d.quotechar) {
            if (d.doublequote) {
              buf += d.quotechar;
            } else if (d.escapechar !== null) {
              buf += d.escapechar;
            } else {
              throw new Error_('need to escape, but no escapechar set');
            }
          } else if (c === d.escapechar) {
            buf += d.escapechar;
          }
        }
        buf += c;
      }
    }
    if (quoted) {
      buf += d.quotechar;
    }
    return buf;
  }

  writerows(rows) {
    for (const row of rows) {
      this.writerow(row);
    }
  }
}

export function writer(fileobj, dialect = 'excel', fmtparams = {}) {
  return new Writer(fileobj, dialect, fmtparams);
}

// ---------------------------------------------------------------------------
// Python float repr (str(float))

export function pyFloatStr(x) {
  if (Number.isNaN(x)) return 'nan';
  if (x === Infinity) return 'inf';
  if (x === -Infinity) return '-inf';
  let sign = '';
  if (Object.is(x, -0) || x < 0) {
    sign = '-';
    x = -x;
  }
  if (x === 0) return sign + '0.0';
  const expStr = x.toExponential();
  const e = expStr.indexOf('e');
  let mant = expStr.slice(0, e);
  const exp = parseInt(expStr.slice(e + 1), 10);
  mant = mant.includes('.') ? mant.replace('.', '') : mant;
  const digits = mant.replace(/0+$/, '') || '0';
  // decimal_point such that value = 0.digits * 10^decimal_point
  const decimalPoint = exp + 1;
  let s;
  if (decimalPoint < -3 || decimalPoint > 16) {
    const frac = digits.slice(1);
    let e2 = decimalPoint - 1;
    const es = (e2 < 0 ? 'e-' : 'e+') + String(Math.abs(e2)).padStart(2, '0');
    s = digits[0] + (frac !== '' ? '.' + frac : '') + es;
  } else if (decimalPoint <= 0) {
    s = '0.' + '0'.repeat(-decimalPoint) + digits;
  } else if (decimalPoint >= digits.length) {
    s = digits + '0'.repeat(decimalPoint - digits.length) + '.0';
  } else {
    s = digits.slice(0, decimalPoint) + '.' + digits.slice(decimalPoint);
  }
  return sign + s;
}

// ---------------------------------------------------------------------------
// Sniffer (port of Python 3.11 csv.Sniffer, with hand-rolled matchers that
// reproduce the behaviour of the original regular expressions).

export class Sniffer {
  constructor() {
    this.preferred = [',', '\t', ';', ' ', ':'];
  }

  sniff(sample, delimiters = null) {
    sample = sample.replace(/\r\n/g, '\n').replace(/\r/g, '\n');

    let [quotechar, doublequote, delimiter, skipinitialspace] = this._guess_quote_and_delimiter(
      sample,
      delimiters
    );
    if (!delimiter) {
      [delimiter, skipinitialspace] = this._guess_delimiter(sample, delimiters);
    }
    if (!delimiter) {
      throw new Error_('Could not determine delimiter');
    }

    return new Dialect({
      _name: 'sniffed',
      lineterminator: '\r\n',
      quoting: QUOTE_MINIMAL,
      doublequote,
      delimiter,
      quotechar: quotechar || '"',
      skipinitialspace,
    });
  }

  _guess_quote_and_delimiter(data, delimiters) {
    const matches = sniffQuoteAndDelim(data);
    if (!matches.length) {
      return ['', false, null, 0];
    }

    const quotes = {};
    const delims = {};
    let spaces = 0;
    for (const m of matches) {
      if (m.quote) quotes[m.quote] = (quotes[m.quote] || 0) + 1;
      if (m.delim !== undefined && m.delim !== null) {
        if (m.delim && (delimiters === null || delimiters.includes(m.delim))) {
          delims[m.delim] = (delims[m.delim] || 0) + 1;
        }
      }
      if (m.space) spaces += 1;
    }

    const quotechar = maxKey(quotes);

    let delim;
    let skipinitialspace;
    if (Object.keys(delims).length) {
      delim = maxKey(delims);
      skipinitialspace = delims[delim] === spaces ? 1 : 0;
      if (delim === '\n') {
        // most likely a file with a single column
        delim = '';
      }
    } else {
      // there is *no* delimiter, it's a single column of quoted data
      delim = '';
      skipinitialspace = 0;
    }

    let doublequote = false;
    if (delim) {
      const dquotechar = quotechar + quotechar;
      for (const m of dqRegexpFinditer(data, delim, quotechar)) {
        if (m.includes(dquotechar)) {
          doublequote = true;
          break;
        }
      }
    }

    return [quotechar, doublequote, delim, skipinitialspace];
  }

  _guess_delimiter(data, delimiters) {
    const lines = data.split('\n').filter((l) => l !== '');

    const ascii = [];
    for (let c = 0; c < 127; c++) ascii.push(String.fromCharCode(c));

    const chunkLength = Math.min(10, lines.length);
    let iteration = 0;
    const charFrequency = {};
    const delims = {};
    let start = 0;
    let end = chunkLength;

    while (start < lines.length) {
      iteration++;
      for (const line of lines.slice(start, end)) {
        for (const char of ascii) {
          let metaFrequency = charFrequency[char];
          if (metaFrequency === undefined) {
            metaFrequency = {};
            charFrequency[char] = metaFrequency;
          }
          const freq = countOccurrences(line, char);
          metaFrequency[freq] = (metaFrequency[freq] || 0) + 1;
        }
      }

      const modes = {};
      for (const char of Object.keys(charFrequency)) {
        const items = Object.entries(charFrequency[char]);
        if (items.length === 1 && items[0][0] === '0') continue;
        if (items.length > 1) {
          // mode: the entry with the highest count (Python max() picks the
          // first in iteration order on ties).
          let mode = items[0];
          for (const it of items) {
            if (it[1] > mode[1]) mode = it;
          }
          const rest = items.filter((it) => it !== mode);
          modes[char] = [Number(mode[0]), mode[1] - rest.reduce((a, b) => a + b[1], 0)];
        } else {
          modes[char] = [Number(items[0][0]), items[0][1]];
        }
      }

      const modeList = Object.entries(modes);
      const total = Math.min(chunkLength * iteration, lines.length);
      let consistency = 1.0;
      const threshold = 0.9;
      const found = {};
      while (Object.keys(found).length === 0 && consistency >= threshold) {
        for (const [k, v] of modeList) {
          if (v[0] > 0 && v[1] > 0) {
            if (v[1] / total >= consistency && (delimiters === null || delimiters.includes(k))) {
              found[k] = v;
            }
          }
        }
        consistency -= 0.01;
      }
      Object.assign(delims, found);

      if (Object.keys(delims).length === 1) {
        const delim = Object.keys(delims)[0];
        const skipinitialspace =
          countOccurrences(lines[0], delim) === countOccurrences(lines[0], delim + ' ') ? 1 : 0;
        return [delim, skipinitialspace];
      }

      start = end;
      end += chunkLength;
    }

    if (Object.keys(delims).length === 0) {
      return ['', 0];
    }

    if (Object.keys(delims).length > 1) {
      for (const d of this.preferred) {
        if (d in delims) {
          const skipinitialspace =
            countOccurrences(lines[0], d) === countOccurrences(lines[0], d + ' ') ? 1 : 0;
          return [d, skipinitialspace];
        }
      }
    }

    // nothing else indicates a preference, pick the character that dominates
    // items = [(v, k) for (k, v) in delims.items()]; items.sort()
    const items = Object.entries(delims).map(([k, v]) => [v, k]);
    items.sort(compareItems);
    const delim = items[items.length - 1][1];
    const skipinitialspace =
      countOccurrences(lines[0], delim) === countOccurrences(lines[0], delim + ' ') ? 1 : 0;
    return [delim, skipinitialspace];
  }

  has_header(sample) {
    const rdr = new Reader(new LineIter(sample), this.sniff(sample));
    const first = rdr.next();
    if (first.done) {
      throw new Error_('StopIteration');
    }
    const header = first.value;
    const columns = header.length;
    const columnTypes = new Map();
    for (let i = 0; i < columns; i++) columnTypes.set(i, null);
    let checked = 0;
    let res = rdr.next();
    while (!res.done) {
      const row = res.value;
      if (checked > 20) break;
      checked++;
      if (row.length === columns) {
        for (const col of Array.from(columnTypes.keys())) {
          let thisType;
          try {
            parseComplexLike(row[col]);
            thisType = { complex: true };
          } catch (e) {
            thisType = pyLen(row[col]);
          }
          const cur = columnTypes.get(col);
          const eq =
            cur === null
              ? false
              : typeof thisType === 'number'
              ? thisType === cur
              : cur && cur.complex === true;
          if (!eq) {
            if (cur === null) {
              columnTypes.set(col, thisType);
            } else {
              columnTypes.delete(col);
            }
          }
        }
      }
      res = rdr.next();
    }
    let hasHeader = 0;
    for (const [col, colType] of columnTypes.entries()) {
      if (typeof colType === 'number') {
        if (pyLen(header[col]) !== colType) hasHeader += 1;
        else hasHeader -= 1;
      } else {
        try {
          parseComplexLike(header[col]);
          hasHeader -= 1;
        } catch (e) {
          hasHeader += 1;
        }
      }
    }
    return hasHeader > 0;
  }
}

// Compare (v, k) pairs as Python would sort tuples of (list, str).
function compareItems(a, b) {
  const [va, ka] = a;
  const [vb, kb] = b;
  if (Array.isArray(va) && Array.isArray(vb)) {
    for (let i = 0; i < Math.min(va.length, vb.length); i++) {
      if (va[i] !== vb[i]) return va[i] < vb[i] ? -1 : 1;
    }
    if (va.length !== vb.length) return va.length - vb.length;
  } else if (va !== vb) {
    return va < vb ? -1 : 1;
  }
  if (ka !== kb) return ka < kb ? -1 : 1;
  return 0;
}

function maxKey(obj) {
  let best = null;
  let bestVal = -Infinity;
  for (const [k, v] of Object.entries(obj)) {
    if (v > bestVal) {
      bestVal = v;
      best = k;
    }
  }
  return best;
}

function countOccurrences(s, sub) {
  if (sub === '') return 0;
  let n = 0;
  let pos = 0;
  for (;;) {
    const idx = s.indexOf(sub, pos);
    if (idx === -1) break;
    n++;
    pos = idx + sub.length;
  }
  return n;
}

// --- Hand-rolled equivalents of the Sniffer's regular expressions ---

// Characters usable as a delimiter: [^\w\n"']
function isDelimCandidateChar(c) {
  return !(c === '\n' || c === '"' || c === "'" || isWordChar(c));
}

/**
 * Port of csv.Sniffer._guess_quote_and_delimiter's four regexps. The body
 * `(?:(?P=quote){2}|(?!(?P=quote)).)*+` is possessive: consume as much as
 * possible (doubled quotes or any char that isn't the quotechar), never
 * backtracking. Returns the list of matches in the order the patterns are
 * tried; the first pattern that produces a match wins.
 */
function sniffQuoteAndDelim(data) {
  const out = [];
  // Pattern 1: delim space? quote body quote delim
  for (let i = 0; i < data.length; i++) {
    const m = tryQuoted(data, i, 1);
    if (m) {
      out.push(m);
      i = m.end - 1;
    }
  }
  if (out.length) return out;

  out.length = 0;
  // Pattern 2: (^|\n) quote body quote delim space?
  for (let i = 0; i < data.length; i++) {
    if (i === 0 || data[i - 1] === '\n') {
      const m = tryQuoted(data, i, 2);
      if (m) {
        out.push(m);
        i = m.end - 1;
      }
    }
  }
  if (out.length) return out;

  out.length = 0;
  // Pattern 3: delim space? quote body quote ($|\n)
  for (let i = 0; i < data.length; i++) {
    const m = tryQuoted(data, i, 3);
    if (m) {
      out.push(m);
      i = m.end - 1;
    }
  }
  if (out.length) return out;

  out.length = 0;
  // Pattern 4: (^|\n) quote body quote ($|\n)
  for (let i = 0; i < data.length; i++) {
    if (i === 0 || data[i - 1] === '\n') {
      const m = tryQuoted(data, i, 4);
      if (m) {
        out.push(m);
        i = m.end - 1;
      }
    }
  }
  return out;
}

// Returns a match object { delim, space, quote, end } or null. `pos` is the
// start index in `data`. Index arithmetic is in UTF-16 code units; quoted
// fields are found only when the whole pattern matches.
function tryQuoted(data, pos, pattern) {
  let i = pos;
  let delim = null;
  let space = null;
  let quote = null;

  const isEolOrEnd = (idx) => idx === data.length || data[idx] === '\n';

  if (pattern === 1 || pattern === 3) {
    const c = data[i];
    if (c === undefined || !isDelimCandidateChar(c)) return null;
    delim = c;
    i++;
    if (data[i] === ' ') {
      space = ' ';
      i++;
    }
    const q = data[i];
    if (q !== '"' && q !== "'") return null;
    quote = q;
    i++;
  } else {
    const q = data[i];
    if (q !== '"' && q !== "'") return null;
    quote = q;
    i++;
  }

  // Body: (?:(?P=quote){2}|(?!(?P=quote)).)*+  (possessive)
  const chars = [];
  for (;;) {
    if (data[i] === quote && data[i + 1] === quote) {
      chars.push(quote, quote);
      i += 2;
    } else if (i < data.length && data[i] !== quote) {
      chars.push(data[i]);
      i++;
    } else {
      break;
    }
  }

  // Closing quote
  if (i >= data.length || data[i] !== quote) return null;
  i++;

  if (pattern === 1) {
    // (?P=delim)
    if (i >= data.length || data[i] !== delim) return null;
    i++;
  } else if (pattern === 2) {
    const c = data[i];
    if (c === undefined || !isDelimCandidateChar(c)) return null;
    delim = c;
    i++;
    if (data[i] === ' ') {
      space = ' ';
      i++;
    }
  } else if (pattern === 3) {
    // ($|\n) with MULTILINE: $ matches at end of string or before a newline.
    if (!isEolOrEnd(i)) return null;
  } else if (pattern === 4) {
    if (!isEolOrEnd(i)) return null;
  }

  return { delim, space, quote, end: i };
}

/**
 * Port of the "doublequote" regexp:
 *   (?:(?<=DELIM)|^) SPACE? QUOTE ((?:QUOTE QUOTE|[^QUOTE]++)*+) QUOTE (?:DELIM|$)
 * compiled with re.MULTILINE. SPACE is ` *+` unless DELIM is a space.
 */
function dqRegexpFinditer(data, delim, quotechar) {
  const out = [];
  const skipSpaces = delim !== ' ';
  let i = 0;
  while (i < data.length) {
    // (?:(?<=delim)|^) with MULTILINE: previous char is delim, or start of
    // string or of a line.
    const atStart = i === 0 || data[i - 1] === '\n';
    const afterDelim = i > 0 && data[i - 1] === delim;
    if (!atStart && !afterDelim) {
      i++;
      continue;
    }
    let j = i;
    if (skipSpaces) {
      while (data[j] === ' ') j++;
    }
    if (data[j] !== quotechar) {
      i++;
      continue;
    }
    j++;
    // body: (?:(?:QUOTE QUOTE)|[^QUOTE]++)*+
    let bodyFailed = false;
    for (;;) {
      if (data[j] === quotechar && data[j + 1] === quotechar) {
        j += 2;
      } else if (j < data.length && data[j] !== quotechar) {
        j++;
      } else {
        break;
      }
    }
    if (j >= data.length || data[j] !== quotechar) {
      i++;
      continue;
    }
    j++;
    // (?:DELIM|$) with MULTILINE
    if (j === data.length || data[j] === '\n' || data[j] === delim) {
      out.push(data.slice(i + (skipSpaces ? countLeadingSpaces(data, i) : 0) + 1, j - 1));
      i = j;
    } else {
      i++;
    }
  }
  return out;
}

function countLeadingSpaces(data, i) {
  let n = 0;
  while (data[i + n] === ' ') n++;
  return n;
}

function parseComplexLike(s) {
  const t = String(s).trim();
  if (t === '') throw new Error('bad');
  if (/^[+-]?(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?$/.test(t)) return;
  if (/^[+-]?(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?j$/i.test(t)) return;
  if (
    /^[+-]?(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?[+-](\d+\.?\d*|\.\d+)?([eE][+-]?\d+)?j$/i.test(t)
  ) {
    return;
  }
  throw new Error('bad');
}

class LineIter {
  constructor(s) {
    this.s = s;
    this.pos = 0;
  }
  next() {
    if (this.pos >= this.s.length) return { done: true };
    const idx = this.s.indexOf('\n', this.pos);
    if (idx === -1) {
      const line = this.s.slice(this.pos);
      this.pos = this.s.length;
      return { done: false, value: line };
    }
    const line = this.s.slice(this.pos, idx + 1);
    this.pos = idx + 1;
    return { done: false, value: line };
  }
  [Symbol.iterator]() {
    return this;
  }
}

// ---------------------------------------------------------------------------
// DictReader / DictWriter

export class DictReader {
  constructor(f, fieldnames = null, restkey = null, restval = null, dialect = 'excel', fmtparams = {}) {
    this._fieldnames = fieldnames;
    this.restkey = restkey;
    this.restval = restval;
    this.reader = reader(f, dialect, fmtparams);
    this.dialect = dialect;
    this.line_num = 0;
  }

  get fieldnames() {
    if (this._fieldnames === null) {
      const res = this.reader.next();
      if (!res.done) this._fieldnames = res.value;
    }
    this.line_num = this.reader.line_num;
    return this._fieldnames;
  }

  set fieldnames(v) {
    this._fieldnames = v;
  }

  next() {
    if (this.line_num === 0) {
      // Used only for its side effect.
      this.fieldnames;
    }
    let res = this.reader.next();
    if (res.done) return res;
    let row = res.value;
    this.line_num = this.reader.line_num;
    while (row.length === 0) {
      res = this.reader.next();
      if (res.done) return res;
      row = res.value;
      this.line_num = this.reader.line_num;
    }
    const d = {};
    const fields = this._fieldnames || [];
    for (let i = 0; i < Math.min(fields.length, row.length); i++) {
      d[fields[i]] = row[i];
    }
    const lf = fields.length;
    const lr = row.length;
    if (lf < lr) {
      d[this.restkey] = row.slice(lf);
    } else if (lf > lr) {
      for (let i = lr; i < lf; i++) {
        d[fields[i]] = this.restval;
      }
    }
    return { done: false, value: d };
  }

  [Symbol.iterator]() {
    return this;
  }

  *rows() {
    for (;;) {
      const res = this.next();
      if (res.done) return;
      yield res.value;
    }
  }
}

export class DictWriter {
  constructor(f, fieldnames, restval = '', extrasaction = 'raise', dialect = 'excel', fmtparams = {}) {
    this.fieldnames = fieldnames;
    this.restval = restval;
    if (!['raise', 'ignore'].includes(extrasaction.toLowerCase())) {
      throw new Error(`extrasaction (${extrasaction}) must be 'raise' or 'ignore'`);
    }
    this.extrasaction = extrasaction;
    this.writer = new Writer(f, dialect, fmtparams);
    this.row_count = 0;
    this.line_numbers = false;
  }

  writeheader() {
    const header = {};
    for (const k of this.fieldnames) header[k] = k;
    return this.writerow(header);
  }

  _dictToList(rowdict) {
    if (this.extrasaction.toLowerCase() === 'raise') {
      const wrong = [];
      for (const k of Object.keys(rowdict)) {
        if (!this.fieldnames.includes(k)) wrong.push(k);
      }
      if (wrong.length) {
        throw new Error(
          'dict contains fields not in fieldnames: ' + wrong.map((x) => pyRepr(x)).join(', ')
        );
      }
    }
    return this.fieldnames.map((key) => (key in rowdict ? rowdict[key] : this.restval));
  }

  writerow(rowdict) {
    return this.writer.writerow(this._dictToList(rowdict));
  }

  writerows(rowdicts) {
    for (const rd of rowdicts) this.writerow(rd);
  }
}

export function pyRepr(s) {
  if (typeof s === 'string') {
    const quote = s.includes("'") && !s.includes('"') ? '"' : "'";
    let out = quote;
    for (const c of s) {
      if (c === '\\') out += '\\\\';
      else if (c === quote) out += '\\' + quote;
      else if (c === '\n') out += '\\n';
      else if (c === '\r') out += '\\r';
      else if (c === '\t') out += '\\t';
      else {
        const code = c.codePointAt(0);
        if (code < 0x20 || code === 0x7f) {
          const hex = code.toString(16);
          out += '\\x' + (hex.length === 1 ? '0' : '') + hex;
        } else {
          out += c;
        }
      }
    }
    return out + quote;
  }
  return String(s);
}
