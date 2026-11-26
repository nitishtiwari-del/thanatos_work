/* The terminal line editor: eva's settings of rustyline 16 (Emacs keys, a
 * circular file name completer, history hints, eva's syntax highlighting,
 * bracketed paste, synchronized updates and an audible bell), the way
 * rustyline's PosixRenderer draws it.
 * */

import { readdirSync, statSync } from 'node:fs';
import { homedir } from 'node:os';
import { displayWidth } from './layout.js';

const BEGIN_SYNCHRONIZED_UPDATE = '\x1b[?2026h';
const END_SYNCHRONIZED_UPDATE = '\x1b[?2026l';
const BRACKETED_PASTE_ON = '\x1b[?2004h';
const BRACKETED_PASTE_OFF = '\x1b[?2004l';
const TAB_STOP = 8;
const BREAK_CHARS = new Set(
  ' \t\n"\\\'`@$><=;|&{(\0'.split('').filter((c) => c !== '\0').concat(['\0']),
);

/// A key event, as rustyline sees one.
class KeyEvent {
  constructor(code, modifiers = 'none') {
    this.code = code;
    this.modifiers = modifiers;
  }
}

const ESC = new KeyEvent('esc');
const ENTER = new KeyEvent('enter');

/// Reads bytes and turns them into key events, the way rustyline's
/// `PosixRawReader` does. A lone escape waits for the rest of a sequence unless
/// the caller asks for it to abort, which is what happens while completing,
/// searching or typing a repeat count.
class KeyReader {
  constructor(stream) {
    this.stream = stream;
    this.buffer = Buffer.alloc(0);
    this.done = false;
    this.decoder = new TextDecoder('utf-8', { fatal: true, ignoreBOM: true });
    this.waiting = null;
    stream.on('data', (chunk) => {
      this.buffer = Buffer.concat([this.buffer, chunk]);
      this.resolveWaiting();
    });
    stream.on('end', () => {
      this.done = true;
      this.resolveWaiting();
    });
    stream.on('close', () => {
      this.done = true;
      this.resolveWaiting();
    });
  }

  resolveWaiting() {
    if (this.waiting !== null) {
      const callback = this.waiting;
      this.waiting = null;
      callback();
    }
  }

  /// Wait for more bytes or the end of the input.
  awaitData() {
    if (this.buffer.length > 0 || this.done) {
      return Promise.resolve();
    }
    return new Promise((resolve) => {
      this.waiting = resolve;
    });
  }

  /// The next character, decoding its bytes, or null at the end of the input.
  async nextChar() {
    for (;;) {
      if (this.buffer.length === 0) {
        await this.awaitData();
        if (this.buffer.length === 0) {
          return null;
        }
      }
      for (let length = 1; length <= Math.min(4, this.buffer.length); length++) {
        try {
          const char = this.decoder.decode(this.buffer.subarray(0, length));
          this.buffer = this.buffer.subarray(length);
          return char;
        } catch (error) {
          if (error instanceof TypeError) {
            continue;
          }
          throw error;
        }
      }
      // The bytes buffered are not a valid character in any length.
      if (this.done || this.buffer.length >= 4) {
        throw new Error('invalid utf-8');
      }
      await this.awaitData();
      if (this.done && this.buffer.length < 4) {
        for (let length = 1; length <= this.buffer.length; length++) {
          try {
            const char = this.decoder.decode(this.buffer.subarray(0, length));
            this.buffer = this.buffer.subarray(length);
            return char;
          } catch (error) {
            if (!(error instanceof TypeError)) {
              throw error;
            }
          }
        }
        throw new Error('invalid utf-8');
      }
    }
  }

  /// The next key event, with rustyline's key codes: control characters become
  /// the letter they stand for, so that Ctrl-X is the key `x` with the Ctrl
  /// modifier.
  async nextKey(singleEscAbort) {
    const char = await this.nextChar();
    if (char === null) {
      return null;
    }
    if (char === '\x1b') {
      if (this.buffer.length === 0) {
        if (singleEscAbort) {
          return ESC;
        }
        await this.awaitData();
      }
      if (this.buffer.length === 0) {
        return ESC;
      }
      return this.escapeSequence(true);
    }
    return keyFromChar(char);
  }

  async escapeSequence(allowRecurse) {
    const seq1 = await this.nextChar();
    if (seq1 === '[') {
      return this.escapeCsi();
    }
    if (seq1 === 'O') {
      const seq2 = await this.nextChar();
      return new KeyEvent({ A: 'up', B: 'down', C: 'right', D: 'left', H: 'home', F: 'end' }[seq2] ?? 'unknown');
    }
    if (seq1 === '\x1b') {
      if (!allowRecurse) {
        return ESC;
      }
      if (this.buffer.length === 0) {
        await this.awaitData();
      }
      if (this.buffer.length === 0) {
        return ESC;
      }
      const key = await this.escapeSequence(false);
      return withAlt(key);
    }
    return withAlt(keyFromChar(seq1));
  }

  async escapeCsi() {
    const seq2 = await this.nextChar();
    if (seq2 >= '0' && seq2 <= '9') {
      if (seq2 === '0' || seq2 === '9') {
        return new KeyEvent('unknown');
      }
      return this.extendedEscape(seq2);
    }
    if (seq2 === '[') {
      return new KeyEvent('unknown');
    }
    const shifted = 'abcd'.includes(seq2);
    return new KeyEvent(
      {
        A: 'up',
        B: 'down',
        C: 'right',
        D: 'left',
        F: 'end',
        H: 'home',
        Z: 'backtab',
        a: 'up',
        b: 'down',
        c: 'right',
        d: 'left',
      }[seq2] ?? 'unknown',
      shifted ? 'shift' : 'none',
    );
  }

