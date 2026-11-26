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
 * The help formatter of the help package: it writes the options in a table with a column for the names, one for the
 * version they are deprecated since and one for their descriptions.
 */

import { AbstractHelpFormatter, Builder as AbstractBuilder } from './AbstractHelpFormatter.js';
import { Builder as TextStyleBuilder, Alignment } from './TextStyle.js';
import { from as tableDefinitionFrom } from './TableDefinition.js';
import { OptionFormatter } from './OptionFormatter.js';
import { Option } from '../Option.js';

/** The width the table of the options takes. */
export const DEFAULT_WIDTH = 74;
/** The padding of the left of the table. */
export const DEFAULT_LEFT_PAD = 1;
/** The spacing between the columns of the table. */
export const DEFAULT_COLUMN_SPACING = 5;

/**
 * Builds the help formatter.
 */
export class Builder extends AbstractBuilder {
  #showSince = true;

  /**
   * Tests whether the version an option is deprecated since is written.
   *
   * @returns {boolean} whether the version is written
   */
  isShowSince() {
    return this.#showSince;
  }

  /**
   * Creates the formatter, as the deprecated terminal of the builder does.
   *
   * @returns {HelpFormatter} a new formatter
   */
  build() {
    return this.get();
  }

  /**
   * Creates the formatter.
   *
   * @returns {HelpFormatter} a new formatter
   */
  get() {
    return new HelpFormatter(this);
  }

  /**
   * Sets whether the version an option is deprecated since is written.
   *
   * @param {boolean} showSince whether the version is written
   * @returns {Builder} this builder
   */
  setShowSince(showSince) {
    this.#showSince = showSince;
    return this;
  }
}

/**
 * The help formatter of the help package.
 */
export class HelpFormatter extends AbstractHelpFormatter {
  #showSince;

  /**
   * Constructs the formatter with the values a builder holds.
   *
   * @param {Builder} builder the builder of the formatter
   */
  constructor(builder) {
    super(builder);
    this.#showSince = builder instanceof Builder ? builder.isShowSince() : builder.showSince;
  }

  /**
   * Answers a builder of the formatter.
   *
   * @returns {Builder} a new builder
   */
  static builder() {
    return new Builder();
  }

  /**
   * Answers the definition of the table of the options.
   *
   * @param {Iterable<Option>} options the options
   * @returns {Object} the definition of the table
   */
  getTableDefinition(options) {
    const builder = new TextStyleBuilder().setAlignment(Alignment.LEFT).setIndent(DEFAULT_LEFT_PAD)
      .setScalable(false);
    const styles = [];
    styles.push(builder.get());
    builder.setScalable(true).setLeftPad(DEFAULT_COLUMN_SPACING);
    if (this.#showSince) {
      builder.setAlignment(Alignment.CENTER);
      styles.push(builder.get());
    }
    builder.setAlignment(Alignment.LEFT);
    styles.push(builder.get());
    const rows = [];
    const sb = [];
    for (const option of options) {
      const row = [];
      const formatter = this.getOptionFormatBuilder().build(option);
      sb.length = 0;
      sb.push(formatter.getBothOpt());
      if (option.hasArg()) {
        sb.push(' ', formatter.getArgName());
      }
      row.push(sb.join(''));
      if (this.#showSince) {
        row.push(formatter.getSince());
      }
      row.push(formatter.getDescription());
      rows.push(row);
    }
    return tableDefinitionFrom('', styles, this.#showSince ? ['Options', 'Since', 'Description']
      : ['Options', 'Description'], rows);
  }
}
