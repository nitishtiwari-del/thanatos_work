/**
 * Text rendering with word wrapping, folding and justification.
 *
 * Mirrors the parts of rich's `Text`, `Lines` and `_wrap` modules that the CLI
 * needs: plain text (styles are irrelevant without a colour terminal), tab
 * expansion, word wrap, fold and crop overflow handling.
 */

const { cellLen, chopCells, setCellSize } = require("./cells.js");

/** Matches a word plus the whitespace trailing it, as rich's `_wrap.words`. */
const RE_WORD = /\s*\S+\s*/y;

/**
 * Yield [start, end, word] triples for each word in the text, like rich's
 * `words` helper. Words are matched anchored at the current position, so
 * unmatched text (e.g. trailing whitespace without a following word) ends the
 * iteration.
 *
 * @param {string} text The text to scan.
 * @returns {Array<[number, number, string]>} The words with their spans.
 */
function words(text) {
  const result = [];
  let position = 0;
  RE_WORD.lastIndex = position;
  let match = RE_WORD.exec(text);
  while (match !== null) {
    result.push([match.index, match.index + match[0].length, match[0]]);
    position = match.index + match[0].length;
    RE_WORD.lastIndex = position;
    match = RE_WORD.exec(text);
  }
  return result;
}

/**
 * Return the code point offsets at which to break a line so it fits the width.
 *
 * Port of rich's `divide_line`. Words longer than the width fold across lines
 * when `fold` is true, otherwise they crop.
 *
 * @param {string} text The line to examine.
 * @param {number} width The available width in cells.
 * @param {boolean} fold Whether long words fold.
 * @returns {number[]} Offsets to break the line at.
 */
