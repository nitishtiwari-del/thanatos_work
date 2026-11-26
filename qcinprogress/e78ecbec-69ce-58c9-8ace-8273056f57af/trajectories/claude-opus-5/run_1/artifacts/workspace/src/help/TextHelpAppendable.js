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
 * A class to write text help with styles.
 *
 * @module
 */

import { Alignment, TextStyle, UNSET_MAX_WIDTH } from './TextStyle.js';
import { defaultValue, indexOfNonWhitespace, isEmpty, isWhitespace, repeat, repeatSpace, rtrim } from './Util.js';
import { FilterHelpAppendable } from './FilterHelpAppendable.js';
import { IllegalArgumentException } from '../java/errors.js';
import { LINE_SEPARATOR } from '../java/format.js';
import { TableDefinition } from './TableDefinition.js';
import { format } from '../java/format.js';
import { listGet, substring, toInt } from '../java/lang.js';

/** The default width of a line. */
export const DEFAULT_WIDTH = 74;

/** The default padding at the left of a line. */
export const DEFAULT_LEFT_PAD = 1;

/** The default indent of a wrapped line. */
export const DEFAULT_INDENT = 3;

/** The default indent of the entries of a list. */
export const DEFAULT_LIST_INDENT = 7;

/** The blank line. */
const BLANK_LINE = '';

/**
 * The characters a line breaks at.
 *
 * <p>
 * The Java code puts the numbers of the line and paragraph separator categories in the set rather than the characters
 * of those categories, which adds the carriage return once more and the character U+000E.
 * </p>
 */
const BREAK_CHAR_SET = new Set(['\t', '\n', '\f', '\r', '\u000e', '\u000b', '\u001c', '\u001d', '\u001e', '\u001f']);

/**
 * Finds the position at which a text wraps within a width.
 *
 * @param {string} text the text to wrap.
 * @param {number} width the width of the line.
 * @param {number} startPos the position to start the search at.
 * @return {number} the position to wrap at.
 */
export function indexOfWrap(text, width, startPos) {
    if (width < 1) {
        throw new IllegalArgumentException('Width must be greater than 0');
    }
    let limit = Math.min(startPos + width, text.length);
    for (let idx = startPos; idx < limit; idx++) {
        if (BREAK_CHAR_SET.has(text.charAt(idx))) {
            return idx;
        }
    }
    if (startPos + width >= text.length) {
        return text.length;
    }
    limit = Math.min(startPos + width, text.length - 1);
    let pos;
    for (pos = limit; pos >= startPos; --pos) {
        if (isWhitespace(text.charAt(pos))) {
            break;
        }
    }
    return pos > startPos ? pos : limit - 1;
}

/**
 * A help appendable that writes plain text.
 */
export class TextHelpAppendable extends FilterHelpAppendable {
    /**
     * Constructs an appendable over an output.
     *
     * @param {{append: function(?string, number=, number=): *}} output the output to write to.
     */
    constructor(output) {
        super(output);
        this.textStyleBuilder = TextStyle.builder()
            .setMaxWidth(DEFAULT_WIDTH)
            .setLeftPad(DEFAULT_LEFT_PAD)
            .setIndent(DEFAULT_INDENT);
    }

