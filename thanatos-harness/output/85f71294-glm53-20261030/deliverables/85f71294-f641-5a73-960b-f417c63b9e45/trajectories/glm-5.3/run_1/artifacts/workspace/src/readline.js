/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import { InvalidUtf8Error } from './history.js';
import { graphemes } from './text.js';

/** Decoder for the bytes of a line of input. */
const DECODER = new TextDecoder('utf-8', { fatal: true });

/**
 * Read the lines of a stream of bytes, one at a time.
 *
 * A line ends at a line feed, which is dropped together with the carriage
 * return directly before it. A last line without a line feed is read as it
 * is, and a line that is not UTF-8 is reported.
 */
export class LineReader {
  /**
   * @param {() => Promise<Buffer|null>} read returns the next chunk of bytes,
   * or null once the stream has ended
   */
  constructor(read) {
    this.read = read;
    /** @type {Buffer} */
    this.buffer = Buffer.alloc(0);
    this.ended = false;
  }

  /**
   * Read the next line.
   *
   * @returns {Promise<string|null>} the line, or null once the input has ended
   */
  async line() {
    for (;;) {
      const lineFeed = this.buffer.indexOf(0x0a);
      if (lineFeed !== -1) {
        const stop = this.buffer[lineFeed - 1] === 0x0d ? lineFeed - 1 : lineFeed;
        const line = decode(this.buffer.subarray(0, stop));
        this.buffer = this.buffer.subarray(lineFeed + 1);
        return line;
      }
      if (this.ended) {
        if (this.buffer.length === 0) {
          return null;
        }
        const line = decode(this.buffer);
        this.buffer = Buffer.alloc(0);
        return line;
      }
      const chunk = await this.read();
      if (chunk === null) {
        this.ended = true;
        continue;
      }
      this.buffer =
        this.buffer.length === 0 ? chunk : Buffer.concat([this.buffer, chunk]);
    }
  }
}

/**
 * Decode the bytes of a line, reporting a line that is not UTF-8.
 *
 * @param {Buffer} bytes
 * @returns {string}
 */
function decode(bytes) {
  try {
    return DECODER.decode(bytes);
  } catch (error) {
    throw new InvalidUtf8Error();
  }
}

/**
 * Remove every backspace character together with the extended grapheme
 * cluster before it.
 *
 * @param {string} line
 * @returns {string}
 */
export function applyBackspace(line) {
  const out = [];
  for (const cluster of graphemes(line)) {
    if (cluster === '\b') {
      out.pop();
    } else {
      out.push(cluster);
    }
  }
  return out.join('');
}


/** Terminals without a rich line editing interface. */
const UNSUPPORTED_TERMS = ['dumb', 'cons25', 'emacs'];

/** @returns {boolean} whether the terminal is one eva cannot edit a line on */
export function isUnsupportedTerm() {
  const term = process.env.TERM;
  if (term === undefined) {
    return false;
  }
  return UNSUPPORTED_TERMS.some((name) => name === term.toLowerCase());
}

/** Escape sequences the terminal's bracketed paste mode is switched with. */
const BRACKETED_PASTE_ON = '\x1b[?2004h';
const BRACKETED_PASTE_OFF = '\x1b[?2004l';

/** Message the standard library reports for a line that is not UTF-8. */
const INVALID_UTF8 =
  'Error { kind: InvalidData, message: "stream did not contain valid UTF-8" }';

/** The bytes of the standard input, shared by every line read. */
let source = null;
/** The reader splitting the standard input into lines. */
let lineReader = null;

/** @returns {StdinSource} the bytes of the standard input */
function stdin() {
  if (source === null) {
    source = new StdinSource(process.stdin);
  }
  return source;
}

/** @returns {LineReader} the lines of the standard input */
function lines() {
  if (lineReader === null) {
    lineReader = new LineReader(() => stdin().chunk());
  }
  return lineReader;
}

/**
 * Read a line of input, editing it on a terminal and reading it as it comes
 * everywhere else.
 *
 * @param {string} prompt
 * @param {import('./editor.js').Editor|null} editor line editor of the REPL
 * @returns {Promise<{kind: string, line?: string, repr?: string}>}
 */
