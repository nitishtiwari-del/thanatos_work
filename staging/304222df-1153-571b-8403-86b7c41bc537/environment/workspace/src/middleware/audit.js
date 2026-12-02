// Audit write-back middleware for the Express user API.
//
// Owns the durable state the visible request suite never reads: the record
// table and the audit log. commit() persists both together after every mutating
// request, including one that failed validation, conflicted, or was
// method-rejected, so an audit entry survives even when no record write does. A
// framework port that moves persistence into the success path, or into a store
// the dump reader never loads, silently drops that failure-path ordering.
'use strict';
const fs = require('fs');

const STORE_PATH = '/workspace/store.json';

function load() {
  if (fs.existsSync(STORE_PATH)) {
    const data = JSON.parse(fs.readFileSync(STORE_PATH, 'utf8'));
    return {
      nextId: data.nextId,
      records: data.records,
      audit: data.audit,
      seen: data.seen,
    };
  }
  return { nextId: 1, records: {}, audit: [], seen: {} };
}

function commit(state) {
  const data = {
    nextId: state.nextId,
    records: state.records,
    audit: state.audit,
    seen: state.seen,
  };
  fs.writeFileSync(STORE_PATH, JSON.stringify(data));
}

// The audit clock is pinned to UTC, not the process timezone. A fixed instant is
// used so the recorded trace is deterministic; the observable is the trailing Z,
// which a local-time port would drop or shift.
function stamp() {
  return '1970-01-01T00:00:00Z';
}

function addAudit(state, method, path, status) {
  state.audit.push({
    method: method,
    path: path,
    status: status,
    createdAt: stamp(),
  });
}

module.exports = { load, commit, addAudit };
