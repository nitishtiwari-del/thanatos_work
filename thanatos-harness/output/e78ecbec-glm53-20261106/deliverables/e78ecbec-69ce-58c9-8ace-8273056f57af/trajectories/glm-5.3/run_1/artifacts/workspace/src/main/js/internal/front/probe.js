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
 * The appendable of the help output the front end makes, whose members the library keeps protected it may call.
 */

import { TextHelpAppendable } from '../../org/apache/commons/cli/help/TextHelpAppendable.js';
import { Builder as TextStyleBuilder } from '../../org/apache/commons/cli/help/TextStyle.js';
import { from as tableDefinitionFrom } from '../../org/apache/commons/cli/help/TableDefinition.js';

/**
 * The appendable of the help output, whose protected members the front end may call.
 */
export class ProbeAppendable extends TextHelpAppendable {
  /**
   * Constructs the appendable that writes to the output.
   *
   * @param {Object} output the output, with an {@code append} method
   */
  constructor(output) {
    super(output);
  }

  /**
   * The definition of the table with the styles its columns need for the width the appendable holds.
   *
   * @param {Object} table the definition of the table
   * @returns {Object} the adjusted definition of the table
   */
  adjust(table) {
    return this.adjustTableFormat(table);
  }

  /**
   * The lines the text of a column wraps into, with the style the column has.
   *
   * @param {string} text the text of the column
   * @param {TextStyle} style the style of the column
   * @returns {Array<string>} the lines
   */
  columnQueue(text, style) {
    return this.makeColumnQueue(text, style);
  }

  /**
   * The builder of the style with the width and the indent the fraction of the table's width names.
   *
   * @param {TextStyleBuilder} builder the builder of the style
   * @param {number} fraction the fraction of the table's width
   * @returns {TextStyleBuilder} the builder
   */
  resizeBuilder(builder, fraction) {
    return this.resize(builder, fraction);
  }

  /**
   * Writes the lines of the columns of a row, side by side.
   *
   * @param {Array<Array<string>>} queues the lines of each column
   * @param {Array<TextStyle>} styles the styles of the columns
   */
  writeQueues(queues, styles) {
    this.writeColumnQueues(queues, styles);
  }
}

/**
 * Answers the definition of a table, for the front end's tables.
 *
 * @param {string|null} caption the caption
 * @param {Array<TextStyle>} columnStyles the styles of the columns
 * @param {Array<string>} headers the headers of the columns
 * @param {Array<Array<string>>} rows the rows of the table
 * @returns {Object} the definition of the table
 */
export function table(caption, columnStyles, headers, rows) {
  return tableDefinitionFrom(caption, columnStyles, headers, rows);
}
