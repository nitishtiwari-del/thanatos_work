/* The way Rust prints the operating system errors eva reports: an errno, the
 * `ErrorKind` Rust 1.88 names it and the message glibc gives for it.
 * */

const OS_ERRORS = {
  1: ['PermissionDenied', 'Operation not permitted'],
  2: ['NotFound', 'No such file or directory'],
  5: ['Uncategorized', 'Input/output error'],
  9: ['Uncategorized', 'Bad file descriptor'],
  11: ['WouldBlock', 'Resource temporarily unavailable'],
  12: ['Uncategorized', 'Cannot allocate memory'],
  13: ['PermissionDenied', 'Permission denied'],
  16: ['Uncategorized', 'Device or resource busy'],
  17: ['AlreadyExists', 'File exists'],
  18: ['Uncategorized', 'Cross-device link'],
  20: ['NotADirectory', 'Not a directory'],
  21: ['IsADirectory', 'Is a directory'],
  22: ['InvalidInput', 'Invalid argument'],
  24: ['Uncategorized', 'Too many open files'],
  26: ['Uncategorized', 'Text file busy'],
  27: ['FileTooLarge', 'File too large'],
  28: ['StorageFull', 'No space left on device'],
  29: ['NotSeekable', 'Illegal seek'],
  30: ['ReadOnlyFilesystem', 'Read-only file system'],
  31: ['TooManyLinks', 'Too many links'],
  32: ['BrokenPipe', 'Broken pipe'],
  36: ['InvalidFilename', 'File name too long'],
  39: ['NotADirectory', 'Directory not empty'],
  40: ['FilesystemLoop', 'Too many levels of symbolic links'],
  75: ['Uncategorized', 'Value too large for defined data type'],
  122: ['QuotaExceeded', 'Disk quota exceeded'],
};

/// The error Node reports for an operation, with the errno Rust would see.
export function osError(code) {
  const errno = ERRNO[code] ?? 1;
  const [kind, message] = OS_ERRORS[errno] ?? ['Uncategorized', 'Unknown error'];
  return {
    errno,
    kind,
    message,
    /// Rust's `{:?}` form of the error.
    get debug() {
      return `Os { code: ${errno}, kind: ${kind}, message: "${message}" }`;
    },
    /// Rust's `{}` form of the error.
    get display() {
      return `${message} (os error ${errno})`;
    },
  };
}

const ERRNO = {
  EPERM: 1,
  ENOENT: 2,
  EIO: 5,
  EBADF: 9,
  EAGAIN: 11,
  ENOMEM: 12,
  EACCES: 13,
  EBUSY: 16,
  EEXIST: 17,
  EXDEV: 18,
  ENOTDIR: 20,
  EISDIR: 21,
  EINVAL: 22,
  EMFILE: 24,
  ETXTBSY: 26,
  EFBIG: 27,
  ENOSPC: 28,
  ESPIPE: 29,
  EROFS: 30,
  EMLINK: 31,
  EPIPE: 32,
  ENAMETOOLONG: 36,
  ENOTEMPTY: 39,
  ELOOP: 40,
  EOVERFLOW: 75,
  EDQUOT: 122,
};

/// The error Node threw for a file operation, as Rust's io::Error.
export function fileError(error) {
  return osError(error.code);
}
