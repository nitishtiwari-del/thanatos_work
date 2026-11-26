/**
 * How the original library turns a resource into lines, for both of the ways it
 * reads one: `Files.readAllLines` for the file system, and the `java.util.Scanner`
 * that `ClasspathHelper` uses for the classpath.
 */

import { decodeSequence } from "./jdk-utf8.js";

/**
 * `Files.readAllLines`, which reads with `BufferedReader.readLine()`: a line
 * is terminated by `\n`, `\r` or `\r\n`; any other character, including
 * U+0085, U+2028 and U+2029, stays in the line. The final line is returned
 * without its terminator, and the terminators themselves are never part of a
 * line. An empty input has no lines.
 *
 * @param {string} s the decoded resource
 * @returns {string[]}
 */
export function readAllLines(s) {
  const lines = [];
  let start = 0;
  let i = 0;
  const n = s.length;
  while (i < n) {
    const c = s.charCodeAt(i);
    if (c === 0x0a) {
      lines.push(s.substring(start, i));
      i += 1;
      start = i;
    } else if (c === 0x0d) {
      lines.push(s.substring(start, i));
      i += s.charCodeAt(i + 1) === 0x0a ? 2 : 1;
      start = i;
    } else {
      i += 1;
    }
  }
  if (start < n) lines.push(s.substring(start));
  return lines;
}

/**
 * `Character.isWhitespace()`, the set of characters that `Scanner` treats as
 * whitespace: `\t`, `\n`, U+000B, `\f`, `\r`, U+001C..U+001F, the space
 * character and the Unicode space characters, but not the non-breaking ones
 * (U+00A0, U+2007, U+202F).
 *
 * @param {number} c a code unit
 * @returns {boolean}
 */
export function isJavaWhitespace(c) {
  if (c === 0x09 || c === 0x0a || c === 0x0b || c === 0x0c || c === 0x0d) return true;
  if (c >= 0x1c && c <= 0x1f) return true;
  if (c === 0x20) return true;
  return (
    (c >= 0x2000 && c <= 0x200a) ||
    c === 0x1680 ||
    c === 0x2028 ||
    c === 0x2029 ||
    c === 0x202f ||
    c === 0x205f ||
    c === 0x3000
  );
}

/** Does the remaining input hold a character that is not Java whitespace? */
function hasNextToken(s) {
  for (let i = 0; i < s.length; i++) {
    if (!isJavaWhitespace(s.charCodeAt(i))) return true;
  }
  return false;
}

/**
 * Finds the next `Scanner` line separator: `\r\n`, or one of `\n`, `\r`,
 * U+0085, U+2028 and U+2029.
 *
 * @param {string} s
 * @returns {{ index: number, length: number } | null}
 */
function findLineSeparator(s) {
  for (let i = 0; i < s.length; i++) {
    const c = s.charCodeAt(i);
    if (c === 0x0d) {
      return { index: i, length: s.charCodeAt(i + 1) === 0x0a ? 2 : 1 };
    }
    if (c === 0x0a || c === 0x85 || c === 0x2028 || c === 0x2029) {
      return { index: i, length: 1 };
    }
  }
  return null;
}

/** `Scanner`'s buffer size, in characters. */
const SCANNER_BUFFER_SIZE = 1024;

/**
 * The lines `new Scanner(inputStream, "utf-8")` yields for
 * `while (scanner.hasNext()) lines.add(scanner.nextLine())`, which is how
 * `ClasspathHelper` reads a classpath resource.
 *
 * `hasNext()` reports another token while a character that is not Java
 * whitespace remains anywhere in the input, and `nextLine()` returns everything
 * up to the next line separator, which (unlike `BufferedReader.readLine()`)
 * includes U+0085, U+2028 and U+2029; with no separator left it returns the
 * rest of the input.
 *
 * The scanner is fed from the decoder in `InputStreamReader`: a read fills the
 * scanner's buffer (1024 characters, grown as `makeSpace` does when it is
 * full) with as many characters as the remaining bytes decode to. A read that
 * runs into bytes that are not valid UTF-8 fails, and `hasNext()`, which cannot
 * throw a checked exception, records the error for `ioException()` and treats
 * the source as closed: the characters the failing read had already decoded
 * are lost, and the lines end with the ones the reads before it delivered.
 *
 * @param {Uint8Array} bytes the resource's bytes
 * @returns {string[]}
 */
export function scannerLines(bytes) {
  const lines = [];
  let buffer = "";
  let capacity = SCANNER_BUFFER_SIZE;
  let bytePos = 0;
  let sourceClosed = false;

  /** One read: up to `count` characters, or null when it hits malformed input. */
  function read(count) {
    let out = "";
    while (out.length < count && bytePos < bytes.length) {
      const sequence = decodeSequence(bytes, bytePos);
      if ("char" in sequence) {
        out += sequence.char;
        bytePos += sequence.length;
        continue;
      }
      sourceClosed = true;
      return null;
    }
    return out;
  }

  /**
   * One `readInput`, which makes room for at least 1024 more characters when
   * the buffer is full, and fills it with a read.
   *
   * @returns {boolean} false when the read failed and the source is closed
   */
  function readInput() {
    let free = capacity - buffer.length;
    if (free === 0) {
      capacity += SCANNER_BUFFER_SIZE;
      free = SCANNER_BUFFER_SIZE;
    }
    const chunk = read(free);
    if (chunk === null) return false;
    buffer += chunk;
    return true;
  }

  /** Reads into the buffer until it holds a token or the source is closed. */
  function fill() {
    while (!hasNextToken(buffer) && !sourceClosed && bytePos < bytes.length) {
      if (!readInput()) return;
    }
    if (bytePos >= bytes.length) sourceClosed = true;
  }

  while (true) {
    fill();
    if (!hasNextToken(buffer)) return lines;
    const separator = findLineSeparator(buffer);
    if (separator === null) {
      if (!sourceClosed && readInput()) {
        continue;
      }
      // With no separator left, `nextLine()` returns the rest of the buffer
      lines.push(buffer);
      return lines;
    }
    lines.push(buffer.substring(0, separator.index));
    buffer = buffer.substring(separator.index + separator.length);
  }
}
