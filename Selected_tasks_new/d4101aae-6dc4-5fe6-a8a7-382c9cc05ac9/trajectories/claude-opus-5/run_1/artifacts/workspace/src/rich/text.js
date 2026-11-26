"use strict";

const { cellLen, chopCells, setCellSize } = require("./cells");
const { cpLen, cpSlice } = require("../py/str");

const RE_WORD = /\s*\S+\s*/y;
const RE_TRAILING_WHITESPACE = /\s+$/;

/**
 * Yield `[start, end, word]` for each word of the text, where a word carries
 * the whitespace to its right (rich's `rich._wrap.words`).
 *
 * @param {string} text Text to split into words.
 * @returns {Array<[number, number, string]>} The words with code point offsets.
 */
function words(text) {
  const result = [];
  const chars = Array.from(text);
  let position = 0;
  while (position < chars.length) {
    const rest = chars.slice(position).join("");
    RE_WORD.lastIndex = 0;
    const match = RE_WORD.exec(rest);
    if (!match) break;
    const word = match[0];
    const length = Array.from(word).length;
    result.push([position, position + length, word]);
    position += length;
  }
  return result;
}

/**
 * Compute the offsets at which a line should be broken to fit a width.
 *
 * @param {string} text The text to examine.
 * @param {number} width The available cell width.
 * @param {boolean} [fold] Fold words longer than the width onto new lines.
 * @returns {number[]} Code point offsets to break at.
 */
function divideLine(text, width, fold = true) {
  const breakPositions = [];
  let cellOffset = 0;
  for (let [start, , word] of words(text)) {
    const wordLength = cellLen(word.replace(RE_TRAILING_WHITESPACE, ""));
    const remainingSpace = width - cellOffset;
    if (remainingSpace >= wordLength) {
      cellOffset += cellLen(word);
    } else if (wordLength > width) {
      if (fold) {
        const foldedWord = chopCells(word, width);
        for (let i = 0; i < foldedWord.length; i++) {
          const line = foldedWord[i];
          if (start) breakPositions.push(start);
          if (i === foldedWord.length - 1) cellOffset = cellLen(line);
          else start += cpLen(line);
        }
      } else {
        if (start) breakPositions.push(start);
        cellOffset = cellLen(word);
      }
    } else if (cellOffset && start) {
      breakPositions.push(start);
      cellOffset = cellLen(word);
    }
  }
  return breakPositions;
}

/**
 * A plain-text version of rich's `Text`: styles are dropped because the port
 * always renders without colour, but every layout attribute is kept.
 */
class Text {
  /**
   * @param {string} [plain] The text content.
   * @param {{justify?: string, overflow?: string, noWrap?: boolean, end?: string, tabSize?: number}} [options]
   *   Layout options matching rich's `Text` keyword arguments.
   */
  constructor(plain = "", options = {}) {
    this.plain = plain;
    this.justify = options.justify ?? null;
    this.overflow = options.overflow ?? null;
    this.noWrap = options.noWrap ?? null;
    this.end = options.end ?? "\n";
    this.tabSize = options.tabSize ?? null;
  }

  /** @returns {Text} A copy of this text with the same options. */
  copy() {
    const text = new Text(this.plain, {
      justify: this.justify,
      overflow: this.overflow,
      noWrap: this.noWrap,
      end: this.end,
      tabSize: this.tabSize,
    });
    return text;
  }

  /** @returns {Text} An empty text with the same options. */
  blankCopy(plain = "") {
    const text = this.copy();
    text.plain = plain;
    return text;
  }

  /** @returns {number} The cell width of the text. */
  get cellLen() {
    return cellLen(this.plain);
  }

  /** @returns {number} The length in code points. */
  get length() {
    return cpLen(this.plain);
  }

  /**
   * Join a list of texts with this text as the separator.
   *
   * @param {Text[]} parts Texts to join.
   * @returns {Text} The joined text with this text's options.
   */
  join(parts) {
    const result = this.blankCopy();
    result.plain = parts.map((part) => part.plain).join(this.plain);
    return result;
  }

  /** Append text to the end. */
  append(text) {
    this.plain += typeof text === "string" ? text : text.plain;
    return this;
  }