  async extendedEscape(seq2) {
    const seq3 = await this.nextChar();
    if (seq3 === '~') {
      return new KeyEvent(
        { 1: 'home', 2: 'insert', 3: 'delete', 4: 'end', 5: 'pageup', 6: 'pagedown', 7: 'home', 8: 'end' }[seq2] ??
          'unknown',
      );
    }
    if (seq3 >= '0' && seq3 <= '9') {
      const seq4 = await this.nextChar();
      if (seq4 === '~') {
        return new KeyEvent('unknown');
      }
      if (seq4 === ';') {
        await this.nextChar();
        return new KeyEvent('unknown');
      }
      if (seq4 >= '0' && seq4 <= '9') {
        const seq5 = await this.nextChar();
        if (seq5 !== '~') {
          return new KeyEvent('unknown');
        }
        if (seq2 === '2' && seq3 === '0' && seq4 === '0') {
          return new KeyEvent('pasteStart');
        }
        if (seq2 === '2' && seq3 === '0' && seq4 === '1') {
          return new KeyEvent('pasteEnd');
        }
        return new KeyEvent('unknown');
      }
      return new KeyEvent('unknown');
    }
    if (seq3 === ';') {
      const seq4 = await this.nextChar();
      const seq5 = await this.nextChar();
      const key = { A: 'up', B: 'down', C: 'right', D: 'left', F: 'end', H: 'home' }[seq5];
      const modifiers = {
        2: 'shift',
        3: 'alt',
        4: 'alt-shift',
        5: 'ctrl',
        6: 'ctrl-shift',
        7: 'ctrl-alt',
        8: 'ctrl-alt-shift',
      }[seq4];
      if (seq2 !== '1' || key === undefined || modifiers === undefined) {
        return new KeyEvent('unknown');
      }
      return new KeyEvent(key, modifiers);
    }
    return new KeyEvent('unknown');
  }

  /// The text of a bracketed paste, up to its end marker.
  async readPastedText() {
    let text = '';
    for (;;) {
      const char = await this.nextChar();
      if (char === null) {
        break;
      }
      if (char === '\x1b') {
        const key = await this.escapeSequence(true);
        if (key.code === 'pasteEnd') {
          break;
        }
        continue;
      }
      text += char;
    }
    return text.replaceAll('\r\n', '\n').replaceAll('\r', '\n');
  }

  close() {
    this.stream.unref?.();
  }
}

/// Split a string into extended grapheme clusters.
const segmenter = new Intl.Segmenter(undefined, { granularity: 'grapheme' });
export function graphemes(text) {
  return [...segmenter.segment(text)].map((segment) => segment.segment);
}

/// The key event a character stands for, as rustyline's `KeyEvent::new` makes
/// it: control characters are the letters they are typed with.
function keyFromChar(char) {
  const code = char.codePointAt(0);
  if (code >= 0x00 && code <= 0x1f) {
    switch (code) {
      case 0x08:
        return new KeyEvent('backspace');
      case 0x09:
        return new KeyEvent('tab');
      case 0x0a:
        return new KeyEvent('J', 'ctrl');
      case 0x0d:
        return ENTER;
      case 0x1b:
        return ESC;
      case 0x1c:
        return new KeyEvent('\\', 'ctrl');
      case 0x1d:
        return new KeyEvent(']', 'ctrl');
      case 0x1e:
        return new KeyEvent('^', 'ctrl');
      case 0x1f:
        return new KeyEvent('_', 'ctrl');
      default:
        return new KeyEvent(String.fromCharCode('A'.charCodeAt(0) + code - 1), 'ctrl');
    }
  }
  if (code === 0x7f) {
    return new KeyEvent('backspace');
  }
  if (code === 0x9b) {
    return new KeyEvent('esc', 'shift');
  }
  return new KeyEvent(char);
}

/// The same key with the Alt modifier added.
function withAlt(key) {
  if (key.modifiers === 'none') {
    return new KeyEvent(key.code, 'alt');
  }
  return new KeyEvent(key.code, `alt-${key.modifiers}`);
}

/// The line being edited, with its cursor. The cursor sits between grapheme
/// clusters, counted in clusters.
class LineBuffer {
  constructor() {
    this.text = '';
    this.clusters = [''];
    this.position = 0;
  }

  /// Rebuild the grapheme cluster list from the text.
  set(text) {
    this.text = text;
    this.clusters = graphemes(text);
  }

  /// The cursor's position in grapheme clusters, kept at a cluster boundary.
  get pos() {
    return this.position;
  }

  set pos(value) {
    this.position = Math.max(0, Math.min(this.clusters.length, value));
  }

  /// The text left of the cursor.
  before() {
    return this.clusters.slice(0, this.position).join('');
  }

  /// The text from the cursor on.
  after() {
    return this.clusters.slice(this.position).join('');
  }

  insert(text, at = this.position) {
    this.set(this.clusters.slice(0, at).join('') + text + this.clusters.slice(at).join(''));
    this.pos = at + graphemes(text).length;
  }

  /// Remove the clusters between `start` and `end`, returning the text.
  remove(start, end) {
    const removed = this.clusters.slice(start, end).join('');
    this.set(this.clusters.slice(0, start).join('') + this.clusters.slice(end).join(''));
    this.pos = start;
    return removed;
  }

  /// Move by `count` clusters, right (positive) or left (negative).
  move(count) {
    this.pos = this.position + count;
  }

  /// The start of the current line: after the last newline before the cursor.
  startOfLine() {
    for (let index = this.position - 1; index >= 0; index--) {
      if (this.clusters[index].includes('\n')) {
        return index + 1;
      }
    }
    return 0;
  }

  /// The end of the current line: at the next newline, or the end of the text.
  endOfLine() {
    for (let index = this.position; index < this.clusters.length; index++) {
      if (this.clusters[index].includes('\n')) {
        return index;
      }
    }
    return this.clusters.length;
  }

  isEndOfInput() {
    return this.position >= this.clusters.length;
  }
}

/// The kill ring: killed text can be yanked back, cycling through the ring.
class KillRing {
  constructor(capacity = 60) {
    this.capacity = capacity;
    this.items = [];
    this.index = 0;
  }

  reset() {
    this.index = 0;
  }

  kill(text, direction) {
    if (this.items.length !== 0 && this.index === 0 && direction === 'forward') {
      const last = this.items[this.items.length - 1];
      if (last.direction === direction) {
        this.items[this.items.length - 1] = { text: last.text + text, direction };
        return;
      }
    }
    if (this.items.length !== 0 && this.index === 0 && direction === 'backward') {
      const last = this.items[this.items.length - 1];
      if (last.direction === direction) {
        this.items[this.items.length - 1] = { text: text + last.text, direction };
        return;
      }
    }
    if (this.items.length === this.capacity) {
      this.items.shift();
    }
    this.items.push({ text, direction });
    this.index = 0;
  }

