/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import { graphemes, WHITE_SPACE } from './text.js';

/** Word definitions the movements work with. */
export const Word = {
  /** non-blank characters */
  Big: 'big',
  /** alphanumeric characters */
  Emacs: 'emacs',
  /** alphanumeric characters and `_` */
  Vi: 'vi',
};

/** Where a movement stops with respect to a word. */
export const At = {
  Start: 'start',
  BeforeEnd: 'beforeEnd',
  AfterEnd: 'afterEnd',
};

/** Direction a deletion goes in, which decides how the kill ring is kept. */
export const Direction = {
  Forward: 'forward',
  Backward: 'backward',
};

/** Listens to the changes of a line, recording them for undo and the kill ring. */
export class Listener {
  /**
   * @param {Changeset} changes
   * @param {KillRing|null} killRing text the kill commands keep, if any
   */
  constructor(changes, killRing = null) {
    this.changes = changes;
    this.killRing = killRing;
    this.killing = false;
  }

  startKilling() {
    if (this.killRing !== null) {
      this.killRing.startKilling();
    }
  }

  stopKilling() {
    if (this.killRing !== null) {
      this.killRing.stopKilling();
    }
  }

  insert(idx, text) {
    this.changes.insert(idx, text);
  }

  delete(idx, text, direction) {
    this.changes.delete(idx, text);
    if (this.killRing !== null && this.killing) {
      this.killRing.kill(text, direction);
    }
  }

  replace(idx, old, text) {
    this.changes.replace(idx, old, text);
  }
}

/** The text being edited, with the cursor inside it. */
export class LineBuffer {
  constructor(text = '') {
    this.buf = text;
    this.pos = 0;
  }

  /**
   * Replace the whole text and put the cursor at `pos`.
   *
   * @param {string} text
   * @param {number} pos
   * @param {Listener} listener
   */
  update(text, pos, listener) {
    listener.replace(this.pos, this.buf, text);
    this.buf = text;
    this.pos = pos;
  }

  /** @returns {string} the text being edited */
  toString() {
    return this.buf;
  }

  /** @returns {number} the length of the text */
  get length() {
    return this.buf.length;
  }

  /** @returns {string} the text before the cursor */
  before() {
    return this.buf.slice(0, this.pos);
  }

  /** @returns {string} the text after the cursor */
  after() {
    return this.buf.slice(this.pos);
  }

  /**
   * The clusters of a text, with their offsets.
   *
   * @param {string} text
   * @returns {{start: number, end: number, text: string}[]}
   */
  static clusters(text) {
    const out = [];
    let at = 0;
    for (const cluster of graphemes(text)) {
      out.push({ start: at, end: at + cluster.length, text: cluster });
      at += cluster.length;
    }
    return out;
  }

  /** @returns {number} the start of the line the cursor is on */
  startOfLine() {
    const at = this.before().lastIndexOf('\n');
    return at === -1 ? 0 : at + 1;
  }

  /** @returns {number} the end of the line the cursor is on */
  endOfLine() {
    const at = this.buf.indexOf('\n', this.pos);
    return at === -1 ? this.buf.length : at;
  }

  /**
   * The offset just after the `n`-th cluster at the right of the cursor.
   *
   * @param {number} n
   * @returns {number|null}
   */
  nextPos(n) {
    if (this.pos >= this.buf.length) {
      return null;
    }
    const clusters = LineBuffer.clusters(this.after());
    const cluster = clusters[n - 1];
    return cluster === undefined ? null : this.pos + cluster.end;
  }

  /**
   * The offset of the `n`-th cluster at the left of the cursor.
   *
   * @param {number} n
   * @returns {number|null}
   */
  prevPos(n) {
    if (this.pos === 0) {
      return null;
    }
    const clusters = LineBuffer.clusters(this.before());
    const cluster = clusters[clusters.length - n];
    return cluster === undefined ? null : cluster.start;
  }

  /**
   * Insert a character at the cursor, `n` times.
   *
   * @param {string} char
   * @param {number} n
   * @param {Listener} listener
   */
  insertChar(char, n, listener) {
    const text = char.repeat(n);
    listener.insert(this.pos, text);
    this.buf = this.before() + text + this.after();
    this.pos += text.length;
  }

