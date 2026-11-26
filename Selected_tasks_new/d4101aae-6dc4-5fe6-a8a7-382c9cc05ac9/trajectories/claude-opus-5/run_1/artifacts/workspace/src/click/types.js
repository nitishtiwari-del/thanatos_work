"use strict";

const { BadParameter } = require("./errors");
const { pyRepr } = require("../py/repr");

/** Base class for click parameter types. */
class ParamType {
  /** @param {string} name The type name used in metavars. */
  constructor(name) {
    this.name = name;
    this.envvarListSplitter = null;
    this.isComposite = false;
  }

  /** @returns {string|null} The metavar the type provides, if any. */
  getMetavar() {
    return null;
  }

  /**
   * Convert a value, failing with a {@link BadParameter} error.
   *
   * @param {*} value The value to convert.
   * @param {object|null} param The parameter.
   * @param {object|null} ctx The context.
   * @returns {*} The converted value.
   */
  convert(value) {
    return value;
  }

  /** Raise a {@link BadParameter} error. */
  fail(message, param, ctx) {
    throw new BadParameter(message, ctx, param);
  }

  /**
   * Split an environment variable value for multi-value parameters.
   *
   * @param {string} rv The raw value.
   * @returns {string[]} The split values.
   */
  splitEnvvarValue(rv) {
    const text = rv || "";
    if (this.envvarListSplitter === null) {
      const trimmed = text.trim();
      return trimmed === "" ? [] : trimmed.split(/\s+/);
    }
    return text.split(this.envvarListSplitter);
  }
}

/** The `STRING` type. */
class StringParamType extends ParamType {
  constructor() {
    super("text");
  }

  /** @returns {string} The value as a string. */
  convert(value) {
    return typeof value === "string" ? value : String(value);
  }
}

const BOOL_STATES = {
  "1": true,
  "0": false,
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

/** The `BOOL` type. */
class BoolParamType extends ParamType {
  constructor() {
    super("boolean");
  }

  /**
   * Convert a string to a boolean the way click does.
   *
   * @param {string|boolean} value The value.
   * @returns {boolean|null} The boolean, or `null` when unrecognized.
   */
  static strToBool(value) {
    if (typeof value === "boolean") return value;
    const normalized = String(value).trim().toLowerCase();
    return Object.prototype.hasOwnProperty.call(BOOL_STATES, normalized) ? BOOL_STATES[normalized] : null;
  }

  /** @returns {boolean} The converted boolean. */
  convert(value, param, ctx) {
    const normalized = BoolParamType.strToBool(value);
    if (normalized === null) {
      this.fail(
        `${pyRepr(value)} is not a valid boolean. Recognized values: ${Object.keys(BOOL_STATES).sort().join(", ")}`,
        param,
        ctx
      );
    }
    return normalized;
  }
}

/** The `INT` type. */
class IntParamType extends ParamType {
  constructor() {
    super("integer");
  }

  /** @returns {bigint} The converted integer. */
  convert(value, param, ctx) {
    if (typeof value === "bigint") return value;
    const text = String(value).trim();
    if (!/^[+-]?\d+$/.test(text)) {
      this.fail(`${pyRepr(value)} is not a valid ${this.name}.`, param, ctx);
    }
    return BigInt(text);
  }
}

/** The `IntRange` type. */
class IntRange extends IntParamType {
  /**
   * @param {bigint|null} [min] The lower bound.
   * @param {bigint|null} [max] The upper bound.
   * @param {{minOpen?: boolean, maxOpen?: boolean, clamp?: boolean}} [options] Range options.
   */
  constructor(min = null, max = null, options = {}) {
    super();
    this.name = "integer range";
    this.min = min;
    this.max = max;
    this.minOpen = options.minOpen ?? false;
    this.maxOpen = options.maxOpen ?? false;
    this.clamp = options.clamp ?? false;
  }

  /** @returns {bigint} The converted and range-checked integer. */
  convert(value, param, ctx) {
    const rv = super.convert(value, param, ctx);
    const ltMin = this.min !== null && (this.minOpen ? rv <= this.min : rv < this.min);
    const gtMax = this.max !== null && (this.maxOpen ? rv >= this.max : rv > this.max);
    if (this.clamp) {
      if (this.min !== null && ltMin) return this.minOpen ? this.min + 1n : this.min;
      if (this.max !== null && gtMax) return this.maxOpen ? this.max - 1n : this.max;
    }
    if (ltMin || gtMax) {
      this.fail(`${rv} is not in the range ${this.describeRange()}.`, param, ctx);
    }
    return rv;
  }

  /** @returns {string} The range description used in help text. */
  describeRange() {
    if (this.min === null) return `x${this.maxOpen ? "<" : "<="}${this.max}`;
    if (this.max === null) return `x${this.minOpen ? ">" : ">="}${this.min}`;
    return `${this.min}${this.minOpen ? "<" : "<="}x${this.maxOpen ? "<" : "<="}${this.max}`;
  }
}

/** The `Choice` type. */
class Choice extends ParamType {
  /**
   * @param {string[]} choices The allowed values.
   * @param {boolean} [caseSensitive] Compare case sensitively.
   */
  constructor(choices, caseSensitive = true) {
    super("choice");
    this.choices = choices;
    this.caseSensitive = caseSensitive;
  }

  /** Normalize a choice for comparison. */
  normalizeChoice(choice) {
    const normalized = String(choice);
    return this.caseSensitive ? normalized : normalized.toLowerCase();
  }

  /** @returns {string} The metavar listing the choices. */
  getMetavar(param) {
    const choicesStr = this.choices.join("|");
    if (param && param.required && param.paramTypeName === "argument") return `{${choicesStr}}`;
    return `[${choicesStr}]`;
  }

  /** @returns {string} The chosen value. */
  convert(value, param, ctx) {
    const normedValue = this.normalizeChoice(value);
    for (const choice of this.choices) {
      if (this.normalizeChoice(choice) === normedValue) return choice;
    }
    this.fail(this.getInvalidChoiceMessage(value), param, ctx);
    return null;
  }

  /** @returns {string} The error message for an invalid choice. */
  getInvalidChoiceMessage(value) {
    const choicesStr = this.choices.map((choice) => pyRepr(choice)).join(", ");
    if (this.choices.length === 1) return `${pyRepr(value)} is not ${choicesStr}.`;
    return `${pyRepr(value)} is not one of ${choicesStr}.`;
  }
}

const STRING = new StringParamType();
const BOOL = new BoolParamType();
const INT = new IntParamType();

module.exports = { ParamType, StringParamType, BoolParamType, IntParamType, IntRange, Choice, STRING, BOOL, INT };
