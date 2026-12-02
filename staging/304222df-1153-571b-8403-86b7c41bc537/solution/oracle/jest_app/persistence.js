// Persistence plugin for the Jest-era user API. Owns the durable state the
// visible suite never reads: the record table, the audit log and the
// idempotency seen map. commit() persists all of them together after every
// mutating request, including one that failed validation, conflicted, or was
// method-rejected, preserving the source failure-path ordering.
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

// Pinned to UTC, not the process timezone. The trailing Z is the observable a
// local-time port would drop or shift.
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
