/**
 * Cell-width measurement for terminal output, mirroring rich's `cells` module.
 *
 * Cell lengths count how many terminal columns a string occupies: control
 * characters and combining marks are zero-width, East Asian wide characters take
 * two columns, and everything else takes one.
 */

const { WIDTHS, NARROW_TO_WIDE } = require("./unicode-data.js");

// Ranges of unicode code points that always take exactly one cell.
const SINGLE_CELL_RANGES = [
  [0x20, 0x7e], // Latin (excluding non-printable)
  [0xa0, 0xac],
  [0xae, 0x02ff],
  [0x0370, 0x0482], // Greek / Cyrillic
  [0x2500, 0x25fc], // Box drawing, box elements, geometric shapes
  [0x2800, 0x28ff], // Braille
];

const SINGLE_CELLS = new Set();
for (const [start, end] of SINGLE_CELL_RANGES) {
  for (let cp = start; cp <= end; cp += 1) SINGLE_CELLS.add(String.fromCodePoint(cp));
}

const NARROW_TO_WIDE_SET = new Set(NARROW_TO_WIDE);
const ZWJ = "\u200d"; // zero width joiner
const VS16 = "\ufe0f"; // variation selector 16
const SPECIAL = new Set([ZWJ, VS16]);

const charWidthCache = new Map();

/**
 * Return the number of cells a single character occupies.
 *
 * @param {string} character A single character.
 * @returns {number} The cell width: 0, 1 or 2.
 */
function getCharacterCellSize(character) {
  const codePoint = character.codePointAt(0);
  if ((codePoint && codePoint < 32) || (0x7f <= codePoint && codePoint < 0xa0)) return 0;
  const cached = charWidthCache.get(character);
  if (cached !== undefined) return cached;

  let width = 1;
  const last = WIDTHS[WIDTHS.length - 1];
  if (codePoint <= last[1]) {
    let lo = 0;
    let hi = WIDTHS.length - 1;
    let found = false;
    while (lo <= hi) {
      const mid = (lo + hi) >> 1;
      const [start, end, w] = WIDTHS[mid];
      if (codePoint < start) hi = mid - 1;
      else if (codePoint > end) lo = mid + 1;
      else {
        width = w;
        found = true;
        break;
      }
    }
    if (!found) width = 1;
  }
  charWidthCache.set(character, width);
  return width;
}

/**
 * Return the number of cells required to display a string.
 *
 * @param {string} text The text to measure.
 * @returns {number} The width in terminal cells.
 */
function cellLen(text) {
  let isSingle = true;
  for (const ch of text) {
    if (!SINGLE_CELLS.has(ch)) {
      isSingle = false;
      break;
    }
  }
  if (isSingle) return [...text].length;

  if (!text.includes(ZWJ) && !text.includes(VS16)) {
    let total = 0;
    for (const ch of text) total += getCharacterCellSize(ch);
    return total;
  }

  // Strings with a zero-width joiner or a variation selector need per-grapheme
  // handling: the joiner merges graphemes and the selector can widen them.
  let total = 0;
  let lastMeasured = null;
  const chars = [...text];
  let index = 0;
  while (index < chars.length) {
    const character = chars[index];
    if (SPECIAL.has(character)) {
      if (character === ZWJ) {
        index += 1;
      } else if (lastMeasured !== null) {
        total += NARROW_TO_WIDE_SET.has(lastMeasured) ? 1 : 0;
        lastMeasured = null;
      }
    } else {
      const width = getCharacterCellSize(character);
      if (width) {
        lastMeasured = character;
        total += width;
      }
    }
    index += 1;
  }
  return total;
}

/**
 * Divide text into grapheme spans and report the total cell length.
 *
 * A span is a [start, end, cellWidth] triple of code point indices.
 *
 * @param {string} text The text to split.
 * @returns {[Array<[number, number, number]>, number]} The spans and total width.
 */
