/* Rendering of operating system errors the way Rust prints `std::io::Error`.
 *
 * Node reports libuv's own wording, so the error number is mapped to the C
 * library message and to Rust's `ErrorKind` name here. */

import { getSystemErrorMessage } from 'node:util';

const ERRORS = new Map([
  [1, ['PermissionDenied', 'Operation not permitted']],
  [2, ['NotFound', 'No such file or directory']],
  [13, ['PermissionDenied', 'Permission denied']],
  [17, ['AlreadyExists', 'File exists']],
  [20, ['NotADirectory', 'Not a directory']],
  [21, ['IsADirectory', 'Is a directory']],
  [28, ['StorageFull', 'No space left on device']],
  [30, ['ReadOnlyFilesystem', 'Read-only file system']],
  [36, ['InvalidFilename', 'File name too long']],
  [40, ['FilesystemLoop', 'Too many levels of symbolic links']],
]);

function describe(error) {
  const code = Math.abs(error.errno);
  const known = ERRORS.get(code);
  return {
    code,
    kind: known === undefined ? 'Uncategorized' : known[0],
    message: known === undefined ? getSystemErrorMessage(-code) : known[1],
  };
}

/** Rust `format!("{:?}", error)` of an operating system error. */
export function debugIoError(error) {
  const { code, kind, message } = describe(error);
  return `Os { code: ${code}, kind: ${kind}, message: ${JSON.stringify(message)} }`;
}

/** Rust `format!("{}", error)` of an operating system error. */
export function displayIoError(error) {
  const { code, message } = describe(error);
  return `${message} (os error ${code})`;
}
