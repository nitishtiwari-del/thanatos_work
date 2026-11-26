// Rust standard library filesystem and path helpers used by vivid.

import { isValidUtf8, lossyString } from './cli/lossy.js';

import fs from 'node:fs';

// `std::fs::read` + `str::from_utf8` (`util::load_yaml_file`): returns the
// file contents, or an object describing the `io::Error`.
export function loadYamlFile(path) {
  let data;
  try {
    data = fs.readFileSync(path);
  } catch (err) {
    return { error: ioError(err) };
  }
  if (!isValidUtf8(data)) {
    return { error: { code: 'InvalidData', message: 'stream did not contain valid UTF-8' } };
  }
  return { contents: data.toString('utf8') };
}

// `std::fs::read_to_string` on a directory opens successfully and fails with
// EISDIR; Node's readFileSync throws EISDIR directly, so both map to the same
// message through `ioError`.

// `Path::exists`: `fs::metadata(path).is_ok()`.
export function pathExists(path) {
  try {
    fs.statSync(path);
    return true;
  } catch {
    return false;
  }
}

// `std::fs::read_dir`: returns the entry file names (as buffers, so that
// non-UTF-8 names are seen) or an `io::Error`.
export function readDir(path) {
  try {
    const names = fs.readdirSync(path, { encoding: 'buffer' });
    return { entries: names };
  } catch (err) {
    return { error: ioError(err) };
  }
}

// `io::Error`'s `Display`: "{message} (os error {errno})" for OS errors.
export function ioErrorMessage(err) {
  if (err.code === 'InvalidData') {
    return err.message;
  }
  const errno = err.errno !== undefined ? -err.errno : null;
  if (errno !== null && errno > 0) {
    return `${strError(errno)} (os error ${errno})`;
  }
  return err.message;
}

function ioError(err) {
  return { code: err.code, message: ioErrorMessage(err), errno: err.errno };
}

// `strerror` messages for the errno values vivid can encounter.
const ERRNO_MESSAGES = {
  1: 'Operation not permitted',
  2: 'No such file or directory',
  5: 'Input/output error',
  13: 'Permission denied',
  16: 'Device or resource busy',
  20: 'Not a directory',
  21: 'Is a directory',
  22: 'Invalid argument',
  24: 'Too many open files',
  28: 'No space left on device',
  30: 'Read-only file system',
  36: 'File name too long',
  40: 'Too many levels of symbolic links',
  75: 'Value too large for defined data type',
  116: 'Stale file handle',
};

function strError(errno) {
  const message = ERRNO_MESSAGES[errno];
  if (message !== undefined) {
    return message;
  }
  return `Unknown error ${errno}`;
}

// `PathBuf::push`/`join`: an absolute component replaces the path. Both the
// base and the component are byte paths (`Buffer`s).
export function pathPush(base, component) {
  if (component.length > 0 && component[0] === 0x2f) {
    return Buffer.from(component);
  }
  const parts = [];
  if (base.length > 0) {
    parts.push(base);
    if (base[base.length - 1] !== 0x2f) {
      parts.push(Buffer.from('/'));
    }
  }
  parts.push(component);
  return Buffer.concat(parts);
}

// Byte-wise comparison of two strings (Rust's `str` ordering).
export function byteCompare(a, b) {
  const ab = Buffer.from(a, 'utf8');
  const bb = Buffer.from(b, 'utf8');
  return ab.compare(bb);
}

// Byte length of a string (Rust's `str::len`).
export function byteLength(s) {
  return Buffer.from(s, 'utf8').length;
}

// `to_string_lossy` for file names and paths: byte paths and strings alike.
export function lossyPath(path) {
  if (typeof path === 'string') {
    return path;
  }
  return lossyString(path);
}

export { lossyString };
