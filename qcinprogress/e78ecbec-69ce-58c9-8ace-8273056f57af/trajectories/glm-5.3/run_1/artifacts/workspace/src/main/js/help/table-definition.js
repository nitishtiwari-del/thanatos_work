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
 * The definition of a table of help text, the port of
 * org.apache.commons.cli.help.TableDefinition.
 */

/**
 * Creates a table definition of a caption, the styles of its columns, the
 * headers of its columns and its rows.
 * @param {?string} caption the caption of the table
 * @param {TextStyle[]} columnStyle the styles of the columns
 * @param {string[]} headers the headers of the columns
 * @param {string[][]} rows the rows of the table
 * @returns {Object} the table definition
 */
export function from(caption, columnStyle, headers, rows) {
    return {
        /** The caption of the table. */
        caption() {
            return caption;
        },
        /** The styles of the columns. */
        columnTextStyles() {
            return columnStyle;
        },
        /** The headers of the columns. */
        headers() {
            return headers;
        },
        /** The rows of the table. */
        rows() {
            return rows;
        },
    };
}
