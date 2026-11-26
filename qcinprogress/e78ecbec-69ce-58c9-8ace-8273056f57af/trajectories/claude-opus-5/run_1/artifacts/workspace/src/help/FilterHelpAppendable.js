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
 * A {@link HelpAppendable} that passes what it writes on to another appendable.
 *
 * @module
 */

import { HelpAppendable } from './HelpAppendable.js';

/**
 * A help appendable that writes to another appendable.
 */
export class FilterHelpAppendable extends HelpAppendable {
    /**
     * Constructs an appendable over an output.
     *
     * @param {{append: function(?string, number=, number=): *}} output the output to write to.
     */
    constructor(output) {
        super();
        this.output = output;
    }

    /**
     * Appends text, or a part of it, to the output.
     *
     * @param {?string} text the text to append.
     * @param {number} [start] the index of the first character to append.
     * @param {number} [end] the index after the last character to append.
     * @return {FilterHelpAppendable} this.
     */
    append(text, start, end) {
        this.output.append(text, start, end);
        return this;
    }
}
