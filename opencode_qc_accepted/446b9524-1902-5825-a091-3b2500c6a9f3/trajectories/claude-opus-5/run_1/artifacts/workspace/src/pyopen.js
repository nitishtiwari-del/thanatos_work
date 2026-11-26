'use strict';

const fs = require('fs');

const { PyError } = require('./pyerror');

/** The reason CPython gives when utf-8 decoding fails. */
function decodeError(buffer, start, end, reason) {
  const position =
    end - start === 1
      ? `byte 0x${buffer[start].toString(16).padStart(2, '0')} in position ${start}`
      : `bytes in position ${start}-${end - 1}`;
  return new PyError(
    'UnicodeDecodeError',
    `'utf-8' codec can't decode ${position}: ${reason}`
  );
}

/** bytes.decode('utf-8') with the strict error handler. */
function decodeStrict(buffer) {
  let out = '';
  let i = 0;
  while (i < buffer.length) {
    const lead = buffer[i];
    if (lead < 0x80) {
      out += String.fromCharCode(lead);
      i += 1;
      continue;
    }
    let length;
    let lowest;
    let highest;
    if (lead >= 0xc2 && lead <= 0xdf) [length, lowest, highest] = [2, 0x80, 0xbf];
    else if (lead === 0xe0) [length, lowest, highest] = [3, 0xa0, 0xbf];
    else if (lead >= 0xe1 && lead <= 0xec) [length, lowest, highest] = [3, 0x80, 0xbf];
    else if (lead === 0xed) [length, lowest, highest] = [3, 0x80, 0x9f];
    else if (lead === 0xee || lead === 0xef) [length, lowest, highest] = [3, 0x80, 0xbf];
    else if (lead === 0xf0) [length, lowest, highest] = [4, 0x90, 0xbf];
    else if (lead >= 0xf1 && lead <= 0xf3) [length, lowest, highest] = [4, 0x80, 0xbf];
    else if (lead === 0xf4) [length, lowest, highest] = [4, 0x80, 0x8f];
    else throw decodeError(buffer, i, i + 1, 'invalid start byte');

    for (let k = 1; k < length; k += 1) {
      const low = k === 1 ? lowest : 0x80;
      const high = k === 1 ? highest : 0xbf;
      if (i + k >= buffer.length) {
        throw decodeError(buffer, i, buffer.length, 'unexpected end of data');
      }
      if (buffer[i + k] < low || buffer[i + k] > high) {
        throw decodeError(buffer, i, i + k, 'invalid continuation byte');
      }
    }
    out += buffer.toString('utf8', i, i + length);
    i += length;
  }
  return out;
}

/** The OSError CPython raises when a file cannot be opened. */
function fileError(err, filename) {
  const errors = {
    ENOENT: ['FileNotFoundError', '[Errno 2] No such file or directory'],
    EISDIR: ['IsADirectoryError', '[Errno 21] Is a directory'],
    EACCES: ['PermissionError', '[Errno 13] Permission denied'],
    ENOTDIR: ['NotADirectoryError', '[Errno 20] Not a directory'],
    ENAMETOOLONG: ['OSError', '[Errno 36] File name too long'],
    ELOOP: ['OSError', '[Errno 40] Too many levels of symbolic links'],
  };
  const [type, text] = errors[err.code] || ['OSError', `[Errno 5] ${err.message}`];
  return new PyError(type, `${text}: '${filename}'`);
}

/** open(filename, "r").read() */
function readText(filename) {
  let buffer;
  try {
    const stats = fs.statSync(filename);
    if (stats.isDirectory()) {
      throw new PyError('IsADirectoryError', `[Errno 21] Is a directory: '${filename}'`);
    }
    buffer = fs.readFileSync(filename);
  } catch (err) {
    if (err instanceof PyError) throw err;
    throw fileError(err, filename);
  }
  return decodeStrict(buffer).replace(/\r\n/g, '\n').replace(/\r/g, '\n');
}

module.exports = { readText };
