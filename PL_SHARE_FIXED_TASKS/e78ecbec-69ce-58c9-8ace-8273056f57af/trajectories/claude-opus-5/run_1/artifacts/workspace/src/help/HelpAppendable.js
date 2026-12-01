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
 * Defines the methods to write the parts of a help page. The Java interface declares the methods that write a header,
 * a list, a paragraph, a table and a title, and carries the two that format their text itself.
 *
 * @module
 */

import { format } from '../java/format.js';

/**
 * An appendable that writes the parts of a help page.
 *
 * <p>
 * A subclass writes the text: it implements {@code append(text, start, end)}, which the two methods here call, and
 * the {@code appendHeader(level, text)}, {@code appendList(ordered, list)}, {@code appendParagraph(paragraph)},
 * {@code appendTable(table)} and {@code appendTitle(title)} of the Java interface.
 * </p>
 */
export class HelpAppendable {
    /**
     * Appends a formatted string to the output.
     *
     * @param {?string} formatString the format string.
     * @param {Array<*>} args the arguments of the format.
     */
    appendFormat(formatString, args) {
        this.append(format(formatString, args));
    }

    /**
     * Appends a paragraph of formatted text to the output.
     *
     * @param {?string} formatString the format string.
     * @param {Array<*>} args the arguments of the format.
     */
    appendParagraphFormat(formatString, args) {
        this.appendParagraph(format(formatString, args));
    }
}
