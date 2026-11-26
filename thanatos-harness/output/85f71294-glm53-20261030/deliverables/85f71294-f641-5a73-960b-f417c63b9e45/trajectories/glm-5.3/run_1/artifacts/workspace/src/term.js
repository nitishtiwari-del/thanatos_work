/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import { graphemes } from './text.js';

/** Escape sequences the terminal is switched to synchronized updates with. */
const BEGIN_SYNCHRONIZED_UPDATE = '\x1b[?2026h';
const END_SYNCHRONIZED_UPDATE = '\x1b[?2026l';

/** Width a tab stop takes. */
const TAB_STOP = 4;

/** A position in the terminal, counted from the start of the prompt. */
export class Position {
  constructor(col = 0, row = 0) {
    this.col = col;
    this.row = row;
  }

  equals(other) {
    return this.col === other.col && this.row === other.row;
  }
}

/** Where the prompt, the cursor and the end of the input are on the screen. */
export class Layout {
  constructor(promptSize = new Position(), defaultPrompt = false) {
    this.promptSize = promptSize;
    this.defaultPrompt = defaultPrompt;
    this.cursor = new Position();
    this.end = new Position();
  }
}

/**
 * The width of a character, the way the terminal it is written on counts it.
 *
 * @param {string} char
 * @returns {number}
 */
export function charWidth(char) {
  const code = char.codePointAt(0);
  if (code < 0x20 || (code >= 0x7f && code < 0xa0)) {
    return 0;
  }
  if (
    (code >= 0x0300 && code <= 0x036f) ||
    (code >= 0x200b && code <= 0x200f) ||
    (code >= 0xfe00 && code <= 0xfe0f) ||
    code === 0x00ad
  ) {
    return 0;
  }
  if (
    (code >= 0x1100 && code <= 0x115f) ||
    (code >= 0x2e80 && code <= 0xa4cf && code !== 0x303f) ||
    (code >= 0xac00 && code <= 0xd7a3) ||
    (code >= 0xf900 && code <= 0xfaff) ||
    (code >= 0xfe30 && code <= 0xfe6f) ||
    (code >= 0xff00 && code <= 0xff60) ||
    (code >= 0xffe0 && code <= 0xffe6) ||
    (code >= 0x4e00 && code <= 0x9fff)
  ) {
    return 2;
  }
  return 1;
}

/**
 * The width of a text, the way the terminal it is written on counts it.
 *
 * @param {string} text
 * @returns {number}
 */
export function width(text) {
  let total = 0;
  for (const char of text) {
    total += charWidth(char);
  }
  return total;
}

/**
 * The size of the terminal the lines are written to.
 *
 * @returns {{cols: number, rows: number}}
 */
export function windowSize() {
  try {
    const [cols, rows] = process.stdout.getWindowSize();
    return { cols, rows };
  } catch (error) {
    return { cols: 80, rows: 24 };
  }
}

/** Writes the lines of the REPL to the terminal the way rustyline does. */
export class Renderer {
  /**
   * @param {(text: string) => void} write
   * @param {() => {cols: number, rows: number}} size
   */
  constructor(write, size) {
    this.write = write;
    this.size = size;
    const { cols } = size();
    this.cols = cols;
    this.synchronizedUpdate = 0;
  }

  /** Read the size of the terminal again. */
  updateSize() {
    this.cols = this.size().cols;
  }

  /**
   * The position the text ends at, starting from `orig`.
   *
   * @param {string} text
   * @param {Position} orig
   * @returns {Position}
   */
  calculatePosition(text, orig) {
    const pos = new Position(orig.col, orig.row);
    for (const cluster of graphemes(text)) {
      if (cluster === '\n') {
        pos.row += 1;
        pos.col = 0;
        continue;
      }
      const clusterWidth =
        cluster === '\t' ? TAB_STOP - (pos.col % TAB_STOP) : width(cluster);
      pos.col += clusterWidth;
      if (pos.col > this.cols) {
        pos.row += 1;
        pos.col = clusterWidth;
      }
    }
    if (pos.col === this.cols) {
      pos.col = 0;
      pos.row += 1;
    }
    return pos;
  }

