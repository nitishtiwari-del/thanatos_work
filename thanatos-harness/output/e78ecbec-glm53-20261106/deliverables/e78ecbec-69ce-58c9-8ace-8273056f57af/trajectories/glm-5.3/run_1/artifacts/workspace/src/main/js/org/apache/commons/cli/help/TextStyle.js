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
 * The style of a column of text: where its text goes in the width it has, the padding it takes and the widths it
 * holds.
 */

import { repeatSpace } from './Util.js';
import { format } from '../../../../../internal/java/format.js';
import { NullPointerException } from '../../../../../internal/java/exceptions.js';

/** The maximum width a style that names none holds. */
export const UNSET_MAX_WIDTH = 2147483647;

/** The alignment of the text of a column. */
export const Alignment = {
  /** The text begins at the left of the column. */
  LEFT: 'LEFT',
  /** The text sits in the middle of the column. */
  CENTER: 'CENTER',
  /** The text ends at the right of the column. */
  RIGHT: 'RIGHT',
};

/**
 * Builds a style of a column of text.
 */
export class Builder {
  #alignment = Alignment.LEFT;
  #leftPad = 0;
  #indent = 0;
  #scalable = true;
  #minWidth = 0;
  #maxWidth = UNSET_MAX_WIDTH;

  /**
   * Creates the style, as the builder holds it.
   *
   * @returns {TextStyle} a new style
   */
  get() {
    return new TextStyle(this);
  }

  /**
   * The alignment the style holds.
   *
   * @returns {string} the alignment
   */
  getAlignment() {
    return this.#alignment;
  }

  /**
   * The indent the style holds.
   *
   * @returns {number} the indent
   */
  getIndent() {
    return this.#indent;
  }

  /**
   * The left padding the style holds.
   *
   * @returns {number} the left padding
   */
  getLeftPad() {
    return this.#leftPad;
  }

  /**
   * The maximum width the style holds.
   *
   * @returns {number} the maximum width
   */
  getMaxWidth() {
    return this.#maxWidth;
  }

  /**
   * The minimum width the style holds.
   *
   * @returns {number} the minimum width
   */
  getMinWidth() {
    return this.#minWidth;
  }

  /**
   * Tests whether the style scales its width to the width the table has.
   *
   * @returns {boolean} whether the style is scalable
   */
  isScalable() {
    return this.#scalable;
  }

  /**
   * The values the builder holds, for the style it builds.
   *
   * @returns {Object} the values of the style
   */
  snapshot() {
    return {
      alignment: this.#alignment,
      leftPad: this.#leftPad,
      indent: this.#indent,
      scalable: this.#scalable,
      minWidth: this.#minWidth,
      maxWidth: this.#maxWidth,
    };
  }

  /**
   * Sets the alignment of the text of the column.
   *
   * @param {string|null} alignment the alignment
   * @returns {Builder} this builder
   */
  setAlignment(alignment) {
    this.#alignment = alignment;
    return this;
  }

  /**
   * Sets the indent of the lines after the first.
   *
   * @param {number} indent the indent
   * @returns {Builder} this builder
   */
  setIndent(indent) {
    this.#indent = indent;
    return this;
  }

  /**
   * Sets the padding of the left of the column.
   *
   * @param {number} leftPad the left padding
   * @returns {Builder} this builder
   */
  setLeftPad(leftPad) {
    this.#leftPad = leftPad;
    return this;
  }

  /**
   * Sets the maximum width of the column.
   *
   * @param {number} maxWidth the maximum width
   * @returns {Builder} this builder
   */
  setMaxWidth(maxWidth) {
    this.#maxWidth = maxWidth;
    return this;
  }

  /**
   * Sets the minimum width of the column.
   *
   * @param {number} minWidth the minimum width
   * @returns {Builder} this builder
   */
  setMinWidth(minWidth) {
    this.#minWidth = minWidth;
    return this;
  }

  /**
   * Sets whether the style scales its width to the width the table has.
   *
   * @param {boolean} scalable whether the style is scalable
   * @returns {Builder} this builder
   */
  setScalable(scalable) {
    this.#scalable = scalable;
    return this;
  }

  /**
   * Sets the values the style holds.
   *
   * @param {TextStyle} style the style to copy the values of
   * @returns {Builder} this builder
   */
  setTextStyle(style) {
    this.#alignment = style.getAlignment();
    this.#leftPad = style.getLeftPad();
    this.#indent = style.getIndent();
    this.#scalable = style.isScalable();
    this.#minWidth = style.getMinWidth();
    this.#maxWidth = style.getMaxWidth();
    return this;
  }
}

