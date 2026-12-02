'use strict'

// Record-shaping surface for pinolog.
//
// The field order and the number rendering here are the observable contract of
// the logger, so they are written out explicitly rather than left to a default.

const { levelValue } = require('./levels')

// utf16Length counts UTF-16 code units, exactly as String.prototype.length does,
// so an astral-plane character counts as two units.
function utf16Length (text) {
  return text.length
}

// applyRedaction removes each named path from the bindings. A path that is not
// present leaves the object untouched: an absent key stays absent, it is never
// rewritten as null.
function applyRedaction (bindings, redactPaths) {
  const out = {}
  for (const key of Object.keys(bindings)) {
    if (redactPaths.indexOf(key) === -1) {
      out[key] = bindings[key]
    }
  }
  return out
}

// shape builds one pino-shaped record. Keys are emitted in first-seen order:
// level, then the inherited bindings in the order they were bound, then msg and
// msglen and elapsed. JSON.stringify walks the object in insertion order, so
// the serialized key order is exactly this order.
function shape (event, bindings, redactPaths) {
  const level = levelValue(event.level)
  const record = {}
  record.level = level
  const kept = applyRedaction(bindings, redactPaths)
  for (const key of Object.keys(kept)) {
    record[key] = kept[key]
  }
  record.msg = event.msg
  record.msglen = utf16Length(event.msg)
  record.elapsed = event.elapsed
  return record
}

module.exports = { shape, utf16Length, applyRedaction }
