/*
  Licensed to the Apache Software Foundation (ASF) under one or more
  contributor license agreements.  See the NOTICE file distributed with
  this work for additional information regarding copyright ownership.
  The ASF licenses this file to You under the Apache License, Version 2.0
  (the "License"); you may not use this file except in compliance with
  the License.  You may obtain a copy of the License at

      https://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
 */

/**
 * The HelpAppendable that wraps the text it is given at the width its text
 * style gives, the port of org.apache.commons.cli.help.TextHelpAppendable.
 */

import { FilterHelpAppendable } from './filter-help-appendable.js';
import { builder as textStyleBuilder, TextStyle, Alignment } from './text-style.js';
import { from as tableFrom } from './table-definition.js';
import { defaultValue, indexOfNonWhitespace, isEmpty, isWhitespace, repeat, repeatSpace, rtrim } from './util.js';
import { format } from '../java/formatter.js';
import { IllegalArgumentException, IndexOutOfBoundsException } from '../java/errors.js';
import { out as systemOutStream } from '../java/system.js';

/** The width the text wraps at by default. */
export const DEFAULT_WIDTH = 74;

/** The padding before the text by default. */
export const DEFAULT_LEFT_PAD = 1;

/** The indentation of the wrapped lines by default. */
export const DEFAULT_INDENT = 3;

/** The indentation of the lines of a list. */
export const DEFAULT_LIST_INDENT = 7;

/** The empty line between the blocks of help. */
const BLANK_LINE = '';

/**
 * The characters a line of text ends at.
 * @type {Set<string>}
 */
const BREAK_CHAR_SET = new Set(['\t', '\n', '\f', '\r',
    ' ', // LINE SEPARATOR
    ' ', // PARAGRAPH SEPARATOR
    '\u000b', // VERTICAL TABULATION
    '\u001c', // FILE SEPARATOR
    '\u001d', // GROUP SEPARATOR
    '\u001e', // RECORD SEPARATOR
    '\u001f', // UNIT SEPARATOR
]);

/** The line separator of the system. */
const LINE_SEPARATOR = '\n';

/**
 * The entry of the list at the index, the way List.get does.
 * @param {Array} list the list
 * @param {number} index the index
 * @returns {*} the entry
 * @throws {IndexOutOfBoundsException} when the index is out of bounds
 */
function listGet(list, index) {
    if (index < 0 || index >= list.length) {
        throw new IndexOutOfBoundsException(`Index ${index} out of bounds for length ${list.length}`);
    }
    return list[index];
}

/**
 * The index the text wraps at.
 * @param {string} text the text
 * @param {number} width the width of the line
 * @param {number} startPos the position the line starts at
 * @returns {number} the index the text wraps at
 * @throws {IllegalArgumentException} when the width is less than one
 */
export function indexOfWrap(text, width, startPos) {
    if (width < 1) {
        throw new IllegalArgumentException('Width must be greater than 0');
    }
    // handle case of width > text.
    // the line ends before the max wrap pos or a new line char found
    let limit = Math.min(startPos + width, text.length);
    for (let idx = startPos; idx < limit; idx++) {
        if (BREAK_CHAR_SET.has(text[idx])) {
            return idx;
        }
    }
    if (startPos + width >= text.length) {
        return text.length;
    }
    limit = Math.min(startPos + width, text.length - 1);
    let pos;
    // look for the last whitespace character before limit
    for (pos = limit; pos >= startPos; --pos) {
        if (isWhitespace(text[pos])) {
            break;
        }
    }
    // if we found it return it, otherwise just chop at limit
    return pos > startPos ? pos : limit - 1;
}

/**
 * A TextHelpAppendable that writes to the system output.
 * @returns {TextHelpAppendable} the new appendable
 */
export function systemOut() {
    return new TextHelpAppendable(systemOutStream);
}

/**
 * The appendable that wraps the text at the width of its text style.
 */
export class TextHelpAppendable extends FilterHelpAppendable {
    /**
     * @param {Object} output the appendable the text goes to
     */
    constructor(output) {
        super(output);
        /** The text style of the lines this appendable writes. */
        this.textStyleBuilder = textStyleBuilder().setMaxWidth(DEFAULT_WIDTH)
            .setLeftPad(DEFAULT_LEFT_PAD)
            .setIndent(DEFAULT_INDENT);
    }

