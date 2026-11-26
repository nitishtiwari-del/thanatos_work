/**
 * Smaller rich renderables: `Align`, `Columns` and `Renderables`.
 */

const { Measurement, renderToLines, adjustLineLength, unpackPadding } = require("./renderables.js");
const { Table } = require("./table.js");
const { cellLen } = require("./cells.js");

/**
 * A group of renderables rendered one after another.
 */
class Renderables {
  /**
   * @param {Array<object|string>} renderables The renderables.
   */
  constructor(renderables) {
    this._renderables = [...renderables];
  }

  /**
   * Render each child in sequence.
   *
   * @param {ConsoleLike} console The console.
   * @param {ConsoleOptions} options The options.
   * @returns {string[]} The lines.
   */
  render(console, options) {
    /** @type {string[]} */
    const lines = [];
    for (const child of this._renderables) lines.push(...renderToLines(console, child, options));
    return lines;
  }

  /**
   * Measure the children.
   *
   * @param {ConsoleLike} console The console.
   * @param {ConsoleOptions} options The options.
   * @returns {Measurement} The measurement.
   */
  measure(console, options) {
    if (this._renderables.length === 0) return new Measurement(1, 1);
    const dims = this._renderables.map((r) => Measurement.get(console, options, r));
    return new Measurement(
      Math.max(...dims.map((d) => d.minimum)),
      Math.max(...dims.map((d) => d.maximum)),
    );
  }
}

/**
 * Align a renderable within the available width.
 */
class Align {
  /**
   * @param {object|string|Array} renderable The child.
   * @param {string} [align] The alignment: "left", "center" or "right".
   * @param {boolean} [pad] Whether to pad with spaces.
   */
  constructor(renderable, align = "left", pad = true) {
    this.renderable = renderable;
    this.align = align;
    this.pad = pad;
  }

  /**
   * Render the aligned content.
   *
   * @param {ConsoleLike} console The console.
   * @param {ConsoleOptions} options The options.
   * @returns {string[]} The lines.
   */
  render(console, options) {
    const measured = Measurement.get(console, options, this.renderable);
    const width = measured.maximum;
    const childOptions = options.update({ maxWidth: Math.min(width, options.maxWidth), height: null });
    const lines = renderToLines(console, this.renderable, childOptions);
    const shapeWidth = lines.reduce((m, l) => Math.max(m, cellLen(l)), 0);
    const shaped = lines.map((l) => adjustLineLength(l, shapeWidth, true));
    const excessSpace = options.maxWidth - shapeWidth;

    /** @type {string[]} */
    const result = [];
    if (excessSpace <= 0) {
      for (const line of shaped) result.push(line);
    } else if (this.align === "left") {
      for (const line of shaped) result.push(this.pad ? line + " ".repeat(excessSpace) : line);
    } else if (this.align === "center") {
      const left = Math.floor(excessSpace / 2);
      const right = excessSpace - left;
      for (const line of shaped) {
        result.push(" ".repeat(left) + line + (this.pad ? " ".repeat(right) : ""));
      }
    } else {
      for (const line of shaped) result.push(" ".repeat(excessSpace) + line);
    }
    return result;
  }
}

/**
 * Arrange renderables into columns, like `rich.columns.Columns`.
 */
class Columns {
  /**
   * @param {Array<object|string>} renderables The renderables.
   * @param {object} [opts] Options.
   * @param {number|number[]} [opts.padding] Padding between columns.
   * @param {number|null} [opts.width] The desired width of the columns.
   * @param {boolean} [opts.expand] Expand columns to full width.
   * @param {boolean} [opts.equal] Arrange into equal sized columns.
   * @param {boolean} [opts.columnFirst] Align items from top to bottom.
   * @param {boolean} [opts.rightToLeft] Start columns from the right hand side.
   * @param {string|null} [opts.align] The alignment for the items.
   * @param {object|null} [opts.title] The optional title.
   */
  constructor(
    renderables,
    {
      padding = [0, 1],
      width = null,
      expand = false,
      equal = false,
      columnFirst = false,
      rightToLeft = false,
      align = null,
      title = null,
    } = {},
  ) {
    this.renderables = [...renderables];
    this.width = width;
    this.padding = Array.isArray(padding) ? [...padding] : [padding];
    this.expand = expand;
    this.equal = equal;
    this.columnFirst = columnFirst;
    this.rightToLeft = rightToLeft;
    this.align = align;
    this.title = title;
  }

