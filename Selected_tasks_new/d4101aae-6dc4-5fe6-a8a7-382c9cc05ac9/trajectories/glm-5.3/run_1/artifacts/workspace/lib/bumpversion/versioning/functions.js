/**
 * Generators for version parts, mirroring `bumpversion/versioning/functions.py`.
 */

const { compile: reCompile } = require("../../py/regex.js");
const { pyRepr } = require("../../py/values.js");
const { getDatetimeInfo } = require("../context.js");
const { PyValueError } = require("../exceptions.js");

/**
 * The base class for a version part function.
 */
class PartFunction {
  constructor() {
    this.firstValue = "";
    this.optionalValue = "";
    this.independent = false;
    this.alwaysIncrement = false;
  }

  /**
   * Increase the value.
   *
   * @param {string} value The value.
   * @returns {string} The bumped value.
   */
  bump(value) {
    throw new Error("NotImplementedError");
  }

  /**
   * Raise an error if the value can't be explicitly set on this part.
   *
   * @param {string} value The value.
   */
  validate(value) {
    return null;
  }
}

/**
 * An independent function for version parts: it returns the optional value,
 * which is equal to the first value.
 */
class IndependentFunction extends PartFunction {
  /**
   * @param {string|number|null} [value] The value.
   */
  constructor(value = null) {
    super();
    const val = value === null || value === undefined ? "" : value;
    this.firstValue = String(val);
    this.optionalValue = String(val);
    this.independent = true;
    this.alwaysIncrement = false;
  }

  /**
   * Return the optional value.
   *
   * @param {string|null} [value] The value.
   * @returns {string} The value.
   */
  bump(value = null) {
    return value || this.optionalValue;
  }
}

/**
 * A CalVer function for version parts.
 */
class CalVerFunction extends PartFunction {
  /**
   * @param {string} calverFormat The format string.
   */
  constructor(calverFormat) {
    super();
    this.independent = false;
    this.calverFormat = calverFormat;
    this.firstValue = this.bump();
    this.optionalValue = "There isn't an optional value for CalVer.";
    this.independent = false;
    this.alwaysIncrement = true;
  }

  /**
   * Return the current date formatted with the format string.
   *
   * @param {string|null} [value] The value.
   * @returns {string} The value.
   */
  bump(value = null) {
    const { formatTemplate } = require("../../py/format.js");
    const { pyNow } = require("../../py/values.js");
    return formatTemplate(this.calverFormat, getDatetimeInfo(pyNow()));
  }

  /**
   * CalVer values come from the date and can't be set explicitly.
   *
   * @param {string} value The value.
   */
  validate(value) {
    throw new PyValueError("A CalVer part is based on the date and cannot be set to a specific value.");
  }
}

/** The pattern that finds the first numeric group in a part value. */
const FIRST_NUMERIC = reCompile("(?P<prefix>[^-0-9]*)(?P<number>-?\\d+)(?P<suffix>.*)");

/**
 * A numeric function for version parts.
 *
 * It starts with the provided first value (0 by default) and increases it
 * following the sequence of integer numbers. Alphanumeric parts are supported
 * by altering just the numeric part (e.g. 'r3' -> 'r4').
 */
class NumericFunction extends PartFunction {
  /**
   * @param {string|number|null} [optionalValue] The optional value.
   * @param {string|number|null} [firstValue] The first value.
   */
  constructor(optionalValue = null, firstValue = null) {
    super();
    if (firstValue !== null && firstValue !== undefined && !FIRST_NUMERIC.search(String(firstValue))) {
      throw new PyValueError(`The given first value ${firstValue} does not contain any digit`);
    }
    this.firstValue = String(firstValue || 0);
    this.optionalValue = String(optionalValue || this.firstValue);
    this.independent = false;
    this.alwaysIncrement = false;
  }

  /**
   * Increase the first numerical value by one.
   *
   * @param {string|number} value The value.
   * @returns {string} The bumped value.
   */
  bump(value) {
    const match = FIRST_NUMERIC.search(String(value));
    if (!match) throw new PyValueError(`The given value ${value} does not contain any digit`);
    const partPrefix = match.group("prefix");
    const partNumeric = match.group("number");
    const partSuffix = match.group("suffix");
    if (parseInt(partNumeric, 10) < parseInt(this.firstValue, 10)) {
      throw new PyValueError(`The given value ${value} is lower than the first value ${this.firstValue} and cannot be bumped.`);
    }
    const bumpedNumeric = parseInt(partNumeric, 10) + 1;
    return `${partPrefix}${bumpedNumeric}${partSuffix}`;
  }

  /**
   * Raise an error if the value has no digit or is lower than the first value.
   *
   * @param {string} value The value.
   */
  validate(value) {
    const match = FIRST_NUMERIC.search(String(value));
    if (!match) throw new PyValueError(`The given value ${value} does not contain any digit`);
    if (parseInt(match.group("number"), 10) < parseInt(this.firstValue, 10)) {
      throw new PyValueError(`The given value ${value} is lower than the first value ${this.firstValue}.`);
    }
  }
}

/**
 * A values-list based function for version parts.
 *
 * It is initialized with a list of values and iterates through them when
 * bumping the part.
 */
class ValuesFunction extends PartFunction {
  /**
   * @param {string[]} values The possible values.
   * @param {string|null} [optionalValue] The optional value.
   * @param {string|null} [firstValue] The first value.
   */
  constructor(values, optionalValue = null, firstValue = null) {
    super();
    if (!values || values.length === 0) throw new PyValueError("Version part values cannot be empty");
    this.values = values;
    this.independent = false;
    if (optionalValue === null || optionalValue === undefined) optionalValue = values[0];
    if (!values.includes(optionalValue)) {
      throw new PyValueError(`Optional value ${optionalValue} must be included in values ${pyRepr(values)}`);
    }
    this.optionalValue = optionalValue;
    if (!firstValue) firstValue = values[0];
    if (!values.includes(firstValue)) {
      throw new PyValueError(`First value ${firstValue} must be included in values ${pyRepr(values)}`);
    }
    this.firstValue = firstValue;
    this.alwaysIncrement = false;
  }

  /**
   * Return the item after `value` in the list.
   *
   * @param {string} value The value.
   * @returns {string} The next value.
   */
  bump(value) {
    const index = this.values.indexOf(value);
    if (index === -1 || index + 1 >= this.values.length) {
      throw new PyValueError(`The part has already the maximum value among ${pyRepr(this.values)} and cannot be bumped.`);
    }
    return this.values[index + 1];
  }

  /**
   * Raise an error if the value isn't one of the configured values.
   *
   * @param {string} value The value.
   */
  validate(value) {
    if (!this.values.includes(value)) {
      throw new PyValueError(`The value ${pyRepr(value)} must be one of ${pyRepr(this.values)}.`);
    }
  }
}

module.exports = {
  CalVerFunction,
  IndependentFunction,
  NumericFunction,
  PartFunction,
  ValuesFunction,
  FIRST_NUMERIC,
};
