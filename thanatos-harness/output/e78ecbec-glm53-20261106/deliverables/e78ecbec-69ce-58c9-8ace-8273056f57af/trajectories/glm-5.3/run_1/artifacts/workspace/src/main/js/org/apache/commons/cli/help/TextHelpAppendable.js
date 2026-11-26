/*
  Licensed to the Apache Software Foundation (ASF) under one
  or more contributor license agreements.  See the NOTICE file distributed with
  this work for additional information regarding copyright ownership.  The ASF licenses this file to You under the
  Apache License, Version 2.0 (the "License"); you may not use this file except in compliance with
  the License.  You may obtain a copy of the License at

      https://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
 */

/**
 * The appendable that writes help output as text: paragraphs, lists, tables and titles, wrapped to the width it
 * holds.
 */

import { IllegalArgumentException } from '../../../../../internal/java/exceptions.js';
import { listGet } from '../../../../../internal/java/objects.js';
import { format } from '../../../../../internal/java/format.js';
import { Builder as TextStyleBuilder, UNSET_MAX_WIDTH, Alignment } from './TextStyle.js';
import { defaultValue, indexOfNonWhitespace, isEmpty, repeatSpace, repeat, rtrim } from './Util.js';
import { from as tableDefinitionFrom } from './TableDefinition.js';
import { FilterHelpAppendable } from './FilterHelpAppendable.js';

/** The width a help output line takes by default. */
export const DEFAULT_WIDTH = 74;
/** The padding of the left of a line by default. */
export const DEFAULT_LEFT_PAD = 1;
/** The indent of the lines after the first by default. */
export const DEFAULT_INDENT = 3;
/** The indent of the entries of a list. */
export const DEFAULT_LIST_INDENT = 7;
/** The blank line between the parts of the help output. */
const BLANK_LINE = '';
/** The characters a line breaks at, wherever they appear. */
const BREAK_CHARACTERS = new Set(['\t', '\n', '\f', '\r', '\u2028', '\u2029', '\u000b', '\u001c', '\u001d',
  '\u001e', '\u001f']);

/** The output the system writes to, replaced by the front end with the request's buffer. */
let systemOutput = text => process.stdout.write(text);

/**
 * Collects the text the system output writes, in the writer the front end sets for a request.
 *
 * @param {function(string)} writer the writer that takes text
 */
export function setSystemOutput(writer) {
  systemOutput = writer;
}

/**
 * Answers the appendable that writes to the system output.
 *
 * @returns {TextHelpAppendable} the appendable
 */
export function systemOut() {
  return new TextHelpAppendable({
    append(text) {
      systemOutput(`${text}`);
      return this;
    },
  });
}

/**
 * Answers the index the text wraps at within the width, from the position given.
 *
 * @param {string} text the text
 * @param {number} width the width the line takes
 * @param {number} startPos the position the line begins at
 * @returns {number} the index the text wraps at
 * @throws {IllegalArgumentException} when the width is less than one
 */
export function indexOfWrap(text, width, startPos) {
  if (width < 1) {
    throw new IllegalArgumentException('Width must be greater than 0');
  }
  let limit = Math.min(startPos + width, text.length);
  for (let idx = startPos; idx < limit; idx++) {
    if (BREAK_CHARACTERS.has(text.charAt(idx))) {
      return idx;
    }
  }
  if (startPos + width >= text.length) {
    return text.length;
  }
  limit = Math.min(startPos + width, text.length - 1);
  let pos;
  for (pos = limit; pos >= startPos; --pos) {
    if (isWhitespaceChar(text.charAt(pos))) {
      break;
    }
  }
  return pos > startPos ? pos : limit - 1;
}

/**
 * Tests whether a character is whitespace, with the paragraph separator the original adds.
 *
 * @param {string} c the character
 * @returns {boolean} whether the character is whitespace
 */
function isWhitespaceChar(c) {
  return javaIsWhitespace(c) || c === '\u2029';
}

