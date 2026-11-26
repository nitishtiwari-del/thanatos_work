/**
 * Terminal rendering engine mirroring the subset of rich that the CLI needs:
 * measurement, cropping and padding of lines, plus the `Padding`, `Panel`,
 * `Table`, `Columns`, `Align` and `Renderables` containers.
 *
 * Because output is never colourised in the supported environments, only plain
 * text lines are produced; every line is padded or cropped to the exact width
 * the original renderer would produce.
 */

const { cellLen, setCellSize } = require("./cells.js");
const { Text } = require("./text.js");

const PY_DIGIT_EXTRA = new Set(["⁰", "¹", "²", "³", "⁴", "⁵", "⁶", "⁷", "⁸", "⁹", "۰", "۰"]);

/**
 * Test whether a string consists only of Unicode digits, like Python's
 * `str.isdigit`.
 *
 * @param {string} value The string.
 * @returns {boolean} Whether it is all digits.
 */
function pyIsDigit(value) {
  if (typeof value !== "string" || value.length === 0) return false;
  for (const ch of value) {
    if (!/\p{Nd}/u.test(ch) && !PY_DIGIT_EXTRA.has(ch)) return false;
  }
  return true;
}

/**
 * Crop a line to a width, or pad it with spaces.
 *
 * @param {string} line The line.
 * @param {number} width The desired width.
 * @param {boolean} pad Whether to pad short lines.
 * @returns {string} The adjusted line.
 */
function adjustLineLength(line, width, pad) {
  const lineLength = cellLen(line);
  if (lineLength < width) {
    return pad ? line + " ".repeat(width - lineLength) : line;
  }
  if (lineLength > width) {
    return setCellSize(line, width);
  }
  return line;
}

/**
 * A measurement of the minimum and maximum width a renderable may occupy.
 */
class Measurement {
  /**
   * @param {number} minimum The minimum width.
   * @param {number} maximum The maximum width.
   */
  constructor(minimum, maximum) {
    this.minimum = minimum;
    this.maximum = maximum;
  }

  /**
   * Return a normalized copy (minimum between 0 and maximum).
   *
   * @returns {Measurement} The normalized measurement.
   */
  normalize() {
    const minimum = Math.min(Math.max(0, this.minimum), this.maximum);
    return new Measurement(Math.max(0, minimum), Math.max(0, Math.max(minimum, this.maximum)));
  }

  /**
   * Return a copy with maximum values capped at the given width.
   *
   * @param {number} width The cap.
   * @returns {Measurement} The capped measurement.
   */
  withMaximum(width) {
    return new Measurement(Math.min(this.minimum, width), Math.min(this.maximum, width));
  }

  /**
   * Clamp a measurement between a minimum and a maximum width.
   *
   * @param {number|null} minWidth The minimum width or null.
   * @param {number|null} maxWidth The maximum width or null.
   * @returns {Measurement} The clamped measurement.
   */
  clamp(minWidth = null, maxWidth = null) {
    let measurement = this;
    if (minWidth !== null) {
      const minimum = Math.max(measurement.minimum, Math.max(0, minWidth));
      const maximum = Math.max(measurement.maximum, minimum);
      measurement = new Measurement(minimum, maximum);
    }
    if (maxWidth !== null) {
      measurement = measurement.withMaximum(maxWidth);
    }
    return measurement;
  }

  /**
   * Get the measurement of a renderable.
   *
   * @param {Console} console The console.
   * @param {ConsoleOptions} options The render options.
   * @param {object|string} renderable The renderable to measure.
   * @returns {Measurement} The measurement.
   */
  static get(console, options, renderable) {
    const maxWidth = options.maxWidth;
    if (maxWidth < 1) return new Measurement(0, 0);
    const r = typeof renderable === "string" ? new Text(renderable) : renderable;
    if (r === null || r === undefined) return new Measurement(0, maxWidth);
    const measure = r.measure;
    if (typeof measure === "function") {
      const width = r.measure(console, options).normalize().withMaximum(maxWidth);
      if (width.maximum < 1) return new Measurement(0, 0);
      return width.normalize();
    }
    return new Measurement(0, maxWidth);
  }
}

