/**
 * A small model of the Python values that appear in bump-my-version, with
 * Python's `str`, `repr`, truthiness and ordering.
 *
 * Plain JavaScript values map to Python values: strings to `str`, integers to
 * `int`, booleans to `bool`, `null` to `None`, plain objects to `dict`, arrays
 * to `list`. The classes below stand for the Python types with no direct
 * counterpart.
 */

/** A Python `tuple`. */
class PyTuple {
  /**
   * @param {Array} items The items.
   */
  constructor(items) {
    this.items = [...items];
  }
}

/** A Python `float`. */
class PyFloat {
  /**
   * @param {number} value The value.
   */
  constructor(value) {
    this.value = value;
  }
}

/** A Python `bytes` value. */
class PyBytes {
  /**
   * @param {string} latin1 The bytes as latin-1 decoded characters.
   */
  constructor(latin1) {
    this.latin1 = latin1;
  }
}

/** A `datetime.date` with an optional time part and timezone. */
class PyDateTime {
  /**
   * @param {number} year The year.
   * @param {number} month The month (1-12).
   * @param {number} day The day.
   * @param {number} [hour] The hour.
   * @param {number} [minute] The minute.
   * @param {number} [second] The second.
   * @param {number} [microsecond] The microsecond.
   * @param {{offsetSeconds: number, name: string}|null} [tz] The timezone.
   */
  constructor(year, month, day, hour = 0, minute = 0, second = 0, microsecond = 0, tz = null) {
    this.year = year;
    this.month = month;
    this.day = day;
    this.hour = hour;
    this.minute = minute;
    this.second = second;
    this.microsecond = microsecond;
    this.tz = tz;
  }

  /**
   * Is this a date only (no time part)?
   *
   * @returns {boolean} Whether it is a date.
   */
  get isDateOnly() {
    return this.hour === 0 && this.minute === 0 && this.second === 0 && this.microsecond === 0 && this.tz === null && this.dateOnly;
  }

  /**
   * Whether the value was created as a `date` rather than a `datetime`.
   */
  get dateOnly() {
    return this._dateOnly === true;
  }

  /**
   * Mark the value as a date.
   */
  asDate() {
    this._dateOnly = true;
    return this;
  }

  /**
   * The timezone offset in seconds, or null when naive.
   */
  get utcoffset() {
    return this.tz === null ? null : this.tz.offsetSeconds;
  }

  /**
   * The timezone name.
   */
  get tzname() {
    return this.tz === null ? null : this.tz.name;
  }

  /**
   * The ISO 8601 representation, like `datetime.isoformat`.
   *
   * @param {string} [sep] The date/time separator.
   * @returns {string} The text.
   */
  isoformat(sep = "T") {
    let text = `${pad4(this.year)}-${pad2(this.month)}-${pad2(this.day)}`;
    if (!this.dateOnly) {
      text += sep + pad2(this.hour) + ":" + pad2(this.minute) + ":" + pad2(this.second);
      if (this.microsecond !== 0) {
        text += `.${padMicro(this.microsecond)}`;
      }
      if (this.tz !== null) {
        text += formatOffset(this.tz.offsetSeconds);
      }
    }
    return text;
  }

  /**
   * The timestamp in seconds since the epoch, like `datetime.timestamp`.
   *
   * @returns {number} The seconds.
   */
  timestamp() {
    const ms = Date.UTC(this.year, this.month - 1, this.day, this.hour, this.minute, this.second, Math.floor(this.microsecond / 1000));
    return ms / 1000 - (this.utcoffset ?? 0) + this.microsecond % 1000 / 1000;
  }
}

/**
 * Pad a number to four digits.
 *
 * @param {number} value The number.
 * @returns {string} The padded text.
 */
function pad4(value) {
  return String(Math.abs(value)).padStart(4, "0");
}

/**
 * Pad a number to two digits.
 *
 * @param {number} value The number.
 * @returns {string} The padded text.
 */