/**
 * Tests whether a character is whitespace, as the runtime's {@code Character.isWhitespace} does.
 *
 * @param {string} c the character
 * @returns {boolean} whether the character is whitespace
 */
function javaIsWhitespace(c) {
  const code = c.codePointAt(0);
  if (code === 0xa0 || code === 0x2007 || code === 0x202f) {
    return false;
  }
  return code === 0x20 || code === 0x85 || code === 0x1680 || code === 0x2028 || code === 0x2029
    || code === 0x205f || code === 0x3000 || code >= 0x09 && code <= 0x0d
    || code >= 0x1c && code <= 0x1f || code >= 0x2000 && code <= 0x200a;
}

/**
 * The appendable that writes help output as text.
 */
export class TextHelpAppendable extends FilterHelpAppendable {
  #textStyleBuilder;

  /**
   * Constructs the appendable that writes to the output.
   *
   * @param {Object} output the output, with an {@code append} method
   */
  constructor(output) {
    super(output);
    this.#textStyleBuilder = new TextStyleBuilder()
      .setMaxWidth(DEFAULT_WIDTH)
      .setLeftPad(DEFAULT_LEFT_PAD)
      .setIndent(DEFAULT_INDENT);
  }

  /**
   * Answers the table with the styles its columns need for the width the appendable holds.
   *
   * @param {Object} table the definition of the table
   * @returns {Object} the adjusted definition of the table
   */
  adjustTableFormat(table) {
    const styleBuilders = [];
    for (let i = 0; i < table.columnTextStyles.length; i++) {
      const style = table.columnTextStyles[i];
      const builder = new TextStyleBuilder().setTextStyle(style);
      styleBuilders.push(builder);
      const header = table.headers[i];
      if (style.getMaxWidth() < header.length || style.getMaxWidth() === UNSET_MAX_WIDTH) {
        builder.setMaxWidth(header.length);
      }
      if (style.getMinWidth() < header.length) {
        builder.setMinWidth(header.length);
      }
      for (const row of table.rows) {
        const cell = row[i];
        if (cell.length > builder.getMaxWidth()) {
          builder.setMaxWidth(cell.length);
        }
      }
    }
    let calcWidth = 0;
    let adjustedMaxWidth = this.#textStyleBuilder.getMaxWidth();
    for (const builder of styleBuilders) {
      adjustedMaxWidth -= builder.getLeftPad();
      if (builder.isScalable()) {
        calcWidth += builder.getMaxWidth();
      } else {
        adjustedMaxWidth -= builder.getMaxWidth();
      }
    }
    if (calcWidth > adjustedMaxWidth) {
      const fraction = adjustedMaxWidth * 1.0 / calcWidth;
      for (let i = 0; i < styleBuilders.length; i++) {
        if (styleBuilders[i].isScalable()) {
          styleBuilders[i] = this.resize(styleBuilders[i], fraction);
        }
      }
    }
    const styles = styleBuilders.map(builder => builder.get());
    return tableDefinitionFrom(table.caption, styles, table.headers, table.rows);
  }

  /**
   * Appends a header.
   *
   * @param {number} level the level of the header
   * @param {string|null} text the text of the header
   */
  appendHeader(level, text) {
    if (!isEmpty(text)) {
      if (level < 1) {
        throw new IllegalArgumentException('level must be at least 1');
      }
      const fillChars = ['=', '%', '+', '_'];
      const idx = Math.min(level, fillChars.length) - 1;
      const style = this.#textStyleBuilder.get();
      const queue = this.makeColumnQueue(text, style);
      queue.push(repeatSpace(style.getLeftPad())
        + repeat(Math.min(text.length, style.getMaxWidth()), fillChars[idx]));
      queue.push(BLANK_LINE);
      this.printQueue(queue);
    }
  }

