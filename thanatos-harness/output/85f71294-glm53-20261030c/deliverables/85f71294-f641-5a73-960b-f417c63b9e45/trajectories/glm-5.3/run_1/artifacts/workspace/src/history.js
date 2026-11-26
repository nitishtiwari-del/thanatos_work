/* The history of lines, kept in memory and stored in a file the way
 * rustyline's FileHistory does: the newer `#V2` format escapes newlines and
 * backslashes, older files are read line by line.
 * */

import { readFileSync, writeFileSync, chmodSync } from 'node:fs';
import { fileError } from './ioerr.js';

const FILE_VERSION_V2 = '#V2';

/// The characters Rust's `str::trim` and `char::is_whitespace` remove.
const WHITESPACE = /[\t\n\v\f\r \u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]/u;

export class History {
  constructor({ maxLength = 1000, ignoreSpace = true, ignoreDuplicates = true } = {}) {
    this.maxLength = maxLength;
    this.ignoreSpace = ignoreSpace;
    this.ignoreDuplicates = ignoreDuplicates;
    this.entries = [];
    /// The entries this session recorded and has not saved yet.
    this.newEntries = 0;
  }

  length() {
    return this.entries.length;
  }

  get(index) {
    return this.entries[index];
  }

  /// Record a line, if it is not one history ignores: an empty line, a line
  /// starting with white space, or a line equal to the last one recorded.
  add(line) {
    if (this.ignores(line)) {
      return false;
    }
    if (this.entries.length === this.maxLength) {
      this.entries.shift();
    }
    this.entries.push(line);
    this.newEntries = Math.min(this.newEntries + 1, this.entries.length);
    return true;
  }

  ignores(line) {
    if (this.maxLength === 0) {
      return true;
    }
    if (line === '' || (this.ignoreSpace && WHITESPACE.test([...line][0] ?? ''))) {
      return true;
    }
    if (this.ignoreDuplicates && this.entries[this.entries.length - 1] === line) {
      return true;
    }
    return false;
  }

  /// The nearest entry containing `term`, searching from `start` backwards or
  /// forwards.
  search(term, start, direction) {
    if (term === '' || start >= this.entries.length) {
      return null;
    }
    if (direction === 'reverse') {
      for (let offset = 0; start - offset >= 0; offset++) {
        const index = start - offset;
        const position = this.entries[index].indexOf(term);
        if (position !== -1) {
          return { entry: this.entries[index], index, position };
        }
      }
      return null;
    }
    for (let index = start; index < this.entries.length; index++) {
      const position = this.entries[index].indexOf(term);
      if (position !== -1) {
        return { entry: this.entries[index], index, position };
      }
    }
    return null;
  }

  /// The nearest entry starting with `term`.
  startsWith(term, start, direction) {
    if (term === '' || start >= this.entries.length) {
      return null;
    }
    if (direction === 'reverse') {
      for (let offset = 0; start - offset >= 0; offset++) {
        const index = start - offset;
        if (this.entries[index].startsWith(term)) {
          return { entry: this.entries[index], index, position: term.length };
        }
      }
      return null;
    }
    for (let index = start; index < this.entries.length; index++) {
      if (this.entries[index].startsWith(term)) {
        return { entry: this.entries[index], index, position: term.length };
      }
    }
    return null;
  }

  /// Load the history of a file, or return the error that stopped it.
  load(path) {
    let content;
    try {
      content = readFileSync(path);
    } catch (error) {
      return fileError(error);
    }
    return this.loadFrom(content);
  }

  /// Read the lines of a file, unescaping `#V2` files. Reading stops at the
  /// first line that is not UTF-8, keeping the entries read so far.
  loadFrom(content) {
    const decoder = new TextDecoder('utf-8', { fatal: true, ignoreBOM: true });
    let offset = 0;
    let first = true;
    let version2 = false;
    let error = null;
    while (offset < content.length) {
      const newline = content.indexOf(0x0a, offset);
      const terminated = newline !== -1;
      const end = terminated ? newline : content.length;
      const bytes = content.subarray(offset, end);
      offset = end + 1;
      const strip = terminated && bytes.at(-1) === 0x0d ? 1 : 0;
      let line;
      try {
        line = decoder.decode(bytes.subarray(0, bytes.length - strip));
      } catch (decodeError) {
        error = { errno: 84, kind: 'InvalidData', message: 'stream did not contain valid UTF-8' };
        break;
      }
      if (first) {
        first = false;
        if (line === FILE_VERSION_V2) {
          version2 = true;
          continue;
        }
      }
      if (line === '') {
        continue;
      }
      if (version2) {
        line = unescapeLine(line);
      }
      this.add(line);
    }
    if (error !== null) {
      return error;
    }
    this.newEntries = 0;
    return null;
  }

  /// Save the history to a file, if this session recorded anything. Returns the
  /// error that stopped it.
  save(path) {
    if (this.entries.length === 0 || this.newEntries === 0) {
      return null;
    }
    let text = `${FILE_VERSION_V2}\n`;
    for (const entry of this.entries) {
      text += `${entry.replaceAll('\\', '\\\\').replaceAll('\n', '\\n')}\n`;
    }
    try {
      writeFileSync(path, text, { flag: 'w' });
      chmodSync(path, 0o600);
    } catch (error) {
      return fileError(error);
    }
    this.newEntries = 0;
    return null;
  }
}

/// Unescape a `#V2` history line, where `\\` is a backslash and `\n` a newline.
/// Any other escape, or a line ending in a lone backslash, is taken as written.
function unescapeLine(line) {
  if (!line.includes('\\')) {
    return line;
  }
  let result = '';
  let index = 0;
  while (index < line.length) {
    if (line[index] !== '\\') {
      result += line[index];
      index++;
      continue;
    }
    const next = line[index + 1];
    if (next === 'n') {
      result += '\n';
      index += 2;
    } else if (next === '\\') {
      result += '\\';
      index += 2;
    } else if (next === undefined) {
      // A line ending in a single backslash is one entry as written.
      result += '\\';
      index++;
    } else {
      // Only newlines and backslashes should have been escaped; take the line
      // as written, as rustyline does.
      return line;
    }
  }
  return result;
}
