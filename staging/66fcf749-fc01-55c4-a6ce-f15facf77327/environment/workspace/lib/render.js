'use strict';

const { STYLES } = require('./styles');

// measure reports the payload width as JavaScript sees it: String#length counts
// UTF-16 code units, so an astral character counts as two.
function measure(payload) {
  const units = payload.length;
  let runes = 0;
  for (const _char of payload) {
    runes += 1;
  }
  const ratio = runes === 0 ? 0 : units / runes;
  return { units, runes, ratio };
}

// compose resolves a style chain to one segment per style, keyed by name in
// first-seen insertion order. An unknown name throws so the CLI can exit 3.
function compose(names) {
  const segments = {};
  for (const name of names) {
    if (!Object.prototype.hasOwnProperty.call(STYLES, name)) {
      const error = new Error('unknown style ' + name);
      error.token = name;
      throw error;
    }
    segments[name] = {
      open: '\u001b[' + STYLES[name].open + 'm',
      weight: STYLES[name].weight,
    };
  }
  return segments;
}

// rank orders the composed segments by descending weight with a STABLE sort, so
// equal weights keep the first-seen order compose produced.
function rank(segments) {
  const rows = Object.keys(segments).map(name => ({
    name,
    weight: segments[name].weight,
  }));
  rows.sort((a, b) => b.weight - a.weight);
  return rows;
}

// wrap concatenates the opening codes in first-seen order, then the payload,
// then the reset, reproducing chalk's openAll + string + closeAll shape.
function wrap(segments, payload) {
  const names = Object.keys(segments);
  let open = '';
  for (const name of names) {
    open += segments[name].open;
  }
  const close = names.length > 0 ? '\u001b[0m' : '';
  return open + payload + close;
}

module.exports = { measure, compose, rank, wrap };
