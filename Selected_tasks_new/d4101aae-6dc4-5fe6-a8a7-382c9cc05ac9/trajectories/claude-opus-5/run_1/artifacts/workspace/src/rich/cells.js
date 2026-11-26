"use strict";

const { WIDTHS, NARROW_TO_WIDE } = require("./unicode_data");
const { cpArray } = require("../py/str");

const ZERO_WIDTH_JOINER = "\u200d";
const VARIATION_SELECTOR_16 = "\ufe0f";

const SINGLE_CELL_RANGES = [
  [0x20, 0x7e],
  [0xa0, 0xac],
  [0xae, 0x2ff],
  [0x370, 0x482],
  [0x2500, 0x25fc],
  [0x2800, 0x28ff],
];

/**
 * Is every code point of the text known to be exactly one cell wide?
 *
 * @param {string} text Text to check.
 * @returns {boolean} `true` when a plain character count is the cell width.
 */
function isSingleCellWidths(text) {
  for (const char of text) {
    const code = char.codePointAt(0);
    let found = false;
    for (const [start, end] of SINGLE_CELL_RANGES) {
      if (code >= start && code <= end) {
        found = true;
        break;
      }
    }
    if (!found) return false;
  }
  return true;
}

/**
 * The number of terminal cells a single character occupies.
 *
 * @param {string} char A single character (code point).
 * @returns {number} 0, 1 or 2 cells.
 */
function getCharacterCellSize(char) {
  const codepoint = char.codePointAt(0);
  if ((codepoint && codepoint < 32) || (codepoint >= 0x7f && codepoint < 0xa0)) return 0;
  const lastEntry = WIDTHS[WIDTHS.length - 1];
  if (codepoint > lastEntry[1]) return 1;
  let lower = 0;
  let upper = WIDTHS.length - 1;
  while (lower <= upper) {
    const index = (lower + upper) >> 1;
    const [start, end, width] = WIDTHS[index];
    if (codepoint < start) upper = index - 1;
    else if (codepoint > end) lower = index + 1;
    else return width;
  }
  return 1;
}

/**
 * The width of a string in terminal cells, as rich measures it.
 *
 * @param {string} text Text to measure.
 * @returns {number} The cell width.
 */
function cellLen(text) {
  if (isSingleCellWidths(text)) return cpArray(text).length;
  if (!text.includes(ZERO_WIDTH_JOINER) && !text.includes(VARIATION_SELECTOR_16)) {
    let total = 0;
    for (const char of text) total += getCharacterCellSize(char);
    return total;
  }
  const chars = cpArray(text);
  let totalWidth = 0;
  let lastMeasured = null;
  let index = 0;
  while (index < chars.length) {
    const char = chars[index];
    if (char === ZERO_WIDTH_JOINER) {
      index += 1;
    } else if (char === VARIATION_SELECTOR_16) {
      if (lastMeasured) {
        totalWidth += NARROW_TO_WIDE.has(lastMeasured) ? 1 : 0;
        lastMeasured = null;
      }
      index += 1;
    } else {
      const width = getCharacterCellSize(char);
      if (width) {
        lastMeasured = char;
        totalWidth += width;
      }
      index += 1;
    }
  }
  return totalWidth;
}

/**
 * Split text into grapheme spans with their cell lengths.
 *
 * @param {string} text Text to split.
 * @returns {{spans: Array<[number, number, number]>, totalWidth: number}} Spans
 *   as `[start, end, cellLength]` in code point indices plus the total width.
 */