  yank() {
    if (this.items.length === 0) {
      return undefined;
    }
    return this.items[this.items.length - 1 - Math.min(this.index, this.items.length - 1)].text;
  }

  yankPop() {
    this.index += 1;
    if (this.index >= this.items.length) {
      this.index = 0;
    }
    return this.yank();
  }
}

/// One group of edits that can be undone together.
class Changeset {
  constructor() {
    this.groups = [];
    this.current = null;
    this.lastInsert = null;
  }

  begin() {
    if (this.current === null) {
      this.current = [];
    }
  }

  end() {
    if (this.current !== null && this.current.length > 0) {
      this.groups.push(this.current);
    }
    this.current = null;
  }

  insert(text, at) {
    if (this.current === null) {
      this.current = [];
    }
    this.current.push({ kind: 'insert', text, at });
    this.lastInsert = text;
  }

  remove(text, at) {
    if (this.current === null) {
      this.current = [];
    }
    this.current.push({ kind: 'remove', text, at });
  }

  /// Undo the last group, returning the edit to apply in its place.
  undo() {
    const group = this.groups.pop();
    if (group === undefined) {
      return null;
    }
    return group
      .slice()
      .reverse()
      .map((change) => (change.kind === 'insert' ? { kind: 'remove', at: change.at, count: graphemes(change.text).length } : { kind: 'insert', text: change.text, at: change.at }));
  }
}

/// The state of one line being read: the line, its layout on the screen and
/// everything the commands change.
class LineEditor {
  constructor({ history, highlighter, hinter, completer }) {
    this.history = history;
    this.highlighter = highlighter;
    this.hinter = hinter;
    this.completer = completer;
    this.killRing = new KillRing();
    this.changes = new Changeset();
    this.reset('');
  }

  reset(prompt) {
    this.prompt = prompt;
    this.line = new LineBuffer();
    this.savedLine = new LineBuffer();
    this.historyIndex = this.history.length();
    this.hint = null;
    this.layout = { promptSize: { row: 0, col: 0 }, cursor: { row: 0, col: 0 }, end: { row: 0, col: 0 } };
    this.yankSize = 0;
    this.numArgs = null;
    this.positive = true;
    this.lastCmd = null;
  }

  // -- rendering ----------------------------------------------------------

  write(text) {
    process.stdout.write(text);
  }

  /// The position `text` would end at, drawn from `origin`, skipping ANSI
  /// escape sequences, as the terminal is `cols` wide.
  calculatePosition(text, origin) {
    let position = { ...origin };
    let escape = 0;
    for (const cluster of graphemes(text)) {
      if (cluster === '\n') {
        position = { row: position.row + 1, col: 0 };
        continue;
      }
      let width;
      if (cluster === '\t') {
        width = TAB_STOP - (position.col % TAB_STOP);
      } else {
        width = 0;
        for (const char of [...cluster]) {
          if (escape === 0 && char === '\x1b') {
            escape = 1;
          } else if (escape === 1) {
            escape = char === '[' ? 2 : 0;
          } else if (escape === 2) {
            if (!(char === ';' || (char >= '0' && char <= '9'))) {
              escape = 0;
            }
          }
          if (escape === 0) {
            width += displayWidth(char);
          }
        }
      }
      position = { row: position.row, col: position.col + width };
      if (position.col > this.columns) {
        position = { row: position.row + 1, col: width };
      }
    }
    if (position.col === this.columns) {
      position = { row: position.row + 1, col: 0 };
    }
    return position;
  }

  computeLayout(promptSize, info) {
    const cursor = this.calculatePosition(this.line.before(), promptSize);
    let end =
      this.line.position === this.line.clusters.length
        ? cursor
        : this.calculatePosition(this.line.after(), cursor);
    if (info !== null) {
      end = this.calculatePosition(info, end);
    }
    return { promptSize, cursor, end };
  }

  clearOldRows(layout) {
    const rowMovement = Math.max(0, layout.end.row - layout.cursor.row);
    let buffer = '';
    if (rowMovement > 0) {
      buffer += `\x1b[${rowMovement}B`;
    }
    for (let i = 0; i < layout.end.row; i++) {
      buffer += '\r\x1b[K\x1b[A';
    }
    buffer += '\r\x1b[K';
    this.write(buffer);
  }

  /// Draw the prompt, the line and the hint, then place the cursor.
  refresh(prompt, promptSize, info) {
    this.write(BEGIN_SYNCHRONIZED_UPDATE);
    const newLayout = this.computeLayout(promptSize, info);
    this.clearOldRows(this.layout);
    this.write(prompt);
    this.write(this.highlighter.highlight(this.line.text, this.line.position));
    if (info !== null) {
      this.write(this.highlighter.highlightHint(info));
    }
    if (newLayout.end.col === 0 && newLayout.end.row > 0) {
      // The line ends at the first column, so it needs a newline of its own
      // to keep the next thing printed off it.
      const last = info === null ? this.line.text : info;
      if (!last.endsWith('\n')) {
        this.write('\n');
      }
    }
    const movement = newLayout.end.row - newLayout.cursor.row;
    if (movement > 0) {
      this.write(`\x1b[${movement}A`);
    }
    if (newLayout.cursor.col > 0) {
      this.write(`\r\x1b[${newLayout.cursor.col}C`);
    } else {
      this.write('\r');
    }
    this.write(END_SYNCHRONIZED_UPDATE);
    this.layout = newLayout;
    this.promptSize = promptSize;
  }

  /// Redraw the line with its hint, if any.
  refreshLine() {
    this.hint = this.hinter.hint(this.line.text, this.line.position, this.history, this.historyIndex);
    this.refresh(this.prompt, this.layout.promptSize, this.hint);
  }

  /// Redraw the line with `msg` in place of the hint, or with no hint at all.
  refreshLineWithMsg(msg) {
    this.hint = null;
    this.refresh(this.prompt, this.layout.promptSize, msg);
  }

