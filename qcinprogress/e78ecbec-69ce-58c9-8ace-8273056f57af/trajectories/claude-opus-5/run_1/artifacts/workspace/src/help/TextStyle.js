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
 * Contains the text style parameters: the alignment, the padding, the indent and the width a column of text is laid
 * out with.
 *
 * @module
 */

import { nullPointer } from '../java/errors.js';
import { format } from '../java/format.js';
import { repeatSpace } from './Util.js';

/**
 * The alignment possibilities, the values of {@code TextStyle.Alignment}.
 *
 * @enum {string}
 */
export const Alignment = {
    /** Aligns the text to the left. */
    LEFT: 'LEFT',
    /** Centres the text. */
    CENTER: 'CENTER',
    /** Aligns the text to the right. */
    RIGHT: 'RIGHT',
};

/** The value of an unset maximum width, which is the largest int. */
export const UNSET_MAX_WIDTH = 2147483647;

/**
 * Builds {@code TextStyle} instances.
 */
export class Builder {
    /** Constructs a new instance with the default values. */
    constructor() {
        this.alignment = Alignment.LEFT;
        this.leftPad = 0;
        this.indent = 0;
        this.scalable = true;
        this.minWidth = 0;
        this.maxWidth = UNSET_MAX_WIDTH;
    }

    /**
     * Builds the style.
     *
     * @return {TextStyle} the style.
     */
    get() {
        return new TextStyle(this);
    }

    /**
     * Gets the indent.
     *
     * @return {number} the indent.
     */
    getIndent() {
        return this.indent;
    }

    /**
     * Gets the left padding.
     *
     * @return {number} the left padding.
     */
    getLeftPad() {
        return this.leftPad;
    }

    /**
     * Gets the maximum width.
     *
     * @return {number} the maximum width.
     */
    getMaxWidth() {
        return this.maxWidth;
    }

    /**
     * Gets the minimum width.
     *
     * @return {number} the minimum width.
     */
    getMinWidth() {
        return this.minWidth;
    }

    /**
     * Tests whether the width may be scaled.
     *
     * @return {boolean} whether the width may be scaled.
     */
    isScalable() {
        return this.scalable;
    }

    /**
     * Sets the alignment.
     *
     * @param {?string} alignment the alignment.
     * @return {Builder} this.
     */
    setAlignment(alignment) {
        this.alignment = alignment;
        return this;
    }

    /**
     * Sets the indent.
     *
     * @param {number} indent the indent.
     * @return {Builder} this.
     */
    setIndent(indent) {
        this.indent = indent;
        return this;
    }

    /**
     * Sets the left padding.
     *
     * @param {number} leftPad the left padding.
     * @return {Builder} this.
     */
    setLeftPad(leftPad) {
        this.leftPad = leftPad;
        return this;
    }

    /**
     * Sets the maximum width.
     *
     * @param {number} maxWidth the maximum width.
     * @return {Builder} this.
     */
    setMaxWidth(maxWidth) {
        this.maxWidth = maxWidth;
        return this;
    }

    /**
     * Sets the minimum width.
     *
     * @param {number} minWidth the minimum width.
     * @return {Builder} this.
     */
    setMinWidth(minWidth) {
        this.minWidth = minWidth;
        return this;
    }

    /**
     * Sets whether the width may be scaled.
     *
     * @param {boolean} scalable whether the width may be scaled.
     * @return {Builder} this.
     */
    setScalable(scalable) {
        this.scalable = scalable;
        return this;
    }

    /**
     * Copies the values of a style into this builder.
     *
     * @param {TextStyle} style the style to copy.
     * @return {Builder} this.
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
 * The text style of a column of text.
 */
export class TextStyle {
    /**
     * Constructs a style from a builder.
     *
     * @param {Builder} builder the builder.
     */
    constructor(builder) {
        this.alignment = builder.alignment;
        this.leftPad = builder.leftPad;
        this.indent = builder.indent;
        this.scalable = builder.scalable;
        this.minWidth = builder.minWidth;
        this.maxWidth = builder.maxWidth;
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
     * Gets the alignment.
     *
     * @return {?string} the alignment.
     */
    getAlignment() {
        return this.alignment;
    }

    /**
     * Gets the indent.
     *
     * @return {number} the indent.
     */
    getIndent() {
        return this.indent;
    }

    /**
     * Gets the left padding.
     *
     * @return {number} the left padding.
     */
    getLeftPad() {
        return this.leftPad;
    }

    /**
     * Gets the maximum width.
     *
     * @return {number} the maximum width.
     */
    getMaxWidth() {
        return this.maxWidth;
    }

    /**
     * Gets the minimum width.
     *
     * @return {number} the minimum width.
     */
    getMinWidth() {
        return this.minWidth;
    }

    /**
     * Tests whether the width may be scaled.
     *
     * @return {boolean} whether the width may be scaled.
     */
    isScalable() {
        return this.scalable;
    }

    /**
     * Pads the text to the maximum width, aligning it as this style says.
     *
     * @param {boolean} addIndent whether to add the indent.
     * @param {string} text the text to pad.
     * @return {string} the padded text.
     */
    pad(addIndent, text) {
        if (text.length >= this.maxWidth) {
            return text;
        }
        let indentPad;
        let rest;
        if (this.alignment === Alignment.CENTER) {
            const padLen = this.maxWidth === UNSET_MAX_WIDTH ? addIndent ? this.indent : 0
                : this.maxWidth - text.length;
            const left = Math.trunc(padLen / 2);
            indentPad = repeatSpace(left);
            rest = repeatSpace(padLen - left);
            return `${indentPad}${text}${rest}`;
        }
        if (this.alignment !== Alignment.LEFT && this.alignment !== Alignment.RIGHT) {
            // Switching on a null alignment is what the Java code does, and the runtime raises for it.
            nullPointer();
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
        return this.alignment === Alignment.LEFT ? `${indentPad}${text}${rest}` : `${indentPad}${rest}${text}`;
    }

    /**
     * Prints the values of this style.
     *
     * @return {string} the printed style.
     */
    toString() {
        return format('TextStyle{%s, l:%s, i:%s, %s, min:%s, max:%s}', [
            this.alignment,
            String(this.leftPad),
            String(this.indent),
            this.scalable ? 'true' : 'false',
            String(this.minWidth),
            this.maxWidth === UNSET_MAX_WIDTH ? 'unset' : String(this.maxWidth),
        ]);
    }
}

/** The default style. */
export const DEFAULT = TextStyle.builder().get();