  /**
   * Insert text at the cursor.
   *
   * @param {string} text
   * @param {number} n
   * @param {Listener} listener
   * @returns {boolean} whether the text was appended at the end
   */
  yank(text, n, listener) {
    if (text === '') {
      return false;
    }
    const full = text.repeat(n);
    listener.insert(this.pos, full);
    this.buf = this.before() + full + this.after();
    this.pos += full.length;
    return true;
  }

  /**
   * Insert text at an offset, without touching the cursor.
   *
   * @param {number} idx
   * @param {string} text
   */
  insertAt(idx, text) {
    this.buf = this.buf.slice(0, idx) + text + this.buf.slice(idx);
  }

  /**
   * Remove a range of the text, without touching the cursor.
   *
   * @param {number} start
   * @param {number} end
   */
  removeRange(start, end) {
    this.buf = this.buf.slice(0, start) + this.buf.slice(end);
  }

  /**
   * Replace a range of the text, putting the cursor at its start.
   *
   * @param {number} start
   * @param {number} end
   * @param {string} text
   * @param {Listener} [listener]
   */
  replaceRange(start, end, text, listener = null) {
    const old = this.buf.slice(start, end);
    if (listener !== null) {
      listener.replace(start, old, text);
    }
    this.pos = start;
    this.buf = this.buf.slice(0, start) + text + this.buf.slice(end);
  }

  /**
   * Remove a range of the text.
   *
   * @param {number} start
   * @param {number} end
   * @param {Listener} listener
   * @returns {string} the text removed
   */
  drain(start, end, listener) {
    const removed = this.buf.slice(start, end);
    listener.delete(start, removed, end <= this.pos ? Direction.Backward : Direction.Forward);
    this.buf = this.buf.slice(0, start) + this.buf.slice(end);
    return removed;
  }

  /**
   * Delete the character at the right of the cursor.
   *
   * @param {number} n
   * @param {Listener} listener
   * @returns {string|null}
   */
  delete(n, listener) {
    const end = this.nextPos(n);
    if (end === null) {
      return null;
    }
    return this.drain(this.pos, end, listener);
  }

  /**
   * Delete the character at the left of the cursor.
   *
   * @param {number} n
   * @param {Listener} listener
   * @returns {boolean}
   */
  backspace(n, listener) {
    const start = this.prevPos(n);
    if (start === null) {
      return false;
    }
    this.drain(start, this.pos, listener);
    this.pos = start;
    return true;
  }

  /**
   * Kill the text from the cursor to the end of the line.
   *
   * @param {Listener} listener
   * @returns {boolean}
   */
  killLine(listener) {
    if (this.buf === '' || this.pos >= this.buf.length) {
      return false;
    }
    const end = this.endOfLine();
    if (this.pos === end) {
      return this.delete(1, listener) !== null;
    }
    this.drain(this.pos, end, listener);
    return true;
  }

  /**
   * Kill the text from the start of the line to the cursor.
   *
   * @param {Listener} listener
   * @returns {boolean}
   */
  discardLine(listener) {
    if (this.pos === 0 || this.buf === '') {
      return false;
    }
    const start = this.startOfLine();
    if (this.pos === start) {
      return this.backspace(1, listener);
    }
    this.drain(start, this.pos, listener);
    this.pos = start;
    return true;
  }

  /**
   * Kill the text from the start of the buffer to the cursor.
   *
   * @param {Listener} listener
   * @returns {boolean}
   */
  discardBuffer(listener) {
    if (this.pos === 0 || this.buf === '') {
      return false;
    }
    this.drain(0, this.pos, listener);
    this.pos = 0;
    return true;
  }

  /**
   * Kill the text of the words after the cursor.
   *
   * @param {number} n
   * @param {At} at
   * @param {string} word
   * @param {Listener} listener
   * @returns {boolean}
   */
  killWord(n, at, word, listener) {
    const end = this.nextWordPos(this.pos, at, word, n);
    if (end === null || end === this.pos) {
      return false;
    }
    this.drain(this.pos, end, listener);
    return true;
  }