  refreshPromptAndLine(prompt) {
    const promptSize = this.calculatePosition(prompt, { row: 0, col: 0 });
    this.hint = this.hinter.hint(this.line.text, this.line.position, this.history, this.historyIndex);
    this.refresh(prompt, promptSize, this.hint);
  }

  /// Move the cursor to where the line says it should be now.
  moveCursor(kind) {
    const cursor = this.calculatePosition(this.line.before(), this.layout.promptSize);
    if (this.layout.cursor.row === cursor.row && this.layout.cursor.col === cursor.col) {
      return;
    }
    // eva's highlighter always asks for the whole line to be redrawn.
    this.refresh(this.prompt, this.layout.promptSize, null);
  }

  beep() {
    this.write('\x07');
  }

  clearScreen() {
    this.write('\x1b[H\x1b[J');
    this.layout.cursor = { row: 0, col: 0 };
    this.layout.end = { row: 0, col: 0 };
  }

  // -- editing ------------------------------------------------------------

  editInsert(text) {
    this.changes.begin();
    this.line.insert(text);
    this.changes.insert(text, this.line.position - graphemes(text).length);
    this.changes.end();
    this.refreshLine();
  }

  /// Kill the clusters between two positions, adding them to the kill ring.
  editKill(start, end) {
    if (start === end) {
      return;
    }
    const direction = start < this.line.position ? 'backward' : 'forward';
    const text = this.line.remove(Math.min(start, end), Math.max(start, end));
    this.changes.begin();
    this.changes.remove(text, Math.min(start, end));
    this.changes.end();
    this.killRing.kill(text, direction);
    this.refreshLine();
  }

  killMovement(movement) {
    const range = this.movementRange(movement);
    if (range === null) {
      return;
    }
    this.editKill(range.start, range.end);
  }

  editYank(text) {
    if (text === undefined) {
      this.beep();
      return;
    }
    this.changes.begin();
    this.line.insert(text);
    this.changes.insert(text, this.line.position - graphemes(text).length);
    this.changes.end();
    this.yankSize = graphemes(text).length;
    this.refreshLine();
  }

  editYankPop(text) {
    if (this.yankSize === 0) {
      this.beep();
      return;
    }
    const start = this.line.position - this.yankSize;
    this.line.remove(start, this.line.position);
    this.changes.begin();
    this.changes.remove(text, start);
    this.line.insert(text, start);
    this.changes.insert(text, start);
    this.changes.end();
    this.yankSize = graphemes(text).length;
    this.refreshLine();
  }

  moveCursorTo(position) {
    if (position === this.line.position) {
      return;
    }
    this.line.pos = position;
    this.moveCursor('MoveCursor');
  }

  /// Where a movement would take the cursor, in clusters.
  movementRange(movement) {
    const { count, kind, at, word } = movement;
    const clusters = this.line.clusters;
    const position = this.line.position;
    switch (kind) {
      case 'forwardChar':
        return { start: position, end: Math.min(clusters.length, position + count) };
      case 'backwardChar':
        return { start: Math.max(0, position - count), end: position };
      case 'endOfLine':
        return { start: position, end: this.line.endOfLine() };
      case 'beginningOfLine':
        return { start: this.line.startOfLine(), end: position };
      case 'wholeLine':
        return { start: 0, end: clusters.length };
      case 'endOfBuffer':
        return { start: position, end: clusters.length };
      case 'beginningOfBuffer':
        return { start: 0, end: position };
      case 'forwardWord':
      case 'backwardWord': {
        if (kind === 'forwardWord') {
          return { start: position, end: wordPosition(clusters, position, count, at, word, 1) };
        }
        return { start: wordPosition(clusters, position, count, 'start', word, -1), end: position };
      }
      default:
        return null;
    }
  }

  /// Apply a movement to the cursor.
  move(movement) {
    const range = this.movementRange(movement);
    if (range === null) {
      return;
    }
    const position = movement.kind === 'backwardWord' || movement.kind === 'beginningOfLine' ||
      movement.kind === 'beginningOfBuffer' || movement.kind === 'backwardChar'
      ? range.start
      : range.end;
    this.moveCursorTo(position);
  }

  /// Change the case of the word at the cursor.
  editWord(movement, transform) {
    const range = this.movementRange(movement);
    if (range === null || range.start === range.end) {
      return;
    }
    const text = this.line.clusters.slice(range.start, range.end).join('');
    const changed = transform(text);
    this.line.remove(range.start, range.end);
    this.line.insert(changed, range.start);
    this.line.pos = movement.kind === 'forwardWord' ? this.line.position : range.start;
    this.refreshLine();
  }

  /// Exchange the grapheme before the cursor with the one at it.
  editTransposeChars() {
    const clusters = this.line.clusters;
    if (clusters.length < 2 || this.line.position === 0) {
      this.beep();
      return;
    }
    if (this.line.position === clusters.length) {
      this.line.pos = this.line.position - 1;
    }
    const at = this.line.position;
    const first = clusters[at - 1];
    const second = clusters[at] ?? '';
    this.line.remove(at - 1, at + (second === '' ? 0 : 1));
    this.line.insert(second + first, at - 1);
    this.line.pos = at + 1;
    this.refreshLine();
  }

  editTransposeWords(count) {
    const clusters = this.line.clusters;
    if (clusters.length === 0) {
      this.beep();
      return;
    }
    const position = this.line.position;
    const wordStart = wordPosition(clusters, position, 1, 'afterEnd', 'emacs', -1);
    const wordEnd = wordPosition(clusters, position, 1, 'afterEnd', 'emacs', 1);
    if (wordStart === position || wordEnd === wordStart) {
      this.beep();
      return;
    }
    const first = clusters.slice(wordStart, wordEnd).join('');
    const nextStart = wordPosition(clusters, wordEnd, 1, 'afterEnd', 'emacs', 1);
    if (nextStart === wordEnd) {
      this.beep();
      return;
    }
    const nextEnd = wordPosition(clusters, nextStart, 1, 'afterEnd', 'emacs', 1);
    const second = clusters.slice(nextStart, nextEnd).join('');
    this.line.remove(wordStart, nextEnd);
    this.line.insert(second + first, wordStart);
    this.line.pos = nextEnd;
    this.refreshLine();
  }

