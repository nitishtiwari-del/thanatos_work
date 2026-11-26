/*
  Licensed to the Apache Software Foundation (ASF) under one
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
 * Appends APT formatted text to an Appendable: the port of the example
 * AptHelpAppendable. The original escapes the text with the LookupTranslator
 * over the APT codes, and writes its lists and tables with the alignment of
 * each column's TextStyle.
 */

import { FilterHelpAppendable } from '../../../main/js/help/filter-help-appendable.js';
import { Alignment } from '../../../main/js/help/text-style.js';
import { IllegalArgumentException } from '../../../main/js/java/errors.js';

/** The APT codes ESCAPE_APT looks a character up in. */
const ESCAPE_APT_MAP = new Map([
    ['\\', '\\\\'],
    ['"', '\\"'],
    ['*', '\\*'],
    ['+', '\\+'],
    ['|', '\\|'],
]);

/**
 * Translates the text with the APT codes, the way the original's
 * LookupTranslator does: every character the map names is replaced by its
 * translation, every other character passes through.
 * @param {?string} text the text
 * @returns {string} the translated text
 */
export function escapeApt(text) {
    let result = '';
    for (const ch of String(text === null || text === undefined ? '' : text)) {
        result += ESCAPE_APT_MAP.get(ch) === undefined ? ch : ESCAPE_APT_MAP.get(ch);
    }
    return result;
}

/** The line separator of the platform the original runs on. */
const LINE_SEPARATOR = '\n';

/**
 * Appends APT formatted text to an Appendable.
 */
export class AptHelpAppendable extends FilterHelpAppendable {
    /**
     * Constructs an appendable filter built on top of the specified underlying
     * appendable.
     * @param {Object} output the underlying appendable the text goes to
     */
    constructor(output) {
        super(output);
    }

    /**
     * Appends a header.
     * @param {number} level the level of the header
     * @param {?string} text the text of the header
     * @returns {AptHelpAppendable} this instance
     */
    appendHeader(level, text) {
        if (text !== null && text !== undefined && text.length !== 0) {
            if (level < 1) {
                throw new IllegalArgumentException('level must be at least 1');
            }
            for (let i = 0; i < level; i++) {
                this.output.append('*');
            }
            this.appendFormat(` ${escapeApt(text)}${LINE_SEPARATOR}${LINE_SEPARATOR}`, []);
        }
        return this;
    }

    /**
     * Appends a list.
     * @param {boolean} ordered whether the list is ordered
     * @param {?string[]} list the entries of the list
     * @returns {AptHelpAppendable} this instance
     */
    appendList(ordered, list) {
        if (list !== null && list !== undefined) {
            if (ordered) {
                let idx = 1;
                for (const s of list) {
                    this.appendFormat(`    [[${idx++}]] ${escapeApt(s)}${LINE_SEPARATOR}`, []);
                }
            } else {
                for (const s of list) {
                    this.appendFormat(`    * ${escapeApt(s)}${LINE_SEPARATOR}`, []);
                }
            }
            this.output.append(LINE_SEPARATOR);
        }
        return this;
    }

    /**
     * Appends a paragraph.
     * @param {?string} paragraph the paragraph
     * @returns {AptHelpAppendable} this instance
     */
    appendParagraph(paragraph) {
        if (paragraph !== null && paragraph !== undefined && paragraph.length !== 0) {
            this.appendFormat(`  ${escapeApt(paragraph)}${LINE_SEPARATOR}${LINE_SEPARATOR}`, []);
        }
        return this;
    }

    /**
     * Appends a table.
     * @param {?Object} table the table definition
     * @returns {AptHelpAppendable} this instance
     */
    appendTable(table) {
        if (table !== null && table !== undefined) {
            // create the row separator string
            let sb = '*';
            const headers = table.headers();
            const styles = table.columnTextStyles();
            for (let i = 0; i < headers.length; i++) {
                sb += '-'.repeat(headers[i].length + 2);
                switch (styles[i].getAlignment()) {
                    case Alignment.LEFT:
                        sb += '+';
                        break;
                    case Alignment.CENTER:
                        sb += '*';
                        break;
                    case Alignment.RIGHT:
                        sb += ':';
                        break;
                    default:
                        break;
                }
            }
            const rowSeparator = LINE_SEPARATOR + sb + LINE_SEPARATOR;
            // output the header line.
            this.output.append(sb);
            this.output.append(LINE_SEPARATOR);
            this.output.append('|');
            for (const header of headers) {
                this.appendFormat(` ${escapeApt(header)} |`, []);
            }
            this.output.append(rowSeparator);
            // write the table entries
            for (const row of table.rows()) {
                this.output.append('|');
                for (const cell of row) {
                    this.appendFormat(` ${escapeApt(cell)} |`, []);
                }
                this.output.append(rowSeparator);
            }
            // write the caption
            const caption = table.caption();
            if (caption !== null && caption !== undefined && caption.length !== 0) {
                this.appendFormat(`${escapeApt(caption)}${LINE_SEPARATOR}`, []);
            }
            this.output.append(LINE_SEPARATOR);
        }
        return this;
    }

    /**
     * Appends a title.
     * @param {?string} title the title
     * @returns {AptHelpAppendable} this instance
     */
    appendTitle(title) {
        if (title !== null && title !== undefined && title.length !== 0) {
            this.appendFormat(`        -----${LINE_SEPARATOR}        %1$s${LINE_SEPARATOR}`
                + `        -----${LINE_SEPARATOR}${LINE_SEPARATOR}%1$s${LINE_SEPARATOR}${LINE_SEPARATOR}`,
            [title]);
        }
        return this;
    }
}