  /**
   * Where the prompt, the cursor and the end of the input are on the screen.
   *
   * @param {Position} promptSize
   * @param {boolean} defaultPrompt
   * @param {string} line
   * @param {number} pos cursor offset
   * @param {string|null} hint
   * @returns {Layout}
   */
  computeLayout(promptSize, defaultPrompt, line, pos, hint) {
    const cursor = this.calculatePosition(line.slice(0, pos), promptSize);
    let end = pos === line.length ? cursor : this.calculatePosition(line.slice(pos), cursor);
    if (hint !== null) {
      end = this.calculatePosition(hint, end);
    }
    const layout = new Layout(promptSize, defaultPrompt);
    layout.cursor = cursor;
    layout.end = end;
    return layout;
  }

  /**
   * The sequence that clears the rows an old layout used.
   *
   * @param {Layout} layout
   * @returns {string}
   */
  clearOldRows(layout) {
    const currentRow = layout.cursor.row;
    const oldRows = layout.end.row;
    const movement = Math.max(0, oldRows - currentRow);
    let out = '';
    if (movement > 0) {
      out += `\x1b[${movement}B`;
    }
    for (let i = 0; i < oldRows; i++) {
      out += '\r\x1b[K\x1b[A';
    }
    out += '\r\x1b[K';
    return out;
  }

  /**
   * Write the prompt, the line and its hint again, moving the cursor to where
   * it belongs.
   *
   * @param {string} prompt
   * @param {string} line
   * @param {string|null} hint
   * @param {string} coloredLine
   * @param {Layout} oldLayout
   * @param {Layout} newLayout
   */
  refreshLine(prompt, line, hint, coloredLine, oldLayout, newLayout) {
    this.beginSynchronizedUpdate();
    let out = this.clearOldRows(oldLayout);
    out += prompt;
    out += coloredLine;
    if (hint !== null) {
      out += hint;
    }
    const endsWithNewLine = (hint ?? line).endsWith('\n');
    if (newLayout.end.col === 0 && newLayout.end.row > 0 && !endsWithNewLine) {
      out += '\n';
    }
    const up = newLayout.end.row - newLayout.cursor.row;
    if (up > 0) {
      out += `\x1b[${up}A`;
    }
    if (newLayout.cursor.col > 0) {
      out += `\r\x1b[${newLayout.cursor.col}C`;
    } else {
      out += '\r';
    }
    this.write(out);
    this.endSynchronizedUpdate();
  }

  /**
   * Move the cursor from one position to another.
   *
   * @param {Position} old
   * @param {Position} current
   */
  moveCursor(old, current) {
    let out = '';
    if (current.row > old.row) {
      const shift = current.row - old.row;
      out += shift === 1 ? '\x1b[B' : `\x1b[${shift}B`;
    } else if (current.row < old.row) {
      const shift = old.row - current.row;
      out += shift === 1 ? '\x1b[A' : `\x1b[${shift}A`;
    }
    if (current.col > old.col) {
      const shift = current.col - old.col;
      out += shift === 1 ? '\x1b[C' : `\x1b[${shift}C`;
    } else if (current.col < old.col) {
      const shift = old.col - current.col;
      out += shift === 1 ? '\x1b[D' : `\x1b[${shift}D`;
    }
    this.write(out);
  }

  /** @returns {string} the sequence that rings the bell */
  beep() {
    return '\x07';
  }

  /** @returns {string} the sequence that clears the screen */
  clearScreen() {
    return '\x1b[H\x1b[J';
  }

  beginSynchronizedUpdate() {
    if (this.synchronizedUpdate === 0) {
      this.write(BEGIN_SYNCHRONIZED_UPDATE);
    }
    this.synchronizedUpdate += 1;
  }

  endSynchronizedUpdate() {
    this.synchronizedUpdate = Math.max(0, this.synchronizedUpdate - 1);
    if (this.synchronizedUpdate === 0) {
      this.write(END_SYNCHRONIZED_UPDATE);
    }
  }
}