function pad2(value) {
  return String(value).padStart(2, "0");
}

/**
 * Pad microseconds to six digits.
 *
 * @param {number} value The microseconds.
 * @returns {string} The padded text.
 */
function padMicro(value) {
  return String(value).padStart(6, "0");
}

/**
 * Format a UTC offset like Python's.
 *
 * @param {number} seconds The offset in seconds.
 * @returns {string} The text.
 */
function formatOffset(seconds) {
  const sign = seconds < 0 ? "-" : "+";
  const abs = Math.abs(seconds);
  const hours = Math.floor(abs / 3600);
  const minutes = Math.floor((abs % 3600) / 60);
  return `${sign}${pad2(hours)}:${pad2(minutes)}`;
}

/** A `pathlib.PurePath`-like value. */
class PyPath {
  /**
   * @param {string} path The path text.
   */
  constructor(path) {
    this.path = path;
  }
}

/**
 * Python's `str()` of a value.
 *
 * @param {*} value The value.
 * @returns {string} The text.
 */
function pyStr(value) {
  if (value === null || value === undefined) return "None";
  if (typeof value === "boolean") return value ? "True" : "False";
  if (typeof value === "string") return value;
  if (typeof value === "number") return intStr(value);
  if (Array.isArray(value)) return value.map((item) => pyRepr(item)).join(", ").replace(/^/, "[").concat("]");
  if (value instanceof PyTuple) {
    if (value.items.length === 1) return `(${pyRepr(value.items[0])},)`;
    return `(${value.items.map((item) => pyRepr(item)).join(", ")})`;
  }
  if (value instanceof Set) return `{${[...value].map((item) => pyRepr(item)).join(", ")}}`;
  if (value instanceof PyFloat) return floatRepr(value.value);
  if (value instanceof PyDateTime) return value.dateOnly ? value.isoformat() : value.isoformat(" ");
  if (value instanceof PyPath) return value.path;
  if (typeof value === "object") {
    if (typeof value.pyStr === "function") return value.pyStr();
    return dictRepr(value);
  }
  return String(value);
}

/**
 * Python's `repr()` of a value.
 *
 * @param {*} value The value.
 * @returns {string} The repr.
 */
function pyRepr(value) {
  if (value === null || value === undefined) return "None";
  if (typeof value === "boolean") return value ? "True" : "False";
  if (typeof value === "string") return stringRepr(value);
  if (typeof value === "number") return intStr(value);
  if (Array.isArray(value)) return `[${value.map((item) => pyRepr(item)).join(", ")}]`;
  if (value instanceof PyTuple) {
    if (value.items.length === 1) return `(${pyRepr(value.items[0])},)`;
    return `(${value.items.map((item) => pyRepr(item)).join(", ")})`;
  }
  if (value instanceof Set) return `{${[...value].map((item) => pyRepr(item)).join(", ")}}`;
  if (value instanceof PyFloat) return floatRepr(value.value);
  if (value instanceof PyDateTime) return value.dateOnly ? `datetime.date(${value.year}, ${value.month}, ${value.day})` : `datetime.datetime(${value.year}, ${value.month}, ${value.day}, ${value.hour}, ${value.minute}, ${value.second}, ${value.microsecond})`;
  if (value instanceof PyPath) return `PosixPath('${value.path}')`;
  if (typeof value === "object") {
    if (typeof value.pyRepr === "function") return value.pyRepr();
    return dictRepr(value);
  }
  return String(value);
}

/**
 * Python's repr of a string.
 *
 * @param {string} value The string.
 * @returns {string} The repr.
 */
