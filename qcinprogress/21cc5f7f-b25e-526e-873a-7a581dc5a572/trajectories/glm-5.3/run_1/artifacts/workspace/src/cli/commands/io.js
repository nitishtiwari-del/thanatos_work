// Reading the color arguments of a command, from the command line or from
// standard input, ported from `src/cli/commands/io.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { PastelError } from '../error.js';
import { Config } from '../config.js';
import { parseColor } from '../../parser.js';
import { printColorspectrum, runExternalColorpicker } from '../colorpicker.js';
import { Color } from '../../color.js';
import { readSync } from 'node:fs';
import * as numbers from '../../numbers.js';

/**
 * Read a number argument, raising the command's error if it is not a number.
 *
 * @param {string} value
 * @returns {number}
 */
export function numberArg(value) {
  const parsed = numbers.parseFloat64(value);
  if (parsed === null) {
    throw new PastelError('could-not-parse-number', { number: value });
  }
  return parsed;
}

/**
 * Parse a `usize` argument, raising the command's error if it is not a number.
 *
 * @param {string} value
 * @returns {number}
 */
export function usizeArg(value) {
  const parsed = numbers.parseUsize(value);
  if (parsed === null) {
    throw new PastelError('could-not-parse-number', { number: value });
  }
  return parsed;
}

/** Whether the color picker spectrum has already been printed. */
export class PrintSpectrum {
  /**
   * @param {boolean} yes
   */
  constructor(yes) {
    this.yes = yes;
  }
}

/**
 * Read a single color from the first line of standard input.
 *
 * @returns {Color}
 */
export function colorFromStdin() {
  const line = readLine();
  if (line === null) {
    throw new PastelError('could-not-read-from-stdin');
  }
  const trimmed = trim(line);
  const color = parseColor(trimmed);
  if (color === null) {
    throw new PastelError('color-parse-error', { color: trimmed });
  }
  return color;
}

/**
 * Read one line of bytes from standard input, decoding them as UTF-8.
 *
 * @returns {string|null} null at the end of the input
 */
function readLine() {
  const buffer = readLineBuffer();
  if (buffer === null) {
    return null;
  }
  if (!isValidUtf8(buffer)) {
    throw new PastelError('color-invalid-utf8');
  }
  return buffer.toString('utf8');
}

/**
 * Read the bytes of one line, up to and including the newline.
 *
 * @returns {Buffer|null}
 */
function readLineBuffer() {
  const chunks = [];
  const STDIN_BUFFER_SIZE = 65536;
  while (true) {
    const chunk = readFromStdin(STDIN_BUFFER_SIZE);
    if (chunk === null) {
      if (chunks.length === 0) {
        return null;
      }
      return Buffer.concat(chunks);
    }
    const newline = chunk.indexOf(0x0a);
    if (newline !== -1) {
      const rest = chunk.subarray(newline + 1);
      unreadFromStdin(rest);
      chunks.push(chunk.subarray(0, newline + 1));
      return Buffer.concat(chunks);
    }
    chunks.push(chunk);
  }
}

/**
 * Trim leading and trailing whitespace, like the Rust `str::trim`, which
 * includes the Unicode characters U+0009 to U+000D, U+0020, U+0085, U+00A0
 * and U+1680 and above.
 *
 * @param {string} line
 * @returns {string}
 */
function trim(line) {
  let start = 0;
  let end = line.length;
  while (start < end && isWhitespace(line[start])) {
    start += 1;
  }
  while (end > start && isWhitespace(line[end - 1])) {
    end -= 1;
  }
  return line.slice(start, end);
}

/**
 * Whether a character has the Unicode White_Space property, which Rust's
 * `str::trim` removes from both ends of a string.
 *
 * @param {string} char
 * @returns {boolean}
 */
function isWhitespace(char) {
  const codePoint = /** @type {number} */ (char.codePointAt(0));
  return (
    (codePoint >= 0x09 && codePoint <= 0x0d) ||
    codePoint === 0x20 ||
    codePoint === 0x85 ||
    codePoint === 0xa0 ||
    codePoint === 0x1680 ||
    (codePoint >= 0x2000 && codePoint <= 0x200a) ||
    codePoint === 0x2028 ||
    codePoint === 0x2029 ||
    codePoint === 0x202f ||
    codePoint === 0x205f ||
    codePoint === 0x3000
  );
}

/**
 * @param {Buffer} buffer
 * @returns {boolean}
 */
