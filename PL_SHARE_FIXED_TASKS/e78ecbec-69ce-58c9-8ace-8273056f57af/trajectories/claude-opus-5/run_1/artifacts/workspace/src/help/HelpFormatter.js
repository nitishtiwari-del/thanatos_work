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
 * The standard help formatter, which lays the options out in a table of their names, the version they were added in
 * and their description.
 *
 * @module
 */

import { AbstractHelpFormatter, Builder as AbstractBuilder } from './AbstractHelpFormatter.js';
import { Alignment, TextStyle } from './TextStyle.js';
import { TableDefinition } from './TableDefinition.js';

/** The default width of a line. */
export const DEFAULT_WIDTH = 74;

/** The default padding at the left of a line. */
export const DEFAULT_LEFT_PAD = 1;

/** The default spacing between the columns of the table. */
export const DEFAULT_COLUMN_SPACING = 5;

/**
 * Builds {@code HelpFormatter} instances.
 */
export class Builder extends AbstractBuilder {
    /** Constructs a builder with the default values. */
    constructor() {
        super();
        this.showSince = true;
    }

    /**
     * Builds the formatter.
     *
     * @return {HelpFormatter} the formatter.
     */
    get() {
        return new HelpFormatter(this);
    }

    /**
     * Sets whether the table has a column for the version an option was added in.
     *
     * @param {boolean} showSince whether to show the version.
     * @return {Builder} this.
     */
    setShowSince(showSince) {
        this.showSince = showSince;
        return this;
    }
}

/**
 * The standard help formatter.
 */
export class HelpFormatter extends AbstractHelpFormatter {
    /**
     * Constructs a formatter from a builder.
     *
     * @param {Builder} builder the builder.
     */
    constructor(builder) {
        super(builder);
        this.showSince = builder.showSince;
    }

    /**
     * Creates a builder.
     *
     * @return {Builder} a new builder.
     */
    static builder() {
        return new Builder();
    }

    /**
     * Gets the table that lays out a list of options.
     *
     * @param {Array<import('../cli/Option.js').Option>} options the options.
     * @return {TableDefinition} the table.
     */
    getTableDefinition(options) {
        const builder = TextStyle.builder()
            .setAlignment(Alignment.LEFT)
            .setIndent(DEFAULT_LEFT_PAD)
            .setScalable(false);
        const styles = [builder.get()];
        builder.setScalable(true).setLeftPad(DEFAULT_COLUMN_SPACING);
        if (this.showSince) {
            builder.setAlignment(Alignment.CENTER);
            styles.push(builder.get());
        }
        builder.setAlignment(Alignment.LEFT);
        styles.push(builder.get());
        const rows = [];
        options.forEach(option => {
            const row = [];
            const formatter = this.getOptionFormatBuilder().build(option);
            let sb = formatter.getBothOpt();
            if (option.hasArg()) {
                sb += ` ${formatter.getArgName()}`;
            }
            row.push(sb);
            if (this.showSince) {
                row.push(formatter.getSince());
            }
            row.push(formatter.getDescription());
            rows.push(row);
        });
        return TableDefinition.from('', styles,
            this.showSince ? ['Options', 'Since', 'Description'] : ['Options', 'Description'], rows);
    }
}