    /**
     * Widens the columns of the table so that every header and cell fits, and
     * scales the scalable columns down when the table is too wide.
     * @param {Object} table the table
     * @returns {Object} the adjusted table
     */
    adjustTableFormat(table) {
        const styleBuilders = [];
        for (let i = 0; i < table.columnTextStyles().length; i++) {
            const style = table.columnTextStyles()[i];
            const builder = textStyleBuilder().setTextStyle(style);
            styleBuilders.push(builder);
            const header = listGet(table.headers(), i);

            if (style.getMaxWidth() < header.length || style.getMaxWidth() === TextStyle.UNSET_MAX_WIDTH) {
                builder.setMaxWidth(header.length);
            }
            if (style.getMinWidth() < header.length) {
                builder.setMinWidth(header.length);
            }
            for (const row of table.rows()) {
                const cell = listGet(row, i);
                if (cell.length > builder.getMaxWidth()) {
                    builder.setMaxWidth(cell.length);
                }
            }
        }
        // calculate the total width.
        let calcWidth = 0;
        let adjustedMaxWidth = this.textStyleBuilder.getMaxWidth();
        for (const builder of styleBuilders) {
            adjustedMaxWidth -= builder.getLeftPad();
            if (builder.isScalable()) {
                calcWidth += builder.getMaxWidth();
            } else {
                adjustedMaxWidth -= builder.getMaxWidth();
            }
        }
        // rescale if necessary
        if (calcWidth > adjustedMaxWidth) {
            const fraction = adjustedMaxWidth * 1.0 / calcWidth;
            for (let i = 0; i < styleBuilders.length; i++) {
                const builder = styleBuilders[i];
                if (builder.isScalable()) {
                    // resize and remove the padding from the maxWidth calculation.
                    styleBuilders[i] = this.resizeBuilder(builder, fraction);
                }
            }
        }
        // regenerate the styles
        const styles = [];
        // adjust by removing the padding as it was not accounted for above.
        for (const builder of styleBuilders) {
            styles.push(builder.get());
        }
        return tableFrom(table.caption(), styles, table.headers(), table.rows());
    }

    /**
     * Appends the header of a section: the text wrapped, then a line of the
     * character the level asks for.
     * @param {number} level the level of the header, at least 1
     * @param {string} text the header text
     */
    appendHeader(level, text) {
        if (!isEmpty(text)) {
            if (level < 1) {
                throw new IllegalArgumentException('level must be at least 1');
            }
            const fillChars = ['=', '%', '+', '_'];
            const idx = Math.min(level, fillChars.length) - 1;
            const style = this.textStyleBuilder.get();
            const queue = this.makeColumnQueue(text, style);
            queue.push(repeatSpace(style.getLeftPad())
                + repeat(Math.min(text.length, style.getMaxWidth()), fillChars[idx]));
            queue.push(BLANK_LINE);
            this.printQueue(queue);
        }
    }

    /**
     * Appends the entries of a list, one line per entry.
     * @param {boolean} ordered whether the entries are numbered
     * @param {?string[]} list the entries of the list
     */
    appendList(ordered, list) {
        if (list !== null && list !== undefined && list.length > 0) {
            const builder = textStyleBuilder().setLeftPad(this.textStyleBuilder.getLeftPad())
                .setIndent(DEFAULT_LIST_INDENT);
            let i = 1;
            for (const line of list) {
                const entry = ordered ? format(' %s. %s', [i++, defaultValue(line, BLANK_LINE)])
                    : format(' * %s', [defaultValue(line, BLANK_LINE)]);
                builder.setMaxWidth(Math.min(this.textStyleBuilder.getMaxWidth(), entry.length));
                this.printQueue(this.makeColumnQueue(entry, builder.get()));
            }
            this.output.append(LINE_SEPARATOR);
        }
    }

    /**
     * Appends the paragraph wrapped, then an empty line.
     * @param {string} paragraph the paragraph
     */
    appendParagraph(paragraph) {
        if (!isEmpty(paragraph)) {
            const queue = this.makeColumnQueue(paragraph, this.textStyleBuilder.get());
            queue.push(BLANK_LINE);
            this.printQueue(queue);
        }
    }

    /**
     * Appends the table: its caption, its headers and its rows, in columns.
     * @param {Object} rawTable the table
     */
    appendTable(rawTable) {
        const table = this.adjustTableFormat(rawTable);
        // write the table
        this.appendParagraph(table.caption());
        const headerStyles = [];
        for (const style of table.columnTextStyles()) {
            headerStyles.push(textStyleBuilder().setTextStyle(style).setAlignment(Alignment.CENTER).get());
        }
        this.writeColumnQueues(this.makeColumnQueues(table.headers(), headerStyles), headerStyles);
        for (const row of table.rows()) {
            this.writeColumnQueues(this.makeColumnQueues(row, table.columnTextStyles()), table.columnTextStyles());
        }
        this.output.append(LINE_SEPARATOR);
    }

    /**
     * Appends the title of the help: the text wrapped, then a line of hashes.
     * @param {string} title the title
     */
    appendTitle(title) {
        if (!isEmpty(title)) {
            const style = this.textStyleBuilder.get();
            const queue = this.makeColumnQueue(title, style);
            queue.push(repeatSpace(style.getLeftPad())
                + repeat(Math.min(title.length, style.getMaxWidth()), '#'));
            queue.push(BLANK_LINE);
            this.printQueue(queue);
        }
    }

    /**
     * Gets the indentation of the wrapped lines.
     * @returns {number} the indent
     */
    getIndent() {
        return this.textStyleBuilder.getIndent();
    }

