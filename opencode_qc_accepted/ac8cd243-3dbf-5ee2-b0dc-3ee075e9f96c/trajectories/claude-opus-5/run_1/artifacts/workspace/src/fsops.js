import fs from 'node:fs';

import { invalidUtf8Error, nulByteError, rustIoError } from './ioerror.js';

const DECODER = new TextDecoder('utf-8', { fatal: true });

function checkPath(path) {
  if (typeof path !== 'string') {
    throw new TypeError('a configuration file path must be a string');
  }
  if (path.includes('\0')) {
    throw nulByteError();
  }
}

/** Open a file for reading, the way Rust's `File::open` does. */
export function openRead(path) {
  checkPath(path);
  try {
    return fs.openSync(path, 'r');
  } catch (error) {
    throw rustIoError(error);
  }
}

/** Open a file for writing, creating and truncating it. */
export function openWrite(path) {
  checkPath(path);
  try {
    return fs.openSync(path, 'w');
  } catch (error) {
    throw rustIoError(error);
  }
}

/** Read an open file as a string, rejecting content that is not valid UTF-8. */
export function readToString(fd) {
  let bytes;
  try {
    bytes = fs.readFileSync(fd);
  } catch (error) {
    throw rustIoError(error);
  }
  try {
    return DECODER.decode(bytes);
  } catch {
    throw invalidUtf8Error();
  }
}

/** Set the mode of an open file. */
export function setMode(fd, mode) {
  try {
    fs.fchmodSync(fd, mode);
  } catch (error) {
    throw rustIoError(error);
  }
}

/** Write a whole string to an open file. */
export function writeAll(fd, text) {
  const bytes = Buffer.from(text, 'utf8');
  let written = 0;
  while (written < bytes.length) {
    try {
      written += fs.writeSync(fd, bytes, written);
    } catch (error) {
      throw rustIoError(error);
    }
  }
}

/** Close a file, ignoring failures as Rust does when a `File` is dropped. */
export function closeFile(fd) {
  try {
    fs.closeSync(fd);
  } catch {
    // Rust ignores errors when closing a dropped `File` too.
  }
}

/** Create a directory and its parents, the way Rust's `create_dir_all` does. */
export function createDirAll(path) {
  checkPath(path);
  if (path === '') {
    return;
  }
  try {
    fs.mkdirSync(path, { recursive: true });
  } catch (error) {
    if (error.code === 'EEXIST' || error.code === 'ENOTDIR') {
      let stats;
      try {
        stats = fs.statSync(path);
      } catch {
        throw rustIoError(error);
      }
      if (stats.isDirectory()) {
        return;
      }
    }
    throw rustIoError(error);
  }
}
