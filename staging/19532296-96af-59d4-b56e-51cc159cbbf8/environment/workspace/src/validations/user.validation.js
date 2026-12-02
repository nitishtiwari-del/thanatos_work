// The Joi validation layer, re-created faithfully and offline.
//
// The validate middleware joins every Joi detail message with ', ' in Joi's own
// field order and answers 400. Each message quotes the field with escaped double
// quotes, exactly as Joi renders it.

'use strict';

// Validate a create body the Joi way. Returns a list of detail messages in Joi
// left-to-right field order; an empty list means the body validated.
function validateCreateUser(body) {
  const details = [];
  const has = (key) => Object.prototype.hasOwnProperty.call(body, key);

  if (!has('name')) {
    details.push('"name" is required');
  } else if (typeof body.name !== 'string' || body.name.length === 0) {
    details.push('"name" is not allowed to be empty');
  }

  if (!has('email')) {
    details.push('"email" is required');
  } else if (typeof body.email !== 'string' || body.email.indexOf('@') === -1) {
    details.push('"email" must be a valid email');
  }

  if (!has('password')) {
    details.push('"password" is required');
  } else if (typeof body.password !== 'string' || body.password.length < 8) {
    details.push('"password" length must be at least 8 characters long');
  }

  if (has('role') && body.role !== 'user' && body.role !== 'admin') {
    details.push('"role" must be one of [user, admin]');
  }

  return details;
}

module.exports = { validateCreateUser };
