// The outgoing-header layer, re-created faithfully and offline.
//
// got lowercases every outgoing header name and preserves the first-seen
// insertion order of the set. The lowercasing and the ordering are the
// observable contract: a sorted order or a preserved casing both diverge.

'use strict';

// Lowercase each header name and keep first-seen order. A later entry for the
// same lowercased name overwrites the value but does NOT move its position.
function lowercaseHeaders(pairs) {
  const order = [];
  const values = Object.create(null);
  for (const pair of pairs) {
    const name = String(pair[0]).toLowerCase();
    if (!Object.prototype.hasOwnProperty.call(values, name)) {
      order.push(name);
    }
    values[name] = String(pair[1]);
  }
  const out = [];
  for (const name of order) {
    out.push([name, values[name]]);
  }
  return out;
}

module.exports = { lowercaseHeaders };
