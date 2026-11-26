/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

/**
 * The operating system errors Rust reports, with the error kind and the
 * message of the C library.
 */
const ERRORS = {
  EPERM: [1, 'PermissionDenied', 'Operation not permitted'],
  ENOENT: [2, 'NotFound', 'No such file or directory'],
  EACCES: [13, 'PermissionDenied', 'Permission denied'],
  EEXIST: [17, 'AlreadyExists', 'File exists'],
  ENOTDIR: [20, 'NotADirectory', 'Not a directory'],
  EISDIR: [21, 'IsADirectory', 'Is a directory'],
  EINVAL: [22, 'InvalidInput', 'Invalid argument'],
  ENAMETOOLONG: [36, 'InvalidFilename', 'File name too long'],
  ELOOP: [40, 'FilesystemLoop', 'Too many levels of symbolic links'],
  ENOSPC: [28, 'StorageFull', 'No space left on device'],
  EROFS: [30, 'ReadOnlyFilesystem', 'Read-only file system'],
};

/**
 * Report an error of the file system the way Rust prints a `std::io::Error`.
 *
 * @param {NodeJS.ErrnoException} error
 * @returns {{code: number, kind: string, message: string}}
 */
function describe(error) {
  const known = ERRORS[error.code];
  if (known !== undefined) {
    return { code: known[0], kind: known[1], message: known[2] };
  }
  const code = error.errno !== undefined ? Math.abs(error.errno) : 0;
  return {
    code,
    kind: 'Uncategorized',
    message: error.message?.split(': (os error')[0] ?? String(error),
  };
}

/**
 * How Rust's `{:?}` formatting prints an I/O error.
 *
 * @param {NodeJS.ErrnoException} error
 * @returns {string}
 */
export function debugError(error) {
  const { code, kind, message } = describe(error);
  return `Os { code: ${code}, kind: ${kind}, message: ${JSON.stringify(message)} }`;
}

/**
 * How Rust's `{}` formatting prints an I/O error.
 *
 * @param {NodeJS.ErrnoException} error
 * @returns {string}
 */
export function displayError(error) {
  const { code, message } = describe(error);
  return `${message} (os error ${code})`;
}