function splitGraphemes(text) {
  const chars = cpArray(text);
  const count = chars.length;
  let index = 0;
  let lastMeasured = null;
  let totalWidth = 0;
  const spans = [];
  while (index < count) {
    const char = chars[index];
    if (char === ZERO_WIDTH_JOINER || char === VARIATION_SELECTOR_16) {
      if (!spans.length) {
        spans.push([index, (index += 1), 0]);
        continue;
      }
      if (char === ZERO_WIDTH_JOINER) {
        index += index < count - 1 ? 2 : 1;
        const span = spans[spans.length - 1];
        spans[spans.length - 1] = [span[0], index, span[2]];
      } else {
        index += 1;
        const span = spans[spans.length - 1];
        let cellLength = span[2];
        if (lastMeasured && NARROW_TO_WIDE.has(lastMeasured)) {
          lastMeasured = null;
          cellLength += 1;
          totalWidth += 1;
        }
        spans[spans.length - 1] = [span[0], index, cellLength];
      }
      continue;
    }
    const width = getCharacterCellSize(char);
    if (width) {
      lastMeasured = char;
      spans.push([index, (index += 1), width]);
      totalWidth += width;
    } else if (spans.length) {
      const span = spans[spans.length - 1];
      spans[spans.length - 1] = [span[0], (index += 1), span[2]];
    } else {
      spans.push([index, (index += 1), 0]);
    }
  }
  return { spans, totalWidth };
}

/**
 * Split text at a cell position, replacing a straddled wide character with spaces.
 *
 * @param {string} text Text to split.
 * @param {number} cellPosition Offset in cells.
 * @returns {[string, string]} The left and right parts.
 */
function splitText(text, cellPosition) {
  if (isSingleCellWidths(text)) {
    const chars = cpArray(text);
    return [chars.slice(0, cellPosition).join(""), chars.slice(cellPosition).join("")];
  }
  if (cellPosition <= 0) return ["", text];
  const chars = cpArray(text);
  const { spans, totalWidth } = splitGraphemes(text);
  const join = (from, to) => chars.slice(from, to).join("");
  let offset = Math.trunc((cellPosition / totalWidth) * spans.length);
  let leftSize = 0;
  for (let i = 0; i < offset && i < spans.length; i++) leftSize += spans[i][2];
  for (;;) {
    if (leftSize === cellPosition) {
      if (offset >= spans.length) return [text, ""];
      const splitIndex = spans[offset][0];
      return [join(0, splitIndex), join(splitIndex)];
    }
    if (leftSize < cellPosition) {
      const [start, end, size] = spans[offset];
      if (leftSize + size > cellPosition) return [join(0, start) + " ", " " + join(end)];
      offset += 1;
      leftSize += size;
    } else {
      const [start, end, size] = spans[offset - 1];
      if (leftSize - size < cellPosition) return [join(0, start) + " ", " " + join(end)];
      offset -= 1;
      leftSize -= size;
    }
  }
}

/**
 * Crop or pad text so that it occupies exactly `total` cells.
 *
 * @param {string} text Text to adjust.
 * @param {number} total Desired cell width.
 * @returns {string} The adjusted text.
 */
function setCellSize(text, total) {
  if (isSingleCellWidths(text)) {
    const chars = cpArray(text);
    if (chars.length < total) return text + " ".repeat(total - chars.length);
    return chars.slice(0, Math.max(0, total)).join("");
  }
  if (total <= 0) return "";
  const size = cellLen(text);
  if (size === total) return text;
  if (size < total) return text + " ".repeat(total - size);
  return splitText(text, total)[0];
}

/**
 * Split text into chunks that each fit within the given cell width.
 *
 * @param {string} text Text to fold.
 * @param {number} width Available cell width.
 * @returns {string[]} The folded chunks.
 */
function chopCells(text, width) {
  if (isSingleCellWidths(text)) {
    const chars = cpArray(text);
    const lines = [];
    for (let index = 0; index < chars.length; index += width) {
      lines.push(chars.slice(index, index + width).join(""));
    }
    return lines;
  }
  const chars = cpArray(text);
  const { spans } = splitGraphemes(text);
  let lineSize = 0;
  let lineOffset = 0;
  const lines = [];
  for (const [start, , cellSize] of spans) {
    if (lineSize + cellSize > width) {
      lines.push(chars.slice(lineOffset, start).join(""));
      lineOffset = start;
      lineSize = 0;
    }
    lineSize += cellSize;
  }
  if (lineSize) lines.push(chars.slice(lineOffset).join(""));
  return lines;
}

module.exports = { cellLen, chopCells, setCellSize, splitText, splitGraphemes, getCharacterCellSize };
