/**
 * File system helpers that reproduce the errors of Rust's `std::fs` and
 * `std::io`.
 * @module io
 */

import fs from 'node:fs';

/**
 * The `strerror` text of the Linux error numbers, as Rust's `std::io::Error`
 * prints it.
 * @type {{[code: string]: [number, string]}}
 */
const ERRNO_MESSAGES = {
  EPERM: [1, 'Operation not permitted'],
  ENOENT: [2, 'No such file or directory'],
  ESRCH: [3, 'No such process'],
  EINTR: [4, 'Interrupted system call'],
  EIO: [5, 'Input/output error'],
  ENXIO: [6, 'No such device or address'],
  E2BIG: [7, 'Argument list too long'],
  ENOEXEC: [8, 'Exec format error'],
  EBADF: [9, 'Bad file descriptor'],
  ECHILD: [10, 'No child processes'],
  EAGAIN: [11, 'Resource temporarily unavailable'],
  ENOMEM: [12, 'Cannot allocate memory'],
  EACCES: [13, 'Permission denied'],
  EFAULT: [14, 'Bad address'],
  EBUSY: [16, 'Device or resource busy'],
  EEXIST: [17, 'File exists'],
  EXDEV: [18, 'Invalid cross-device link'],
  ENODEV: [19, 'No such device'],
  ENOTDIR: [20, 'Not a directory'],
  EISDIR: [21, 'Is a directory'],
  EINVAL: [22, 'Invalid argument'],
  ENFILE: [23, 'Too many open files in system'],
  EMFILE: [24, 'Too many open files'],
  ENOTTY: [25, 'Inappropriate ioctl for device'],
  ETXTBSY: [26, 'Text file busy'],
  EFBIG: [27, 'File too large'],
  ENOSPC: [28, 'No space left on device'],
  ESPIPE: [29, 'Illegal seek'],
  EROFS: [30, 'Read-only file system'],
  EMLINK: [31, 'Too many links'],
  EPIPE: [32, 'Broken pipe'],
  EDOM: [33, 'Numerical argument out of domain'],
  ERANGE: [34, 'Numerical result out of range'],
  ENAMETOOLONG: [36, 'File name too long'],
  ENOTEMPTY: [39, 'Directory not empty'],
  ELOOP: [40, 'Too many levels of symbolic links'],
  ENODATA: [61, 'No data available'],
  ETIMEDOUT: [110, 'Connection timed out'],
  ENOSYS: [38, 'Function not implemented'],
  EOPNOTSUPP: [95, 'Operation not supported'],
  EOVERFLOW: [75, 'Value too large for defined data type'],
  EDQUOT: [122, 'Disk quota exceeded'],
};

/**
 * Turn a Node.js file system error into the message Rust's `std::io::Error`
 * displays for the same failure.
 * @param {NodeJS.ErrnoException} error - The error from a Node.js fs call.
 * @returns {string} The Rust `Display` text.
 */
export function ioErrorMessage(error) {
  const entry = ERRNO_MESSAGES[/** @type {string} */ (error.code)];
  if (entry) {
    return `${entry[1]} (os error ${entry[0]})`;
  }
  if (typeof error.errno === 'number' && error.errno < 0 && typeof error.syscall === 'string') {
    return `${error.syscall} failed (os error ${-error.errno})`;
  }
  return error.message;
}

/**
 * Build an `Error` carrying the `std::io::Error` display text of a failure.
 *
 * The wrapped error keeps the Node.js `code` so callers can tell failures
 * apart, for example the `ENOENT` of a missing file.
 * @param {NodeJS.ErrnoException} error - The error from a Node.js fs call.
 * @returns {Error} The wrapped error.
 */
export function ioError(error) {
  const wrapped = new Error(ioErrorMessage(error));
  wrapped.code = error.code;
  return wrapped;
}

/**
 * The error Rust reports for a path that contains a NUL byte.
 * @returns {Error} The wrapped error.
 */
export function nulByteError() {
  return new Error('file name contained an unexpected NUL byte');
}

/**
 * The error Rust reports when a stream is not valid UTF-8.
 * @returns {Error} The wrapped error.
 */
export function invalidUtf8Error() {
  return new Error('stream did not contain valid UTF-8');
}

/**
 * Check a path for the NUL byte, as Rust validates paths before syscalls.
 * @param {string} path - The path to check.
 * @returns {void}
 * @throws {Error} When the path contains a NUL byte.
 */
export function checkPath(path) {
  if (path.includes('\0')) {
    throw nulByteError();
  }
}