  /**
   * Render the columns as a grid table, like `Columns.__rich_console__`.
   *
   * @param {ConsoleLike} console The console.
   * @param {ConsoleOptions} options The options.
   * @returns {string[]} The lines.
   */
  render(console, options) {
    const renderables = this.renderables.map((r) => (typeof r === "string" ? new Text(r) : r));
    if (renderables.length === 0) return [];
    const [top, right, bottom, left] = unpackPadding(this.padding);
    void top;
    void bottom;
    const widthPadding = Math.max(left, right);
    const maxWidth = options.maxWidth;
    /** @type {Object<number, number>} */
    const widths = {};
    let columnCount = renderables.length;

    const renderableWidths = renderables.map((r) => Measurement.get(console, options, r).maximum);
    if (this.equal) {
      const maxW = Math.max(...renderableWidths);
      for (let i = 0; i < renderableWidths.length; i += 1) renderableWidths[i] = maxW;
    }

    /**
     * Iterate the renderables in a grid of the given column count.
     *
     * @param {number} count The column count.
     * @returns {Array<{width: number, renderable: object|null}>} The cells.
     */
    const iterRenderables = (count) => {
      const items = [];
      const itemCount = renderables.length;
      if (this.columnFirst) {
        const widthRenderables = renderableWidths.map((w, i) => ({ width: w, renderable: renderables[i] }));
        const columnLengths = new Array(count).fill(Math.floor(itemCount / count));
        for (let colNo = 0; colNo < itemCount % count; colNo += 1) columnLengths[colNo] += 1;
        const rowCount = Math.ceil(itemCount / count);
        const cells = Array.from({ length: rowCount }, () => new Array(count).fill(-1));
        let row = 0;
        let col = 0;
        for (let index = 0; index < itemCount; index += 1) {
          cells[row][col] = index;
          columnLengths[col] -= 1;
          if (columnLengths[col]) {
            row += 1;
          } else {
            col += 1;
            row = 0;
          }
        }
        for (const index of cells.flat()) {
          if (index === -1) break;
          items.push(widthRenderables[index]);
        }
      } else {
        for (let i = 0; i < itemCount; i += 1) {
          items.push({ width: renderableWidths[i], renderable: renderables[i] });
        }
      }
      if (itemCount % count) {
        for (let i = 0; i < count - (itemCount % count); i += 1) {
          items.push({ width: 0, renderable: null });
        }
      }
      return items;
    };

    const table = Table.grid({ padding: this.padding, collapsePadding: true, padEdge: false });
    table.expand = this.expand;
    table.title = this.title;

    if (this.width !== null) {
      columnCount = Math.floor(maxWidth / (this.width + widthPadding));
      for (let i = 0; i < columnCount; i += 1) table.addColumn({ width: this.width });
    } else {
      while (columnCount > 1) {
        for (const key of Object.keys(widths)) delete widths[key];
        let columnNo = 0;
        let reduced = false;
        for (const { width } of iterRenderables(columnCount)) {
          widths[columnNo] = Math.max(widths[columnNo] ?? 0, width);
          const totalWidth =
            Object.values(widths).reduce((a, b) => a + b, 0) + widthPadding * (Object.keys(widths).length - 1);
          if (totalWidth > maxWidth) {
            columnCount = Object.keys(widths).length - 1;
            reduced = true;
            break;
          }
          columnNo = (columnNo + 1) % columnCount;
        }
        if (!reduced) break;
      }
    }

    const renderableItems = iterRenderables(columnCount).map((item) => item.renderable);
    for (let start = 0; start < renderableItems.length; start += columnCount) {
      const row = renderableItems.slice(start, start + columnCount);
      table.addRow(...row);
    }
    return table.render(console, options);
  }
}

module.exports = { Align, Columns, Renderables };