/**
 * Options passed down while rendering.
 */
class ConsoleOptions {
  /**
   * @param {object} [opts] Option values.
   */
  constructor({ maxWidth = 80, justify = null, overflow = null, noWrap = false, height = null } = {}) {
    this.maxWidth = maxWidth;
    this.justify = justify;
    this.overflow = overflow;
    this.noWrap = noWrap;
    this.height = height;
  }

  /**
   * Return a copy with a new maximum width.
   *
   * @param {number} width The new width.
   * @returns {ConsoleOptions} The new options.
   */
  updateWidth(width) {
    const options = new ConsoleOptions(this);
    options.maxWidth = width;
    return options;
  }

  /**
   * Return a copy with updated fields.
   *
   * @param {object} opts The fields to update.
   * @returns {ConsoleOptions} The new options.
   */
  update(opts) {
    return new ConsoleOptions({ ...this, ...opts });
  }
}

/**
 * Render a renderable to a list of plain text lines.
 *
 * @param {Console} console The console.
 * @param {object|string} renderable The renderable.
 * @param {ConsoleOptions} options The render options.
 * @returns {string[]} The lines.
 */
function renderToLines(console, renderable, options) {
  if (typeof renderable === "string") {
    const t = new Text(renderable);
    return t.renderLines(options.maxWidth, {
      justify: options.justify,
      overflow: options.overflow,
      noWrap: options.noWrap,
    });
  }
  if (renderable === null || renderable === undefined) return [""];
  if (renderable instanceof Text) {
    return renderable.renderLines(options.maxWidth, {
      justify: options.justify,
      overflow: options.overflow,
      noWrap: options.noWrap,
    });
  }
  if (typeof renderable.render === "function") {
    return renderable.render(console, options);
  }
  if (Array.isArray(renderable)) {
    /** @type {string[]} */
    const lines = [];
    for (const child of renderable) lines.push(...renderToLines(console, child, options));
    return lines;
  }
  return [String(renderable)];
}

/**
 * A console: knows its width and how to print renderables.
 */
class Console {
  /**
   * @param {object} [opts] Console options.
   * @param {number|null} [opts.width] Explicit width, or null to detect.
   * @param {NodeJS.WriteStream} [opts.file] The output stream.
   */
  constructor({ width = null, file = null } = {}) {
    this._width = width;
    this.file = file;
  }

  /**
   * The console width in cells.
   *
   * @returns {number} The width.
   */
  get width() {
    if (this._width !== null) return this._width;
    return Console.detectWidth();
  }

  /**
   * Set the console width.
   *
   * @param {number} value The new width.
   */
  set width(value) {
    this._width = value;
  }

  /**
   * Detect the width from the environment, mirroring rich's detection: the
   * `COLUMNS` variable when it is all digits, otherwise 80.
   *
   * @returns {number} The width.
   */
  static detectWidth() {
    const columns = process.env.COLUMNS;
    if (columns !== undefined && columns !== null && pyIsDigit(columns)) {
      return parseInt(columns, 10);
    }
    return 80;
  }

  /**
   * The default render options.
   *
   * @returns {ConsoleOptions} The options.
   */
  get options() {
    return new ConsoleOptions({ maxWidth: this.width });
  }

  /**
   * Render a renderable to lines, cropping and optionally padding each line.
   *
   * @param {object|string} renderable The renderable.
   * @param {ConsoleOptions} [options] The options; defaults to the console's.
   * @param {boolean} [pad] Whether to pad lines to the maximum width.
   * @returns {string[]} The lines.
   */
  renderLines(renderable, options = null, pad = true) {
    const opts = options === null ? this.options : options;
    const lines = renderToLines(this, renderable, opts);
    const shaped = lines.map((line) => adjustLineLength(line, opts.maxWidth, pad));
    if (opts.height !== null) {
      const extra = Math.max(0, opts.height) - shaped.length;
      for (let i = 0; i < extra; i += 1) shaped.push(" ".repeat(opts.maxWidth));
    }
    return shaped;
  }

