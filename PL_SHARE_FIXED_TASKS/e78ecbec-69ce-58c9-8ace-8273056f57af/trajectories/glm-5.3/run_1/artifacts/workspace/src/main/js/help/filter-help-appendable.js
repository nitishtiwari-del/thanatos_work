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
 * The HelpAppendable that delegates every append to another appendable, the
 * port of org.apache.commons.cli.help.FilterHelpAppendable.
 */

import { appendFormat, appendParagraphFormat } from './help-appendable.js';

/**
 * An appendable that appends to the appendable it is given.
 */
export class FilterHelpAppendable {
    /**
     * @param {Object} output the appendable the text goes to
     */
    constructor(output) {
        /** The appendable the text goes to. */
        this.output = output;
    }

    /**
     * Appends the character, the text, or the part of the text between start
     * and end to the output: the three append overloads of the original.
     * @param {string} text the character or the text
     * @param {number} [start] the first index of the part to append
     * @param {number} [end] the index after the last index of the part
     * @returns {FilterHelpAppendable} this instance
     */
    append(text, start, end) {
        if (start === undefined) {
            this.output.append(text);
        } else {
            this.output.append(text, start, end);
        }
        return this;
    }

    /**
     * Appends the format of the arguments, the way the original's default
     * method does.
     * @param {string} formatSpec the format string
     * @param {Array} args the arguments
     * @returns {FilterHelpAppendable} this instance
     */
    appendFormat(formatSpec, args) {
        appendFormat(this, formatSpec, args);
        return this;
    }

    /**
     * Appends the format of the arguments as a paragraph, the way the
     * original's default method does.
     * @param {string} formatSpec the format string
     * @param {Array} args the arguments
     * @returns {FilterHelpAppendable} this instance
     */
    appendParagraphFormat(formatSpec, args) {
        appendParagraphFormat(this, formatSpec, args);
        return this;
    }
}