  /// Undo the last group of changes.
  undo() {
    const group = this.changes.undo();
    if (group === null) {
      this.beep();
      return;
    }
    for (const change of group) {
      if (change.kind === 'remove') {
        this.line.remove(change.at, change.at + change.count);
      } else {
        this.line.insert(change.text, change.at);
      }
    }
    this.refreshLine();
  }
}

/// The position of the `count`-th word boundary from `position`, moving in
/// `direction`. `at` decides whether the boundary is the start or the end of
/// the word, and `word` how words are separated.
function wordPosition(clusters, position, count, at, word, direction) {
  const isWordChar = (cluster) => {
    const char = [...cluster][0];
    if (word === 'big') {
      return !/\s/.test(cluster);
    }
    if (word === 'vi') {
      return !/[^\w*]/.test(cluster);
    }
    // Emacs: words are made of letters, digits and underscores.
    return /[\w]/.test(char);
  };
  let index = position;
  for (let n = 0; n < count; n++) {
    if (direction > 0) {
      while (index < clusters.length && !isWordChar(clusters[index])) {
        index++;
      }
      const start = index;
      while (index < clusters.length && isWordChar(clusters[index])) {
        index++;
      }
      if (at === 'start') {
        index = start;
      } else if (at === 'afterEnd') {
        // index is already at the end of the word
      }
    } else {
      while (index > 0 && !isWordChar(clusters[index - 1])) {
        index--;
      }
      while (index > 0 && isWordChar(clusters[index - 1])) {
        index--;
      }
    }
  }
  return index;
}

/// The candidates a file name completer offers for the text before the cursor.
export function completePath(line, position) {
  const before = [...line];
  const text = before.slice(0, position).join('');
  const quote = findUnclosedQuote(text);
  let start;
  let path;
  let escapeChar;
  let breakTest;
  if (quote !== null) {
    start = quote.index + 1;
    path = text.slice(start);
    if (quote.kind === 'double') {
      // In double quotes not every break character needs escaping.
      path = unescape(path, '\\');
      escapeChar = '\\';
      breakTest = (char) => '"$\\`'.includes(char);
    } else {
      escapeChar = null;
      breakTest = isBreakChar;
    }
  } else {
    [start, path] = extractWord(text, '\\', isBreakChar);
    path = unescape(path, '\\');
    escapeChar = '\\';
    breakTest = isBreakChar;
  }
  return { start, candidates: filenameComplete(path, escapeChar, breakTest, quote?.kind ?? 'none') };
}

function isBreakChar(char) {
  return BREAK_CHARS.has(char);
}

function unescape(text, escapeChar) {
  if (escapeChar === null || !text.includes(escapeChar)) {
    return text;
  }
  let result = '';
  let escaped = false;
  for (const char of [...text]) {
    if (escaped) {
      result += char;
      escaped = false;
    } else if (char === escapeChar) {
      escaped = true;
    } else {
      result += char;
    }
  }
  return result;
}

/// Escape the characters that break a word in the completed path.
function escapePath(text, escapeChar, breakTest, quote) {
  if (quote === 'single') {
    return text;
  }
  if (![...text].some(breakTest)) {
    return text;
  }
  if (escapeChar === null) {
    return `"${text}"`;
  }
  let result = '';
  for (const char of [...text]) {
    if (breakTest(char)) {
      result += escapeChar;
    }
    result += char;
  }
  return result;
}

/// The start of the word the cursor is in, and the word itself.
function extractWord(line, escapeChar, breakTest) {
  if (line === '') {
    return [0, ''];
  }
  let start = null;
  const chars = [...line];
  for (let index = chars.length - 1; index >= 0; index--) {
    const char = chars[index];
    if (escapeChar !== null && start !== null && char === escapeChar) {
      start = null;
      continue;
    }
    if (breakTest(char)) {
      start = index + 1;
      if (escapeChar === null) {
        break;
      }
    }
  }
  if (start === null) {
    return [0, line];
  }
  return [start, chars.slice(start).join('')];
}

/// The last unclosed quote in `line`, if any.
function findUnclosedQuote(line) {
  let mode = 'normal';
  let index = 0;
  let quoteIndex = 0;
  for (const [position, char] of [...line].entries()) {
    if (mode === 'double') {
      if (char === '"') {
        mode = 'normal';
      } else if (char === '\\') {
        mode = 'escapeDouble';
      }
    } else if (mode === 'escape') {
      mode = 'normal';
    } else if (mode === 'escapeDouble') {
      mode = 'double';
    } else if (mode === 'single') {
      if (char === "'") {
        mode = 'normal';
      }
    } else if (char === '"') {
      mode = 'double';
      quoteIndex = position;
    } else if (char === '\\') {
      mode = 'escape';
    } else if (char === "'") {
      mode = 'single';
      quoteIndex = position;
    }
    index = position;
  }
  if (mode === 'double' || mode === 'single') {
    return { index: quoteIndex, kind: mode === 'double' ? 'double' : 'single' };
  }
  return null;
}

/// The file names in `path`'s directory that start with its file name.
function filenameComplete(path, escapeChar, breakTest, quote) {
  const sep = '/';
  const cut = path.lastIndexOf(sep);
  const dirName = cut === -1 ? '' : path.slice(0, cut + sep.length);
  const fileName = cut === -1 ? path : path.slice(cut + sep.length);
  let dir = dirName;
  if (dirName.startsWith('~')) {
    dir = homedir() + dirName.slice(1);
  } else if (dirName !== '' && !dirName.startsWith('/')) {
    dir = `${process.cwd()}/${dirName}`;
  }
  const candidates = [];
  let entries;
  try {
    entries = readdirSync(dir === '' ? '.' : dir, { withFileTypes: true });
  } catch (error) {
    return candidates;
  }
  for (const entry of entries) {
    const name = entry.name;
    if (!name.startsWith(fileName)) {
      continue;
    }
    let replacement = dirName + name;
    try {
      const stat = statSync(dir === '' ? name : `${dir}/${name}`);
      if (stat.isDirectory()) {
        replacement += sep;
      }
    } catch (error) {
      continue;
    }
    candidates.push({ display: name, replacement: escapePath(replacement, escapeChar, breakTest, quote) });
  }
  candidates.sort((a, b) => (a.display < b.display ? -1 : a.display > b.display ? 1 : 0));
  return candidates;
}

