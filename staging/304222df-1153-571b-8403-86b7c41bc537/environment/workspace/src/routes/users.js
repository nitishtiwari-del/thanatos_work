// The users router: route table, matcher, handlers and the batch/idempotency
// transaction wiring.
//
// Route order is the observable contract. Express matches the first route whose
// path and method agree, so the fixed /users/me route shadows the parametric
// /users/{id} route. The port must keep first-match-wins order. The batch path
// stages against a scratch copy and commits all-or-nothing; the idempotency path
// returns a stored response verbatim on a replayed key.
'use strict';

const MUTATING = ['POST', 'PUT', 'DELETE'];

const ROUTES = [
  ['GET', '/users/me', 'self'],
  ['GET', '/users/{id}', 'getUser'],
  ['POST', '/users', 'createUser'],
  ['POST', '/users/batch', 'createBatch'],
  ['PUT', '/users/{id}', 'updateUser'],
  ['DELETE', '/users/{id}', 'deleteUser'],
];

function normalize(path) {
  if (path.length > 1 && path.endsWith('/')) {
    return path.slice(0, -1);
  }
  return path;
}

function splitPath(p) {
  return p.split('/').filter(function (s) { return s.length > 0; });
}

function matchPath(pattern, path) {
  const pat = splitPath(pattern);
  const seg = splitPath(path);
  if (pat.length !== seg.length) {
    return null;
  }
  const params = {};
  for (let i = 0; i < pat.length; i++) {
    if (pat[i].startsWith('{') && pat[i].endsWith('}')) {
      if (seg[i] === '') {
        return null;
      }
      params[pat[i].slice(1, -1)] = seg[i];
    } else if (pat[i] !== seg[i]) {
      return null;
    }
  }
  return params;
}

function response(status, body, location, allow) {
  return {
    status: status,
    body: body,
    location: location === undefined ? null : location,
    allow: allow === undefined ? null : allow,
  };
}

// renderRecord walks the record in fixed insertion order id, name, note, email,
// as JSON.stringify would walk the object literal. note distinguishes absent
// (ABSENT) from explicit null (NULL); the two are never folded.
function renderRecord(rid, rec) {
  let note;
  if (rec.noteKind === 'absent') {
    note = 'ABSENT';
  } else if (rec.noteKind === 'null') {
    note = 'NULL';
  } else {
    note = rec.noteVal;
  }
  return 'user id=' + rid + ' name=' + rec.name + ' note=' + note + ' email=' + rec.email;
}

function noteOf(body) {
  if (body !== null && typeof body === 'object' && Object.prototype.hasOwnProperty.call(body, 'note')) {
    const value = body.note;
    if (value === null) {
      return ['null', ''];
    }
    return ['value', String(value)];
  }
  return ['absent', ''];
}

function parseId(params) {
  if (!/^[0-9]+$/.test(params.id)) {
    return null;
  }
  return parseInt(params.id, 10);
}

function emailTaken(records, email, skipId) {
  const ids = Object.keys(records);
  for (let i = 0; i < ids.length; i++) {
    if (ids[i] === String(skipId)) {
      continue;
    }
    if (records[ids[i]].email === email) {
      return true;
    }
  }
  return false;
}

// validateNew returns a response on failure, or null when the item is admissible
// against the supplied record table. Email conflict is 409, not 400.
function validateNew(records, body) {
  const name = (body !== null && typeof body === 'object') ? body.name : undefined;
  if (typeof name !== 'string') {
    return response(400, 'error missing_field:name');
  }
  const email = (body !== null && typeof body === 'object') ? body.email : undefined;
  if (typeof email !== 'string') {
    return response(400, 'error missing_field:email');
  }
  if (emailTaken(records, email, 0)) {
    return response(409, 'error conflict:email');
  }
  return null;
}

function insert(state, body) {
  const rid = state.nextId;
  state.nextId += 1;
  const nk = noteOf(body);
  state.records[String(rid)] = {
    name: body.name,
    noteKind: nk[0],
    noteVal: nk[1],
    email: body.email,
  };
  return rid;
}

function self(state, params, body) {
  return response(200, 'me');
}