  /**
   * Print renderables to the console's output stream.
   *
   * @param {...(object|string)} renderables The renderables to print.
   */
  print(...renderables) {
    for (const renderable of renderables) {
      const lines = renderToLines(this, renderable, this.options);
      for (const line of lines) {
        this.write(adjustLineLength(line, this.width, false));
        this.write("\n");
      }
    }
  }

  /**
   * Write a raw string to the console's output.
   *
   * @param {string} text The text to write.
   */
  write(text) {
    (this.file === null ? process.stdout : this.file).write(text);
  }
}

/** @typedef {[number, number, number, number]} PaddingDimensions */

/**
 * Unpack CSS-style padding into (top, right, bottom, left).
 *
 * @param {number|number[]} pad The padding.
 * @returns {PaddingDimensions} The unpacked padding.
 */
function unpackPadding(pad) {
  if (typeof pad === "number") return [pad, pad, pad, pad];
  if (pad.length === 1) {
    const p = pad[0];
    return [p, p, p, p];
  }
  if (pad.length === 2) return [pad[0], pad[1], pad[0], pad[1]];
  return [pad[0], pad[1], pad[2], pad[3]];
}

/**
 * Padding around a renderable.
 */
class Padding {
  /**
   * @param {object|string} renderable The child renderable.
   * @param {number|number[]} pad The padding.
   * @param {boolean} expand Whether the padding expands to the full width.
   */
  constructor(renderable, pad = 0, expand = true) {
    this.renderable = renderable;
    [this.top, this.right, this.bottom, this.left] = unpackPadding(pad);
    this.expand = expand;
  }

  /**
   * Render the padded content.
   *
   * @param {Console} console The console.
   * @param {ConsoleOptions} options The options.
   * @returns {string[]} The padded lines.
   */
  render(console, options) {
    let width;
    if (this.expand) {
      width = options.maxWidth;
    } else {
      const measurement = Measurement.get(console, options, this.renderable);
      width = Math.min(measurement.maximum + this.left + this.right, options.maxWidth);
    }
    const renderOptions = options.updateWidth(Math.max(0, width - this.left - this.right));
    if (renderOptions.height !== null) {
      renderOptions.height = renderOptions.height - this.top - this.bottom;
    }
    const lines = console.renderLines(this.renderable, renderOptions, true);

    /** @type {string[]} */
    const result = [];
    const widthStr = " ".repeat(width);
    for (let i = 0; i < this.top; i += 1) result.push(`${widthStr}`);
    if (this.left) {
      for (const line of lines) {
        result.push(`${" ".repeat(this.left)}${line}${" ".repeat(this.right)}`);
      }
    } else {
      for (const line of lines) {
        result.push(`${line}${" ".repeat(this.right)}`);
      }
    }
    for (let i = 0; i < this.bottom; i += 1) result.push(`${widthStr}`);
    return result;
  }

  /**
   * Measure the padded content.
   *
   * @param {Console} console The console.
   * @param {ConsoleOptions} options The options.
   * @returns {Measurement} The measurement.
   */
  measure(console, options) {
    const maxWidth = options.maxWidth;
    const extraWidth = this.left + this.right;
    if (maxWidth - extraWidth < 1) return new Measurement(maxWidth, maxWidth);
    const m = Measurement.get(console, options, this.renderable);
    const measurement = new Measurement(m.minimum + extraWidth, m.maximum + extraWidth);
    return measurement.withMaximum(maxWidth);
  }
}

module.exports = {
  adjustLineLength,
  Console,
  ConsoleOptions,
  Measurement,
  Padding,
  unpackPadding,
  renderToLines,
};
