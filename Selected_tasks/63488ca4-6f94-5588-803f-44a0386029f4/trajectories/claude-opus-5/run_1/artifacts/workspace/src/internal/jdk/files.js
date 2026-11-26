/**
 * The `java.nio.file.Files` operations the library uses, with the JDK's errors.
 *
 * `Files.exists` is `access(2)` with `F_OK` and swallows every I/O error, while
 * `Files.readAllLines` opens the file and decodes it strictly: a failure to open
 * carries the path (`NoSuchFileException`, `AccessDeniedException`, ...) and a
 * failure to read does not (`IOException: Is a directory`).
 */

import { accessSync, constants, readFileSync, statSync } from "node:fs";

import { decodeReporting } from "./charset.js";
import {
  AccessDeniedException,
  FileSystemException,
  IOException,
  NoSuchFileException,
} from "./exceptions.js";
import { readerLines } from "./lines.js";

/** `strerror(errno)` for the errors the JDK turns into a reason text. */
const STRERROR = {
  EACCES: "Permission denied",
  EBUSY: "Device or resource busy",
  EEXIST: "File exists",
  EFBIG: "File too large",
  EINVAL: "Invalid argument",
  EIO: "Input/output error",
  EISDIR: "Is a directory",
  ELOOP: "Too many levels of symbolic links",
  EMFILE: "Too many open files",
  ENAMETOOLONG: "File name too long",
  ENFILE: "Too many open files in system",
  ENODEV: "No such device",
  ENOENT: "No such file or directory",
  ENOMEM: "Cannot allocate memory",
  ENOSPC: "No space left on device",
  ENOTDIR: "Not a directory",
  ENXIO: "No such device or address",
  EOVERFLOW: "Value too large for defined data type",
  EPERM: "Operation not permitted",
  EROFS: "Read-only file system",
  ETXTBSY: "Text file busy",
};

const strerror = (code) => STRERROR[code] ?? code;

/** `UnixException.rethrowAsIOException(path)`, for a failure while opening. */
function translateOpenError(code, file) {
  if (code === "ENOENT") {
    return new NoSuchFileException(file);
  }
  if (code === "EACCES") {
    return new AccessDeniedException(file);
  }
  if (code === "ELOOP") {
    return new FileSystemException(
      file,
      null,
      `${strerror(code)} or unable to access attributes of symbolic link`,
    );
  }
  return new FileSystemException(file, null, strerror(code));
}

/** `Files.exists(path)`. */
export function exists(path) {
  try {
    accessSync(path.forSysCalls(), constants.F_OK);
    return true;
  } catch {
    return false;
  }
}

function readAllBytes(path) {
  try {
    return readFileSync(path.forSysCalls());
  } catch (error) {
    if (error.code === "EISDIR") {
      // The read, not the open, fails; the JDK reports it without the path.
      throw new IOException(strerror(error.code));
    }
    throw translateOpenError(error.code, path.toString());
  }
}

/** `Files.readAllLines(path)`, which decodes UTF-8 and reports malformed input. */
export function readAllLines(path) {
  return readerLines(decodeReporting(readAllBytes(path)));
}

/**
 * Reads a resource found under a resource root, as a classpath resource is read:
 * the bytes of a regular, readable file, or null when there is no such file.
 */
export function readResourceOrNull(file) {
  try {
    if (!statSync(file).isFile()) {
      return null;
    }
    accessSync(file, constants.R_OK);
    return readFileSync(file);
  } catch {
    return null;
  }
}
