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
 * A Function that builds a TableDefinition of every property of the options:
 * the port of the example WeirdOptionFormat. The original reads the columns
 * with the StringUtils.defaultIfEmpty of commons-lang3, which the port spells
 * out: the value, or the default when the value has no characters.
 */

import { tableDefinition, textStyleBuilder } from '../../../main/js/index.js';

/**
 * The default the original's StringUtils.defaultIfEmpty returns.
 * @param {?string} value the value
 * @param {string} defaultValue the default
 * @returns {string} the value, or the default when the value is empty
 */
function defaultIfEmpty(value, defaultValue) {
    if (value !== null && value !== undefined && value.length !== 0) {
        return value;
    }
    return defaultValue;
}

/**
 * Builds a table of the options with a column for each of their properties.
 */
export class WeirdOptionFormat {
    /** The headers of the columns. */
    #headers = ['Opt', 'Since', 'Required', 'LongOpt', 'Deprecated', 'Arg Name', 'Type', 'Description'];

    /** The styles of the columns. */
    #styles;

    /**
     * Constructs the format with the column styles.
     */
    constructor() {
        this.#styles = [];
        const builder = textStyleBuilder();
        this.#styles.push(builder.setLeftPad(1).setIndent(3).get());
        this.#styles.push(builder.setLeftPad(5).get());
        this.#styles.push(builder.get());
        this.#styles.push(builder.get());
        this.#styles.push(builder.get());
        this.#styles.push(builder.get());
        this.#styles.push(builder.get());
        this.#styles.push(builder.get());
    }

    /**
     * Builds the table of the options.
     * @param {Iterable} options the options
     * @returns {Object} the table definition
     */
    apply(options) {
        const rows = [];
        for (const option of options) {
            const row = [];
            row.push(option.getOpt());
            row.push(defaultIfEmpty(option.getSince(), '--'));
            row.push(option.isRequired() ? 'T' : 'F');
            row.push(option.getLongOpt());
            row.push(option.isDeprecated() ? 'T' : 'F');
            row.push(option.hasArg() ? option.getArgName() : '--');
            row.push(option.getType() === null || option.getType() === undefined
                ? '--'
                : option.getValue().toString());
            row.push(option.getDescription());
            rows.push(row);
        }
        return tableDefinition('', this.#styles, this.#headers, rows);
    }
}