function isValidUtf8(buffer) {
  let i = 0;
  while (i < buffer.length) {
    const byte = buffer[i];
    if (byte < 0x80) {
      i += 1;
    } else if ((byte & 0xe0) === 0xc0) {
      if (i + 1 >= buffer.length || (buffer[i + 1] & 0xc0) !== 0x80) {
        return false;
      }
      i += 2;
    } else if ((byte & 0xf0) === 0xe0) {
      if (i + 2 >= buffer.length || (buffer[i + 1] & 0xc0) !== 0x80 || (buffer[i + 2] & 0xc0) !== 0x80) {
        return false;
      }
      i += 3;
    } else if ((byte & 0xf8) === 0xf0) {
      if (i + 3 >= buffer.length || (buffer[i + 1] & 0xc0) !== 0x80 || (buffer[i + 2] & 0xc0) !== 0x80 || (buffer[i + 3] & 0xc0) !== 0x80) {
        return false;
      }
      i += 4;
    } else {
      return false;
    }
  }
  return true;
}

/** The bytes read ahead of the current line. */
let lookahead = Buffer.alloc(0);

/**
 * @param {number} size
 * @returns {Buffer|null} null if standard input is exhausted
 */
function readFromStdin(size) {
  if (lookahead.length > 0) {
    const chunk = lookahead;
    lookahead = Buffer.alloc(0);
    return chunk;
  }
  const buffer = Buffer.alloc(size);
  let read;
  try {
    read = readStdinSync(buffer);
  } catch {
    // The original reports any error of the read from standard input in the
    // same way as a color that is not valid UTF-8.
    throw new PastelError('color-invalid-utf8');
  }
  if (read === 0) {
    return null;
  }
  return buffer.subarray(0, read);
}

/**
 * @param {Buffer} chunk
 */
function unreadFromStdin(chunk) {
  lookahead = chunk;
}

/**
 * Read from standard input synchronously.
 *
 * @param {Buffer} buffer
 * @returns {number}
 */
function readStdinSync(buffer) {
  return readSync(0, buffer, 0, buffer.length);
}

/**
 * The colors given on the command line, or one color per line of standard
 * input.
 */
export class ColorArgIterator {
  /**
   * @param {Config} config
   * @param {string[] | null} args
   */
  static fromArgs(config, args) {
    if (args !== null) {
      return new ColorArgIterator('args', config, args);
    }
    if (process.stdin.isTTY === true) {
      throw new PastelError('color-arg-required');
    }
    return new ColorArgIterator('stdin', config, []);
  }

  /**
   * @param {'args'|'stdin'} source
   * @param {Config} config
   * @param {string[]} args
   */
  constructor(source, config, args) {
    this.source = source;
    this.config = config;
    this.args = [...args];
    this.index = 0;
    this.printSpectrum = new PrintSpectrum(true);
  }

  /**
   * @returns {IteratorResult<Color>}
   */
  next() {
    if (this.source === 'args') {
      if (this.index >= this.args.length) {
        return { done: true, value: undefined };
      }
      const arg = this.args[this.index];
      this.index += 1;
      return { done: false, value: fromColorArg(this.config, arg, this.printSpectrum) };
    }
    try {
      return { done: false, value: colorFromStdin() };
    } catch (error) {
      if (error instanceof PastelError && error.kind === 'could-not-read-from-stdin') {
        return { done: true, value: undefined };
      }
      throw error;
    }
  }

  /**
   * @returns {Generator<Color>}
   */
  *[Symbol.iterator]() {
    while (true) {
      const result = this.next();
      if (result.done) {
        return;
      }
      yield result.value;
    }
  }
}

/**
 * Read a color from a command line argument: `-` reads from standard input,
 * `pick` runs an external color picker, anything else is a color string.
 *
 * @param {Config} config
 * @param {string} arg
 * @param {PrintSpectrum} printSpectrum
 * @returns {Color}
 */
export function fromColorArg(config, arg, printSpectrum) {
  if (arg === '-') {
    return colorFromStdin();
  }
  if (arg === 'pick') {
    if (printSpectrum.yes) {
      printColorspectrum(config);
      printSpectrum.yes = false;
    }
    const colorStr = runExternalColorpicker(config.colorpicker);
    return fromColorArg(config, colorStr, printSpectrum);
  }
  const color = parseColor(arg);
  if (color === null) {
    throw new PastelError('color-parse-error', { color: arg });
  }
  return color;
}
