// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

/**
 * Text measuring and wrapping as the command-line library of the original
 * performs it when laying out help output.
 *
 * Without the library's `unicode` feature every printable character counts as
 * one column, and ANSI control sequences are skipped: a character sequence that
 * starts with an ASCII control character is ignored up to the next `m`.
 *
 * Wrapping works on "words" that carry their own trailing spaces. A line is
 * broken before the first word that would exceed the available width, and the
 * leading indentation of the logical line is repeated on every continuation.
 */

const TRAILING_WHITESPACE =
  /[\t\n\v\f\r \u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]+$/;

/**
 * The number of columns a string occupies.
 *
 * @param {string} text
 * @returns {number}
 */
export function displayWidth(text) {
  let width = 0;
  let controlSequence = false;

  for (const ch of text) {
    const code = /** @type {number} */ (ch.codePointAt(0));
    if (code < 0x20 || code === 0x7f) {
      controlSequence = true;
    } else if (controlSequence) {
      if (ch === 'm') {
        controlSequence = false;
      }
    } else {
      width += 1;
    }
  }

  return width;
}

/**
 * Rust's `str::trim_end`.
 *
 * @param {string} text
 * @returns {string}
 */
export function trimEnd(text) {
  return text.replace(TRAILING_WHITESPACE, '');
}

/**
 * Rust's `str::split_inclusive`: split after every separator, without a
 * trailing empty piece.
 *
 * @param {string} text
 * @param {string} separator
 * @returns {string[]}
 */
export function splitInclusive(text, separator) {
  /** @type {string[]} */
  const parts = [];
  let start = 0;
  for (let i = 0; i < text.length; i += 1) {
    if (text[i] === separator) {
      parts.push(text.slice(start, i + 1));
      start = i + 1;
    }
  }
  if (start < text.length) {
    parts.push(text.slice(start));
  }
  return parts;
}

/**
 * Split a line into words that include their trailing spaces. The indentation
 * of the line belongs to the first word.
 *
 * @param {string} line
 * @returns {string[]}
 */
function findWords(line) {
  /** @type {string[]} */
  const words = [];
  let start = 0;
  let inWhitespace = false;

  for (let index = 0; index < line.length; index += 1) {
    const nextWhitespace = line[index] === ' ';
    if (inWhitespace && !nextWhitespace) {
      words.push(line.slice(start, index));
      start = index;
    }
    inWhitespace = nextWhitespace;
  }
  if (start < line.length) {
    words.push(line.slice(start));
  }

  if (words.length > 1 && words[0].trim() === '') {
    return [words[0] + words[1], ...words.slice(2)];
  }
  return words;
}

/**
 * Wrap a single logical line.
 *
 * @param {string} line
 * @param {number} hardWidth
 * @returns {string}
 */
function wrapLine(line, hardWidth) {
  const words = findWords(line);
  if (words.length === 0) {
    return line;
  }

  const indent = /** @type {RegExpExecArray} */ (/^ */.exec(line))[0];
  /** @type {string[]} */
  const pieces = [];
  let lineWidth = 0;

  for (let i = 0; i < words.length; i += 1) {
    const word = words[i];
    const trimmed = trimEnd(word);
    const wordWidth = displayWidth(trimmed);
    const trimmedDelta = word.length - trimmed.length;

    if (i !== 0 && hardWidth < lineWidth + wordWidth) {
      pieces[pieces.length - 1] = trimEnd(pieces[pieces.length - 1]);
      pieces.push(`\n${indent}`);
      lineWidth = indent.length;
    }

    pieces.push(word);
    lineWidth += wordWidth + trimmedDelta;
  }

  return pieces.join('');
}

/**
 * Wrap text to the given width.
 *
 * @param {string} content
 * @param {number} hardWidth
 * @returns {string}
 */
export function wrapText(content, hardWidth) {
  return splitInclusive(content, '\n')
    .map((line) => wrapLine(line, hardWidth))
    .join('');
}

/**
 * Indent every line but the first with `trailing`.
 *
 * @param {string} content
 * @param {string} trailing
 * @returns {string}
 */
export function indentLines(content, trailing) {
  return content.replaceAll('\n', `\n${trailing}`);
}