    /**
     * Gets the padding before the text.
     * @returns {number} the left pad
     */
    getLeftPad() {
        return this.textStyleBuilder.getLeftPad();
    }

    /**
     * Gets the width the text wraps at.
     * @returns {number} the maximum width
     */
    getMaxWidth() {
        return this.textStyleBuilder.getMaxWidth();
    }

    /**
     * Gets the builder of the text style of this appendable.
     * @returns {Object} the text style builder
     */
    getTextStyleBuilder() {
        return this.textStyleBuilder;
    }

    /**
     * Makes the queue of the lines a column of text wraps into.
     * @param {string} columnData the text of the column
     * @param {TextStyle} style the style of the column
     * @returns {Array} the queue of the lines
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
     * Makes the queues of the lines of every column.
     * @param {string[]} columnData the texts of the columns
     * @param {TextStyle[]} styles the styles of the columns
     * @returns {Array[]} the queues of the lines of every column
     */
    makeColumnQueues(columnData, styles) {
        const result = [];
        for (let i = 0; i < columnData.length; i++) {
            result.push(this.makeColumnQueue(columnData[i], listGet(styles, i)));
        }
        return result;
    }

    /**
     * Writes the lines of the queue, without their trailing whitespace.
     * @param {Array} queue the queue of the lines
     */
    printQueue(queue) {
        for (const s of queue) {
            this.appendFormat('%s%n', [rtrim(s)]);
        }
    }

    /**
     * Writes the text wrapped at the width of this appendable's style.
     * @param {string} text the text
     */
    printWrapped(text) {
        this.printQueue(this.makeColumnQueue(text, this.textStyleBuilder.get()));
    }

    /**
     * Writes the text wrapped at the width of the given style.
     * @param {string} text the text
     * @param {TextStyle} style the style of the text
     */
    printWrappedWithStyle(text, style) {
        this.printQueue(this.makeColumnQueue(text, style));
    }

    /**
     * The length scaled down by the fraction, truncated the way a cast to int
     * is.
     * @param {number} orig the length
     * @param {number} fraction the fraction to scale it by
     * @returns {number} the scaled length
     */
    resize(orig, fraction) {
        return Math.trunc(orig * fraction);
    }

    /**
     * Scales the width and the indent of the style a builder holds down.
     * @param {Object} builder the builder of the style
     * @param {number} fraction the fraction to scale by
     * @returns {Object} the builder
     */
    resizeBuilder(builder, fraction) {
        const indentFrac = builder.getIndent() * 1.0 / builder.getMaxWidth();
        builder.setMaxWidth(Math.max(this.resize(builder.getMaxWidth(), fraction), builder.getMinWidth()));
        const maxAdjust = Math.trunc(builder.getMaxWidth() / 3);
        let newIndent = builder.getMaxWidth() === 1 ? 0 : builder.getIndent();
        if (newIndent > maxAdjust) {
            newIndent = Math.min(this.resize(builder.getIndent(), indentFrac), maxAdjust);
        }
        builder.setIndent(newIndent);
        return builder;
    }

    /**
     * Sets the indentation of the wrapped lines.
     * @param {number} indent the indent
     */
    setIndent(indent) {
        this.textStyleBuilder.setIndent(indent);
    }

    /**
     * Sets the padding before the text.
     * @param {number} leftPad the left pad
     */
    setLeftPad(leftPad) {
        this.textStyleBuilder.setLeftPad(leftPad);
    }

    /**
     * Sets the width the text wraps at.
     * @param {number} maxWidth the maximum width
     */
    setMaxWidth(maxWidth) {
        this.textStyleBuilder.setMaxWidth(maxWidth);
    }

    /**
     * Writes the lines of every column queue side by side.
     * @param {Array[]} columnQueues the queues of the lines of every column
     * @param {TextStyle[]} styles the styles of the columns
     */
    writeColumnQueues(columnQueues, styles) {
        let moreData = true;
        const lPad = repeatSpace(this.textStyleBuilder.get().getLeftPad());
        while (moreData) {
            this.output.append(lPad);
            moreData = false;
            for (let i = 0; i < columnQueues.length; i++) {
                const style = listGet(styles, i);
                const columnQueue = columnQueues[i];
                const line = columnQueue.shift();
                if (isEmpty(line)) {
                    this.output.append(repeatSpace(style.getMaxWidth() + style.getLeftPad()));
                } else {
                    this.output.append(line);
                }
                moreData ||= columnQueue.length > 0;
            }
            this.output.append(LINE_SEPARATOR);
        }
    }
}

// The public static constants of the class.
TextHelpAppendable.DEFAULT_WIDTH = DEFAULT_WIDTH;
TextHelpAppendable.DEFAULT_LEFT_PAD = DEFAULT_LEFT_PAD;
TextHelpAppendable.DEFAULT_INDENT = DEFAULT_INDENT;
TextHelpAppendable.DEFAULT_LIST_INDENT = DEFAULT_LIST_INDENT;