/**
 * Read the whole contents of an open file, like Rust's `read_to_string`.
 *
 * A read failure reports the same error as Rust, and the caller closes the
 * file in every path.
 * @param {number} fd - The open file descriptor.
 * @returns {string} The contents of the file.
 */
export function readAll(fd) {
  let bytes;
  try {
    bytes = fs.readFileSync(fd);
  } catch (error) {
    throw ioError(/** @type {NodeJS.ErrnoException} */ (error));
  }
  const text = decodeUtf8(bytes);
  if (text === null) {
    throw invalidUtf8Error();
  }
  return text;
}

/**
 * Decode bytes as strict UTF-8, or return null when they are invalid.
 * @param {Uint8Array} bytes - The bytes to decode.
 * @returns {string | null} The decoded text, or null.
 */
function decodeUtf8(bytes) {
  let valid = true;
  for (let i = 0; i < bytes.length; ) {
    const b = bytes[i];
    if (b < 0x80) {
      i++;
      continue;
    }
    let len = 0;
    if (b >= 0xc2 && b <= 0xdf) len = 2;
    else if (b >= 0xe0 && b <= 0xef) len = 3;
    else if (b >= 0xf0 && b <= 0xf4) len = 4;
    else {
      valid = false;
      break;
    }
    if (i + len > bytes.length) {
      valid = false;
      break;
    }
    for (let j = 1; j < len; j++) {
      if ((bytes[i + j] & 0xc0) !== 0x80) {
        valid = false;
        break;
      }
    }
    if (!valid) break;
    i += len;
  }
  if (!valid) return null;
  try {
    return new TextDecoder('utf-8', { fatal: true }).decode(bytes);
  } catch {
    return null;
  }
}

/**
 * Wrap an error thrown while opening a file.
 * @param {unknown} error - The original error.
 * @returns {Error} The wrapped error.
 */
function wrapOpen(error) {
  if (error instanceof Error && /** @type {NodeJS.ErrnoException} */ (error).code) {
    return ioError(/** @type {NodeJS.ErrnoException} */ (error));
  }
  throw error;
}

/**
 * Whether an error reports that a file or directory does not exist.
 * @param {unknown} error - The error to check.
 * @returns {boolean} True when the error is `ENOENT`.
 */
export function isNotFound(error) {
  return (
    error instanceof Error && /** @type {NodeJS.ErrnoException} */ (error).code === 'ENOENT'
  );
}

/**
 * Open a file for reading, like Rust's `File::open`.
 * @param {string} path - The file to open.
 * @returns {number} The file descriptor.
 */
export function openRead(path) {
  checkPath(path);
  try {
    return fs.openSync(path, 'r');
  } catch (error) {
    throw wrapOpen(error);
  }
}

/**
 * Open a file for writing, truncating it and creating it if needed, like
 * Rust's `OpenOptions::new().write(true).create(true).truncate(true).open`.
 * @param {string} path - The file to open.
 * @returns {number} The file descriptor.
 */
export function openWrite(path) {
  checkPath(path);
  try {
    return fs.openSync(path, 'w');
  } catch (error) {
    throw wrapOpen(error);
  }
}

/**
 * Create a directory and all its missing parents, like Rust's
 * `fs::create_dir_all`.
 * @param {string} path - The directory to create.
 * @returns {void}
 */
export function createDirAll(path) {
  checkPath(path);
  if (path === '') return;
  try {
    fs.mkdirSync(path, { recursive: true });
  } catch (error) {
    throw ioError(/** @type {NodeJS.ErrnoException} */ (error));
  }
}

/**
 * Set the permissions of an open file, like Rust's `File::set_permissions`.
 * @param {number} fd - The open file descriptor.
 * @param {number} mode - The numeric file mode to apply.
 * @returns {void}
 */
export function setPermissions(fd, mode) {
  try {
    fs.fchmodSync(fd, mode);
  } catch (error) {
    throw ioError(/** @type {NodeJS.ErrnoException} */ (error));
  }
}

/**
 * Write a whole buffer to an open file, like Rust's `Write::write_all`.
 * @param {number} fd - The open file descriptor.
 * @param {string} text - The text to write.
 * @returns {void}
 */
export function writeAll(fd, text) {
  try {
    fs.writeFileSync(fd, text);
  } catch (error) {
    throw ioError(/** @type {NodeJS.ErrnoException} */ (error));
  }
}

/**
 * Close an open file descriptor, ignoring errors, as the Rust code drops the
 * file without checking.
 * @param {number} fd - The open file descriptor.
 * @returns {void}
 */
export function close(fd) {
  try {
    fs.closeSync(fd);
  } catch {
    // Dropping a file in Rust ignores close errors.
  }
}
