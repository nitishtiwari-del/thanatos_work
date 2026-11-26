"use strict";

const { strRepr } = require("./repr");

/** A `pathlib.PosixPath`, which renders as a path but reprs as `PosixPath('...')`. */
class PyPath {
  /** @param {string} value The path. */
  constructor(value) {
    this.value = String(value);
  }

  /** @returns {string} Python's `str()` of the path. */
  __str__() {
    return this.value;
  }

  /** @returns {string} Python's `repr()` of the path. */
  __repr__() {
    return `PosixPath(${strRepr(this.value)})`;
  }

  /**
   * Python's `format()` of the path.
   *
   * @param {string} spec The format specification.
   * @returns {string} The formatted path.
   */
  __format__(spec) {
    const { formatValue } = require("./format");
    return formatValue(this.value, spec);
  }

  /** @returns {string} The path as a string. */
  toString() {
    return this.value;
  }
}

module.exports = { PyPath };
