// Rust-flavoured access to the operating system.
//
// Paths and environment values are byte strings on Unix, and both can hold data that is not valid
// UTF-8.  Node decodes `process.argv` and `process.env` lossily, so the raw bytes are read from
// `/proc/self/cmdline` and `/proc/self/environ` where those are available and the decoded values
// are used as a fallback.

import fs from 'node:fs';
import os from 'node:os';

const SEPARATOR = 0x2f; // '/'

const strictDecoder = new TextDecoder('utf-8', { fatal: true, ignoreBOM: true });
const lossyDecoder = new TextDecoder('utf-8', { fatal: false, ignoreBOM: true });

// `String::from_utf8_lossy` / `OsStr::to_string_lossy`.
export function toStringLossy(bytes) {
  return lossyDecoder.decode(bytes);
}

// `str::from_utf8`: `null` when the bytes are not valid UTF-8.
export function toStringStrict(bytes) {
  try {
    return strictDecoder.decode(bytes);
  } catch (error) {
    if (error instanceof TypeError) {
      return null;
    }
    throw error;
  }
}

function readNulSeparated(path) {
  let contents;
  try {
    contents = fs.readFileSync(path);
  } catch {
    return null; // No procfs (or no permission): the caller falls back to Node's decoded values.
  }
  const parts = [];
  let start = 0;
  for (let i = 0; i < contents.length; i += 1) {
    if (contents[i] === 0) {
      parts.push(contents.subarray(start, i));
      start = i + 1;
    }
  }
  if (start < contents.length) {
    parts.push(contents.subarray(start));
  }
  return parts;
}

function rawCommandLine(argvLength) {
  const parts = readNulSeparated('/proc/self/cmdline');
  const wanted = argvLength - 2;
  if (parts === null || wanted < 0 || parts.length < wanted) {
    return null;
  }
  return parts.slice(parts.length - wanted);
}

// The arguments of the program, as the bytes the kernel received.
export function commandLineArguments(argv = process.argv) {
  const raw = rawCommandLine(argv.length);
  if (raw !== null) {
    return raw;
  }
  return argv.slice(2).map((argument) => Buffer.from(argument, 'utf8'));
}

function rawEnvironment() {
  const parts = readNulSeparated('/proc/self/environ');
  if (parts === null) {
    return null;
  }
  const variables = new Map();
  for (const entry of parts) {
    const split = entry.indexOf(0x3d); // '='
    if (split <= 0) {
      continue;
    }
    const name = entry.subarray(0, split).toString('latin1');
    if (!variables.has(name)) {
      variables.set(name, entry.subarray(split + 1));
    }
  }
  return variables;
}

let environment = null;

// `std::env::var_os`.
export function envBytes(name) {
  if (environment === null) {
    environment = rawEnvironment();
  }
  if (environment !== null) {
    return environment.has(name) ? environment.get(name) : null;
  }
  const value = process.env[name];
  return value === undefined ? null : Buffer.from(value, 'utf8');
}

// `std::env::var(..).ok()`: values that are not valid UTF-8 are reported as missing.
export function envString(name) {
  const bytes = envBytes(name);
  return bytes === null ? null : toStringStrict(bytes);
}

export function pathFrom(value) {
  return Buffer.isBuffer(value) ? value : Buffer.from(value, 'utf8');
}

// `PathBuf::push`: no normalization, a separator only where one is missing.
export function pathJoin(base, ...components) {
  let result = pathFrom(base);
  for (const component of components) {
    const next = pathFrom(component);
    if (next.length > 0 && next[0] === SEPARATOR) {
      result = next;
    } else if (result.length === 0) {
      result = next;
    } else if (result[result.length - 1] === SEPARATOR) {
      result = Buffer.concat([result, next]);
    } else {
      result = Buffer.concat([result, Buffer.from([SEPARATOR]), next]);
    }
  }
  return result;
}

// `Path::exists`: any error, including a missing permission, counts as "not there".
export function pathExists(path) {
  if (path.length === 0) {
    return false;
  }
  try {
    fs.statSync(path);
    return true;
  } catch {
    return false; // `Path::exists` is `fs::metadata(..).is_ok()`: every error means "not there".
  }
}

const ERROR_MESSAGES = new Map([
  ['EPERM', 'Operation not permitted'],
  ['ENOENT', 'No such file or directory'],
  ['ESRCH', 'No such process'],
  ['EINTR', 'Interrupted system call'],
  ['EIO', 'Input/output error'],
  ['ENXIO', 'No such device or address'],
  ['EBADF', 'Bad file descriptor'],
  ['EAGAIN', 'Resource temporarily unavailable'],
  ['ENOMEM', 'Cannot allocate memory'],
  ['EACCES', 'Permission denied'],
  ['EFAULT', 'Bad address'],
  ['EBUSY', 'Device or resource busy'],
  ['EEXIST', 'File exists'],
  ['EXDEV', 'Invalid cross-device link'],
  ['ENODEV', 'No such device'],
  ['ENOTDIR', 'Not a directory'],
  ['EISDIR', 'Is a directory'],
  ['EINVAL', 'Invalid argument'],
  ['ENFILE', 'Too many open files in system'],
  ['EMFILE', 'Too many open files'],
  ['ENOTTY', 'Inappropriate ioctl for device'],
  ['EFBIG', 'File too large'],
  ['ENOSPC', 'No space left on device'],
  ['ESPIPE', 'Illegal seek'],
  ['EROFS', 'Read-only file system'],
  ['EMLINK', 'Too many links'],
  ['ENAMETOOLONG', 'File name too long'],
  ['ENOSYS', 'Function not implemented'],
  ['ENOTEMPTY', 'Directory not empty'],
  ['ELOOP', 'Too many levels of symbolic links'],
  ['EOVERFLOW', 'Value too large for defined data type'],
]);

// `io::Error`'s `Display` for errors that come from the operating system.
export function ioErrorMessage(error) {
  const number = typeof error.errno === 'number' ? Math.abs(error.errno) : 0;
  const description = ERROR_MESSAGES.get(error.code);
  if (description === undefined) {
    return `Unknown error ${number} (os error ${number})`;
  }
  return `${description} (os error ${number})`;
}

export const READ_INVALID_UTF8 = 'stream did not contain valid UTF-8';

// `File::open` followed by `Read::read_to_string`.
export function readToString(path) {
  let contents;
  try {
    contents = fs.readFileSync(path);
  } catch (error) {
    return { value: null, error: ioErrorMessage(error) };
  }
  const text = toStringStrict(contents);
  if (text === null) {
    return { value: null, error: READ_INVALID_UTF8 };
  }
  return { value: text, error: null };
}

// `fs::read_dir`, in the order the operating system reports, with raw file names.
export function readDirectory(path) {
  const names = [];
  const directory = fs.opendirSync(path, { encoding: 'buffer' });
  try {
    for (let entry = directory.readSync(); entry !== null; entry = directory.readSync()) {
      names.push(pathFrom(entry.name));
    }
  } finally {
    directory.closeSync();
  }
  return names;
}

// `std::env::home_dir` on Unix: `$HOME`, falling back to the password database.
export function homeDirectory() {
  const home = envBytes('HOME');
  if (home !== null && home.length > 0) {
    return home;
  }
  return pathFrom(os.homedir());
}

export function writeAll(fd, bytes) {
  let offset = 0;
  while (offset < bytes.length) {
    try {
      offset += fs.writeSync(fd, bytes, offset);
    } catch (error) {
      if (error.code === 'EAGAIN') {
        continue; // A non-blocking pipe; Rust's standard library blocks instead.
      }
      throw error;
    }
  }
}
