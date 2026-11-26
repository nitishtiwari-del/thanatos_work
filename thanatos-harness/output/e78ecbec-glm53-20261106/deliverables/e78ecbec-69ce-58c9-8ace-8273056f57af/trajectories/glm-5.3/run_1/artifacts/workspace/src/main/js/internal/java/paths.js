/**
 * The behaviour of {@code java.nio.file.Paths.get(String)} that the library's path converter relies on: the way the
 * default file system parses a path name, the error it raises for the names it does not accept, and the string it
 * writes back out, which keeps the name the file system normalizes it to.
 */

import { InvalidPathException } from './exceptions.js';

/** The separator of the paths of the default file system. */
const SEPARATOR = '/';

/**
 * Parses a path name as {@code java.nio.file.Paths.get(String)} does on the default file system, and answers the
 * string the path writes back out. A name that holds a NUL character is rejected, and a name that holds a character
 * the default charset cannot encode is rejected too, which under the C locale is every character beyond ASCII. The
 * path the file system keeps collapses a run of separators into one and drops a trailing separator.
 *
 * @param {string} name the path name
 * @returns {string} the path as Java renders it
 * @throws {InvalidPathException} when the name is not a path the file system accepts
 */
export function parsePath(name) {
  for (let i = 0; i < name.length; i++) {
    const c = name.charAt(i);
    if (c === '\0') {
      throw new InvalidPathException(name, 'Nul character not allowed');
    }
    if (c.charCodeAt(0) > 0x7f) {
      throw new InvalidPathException(name, 'Malformed input or input contains unmappable characters');
    }
  }
  let path = '';
  let separator = false;
  for (const c of name) {
    if (c === SEPARATOR) {
      if (!separator) {
        path += c;
      }
      separator = true;
    } else {
      path += c;
      separator = false;
    }
  }
  if (path.length > 1 && path.endsWith(SEPARATOR)) {
    path = path.substring(0, path.length - 1);
  }
  return path;
}
