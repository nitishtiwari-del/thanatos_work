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
 * How a column of help text is laid out, the port of
 * org.apache.commons.cli.help.TextStyle.
 */

import { repeatSpace } from './util.js';
import { NullPointerException } from '../java/errors.js';
import { format } from '../java/formatter.js';

/** The alignments a column can have. */
export const Alignment = {
    LEFT: 'LEFT',
    CENTER: 'CENTER',
    RIGHT: 'RIGHT',
};

/** The largest int, Integer.MAX_VALUE. */
const INT_MAX = 0x7fffffff;

/** The value of an unset maximum width. */
export const UNSET_MAX_WIDTH = INT_MAX;

/**
 * Builds TextStyle instances.
 */
export class Builder {
    /**
     * Constructs a new instance.
     */
    constructor() {
        /** The alignment of the text. */
        this.alignment = Alignment.LEFT;
        /** The padding before the text. */
        this.leftPad = 0;
        /** The indentation of the wrapped lines. */
        this.indent = 0;
        /** Whether the column shrinks when the table is too wide. */
        this.scalable = true;
        /** The smallest width the column may shrink to. */
        this.minWidth = 0;
        /** The width the column wraps at. */
        this.maxWidth = UNSET_MAX_WIDTH;
    }

    /**
     * Creates the new instance.
     * @returns {TextStyle} the new instance
     */
    get() {
        return new TextStyle(this);
    }

    /**
     * Gets the indentation of the wrapped lines.
     * @returns {number} the indent
     */
    getIndent() {
        return this.indent;
    }

    /**
     * Gets the padding before the text.
     * @returns {number} the left pad
     */
    getLeftPad() {
        return this.leftPad;
    }

    /**
     * Gets the width the column wraps at.
     * @returns {number} the maximum width
     */
    getMaxWidth() {
        return this.maxWidth;
    }

    /**
     * Gets the smallest width the column may shrink to.
     * @returns {number} the minimum width
     */
    getMinWidth() {
        return this.minWidth;
    }

    /**
     * Tests whether the column shrinks when the table is too wide.
     * @returns {boolean} whether the column is scalable
     */
    isScalable() {
        return this.scalable;
    }

    /**
     * Sets the alignment of the text.
     * @param {string} alignment the alignment
     * @returns {Builder} this instance
     */
    setAlignment(alignment) {
        this.alignment = alignment;
        return this;
    }

    /**
     * Sets the indentation of the wrapped lines.
     * @param {number} indent the indent
     * @returns {Builder} this instance
     */
    setIndent(indent) {
        this.indent = indent;
        return this;
    }

    /**
     * Sets the padding before the text.
     * @param {number} leftPad the left pad
     * @returns {Builder} this instance
     */
    setLeftPad(leftPad) {
        this.leftPad = leftPad;
        return this;
    }

    /**
     * Sets the width the column wraps at.
     * @param {number} maxWidth the maximum width
     * @returns {Builder} this instance
     */
    setMaxWidth(maxWidth) {
        this.maxWidth = maxWidth;
        return this;
    }

    /**
     * Sets the smallest width the column may shrink to.
     * @param {number} minWidth the minimum width
     * @returns {Builder} this instance
     */
    setMinWidth(minWidth) {
        this.minWidth = minWidth;
        return this;
    }

    /**
     * Sets whether the column shrinks when the table is too wide.
     * @param {boolean} scalable whether the column is scalable
     * @returns {Builder} this instance
     */
    setScalable(scalable) {
        this.scalable = scalable;
        return this;
    }

    /**
     * Copies all the settings of the given style into this builder.
     * @param {TextStyle} style the style to copy
     * @returns {Builder} this instance
     */
    setTextStyle(style) {
        this.alignment = style.alignment;
        this.leftPad = style.leftPad;
        this.indent = style.indent;
        this.scalable = style.scalable;
        this.minWidth = style.minWidth;
        this.maxWidth = style.maxWidth;
        return this;
    }
}

/**
 * Creates a new builder.
 * @returns {Builder} a new builder
 */