function splitGraphemes(text) {
  const codePointCount = [...text].length;
  const chars = [...text];
  let index = 0;
  let lastMeasured = null;
  let totalWidth = 0;
  /** @type {Array<[number, number, number]>} */
  const spans = [];
  while (index < codePointCount) {
    const character = chars[index];
    if (SPECIAL.has(character)) {
      if (spans.length === 0) {
        // A joiner or selector at the start of the string attaches to nothing.
        spans.push([index, index + 1, 0]);
        index += 1;
        continue;
      }
      if (character === ZWJ) {
        // The joiner merges the surrounding graphemes; handle the end of string.
        index += index < codePointCount - 1 ? 2 : 1;
        const start = spans[spans.length - 1][0];
        spans[spans.length - 1] = [start, index, spans[spans.length - 1][2]];
      } else {
        // Variation selector 16: may widen the previous grapheme.
        index += 1;
        const [start, , cellLength] = spans[spans.length - 1];
        if (lastMeasured !== null) {
          if (NARROW_TO_WIDE_SET.has(lastMeasured)) {
            lastMeasured = null;
            spans[spans.length - 1] = [start, index, cellLength + 1];
            totalWidth += 1;
          } else {
            spans[spans.length - 1] = [start, index, cellLength];
          }
        } else {
          spans[spans.length - 1] = [start, index, cellLength];
        }
      }
      continue;
    }

    const width = getCharacterCellSize(character);
    if (width) {
      lastMeasured = character;
      spans.push([index, index + 1, width]);
      totalWidth += width;
    } else if (spans.length > 0) {
      // Zero width characters belong to the previous grapheme.
      const start = spans[spans.length - 1][0];
      spans[spans.length - 1] = [start, index + 1, spans[spans.length - 1][2]];
    } else {
      spans.push([index, index + 1, 0]);
    }
    index += 1;
  }
  return [spans, totalWidth];
}

/**
 * Split text by cell position; a split inside a wide character yields spaces.
 *
 * @param {string} text The text to split.
 * @param {number} cellPosition The cell offset to split at.
 * @returns {[string, string]} The text before and after the split.
 */
function splitText(text, cellPosition) {
  const chars = [...text];
  let isSingle = true;
  for (const ch of chars) {
    if (!SINGLE_CELLS.has(ch)) {
      isSingle = false;
      break;
    }
  }
  if (isSingle) {
    return [chars.slice(0, cellPosition).join(""), chars.slice(cellPosition).join("")];
  }

  const [spans, cellLength] = splitGraphemes(text);
  if (cellLength !== 0) {
    let offset = Math.trunc((cellPosition / cellLength) * spans.length);
    if (offset > spans.length) offset = spans.length;
    let leftSize = 0;
    for (let i = 0; i < offset; i += 1) leftSize += spans[i][2];

    for (;;) {
      if (leftSize === cellPosition) {
        if (offset >= spans.length) return [text, ""];
        const splitIndex = spans[offset][0];
        return [chars.slice(0, splitIndex).join(""), chars.slice(splitIndex).join("")];
      }
      if (leftSize < cellPosition) {
        const [start, end, cellSize] = spans[offset];
        if (leftSize + cellSize > cellPosition) {
          return [chars.slice(0, start).join("") + " ", " " + chars.slice(end).join("")];
        }
        offset += 1;
        leftSize += cellSize;
      } else {
        const [start, , cellSize] = spans[offset - 1];
        if (leftSize - cellSize < cellPosition) {
          return [
            chars.slice(0, start).join("") + " ",
            " " + chars.slice(spans[offset - 1][1]).join(""),
          ];
        }
        offset -= 1;
        leftSize -= cellSize;
      }
    }
  }
  return [text, ""];
}

/**
 * Crop or pad a string so that it occupies exactly the requested cell count.
 *
 * @param {string} text The text to adjust.
 * @param {number} total The desired cell width.
 * @returns {string} The adjusted string.
 */
function setCellSize(text, total) {
  let isSingle = true;
  for (const ch of text) {
    if (!SINGLE_CELLS.has(ch)) {
      isSingle = false;
      break;
    }
  }
  if (isSingle) {
    const size = [...text].length;
    if (size < total) return text + " ".repeat(total - size);
    return [...text].slice(0, total).join("");
  }
  if (total <= 0) return "";
  const cellSize = cellLen(text);
  if (cellSize === total) return text;
  if (cellSize < total) return text + " ".repeat(total - cellSize);
  return splitText(text, total)[0];
}

/**
 * Split text into lines that each fit within the given cell width.
 *
 * @param {string} text The text to fold.
 * @param {number} width The available width in cells.
 * @returns {string[]} The folded lines.
 */
function chopCells(text, width) {
  let isSingle = true;
  for (const ch of text) {
    if (!SINGLE_CELLS.has(ch)) {
      isSingle = false;
      break;
    }
  }
  if (isSingle) {
    const chars = [...text];
    const lines = [];
    for (let i = 0; i < chars.length; i += width) lines.push(chars.slice(i, i + width).join(""));
    return lines;
  }
  const [spans] = splitGraphemes(text);
  const chars = [...text];
  const lines = [];
  let lineSize = 0;
  let lineOffset = 0;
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

module.exports = {
  cellLen,
  chopCells,
  getCharacterCellSize,
  setCellSize,
  splitGraphemes,
  splitText,
};
