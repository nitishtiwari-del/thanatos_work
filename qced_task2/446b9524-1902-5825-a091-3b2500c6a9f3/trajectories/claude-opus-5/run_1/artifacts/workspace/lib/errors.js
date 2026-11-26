'use strict';

/**
 * Errors that mirror the Python exceptions the original tool let escape.
 *
 * The original is a script without a top level handler, so these conditions
 * end the process with a traceback whose last line is "<name>: <message>".
 * `pythonName` therefore carries the fully qualified Python name.
 */
class PythonError extends Error {
  constructor(pythonName, message) {
    super(message);
    this.pythonName = pythonName;
  }

  get pythonLine() {
    return `${this.pythonName}: ${this.message}`;
  }
}

/** Raised where Python would raise IndexError, e.g. out of range indexing. */
class IndexError extends PythonError {
  constructor(message) {
    super('IndexError', message);
  }
}

/** Raised where Python would raise AttributeError. */
class AttributeError extends PythonError {
  constructor(message) {
    super('AttributeError', message);
  }
}

/** re.error: an invalid regular expression, reported with its position. */
class ReError extends PythonError {
  constructor(message, pattern, pos) {
    super('re.error', pos === undefined ? message : `${message} at position ${pos}`);
    this.msg = message;
    this.pattern = pattern;
    this.pos = pos;
  }
}

/** xml.etree.ElementTree.ParseError, as raised through the expat parser. */
class ParseError extends PythonError {
  constructor(reason, line, column) {
    super('xml.etree.ElementTree.ParseError', `${reason}: line ${line}, column ${column}`);
    this.reason = reason;
    this.line = line;
    this.column = column;
  }
}

module.exports = { PythonError, IndexError, AttributeError, ReError, ParseError };
