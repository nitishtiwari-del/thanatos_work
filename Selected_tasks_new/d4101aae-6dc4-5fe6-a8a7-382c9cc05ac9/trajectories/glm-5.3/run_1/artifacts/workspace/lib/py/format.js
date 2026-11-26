/**
 * Python's `str.format` with the original's context values, and the
 * format-specifier mini-language applied to the value model in `values.js`.
 */

const {
  PyDateTime,
  PyFloat,
  PyPath,
  PyTuple,
  pyRepr,
  pyStr,
} = require("./values.js");
const { strftime } = require("./strftime.js");

/** A `ValueError` raised by formatting, mirroring Python's. */
class FormatError extends Error {
  /**
   * @param {string} msg The message.
   */
  constructor(msg) {
    super(msg);
    this.name = "ValueError";
  }
}

/** A `KeyError` raised by formatting, mirroring Python's. */
class FormatKeyError extends Error {
  /**
   * @param {string} key The missing key.
   */
  constructor(key) {
    super(`'${key}'`);
    this.name = "KeyError";
    this.key = key;
  }
}

/**
 * Parse a format string into fields, like `string.Formatter().parse`.
 *
 * @param {string} format The format string.
 * @returns {Array<{literal: string, fieldName: string|null, conversion: string|null, formatSpec: string|null}>}
 *   The fields; a field with `fieldName === null` is literal text.
 */
function parseFormat(format) {
  /** @type {Array} */
  const fields = [];
  let literal = "";
  let i = 0;
  while (i < format.length) {
    const ch = format[i];
    if (ch === "{") {
      if (format[i + 1] === "{") {
        literal += "{";
        i += 2;
        continue;
      }
      // A field: find the matching close brace, honouring nested specs.
      let depth = 1;
      let j = i + 1;
      while (j < format.length && depth > 0) {
        if (format[j] === "{") {
          throw new FormatError("Single '{' encountered in format string");
        }
        if (format[j] === "}") depth -= 1;
        else if (format[j] === ":") {
          // The spec may itself contain fields.
          const spec = readSpec(format, j);
          j = spec.end;
          continue;
        }
        if (depth > 0) j += 1;
      }
      if (depth !== 0) {
        throw new FormatError("Single '{' encountered in format string");
      }
      const fieldText = format.slice(i + 1, j);
      const parsed = splitField(fieldText);
      fields.push({ literal, fieldName: parsed.fieldName, conversion: parsed.conversion, formatSpec: parsed.formatSpec });
      literal = "";
      i = j + 1;
      continue;
    }
    if (ch === "}") {
      if (format[i + 1] === "}") {
        literal += "}";
        i += 2;
        continue;
      }
      throw new FormatError("Single '}' encountered in format string");
    }
    literal += ch;
    i += 1;
  }
  if (literal !== "" || fields.length === 0) {
    fields.push({ literal, fieldName: null, conversion: null, formatSpec: null });
  }
  return fields;
}

/**
 * Read the format spec after a colon, tracking nested replacement fields.
 *
 * @param {string} format The format string.
 * @param {number} start The index of the colon.
 * @returns {{end: number}} The index of the closing brace.
 */
function readSpec(format, start) {
  let depth = 0;
  let j = start;
  while (j < format.length) {
    const c = format[j];
    if (c === "{") depth += 1;
    else if (c === "}") {
      if (depth === 0) return { end: j };
      depth -= 1;
    }
    j += 1;
  }
  return { end: format.length };
}

/**
 * Split a field into name, conversion and spec.
 *
 * @param {string} fieldText The text between the braces.
 * @returns {{fieldName: string, conversion: string|null, formatSpec: string|null}} The parts.
 */
function splitField(fieldText) {
  let fieldName = fieldText;
  let conversion = null;
  let formatSpec = null;
  const colon = findTopLevelColon(fieldText);
  if (colon !== -1) {
    formatSpec = fieldText.slice(colon + 1);
    fieldName = fieldText.slice(0, colon);
  }
  const bang = fieldName.lastIndexOf("!");
  if (bang !== -1 && fieldName.indexOf(":") === -1) {
    conversion = fieldName.slice(bang + 1);
    fieldName = fieldName.slice(0, bang);
  }
  return { fieldName, conversion, formatSpec };
}