/// The number of columns the terminal has, with the 80 a terminal without a
/// size falls back to.
function winColumns() {
  const columns = process.stdout.columns;
  return Number.isInteger(columns) && columns > 0 ? columns : 80;
}

/// The number of rows the terminal has, with as many as needed for a terminal
/// without a size.
function winRows() {
  const rows = process.stdout.rows;
  return Number.isInteger(rows) && rows > 0 ? rows : 65535;
}

/// The terminal eva reads a line from, with all the state of the line being
/// edited.
export class Terminal extends LineEditor {
  constructor(options) {
    super(options);
    this.reader = new KeyReader(process.stdin);
    // A pseudo-terminal created with no size counts as 80 columns and as many
    // rows as needed.
    this.columns = winColumns();
    this.rows = winRows();
    this.onResize = () => {
      const oldColumns = this.columns;
      this.columns = winColumns();
      this.rows = winRows();
      if (this.columns !== oldColumns && (this.layout.end.row > 0 || this.layout.end.col >= this.columns)) {
        this.layout.promptSize = this.calculatePosition(this.prompt, { row: 0, col: 0 });
        this.refreshLine();
      }
    };
    process.stdout.on('resize', this.onResize);
  }

  /// Read one line. Returns the line, `null` when the input ended, or
  /// `'interrupted'` when the user pressed Ctrl-C.
  async readline(prompt) {
    this.reset(prompt);
    this.layout.promptSize = this.calculatePosition(prompt, { row: 0, col: 0 });
    process.stdin.setRawMode(true);
    process.stdin.resume();
    this.write(BRACKETED_PASTE_ON);
    this.refreshLine();
    try {
      for (;;) {
        const command = await this.nextCommand(false);
        if (command === null) {
          // The end of the input: leave the line as the user typed it.
          this.refreshLineWithMsg(null);
          this.write('\n');
          return null;
        }
        const done = await this.execute(command);
        if (done !== undefined) {
          // The line is accepted: leave it without its hint, then move the
          // cursor behind it so that what the program prints next goes there.
          this.refreshLineWithMsg(null);
          if (this.line.position !== this.line.clusters.length) {
            this.line.pos = this.line.clusters.length;
            this.refresh(this.prompt, this.layout.promptSize, null);
          }
          this.write('\n');
          return done;
        }
      }
    } finally {
      process.stdin.setRawMode(false);
      process.stdin.pause();
      this.write(BRACKETED_PASTE_OFF);
    }
  }

  /// Stop listening to the terminal and let the input go.
  close() {
    process.stdout.off('resize', this.onResize);
    this.reader.close();
  }


  /// The next command, reading keys until one makes a command.
  async nextCommand(singleEscAbort) {
    this.numArgs = null;
    this.positive = true;
    for (;;) {
      const key = await this.reader.nextKey(singleEscAbort);
      if (key === null) {
        return null;
      }
      if (key.code === 'unknown') {
        this.beep();
        continue;
      }
      // A repeat count typed with Alt-digits.
      if (key.modifiers === 'alt' && key.code >= '0' && key.code <= '9') {
        await this.readDigitArgument(key.code);
        continue;
      }
      if (key.modifiers === 'alt' && key.code === '-') {
        await this.readDigitArgument(key.code);
        continue;
      }
      const command = this.commandFor(key);
      if (command.kind === 'quotedInsert') {
        const next = await this.reader.nextKey(false);
        if (next === null) {
          return null;
        }
        this.editInsert(next.code);
        continue;
      }
      if (command.kind === 'ctrlX') {
        const next = await this.reader.nextKey(false);
        if (next === null) {
          return null;
        }
        if (next.code === 'esc' || (next.modifiers === 'ctrl' && next.code === '\x07')) {
          this.refreshLineWithMsg(null);
          continue;
        }
        if (next.modifiers === 'ctrl' && next.code === '\x15') {
          this.undo();
          continue;
        }
        if (next.code === 'backspace') {
          this.killMovement({ kind: 'beginningOfLine', count: this.count() });
          continue;
        }
        this.beep();
        continue;
      }
      if (command.kind === 'charSearch') {
        const next = await this.reader.nextKey(false);
        if (next === null) {
          return null;
        }
        if (next.modifiers !== 'none' || [...next.code].length !== 1) {
          this.beep();
          continue;
        }
        this.charSearch(next.code, command.direction);
        continue;
      }
      return command;
    }
  }

  /// Read the digits of a repeat count, showing it as a prompt.
  async readDigitArgument(digit) {
    let value = digit === '-' ? -0 : Number(digit);
    for (;;) {
      this.refreshPromptAndLine(`(arg: ${value}) `);
      const key = await this.reader.nextKey(false);
      if (key === null) {
        return;
      }
      if (key.modifiers === 'none' && key.code >= '0' && key.code <= '9') {
        value = value * 10 + Number(key.code);
        continue;
      }
      this.numArgs = Math.abs(value);
      this.positive = value >= 0;
      this.refreshLine();
      return key;
    }
  }

  count() {
    const count = Math.abs(this.numArgs ?? 1);
    return this.positive ? count : -count;
  }