  /**
   * Kill the words before the cursor.
   *
   * @param {number} n
   * @param {string} word
   * @param {Listener} listener
   * @returns {boolean}
   */
  deletePrevWord(n, word, listener) {
    const start = this.prevWordPos(this.pos, word, n);
    if (start === null) {
      return false;
    }
    this.drain(start, this.pos, listener);
    this.pos = start;
    return true;
  }

  /** @returns {boolean} whether the cursor is at the end of the text */
  isEndOfInput() {
    return this.pos >= this.buf.trimEnd().length;
  }

  moveBackward(n) {
    const pos = this.prevPos(n);
    if (pos === null) {
      return false;
    }
    this.pos = pos;
    return true;
  }

  moveForward(n) {
    const pos = this.nextPos(n);
    if (pos === null) {
      return false;
    }
    this.pos = pos;
    return true;
  }

  moveBufferStart() {
    if (this.pos === 0) {
      return false;
    }
    this.pos = 0;
    return true;
  }

  moveBufferEnd() {
    if (this.pos === this.buf.length) {
      return false;
    }
    this.pos = this.buf.length;
    return true;
  }

  moveHome() {
    const start = this.startOfLine();
    if (this.pos === start) {
      return false;
    }
    this.pos = start;
    return true;
  }

  moveEnd() {
    const end = this.endOfLine();
    if (this.pos === end) {
      return false;
    }
    this.pos = end;
    return true;
  }

  /**
   * Move to the previous word.
   *
   * @param {string} word
   * @param {number} n
   * @returns {boolean}
   */
  moveToPrevWord(word, n) {
    const pos = this.prevWordPos(this.pos, word, n);
    if (pos === null) {
      return false;
    }
    this.pos = pos;
    return true;
  }

  /**
   * Move to the next word.
   *
   * @param {At} at
   * @param {string} word
   * @param {number} n
   * @returns {boolean}
   */
  moveToNextWord(at, word, n) {
    const pos = this.nextWordPos(this.pos, at, word, n);
    if (pos === null) {
      return false;
    }
    this.pos = pos;
    return true;
  }

  /**
   * Exchange the character before the cursor with the one at it.
   *
   * @param {Listener} listener
   * @returns {boolean}
   */
  transposeChars(listener) {
    if (this.pos === 0 || graphemes(this.buf).length < 2) {
      return false;
    }
    if (this.pos === this.buf.length) {
      this.moveBackward(1);
    }
    const chars = this.delete(1, listener);
    this.moveBackward(1);
    this.yank(chars, 1, listener);
    this.moveForward(1);
    return true;
  }

  /**
   * The text of the range a movement covers.
   *
   * @param {{kind: string, at?: string, word?: string, n?: number}} mvt
   * @returns {string|null}
   */
  copy(mvt) {
    if (this.buf === '') {
      return null;
    }
    switch (mvt.kind) {
      case 'wholeLine': {
        const start = this.startOfLine();
        const end = this.endOfLine();
        return start === end ? null : this.buf.slice(start, this.pos);
      }
      case 'beginningOfLine': {
        const start = this.startOfLine();
        return this.pos === start ? null : this.buf.slice(start, this.pos);
      }
      case 'endOfLine': {
        const end = this.endOfLine();
        return this.pos === end ? null : this.buf.slice(this.pos, end);
      }
      case 'backwardChar':
        return this.buf.slice(Math.max(0, this.pos - mvt.n), this.pos);
      case 'forwardChar':
        return this.buf.slice(this.pos, Math.min(this.buf.length, this.pos + mvt.n));
      case 'bufferStart':
        return this.buf.slice(0, this.pos);
      case 'bufferEnd':
        return this.buf.slice(this.pos);
      case 'backwardWord': {
        const start = this.prevWordPos(this.pos, mvt.word, mvt.n);
        return start === null ? null : this.buf.slice(start, this.pos);
      }
      case 'forwardWord': {
        const end = this.nextWordPos(this.pos, mvt.at, mvt.word, mvt.n);
        return end === null ? null : this.buf.slice(this.pos, end);
      }
      default:
        return null;
    }
  }

