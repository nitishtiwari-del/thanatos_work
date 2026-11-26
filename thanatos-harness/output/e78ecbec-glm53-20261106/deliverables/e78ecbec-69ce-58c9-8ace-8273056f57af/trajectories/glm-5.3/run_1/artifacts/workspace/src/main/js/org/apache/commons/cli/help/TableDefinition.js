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
 * The definition of a table of text: its caption, the styles of its columns, their headers and their rows.
 */

/**
 * Answers the definition of a table, from its parts.
 *
 * @param {string|null} caption the caption, which may be {@code null}
 * @param {Array<TextStyle>} columnStyles the styles of the columns
 * @param {Array<string>} headers the headers of the columns
 * @param {Array<Array<string>>} rows the rows of the table
 * @returns {Object} the definition, with the members {@code caption}, {@code columnTextStyles},
 *          {@code headers} and {@code rows}
 */
export function from(caption, columnStyles, headers, rows) {
  return {
    caption,
    columnTextStyles: columnStyles,
    headers,
    rows,
  };
}