  /// The command a key stands for, with eva's Emacs bindings.
  commandFor(key) {
    const positive = this.positive;
    const count = Math.abs(this.numArgs ?? 1);
    const code = key.code;
    const mods = key.modifiers;
    if (mods === 'none' || mods === 'shift') {
      switch (code) {
        case 'esc':
          return { kind: 'abort' };
        case 'enter':
          return { kind: 'acceptLine' };
        case 'tab':
          return { kind: positive ? 'complete' : 'completeBackward' };
        case 'backtab':
          return { kind: 'completeBackward' };
        case 'home':
          return { kind: 'move', movement: { kind: 'beginningOfLine', count } };
        case 'left':
          return {
            kind: 'move',
            movement: { kind: positive ? 'backwardChar' : 'forwardChar', count },
          };
        case 'right':
          if (this.hint !== null && this.line.position === this.line.clusters.length) {
            return { kind: 'completeHint' };
          }
          return {
            kind: 'move',
            movement: { kind: positive ? 'forwardChar' : 'backwardChar', count },
          };
        case 'up':
          return { kind: 'lineUpOrPreviousHistory' };
        case 'down':
          return { kind: 'lineDownOrNextHistory' };
        case 'end':
          return { kind: 'move', movement: { kind: 'endOfLine', count } };
        case 'delete':
          return {
            kind: 'kill',
            movement: { kind: positive ? 'forwardChar' : 'backwardChar', count },
          };
        case 'backspace':
          return {
            kind: 'kill',
            movement: { kind: positive ? 'backwardChar' : 'forwardChar', count },
          };
        case 'pasteStart':
          return { kind: 'paste' };
        default:
          if (code.length === 1) {
            return { kind: 'selfInsert', text: code.repeat(count) };
          }
          return { kind: 'unknown' };
      }
    }
    if (mods === 'ctrl') {
      switch (code) {
        case 'A':
          return { kind: 'move', movement: { kind: 'beginningOfLine', count } };
        case 'B':
          return {
            kind: 'move',
            movement: { kind: positive ? 'backwardChar' : 'forwardChar', count },
          };
        case 'C':
          return { kind: 'interrupt' };
        case 'D':
          if (this.line.text !== '') {
            return { kind: 'kill', movement: { kind: positive ? 'forwardChar' : 'backwardChar', count } };
          }
          return { kind: 'eof' };
        case 'E':
          return { kind: 'move', movement: { kind: 'endOfLine', count } };
        case 'F':
          return {
            kind: 'move',
            movement: { kind: positive ? 'forwardChar' : 'backwardChar', count },
          };
        case 'G':
          return { kind: 'abort' };
        case 'H':
          return {
            kind: 'kill',
            movement: { kind: positive ? 'backwardChar' : 'forwardChar', count },
          };
        case 'I':
          return { kind: positive ? 'complete' : 'completeBackward' };
        case 'J':
        case 'M':
          return { kind: 'acceptLine' };
        case 'K':
          return { kind: 'kill', movement: { kind: positive ? 'endOfLine' : 'beginningOfLine', count } };
        case 'L':
          return { kind: 'clearScreen' };
        case 'N':
          return { kind: 'nextHistory' };
        case 'P':
          return { kind: 'previousHistory' };
        case 'R':
          return { kind: 'reverseSearchHistory' };
        case 'S':
          return { kind: 'forwardSearchHistory' };
        case 'T':
          return { kind: 'transposeChars' };
        case 'U':
          return {
            kind: 'kill',
            movement: { kind: positive ? 'beginningOfLine' : 'endOfLine', count },
          };
        case 'V':
        case 'Q':
          return { kind: 'quotedInsert' };
        case 'W':
          return {
            kind: 'kill',
            movement: {
              kind: positive ? 'backwardWord' : 'forwardWord',
              count,
              at: 'afterEnd',
              word: 'big',
            },
          };
        case 'Y':
          return { kind: 'yank', count };
        case '_':
          return { kind: 'undo', count };
        case 'X':
          return { kind: 'ctrlX' };
        case ']':
          return { kind: 'charSearch', direction: positive ? 'forwardBefore' : 'backward' };
        default:
          return { kind: 'unknown' };
      }
    }
    if (mods === 'alt' || mods === 'alt-shift') {
      const char = mods === 'alt' ? code : code.toLowerCase();
      switch (char) {
        case 'b':
          return {
            kind: 'move',
            movement: { kind: positive ? 'backwardWord' : 'forwardWord', count, at: 'afterEnd', word: 'emacs' },
          };
        case 'c':
          return { kind: 'capitalizeWord' };
        case 'd':
          return {
            kind: 'kill',
            movement: {
              kind: positive ? 'forwardWord' : 'backwardWord',
              count,
              at: 'afterEnd',
              word: 'emacs',
            },
          };
        case 'f':
          return {
            kind: 'move',
            movement: { kind: positive ? 'forwardWord' : 'backwardWord', count, at: 'afterEnd', word: 'emacs' },
          };
        case 'l':
          return { kind: 'downcaseWord' };
        case 't':
          return { kind: 'transposeWords', count };
        case 'u':
          return { kind: 'upcaseWord' };
        case 'y':
          return { kind: 'yankPop' };
        case '<':
          return { kind: 'beginningOfHistory' };
        case '>':
          return { kind: 'endOfHistory' };
        case '\x7f':
          return {
            kind: 'kill',
            movement: { kind: positive ? 'backwardWord' : 'forwardWord', count, at: 'afterEnd', word: 'emacs' },
          };
        default:
          if (mods === 'alt' && code >= '0' && code <= '9') {
            return { kind: 'unknown' };
          }
          return { kind: 'unknown' };
      }
    }
    return { kind: 'unknown' };
  }