  /**
   * Apply a movement to the text.
   *
   * @param {{kind: string, at?: string, word?: string, n?: number}} mvt
   * @param {Listener} listener
   * @param {boolean} kill whether the removed text goes to the kill ring
   * @returns {boolean} whether the text changed
   */
  kill(mvt, listener, kill) {
    if (kill) {
      listener.startKilling();
    }
    let done = false;
    switch (mvt.kind) {
      case 'wholeLine': {
        const start = this.startOfLine();
        const end = this.endOfLine();
        if (start !== end) {
          this.drain(start, end, listener);
          this.pos = start;
          done = true;
        }
        break;
      }
      case 'beginningOfLine':
        done = this.discardLine(listener);
        break;
      case 'endOfLine':
        done = this.killLine(listener);
        break;
      case 'bufferStart':
        done = this.discardBuffer(listener);
        break;
      case 'bufferEnd':
        if (this.pos < this.buf.length) {
          this.drain(this.pos, this.buf.length, listener);
          done = true;
        }
        break;
      case 'backwardChar':
        done = this.backspace(mvt.n, listener);
        break;
      case 'forwardChar':
        done = this.delete(mvt.n, listener) !== null;
        break;
      case 'backwardWord':
        done = this.deletePrevWord(mvt.n, mvt.word, listener);
        break;
      case 'forwardWord':
        done = this.killWord(mvt.n, mvt.at, mvt.word, listener);
        break;
      default:
        break;
    }
    if (kill) {
      listener.stopKilling();
    }
    return done;
  }

  /**
   * Move the cursor by a movement.
   *
   * @param {{kind: string, at?: string, word?: string, n?: number}} mvt
   * @returns {boolean}
   */
  moveTo(mvt) {
    switch (mvt.kind) {
      case 'beginningOfLine':
        return this.moveHome();
      case 'endOfLine':
        return this.moveEnd();
      case 'bufferStart':
        return this.moveBufferStart();
      case 'bufferEnd':
        return this.moveBufferEnd();
      case 'backwardChar':
        return this.moveBackward(mvt.n);
      case 'forwardChar':
        return this.moveForward(mvt.n);
      case 'backwardWord':
        return this.moveToPrevWord(mvt.word, mvt.n);
      case 'forwardWord':
        return this.moveToNextWord(mvt.at, mvt.word, mvt.n);
      default:
        return false;
    }
  }

  /**
   * The offset of the `n`-th word before `pos`.
   *
   * @param {number} pos
   * @param {string} word
   * @param {number} n
   * @returns {number|null}
   */
  prevWordPos(pos, word, n) {
    if (pos === 0) {
      return null;
    }
    const clusters = LineBuffer.clusters(this.buf.slice(0, pos));
    let at = clusters.length - 1;
    let start = 0;
    for (let i = 0; i < n; i++) {
      start = 0;
      let found = false;
      while (at > 0) {
        const current = clusters[at];
        const previous = clusters[at - 1];
        if (isStartOfWord(word, previous.text, current.text)) {
          start = current.start;
          found = true;
          break;
        }
        at -= 1;
      }
      if (!found) {
        return start === 0 ? null : start;
      }
    }
    return start;
  }

  /**
   * The offset of the `n`-th word after `pos`.
   *
   * @param {number} pos
   * @param {At} at
   * @param {string} word
   * @param {number} n
   * @returns {number|null}
   */
  nextWordPos(pos, at, word, n) {
    if (pos >= this.buf.length) {
      return null;
    }
    const clusters = LineBuffer.clusters(this.buf.slice(pos));
    let index = 0;
    let end = null;
    for (let i = 0; i < n; i++) {
      end = null;
      let found = false;
      while (index + 1 < clusters.length) {
        const current = clusters[index];
        const next = clusters[index + 1];
        if (at === At.Start && isStartOfWord(word, current.text, next.text)) {
          end = next.start;
          found = true;
          break;
        }
        if (at !== At.Start && isEndOfWord(word, current.text, next.text)) {
          end = word === Word.Emacs || at === At.AfterEnd ? next.start : current.start;
          found = true;
          break;
        }
        index += 1;
      }
      if (!found) {
        return end !== null ? end + pos : null;
      }
    }
    return end + pos;
  }
}