function stringRepr(value) {
  const hasSingle = value.includes("'");
  const hasDouble = value.includes('"');
  let quote = "'";
  if (hasSingle && !hasDouble) {
    quote = '"';
  }
  let body = "";
  for (const ch of value) {
    if (ch === "\\") body += "\\\\";
    else if (ch === quote) body += `\\${quote}`;
    else if (ch === "\n") body += "\\n";
    else if (ch === "\r") body += "\\r";
    else if (ch === "\t") body += "\\t";
    else if (ch < " " || ch === "\x7f") body += `\\x${ch.charCodeAt(0).toString(16).padStart(2, "0")}`;
    else body += ch;
  }
  return `${quote}${body}${quote}`;
}

/**
 * Python's `repr()` of a float.
 *
 * @param {number} value The value.
 * @returns {string} The repr.
 */
function floatRepr(value) {
  if (Number.isNaN(value)) return "nan";
  if (value === Infinity) return "inf";
  if (value === -Infinity) return "-inf";
  const sign = Object.is(value, -0) || value < 0 ? "-" : "";
  if (value === 0) return `${sign}0.0`;

  // JavaScript's `String()` gives the shortest round-tripping digits, like
  // Python's repr. Decompose it into digits and a decimal-point position.
  const text = String(Math.abs(value));
  const match = /^(\d+)(?:\.(\d+))?(?:e([+-]\d+))?$/.exec(text);
  let digits = match[1] + (match[2] || "");
  let decpt = match[1].length;
  if (match[3] !== undefined) decpt = 1 + Number(match[3]);
  const stripped = digits.replace(/^0+/, "");
  decpt -= digits.length - stripped.length;
  digits = stripped.replace(/0+$/, "");
  if (digits === "") digits = "0";

  // Python renders positionally when the decimal point lies within the value
  // and exponentially otherwise.
  if (decpt > 16 || decpt <= -4) {
    const mantissa = digits.length > 1 ? `${digits[0]}.${digits.slice(1)}` : digits;
    const exponent = decpt - 1;
    return `${sign}${mantissa}e${exponent >= 0 ? "+" : "-"}${String(Math.abs(exponent)).padStart(2, "0")}`;
  }
  let body;
  if (decpt <= 0) {
    body = `0.${"0".repeat(-decpt)}${digits}`;
  } else if (decpt >= digits.length) {
    body = digits + "0".repeat(decpt - digits.length) + ".0";
  } else {
    body = `${digits.slice(0, decpt)}.${digits.slice(decpt)}`;
  }
  return `${sign}${body}`;
}

/**
 * Python's `str()` of an integer.
 *
 * @param {number} value The value.
 * @returns {string} The text.
 */
function intStr(value) {
  if (Number.isInteger(value)) return String(value);
  return floatRepr(value);
}

/**
 * Python's repr of a dict.
 *
 * @param {object} value The dict.
 * @returns {string} The repr.
 */
function dictRepr(value) {
  const parts = Object.entries(value).map(([key, val]) => `${stringRepr(key)}: ${pyRepr(val)}`);
  return `{${parts.join(", ")}}`;
}

/**
 * Python's truthiness of a value.
 *
 * @param {*} value The value.
 * @returns {boolean} Whether it is true.
 */
function pyTruth(value) {
  if (value === null || value === undefined) return false;
  if (typeof value === "boolean") return value;
  if (typeof value === "string") return value.length > 0;
  if (typeof value === "number") return value !== 0;
  if (Array.isArray(value)) return value.length > 0;
  if (value instanceof PyTuple) return value.items.length > 0;
  if (typeof value === "object") {
    if (typeof value.pyTruth === "function") return value.pyTruth();
    return Object.keys(value).length > 0;
  }
  return Boolean(value);
}

/** The clock override, like freezegun's frozen time. */
let clock = null;

/**
 * Set the clock used by `pyNow` and `pyNowUTC`, like freezegun's `freeze_time`.
 *
 * The override may be a function returning a `Date` (it is called with
 * `"local"` for `datetime.now()` and `"utc"` for `datetime.now(timezone.utc)`,
 * so a mock can return different wall times for each, like the tests'
 * `MockDatetime`) or a `Date` used for both.
 *
 * @param {Function|Date|null} fn The clock, or null for the real clock.
 */
