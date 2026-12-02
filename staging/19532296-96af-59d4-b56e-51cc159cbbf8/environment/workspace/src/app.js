// The Express 4 application: router, error-converter, error-handler and the
// 404 fall-through. The behaviour, envelope, status and header contract here is
// the Express 4 default surface the upstream relies on implicitly.

'use strict';

const { validateCreateUser } = require('./validations/user.validation');
const userModel = require('./models/user.model');
const { paginate } = require('./models/plugins/paginate.plugin');
const { pick } = require('./utils/pick');

// Permitted methods per route. Express 4 has NO method-not-allowed branch: a
// known path reached with an unlisted method falls through to the 404 handler.
const ROUTES = {
  '/v1/users': ['GET', 'POST'],
};

// The flat ApiError the ErrorConverter / ErrorHandler pair renders.
class ApiError extends Error {
  constructor(statusCode, message) {
    super(message);
    this.statusCode = statusCode;
  }
}

class Store {
  constructor() {
    this.rows = [];
    this._nextId = 1;
    this._emails = Object.create(null);
  }

  count() {
    return this.rows.length;
  }

  isEmailTaken(email) {
    return Object.prototype.hasOwnProperty.call(this._emails, email);
  }

  // Insert a user. A duplicate email is rejected by the service guard BEFORE any
  // id is consumed, so the persisted count is unchanged on a collision.
  create(cleaned) {
    if (this.isEmailTaken(cleaned.email)) {
      throw new ApiError(400, 'Email already taken');
    }
    const doc = {
      _id: this._nextId,
      __v: 0,
      name: cleaned.name,
      email: cleaned.email,
      role: cleaned.role || 'user',
      password: cleaned.password,
    };
    this._nextId += 1;
    this._emails[cleaned.email] = true;
    this.rows.push(doc);
    return doc;
  }

  list() {
    return this.rows.map((doc) => userModel.render(doc));
  }
}

class Response {
  constructor(status, body, allow) {
    this.status = status;
    this.body = body;
    this.allow = allow === undefined ? null : allow;
  }
}

// Build the flat Express error envelope.
function errorResponse(statusCode, message) {
  return new Response(statusCode, { code: statusCode, message });
}

function dispatch(store, method, path, query, body) {
  if (!Object.prototype.hasOwnProperty.call(ROUTES, path)) {
    // Express 4 unknown-route fall-through, rendered by the error handler.
    return errorResponse(404, 'Not found');
  }

  const allowed = ROUTES[path];
  if (allowed.indexOf(method) === -1) {
    // No 405 branch in Express 4: an unlisted method on a known path is 404.
    return errorResponse(404, 'Not found');
  }

  if (method === 'GET') {
    const options = pick(query, ['role', 'sortBy', 'limit', 'page']);
    const limit = options.limit !== undefined ? parseInt(options.limit, 10) : 0;
    const page = options.page !== undefined ? parseInt(options.page, 10) : 0;
    let rows = store.list();
    if (options.role !== undefined) {
      rows = rows.filter((row) => row.role === options.role);
    }
    return new Response(200, paginate(rows, { limit, page }));
  }

  // POST /v1/users
  const details = validateCreateUser(body);
  if (details.length > 0) {
    return errorResponse(400, details.join(', '));
  }

  try {
    const doc = store.create(body);
    return new Response(201, userModel.render(doc));
  } catch (err) {
    if (err instanceof ApiError) {
      return errorResponse(err.statusCode, err.message);
    }
    return errorResponse(500, 'Internal Server Error');
  }
}

module.exports = { ROUTES, Store, Response, dispatch };
