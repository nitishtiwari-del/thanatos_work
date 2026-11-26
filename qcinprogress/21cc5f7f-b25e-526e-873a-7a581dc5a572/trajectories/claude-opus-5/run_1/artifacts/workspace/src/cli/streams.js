// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

/**
 * Synchronous access to the standard streams.
 *
 * Writes go through `fs.writeSync` so that output is never lost when the
 * process exits, and reads happen lazily line by line, the way the original
 * reads colors from standard input.
 */

import { readSync, writeSync } from 'node:fs';

import { PastelError, PastelErrorKind } from './error.js';

const STDIN_FD = 0;
const CHUNK_SIZE = 65536;

const utf8Decoder = new TextDecoder('utf-8', { fatal: true });

/**
 * Translate a Node I/O failure into the pastel error the original reports.
 *
 * @param {unknown} error
 * @returns {PastelError}
 */
function toPastelError(error) {
  const code = /** @type {{code?: string}} */ (error).code;
  if (code === 'EPIPE') {
    return new PastelError(PastelErrorKind.StdoutClosed);
  }
  return new PastelError(PastelErrorKind.IoError, String(/** @type {Error} */ (error).message));
}

/** A buffered, synchronous writer for one of the standard streams. */
export class StreamWriter {
  /**
   * @param {number} fd
   * @param {{autoFlush?: boolean, flushBefore?: StreamWriter|null}} [options]
   *   `autoFlush` writes every chunk immediately, the way the standard error
   *   stream of the original is unbuffered; `flushBefore` names a stream that
   *   is flushed first, so that the two keep their relative order.
   */
  constructor(fd, options = {}) {
    this.fd = fd;
    /** @type {string[]} */
    this.buffer = [];
    this.bufferedLength = 0;
    /** @type {boolean} */
    this.autoFlush = options.autoFlush ?? false;
    /** @type {StreamWriter|null} */
    this.flushBefore = options.flushBefore ?? null;
  }

  /**
   * @param {string} text
   */
  write(text) {
    if (this.flushBefore !== null) {
      this.flushBefore.flush();
    }
    this.buffer.push(text);
    this.bufferedLength += text.length;
    if (this.autoFlush || this.bufferedLength >= CHUNK_SIZE) {
      this.flush();
    }
  }

  /**
   * @param {string} [text]
   */
  writeLine(text = '') {
    this.write(`${text}\n`);
  }

  /** Write everything that has been buffered so far. */
  flush() {
    if (this.buffer.length === 0) {
      return;
    }
    const text = this.buffer.join('');
    this.buffer = [];
    this.bufferedLength = 0;
    const data = Buffer.from(text, 'utf8');
    let offset = 0;
    while (offset < data.length) {
      try {
        offset += writeSync(this.fd, data, offset, data.length - offset);
      } catch (error) {
        if (/** @type {{code?: string}} */ (error).code === 'EAGAIN') {
          continue;
        }
        throw toPastelError(error);
      }
    }
  }
}

/** Reads standard input lazily, one line at a time. */
export class StdinReader {
  constructor() {
    /** @type {Buffer} */
    this.pending = Buffer.alloc(0);
    this.atEnd = false;
  }

  /**
   * Read more bytes from standard input.
   *
   * @returns {boolean} whether anything was read
   */
  fill() {
    if (this.atEnd) {
      return false;
    }
    const chunk = Buffer.alloc(CHUNK_SIZE);
    let read = 0;
    try {
      read = readSync(STDIN_FD, chunk, 0, CHUNK_SIZE, null);
    } catch (error) {
      const code = /** @type {{code?: string}} */ (error).code;
      if (code === 'EAGAIN') {
        return true;
      }
      if (code === 'EOF') {
        this.atEnd = true;
        return false;
      }
      throw toPastelError(error);
    }
    if (read === 0) {
      this.atEnd = true;
      return false;
    }
    this.pending = Buffer.concat([this.pending, chunk.subarray(0, read)]);
    return true;
  }

  /**
   * Read a single line, including its trailing newline.
   *
   * @returns {string|null} the line, or `null` at the end of the input
   * @throws {PastelError} when the line is not valid UTF-8
   */
  readLine() {
    for (;;) {
      const newline = this.pending.indexOf(0x0a);
      if (newline !== -1) {
        const line = this.pending.subarray(0, newline + 1);
        this.pending = this.pending.subarray(newline + 1);
        return decode(line, new PastelError(PastelErrorKind.ColorInvalidUTF8));
      }
      if (!this.fill()) {
        if (this.pending.length === 0) {
          return null;
        }
        const line = this.pending;
        this.pending = Buffer.alloc(0);
        return decode(line, new PastelError(PastelErrorKind.ColorInvalidUTF8));
      }
    }
  }

  /**
   * Read everything that is left on standard input.
   *
   * @returns {string}
   */
  readToEnd() {
    while (this.fill()) {
      // Keep reading until the end of the input.
    }
    const all = this.pending;
    this.pending = Buffer.alloc(0);
    return decode(
      all,
      new PastelError(PastelErrorKind.IoError, 'stream did not contain valid UTF-8'),
    );
  }
}

/**
 * @param {Buffer} bytes
 * @param {PastelError} onInvalid the error to raise for malformed input
 * @returns {string}
 */
function decode(bytes, onInvalid) {
  try {
    return utf8Decoder.decode(bytes);
  } catch {
    throw onInvalid;
  }
}
