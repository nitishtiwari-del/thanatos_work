/* The persistent history, a port of rustyline's `FileHistory` with eva's
 * configuration: at most 1000 entries, lines starting with white space and
 * consecutive duplicates ignored. */

import fs from 'node:fs';

import { isWhiteSpace } from './unicode.js';

const MAX_LEN = 1000;
const VERSION_V2 = '#V2';
const NEWLINE = 0x0a;
const CARRIAGE_RETURN = 0x0d;

const DECODER = new TextDecoder('utf-8', { fatal: true });

/** Split a file into lines at `\n`, dropping a `\r` right before it. */
function splitLines(data) {
  const lines = [];
  let start = 0;
  while (start < data.length) {
    const end = data.indexOf(NEWLINE, start);
    if (end === -1) {
      lines.push(data.subarray(start));
      return lines;
    }
    let lineEnd = end;
    if (lineEnd > start && data[lineEnd - 1] === CARRIAGE_RETURN) {
      lineEnd -= 1;
    }
    lines.push(data.subarray(start, lineEnd));
    start = end + 1;
  }
  return lines;
}

/** Undo the escaping of a version two history line. */
function unescapeEntry(line) {
  let text = '';
  let rest = line;
  for (;;) {
    const index = rest.indexOf('\\');
    if (index === -1) {
      return text + rest;
    }
    const escaped = rest[index + 1];
    if (escaped === 'n') {
      text += `${rest.slice(0, index)}\n`;
    } else if (escaped === '\\') {
      text += `${rest.slice(0, index)}\\`;
    } else {
      // only line feed and back slash should have been escaped
      return line;
    }
    rest = rest.slice(index + 2);
  }
}

function escapeEntry(entry) {
  return entry.replaceAll('\\', '\\\\').replaceAll('\n', '\\n');
}

export class History {
  constructor() {
    this.entries = [];
    this.newEntries = 0;
  }

  /** Record `line` unless it is empty, blank led or the newest entry. */
  add(line) {
    if (line === '' || isWhiteSpace(String.fromCodePoint(line.codePointAt(0)))) {
      return false;
    }
    if (this.entries.length > 0 && this.entries[this.entries.length - 1] === line) {
      return false;
    }
    if (this.entries.length === MAX_LEN) {
      this.entries.shift();
    }
    this.entries.push(line);
    this.newEntries = Math.min(this.newEntries + 1, this.entries.length);
    return true;
  }

  /** Load `path`; entries read before a failure stay loaded. */
  load(path) {
    const lines = splitLines(fs.readFileSync(path));
    let v2 = false;
    for (let index = 0; index < lines.length; index++) {
      const text = DECODER.decode(lines[index]);
      if (index === 0) {
        if (text === VERSION_V2) {
          v2 = true;
        } else {
          this.add(text);
        }
      } else if (text !== '') {
        this.add(v2 ? unescapeEntry(text) : text);
      }
    }
    this.newEntries = 0;
  }

  /** Write `path`, but only when this session recorded an entry. */
  save(path) {
    if (this.entries.length === 0 || this.newEntries === 0) {
      return;
    }
    let text = `${VERSION_V2}\n`;
    for (const entry of this.entries) {
      text += `${escapeEntry(entry)}\n`;
    }
    const file = fs.openSync(path, 'w', 0o600);
    try {
      fs.writeFileSync(file, text);
      fs.fchmodSync(file, 0o600);
    } finally {
      fs.closeSync(file);
    }
    this.newEntries = 0;
  }
}