  /**
   * Appends a list.
   *
   * @param {boolean} ordered whether the list is ordered
   * @param {Array<string>|null} list the entries of the list
   */
  appendList(ordered, list) {
    if (list !== null && list.length !== 0) {
      const builder = new TextStyleBuilder().setLeftPad(this.#textStyleBuilder.getLeftPad())
        .setIndent(DEFAULT_LIST_INDENT);
      let i = 1;
      for (const line of list) {
        const entry = ordered ? format(' %s. %s', [i++, defaultValue(line, BLANK_LINE)])
          : format(' * %s', [defaultValue(line, BLANK_LINE)]);
        builder.setMaxWidth(Math.min(this.#textStyleBuilder.getMaxWidth(), entry.length));
        this.printQueue(this.makeColumnQueue(entry, builder.get()));
      }
      this.appendText('\n');
    }
  }

  /**
   * Appends a paragraph.
   *
   * @param {string|null} paragraph the paragraph
   */
  appendParagraph(paragraph) {
    if (!isEmpty(paragraph)) {
      const queue = this.makeColumnQueue(paragraph, this.#textStyleBuilder.get());
      queue.push(BLANK_LINE);
      this.printQueue(queue);
    }
  }

  /**
   * Appends a table.
   *
   * @param {Object} rawTable the definition of the table
   */
  appendTable(rawTable) {
    const table = this.adjustTableFormat(rawTable);
    this.appendParagraph(table.caption);
    const headerStyles = table.columnTextStyles.map(style => new TextStyleBuilder().setTextStyle(style)
      .setAlignment(Alignment.CENTER).get());
    this.writeColumnQueues(this.makeColumnQueues(table.headers, headerStyles), headerStyles);
    for (const row of table.rows) {
      this.writeColumnQueues(this.makeColumnQueues(row, table.columnTextStyles), table.columnTextStyles);
    }
    this.appendText('\n');
  }

  /**
   * Appends a title.
   *
   * @param {string|null} title the title
   */
  appendTitle(title) {
    if (!isEmpty(title)) {
      const style = this.#textStyleBuilder.get();
      const queue = this.makeColumnQueue(title, style);
      queue.push(repeatSpace(style.getLeftPad())
        + repeat(Math.min(title.length, style.getMaxWidth()), '#'));
      queue.push(BLANK_LINE);
      this.printQueue(queue);
    }
  }

  /**
   * The indent of the lines after the first.
   *
   * @returns {number} the indent
   */
  getIndent() {
    return this.#textStyleBuilder.getIndent();
  }

  /**
   * The padding of the left of a line.
   *
   * @returns {number} the left padding
   */
  getLeftPad() {
    return this.#textStyleBuilder.getLeftPad();
  }

  /**
   * The width a help output line takes.
   *
   * @returns {number} the maximum width
   */
  getMaxWidth() {
    return this.#textStyleBuilder.getMaxWidth();
  }

  /**
   * The builder of the style of the text the appendable writes.
   *
   * @returns {TextStyleBuilder} the builder
   */
  getTextStyleBuilder() {
    return this.#textStyleBuilder;
  }

  /**
   * Answers the lines the text of a column wraps into, with the style the column has.
   *
   * @param {string} columnData the text of the column
   * @param {TextStyle} style the style of the column
   * @returns {Array<string>} the lines
   */
  makeColumnQueue(columnData, style) {
    const lpad = repeatSpace(style.getLeftPad());
    const indent = repeatSpace(style.getIndent());
    const result = [];
    let wrapPos = 0;
    let lastPos;
    const wrappedMaxWidth = style.getMaxWidth() - indent.length;
    while (wrapPos < columnData.length) {
      const workingWidth = wrapPos === 0 ? style.getMaxWidth() : wrappedMaxWidth;
      lastPos = indexOfWrap(columnData, workingWidth, wrapPos);
      const working = columnData.substring(wrapPos, lastPos);
      result.push(lpad + style.pad(wrapPos > 0, working));
      wrapPos = indexOfNonWhitespace(columnData, lastPos);
      wrapPos = wrapPos === -1 ? lastPos + 1 : wrapPos;
    }
    return result;
  }

  /**
   * Answers the lines the text of each column of a row wraps into, with the styles the columns have.
   *
   * @param {Array<string>} columnData the text of the columns
   * @param {Array<TextStyle>} styles the styles of the columns
   * @returns {Array<Array<string>>} the lines of each column
   */
  makeColumnQueues(columnData, styles) {
    const result = [];
    for (let i = 0; i < columnData.length; i++) {
      result.push(this.makeColumnQueue(columnData[i], listGet(styles, i)));
    }
    return result;
  }

  /**
   * Writes the lines of a column, each one trimmed of its trailing whitespace.
   *
   * @param {Array<string>} queue the lines
   */
  printQueue(queue) {
    for (const s of queue) {
      this.appendFormat('%s%n', [rtrim(s)]);
    }
  }

  /**
   * Writes the text wrapped to the width the appendable holds.
   *
   * @param {string} text the text
   */
  printWrapped(text) {
    this.printQueue(this.makeColumnQueue(text, this.#textStyleBuilder.get()));
  }

  /**
   * Writes the text wrapped to the width the style holds.
   *
   * @param {string} text the text
   * @param {TextStyle} style the style of the text
   */
  printWrappedWithStyle(text, style) {
    this.printQueue(this.makeColumnQueue(text, style));
  }

  /**
   * Answers the length the fraction of a width names, as the original's resize does.
   *
   * @param {number} orig the width
   * @param {number} fraction the fraction
   * @returns {number} the length
   */
  #resize(orig, fraction) {
    return Math.trunc(orig * fraction);
  }

  /**
   * Answers the style builder with the width and the indent the fraction of the table's width names.
   *
   * @param {TextStyleBuilder} builder the builder of the style
   * @param {number} fraction the fraction of the table's width
   * @returns {TextStyleBuilder} the builder
   */
  resize(builder, fraction) {
    const indentFrac = builder.getIndent() * 1.0 / builder.getMaxWidth();
    builder.setMaxWidth(Math.max(this.#resize(builder.getMaxWidth(), fraction), builder.getMinWidth()));
    const maxAdjust = Math.trunc(builder.getMaxWidth() / 3);
    let newIndent = builder.getMaxWidth() === 1 ? 0 : builder.getIndent();
    if (newIndent > maxAdjust) {
      newIndent = Math.min(this.#resize(builder.getIndent(), indentFrac), maxAdjust);
    }
    builder.setIndent(newIndent);
    return builder;
  }

  /**
   * Sets the indent of the lines after the first.
   *
   * @param {number} indent the indent
   */
  setIndent(indent) {
    this.#textStyleBuilder.setIndent(indent);
  }

  /**
   * Sets the padding of the left of a line.
   *
   * @param {number} leftPad the left padding
   */
  setLeftPad(leftPad) {
    this.#textStyleBuilder.setLeftPad(leftPad);
  }

  /**
   * Sets the width a help output line takes.
   *
   * @param {number} maxWidth the maximum width
   */
  setMaxWidth(maxWidth) {
    this.#textStyleBuilder.setMaxWidth(maxWidth);
  }

  /**
   * Writes the lines of the columns of a row, side by side.
   *
   * @param {Array<Array<string>>} columnQueues the lines of each column
   * @param {Array<TextStyle>} styles the styles of the columns
   */
  writeColumnQueues(columnQueues, styles) {
    let moreData = true;
    const lPad = repeatSpace(this.#textStyleBuilder.get().getLeftPad());
    while (moreData) {
      this.appendText(lPad);
      moreData = false;
      for (let i = 0; i < columnQueues.length; i++) {
        const style = styles[i];
        const columnQueue = columnQueues[i];
        const line = columnQueue.shift();
        if (isEmpty(line)) {
          this.appendText(repeatSpace(style.getMaxWidth() + style.getLeftPad()));
        } else {
          this.appendText(line);
        }
        moreData = moreData || columnQueue.length !== 0;
      }
      this.appendText('\n');
    }
  }
}