  /** Expand tabs to spaces using rich's cell-aware algorithm. */
  expandTabs(tabSize = null) {
    if (!this.plain.includes("\t")) return;
    const size = tabSize ?? this.tabSize ?? 8;
    const outputLines = [];
    const lines = this.plain.split("\n");
    for (let lineIndex = 0; lineIndex < lines.length; lineIndex++) {
      const line = lines[lineIndex] + (lineIndex < lines.length - 1 ? "\n" : "");
      if (!line.includes("\t")) {
        outputLines.push(line);
        continue;
      }
      let cellPosition = 0;
      let output = "";
      const parts = line.split("\t");
      for (let i = 0; i < parts.length; i++) {
        const isLast = i === parts.length - 1;
        let part = parts[i] + (isLast ? "" : "\t");
        if (!isLast) {
          part = part.slice(0, -1) + " ";
          cellPosition += cellLen(part);
          const remainder = cellPosition % size;
          if (remainder) {
            const spaces = size - remainder;
            part += " ".repeat(spaces);
            cellPosition += spaces;
          }
        } else {
          cellPosition += cellLen(part);
        }
        output += part;
      }
      outputLines.push(output);
    }
    this.plain = outputLines.join("");
  }

  /** Truncate (and optionally pad) the text to a maximum cell width. */
  truncate(maxWidth, { overflow = null, pad = false } = {}) {
    const method = overflow || this.overflow || "fold";
    if (method !== "ignore") {
      const length = cellLen(this.plain);
      if (length > maxWidth) {
        if (method === "ellipsis") this.plain = setCellSize(this.plain, maxWidth - 1) + "…";
        else this.plain = setCellSize(this.plain, maxWidth);
      }
      if (pad && length < maxWidth) {
        this.plain = this.plain + " ".repeat(maxWidth - length);
      }
    }
  }

  /** Remove trailing whitespace. */
  rstrip() {
    this.plain = this.plain.replace(/[\s\u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]+$/, "");
  }

  /** Remove whitespace beyond a certain width at the end of the text. */
  rstripEnd(size) {
    const textLength = this.length;
    if (textLength > size) {
      const excess = textLength - size;
      const match = RE_TRAILING_WHITESPACE.exec(this.plain);
      if (match) this.rightCrop(Math.min(cpLen(match[0]), excess));
    }
  }

  /** Remove a number of code points from the end of the text. */
  rightCrop(amount = 1) {
    this.plain = cpSlice(this.plain, 0, this.length - amount);
  }

  /** Pad the left with spaces. */
  padLeft(count, character = " ") {
    if (count > 0) this.plain = character.repeat(count) + this.plain;
  }

  /** Pad the right with spaces. */
  padRight(count, character = " ") {
    if (count > 0) this.plain = this.plain + character.repeat(count);
  }

  /** Pad both sides with spaces. */
  pad(count, character = " ") {
    if (count > 0) {
      const padding = character.repeat(count);
      this.plain = padding + this.plain + padding;
    }
  }

  /**
   * Split the text at the given code point offsets.
   *
   * @param {number[]} offsets Offsets to divide at.
   * @returns {Text[]} The resulting lines.
   */
  divide(offsets) {
    if (!offsets.length) return [this.copy()];
    const textLength = this.length;
    const divideOffsets = [0, ...offsets, textLength];
    const lines = [];
    for (let i = 0; i < divideOffsets.length - 1; i++) {
      const line = this.blankCopy(cpSlice(this.plain, divideOffsets[i], divideOffsets[i + 1]));
      line.end = this.end;
      lines.push(line);
    }
    return lines;
  }

  /**
   * Split the text on a separator, as rich's `Text.split` does.
   *
   * @param {string} [separator] The separator.
   * @param {{allowBlank?: boolean}} [options] Keep a blank final line.
   * @returns {Text[]} The lines.
   */
  split(separator = "\n", { allowBlank = false } = {}) {
    const text = this.plain;
    if (!text.includes(separator)) return [this.copy()];
    const parts = text.split(separator);
    const lines = parts.map((part) => this.blankCopy(part));
    if (!allowBlank && text.endsWith(separator)) lines.pop();
    return lines;
  }