  /// Run a command. Returns a value when the line is done.
  async execute(command) {
    switch (command.kind) {
      case 'selfInsert':
        this.editInsert(command.text);
        return undefined;
      case 'paste': {
        const text = await this.reader.readPastedText();
        if (text !== '') {
          this.editInsert(text);
        }
        return undefined;
      }
      case 'move':
        this.move(command.movement);
        return undefined;
      case 'kill':
        this.killMovement(command.movement);
        return undefined;
      case 'yank': {
        const text = this.killRing.yank();
        this.editYank(text);
        return undefined;
      }
      case 'yankPop': {
        if (this.yankSize === 0) {
          this.beep();
          return undefined;
        }
        const text = this.killRing.yankPop();
        this.editYankPop(text ?? '');
        return undefined;
      }
      case 'transposeChars':
        this.editTransposeChars();
        return undefined;
      case 'transposeWords':
        this.editTransposeWords(command.count);
        return undefined;
      case 'upcaseWord':
        this.editWord(
          { kind: 'forwardWord', count: 1, at: 'afterEnd', word: 'emacs' },
          (text) => text.toUpperCase(),
        );
        return undefined;
      case 'downcaseWord':
        this.editWord(
          { kind: 'forwardWord', count: 1, at: 'afterEnd', word: 'emacs' },
          (text) => text.toLowerCase(),
        );
        return undefined;
      case 'capitalizeWord':
        this.editWord(
          { kind: 'forwardWord', count: 1, at: 'afterEnd', word: 'emacs' },
          (text) => text.toLowerCase().replace(/(^|[^\p{L}])(\p{L})/gu, (m) => m.toUpperCase()),
        );
        return undefined;
      case 'undo':
        for (let i = 0; i < Math.max(1, command.count); i++) {
          this.undo();
        }
        return undefined;
      case 'clearScreen':
        this.clearScreen();
        this.refreshLine();
        return undefined;
      case 'abort':
        this.refreshLineWithMsg(null);
        return undefined;
      case 'acceptLine':
        if (this.line.position === this.line.clusters.length || this.line.text === '') {
          return this.line.text;
        }
        this.editInsert('\n');
        return undefined;
      case 'eof':
        return this.line.text === '' ? null : undefined;
      case 'interrupt':
        return 'interrupted';
      case 'previousHistory':
      case 'lineUpOrPreviousHistory':
        this.editHistory(true);
        return undefined;
      case 'nextHistory':
      case 'lineDownOrNextHistory':
        this.editHistory(false);
        return undefined;
      case 'beginningOfHistory':
        this.editHistory(true, 0);
        return undefined;
      case 'endOfHistory':
        this.editHistory(true, this.history.length());
        return undefined;
      case 'completeHint': {
        const completion = this.hint;
        if (completion === null) {
          return undefined;
        }
        this.editInsert(completion);
        return undefined;
      }
      case 'complete':
      case 'completeBackward':
        return this.completeLine(command.kind === 'completeBackward');
      case 'reverseSearchHistory':
        return this.searchHistory(true);
      case 'forwardSearchHistory':
        return this.searchHistory(false);
      default:
        this.beep();
        return undefined;
    }
  }

  /// Walk through the history, saving the line being typed.
  editHistory(previous, target) {
    const length = this.history.length();
    let index = this.historyIndex;
    if (target === undefined) {
      index = previous ? index - 1 : index + 1;
      if (index < 0 || index > length) {
        this.beep();
        return;
      }
    } else {
      index = target;
    }
    if (this.historyIndex === length && index !== length) {
      this.savedLine = this.line;
    }
    this.historyIndex = index;
    const entry = this.history.get(index);
    this.line.set(entry ?? '');
    this.line.pos = this.line.clusters.length;
    this.refreshLine();
  }

  /// Move to the next occurrence of a character.
  charSearch(char, direction) {
    const clusters = this.line.clusters;
    if (direction === 'forwardBefore' || direction === 'forward') {
      for (let index = this.line.position + (direction === 'forward' ? 1 : 0); index < clusters.length; index++) {
        if (clusters[index] === char) {
          this.moveCursorTo(direction === 'forward' ? index + 1 : index);
          return;
        }
      }
    } else {
      for (let index = this.line.position - 1; index >= 0; index--) {
        if (clusters[index] === char) {
          this.moveCursorTo(index);
          return;
        }
      }
    }
    this.beep();
  }

  /// Complete the file name at the cursor, cycling through the candidates.
  async completeLine(backward) {
    const { start, candidates } = this.completer.complete(this.line.text, this.line.position);
    if (candidates.length === 0) {
      this.beep();
      return undefined;
    }
    const backup = this.line.text;
    const backupPos = this.line.position;
    let index = 0;
    for (;;) {
      if (index < candidates.length) {
        const candidate = candidates[index].replacement;
        this.line.set(this.line.before().slice(0, start) + candidate + this.line.after());
        this.line.pos = start + graphemes(candidate).length;
      } else {
        this.line.set(backup);
        this.line.pos = backupPos;
      }
      this.refreshLine();
      const command = await this.nextCommand(true);
      if (command === null) {
        return null;
      }
      if (command.kind === 'complete') {
        index = (index + 1) % (candidates.length + 1);
        if (index === candidates.length) {
          this.beep();
        }
        continue;
      }
      if (command.kind === 'completeBackward') {
        if (index === 0) {
          index = candidates.length;
          this.beep();
        } else {
          index = (index - 1) % (candidates.length + 1);
        }
        continue;
      }
      if (command.kind === 'abort') {
        if (index < candidates.length) {
          this.line.set(backup);
          this.line.pos = backupPos;
          this.refreshLine();
        }
        return undefined;
      }
      return this.execute(command);
    }
  }

  /// Search the history for a line, incrementally.
  async searchHistory(reverse) {
    let searchTerm = '';
    let direction = reverse ? 'reverse' : 'forward';
    let historyIndex = reverse ? this.history.length() - 1 : 0;
    let found = null;
    for (;;) {
      const title = reverse ? 'reverse' : 'forward';
      this.refreshPromptAndLine(`(${title}-i-search): ${searchTerm} `);
      if (searchTerm !== '' && found === null) {
        this.beep();
      }
      const key = await this.reader.nextKey(true);
      if (key === null) {
        return null;
      }
      if (key.code === 'enter' || (key.modifiers === 'ctrl' && (key.code === 'j' || key.code === 'm'))) {
        if (found !== null) {
          this.line.set(found);
          this.line.pos = this.line.clusters.length;
          this.historyIndex = historyIndex;
        }
        this.refreshLine();
        return undefined;
      }
      if (key.code === 'esc' || (key.modifiers === 'ctrl' && key.code === 'g')) {
        this.refreshLine();
        return undefined;
      }
      if (key.modifiers === 'ctrl' && key.code === 'r') {
        direction = 'reverse';
        continue;
      }
      if (key.modifiers === 'ctrl' && key.code === 's') {
        direction = 'forward';
        continue;
      }
      if (key.modifiers === 'ctrl' && (key.code === 'h' || key.code === 'w')) {
        searchTerm = searchTerm.slice(0, -1);
        continue;
      }
      if (key.modifiers === 'none' && key.code.length === 1) {
        searchTerm += key.code;
        const match = this.history.search(searchTerm, historyIndex, direction);
        if (match !== null) {
          found = match.entry;
          historyIndex = match.index;
        } else {
          found = null;
        }
        continue;
      }
      if (key.code === 'backspace') {
        searchTerm = searchTerm.slice(0, -1);
        continue;
      }
      this.beep();
    }
  }
}