export function builder() {
    return new Builder();
}

/**
 * The layout of a column of help text: how it is padded and how it wraps.
 */
export class TextStyle {
    /** The value of an unset maximum width, TextStyle.UNSET_MAX_WIDTH. */
    static UNSET_MAX_WIDTH = UNSET_MAX_WIDTH;

    /**
     * Constructs a new instance from the builder's settings.
     * @param {Builder} builder the builder
     */
    constructor(builder) {
        /** The alignment of the text. */
        this.alignment = builder.alignment;
        /** The padding before the text. */
        this.leftPad = builder.leftPad;
        /** The indentation of the wrapped lines. */
        this.indent = builder.indent;
        /** Whether the column shrinks when the table is too wide. */
        this.scalable = builder.scalable;
        /** The smallest width the column may shrink to. */
        this.minWidth = builder.minWidth;
        /** The width the column wraps at. */
        this.maxWidth = builder.maxWidth;
    }

    /**
     * Gets the alignment of the text.
     * @returns {string} the alignment
     */
    getAlignment() {
        return this.alignment;
    }

    /**
     * Gets the indentation of the wrapped lines.
     * @returns {number} the indent
     */
    getIndent() {
        return this.indent;
    }

    /**
     * Gets the padding before the text.
     * @returns {number} the left pad
     */
    getLeftPad() {
        return this.leftPad;
    }

    /**
     * Gets the width the column wraps at.
     * @returns {number} the maximum width
     */
    getMaxWidth() {
        return this.maxWidth;
    }

    /**
     * Gets the smallest width the column may shrink to.
     * @returns {number} the minimum width
     */
    getMinWidth() {
        return this.minWidth;
    }

    /**
     * Tests whether the column shrinks when the table is too wide.
     * @returns {boolean} whether the column is scalable
     */
    isScalable() {
        return this.scalable;
    }

    /**
     * Pads the text: the indent when the lines are indented, then the text,
     * then the spaces up to the maximum width, the way the alignment asks.
     * @param {boolean} addIndent whether the indentation is added
     * @param {string} text the text
     * @returns {string} the padded text
     */
    pad(addIndent, text) {
        if (text.length >= this.maxWidth) {
            return text;
        }
        // The original switches on the alignment, which throws when it is null.
        if (this.alignment === null || this.alignment === undefined) {
            throw new NullPointerException(null);
        }
        let indentPad;
        let rest;
        if (this.alignment === Alignment.CENTER) {
            let padLen;
            if (this.maxWidth === UNSET_MAX_WIDTH) {
                padLen = addIndent ? this.indent : 0;
            } else {
                padLen = this.maxWidth - text.length;
            }
            const left = Math.trunc(padLen / 2);
            indentPad = repeatSpace(left);
            rest = repeatSpace(padLen - left);
            return indentPad + text + rest;
        }
        if (this.maxWidth === UNSET_MAX_WIDTH) {
            indentPad = addIndent ? repeatSpace(this.indent) : '';
            rest = '';
        } else {
            let restLen = this.maxWidth - text.length;
            if (addIndent && restLen > this.indent) {
                indentPad = repeatSpace(this.indent);
                restLen -= this.indent;
            } else {
                indentPad = '';
            }
            rest = repeatSpace(restLen);
        }
        if (this.alignment === Alignment.LEFT) {
            return indentPad + text + rest;
        }
        return indentPad + rest + text;
    }

    /**
     * The settings of this style, for debugging.
     * @returns {string} the stringified version of this object
     */
    toString() {
        return format('TextStyle{%s, l:%s, i:%s, %s, min:%s, max:%s}', [this.alignment, this.leftPad,
            this.indent, this.scalable, this.minWidth,
            this.maxWidth === UNSET_MAX_WIDTH ? 'unset' : this.maxWidth]);
    }
}

/**
 * The default text style: left aligned, no padding, no indent, scalable.
 * @type {TextStyle}
 */
export const DEFAULT = builder().get();

// The public static constant of the class.
TextStyle.DEFAULT = DEFAULT;