function getUser(state, params, body) {
  const rid = parseId(params);
  if (rid === null || !Object.prototype.hasOwnProperty.call(state.records, String(rid))) {
    return response(404, 'error not_found');
  }
  return response(200, renderRecord(rid, state.records[String(rid)]));
}

function createUser(state, params, body) {
  const bad = validateNew(state.records, body);
  if (bad !== null) {
    return bad;
  }
  const rid = insert(state, body);
  return response(201, renderRecord(rid, state.records[String(rid)]), '/users/' + rid);
}

// createBatch stages every item against a scratch copy of the record table and
// commits the whole batch only if every item validates. One invalid item rolls
// the entire batch back, so zero records persist. A later-seen email inside the
// same batch also conflicts, because the scratch table accumulates as it stages.
function createBatch(state, params, body) {
  const items = (body !== null && typeof body === 'object') ? body.items : undefined;
  if (!Array.isArray(items) || items.length === 0) {
    return response(400, 'error missing_field:items');
  }
  const scratch = { nextId: state.nextId, records: {} };
  for (let i = 0; i < Object.keys(state.records).length; i++) {
    const key = Object.keys(state.records)[i];
    scratch.records[key] = state.records[key];
  }
  const created = [];
  for (let i = 0; i < items.length; i++) {
    const bad = validateNew(scratch.records, items[i]);
    if (bad !== null) {
      return response(bad.status, 'error batch_rejected:' + (i + 1));
    }
    const rid = scratch.nextId;
    scratch.nextId += 1;
    const nk = noteOf(items[i]);
    scratch.records[String(rid)] = {
      name: items[i].name,
      noteKind: nk[0],
      noteVal: nk[1],
      email: items[i].email,
    };
    created.push(rid);
  }
  state.nextId = scratch.nextId;
  state.records = scratch.records;
  return response(201, 'batch created=' + created.join(','));
}

function updateUser(state, params, body) {
  const rid = parseId(params);
  if (rid === null || !Object.prototype.hasOwnProperty.call(state.records, String(rid))) {
    return response(404, 'error not_found');
  }
  const name = (body !== null && typeof body === 'object') ? body.name : undefined;
  if (typeof name !== 'string') {
    return response(400, 'error missing_field:name');
  }
  const email = (body !== null && typeof body === 'object') ? body.email : undefined;
  if (typeof email !== 'string') {
    return response(400, 'error missing_field:email');
  }
  if (emailTaken(state.records, email, rid)) {
    return response(409, 'error conflict:email');
  }
  const nk = noteOf(body);
  state.records[String(rid)] = {
    name: name,
    noteKind: nk[0],
    noteVal: nk[1],
    email: email,
  };
  return response(200, renderRecord(rid, state.records[String(rid)]));
}

function deleteUser(state, params, body) {
  const rid = parseId(params);
  if (rid === null || !Object.prototype.hasOwnProperty.call(state.records, String(rid))) {
    return response(404, 'error not_found');
  }
  delete state.records[String(rid)];
  return response(200, 'deleted id=' + rid);
}

const HANDLERS = {
  self: self,
  getUser: getUser,
  createUser: createUser,
  createBatch: createBatch,
  updateUser: updateUser,
  deleteUser: deleteUser,
};

// dispatch resolves a request to a response plus whether the request is a
// mutating one (and therefore audited). The idempotency replay is handled one
// level up in server.js, because it must short-circuit before the handler runs.
function dispatch(state, method, path, body) {
  const npath = normalize(path);
  const pathMatches = ROUTES.filter(function (r) { return matchPath(r[1], npath) !== null; });
  if (pathMatches.length === 0) {
    return [response(404, 'error not_found'), false];
  }
  let chosen = null;
  for (let i = 0; i < pathMatches.length; i++) {
    if (pathMatches[i][0] === method) {
      chosen = pathMatches[i];
      break;
    }
  }
  if (chosen === null) {
    const allow = pathMatches.map(function (r) { return r[0]; }).join(', ');
    return [response(405, 'error method_not_allowed', undefined, allow), MUTATING.indexOf(method) !== -1];
  }
  const params = matchPath(chosen[1], npath);
  const resp = HANDLERS[chosen[2]](state, params, body);
  return [resp, MUTATING.indexOf(method) !== -1];
}

module.exports = { dispatch, normalize, renderRecord };