function setClock(fn) {
  if (typeof fn === "function") {
    clock = fn;
  } else {
    clock = fn === null || fn === undefined ? null : () => fn;
  }
}

/** The current date, through the clock override when set. */
function currentJsDate(kind = "local") {
  return clock ? clock(kind) : new Date();
}

/**
 * The current local time as a naive `PyDateTime`, like `datetime.now()`.
 *
 * @returns {PyDateTime} The datetime.
 */
function pyNow() {
  const d = currentJsDate("local");
  return new PyDateTime(
    d.getFullYear(),
    d.getMonth() + 1,
    d.getDate(),
    d.getHours(),
    d.getMinutes(),
    d.getSeconds(),
    d.getMilliseconds() * 1000,
    null,
  );
}

/**
 * The current UTC time as an aware `PyDateTime`, like `datetime.now(timezone.utc)`.
 *
 * @returns {PyDateTime} The datetime.
 */
function pyNowUTC() {
  const d = currentJsDate("utc");
  return new PyDateTime(
    d.getUTCFullYear(),
    d.getUTCMonth() + 1,
    d.getUTCDate(),
    d.getUTCHours(),
    d.getUTCMinutes(),
    d.getUTCSeconds(),
    d.getUTCMilliseconds() * 1000,
    { offsetSeconds: 0, name: "UTC" },
  );
}

/**
 * The name of a value's type, like Python's `type(value)` representation.
 *
 * Mirrors the type names the original prints in messages such as
 * ``<class 'int'>`` for JS numbers and ``<class 'NoneType'>`` for null.
 *
 * @param {*} value The value.
 * @returns {string} The `<class '...'>` representation.
 */
function pyTypeName(value) {
  let name;
  if (value === null || value === undefined) name = "NoneType";
  else if (typeof value === "boolean") name = "bool";
  else if (typeof value === "number") {
    name = Number.isInteger(value) ? "int" : "float";
  } else if (typeof value === "string") name = "str";
  else if (Array.isArray(value)) name = "list";
  else if (value instanceof PyDateTime) name = "datetime";
  else if (value instanceof PyTuple) name = "tuple";
  else if (value instanceof PyPath) name = "PosixPath";
  else if (value instanceof PyFloat) name = "float";
  else if (value instanceof PyBytes) name = "bytes";
  else if (typeof value === "object") name = "dict";
  else name = typeof value;
  return `<class '${name}'>`;
}

/**
 * Coerce a value to a boolean, like pydantic's `bool` validator.
 *
 * Integers and floats coerce by value; strings coerce case-insensitively;
 * anything else raises, like pydantic's `ValidationError`.
 *
 * @param {*} value The value.
 * @param {string} [field] The field name for the error message.
 * @returns {boolean} The coerced boolean.
 */
function pydanticBool(value, field = "bool") {
  if (typeof value === "boolean") return value;
  if (typeof value === "number") {
    if (value === 0) return false;
    if (value === 1) return true;
  } else if (typeof value === "string") {
    const lowered = value.toLowerCase();
    const truthy = new Set(["1", "true", "t", "yes", "y", "on"]);
    const falsy = new Set(["0", "false", "f", "no", "n", "off"]);
    if (truthy.has(lowered)) return true;
    if (falsy.has(lowered)) return false;
  }
  throw new Error(`Input should be a valid boolean, unable to coerce input for field '${field}'`);
}

module.exports = {
  PyBytes,
  pydanticBool,
  setClock,
  pyTypeName,
  PyDateTime,
  PyFloat,
  PyPath,
  PyTuple,
  formatOffset,
  pyNow,
  pyNowUTC,
  pyRepr,
  pyStr,
  pyTruth,
  stringRepr,
};
