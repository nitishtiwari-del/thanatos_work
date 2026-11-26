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
 * An appendable that writes the text to the output it filters, without the structure the help output adds.
 */

import { subSequence } from '../../../../../internal/java/chars.js';
import { HelpAppendable } from './HelpAppendable.js';

/**
 * An appendable that writes to an output.
 */
export class FilterHelpAppendable extends HelpAppendable {
  #output;

  /**
   * Constructs an appendable that writes to the output.
   *
   * @param {Object} output the output, with an {@code append} method
   */
  constructor(output) {
    super();
    this.#output = output;
  }

  /**
   * Appends a character.
   *
   * @param {string} ch the character
   * @returns {FilterHelpAppendable} this appendable
   */
  append(ch) {
    this.#output.append(ch);
    return this;
  }

  /**
   * Appends text.
   *
   * @param {string} text the text
   * @returns {FilterHelpAppendable} this appendable
   */
  appendText(text) {
    this.#output.append(`${text}`);
    return this;
  }

  /**
   * Appends a part of the text.
   *
   * @param {string} text the text
   * @param {number} start the index the part begins at
   * @param {number} end the index the part ends at
   * @returns {FilterHelpAppendable} this appendable
   */
  appendPart(text, start, end) {
    this.#output.append(subSequence(text, start, end));
    return this;
  }
}