function divideLine(text, width, fold = true) {
  /** @type {number[]} */
  const breakPositions = [];
  let cellOffset = 0;
  for (const [start, , word] of words(text)) {
    const wordLength = cellLen(word.replace(/\s+$/, ""));
    const remainingSpace = width - cellOffset;
    const wordFitsRemainingSpace = remainingSpace >= wordLength;

    if (wordFitsRemainingSpace) {
      cellOffset += cellLen(word);
    } else if (wordLength > width) {
      if (fold) {
        const foldedWord = chopCells(word, width);
        let s = start;
        for (let i = 0; i < foldedWord.length; i += 1) {
          const line = foldedWord[i];
          const last = i === foldedWord.length - 1;
          if (s) breakPositions.push(s);
          if (last) {
            cellOffset = cellLen(line);
          } else {
            s += [...line].length;
          }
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
 * A run of plain text that can be wrapped and justified.
 */
class Text {
  /**
   * Create a text instance.
   *
   * @param {string} [plain] The initial content.
   */
  constructor(plain = "") {
    this.plain = plain;
    this.end = "\n";
    this.justify = null;
    this.overflow = null;
    this.noWrap = null;
    this.tabSize = null;
  }

  /**
   * Return the cell width of the text.
   *
   * @returns {number} The width in cells.
   */
  get cellLen() {
    return cellLen(this.plain);
  }

  /**
   * Measure the text, like `Text.__rich_measure__`.
   *
   * @returns {object} The measurement with minimum and maximum widths.
   */
  measure() {
    const { Measurement } = require("./renderables.js");
    const text = this.plain;
    const lines = splitLines(text);
    const maxTextWidth = lines.length ? Math.max(...lines.map((line) => cellLen(line))) : 0;
    const words = text.split(/\s+/).filter((w) => w !== "");
    const minTextWidth = words.length ? Math.max(...words.map((w) => cellLen(w))) : maxTextWidth;
    return new Measurement(minTextWidth, maxTextWidth);
  }

  /**
   * Join text together with this instance as the separator, like `Text.join`.
   *
   * @param {Text[]} lines The texts to join.
   * @returns {Text} A new text instance containing the joined text.
   */
  join(lines) {
    const newText = this.blankCopy();
    const parts = [];
    const list = lines.filter((l) => l !== null && l !== undefined);
    if (this.plain) {
      list.forEach((line, index) => {
        parts.push(line);
        if (index !== list.length - 1) {
          parts.push(this);
        }
      });
    } else {
      parts.push(...list);
    }
    let offset = 0;
    let plain = "";
    for (const text of parts) {
      plain += text.plain;
      offset += text.plain.length;
    }
    newText.plain = plain;
    newText._length = offset;
    return newText;
  }

  /**
   * Return a new text instance with copied metadata, like `blank_copy`.
   *
   * @param {string} [plain] The initial content.
   * @returns {Text} The new text.
   */
  blankCopy(plain = "") {
    const t = new Text(plain);
    t.end = this.end;
    t.justify = this.justify;
    t.overflow = this.overflow;
    t.noWrap = this.noWrap;
    t.tabSize = this.tabSize;
    return t;
  }

  /**
   * Return a copy of this text.
   *
   * @returns {Text} The copy.
   */
  copy() {
    const t = new Text(this.plain);
    t.end = this.end;
    t.justify = this.justify;
    t.overflow = this.overflow;
    t.noWrap = this.noWrap;
    t.tabSize = this.tabSize;
    return t;
  }

  /**
   * Replace tabs with spaces, as rich's `Text.expand_tabs`.
   *
   * @param {number} [tabSize] The tab stop size.
   */
  expandTabs(tabSize) {
    if (!this.plain.includes("\t")) return;
    const size = tabSize ?? this.tabSize ?? 8;
    const result = [];
    let cellPosition = 0;
    for (const line of this.split("\n", { includeSeparator: true })) {
      if (!line.plain.includes("\t")) {
        result.push(line);
        continue;
      }
      cellPosition = 0;
      for (const part of line.split("\t", { includeSeparator: true })) {
        if (part.plain.endsWith("\t")) {
          part.plain = part.plain.slice(0, -1) + " ";
          cellPosition += part.cellLen;
          const remainder = cellPosition % size;
          if (remainder) {
            part.plain += " ".repeat(size - remainder);
            cellPosition += size - remainder;
          }
        } else {
          cellPosition += part.cellLen;
        }
        result.push(part);
      }
    }
    this.plain = result.map((t) => t.plain).join("");
  }

  /**
   * Split the text into lines, mirroring rich's `Text.split`.
   *
   * @param {string} separator The separator to split on.
   * @param {object} [options] Options.
   * @param {boolean} [options.includeSeparator] Keep separators in the results.
   * @param {boolean} [options.allowBlank] Keep a trailing empty line.
   * @returns {Text[]} The lines.
   */
  split(separator = "\n", { includeSeparator = false, allowBlank = false } = {}) {
    const text = this.plain;
    if (!text.includes(separator)) return [this.copy()];

    const sepIndices = [];
    let idx = text.indexOf(separator);
    while (idx !== -1) {
      sepIndices.push([idx, idx + separator.length]);
      idx = text.indexOf(separator, idx + separator.length);
    }

    let offsets;
    if (includeSeparator) {
      offsets = sepIndices.map(([, end]) => end);
    } else {
      const flat = [];
      for (const [start, end] of sepIndices) {
        flat.push(start);
        flat.push(end);
      }
      offsets = flat;
    }
    const lines = this.divide(offsets).filter((l) => l.plain !== separator);
    if (!allowBlank && text.endsWith(separator)) lines.pop();
    return lines;
  }

  /**
   * Divide the text into new Text instances at the given code point offsets.
   *
   * @param {number[]} offsets The split offsets.
   * @returns {Text[]} The divided lines.
   */
  divide(offsets) {
    const _offsets = [...offsets].sort((a, b) => a - b);
    if (_offsets.length === 0) return [this.copy()];
    const text = this.plain;
    const textLength = [...text].length;
    const chars = [...text];
    const divideOffsets = [0, ..._offsets, textLength];
    /** @type {Text[]} */
    const newLines = [];
    for (let i = 0; i < divideOffsets.length - 1; i += 1) {
      newLines.push(new Text(chars.slice(divideOffsets[i], divideOffsets[i + 1]).join("")));
    }
    return newLines;
  }

  /**
   * Strip whitespace from the end of the text.
   */
  rstrip() {
    this.plain = this.plain.replace(/\s+$/, "");
  }

  /**
   * Crop the text to a maximum cell width, or pad it to that width.
   *
   * @param {number} maxWidth The maximum width in cells.
   * @param {object} [options] Options.
   * @param {string} [options.overflow] Overflow method: "crop", "fold" or "ellipsis".
   * @param {boolean} [options.pad] Pad with spaces when shorter.
   */
  truncate(maxWidth, { overflow = null, pad = false } = {}) {
    const _overflow = overflow || this.overflow || "fold";
    if (_overflow === "ignore") return;
    const length = cellLen(this.plain);
    if (length > maxWidth) {
      if (_overflow === "ellipsis") {
        this.plain = setCellSize(this.plain, maxWidth - 1) + "…";
      } else {
        this.plain = setCellSize(this.plain, maxWidth);
      }
    }
    if (pad && length < maxWidth) {
      this.plain = this.plain + " ".repeat(maxWidth - length);
    }
  }

  /**
   * Crop trailing whitespace beyond the given size.
   *
   * @param {number} size The desired size in characters.
   */
  rstripEnd(size) {
    const textLength = [...this.plain].length;
    if (textLength > size) {
      const excess = textLength - size;
      const whitespaceMatch = /\s+$/.exec(this.plain);
      if (whitespaceMatch !== null) {
        const whitespaceCount = whitespaceMatch[0].length;
        this.rightCrop(Math.min(whitespaceCount, excess));
      }
    }
  }

  /**
   * Remove characters from the end of the text.
   *
   * @param {number} amount The number of characters to remove.
   */
  rightCrop(amount) {
    const chars = [...this.plain];
    this.plain = chars.slice(0, Math.max(0, chars.length - amount)).join("");
  }

  /**
   * Pad the text on the left.
   *
   * @param {number} count The number of spaces to add.
   */
  padLeft(count) {
    if (count > 0) this.plain = " ".repeat(count) + this.plain;
  }

  /**
   * Pad the text on the right.
   *
   * @param {number} count The number of spaces to add.
   */
  padRight(count) {
    if (count > 0) this.plain += " ".repeat(count);
  }

  /**
   * Set the length of the text, padding or cropping as required.
   *
   * @param {number} newLength The desired character length.
   */
  setLength(newLength) {
    const length = [...this.plain].length;
    if (length !== newLength) {
      if (length < newLength) this.padRight(newLength - length);
      else this.rightCrop(length - newLength);
    }
  }

  /**
   * Word wrap the text, mirroring rich's `Text.wrap`.
   *
   * @param {number} width The width in cells.
   * @param {object} [options] Options.
   * @param {string} [options.justify] The justification method.
   * @param {string} [options.overflow] The overflow method.
   * @param {number} [options.tabSize] The tab size.
   * @param {boolean} [options.noWrap] Disable wrapping.
   * @returns {Text[]} The wrapped lines.
   */
  wrap(width, { justify = null, overflow = null, tabSize = 8, noWrap = null } = {}) {
    const wrapJustify = justify || this.justify || "default";
    const wrapOverflow = overflow || this.overflow || "fold";

    const noWrapEffective = (noWrap === null ? this.noWrap : noWrap) || overflow === "ignore";

    /** @type {Text[]} */
    const lines = [];
    for (const line of this.split("\n", { allowBlank: true })) {
      if (line.plain.includes("\t")) line.expandTabs(tabSize);
      /** @type {Text[]} */
      let newLines;
      if (noWrapEffective) {
        if (overflow === "ignore") {
          lines.push(line);
          continue;
        }
        newLines = [line];
      } else {
        const offsets = divideLine(line.plain, width, wrapOverflow === "fold");
        newLines = line.divide(offsets);
        for (const l of newLines) l.rstripEnd(width);
      }
      if (wrapJustify) justifyLines(newLines, width, wrapJustify, wrapOverflow);
      for (const l of newLines) l.truncate(width, { overflow: wrapOverflow });
      lines.push(...newLines);
    }
    return lines;
  }

  /**
   * Return the text rendered as an array of output lines.
   *
   * The text's own justify, overflow and noWrap take precedence over the
   * passed options, like `Text.__rich_console__`.
   *
   * @param {number} maxWidth The maximum width in cells.
   * @param {object} [options] Options for wrap.
   * @param {string} [options.justify] The justification method.
   * @param {string} [options.overflow] The overflow method.
   * @param {boolean} [options.noWrap] Disable wrapping.
   * @param {number} [options.tabSize] The tab size.
   * @returns {string[]} The rendered lines.
   */
  renderLines(maxWidth, options = {}) {
    const tabSize = options.tabSize ?? (this.tabSize === null ? 8 : this.tabSize);
    const justify = this.justify || options.justify || "default";
    const overflow = this.overflow || options.overflow || "fold";
    const noWrap = this.noWrap !== null && this.noWrap !== undefined ? this.noWrap : options.noWrap || false;
    const wrapped = this.wrap(maxWidth, { justify, overflow, tabSize, noWrap });
    return wrapped.map((l) => l.plain);
  }
}

/**
 * Justify and overflow a list of lines to a given width (rich's `Lines.justify`).
 *
 * @param {Text[]} lines The lines to justify.
 * @param {number} width The width in cells.
 * @param {string} justify The justification method.
 * @param {string} overflow The overflow method.
 */
function justifyLines(lines, width, justify, overflow) {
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
    for (let lineIndex = 0; lineIndex < lines.length; lineIndex += 1) {
      if (lineIndex === lines.length - 1) break;
      const line = lines[lineIndex];
      const wordTexts = line.split(" ");
      const wordsSize = wordTexts.reduce((acc, w) => acc + cellLen(w.plain), 0);
      const numSpaces = wordTexts.length - 1;
      const spaces = new Array(numSpaces).fill(1);
      if (spaces.length > 0) {
        let index = 0;
        while (wordsSize + numSpaces < width) {
          spaces[spaces.length - index - 1] += 1;
          numSpaces += 1;
          index = (index + 1) % spaces.length;
        }
      }
      const tokens = [];
      for (let i = 0; i < wordTexts.length; i += 1) {
        tokens.push(wordTexts[i].plain);
        if (i < spaces.length) tokens.push(" ".repeat(spaces[i]));
      }
      lines[lineIndex] = new Text(tokens.join(""));
    }
  }
}

/**
 * Split text into lines with Python's `str.splitlines` semantics.
 *
 * @param {string} text The text.
 * @returns {string[]} The lines.
 */
function splitLines(text) {
  if (text === "") return [];
  const out = [];
  let start = 0;
  let i = 0;
  while (i < text.length) {
    const c = text[i];
    if (c === "\n" || c === "\r" || c === "\v" || c === "\f" || c === "\x1c" || c === "\x1d" || c === "\x1e" || c === "\x85" || c === "\u2028" || c === "\u2029") {
      let end = i + 1;
      if (c === "\r" && text[end] === "\n") end += 1;
      out.push(text.slice(start, i));
      start = end;
      i = end;
    } else {
      i += 1;
    }
  }
  if (start < text.length) out.push(text.slice(start));
  return out;
}

module.exports = { Text, divideLine, justifyLines, cellLen };
