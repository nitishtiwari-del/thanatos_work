"use strict";

const { pyRepr, pyStr, pyAscii, floatRepr } = require("./repr");
const { PyTuple } = require("./values");

/** Raised for the errors Python's `str.format` raises. */
class FormatError extends Error {
  /**
   * @param {string} message The error message.
   * @param {string} [kind] `ValueError`, `KeyError` or `IndexError`.
   */
  constructor(message, kind = "ValueError") {
    super(message);
    this.name = "FormatError";
    this.kind = kind;
  }
}

/**
 * Parse a format string the way `string.Formatter().parse()` does.
 *
 * @param {string} template The format string.
 * @returns {Array<{literal: string, field: string|null, spec: string|null, conversion: string|null}>}
 *   The parsed fields.
 */
function parseFormat(template) {
  const result = [];
  let literal = "";
  let index = 0;
  while (index < template.length) {
    const char = template[index];
    if (char === "{" || char === "}") {
      if (template[index + 1] === char) {
        literal += char;
        index += 2;
        continue;
      }
      if (char === "}") throw new FormatError("Single '}' encountered in format string");
      index += 1;
      let depth = 1;
      let body = "";
      while (index < template.length) {
        const inner = template[index];
        if (inner === "{") depth += 1;
        else if (inner === "}") {
          depth -= 1;
          if (depth === 0) break;
        }
        body += inner;
        index += 1;
      }
      if (depth !== 0) throw new FormatError("expected '}' before end of string");
      index += 1;
      let field = body;
      let spec = null;
      let conversion = null;
      const specIndex = findSpecIndex(body);
      if (specIndex !== -1) {
        field = body.slice(0, specIndex);
        spec = body.slice(specIndex + 1);
      }
      const conversionIndex = findConversionIndex(field);
      if (conversionIndex !== -1) {
        conversion = field.slice(conversionIndex + 1);
        field = field.slice(0, conversionIndex);
        if (conversion.length !== 1) throw new FormatError(`expected ':' after conversion specifier`);
      }
      result.push({ literal, field, spec: spec === null ? "" : spec, conversion });
      literal = "";
    } else {
      literal += char;
      index += 1;
    }
  }
  if (literal) result.push({ literal, field: null, spec: null, conversion: null });
  return result;
}

/** Find the top level `:` that starts the format spec. */
function findSpecIndex(body) {
  let depth = 0;
  for (let i = 0; i < body.length; i++) {
    const char = body[i];
    if (char === "[") depth += 1;
    else if (char === "]") depth -= 1;
    else if (char === ":" && depth === 0) return i;
  }
  return -1;
}

/** Find the `!` that starts the conversion. */
function findConversionIndex(field) {
  let depth = 0;
  for (let i = 0; i < field.length; i++) {
    const char = field[i];
    if (char === "[") depth += 1;
    else if (char === "]") depth -= 1;
    else if (char === "!" && depth === 0) return i;
  }
  return -1;
}

/**
 * Resolve a field name such as `a.b[0]` against the arguments.
 *
 * @param {string} field The field name.
 * @param {object} context Mapping of keyword arguments.
 * @param {Array} args Positional arguments.
 * @param {{auto: number}} state Auto numbering state.
 * @returns {*} The resolved value.
 */
