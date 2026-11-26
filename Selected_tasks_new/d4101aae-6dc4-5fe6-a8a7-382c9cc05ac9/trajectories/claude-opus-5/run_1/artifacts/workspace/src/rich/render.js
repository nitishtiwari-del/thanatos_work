"use strict";

const { cellLen, setCellSize } = require("./cells");
const { Text } = require("./text");

/**
 * Crop or pad a rendered line to an exact cell width.
 *
 * @param {string} line The line.
 * @param {number} width Target width in cells.
 * @param {boolean} pad Pad short lines with spaces.
 * @returns {string} The adjusted line.
 */
function adjustLineLength(line, width, pad) {
  const length = cellLen(line);
  if (length < width) return pad ? line + " ".repeat(width - length) : line;
  if (length > width) return setCellSize(line, width);
  return line;
}

/**
 * Unpack CSS-style padding into `[top, right, bottom, left]`.
 *
 * @param {number|number[]} pad The padding specification.
 * @returns {number[]} The four padding values.
 */
function unpackPadding(pad) {
  if (typeof pad === "number") return [pad, pad, pad, pad];
  if (pad.length === 1) return [pad[0], pad[0], pad[0], pad[0]];
  if (pad.length === 2) return [pad[0], pad[1], pad[0], pad[1]];
  if (pad.length === 4) return [pad[0], pad[1], pad[2], pad[3]];
  throw new Error(`1, 2 or 4 integers required for padding; ${pad.length} given`);
}

/**
 * Render any renderable into display lines.
 *
 * @param {object} renderable A `Text` or other renderable object.
 * @param {{maxWidth: number, justify?: string|null, overflow?: string|null, noWrap?: boolean|null}} options
 *   Render options.
 * @param {boolean} [pad] Pad lines to the full width.
 * @returns {string[]} The rendered lines.
 */
function renderLines(renderable, options, pad = true) {
  const lines = renderable.renderLines(options);
  return lines.map((line) => adjustLineLength(line, options.maxWidth, pad));
}

/**
 * Measure a renderable.
 *
 * @param {object} renderable The renderable to measure.
 * @param {{maxWidth: number}} options Render options.
 * @returns {{minimum: number, maximum: number}} The measurement.
 */
function measure(renderable, options) {
  const maxWidth = options.maxWidth;
  if (maxWidth < 1) return { minimum: 0, maximum: 0 };
  const result = renderable.measure(options);
  const normalized = normalizeMeasurement(result);
  const clamped = { minimum: Math.min(normalized.minimum, maxWidth), maximum: Math.min(normalized.maximum, maxWidth) };
  if (clamped.maximum < 1) return { minimum: 0, maximum: 0 };
  return normalizeMeasurement(clamped);
}

/** Normalize a measurement so `0 <= minimum <= maximum`. */
function normalizeMeasurement({ minimum, maximum }) {
  const lower = Math.min(Math.max(0, minimum), maximum);
  return { minimum: Math.max(0, lower), maximum: Math.max(0, Math.max(lower, maximum)) };
}

/** A renderable that adds space around another renderable. */
class Padding {
  /**
   * @param {object} renderable The renderable to pad.
   * @param {number|number[]} [pad] CSS-style padding.
   * @param {{expand?: boolean}} [options] Expand to the available width.
   */
  constructor(renderable, pad = [0, 0, 0, 0], options = {}) {
    this.renderable = renderable;
    [this.top, this.right, this.bottom, this.left] = unpackPadding(pad);
    this.expand = options.expand ?? true;
  }

  /** @returns {string[]} The padded lines. */
  renderLines(options) {
    const width = this.expand
      ? options.maxWidth
      : Math.min(measure(this.renderable, options).maximum + this.left + this.right, options.maxWidth);
    const childOptions = { ...options, maxWidth: width - this.left - this.right };
    const lines = renderLines(this.renderable, childOptions, true);
    const output = [];
    const blank = " ".repeat(Math.max(0, width));
    for (let i = 0; i < this.top; i++) output.push(blank);
    const leftPad = " ".repeat(Math.max(0, this.left));
    const rightPad = " ".repeat(Math.max(0, this.right));
    for (const line of lines) output.push(leftPad + line + rightPad);
    for (let i = 0; i < this.bottom; i++) output.push(blank);
    return output;
  }

  /** @returns {{minimum: number, maximum: number}} The measurement. */
  measure(options) {
    const maxWidth = options.maxWidth;
    const extraWidth = this.left + this.right;
    if (maxWidth - extraWidth < 1) return { minimum: maxWidth, maximum: maxWidth };
    const inner = measure(this.renderable, options);
    return {
      minimum: Math.min(inner.minimum + extraWidth, maxWidth),
      maximum: Math.min(inner.maximum + extraWidth, maxWidth),
    };
  }
}

/** A renderable that renders a list of renderables one after another. */
class Renderables {
  /** @param {object[]} renderables The renderables to render in order. */
  constructor(renderables) {
    this.renderables = renderables;
  }

  /** @returns {string[]} The rendered lines. */
  renderLines(options) {
    const output = [];
    for (const renderable of this.renderables) {
      output.push(...renderLines(renderable, options, false));
    }
    return output;
  }

  /** @returns {{minimum: number, maximum: number}} The measurement. */
  measure(options) {
    if (!this.renderables.length) return { minimum: 1, maximum: 1 };
    const measurements = this.renderables.map((renderable) => measure(renderable, options));
    return {
      minimum: Math.max(...measurements.map((item) => item.minimum)),
      maximum: Math.max(...measurements.map((item) => item.maximum)),
    };
  }
}

/** Align a renderable within the available width (only `pad=false` is used). */
class Align {
  /**
   * @param {object} renderable The renderable to align.
   * @param {{pad?: boolean}} [options] Whether to pad to the full width.
   */
  constructor(renderable, options = {}) {
    this.renderable = renderable;
    this.pad = options.pad ?? true;
  }

  /** @returns {string[]} The rendered lines. */
  renderLines(options) {
    return renderLines(this.renderable, options, this.pad);
  }

  /** @returns {{minimum: number, maximum: number}} The measurement. */
  measure(options) {
    return measure(this.renderable, options);
  }
}

/**
 * Measure several renderables and return the widest measurement.
 *
 * @param {object[]} renderables The renderables.
 * @param {{maxWidth: number}} options Render options.
 * @returns {{minimum: number, maximum: number}} The combined measurement.
 */
function measureRenderables(renderables, options) {
  if (!renderables.length) return { minimum: 0, maximum: 0 };
  const measurements = renderables.map((renderable) => measure(renderable, options));
  return {
    minimum: Math.max(...measurements.map((item) => item.minimum)),
    maximum: Math.max(...measurements.map((item) => item.maximum)),
  };
}

module.exports = {
  adjustLineLength,
  unpackPadding,
  renderLines,
  measure,
  measureRenderables,
  normalizeMeasurement,
  Padding,
  Renderables,
  Align,
  Text,
};