/**
 * The style of a column of text.
 */
export class TextStyle {
  #alignment;
  #leftPad;
  #indent;
  #scalable;
  #minWidth;
  #maxWidth;

  /**
   * Constructs the style, with the values a builder holds.
   *
   * @param {Builder} builder the builder of the style
   */
  constructor(builder) {
    const spec = builder instanceof Builder ? builder.snapshot() : builder;
    this.#alignment = spec.alignment;
    this.#leftPad = spec.leftPad;
    this.#indent = spec.indent;
    this.#scalable = spec.scalable;
    this.#minWidth = spec.minWidth;
    this.#maxWidth = spec.maxWidth;
  }

  /**
   * Answers a builder of a style.
   *
   * @returns {Builder} a new builder
   */
  static builder() {
    return new Builder();
  }

  /** The default style: left aligned, scalable, without widths or padding. */
  static get DEFAULT() {
    return DEFAULT;
  }

  /**
   * The alignment of the text of the column.
   *
   * @returns {string} the alignment
   */
  getAlignment() {
    return this.#alignment;
  }

  /**
   * The indent of the lines after the first.
   *
   * @returns {number} the indent
   */
  getIndent() {
    return this.#indent;
  }

  /**
   * The padding of the left of the column.
   *
   * @returns {number} the left padding
   */
  getLeftPad() {
    return this.#leftPad;
  }

  /**
   * The maximum width of the column.
   *
   * @returns {number} the maximum width
   */
  getMaxWidth() {
    return this.#maxWidth;
  }

  /**
   * The minimum width of the column.
   *
   * @returns {number} the minimum width
   */
  getMinWidth() {
    return this.#minWidth;
  }

  /**
   * Tests whether the style scales its width to the width the table has.
   *
   * @returns {boolean} whether the style is scalable
   */
  isScalable() {
    return this.#scalable;
  }

  /**
   * Answers the text of the column, padded to the width the style holds.
   *
   * @param {boolean} addIndent whether the indent is added
   * @param {string} text the text
   * @returns {string} the padded text
   */
  pad(addIndent, text) {
    if (this.#alignment === null || this.#alignment === undefined) {
      // the runtime's switch on a null value raises the error, without a message
      throw new NullPointerException(null);
    }
    if (text.length >= this.#maxWidth) {
      return text;
    }
    let indentPad;
    let rest;
    const sb = [];
    switch (this.#alignment) {
      case Alignment.CENTER: {
        let padLen;
        if (this.#maxWidth === UNSET_MAX_WIDTH) {
          padLen = addIndent ? this.#indent : 0;
        } else {
          padLen = this.#maxWidth - text.length;
        }
        const left = Math.trunc(padLen / 2);
        indentPad = repeatSpace(left);
        rest = repeatSpace(padLen - left);
        sb.push(indentPad, text, rest);
        break;
      }
      case Alignment.LEFT:
      case Alignment.RIGHT:
      default: {
        if (this.#maxWidth === UNSET_MAX_WIDTH) {
          indentPad = addIndent ? repeatSpace(this.#indent) : '';
          rest = '';
        } else {
          let restLen = this.#maxWidth - text.length;
          if (addIndent && restLen > this.#indent) {
            indentPad = repeatSpace(this.#indent);
            restLen -= this.#indent;
          } else {
            indentPad = '';
          }
          rest = repeatSpace(restLen);
        }
        if (this.#alignment === Alignment.LEFT) {
          sb.push(indentPad, text, rest);
        } else {
          sb.push(indentPad, rest, text);
        }
        break;
      }
    }
    return sb.join('');
  }

  /**
   * The text the style prints, as the original's {@code toString} does.
   *
   * @returns {string} the text
   */
  toString() {
    return format('TextStyle{%s, l:%s, i:%s, %s, min:%s, max:%s}', [this.#alignment, this.#leftPad,
      this.#indent, this.#scalable, this.#minWidth,
      this.#maxWidth === UNSET_MAX_WIDTH ? 'unset' : this.#maxWidth]);
  }
}

const DEFAULT = new TextStyle({ alignment: Alignment.LEFT, leftPad: 0, indent: 0, scalable: true, minWidth: 0,
  maxWidth: UNSET_MAX_WIDTH });
