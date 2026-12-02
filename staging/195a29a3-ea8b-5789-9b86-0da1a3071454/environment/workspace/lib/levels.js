'use strict'

// pino's level taxonomy. The numeric values are the observable contract of the
// serialized record, not an implementation detail: a record's "level" field is
// the number this table assigns, never the name.
const LEVELS = {
  trace: 10,
  debug: 20,
  info: 30,
  warn: 40,
  error: 50,
  fatal: 60
}

function levelValue (name) {
  return Object.prototype.hasOwnProperty.call(LEVELS, name) ? LEVELS[name] : null
}

module.exports = { LEVELS, levelValue }
