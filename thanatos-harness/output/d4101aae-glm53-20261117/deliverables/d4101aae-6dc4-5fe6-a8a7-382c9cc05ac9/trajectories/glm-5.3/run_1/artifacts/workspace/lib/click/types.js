/**
 * Parameter types and the Parameter/Option/Argument classes, mirroring
 * click 8.5's behaviour for type conversion, metavar generation and defaults.
 */

const { UNSET, BadParameter } = require("./core.js");

/**
 * A boolean conversion table matching click's BoolParamType.bool_states.
 */
const BOOL_STATES = {
  1: true,
  0: false,
  yes: true,
  no: false,
  true: true,
  false: false,
  on: true,
  off: false,
  t: true,
  f: false,
  y: true,
  n: false,
  "": false,
};

/**
 * The base parameter type.
 */
class ParamType {
  /**
   * @param {string} [name] The type name, used for metavars and errors.
   */
  constructor(name = "text") {
    this.name = name;
  }

  /**
   * Get the metavar for a parameter of this type.
   *
   * @param {Parameter} param The parameter.
   * @param {Context} ctx The context.
   * @returns {string|null} The metavar, or null to derive from the name.
   */
  // eslint-disable-next-line no-unused-vars
  getMetavar(param, ctx) {
    return null;
  }

  /**
   * Convert a value, raising BadParameter on failure.
   *
   * @param {*} value The value to convert.
   * @param {Parameter} param The parameter.
   * @param {Context} ctx The context.
   * @returns {*} The converted value.
   */
  convert(value, param, ctx) {
    return value;
  }

  /**
   * Fail with a click-style error message.
   *
   * @param {string} message The message.
   * @param {Parameter} param The parameter.
   * @param {Context} ctx The context.
   * @returns {never}
   */
  fail(message, param, ctx) {
    throw new BadParameter(message, { param, ctx });
  }

  /**
   * Split an environment variable value for multi-value parameters.
   *
   * @param {string} separator The separator.
   * @returns {Array<string>} The split values.
   */
  splitEnvvarValue(separator = ",") {
    throw new Error("not implemented");
  }
}

/**
 * A string parameter type.
 */
class StringParamType extends ParamType {
  /**
   * Create the type.
   */
  constructor() {
    super("text");
  }

  /**
   * Split an envvar value on whitespace (Python's str.split()).
   *
   * @param {string} [separator] Unused.
   * @returns {Array<string>} The split values.
   */
  splitEnvvarValue(separator = undefined) {
    throw new Error("not implemented");
  }
}

/**
 * A boolean parameter type.
 */
class BoolParamType extends ParamType {
  /**
   * Create the type.
   */
  constructor() {
    super("boolean");
  }

  /**
   * Convert a string to a boolean, or null when unrecognized.
   *
   * @param {string|boolean} value The value.
   * @returns {boolean|null} The boolean, or null.
   */
  static strToBool(value) {
    if (typeof value === "boolean") return value;
    if (typeof value !== "string") return null;
    return BOOL_STATES[value.trim().toLowerCase()] ?? null;
  }

  /**
   * Convert a value, failing with click's message on unrecognized input.
   *
   * @param {*} value The value.
   * @param {Parameter} param The parameter.
   * @param {Context} ctx The context.
   * @returns {boolean} The boolean.
   */
  convert(value, param, ctx) {
    const normalized = BoolParamType.strToBool(value);
    if (normalized === null) {
      const states = Object.keys(BOOL_STATES).sort();
      this.fail(`${repr(value)} is not a valid boolean. Recognized values: ${states.join(", ")}`, param, ctx);
    }
    return normalized;
  }
}

/**
 * A float parameter type.
 */
class FloatParamType extends ParamType {
  /**
   * Create the type.
   */
  constructor() {
    super("float");
  }
}

/**
 * An integer parameter type.
 */
class IntParamType extends ParamType {
  /**
   * Create the type.
   */
  constructor() {
    super("integer");
  }

  /**
   * Convert a value to an integer, mirroring Python's int() parsing.
   *
   * @param {*} value The value.
   * @param {Parameter} param The parameter.
   * @param {Context} ctx The context.
   * @returns {number} The integer.
   */
  convert(value, param, ctx) {
    if (typeof value === "number" && Number.isInteger(value)) return value;
    const parsed = parseIntStrict(value);
    if (parsed === null) {
      this.fail(`${repr(value)} is not a valid ${this.name}.`, param, ctx);
    }
    return parsed;
  }
}

/**
 * A ranged integer parameter type (click's IntRange).
 */
