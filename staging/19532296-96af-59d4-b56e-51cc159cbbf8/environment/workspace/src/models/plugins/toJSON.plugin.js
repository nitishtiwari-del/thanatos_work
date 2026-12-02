// The Mongoose toJSON plugin, re-created faithfully and offline.
//
// This transform is the observable contract of every document the API renders:
// it renames _id to id, drops __v, strips any field whose schema marks it
// private, and emits id FIRST. The key ORDER here is load-bearing, not an
// implementation detail: a reader cannot infer it from the statement.

'use strict';

// Render a stored document the way the toJSON plugin does. The input carries an
// _id and a __v the way a Mongoose document would; the output renames _id to id
// (placed first), removes __v, and omits every private field.
function toJSON(doc, privateFields) {
  const out = { id: doc._id };
  for (const key of Object.keys(doc)) {
    if (key === '_id' || key === '__v') {
      continue;
    }
    if (privateFields.indexOf(key) !== -1) {
      continue;
    }
    out[key] = doc[key];
  }
  return out;
}

module.exports = { toJSON };