    /**
     * Adjusts the column styles of a table so that the columns fit the width of this appendable.
     *
     * @param {TableDefinition} table the table to adjust.
     * @return {TableDefinition} the adjusted table.
     */
    adjustTableFormat(table) {
        const styleBuilders = [];
        for (let i = 0; i < table.columnTextStyles().length; i++) {
            const style = listGet(table.columnTextStyles(), i);
            const builder = TextStyle.builder().setTextStyle(style);
            styleBuilders.push(builder);
            const header = listGet(table.headers(), i);
            if (style.getMaxWidth() < header.length || style.getMaxWidth() === UNSET_MAX_WIDTH) {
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
        let calcWidth = 0;
        let adjustedMaxWidth = this.textStyleBuilder.getMaxWidth();
        for (const builder of styleBuilders) {
            adjustedMaxWidth = adjustedMaxWidth - builder.getLeftPad() | 0;
            if (builder.isScalable()) {
                calcWidth = calcWidth + builder.getMaxWidth() | 0;
            } else {
                adjustedMaxWidth = adjustedMaxWidth - builder.getMaxWidth() | 0;
            }
        }
        if (calcWidth > adjustedMaxWidth) {
            const fraction = adjustedMaxWidth * 1.0 / calcWidth;
            for (let i = 0; i < styleBuilders.length; i++) {
                const builder = styleBuilders[i];
                if (builder.isScalable()) {
                    styleBuilders[i] = this.resize(builder, fraction);
                }
            }
        }
        const styles = styleBuilders.map(builder => builder.get());
        return TableDefinition.from(table.caption(), styles, table.headers(), table.rows());
    }

    /**
     * Appends a header of a level.
     *
     * @param {number} level the level of the header, from one.
     * @param {?string} text the text of the header.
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
     * Appends a list of entries.
     *
     * @param {boolean} ordered whether to number the entries.
     * @param {?Array<?string>} list the entries.
     */
    appendList(ordered, list) {
        if (list !== null && list.length !== 0) {
            const builder = TextStyle.builder()
                .setLeftPad(this.textStyleBuilder.getLeftPad())
                .setIndent(DEFAULT_LIST_INDENT);
            let i = 1;
            for (const line of list) {
                const entry = ordered
                    ? format(' %s. %s', [String(i++), defaultValue(line, BLANK_LINE)])
                    : format(' * %s', [defaultValue(line, BLANK_LINE)]);
                builder.setMaxWidth(Math.min(this.textStyleBuilder.getMaxWidth(), entry.length));
                this.printQueue(this.makeColumnQueue(entry, builder.get()));
            }
            this.output.append(LINE_SEPARATOR);
        }
    }

    /**
     * Appends a paragraph.
     *
     * @param {?string} paragraph the text of the paragraph.
     */
    appendParagraph(paragraph) {
        if (!isEmpty(paragraph)) {
            const queue = this.makeColumnQueue(paragraph, this.textStyleBuilder.get());
            queue.push(BLANK_LINE);
            this.printQueue(queue);
        }
    }

    /**
     * Appends a table.
     *
     * @param {TableDefinition} rawTable the table to append.
     */
    appendTable(rawTable) {
        const table = this.adjustTableFormat(rawTable);
        this.appendParagraph(table.caption());
        const headerStyles = table.columnTextStyles()
            .map(style => TextStyle.builder().setTextStyle(style).setAlignment(Alignment.CENTER).get());
        this.writeColumnQueues(this.makeColumnQueues(table.headers(), headerStyles), headerStyles);
        for (const row of table.rows()) {
            this.writeColumnQueues(this.makeColumnQueues(row, table.columnTextStyles()), table.columnTextStyles());
        }
        this.output.append(LINE_SEPARATOR);
    }

    /**
     * Appends a title.
     *
     * @param {?string} title the text of the title.
     */
    appendTitle(title) {
        if (!isEmpty(title)) {
            const style = this.textStyleBuilder.get();
            const queue = this.makeColumnQueue(title, style);
            queue.push(repeatSpace(style.getLeftPad()) + repeat(Math.min(title.length, style.getMaxWidth()), '#'));
            queue.push(BLANK_LINE);
            this.printQueue(queue);
        }
    }

    /**
     * Gets the indent of a wrapped line.
     *
     * @return {number} the indent.
     */
    getIndent() {
        return this.textStyleBuilder.getIndent();
    }

    /**
     * Gets the padding at the left of a line.
     *
     * @return {number} the padding.
     */
    getLeftPad() {
        return this.textStyleBuilder.getLeftPad();
    }

    /**
     * Gets the maximum width of a line.
     *
     * @return {number} the maximum width.
     */
    getMaxWidth() {
        return this.textStyleBuilder.getMaxWidth();
    }

    /**
     * Gets the builder of the style of this appendable.
     *
     * @return {import('./TextStyle.js').Builder} the style builder.
     */
    getTextStyleBuilder() {
        return this.textStyleBuilder;
    }

    /**
     * Breaks text into the lines of one column.
     *
     * @param {string} columnData the text of the column.
     * @param {TextStyle} style the style of the column.
     * @return {string[]} the lines of the column.
     */
    makeColumnQueue(columnData, style) {
        const lpad = repeatSpace(style.getLeftPad());
        const indent = repeatSpace(style.getIndent());
        const result = [];
        let wrapPos = 0;
        let lastPos;
        const wrappedMaxWidth = style.getMaxWidth() - indent.length | 0;
        while (wrapPos < columnData.length) {
            const workingWidth = wrapPos === 0 ? style.getMaxWidth() : wrappedMaxWidth;
            lastPos = indexOfWrap(columnData, workingWidth, wrapPos);
            const working = substring(columnData, wrapPos, lastPos);
            result.push(lpad + style.pad(wrapPos > 0, working));
            wrapPos = indexOfNonWhitespace(columnData, lastPos);
            wrapPos = wrapPos === -1 ? lastPos + 1 : wrapPos;
        }
        return result;
    }

    /**
     * Breaks the cells of a row into the lines of their columns.
     *
     * @param {string[]} columnData the cells of the row.
     * @param {TextStyle[]} styles the styles of the columns.
     * @return {Array<string[]>} the lines of each column.
     */
    makeColumnQueues(columnData, styles) {
        const result = [];
        for (let i = 0; i < columnData.length; i++) {
            result.push(this.makeColumnQueue(listGet(columnData, i), listGet(styles, i)));
        }
        return result;
    }

    /**
     * Writes the lines of a queue, each one trimmed at its right.
     *
     * @param {string[]} queue the lines to write.
     */
    printQueue(queue) {
        for (const s of queue) {
            this.appendFormat('%s%n', [rtrim(s)]);
        }
    }

    /**
     * Writes text, wrapped to the width of this appendable or of a style.
     *
     * @param {string} text the text to write.
     * @param {TextStyle} [style] the style to wrap with.
     */
    printWrapped(text, style) {
        this.printQueue(this.makeColumnQueue(text, style === undefined ? this.textStyleBuilder.get() : style));
    }

    /**
     * Scales the width and the indent of a style by a fraction.
     *
     * @param {import('./TextStyle.js').Builder} builder the style to scale.
     * @param {number} fraction the fraction to scale by.
     * @return {import('./TextStyle.js').Builder} the scaled style.
     */
    resize(builder, fraction) {
        const indentFrac = builder.getIndent() * 1.0 / builder.getMaxWidth();
        builder.setMaxWidth(Math.max(toInt(builder.getMaxWidth() * fraction), builder.getMinWidth()));
        const maxAdjust = Math.trunc(builder.getMaxWidth() / 3);
        let newIndent = builder.getMaxWidth() === 1 ? 0 : builder.getIndent();
        if (newIndent > maxAdjust) {
            newIndent = Math.min(toInt(builder.getIndent() * indentFrac), maxAdjust);
        }
        builder.setIndent(newIndent);
        return builder;
    }

    /**
     * Sets the indent of a wrapped line.
     *
     * @param {number} indent the indent.
     */
    setIndent(indent) {
        this.textStyleBuilder.setIndent(indent);
    }

    /**
     * Sets the padding at the left of a line.
     *
     * @param {number} leftPad the padding.
     */
    setLeftPad(leftPad) {
        this.textStyleBuilder.setLeftPad(leftPad);
    }

    /**
     * Sets the maximum width of a line.
     *
     * @param {number} maxWidth the maximum width.
     */
    setMaxWidth(maxWidth) {
        this.textStyleBuilder.setMaxWidth(maxWidth);
    }

    /**
     * Writes the lines of the columns of a row, one line of each column at a time.
     *
     * @param {Array<string[]>} columnQueues the lines of each column.
     * @param {TextStyle[]} styles the styles of the columns.
     */
    writeColumnQueues(columnQueues, styles) {
        let moreData = true;
        const lPad = repeatSpace(this.textStyleBuilder.get().getLeftPad());
        while (moreData) {
            this.output.append(lPad);
            moreData = false;
            for (let i = 0; i < columnQueues.length; i++) {
                const style = listGet(styles, i);
                const columnQueue = listGet(columnQueues, i);
                const line = columnQueue.shift();
                if (isEmpty(line === undefined ? null : line)) {
                    this.output.append(repeatSpace(style.getMaxWidth() + style.getLeftPad() | 0));
                } else {
                    this.output.append(line);
                }
                moreData = moreData || columnQueue.length !== 0;
            }
            this.output.append(LINE_SEPARATOR);
        }
    }
}
