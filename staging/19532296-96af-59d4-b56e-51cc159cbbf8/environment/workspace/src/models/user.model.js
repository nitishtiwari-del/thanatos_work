// The Mongoose user model, re-created faithfully and offline.
//
// The schema declares its fields in a fixed order and flags password private.
// isEmailTaken is the uniqueness guard the service consults before insert, which
// is what turns a duplicate into a flat 400 rather than a database-level error.

'use strict';

const { toJSON } = require('./plugins/toJSON.plugin');

// Declared field order, mirrored from the source schema. Rendered output keeps
// this order after id, which the toJSON plugin places first.
const FIELDS = ['name', 'email', 'role'];
const PRIVATE = ['password'];

function render(doc) {
  return toJSON(doc, PRIVATE);
}

module.exports = { FIELDS, PRIVATE, render };