function resolveField(field, context, args, state) {
  const match = /^([^.[]*)/.exec(field);
  const first = match[1];
  let rest = field.slice(first.length);
  let value;
  if (first === "") {
    const index = state.auto++;
    if (index >= args.length) throw new FormatError(`Replacement index ${index} out of range`, "IndexError");
    value = args[index];
  } else if (/^\d+$/.test(first)) {
    const index = parseInt(first, 10);
    if (index >= args.length) throw new FormatError(`Replacement index ${index} out of range`, "IndexError");
    value = args[index];
  } else {
    value = lookupKey(context, first);
  }
  while (rest.length) {
    if (rest[0] === ".") {
      const attrMatch = /^\.([^.[]+)/.exec(rest);
      if (!attrMatch) throw new FormatError("Empty attribute in format string");
      value = getAttribute(value, attrMatch[1]);
      rest = rest.slice(attrMatch[0].length);
    } else if (rest[0] === "[") {
      const end = rest.indexOf("]");
      if (end === -1) throw new FormatError("Missing ']' in format string");
      const key = rest.slice(1, end);
      value = getItem(value, key);
      rest = rest.slice(end + 1);
    } else {
      throw new FormatError(`Only '.' or '[' may follow ']' in format string`);
    }
  }
  return value;
}

/** Look up a key in a mapping-like context. */
function lookupKey(context, key) {
  if (context instanceof Map) {
    if (context.has(key)) return context.get(key);
    throw new FormatError(key, "KeyError");
  }
  if (context && typeof context.get === "function" && typeof context.has === "function") {
    if (context.has(key)) return context.get(key);
    throw new FormatError(key, "KeyError");
  }
  if (context && Object.prototype.hasOwnProperty.call(context, key)) return context[key];
  throw new FormatError(key, "KeyError");
}

/** Get an attribute of a value. */
function getAttribute(value, name) {
  if (value !== null && value !== undefined && name in Object(value)) return value[name];
  throw new FormatError(name, "AttributeError");
}

/** Get an item of a value by key or index. */
function getItem(value, key) {
  if (/^\d+$/.test(key)) {
    const index = parseInt(key, 10);
    if (Array.isArray(value)) return value[index];
    if (value instanceof PyTuple) return value.items[index];
  }
  if (value instanceof Map) return value.get(key);
  if (value && typeof value === "object") return value[key];
  throw new FormatError(key, "KeyError");
}

/**
 * Parse a Python format spec.
 *
 * @param {string} spec The format specification.
 * @returns {object} The parsed components.
 */
function parseSpec(spec) {
  const result = {
    fill: null,
    align: null,
    sign: null,
    alternate: false,
    zeroPad: false,
    width: null,
    grouping: null,
    precision: null,
    type: null,
  };
  let index = 0;
  const chars = Array.from(spec);
  if (chars.length >= 2 && "<>=^".includes(chars[1])) {
    result.fill = chars[0];
    result.align = chars[1];
    index = 2;
  } else if (chars.length >= 1 && "<>=^".includes(chars[0])) {
    result.align = chars[0];
    index = 1;
  }
  if (index < chars.length && "+- ".includes(chars[index])) {
    result.sign = chars[index];
    index += 1;
  }
  if (index < chars.length && chars[index] === "z") index += 1;
  if (index < chars.length && chars[index] === "#") {
    result.alternate = true;
    index += 1;
  }
  if (index < chars.length && chars[index] === "0") {
    result.zeroPad = true;
    if (result.fill === null) result.fill = "0";
    if (result.align === null) result.align = "=";
    index += 1;
  }
  let width = "";
  while (index < chars.length && /\d/.test(chars[index])) {
    width += chars[index];
    index += 1;
  }
  if (width) result.width = parseInt(width, 10);
  if (index < chars.length && (chars[index] === "," || chars[index] === "_")) {
    result.grouping = chars[index];
    index += 1;
  }
  if (index < chars.length && chars[index] === ".") {
    index += 1;
    let precision = "";
    while (index < chars.length && /\d/.test(chars[index])) {
      precision += chars[index];
      index += 1;
    }
    result.precision = parseInt(precision || "0", 10);
  }
  if (index < chars.length) {
    result.type = chars[index];
    index += 1;
  }
  if (index !== chars.length) throw new FormatError(`Invalid format specifier '${spec}'`);
  return result;
}

/** Pad text according to the alignment of a parsed spec. */
function padText(text, parsed, defaultAlign, numericPrefix = "") {
  const width = parsed.width;
  const fill = parsed.fill === null ? " " : parsed.fill;
  const align = parsed.align === null ? defaultAlign : parsed.align;
  const full = numericPrefix + text;
  if (width === null || Array.from(full).length >= width) return full;
  const padding = width - Array.from(full).length;
  if (align === "<") return full + fill.repeat(padding);
  if (align === ">") return fill.repeat(padding) + full;
  if (align === "=") return numericPrefix + fill.repeat(padding) + text;
  const left = Math.floor(padding / 2);
  return fill.repeat(left) + full + fill.repeat(padding - left);
}

/** Add thousands separators to a digit string. */
function groupDigits(digits, separator) {
  let output = "";
  let count = 0;
  for (let i = digits.length - 1; i >= 0; i--) {
    output = digits[i] + output;
    count += 1;
    if (count % 3 === 0 && i !== 0) output = separator + output;
  }
  return output;
}

/** Format a Python integer. */
function formatInt(value, parsed) {
  const type = parsed.type || "d";
  const negative = value < 0n;
  const magnitude = negative ? -value : value;
  let digits;
  let prefix = "";
  switch (type) {
    case "d":
    case "n":
      digits = magnitude.toString(10);
      break;
    case "b":
      digits = magnitude.toString(2);
      if (parsed.alternate) prefix = "0b";
      break;
    case "o":
      digits = magnitude.toString(8);
      if (parsed.alternate) prefix = "0o";
      break;
    case "x":
      digits = magnitude.toString(16);
      if (parsed.alternate) prefix = "0x";
      break;
    case "X":
      digits = magnitude.toString(16).toUpperCase();
      if (parsed.alternate) prefix = "0X";
      break;
    case "c":
      return padText(String.fromCodePoint(Number(value)), parsed, "<");
    case "e":
    case "E":
    case "f":
    case "F":
    case "g":
    case "G":
    case "%":
      return formatFloat(Number(value), parsed);
    default:
      throw new FormatError(`Unknown format code '${type}' for object of type 'int'`);
  }
  if (parsed.grouping) digits = groupDigits(digits, parsed.grouping === "," ? "," : "_");
  let sign = "";
  if (negative) sign = "-";
  else if (parsed.sign === "+") sign = "+";
  else if (parsed.sign === " ") sign = " ";
  if (parsed.zeroPad && parsed.width !== null && parsed.align === "=") {
    const target = parsed.width - sign.length - prefix.length;
    while (digits.length < target) digits = "0" + digits;
  }
  return padText(digits, parsed, ">", sign + prefix);
}

/** Format a Python float. */
function formatFloat(value, parsed) {
  const type = parsed.type;
  let precision = parsed.precision;
  let text;
  const negative = value < 0 || Object.is(value, -0);
  const magnitude = Math.abs(value);
  if (!Number.isFinite(magnitude)) {
    text = Number.isNaN(magnitude) ? "nan" : "inf";
    if (type && "EFG".includes(type)) text = text.toUpperCase();
    let signText = negative && !Number.isNaN(magnitude) ? "-" : parsed.sign === "+" ? "+" : parsed.sign === " " ? " " : "";
    return padText(text, { ...parsed, fill: parsed.fill === "0" ? " " : parsed.fill }, ">", signText);
  }
  if (type === "f" || type === "F") {
    text = magnitude.toFixed(precision === null ? 6 : precision);
  } else if (type === "e" || type === "E") {
    text = magnitude.toExponential(precision === null ? 6 : precision);
    text = fixExponent(text);
    if (type === "E") text = text.toUpperCase();
  } else if (type === "%") {
    text = (magnitude * 100).toFixed(precision === null ? 6 : precision) + "%";
  } else if (type === "g" || type === "G" || type === "n") {
    text = formatGeneral(magnitude, precision === null ? 6 : precision === 0 ? 1 : precision, parsed.alternate);
    if (type === "G") text = text.toUpperCase();
  } else {
    text = precision === null ? floatRepr(magnitude) : formatGeneral(magnitude, precision, parsed.alternate);
  }
  if (parsed.grouping && !text.includes("e")) {
    const [intPart, fracPart] = text.split(".");
    const grouped = groupDigits(intPart, parsed.grouping === "," ? "," : "_");
    text = fracPart === undefined ? grouped : `${grouped}.${fracPart}`;
  }
  let sign = "";
  if (negative) sign = "-";
  else if (parsed.sign === "+") sign = "+";
  else if (parsed.sign === " ") sign = " ";
  if (parsed.zeroPad && parsed.width !== null && parsed.align === "=") {
    const target = parsed.width - sign.length;
    while (text.length < target) text = "0" + text;
  }
  return padText(text, parsed, ">", sign);
}

/** Make a JavaScript exponential string look like Python's. */
function fixExponent(text) {
  return text.replace(/e([+-])(\d)$/, "e$10$2");
}

/** Format a float using Python's general format. */
function formatGeneral(value, precision, alternate) {
  if (value === 0) return alternate ? "0." + "0".repeat(Math.max(0, precision - 1)) : "0";
  const exponent = Math.floor(Math.log10(Math.abs(value)));
  let text;
  if (exponent < -4 || exponent >= precision) {
    text = value.toExponential(Math.max(0, precision - 1));
    if (!alternate) text = text.replace(/\.?0+e/, "e");
    text = fixExponent(text);
  } else {
    text = value.toFixed(Math.max(0, precision - 1 - exponent));
    if (!alternate && text.includes(".")) text = text.replace(/\.?0+$/, "");
  }
  return text;
}

/**
 * Format a single value with a Python format spec.
 *
 * @param {*} value The value to format.
 * @param {string} spec The format specification.
 * @returns {string} The formatted value.
 */
function formatValue(value, spec) {
  if (value !== null && value !== undefined && typeof value.__format__ === "function") {
    return value.__format__(spec);
  }
  const parsed = parseSpec(spec);
  if (typeof value === "bigint") return formatInt(value, parsed);
  if (typeof value === "boolean") {
    if (parsed.type && "bcdoxXneEfFg%G".includes(parsed.type)) return formatInt(value ? 1n : 0n, parsed);
    return padText(value ? "True" : "False", parsed, "<");
  }
  if (typeof value === "number") {
    if (parsed.type === "d" || parsed.type === "b" || parsed.type === "o" || parsed.type === "x" || parsed.type === "X") {
      if (!Number.isInteger(value)) {
        throw new FormatError(`Unknown format code '${parsed.type}' for object of type 'float'`);
      }
      return formatInt(BigInt(value), parsed);
    }
    return formatFloat(value, parsed);
  }
  const text = pyStr(value);
  if (parsed.precision !== null) {
    return padText(Array.from(text).slice(0, parsed.precision).join(""), parsed, "<");
  }
  return padText(text, parsed, "<");
}

/**
 * Python's `str.format`.
 *
 * @param {string} template The format string.
 * @param {object|Map} context Keyword arguments.
 * @param {Array} [args] Positional arguments.
 * @returns {string} The formatted string.
 */
function pyFormat(template, context = {}, args = []) {
  const state = { auto: 0 };
  let output = "";
  for (const part of parseFormat(template)) {
    output += part.literal;
    if (part.field === null) continue;
    const value = resolveField(part.field, context, args, state);
    let converted = value;
    if (part.conversion === "r") converted = pyRepr(value);
    else if (part.conversion === "s") converted = pyStr(value);
    else if (part.conversion === "a") converted = pyAscii(value);
    else if (part.conversion !== null) {
      throw new FormatError(`Unknown conversion specifier ${part.conversion}`);
    }
    let spec = part.spec || "";
    if (spec.includes("{")) {
      let nested = "";
      for (const specPart of parseFormat(spec)) {
        nested += specPart.literal;
        if (specPart.field === null) continue;
        nested += pyStr(resolveField(specPart.field, context, args, state));
      }
      spec = nested;
    }
    output += formatValue(converted, spec);
  }
  return output;
}

/**
 * The field names used by a format string, as `string.Formatter().parse()` reports them.
 *
 * @param {string} template The format string.
 * @returns {string[]} The non-empty field names.
 */
function formatFieldNames(template) {
  return parseFormat(template)
    .filter((part) => part.field)
    .map((part) => part.field);
}

module.exports = { pyFormat, formatValue, parseFormat, parseSpec, formatFieldNames, FormatError };
