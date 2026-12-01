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
 * Defines a table of data: its caption, the style of each column, the headers and the rows.
 *
 * @module
 */

/**
 * A table of data.
 */
export class TableDefinition {
    /**
     * Constructs a table definition.
     *
     * @param {?string} caption the caption of the table.
     * @param {Array<import('./TextStyle.js').TextStyle>} columnStyle the style of each column.
     * @param {string[]} headers the header of each column.
     * @param {Array<string[]>} rows the rows of the table.
     */
    constructor(caption, columnStyle, headers, rows) {
        this.captionValue = caption;
        this.columnStyle = columnStyle;
        this.headerValues = headers;
        this.rowValues = rows;
    }

    /**
     * Creates a new table definition.
     *
     * @param {?string} caption the caption of the table.
     * @param {Array<import('./TextStyle.js').TextStyle>} columnStyle the style of each column.
     * @param {string[]} headers the header of each column.
     * @param {Array<string[]>} rows the rows of the table.
     * @return {TableDefinition} the table definition.
     */
    static from(caption, columnStyle, headers, rows) {
        return new TableDefinition(caption, columnStyle, headers, rows);
    }

    /**
     * Gets the caption of the table.
     *
     * @return {?string} the caption.
     */
    caption() {
        return this.captionValue;
    }

    /**
     * Gets the style of each column.
     *
     * @return {Array<import('./TextStyle.js').TextStyle>} the styles.
     */
    columnTextStyles() {
        return this.columnStyle;
    }

    /**
     * Gets the header of each column.
     *
     * @return {string[]} the headers.
     */
    headers() {
        return this.headerValues;
    }

    /**
     * Gets the rows of the table.
     *
     * @return {Array<string[]>} the rows.
     */
    rows() {
        return this.rowValues;
    }
}