  /**
   * Word wrap the text.
   *
   * @param {number} width Cells available per line.
   * @param {{justify?: string, overflow?: string, tabSize?: number, noWrap?: boolean}} [options] Wrap options.
   * @returns {Text[]} The wrapped lines.
   */
  wrap(width, { justify = null, overflow = null, tabSize = 8, noWrap = null } = {}) {
    const wrapJustify = justify || this.justify || "default";
    const wrapOverflow = overflow || this.overflow || "fold";
    const effectiveNoWrap = (noWrap ?? this.noWrap ?? false) || overflow === "ignore";
    const lines = [];
    for (const line of this.split("\n", { allowBlank: true })) {
      if (line.plain.includes("\t")) line.expandTabs(tabSize);
      let newLines;
      if (effectiveNoWrap) {
        if (overflow === "ignore") {
          lines.push(line);
          continue;
        }
        newLines = [line];
      } else {
        const offsets = divideLine(line.plain, width, wrapOverflow === "fold");
        newLines = line.divide(offsets);
        for (const newLine of newLines) newLine.rstripEnd(width);
      }
      if (wrapJustify) justifyLines(newLines, width, wrapJustify, wrapOverflow);
      for (const newLine of newLines) newLine.truncate(width, { overflow: wrapOverflow });
      lines.push(...newLines);
    }
    return lines;
  }

  /**
   * Render the text to display lines for a console of the given width.
   *
   * @param {{maxWidth: number, justify?: string, overflow?: string, noWrap?: boolean, tabSize?: number}} options
   *   Console options.
   * @returns {string[]} The rendered lines (without newlines).
   */
  renderLines(options = {}) {
    const maxWidth = options.maxWidth;
    const justify = this.justify || options.justify || "default";
    const overflow = this.overflow || options.overflow || "fold";
    const tabSize = this.tabSize ?? options.tabSize ?? 8;
    const noWrap = this.noWrap ?? options.noWrap ?? false;
    const lines = this.wrap(maxWidth, { justify, overflow, tabSize: tabSize || 8, noWrap });
    return lines.map((line) => line.plain);
  }

  /** @returns {{minimum: number, maximum: number}} The rich measurement. */
  measure() {
    const text = this.plain;
    const lines = text.split(/\r\n|\n|\r|\v|\f|\x1c|\x1d|\x1e|\u0085|\u2028|\u2029/);
    const nonEmpty = text === "" ? [] : lines;
    const maxTextWidth = nonEmpty.length ? Math.max(...nonEmpty.map((line) => cellLen(line))) : 0;
    const splitWords = text.split(/\s+/).filter((word) => word.length > 0);
    const minTextWidth = splitWords.length ? Math.max(...splitWords.map((word) => cellLen(word))) : maxTextWidth;
    return { minimum: minTextWidth, maximum: maxTextWidth };
  }
}

/**
 * Justify a list of lines in place, as rich's `Lines.justify` does.
 *
 * @param {Text[]} lines The lines to justify.
 * @param {number} width The target width.
 * @param {string} justify The justify method.
 * @param {string} overflow The overflow method.
 */
function justifyLines(lines, width, justify = "left", overflow = "fold") {
  if (justify === "left") {
    for (const line of lines) line.truncate(width, { overflow, pad: true });
  } else if (justify === "center") {
    for (const line of lines) {
      line.rstrip();
      line.truncate(width, { overflow });
      line.padLeft(Math.floor((width - cellLen(line.plain)) / 2));
      line.padRight(width - cellLen(line.plain));
    }
  } else if (justify === "right") {
    for (const line of lines) {
      line.rstrip();
      line.truncate(width, { overflow });
      line.padLeft(width - cellLen(line.plain));
    }
  } else if (justify === "full") {
    for (let lineIndex = 0; lineIndex < lines.length - 1; lineIndex++) {
      const line = lines[lineIndex];
      const lineWords = line.plain.split(" ");
      const wordsSize = lineWords.reduce((total, word) => total + cellLen(word), 0);
      let numSpaces = lineWords.length - 1;
      const spaces = new Array(numSpaces).fill(1);
      let index = 0;
      if (spaces.length) {
        while (wordsSize + numSpaces < width) {
          spaces[spaces.length - index - 1] += 1;
          numSpaces += 1;
          index = (index + 1) % spaces.length;
        }
      }
      let output = "";
      for (let i = 0; i < lineWords.length; i++) {
        output += lineWords[i];
        if (i < spaces.length) output += " ".repeat(spaces[i]);
      }
      line.plain = output;
    }
  }
}

module.exports = { Text, divideLine, words, justifyLines };