export async function readline(prompt, editor) {
  if (isUnsupportedTerm()) {
    process.stdout.write(prompt);
    return readDirect();
  }
  if (editor !== null && process.stdin.isTTY) {
    return readEdited(prompt, editor);
  }
  return readDirect();
}

/**
 * Read a line as it comes, without editing it.
 *
 * @returns {Promise<{kind: string, line?: string, repr?: string}>}
 */
async function readDirect() {
  try {
    const line = await lines().line();
    if (line === null) {
      return { kind: 'eof' };
    }
    return { kind: 'line', line: applyBackspace(line) };
  } catch (error) {
    if (error instanceof InvalidUtf8Error) {
      return { kind: 'io', repr: INVALID_UTF8 };
    }
    throw error;
  }
}

/**
 * Read a line on a terminal, editing it with the keys it reports.
 *
 * @param {string} prompt
 * @param {import('./editor.js').Editor} editor
 * @returns {Promise<{kind: string, line?: string, repr?: string}>}
 */
async function readEdited(prompt, editor) {
  const input = stdin();
  const wasRaw = process.stdin.isRaw;
  process.stdin.setRawMode(true);
  process.stdin.resume();
  process.stdout.write(BRACKETED_PASTE_ON);
  try {
    const result = await editor.readline(prompt, {
      read: () => input.byte(),
      poll: (timeoutMs) => input.poll(timeoutMs),
    });
    process.stdout.write(BRACKETED_PASTE_OFF);
    process.stdout.write('\n');
    return result;
  } finally {
    process.stdin.setRawMode(wasRaw ?? false);
  }
}

/**
 * The bytes of the standard input, read one byte or one chunk at a time.
 */
export class StdinSource {
  /**
   * @param {NodeJS.ReadStream} stream
   */
  constructor(stream) {
    this.iterator = stream[Symbol.asyncIterator]();
    /** @type {Buffer} */
    this.buffer = Buffer.alloc(0);
    /** @type {Promise<void>|null} */
    this.pending = null;
    this.ended = false;
  }

  /**
   * Read the next chunk of bytes.
   *
   * @returns {Promise<Buffer|null>}
   */
  async chunk() {
    if (this.buffer.length > 0) {
      const chunk = this.buffer;
      this.buffer = Buffer.alloc(0);
      return chunk;
    }
    if (this.pending !== null) {
      await this.pending;
      return this.chunk();
    }
    if (this.ended) {
      return null;
    }
    const next = await this.iterator.next();
    if (next.done) {
      this.ended = true;
      return null;
    }
    return next.value;
  }

  /**
   * Read the next byte.
   *
   * @returns {Promise<number|null>}
   */
  async byte() {
    while (this.buffer.length === 0) {
      if (this.pending !== null) {
        await this.pending;
        continue;
      }
      if (this.ended) {
        return null;
      }
      const next = await this.iterator.next();
      if (next.done) {
        this.ended = true;
        return null;
      }
      this.buffer = next.value;
    }
    const byte = this.buffer[0];
    this.buffer = this.buffer.subarray(1);
    return byte;
  }

  /**
   * Whether more bytes are waiting within the timeout.
   *
   * @param {number|null} timeoutMs null waits forever
   * @returns {Promise<boolean>}
   */
  async poll(timeoutMs) {
    if (this.buffer.length > 0) {
      return true;
    }
    if (this.pending === null) {
      this.pending = this.fill().finally(() => {
        this.pending = null;
      });
    }
    if (timeoutMs === null) {
      await this.pending;
      return this.buffer.length > 0;
    }
    return Promise.race([
      this.pending.then(() => this.buffer.length > 0),
      new Promise((resolve) => {
        setTimeout(() => resolve(this.buffer.length > 0), timeoutMs);
      }),
    ]);
  }

  /** Read the next chunk into the buffer. */
  async fill() {
    const next = await this.iterator.next();
    if (next.done) {
      this.ended = true;
      return;
    }
    this.buffer = next.value;
  }
}
