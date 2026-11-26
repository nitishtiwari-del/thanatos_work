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
 * The appendable the help output writes to: the text and the structure of a help document.
 */

import { format } from '../../../../../internal/java/format.js';

/**
 * Appends the text of the help output, in the structure the appendable adds.
 */
export class HelpAppendable {
  /**
   * Appends a character.
   *
   * @param {string} ch the character
   * @returns {HelpAppendable} this appendable
   */
  append(ch) {
    this.appendText(ch);
    return this;
  }

  /**
   * Appends the text a format string and its arguments give, as the default method does.
   *
   * @param {string} formatString the format string
   * @param {Array} args the arguments
   */
  appendFormat(formatString, args) {
    this.appendText(format(formatString, args));
    return this;
  }

  /**
   * Appends text.
   *
   * @param {string} text the text
   * @returns {HelpAppendable} this appendable
   */
  appendText(text) {
    throw new Error('not implemented');
  }

  /**
   * Appends a header.
   *
   * @param {number} level the level of the header
   * @param {string|null} text the text of the header
   */
  appendHeader(level, text) {
    throw new Error('not implemented');
  }

  /**
   * Appends a list.
   *
   * @param {boolean} ordered whether the list is ordered
   * @param {Array<string>|null} list the entries of the list
   */
  appendList(ordered, list) {
    throw new Error('not implemented');
  }

  /**
   * Appends a paragraph.
   *
   * @param {string|null} paragraph the paragraph
   */
  appendParagraph(paragraph) {
    throw new Error('not implemented');
  }

  /**
   * Appends the paragraph a format string and its arguments give, as the default method does.
   *
   * @param {string} formatString the format string
   * @param {Array} args the arguments
   */
  appendParagraphFormat(formatString, args) {
    this.appendParagraph(format(formatString, args));
  }

  /**
   * Appends a table.
   *
   * @param {Object} table the definition of the table
   */
  appendTable(table) {
    throw new Error('not implemented');
  }

  /**
   * Appends a title.
   *
   * @param {string|null} title the title
   */
  appendTitle(title) {
    throw new Error('not implemented');
  }
}
