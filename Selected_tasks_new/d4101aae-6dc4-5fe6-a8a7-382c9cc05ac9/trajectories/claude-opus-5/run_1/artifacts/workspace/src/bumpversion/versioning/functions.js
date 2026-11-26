"use strict";

const re = require("../../py/re");
const { PyDateTime } = require("../../py/datetime");
const { pyFormat } = require("../../py/format");
const { pyRepr } = require("../../py/repr");
const { getDatetimeInfo } = require("../context");

/** Raised where Python raises `ValueError` in the version part functions. */
class ValueErrorPy extends Error {
  /** @param {string} message The error message. */
  constructor(message) {
    super(message);
    this.name = "ValueError";
  }
}

/** Base class for a version part function. */
class PartFunction {
  /**
   * Increase the value.
   *
   * @param {string} value The current value.
   * @returns {string} The new value.
   */
  bump(value) {
    throw new Error("NotImplementedError");
  }

  /**
   * Raise a `ValueError` if the value can't be explicitly set on this part.
   *
   * @param {string} value The value to validate.
   */
  validate(value) {
    return null;
  }
}

/** Provides an independent function for version parts. */
class IndependentFunction extends PartFunction {
  /** @param {string|number|null} [value] The fixed value. */
  constructor(value = null) {
    super();
    const text = value === null || value === undefined ? "" : String(value);
    this.firstValue = text;
    this.optionalValue = text;
    this.independent = true;
    this.alwaysIncrement = false;
  }

  /** @returns {string} The given value or the optional value. */
  bump(value = null) {
    return value || this.optionalValue;
  }
}

/** Provides a CalVer function for version parts. */
class CalVerFunction extends PartFunction {
  /** @param {string} calverFormat The CalVer format string. */
  constructor(calverFormat) {
    super();
    this.independent = false;
    this.calverFormat = calverFormat;
    this.firstValue = this.bump();
    this.optionalValue = "There isn't an optional value for CalVer.";
    this.alwaysIncrement = true;
  }

  /** @returns {string} The current date rendered with the CalVer format. */
  bump() {
    return pyFormat(this.calverFormat, getDatetimeInfo(PyDateTime.now()));
  }

  /** CalVer values come from the date and can't be set explicitly. */
  validate() {
    throw new ValueErrorPy("A CalVer part is based on the date and cannot be set to a specific value.");
  }
}

const FIRST_NUMERIC = re.compile("(?P<prefix>[^-0-9]*)(?P<number>-?\\d+)(?P<suffix>.*)");

/** Provides a numeric function for version parts. */
class NumericFunction extends PartFunction {
  /**
   * @param {string|number|null} [optionalValue] The optional value.
   * @param {string|number|null} [firstValue] The first value.
   */
  constructor(optionalValue = null, firstValue = null) {
    super();
    if (firstValue !== null && firstValue !== undefined && !FIRST_NUMERIC.search(String(firstValue))) {
      throw new ValueErrorPy(`The given first value ${firstValue} does not contain any digit`);
    }
    this.firstValue = String(firstValue || 0);
    this.optionalValue = String(optionalValue || this.firstValue);
    this.independent = false;
    this.alwaysIncrement = false;
  }

  /**
   * Increase the first numerical value by one.
   *
   * @param {string|number} value The current value.
   * @returns {string} The bumped value.
   */
  bump(value) {
    const match = FIRST_NUMERIC.search(String(value));
    if (!match) throw new ValueErrorPy(`The given value ${value} does not contain any digit`);
    const [, partPrefix, partNumeric, partSuffix] = match.groups;
    if (BigInt(partNumeric) < BigInt(this.firstValue)) {
      throw new ValueErrorPy(
        `The given value ${value} is lower than the first value ${this.firstValue} and cannot be bumped.`
      );
    }
    const bumpedNumeric = BigInt(partNumeric) + 1n;
    return `${partPrefix}${bumpedNumeric}${partSuffix}`;
  }

  /** Raise a `ValueError` if the value has no digit or is lower than the first value. */
  validate(value) {
    const match = FIRST_NUMERIC.search(String(value));
    if (!match) throw new ValueErrorPy(`The given value ${value} does not contain any digit`);
    if (BigInt(match.group("number")) < BigInt(this.firstValue)) {
      throw new ValueErrorPy(`The given value ${value} is lower than the first value ${this.firstValue}.`);
    }
  }
}

/** Provides a values-list based function for version parts. */
class ValuesFunction extends PartFunction {
  /**
   * @param {string[]} values The possible values.
   * @param {string|null} [optionalValue] The optional value.
   * @param {string|null} [firstValue] The first value.
   */
  constructor(values, optionalValue = null, firstValue = null) {
    super();
    if (!values || !values.length) throw new ValueErrorPy("Version part values cannot be empty");
    this._values = values;
    this.independent = false;
    this.alwaysIncrement = false;
    let optional = optionalValue;
    if (optional === null || optional === undefined) optional = values[0];
    if (!values.includes(optional)) {
      throw new ValueErrorPy(`Optional value ${optional} must be included in values ${pyRepr(values)}`);
    }
    this.optionalValue = optional;
    let first = firstValue;
    if (!first) first = values[0];
    if (!values.includes(first)) {
      throw new ValueErrorPy(`First value ${first} must be included in values ${pyRepr(values)}`);
    }
    this.firstValue = first;
  }

  /**
   * Return the item after `value` in the list.
   *
   * @param {string} value The current value.
   * @returns {string} The next value.
   */
  bump(value) {
    const index = this._values.indexOf(value);
    const next = index === -1 ? undefined : this._values[index + 1];
    if (next === undefined) {
      throw new ValueErrorPy(
        `The part has already the maximum value among ${pyRepr(this._values)} and cannot be bumped.`
      );
    }
    return next;
  }

  /** Raise a `ValueError` if the value isn't one of the configured values. */
  validate(value) {
    if (!this._values.includes(value)) {
      throw new ValueErrorPy(`The value ${pyRepr(value)} must be one of ${pyRepr(this._values)}.`);
    }
  }
}

module.exports = {
  PartFunction,
  IndependentFunction,
  CalVerFunction,
  NumericFunction,
  ValuesFunction,
  ValueErrorPy,
  FIRST_NUMERIC,
};
