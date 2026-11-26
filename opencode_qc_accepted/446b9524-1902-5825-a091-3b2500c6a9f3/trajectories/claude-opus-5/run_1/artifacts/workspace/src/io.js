'use strict';

const fs = require('fs');

function writeAll(fd, text) {
  const buffer = Buffer.from(text, 'utf8');
  let offset = 0;
  while (offset < buffer.length) {
    try {
      offset += fs.writeSync(fd, buffer, offset);
    } catch (err) {
      if (err.code === 'EAGAIN') continue;
      if (err.code === 'EPIPE') return;
      throw err;
    }
  }
}

/** print() to standard output. */
function printOut(text = '') {
  writeAll(1, text + '\n');
}

function writeOut(text) {
  writeAll(1, text);
}

function writeErr(text) {
  writeAll(2, text);
}

module.exports = { printOut, writeOut, writeErr };
