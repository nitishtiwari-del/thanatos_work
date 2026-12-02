// The retry-backoff layer, re-created faithfully and offline.
//
// The retry delay is 1000 * 2 ** (attempt - 1) milliseconds. It is reported as
// a fixed-point string with ONE decimal place, so a whole value keeps its
// trailing .0 where JSON.stringify would render a bare integer.

'use strict';

// Render a millisecond delay the way the source timings object does: one decimal
// place, so a whole number keeps its ".0".
function backoffString(attempt) {
  const ms = 1000 * Math.pow(2, attempt - 1);
  return ms.toFixed(1);
}

module.exports = { backoffString };
