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
 * The help formatter of the help package, the port of
 * org.apache.commons.cli.help.HelpFormatter: the table of the options with an
 * optional column for the version they were added in.
 */

import { AbstractHelpFormatter, Builder as AbstractBuilder } from './abstract-help-formatter.js';
import { builder as textStyleBuilder, Alignment } from './text-style.js';
import { from as tableFrom } from './table-definition.js';

/** The width the help text wraps at by default. */
export const DEFAULT_WIDTH = 74;

/** The padding before the text by default. */
export const DEFAULT_LEFT_PAD = 1;

/** The spacing between the columns. */
export const DEFAULT_COLUMN_SPACING = 5;

/**
 * Creates a new builder.
 * @returns {Builder} a new builder
 */
export function builder() {
    return new Builder();
}

/**
 * Builds HelpFormatter instances.
 */
export class Builder extends AbstractBuilder {
    /**
     * Constructs a new builder.
     */
    constructor() {
        super();
        /** Whether the version column is shown. */
        this.showSince = true;
    }

    /**
     * Creates the new instance.
     * @returns {HelpFormatter} the new instance
     */
    get() {
        return new HelpFormatter(this);
    }

    /**
     * Sets whether the version column is shown.
     * @param {boolean} showSince whether the version column is shown
     * @returns {Builder} this instance
     */
    setShowSince(showSince) {
        this.showSince = showSince;
        return this;
    }
}

/**
 * The help formatter of the help package.
 */
export class HelpFormatter extends AbstractHelpFormatter {
    /**
     * Constructs a new formatter from the builder's settings.
     * @param {Builder} builder the builder
     */
    constructor(builder) {
        super(builder);
        /** Whether the version column is shown. */
        this.showSince = builder.showSince;
    }

    /**
     * Gets the table of the options: their names, the version they were added
     * in when shown, and their description.
     * @param {Object[]} options the options
     * @returns {Object} the table definition
     */
    getTableDefinition(options) {
        // set up the base TextStyle for the columns configured for the Option opt and arg values.
        const builder = textStyleBuilder().setAlignment(Alignment.LEFT).setIndent(DEFAULT_LEFT_PAD).setScalable(false);
        const styles = [];
        styles.push(builder.get());
        // set up showSince column
        builder.setScalable(true).setLeftPad(DEFAULT_COLUMN_SPACING);
        if (this.showSince) {
            builder.setAlignment(Alignment.CENTER);
            styles.push(builder.get());
        }
        // set up the description column.
        builder.setAlignment(Alignment.LEFT);
        styles.push(builder.get());
        // setup the rows for the table.
        const rows = [];
        for (const option of options) {
            const row = [];
            // create an option formatter to correctly format the parts of the option
            const formatter = this.getOptionFormatBuilder().build(option);
            let sb = '';
            // append the opt values.
            sb += formatter.getBothOpt();
            // append the arg name if it exists.
            if (option.hasArg()) {
                sb += ` ${formatter.getArgName()}`;
            }
            row.push(sb);
            // append the "since" value if desired.
            if (this.showSince) {
                row.push(formatter.getSince());
            }
            // add the option description
            row.push(formatter.getDescription());
            rows.push(row);
        }
        // return the TableDefinition with the proper column headers.
        return tableFrom('', styles, this.showSince ? ['Options', 'Since', 'Description'] : ['Options', 'Description'], rows);
    }
}
