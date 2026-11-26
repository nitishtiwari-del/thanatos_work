/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import fs from 'node:fs';
import { WHITE_SPACE } from './text.js';

/** Version marker multiline aware history files start with. */
const FILE_VERSION = '#V2';
/** Permission bits a saved history file is left with. */
const FILE_MODE = 0o600;
/** The line the UTF-8 decoder of a stream reports, without the ending. */
const DECODER = new TextDecoder('utf-8', { fatal: true });

/** The in-memory history of the REPL, with the file format of rustyline. */
export class FileHistory {
  /**
   * @param {number} maxLen number of entries kept
   * @param {boolean} ignoreSpace whether lines starting with white space are
   * kept out of the history
   */
  constructor(maxLen = 1000, ignoreSpace = true) {
    this.entries = [];
    this.maxLen = maxLen;
    this.ignoreSpace = ignoreSpace;
    this.ignoreDups = true;
    /** Number of entries recorded in this session and not saved yet */
    this.newEntries = 0;
  }

  /**
   * Record a line, unless the history ignores it.
   *
   * @param {string} line
   * @returns {boolean} whether the line was recorded
   */
  add(line) {
    if (this.ignores(line)) {
      return false;
    }
    if (this.entries.length === this.maxLen) {
      this.entries.shift();
    }
    this.entries.push(line);
    this.newEntries = Math.min(this.newEntries + 1, this.entries.length);
    return true;
  }

  /**
   * The lines the history keeps out.
   *
   * @param {string} line
   * @returns {boolean}
   */
  ignores(line) {
    if (this.maxLen === 0 || line === '') {
      return true;
    }
    if (this.ignoreSpace && WHITE_SPACE.has(line[0])) {
      return true;
    }
    return Boolean(this.ignoreDups && this.entries.at(-1) === line);
  }

  /**
   * Read the entries of a history file, keeping what was written before the
   * first line that is not UTF-8.
   *
   * @param {string} path history file
   * @returns {void}
   */
  load(path) {
    const data = fs.readFileSync(path);
    const lines = splitLines(data);
    let version2 = false;
    let first = true;
    for (const line of lines) {
      if (first) {
        first = false;
        if (line === FILE_VERSION) {
          version2 = true;
          continue;
        }
        this.add(line);
        continue;
      }
      if (line === '') {
        continue;
      }
      this.add(version2 ? unescapeLine(line) : line);
    }
    this.newEntries = 0;
  }

  /**
   * Write the entries recorded in this session to the history file, replacing
   * what it held, and leave it readable by its owner only.
   *
   * @param {string} path history file
   * @returns {void}
   */
  save(path) {
    if (this.entries.length === 0 || this.newEntries === 0) {
      return;
    }
    let text = `${FILE_VERSION}\n`;
    for (const entry of this.entries) {
      text += `${entry.replace(/\\/g, '\\\\').replace(/\n/g, '\\n')}\n`;
    }
    const file = fs.openSync(path, 'w');
    try {
      fs.fchmodSync(file, FILE_MODE);
      fs.writeFileSync(file, text);
    } finally {
      fs.closeSync(file);
    }
    this.newEntries = 0;
  }
}

/**
 * Split the bytes of a file into its lines, dropping the carriage return
 * before each line feed, and stopping at the first line that is not UTF-8.
 *
 * @param {Buffer} data
 * @returns {string[]}
 */
function splitLines(data) {
  const lines = [];
  let start = 0;
  while (start < data.length) {
    const lineFeed = data.indexOf(0x0a, start);
    if (lineFeed === -1) {
      lines.push(decode(data.subarray(start)));
      break;
    }
    const stop = data[lineFeed - 1] === 0x0d ? lineFeed - 1 : lineFeed;
    lines.push(decode(data.subarray(start, stop)));
    start = lineFeed + 1;
  }
  return lines;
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

/** The line a stream of bytes was not valid UTF-8 at. */
export class InvalidUtf8Error extends Error {
  constructor() {
    super('stream did not contain valid UTF-8');
    this.name = 'InvalidUtf8Error';
  }
}

/**
 * Undo the escaping of a line of a multiline aware history file, leaving lines
 * that escape anything but a line feed or a backslash as they were written.
 *
 * @param {string} line
 * @returns {string}
 */
function unescapeLine(line) {
  let out = '';
  let rest = line;
  for (;;) {
    const at = rest.indexOf('\\');
    if (at === -1) {
      return out + rest;
    }
    const escaped = rest[at + 1];
    if (escaped === undefined || (escaped !== 'n' && escaped !== '\\')) {
      return line;
    }
    out += `${rest.slice(0, at)}${escaped === 'n' ? '\n' : '\\'}`;
    rest = rest.slice(at + 2);
  }
}