/** @returns {boolean} whether the cluster starts a word */
function isStartOfWord(word, previous, grapheme) {
  return (!isWordChar(word, previous) && isWordChar(word, grapheme)) ||
    (word === Word.Vi && !isOtherChar(previous) && isOtherChar(grapheme));
}

/** @returns {boolean} whether the cluster ends a word */
function isEndOfWord(word, grapheme, next) {
  return (!isWordChar(word, next) && isWordChar(word, grapheme)) ||
    (word === Word.Vi && !isOtherChar(next) && isOtherChar(grapheme));
}

/** @returns {boolean} whether the cluster belongs to a word */
function isWordChar(word, grapheme) {
  if (word === Word.Emacs) {
    return [...grapheme].every((c) => ALPHANUMERIC.test(c));
  }
  if (word === Word.Vi) {
    return [...grapheme].every((c) => ALPHANUMERIC.test(c)) || grapheme === '_';
  }
  return ![...grapheme].some((c) => WHITE_SPACE.has(c));
}

/** @returns {boolean} whether the cluster is neither a word nor white space */
function isOtherChar(grapheme) {
  return !(
    [...grapheme].some((c) => WHITE_SPACE.has(c)) ||
    [...grapheme].every((c) => ALPHANUMERIC.test(c)) ||
    grapheme === '_'
  );
}

const ALPHANUMERIC = /[\p{L}\p{N}]/u;

/** Changes to a line, kept to undo them. */
export class Changeset {
  constructor() {
    this.undos = [];
    this.redos = [];
    this.level = 0;
  }

  /** @returns {number} a mark to truncate the changes back to */
  begin() {
    this.redos.length = 0;
    const mark = this.undos.length;
    this.undos.push({ kind: 'begin' });
    this.level += 1;
    return mark;
  }

  /**
   * Close the group of changes opened by the last `begin`.
   *
   * @returns {boolean} whether any change was recorded in the group
   */
  end() {
    this.redos.length = 0;
    let touched = false;
    while (this.level > 0) {
      this.level -= 1;
      if (this.undos.length > 0 && this.undos[this.undos.length - 1].kind === 'begin') {
        this.undos.pop();
      } else {
        this.undos.push({ kind: 'end' });
        touched = true;
      }
    }
    return touched;
  }

  /**
   * Drop the changes recorded after `mark`.
   *
   * @param {number} mark
   */
  truncate(mark) {
    this.undos.length = mark;
    this.level = 0;
  }

  /**
   * Record an insertion, merging it with the previous one when both insert
   * alphanumeric characters at the same place.
   *
   * @param {number} idx
   * @param {string} text
   */
  insert(idx, text) {
    this.redos.length = 0;
    if (text === '') {
      return;
    }
    const last = this.undos[this.undos.length - 1];
    const single = singleAlphanumeric(text);
    if (single && last?.kind === 'insert' && last.idx + last.text.length === idx) {
      last.text += text;
      return;
    }
    this.undos.push({ kind: 'insert', idx, text });
  }

  /**
   * Record a deletion, merging it with the previous one when both delete
   * alphanumeric characters at the same place.
   *
   * @param {number} idx
   * @param {string} text
   */
  delete(idx, text) {
    this.redos.length = 0;
    if (text === '') {
      return;
    }
    const last = this.undos[this.undos.length - 1];
    const single = singleAlphanumeric(text);
    if (
      single &&
      last?.kind === 'delete' &&
      (last.idx === idx || last.idx === idx + text.length)
    ) {
      if (last.idx === idx) {
        last.text += text;
      } else {
        last.text = text + last.text;
        last.idx = idx;
      }
      return;
    }
    this.undos.push({ kind: 'delete', idx, text });
  }