/**
 * Find the colon that separates the field name from the spec.
 *
 * @param {string} fieldText The field text.
 * @returns {number} The index, or -1.
 */
function findTopLevelColon(fieldText) {
  let depth = 0;
  for (let i = 0; i < fieldText.length; i += 1) {
    const c = fieldText[i];
    if (c === "{" || c === "[") depth += 1;
    else if (c === "}" || c === "]") depth -= 1;
    else if (c === ":" && depth === 0) return i;
  }
  return -1;
}

/**
 * Resolve a field name in a context, supporting attribute and index access.
 *
 * @param {object} context The mapping of names to values.
 * @param {string} fieldName The field name.
 * @returns {*} The value.
 */
function resolveField(context, fieldName) {
  const first = fieldName === "" ? 0 : fieldName.split(/[.[]/)[0];
  let value;
  if (context instanceof Map) {
    if (!context.has(first)) throw new FormatKeyError(first);
    value = context.get(first);
  } else if (context !== null && typeof context === "object" && Array.isArray(context.maps)) {
    value = undefined;
    let found = false;
    for (const map of context.maps) {
      if (first in map) {
        value = map[first];
        found = true;
        break;
      }
    }
    if (!found) throw new FormatKeyError(first);
  } else if (Array.isArray(context)) {
    value = context[Number(first)];
  } else {
    if (!(first in context)) throw new FormatKeyError(first);
    value = context[first];
  }
  // Walk the remaining accessors.
  const rest = fieldName === "" ? "" : fieldName.slice(first.length);
  let current = value;
  let k = 0;
  while (k < rest.length) {
    if (rest[k] === ".") {
      let end = k + 1;
      while (end < rest.length && /[A-Za-z0-9_]/.test(rest[end])) end += 1;
      const attr = rest.slice(k + 1, end);
      current = getattr(current, attr);
      k = end;
    } else if (rest[k] === "[") {
      let depth = 1;
      let end = k + 1;
      while (end < rest.length && depth > 0) {
        if (rest[end] === "[") depth += 1;
        else if (rest[end] === "]") depth -= 1;
        end += 1;
      }
      const indexText = rest.slice(k + 1, end - 1);
      const index = /^[0-9]+$/.test(indexText) ? Number(indexText) : indexText;
      current = getitem(current, index);
      k = end;
    } else {
      throw new FormatError(`Unexpected character ${rest[k]}`);
    }
  }
  return current;
}

/**
 * Get an attribute of a value, like `getattr`.
 *
 * @param {*} value The value.
 * @param {string} attr The attribute name.
 * @returns {*} The attribute.
 */
function getattr(value, attr) {
  if (value !== null && value !== undefined && typeof value === "object" && attr in value) {
    return value[attr];
  }
  throw new Error(`'${typeName(value)}' object has no attribute '${attr}'`);
}

/**
 * Get an item of a value, like `__getitem__`.
 *
 * @param {*} value The value.
 * @param {number|string} index The index.
 * @returns {*} The item.
 */
function getitem(value, index) {
  if (Array.isArray(value)) return value[index];
  if (value instanceof PyTuple) return value.items[index];
  if (value !== null && typeof value === "object") return value[index];
  throw new Error(`'${typeName(value)}' object is not subscriptable`);
}

/**
 * The Python type name of a value.
 *
 * @param {*} value The value.
 * @returns {string} The name.
 */
function typeName(value) {
  if (value === null || value === undefined) return "NoneType";
  if (typeof value === "boolean") return "bool";
  if (typeof value === "string") return "str";
  if (typeof value === "number") return Number.isInteger(value) ? "int" : "float";
  if (Array.isArray(value)) return "list";
  if (value instanceof PyTuple) return "tuple";
  if (value instanceof PyDateTime) return "datetime.datetime";
  if (value instanceof PyPath) return "PosixPath";
  if (typeof value === "object") return "dict";
  return typeof value;
}

/**
 * Format a value with a format spec, like Python's `format(value, spec)`.
 *
 * @param {*} value The value.
 * @param {string} spec The format spec.
 * @returns {string} The formatted text.
 */
function formatValue(value, spec) {
  if (value !== null && value !== undefined && typeof value === "object" && typeof value.pyFormat === "function") {
    return value.pyFormat(spec);
  }
  if (typeof value === "string") return formatStr(value, spec);
  if (typeof value === "boolean" || (typeof value === "number" && Number.isInteger(value))) {
    return formatInt(typeof value === "boolean" ? (value ? 1 : 0) : value, spec);
  }
  if (typeof value === "number") return formatFloat(value, spec);
  if (value instanceof PyFloat) return formatFloat(value.value, spec);
  if (value instanceof PyDateTime) {
    if (spec === "") return pyStr(value);
    return strftime(value, spec);
  }
  // None and other objects follow `object.__format__` (str with a str spec).
  return formatStr(pyStr(value), spec);
}

/**
 * Format a string with a format spec.
 *
 * @param {string} value The string.
 * @param {string} spec The format spec.
 * @returns {string} The formatted text.
 */
function formatStr(value, spec) {
  const parsed = parseSpec(spec);
  if (parsed.type !== null && parsed.type !== "s") {
    throw new FormatError(`Unknown format code '${parsed.type}' for object of type 'str'`);
  }
  if (parsed.sign !== null) {
    throw new FormatError("Sign not allowed in string format specifier");
  }
  if (parsed.align === "=") {
    throw new FormatError("'=' alignment not allowed in string format specifier");
  }
  let text = value;
  if (parsed.precision !== null) text = text.slice(0, parsed.precision);
  if (parsed.zero) parsed.fill = "0";
  return align(text, parsed, cellLength(text), "<");
}

/**
 * Format an integer with a format spec.
 *
 * @param {number} value The integer.
 * @param {string} spec The format spec.
 * @returns {string} The formatted text.
 */
function formatInt(value, spec) {
  const parsed = parseSpec(spec);
  if (parsed.coerceNegativeZero) {
    throw new FormatError("Negative zero coercion (z) not allowed in integer format specifier");
  }
  if (parsed.type === null) parsed.type = "d";
  if (!"bcdoxXneEfFgG%".includes(parsed.type)) {
    throw new FormatError(`Unknown format code '${parsed.type}' for object of type 'int'`);
  }
  let digits;
  let negative = value < 0;
  let magnitude = negative ? -value : value;
  switch (parsed.type) {
    case "b":
      digits = magnitude.toString(2);
      break;
    case "c":
      digits = String.fromCodePoint(value);
      negative = false;
      break;
    case "d":
    case "n":
      digits = magnitude.toString(10);
      break;
    case "o":
      digits = magnitude.toString(8);
      break;
    case "x":
      digits = magnitude.toString(16);
      break;
    case "X":
      digits = magnitude.toString(16).toUpperCase();
      break;
    case "e":
    case "E":
    case "f":
    case "F":
    case "g":
    case "G":
    case "%":
      return formatFloat(value, spec);
    default:
      digits = magnitude.toString(10);
  }
  if (parsed.alternate && parsed.type === "b") digits = `0b${digits}`;
  else if (parsed.alternate && parsed.type === "o") digits = `0o${digits}`;
  else if (parsed.alternate && parsed.type === "x") digits = `0x${digits}`;
  else if (parsed.alternate && parsed.type === "X") digits = `0X${digits}`;
  else if (parsed.alternate && parsed.type === "d") digits = digits;
  if (parsed.grouping) digits = groupDigits(digits, parsed.groupingChar);
  let sign = "";
  if (negative) sign = "-";
  else if (parsed.sign === "+") sign = "+";
  else if (parsed.sign === " ") sign = " ";
  const body = `${sign}${digits}`;
  if (parsed.zero) {
    const width = parsed.width ?? 0;
    const needed = Math.max(0, width - sign.length - digits.length);
    return sign + digits.padStart(digits.length + needed, "0");
  }
  if (parsed.align === "=") {
    const width = parsed.width ?? 0;
    const needed = Math.max(0, width - sign.length - digits.length);
    return sign + parsed.fill.repeat(needed) + digits;
  }
  return align(body, parsed, body.length, ">");
}
/**
 * Format a float with a format spec.
 *
 * @param {number} value The value.
 * @param {string} spec The format spec.
 * @returns {string} The formatted text.
 */
function formatFloat(value, spec) {
  const parsed = parseSpec(spec);
  if (parsed.type === null) parsed.type = "";
  if (!"efgEFG%".includes(parsed.type) && parsed.type !== "") {
    throw new FormatError(`Unknown format code '${parsed.type}' for object of type 'float'`);
  }
  const precision = parsed.precision === null ? 6 : parsed.precision;
  let text;
  let sign = value < 0 ? "-" : "";
  const magnitude = Math.abs(value);
  if (parsed.type === "" || parsed.type === "g" || parsed.type === "G") {
    text = formatGeneral(magnitude, precision, parsed.type === "G", parsed.grouping, parsed.groupingChar);
  } else if (parsed.type === "f" || parsed.type === "F") {
    text = magnitude.toFixed(Math.min(precision, 100));
    if (parsed.grouping) text = groupDigits(text, parsed.groupingChar);
  } else if (parsed.type === "e" || parsed.type === "E") {
    text = magnitude.toExponential(Math.min(precision, 100));
    text = normalizeExponent(text);
  } else if (parsed.type === "%") {
    const scaled = magnitude * 100;
    text = scaled.toFixed(Math.min(precision, 100));
    if (parsed.grouping) text = groupDigits(text, parsed.groupingChar);
    text += "%";
  }
  let fullText = `${sign}${text}`;
  if (parsed.sign === "+" && value >= 0) fullText = `+${fullText}`;
  else if (parsed.sign === " " && value >= 0) fullText = ` ${fullText}`;
  if (parsed.zero || parsed.align === "=") {
    const width = parsed.width ?? 0;
    const splitAt = fullText.startsWith("-") || fullText.startsWith("+") || fullText.startsWith(" ") ? 1 : 0;
    const fill = parsed.zero ? "0" : parsed.fill;
    const needed = Math.max(0, width - fullText.length);
    return fullText.slice(0, splitAt) + fill.repeat(needed) + fullText.slice(splitAt);
  }
  return align(fullText, parsed, fullText.length, ">");
}

/**
 * Format a float in the general style, like Python's `g`.
 *
 * @param {number} magnitude The absolute value.
 * @param {number} precision The precision.
 * @param {boolean} upper Whether to use uppercase.
 * @param {boolean} grouping Whether to add grouping.
 * @param {string} groupingChar The grouping character.
 * @returns {string} The text.
 */
function formatGeneral(magnitude, precision, upper, grouping, groupingChar) {
  if (magnitude === 0) return "0";
  if (precision === 0) precision = 1;
  const exponent = magnitude === 0 ? 0 : Math.floor(Math.log10(Math.abs(magnitude)));
  if (exponent >= -4 && exponent < precision) {
    let digits = precision - 1 - exponent;
    let text = magnitude.toFixed(Math.max(0, digits));
    text = stripTrailingZeros(text);
    if (grouping) text = groupDigits(text, groupingChar);
    return upper ? text.toUpperCase() : text;
  }
  let expText = magnitude.toExponential(precision - 1);
  expText = normalizeExponent(expText);
  expText = stripTrailingZeros(expText);
  return upper ? expText.toUpperCase() : expText;
}

/**
 * Strip trailing zeros in the mantissa of a number's text.
 *
 * @param {string} text The text.
 * @returns {string} The stripped text.
 */
function stripTrailingZeros(text) {
  const match = /^(-?)(\d+)(?:\.(\d*?))?(?:[eE]([+-]\d+))?$/.exec(text);
  if (!match) return text;
  const [, sign, intPart, fracPart, expPart] = match;
  let frac = fracPart ?? "";
  frac = frac.replace(/0+$/, "");
  if (frac === "") {
    return expPart === undefined ? `${sign}${intPart}` : `${sign}${intPart}e${expPart}`;
  }
  return expPart === undefined ? `${sign}${intPart}.${frac}` : `${sign}${intPart}.${frac}e${expPart}`;
}

/**
 * Normalize an exponent to at least two digits, like Python's `e` format.
 *
 * @param {string} text The exponent text.
 * @returns {string} The normalized text.
 */
function normalizeExponent(text) {
  return text.replace(/e([+-])(\d)$/, "e$10$2").replace(/e(\d)$/, "e+0$1");
}

/**
 * Add digit grouping to a number's text.
 *
 * @param {string} text The digits.
 * @param {string} char The grouping character.
 * @returns {string} The grouped text.
 */
function groupDigits(text, char) {
  const match = /^([^0-9.-]*)(-?)(\d+)([.,]\d+)?$/.exec(text);
  if (!match) return text;
  const [, prefix, sign, digits, fraction] = match;
  const grouped = digits.replace(/\B(?=(\d{3})+(?!\d))/g, char);
  return `${prefix}${sign}${grouped}${fraction ?? ""}`;
}

/**
 * The width of a string in terminal cells.
 *
 * @param {string} text The text.
 * @returns {number} The width.
 */
function cellLength(text) {
  return [...text].length;
}

/**
 * Parse a format spec into its parts.
 *
 * @param {string} spec The spec.
 * @returns {{fill: string, align: string|null, sign: string|null, alternate: boolean,
 *   zero: boolean, width: number|null, grouping: boolean, groupingChar: string,
 *   precision: number|null, type: string|null}} The parts.
 */
function parseSpec(spec) {
  const alignChars = new Set(["<", ">", "^", "="]);
  let fill = " ";
  let align = null;
  let sign = null;
  let alternate = false;
  let zero = false;
  let width = null;
  let grouping = false;
  let groupingChar = ",";
  let precision = null;
  let type = null;
  let i = 0;
  if (spec.length >= 2 && alignChars.has(spec[1])) {
    fill = spec[0];
    align = spec[1];
    i = 2;
  } else if (spec.length >= 1 && alignChars.has(spec[0])) {
    align = spec[0];
    i = 1;
  }
  if (i < spec.length && "+- ".includes(spec[i])) {
    sign = spec[i];
    i += 1;
  }
  let coerceNegativeZero = false;
  if (i < spec.length && spec[i] === "z") {
    coerceNegativeZero = true;
    i += 1;
  }
  if (i < spec.length && spec[i] === "#") {
    alternate = true;
    i += 1;
  }
  if (i < spec.length && spec[i] === "0") {
    zero = true;
    i += 1;
  }
  let widthText = "";
  while (i < spec.length && /[0-9]/.test(spec[i])) {
    widthText += spec[i];
    i += 1;
  }
  if (widthText !== "") width = parseInt(widthText, 10);
  if (i < spec.length && (spec[i] === "," || spec[i] === "_")) {
    grouping = true;
    groupingChar = spec[i];
    i += 1;
  }
  if (i < spec.length && spec[i] === ".") {
    i += 1;
    let precisionText = "";
    while (i < spec.length && /[0-9]/.test(spec[i])) {
      precisionText += spec[i];
      i += 1;
    }
    if (precisionText === "") {
      throw new FormatError(`Invalid format specifier '${spec}'`);
    }
    precision = parseInt(precisionText, 10);
  }
  if (i < spec.length) {
    type = spec[i];
    i += 1;
    if (i < spec.length) {
      throw new FormatError(`Invalid format specifier '${spec}'`);
    }
  }
  return { fill, align, sign, alternate, zero, width, grouping, groupingChar, precision, type, coerceNegativeZero };
}

/**
 * Align a value within the parsed width.
 *
 * @param {string} text The text.
 * @param {object} parsed The parsed spec.
 * @param {number} textWidth The width of the text.
 * @param {string} [defaultAlign] The alignment to use when the spec has none.
 * @returns {string} The aligned text.
 */
function align(text, parsed, textWidth, defaultAlign = "<") {
  const width = parsed.width ?? 0;
  if (width <= textWidth) return text;
  const padSize = width - textWidth;
  const alignChar = parsed.align ?? defaultAlign;
  if (alignChar === "<") return text + parsed.fill.repeat(padSize);
  if (alignChar === ">") return parsed.fill.repeat(padSize) + text;
  if (alignChar === "^") {
    const left = Math.floor(padSize / 2);
    return parsed.fill.repeat(left) + text + parsed.fill.repeat(padSize - left);
  }
  // "=" alignment only makes sense for numbers; it behaves like ">" for the sign.
  return parsed.fill.repeat(padSize) + text;
}

/**
 * Apply `str.format` with a mapping, like `"tpl".format(**context)`.
 *
 * @param {string} template The template.
 * @param {object|Map} context The values.
 * @returns {string} The formatted text.
 */
function formatTemplate(template, context) {
  const fields = parseFormat(template);
  let result = "";
  for (const field of fields) {
    result += field.literal;
    if (field.fieldName === null) continue;
    let value = resolveField(context, field.fieldName);
    if (field.conversion === "r") value = pyRepr(value);
    else if (field.conversion === "s") value = pyStr(value);
    else if (field.conversion === "a") value = asciiRepr(value);
    else if (field.conversion !== null) {
      throw new FormatError(`Unknown conversion specifier '${field.conversion}'`);
    }
    const spec = field.formatSpec === null ? "" : formatSpecText(field.formatSpec, context);
    result += formatValue(value, spec);
  }
  return result;
}

/**
 * Format a spec that may contain nested fields.
 *
 * @param {string} spec The spec.
 * @param {object|Map} context The values.
 * @returns {string} The formatted spec.
 */
function formatSpecText(spec, context) {
  if (!spec.includes("{")) return spec;
  return formatTemplate(spec, context);
}

/**
 * Python's `ascii()` of a value.
 *
 * @param {*} value The value.
 * @returns {string} The text.
 */
function asciiRepr(value) {
  if (typeof value === "string") {
    let body = "";
    for (const ch of value) {
      const code = ch.codePointAt(0);
      if (code < 128) body += escapeAscii(ch);
      else body += `\\u${code.toString(16).padStart(4, "0")}`;
    }
    return `'${body}'`;
  }
  return pyRepr(value);
}

/**
 * Escape a character for `ascii()`.
 *
 * @param {string} ch The character.
 * @returns {string} The escaped text.
 */
function escapeAscii(ch) {
  const code = ch.charCodeAt(0);
  if (ch === "\\") return "\\\\";
  if (ch === "'") return "\\'";
  if (ch === "\n") return "\\n";
  if (ch === "\r") return "\\r";
  if (ch === "\t") return "\\t";
  if (code < 32 || code === 127) return `\\x${code.toString(16).padStart(2, "0")}`;
  return ch;
}

/**
 * Python's `str.format_map`-like access: the labels used by a template.
 *
 * @param {string} template The template.
 * @returns {Array<string>} The field names, in order.
 */
function labelsForFormat(template) {
  const fields = parseFormat(template);
  const labels = [];
  for (const field of fields) {
    if (field.fieldName === null) continue;
    const name = field.fieldName.split(/[.[]/)[0];
    if (name && (name[0] === name[0].toLowerCase() ? true : true)) labels.push(name);
  }
  return labels;
}

module.exports = {
  FormatError,
  FormatKeyError,
  align,
  asciiRepr,
  formatFloat,
  formatInt,
  formatStr,
  formatTemplate,
  formatValue,
  labelsForFormat,
  parseFormat,
  parseSpec,
  resolveField,
  strftime,
};
