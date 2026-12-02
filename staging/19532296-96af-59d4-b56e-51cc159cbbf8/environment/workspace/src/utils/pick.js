// The pick util, re-created faithfully and offline.
//
// pick copies only the allowed keys, in the allowed-list order, and drops every
// other key. The order of the returned object follows the allowed list, never
// the order the keys appeared in the source object.

'use strict';

function pick(object, keys) {
  const out = {};
  for (const key of keys) {
    if (object && Object.prototype.hasOwnProperty.call(object, key)) {
      out[key] = object[key];
    }
  }
  return out;
}

module.exports = { pick };
