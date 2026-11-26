"use strict";

const { cellLen } = require("./cells");
const { Text } = require("./text");
const { Padding, measure, measureRenderables, renderLines, unpackPadding } = require("./render");
const { ROUNDED } = require("./box");

/**
 * Align a title or subtitle within a width, padding with the border character.
 *
 * @param {Text} text The title text.
 * @param {number} width The available width.
 * @param {string} align One of `left`, `center` or `right`.
 * @param {string} character The padding character.
 * @returns {Text} The aligned text.
 */
function alignText(text, width, align, character) {
  const result = text.copy();
  result.truncate(width);
  const excessSpace = width - cellLen(result.plain);
  if (excessSpace) {
    if (align === "left") result.plain = result.plain + character.repeat(excessSpace);
    else if (align === "center") {
      const left = Math.floor(excessSpace / 2);
      result.plain = character.repeat(left) + result.plain + character.repeat(excessSpace - left);
    } else {
      result.plain = character.repeat(excessSpace) + result.plain;
    }
  }
  return result;
}

/** A port of rich's `Panel`, including rich-click's title padding option. */
class Panel {
  /**
   * @param {object} renderable The renderable to draw a border around.
   * @param {object} [options] Panel options matching rich's `Panel`.
   */
  constructor(renderable, options = {}) {
    this.renderable = renderable;
    this.box = options.box ?? ROUNDED;
    this.title = options.title ?? null;
    this.titleAlign = options.titleAlign ?? "center";
    this.subtitle = options.subtitle ?? null;
    this.subtitleAlign = options.subtitleAlign ?? "center";
    this.expand = options.expand ?? true;
    this.padding = options.padding ?? [0, 1];
    this.width = options.width ?? null;
    this.titlePadding = options.titlePadding ?? 1;
  }

  /** @returns {Text|null} The padded title text. */
  get titleText() {
    if (!this.title) return null;
    const titleText = typeof this.title === "string" ? new Text(this.title) : this.title.copy();
    titleText.end = "";
    titleText.plain = titleText.plain.replace(/\n/g, " ");
    titleText.noWrap = true;
    titleText.expandTabs();
    if (this.titlePadding === 0) return titleText;
    titleText.pad(this.titlePadding);
    return titleText;
  }

  /** @returns {string[]} The rendered panel lines. */
  renderLines(options) {
    const padding = unpackPadding(this.padding);
    const renderable = padding.some((value) => value) ? new Padding(this.renderable, padding) : this.renderable;
    let width = this.width === null ? options.maxWidth : Math.min(options.maxWidth, this.width);
    const titleText = this.titleText;
    let childWidth = this.expand
      ? width - 2
      : measure(renderable, { ...options, maxWidth: width - 2 }).maximum;
    if (titleText !== null) {
      childWidth = Math.min(options.maxWidth - 2, Math.max(childWidth, cellLen(titleText.plain) + 2));
    }
    width = childWidth + 2;
    const childOptions = { ...options, maxWidth: childWidth };
    const lines = renderLines(renderable, childOptions, true);
    const output = [];
    if (titleText === null || width <= 4) {
      output.push(this.box.getTop([width - 2]));
    } else {
      const aligned = alignText(titleText, width - 4, this.titleAlign, this.box.top);
      const titleLines = aligned.renderLines({ ...childOptions, maxWidth: width - 4 });
      output.push(this.box.topLeft + this.box.top + (titleLines[0] ?? "") + this.box.top + this.box.topRight);
    }
    for (const line of lines) output.push(this.box.midLeft + line + this.box.midRight);
    const subtitleText = this.subtitle ? new Text(String(this.subtitle)) : null;
    if (subtitleText === null || width <= 4) {
      output.push(this.box.getBottom([width - 2]));
    } else {
      const aligned = alignText(subtitleText, width - 4, this.subtitleAlign, this.box.bottom);
      output.push(this.box.bottomLeft + this.box.bottom + aligned.plain + this.box.bottom + this.box.bottomRight);
    }
    return output;
  }

  /** @returns {{minimum: number, maximum: number}} The panel measurement. */
  measure(options) {
    const titleText = this.titleText;
    const [, right, , left] = unpackPadding(this.padding);
    const padding = left + right;
    const renderables = titleText ? [this.renderable, titleText] : [this.renderable];
    let width;
    if (this.width === null) {
      width =
        measureRenderables(renderables, { ...options, maxWidth: options.maxWidth - padding - 2 }).maximum +
        padding +
        2;
    } else {
      width = this.width;
    }
    return { minimum: width, maximum: width };
  }
}

module.exports = { Panel, alignText };