class IntRange extends IntParamType {
  /**
   * @param {object} [opts] Range options.
   * @param {number} [opts.min] The minimum.
   * @param {number} [opts.max] The maximum.
   * @param {boolean} [opts.minOpen] Whether the minimum is exclusive.
   * @param {boolean} [opts.maxOpen] Whether the maximum is exclusive.
   * @param {boolean} [opts.clamp] Whether to clamp out-of-range values.
   */
  constructor({ min = null, max = null, minOpen = false, maxOpen = false, clamp = false } = {}) {
    super();
    this.name = "integer range";
    this.min = min;
    this.max = max;
    this.minOpen = minOpen;
    this.maxOpen = maxOpen;
    this.clamp = clamp;
  }

  /**
   * Describe the range as click does in help text.
   *
   * @returns {string} The range description.
   */
  describeRange() {
    if (this.min === null) {
      const op = this.maxOpen ? "<" : "<=";
      return `x${op}${this.max}`;
    }
    if (this.max === null) {
      const op = this.minOpen ? ">" : ">=";
      return `x${op}${this.min}`;
    }
    const lop = this.minOpen ? "<" : "<=";
    const rop = this.maxOpen ? "<" : "<=";
    return `${this.min}${lop}x${rop}${this.max}`;
  }

  /**
   * Convert and check the range.
   *
   * @param {*} value The value.
   * @param {Parameter} param The parameter.
   * @param {Context} ctx The context.
   * @returns {number} The integer.
   */
  convert(value, param, ctx) {
    const rv = super.convert(value, param, ctx);
    const ltMin = this.min !== null && (this.minOpen ? rv <= this.min : rv < this.min);
    const gtMax = this.max !== null && (this.maxOpen ? rv >= this.max : rv > this.max);
    if (ltMin || gtMax) {
      this.fail(`${rv} is not in the range ${this.describeRange()}.`, param, ctx);
    }
    return rv;
  }
}

/**
 * A choice parameter type.
 */
class Choice extends ParamType {
  /**
   * @param {Array<string>} choices The allowed values.
   * @param {object} [opts] Options.
   * @param {boolean} [opts.caseSensitive] Whether matching is case sensitive.
   */
  constructor(choices, { caseSensitive = true } = {}) {
    super("choice");
    this.choices = choices;
    this.caseSensitive = caseSensitive;
  }

  /**
   * The normalized choice mapping.
   *
   * @param {Context} [ctx] The context.
   * @returns {Map<string, string>} Normalized value to original value.
   */
  normalizedMapping(ctx = null) {
    const mapping = new Map();
    for (const choice of this.choices) {
      const normed = this.caseSensitive ? choice : choice.toLowerCase();
      if (!mapping.has(normed)) mapping.set(normed, choice);
    }
    return mapping;
  }

  /**
   * Get the metavar listing the choices.
   *
   * @param {Parameter} param The parameter.
   * @param {Context} ctx The context.
   * @returns {string} The metavar.
   */
  getMetavar(param, ctx) {
    const choicesStr = [...this.normalizedMapping(ctx).values()].join("|");
    return `[${choicesStr}]`;
  }

  /**
   * Convert a value, failing with click's message when not a choice.
   *
   * @param {*} value The value.
   * @param {Parameter} param The parameter.
   * @param {Context} ctx The context.
   * @returns {string} The chosen value.
   */
  convert(value, param, ctx) {
    let normedValue = String(value);
    if (!this.caseSensitive) normedValue = normedValue.toLowerCase();
    const mapping = this.normalizedMapping(ctx);
    if (mapping.has(normedValue)) return mapping.get(normedValue);
    const choices = [...mapping.values()].map((c) => repr(c)).join(", ");
    this.fail(`${repr(value)} is not one of ${choices}.`, param, ctx);
  }
}

/**
 * Python's repr of a value for error messages.
 *
 * @param {*} value The value.
 * @returns {string} The repr.
 */
function repr(value) {
  if (typeof value === "string") {
    if (value.includes("'") && !value.includes('"')) return `"${value}"`;
    return `'${value}'`;
  }
  return String(value);
}

/**
 * Parse an integer like Python's int(): optional whitespace, sign and digits.
 *
 * @param {*} value The value.
 * @returns {number|null} The integer, or null if invalid.
 */
function parseIntStrict(value) {
  if (typeof value !== "string") return null;
  const match = /^\s*[+-]?\d+\s*$/.exec(value);
  if (match === null) return null;
  return parseInt(value, 10);
}

module.exports = {
  BOOL_STATES,
  BoolParamType,
  Choice,
  FloatParamType,
  IntParamType,
  IntRange,
  ParamType,
  StringParamType,
  parseIntStrict,
  repr,
  UNSET,
};