  /**
   * Record a replacement, merging it with the previous one when both replace
   * characters at the same place.
   *
   * @param {number} idx
   * @param {string} old
   * @param {string} text
   */
  replace(idx, old, text) {
    this.redos.length = 0;
    const last = this.undos[this.undos.length - 1];
    if (last?.kind === 'replace' && last.idx + last.text.length === idx) {
      last.old += old;
      last.text += text;
      return;
    }
    this.undos.push({ kind: 'replace', idx, old, text });
  }

  /** @returns {string|null} the text of the last insertion */
  lastInsert() {
    for (let i = this.undos.length - 1; i >= 0; i--) {
      const change = this.undos[i];
      if (change.kind === 'insert') {
        return change.text;
      }
    }
    return null;
  }

  /**
   * Undo the last `n` groups of changes.
   *
   * @param {LineBuffer} line
   * @param {number} n
   * @returns {boolean} whether anything was undone
   */
  undo(line, n) {
    let count = 0;
    let waitingForBegin = 0;
    let undone = false;
    while (this.undos.length > 0) {
      const change = this.undos.pop();
      if (change.kind === 'begin') {
        waitingForBegin -= 1;
      } else if (change.kind === 'end') {
        waitingForBegin += 1;
      } else {
        applyUndo(change, line);
        undone = true;
      }
      this.redos.push(change);
      if (waitingForBegin <= 0) {
        count += 1;
        if (count >= n) {
          break;
        }
      }
    }
    return undone;
  }
}

/** @returns {boolean} whether `text` is one alphanumeric cluster */
function singleAlphanumeric(text) {
  const clusters = graphemes(text);
  return (
    clusters.length === 1 && [...clusters[0]].every((c) => ALPHANUMERIC.test(c))
  );
}

/**
 * Undo one change.
 *
 * @param {object} change
 * @param {LineBuffer} line
 */
function applyUndo(change, line) {
  if (change.kind === 'insert') {
    line.deleteRange(change.idx, change.idx + change.text.length);
  } else if (change.kind === 'delete') {
    line.insertAt(change.idx, change.text);
    line.pos = change.idx + change.text.length;
  } else if (change.kind === 'replace') {
    line.replaceRange(change.idx, change.idx + change.text.length, change.old);
  }
}

/** The text the kill commands keep, to yank it back. */
export class KillRing {
  /**
   * @param {number} size number of slots kept
   */
  constructor(size = 60) {
    this.slots = [];
    this.size = size;
    this.index = 0;
    this.lastAction = 'other';
    this.killing = false;
  }

  reset() {
    this.lastAction = 'other';
  }

  startKilling() {
    this.killing = true;
  }

  stopKilling() {
    this.killing = false;
  }

  /**
   * Add text to the ring, joining it with the last killed text when the
   * previous command was a kill too.
   *
   * @param {string} text
   * @param {Direction} direction
   */
  kill(text, direction) {
    if (!this.killing) {
      return;
    }
    const mode = direction === Direction.Forward ? 'append' : 'prepend';
    if (this.lastAction === 'kill') {
      if (this.size === 0) {
        return;
      }
      if (mode === 'append') {
        this.slots[this.index] += text;
      } else {
        this.slots[this.index] = text + this.slots[this.index];
      }
      return;
    }
    this.lastAction = 'kill';
    if (this.size === 0) {
      return;
    }
    if (this.index === this.size - 1) {
      this.index = 0;
    } else if (this.slots.length > 0) {
      this.index += 1;
    }
    if (this.index === this.slots.length) {
      this.slots.push(text);
    } else {
      this.slots[this.index] = text;
    }
  }

  /** @returns {string|null} the text that was killed last */
  yank() {
    if (this.slots.length === 0) {
      return null;
    }
    this.lastAction = { yank: this.slots[this.index].length };
    return this.slots[this.index];
  }

  /** @returns {number|string|null} the length of the text yanked before */
  yankPop() {
    if (typeof this.lastAction !== 'object' || this.lastAction.yank === undefined) {
      return null;
    }
    if (this.slots.length === 0) {
      return null;
    }
    const yankSize = this.lastAction.yank;
    this.index = this.index === 0 ? this.slots.length - 1 : this.index - 1;
    this.lastAction = { yank: this.slots[this.index].length };
    return { yankSize, text: this.slots[this.index] };
  }
}
