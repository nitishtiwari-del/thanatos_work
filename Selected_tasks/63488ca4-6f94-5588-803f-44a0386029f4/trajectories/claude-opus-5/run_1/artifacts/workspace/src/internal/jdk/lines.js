/**
 * The two ways the JDK splits text into lines.
 *
 * `Files.readAllLines` loops over `BufferedReader.readLine`, which only breaks on
 * LF, CR and CRLF. A `Scanner` (used for classpath resources) also breaks on
 * U+0085, U+2028 and U+2029, and stops as soon as the rest of the input holds no
 * token, i.e. nothing but `Character.isWhitespace` code units.
 */

import { isWhitespace } from "./strings.js";

const LF = 0x0a;
const CR = 0x0d;

/** The lines `BufferedReader.readLine` yields for the whole text. */
export function readerLines(text) {
  const lines = [];
  let start = 0;
  let i = 0;
  while (i < text.length) {
    const c = text.charCodeAt(i);
    if (c === LF) {
      lines.push(text.slice(start, i));
      i++;
      start = i;
    } else if (c === CR) {
      lines.push(text.slice(start, i));
      i += text.charCodeAt(i + 1) === LF ? 2 : 1;
      start = i;
    } else {
      i++;
    }
  }
  if (start < text.length) {
    lines.push(text.slice(start));
  }
  return lines;
}

const isScannerLineTerminator = (code) =>
  code === LF || code === CR || code === 0x85 || code === 0x2028 || code === 0x2029;

/** The lines a `while (scanner.hasNext()) scanner.nextLine()` loop yields. */
export function scannerLines(text) {
  const lines = [];
  // A token is left exactly while the position has not passed the last code unit
  // that `Character.isWhitespace` rejects.
  const lastToken = lastTokenIndex(text);
  let position = 0;
  while (position <= lastToken) {
    let end = position;
    while (end < text.length && !isScannerLineTerminator(text.charCodeAt(end))) {
      end++;
    }
    lines.push(text.slice(position, end));
    if (end === text.length) {
      position = end;
    } else {
      position =
        text.charCodeAt(end) === CR && text.charCodeAt(end + 1) === LF ? end + 2 : end + 1;
    }
  }
  return lines;
}

function lastTokenIndex(text) {
  for (let i = text.length - 1; i >= 0; i--) {
    if (!isWhitespace(text.charCodeAt(i))) {
      return i;
    }
  }
  return -1;
}
