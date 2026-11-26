'use strict';

/**
 * An exception that behaves like a CPython one: it carries the type name used
 * in a traceback ("ValueError", "re.error", ...) and the text str() gives.
 */
class PyError extends Error {
  constructor(type, message) {
    super(`${type}: ${message}`);
    this.pyType = type;
    this.pyMessage = message;
  }
}

/** str(exception) for both python-like and plain JavaScript errors. */
function pyStr(err) {
  if (err instanceof PyError) return err.pyMessage;
  return String(err && err.message !== undefined ? err.message : err);
}

module.exports = { PyError, pyStr };
