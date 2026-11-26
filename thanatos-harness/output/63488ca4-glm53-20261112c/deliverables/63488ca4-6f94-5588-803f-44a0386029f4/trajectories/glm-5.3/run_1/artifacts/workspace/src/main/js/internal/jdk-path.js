/**
 * `java.nio.file` path semantics on the default (Unix) file system, which the
 * original library relies on: `Paths.get(String)`, `Path.toString()`,
 * `Path.isAbsolute()`, `Files.exists`, and the working directory path used in
 * the missing-file message.
 */

import { InvalidPathException } from "./jdk-exceptions.js";

/** The Unix default file system's separator. */
export const SEPARATOR = "/";

/**
 * `Paths.get(String)`: the string must not contain a NUL character or an
 * unpaired surrogate, otherwise an `InvalidPathException` is thrown. Its
 * message is the JDK's: the reason, then the index, then the input.
 *
 * @param {string} path
 * @returns {string} the path text, identical to the input on Unix
 * @throws {InvalidPathException}
 */
export function getPath(path) {
  const n = path.length;
  for (let i = 0; i < n; i++) {
    const c = path.charCodeAt(i);
    if (c === 0x00) {
      throw new InvalidPathException(path, "Nul character not allowed", i);
    }
    if (c >= 0xd800 && c <= 0xdfff) {
      if (c > 0xdbff || i + 1 >= n || path.charCodeAt(i + 1) < 0xdc00 || path.charCodeAt(i + 1) > 0xdfff) {
        // The path is encoded with the file system's charset, which reports an
        // unpaired surrogate as malformed input of length one
        throw new InvalidPathException(path, "Input length = 1", -1);
      }
      i++; // the pair is legal
    }
  }
  return path;
}

/**
 * Does this path start with the file system's separator, as
 * `Path.isAbsolute()` does on Unix?
 * @param {string} path
 * @returns {boolean}
 */
export function isAbsolute(path) {
  return path.length > 0 && path.charCodeAt(0) === 0x2f;
}

/**
 * `FileSystems.getDefault().getPath(".").toAbsolutePath().normalize()`: the
 * absolute working directory, with "." and a trailing "/." removed.
 *
 * @param {string} cwd the current working directory
 * @returns {string}
 */
export function normalizedWorkingDirectory(cwd) {
  return resolveAndNormalize(cwd, ".");
}

/**
 * Resolves `other` against `base` and normalizes the result the way
 * `Path.resolve` and `Path.normalize` do on Unix: "." name entries are
 * dropped, a trailing name is kept, and ".." removes the preceding name
 * unless there is none, in which case it is kept (a relative path may keep
 * leading "..", and an absolute one keeps its root).
 *
 * @param {string} base an absolute path
 * @param {string} other a path to resolve against `base`
 * @returns {string}
 */
export function resolveAndNormalize(base, other) {
  const joined = isAbsolute(other) ? other : joinWithSeparator(base, other);
  return normalize(joined);
}

function joinWithSeparator(base, other) {
  if (base.endsWith(SEPARATOR)) return base + other;
  return base + SEPARATOR + other;
}

/**
 * `Path.normalize()` on Unix.
 * @param {string} path
 * @returns {string}
 */
export function normalize(path) {
  if (path.length === 0) return path;
  const absolute = isAbsolute(path);
  const names = path.split(SEPARATOR);
  const kept = [];
  let index = 0;
  if (absolute) index = 1; // drop the empty name before the root separator
  for (let i = index; i < names.length; i++) {
    const name = names[i];
    if (name.length === 0 || name === ".") continue;
    if (name === "..") {
      if (kept.length > 0 && kept[kept.length - 1] !== "..") {
        kept.pop();
      } else if (!absolute) {
        kept.push("..");
      }
      continue;
    }
    kept.push(name);
  }
  let result = kept.join(SEPARATOR);
  if (absolute) result = SEPARATOR + result;
  return result;
}
