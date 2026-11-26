"use strict";

/**
 * Python values are modelled as follows:
 *
 * - `str` is a JavaScript string,
 * - `int` is a `BigInt` (Python integers are arbitrary precision),
 * - `float` is a JavaScript number,
 * - `bool` is a boolean, `None` is `null`,
 * - `list` is an array, `tuple` is a {@link PyTuple}, `dict` is a plain object.
 */

/** A Python tuple. */
class PyTuple {
  /** @param {Array} items The tuple items. */
  constructor(items = []) {
    this.items = Array.from(items);
  }

  /** @returns {number} The number of items. */
  get length() {
    return this.items.length;
  }

  /** Iterate the items. */
  [Symbol.iterator]() {
    return this.items[Symbol.iterator]();
  }

  /** @returns {Array} The items as an array. */
  toArray() {
    return this.items.slice();
  }
}

/**
 * Build a tuple.
 *
 * @param {Iterable} items The items.
 * @returns {PyTuple} The tuple.
 */
function tuple(items) {
  return new PyTuple(Array.from(items || []));
}

/** Is the value a Python mapping (plain object)? */
function isDict(value) {
  return (
    value !== null &&
    typeof value === "object" &&
    !Array.isArray(value) &&
    !(value instanceof PyTuple) &&
    (Object.getPrototypeOf(value) === Object.prototype || Object.getPrototypeOf(value) === null)
  );
}

/** Is the value a Python integer? */
function isInt(value) {
  return typeof value === "bigint";
}

/** Is the value a Python float? */
function isFloat(value) {
  return typeof value === "number";
}

module.exports = { PyTuple, tuple, isDict, isInt, isFloat };
