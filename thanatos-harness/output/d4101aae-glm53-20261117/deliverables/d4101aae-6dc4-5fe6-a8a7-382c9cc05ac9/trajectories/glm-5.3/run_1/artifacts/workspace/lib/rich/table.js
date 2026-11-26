/**
 * Table rendering mirroring rich's `table.Table`, including column width
 * calculation, padding collapse behaviour and (box-less) row rendering.
 */

const { Measurement, Padding, ConsoleOptions, renderToLines, adjustLineLength, unpackPadding } = require("./renderables.js");
const { Text } = require("./text.js");
const { cellLen } = require("./cells.js");

/**
 * Divide an integer total into parts proportional to the ratios.
 *
 * Port of rich's `ratio_distribute`.
 *
 * @param {number} total The total to distribute.
 * @param {number[]} ratios The ratios.
 * @param {number[]|null} minimums The minimums for each slot.
 * @returns {number[]} The distributed parts, summing to total.
 */
function ratioDistribute(total, ratios, minimums = null) {
  let rat = [...ratios];
  if (minimums) {
    rat = rat.map((r, i) => (minimums[i] ? r : 0));
  }
  let totalRatio = rat.reduce((a, b) => a + b, 0);
  if (totalRatio === 0) {
    // rich asserts here; a zero total can only be reached with all-zero ratios.
    return new Array(rat.length).fill(0);
  }
  let totalRemaining = total;
  /** @type {number[]} */
  const distributed = [];
  const mins = minimums === null ? new Array(rat.length).fill(0) : minimums;
  for (let i = 0; i < rat.length; i += 1) {
    const ratio = rat[i];
    const minimum = mins[i];
    let value;
    if (totalRatio > 0) {
      value = Math.max(minimum, Math.ceil((ratio * totalRemaining) / totalRatio));
    } else {
      value = totalRemaining;
    }
    distributed.push(value);
    totalRatio -= ratio;
    totalRemaining -= value;
  }
  return distributed;
}

/**
 * Reduce widths so the total fits under max_width.
 *
 * Port of rich's `Table._collapse_widths`.
 *
 * @param {number[]} widths The column widths.
 * @param {boolean[]} wrapable Whether each column may shrink.
 * @param {number} maxWidth The total allowed width.
 * @returns {number[]} The reduced widths.
 */
function collapseWidths(widths, wrapable, maxWidth) {
  let totalWidth = widths.reduce((a, b) => a + b, 0);
  let excessWidth = totalWidth - maxWidth;
  const result = [...widths];
  const anyWrapable = wrapable.some(Boolean);
  if (anyWrapable) {
    while (totalWidth && excessWidth > 0) {
      let maxColumn = -Infinity;
      let secondMax = -Infinity;
      for (let i = 0; i < result.length; i += 1) {
        if (!wrapable[i]) continue;
        if (result[i] > maxColumn) {
          secondMax = maxColumn;
          maxColumn = result[i];
        } else if (result[i] > secondMax && result[i] !== maxColumn) {
          secondMax = result[i];
        }
      }
      if (secondMax === -Infinity) secondMax = 0;
      const columnDifference = maxColumn - secondMax;
      const ratios = result.map((w, i) => (w === maxColumn && wrapable[i] ? 1 : 0));
      if (!ratios.some(Boolean) || columnDifference === 0) break;
      const maxReduce = new Array(result.length).fill(Math.min(excessWidth, columnDifference));
      const reduced = ratioReduce(excessWidth, ratios, maxReduce, result);
      for (let i = 0; i < result.length; i += 1) result[i] = reduced[i];
      totalWidth = result.reduce((a, b) => a + b, 0);
      excessWidth = totalWidth - maxWidth;
    }
  }
  return result;
}

/**
 * Divide a total into parts based on ratios, reducing values (rich's `ratio_reduce`).
 *
 * @param {number} total The amount to remove.
 * @param {number[]} ratios The ratios.
 * @param {number[]} maximums The maximum amounts for each slot.
 * @param {number[]} values The current values.
 * @returns {number[]} The new values, guaranteed to be reduced by total.
 */
function ratioReduce(total, ratios, maximums, values) {
  const rat = ratios.map((r, i) => (maximums[i] ? r : 0));
  let totalRatio = rat.reduce((a, b) => a + b, 0);
  if (!totalRatio) return [...values];
  let totalRemaining = total;
  const result = [];
  for (let i = 0; i < rat.length; i += 1) {
    const ratio = rat[i];
    const maximum = maximums[i];
    const value = values[i];
    if (ratio && totalRatio > 0) {
      const distributed = Math.min(maximum, pyRound((ratio * totalRemaining) / totalRatio));
      result.push(value - distributed);
      totalRemaining -= distributed;
      totalRatio -= ratio;
    } else {
      result.push(value);
    }
  }
  return result;
}

/**
 * Round to the nearest integer, with halves going to the even number, like
 * Python's `round`.
 *
 * @param {number} x The value.
 * @returns {number} The rounded value.
 */
function pyRound(x) {
  const floor = Math.floor(x);
  const diff = x - floor;
  if (diff > 0.5) return floor + 1;
  if (diff < 0.5) return floor;
  return floor % 2 === 0 ? floor : floor + 1;
}

/**
 * A table column.
 */
class Column {
  /**
   * @param {object} [opts] Column options.
   */
  constructor({
    header = "",
    justify = "left",
    vertical = "top",
    overflow = "ellipsis",
    width = null,
    minWidth = null,
    maxWidth = null,
    ratio = null,
    noWrap = false,
    highlight = false,
  } = {}) {
    this.header = header;
    this.justify = justify;
    this.vertical = vertical;
    this.overflow = overflow;
    this.width = width;
    this.minWidth = minWidth;
    this.maxWidth = maxWidth;
    this.ratio = ratio;
    this.noWrap = noWrap;
    this.highlight = highlight;
    /** @type {Array<object|string>} */
    this._cells = [];
    /** @type {number} */
    this._index = 0;
  }

  /**
   * The column's cells.
   *
   * @returns {Array<object|string>} The cells.
   */
  get cells() {
    return this._cells;
  }

  /**
   * Is the column flexible (has a ratio)?
   *
   * @returns {boolean} Whether the column is flexible.
   */
  get flexible() {
    return this.ratio !== null;
  }
}

/**
 * A table of rows and columns.
 */
class Table {
  /**
   * @param {object} [opts] Table options.
   */
  constructor({
    showHeader = true,
    showFooter = false,
    showEdge = true,
    padEdge = true,
    padding = [0, 1],
    collapsePadding = false,
    box = null,
    expand = false,
    leading = 0,
    minWidth = null,
    width = null,
    grid = false,
  } = {}) {
    this.showHeader = showHeader;
    this.showFooter = showFooter;
    this.showEdge = showEdge;
    this.padEdge = padEdge;
    this.padding = unpackPadding(padding);
    this.collapsePadding = collapsePadding;
    this.box = box;
    this.expand = expand;
    this.leading = leading;
    this.minWidth = minWidth;
    this.width = width;
    /** @type {Column[]} */
    this.columns = [];
    /** @type {Array<Array<object|string|null>>} */
    this.rows = [];
    if (grid) {
      this.showHeader = false;
      this.showFooter = false;
      this.showEdge = false;
      this.padEdge = false;
      this.collapsePadding = true;
      this.padding = unpackPadding(padding.length !== undefined && Array.isArray(padding) ? padding : [padding]);
    }
  }

  /**
   * Create a borderless grid table (rich's `Table.grid`).
   *
   * @param {object} [opts] Options forwarded to the constructor.
   * @returns {Table} The grid table.
   */
  static grid(opts = {}) {
    return new Table({
      padding: opts.padding ?? 0,
      collapsePadding: true,
      showHeader: false,
      showFooter: false,
      showEdge: false,
      padEdge: false,
      expand: opts.expand ?? false,
      box: null,
    });
  }

  /**
   * Add a column to the table.
   *
   * @param {object} [opts] The column options.
   * @returns {Column} The new column.
   */
  addColumn(opts = {}) {
    const column = new Column(opts);
    column._index = this.columns.length;
    this.columns.push(column);
    return column;
  }

  /**
   * Add a row of renderables, creating columns as needed.
   *
   * @param {...(object|string|null)} renderables The row cells.
   */
  addRow(...renderables) {
    /** @type {Array<object|string|null>} */
    const cellRenderables = [...renderables];
    if (cellRenderables.length < this.columns.length) {
      while (cellRenderables.length < this.columns.length) cellRenderables.push(null);
    }
    for (let index = 0; index < cellRenderables.length; index += 1) {
      if (index === this.columns.length) {
        const column = new Column({ highlight: this.highlight });
        column._index = index;
        for (const _row of this.rows) column._cells.push(new Text(""));
        this.columns.push(column);
      }
      const column = this.columns[index];
      const renderable = cellRenderables[index];
      column._cells.push(renderable === null || renderable === undefined ? "" : renderable);
    }
    this.rows.push(cellRenderables);
  }

  /**
   * The extra width taken by borders.
   *
   * @returns {number} The extra width.
   */
  get extraWidth() {
    let width = 0;
    if (this.box && this.showEdge) width += 2;
    if (this.box) width += this.columns.length - 1;
    return width;
  }

  /**
   * The extra width from padding for a column.
   *
   * @param {number} columnIndex The column index.
   * @returns {number} The padding width.
   */
  getPaddingWidth(columnIndex) {
    const [top, right, bottom, left] = this.padding;
    let padRight = right;
    let padLeft = left;
    if (this.collapsePadding) {
      padLeft = 0;
      padRight = Math.abs(padLeft - right);
    }
    if (!this.padEdge) {
      if (columnIndex === 0) padLeft = 0;
      if (columnIndex === this.columns.length - 1) padRight = 0;
    }
    return padLeft + padRight;
  }

  /**
   * Measure a column.
   *
   * @param {ConsoleLike} console The console.
   * @param {ConsoleOptions} options The options.
   * @param {Column} column The column.
   * @returns {Measurement} The measurement.
   */
  measureColumn(console, options, column) {
    const maxWidth = options.maxWidth;
    if (maxWidth < 1) return new Measurement(0, 0);
    const paddingWidth = this.getPaddingWidth(column._index);
    if (column.width !== null) {
      return new Measurement(column.width + paddingWidth, column.width + paddingWidth).withMaximum(
        maxWidth,
      );
    }
    /** @type {number[]} */
    const minWidths = [];
    /** @type {number[]} */
    const maxWidths = [];
    for (const cell of this.getCells(console, column._index, column)) {
      const m = Measurement.get(console, options, cell.renderable);
      minWidths.push(m.minimum);
      maxWidths.push(m.maximum);
    }
    let measurement = new Measurement(
      minWidths.length ? Math.max(...minWidths) : 1,
      maxWidths.length ? Math.max(...maxWidths) : maxWidth,
    ).withMaximum(maxWidth);
    measurement = measurement.clamp(
      column.minWidth === null ? null : column.minWidth + paddingWidth,
      column.maxWidth === null ? null : column.maxWidth + paddingWidth,
    );
    return measurement;
  }

  /**
   * Get the cells of a column, wrapped in padding.
   *
   * @param {ConsoleLike} console The console.
   * @param {number} columnIndex The column index.
   * @param {Column} column The column.
   * @returns {Array<{renderable: object|string, vertical: string}>} The cells.
   */
  getCells(console, columnIndex, column) {
    const padding = this.padding;
    const anyPadding = padding.some((p) => p !== 0);
    const firstColumn = columnIndex === 0;
    const lastColumn = columnIndex === this.columns.length - 1;

    /** @type {Array<object|string>} */
    const rawCells = [];
    if (this.showHeader) rawCells.push(column.header);
    for (const cell of column._cells) rawCells.push(cell);
    if (this.showFooter) rawCells.push(column.footer);

    if (!anyPadding) {
      return rawCells.map((renderable) => ({ renderable, vertical: column.vertical }));
    }

    const [top, right, bottom, left] = padding;
    return rawCells.map((renderable, index) => {
      const firstRow = index === 0;
      const lastRow = index === rawCells.length - 1;
      let cellTop = top;
      let cellRight = right;
      let cellBottom = bottom;
      let cellLeft = left;
      if (this.collapsePadding) {
        if (!firstColumn) cellLeft = Math.max(0, cellLeft - right);
        if (!lastRow) cellBottom = Math.max(0, cellTop - cellBottom);
      }
      if (!this.padEdge) {
        if (firstColumn) cellLeft = 0;
        if (lastColumn) cellRight = 0;
        if (firstRow) cellTop = 0;
        if (lastRow) cellBottom = 0;
      }
      return {
        renderable: new Padding(renderable, [cellTop, cellRight, cellBottom, cellLeft]),
        vertical: column.vertical,
      };
    });
  }

  /**
   * Calculate the column widths.
   *
   * @param {ConsoleLike} console The console.
   * @param {ConsoleOptions} options The options.
   * @returns {number[]} The widths.
   */
  calculateColumnWidths(console, options) {
    const maxWidth = options.maxWidth;
    const columns = this.columns;
    const widthRanges = columns.map((column) => this.measureColumn(console, options, column));
    let widths = widthRanges.map((r) => r.maximum || 1);

    if (this.expand) {
      const ratios = columns.filter((c) => c.flexible).map((c) => c.ratio || 0);
      if (ratios.some((r) => r !== 0)) {
        const fixedWidths = columns.map((c, i) => (c.flexible ? 0 : widthRanges[i].maximum));
        const flexMinimum = columns
          .filter((c) => c.flexible)
          .map((c) => (c.width || 1) + this.getPaddingWidth(c._index));
        const flexibleWidth = maxWidth - fixedWidths.reduce((a, b) => a + b, 0);
        const flexWidths = ratioDistribute(flexibleWidth, ratios, flexMinimum);
        let flexIndex = 0;
        columns.forEach((column, index) => {
          if (column.flexible) {
            widths[index] = fixedWidths[index] + flexWidths[flexIndex];
            flexIndex += 1;
          }
        });
      }
    }
    let tableWidth = widths.reduce((a, b) => a + b, 0);

    if (tableWidth > maxWidth) {
      widths = collapseWidths(
        widths,
        columns.map((c) => c.width === null && !c.noWrap),
        maxWidth,
      );
      tableWidth = widths.reduce((a, b) => a + b, 0);
      if (tableWidth > maxWidth) {
        const excessWidth = tableWidth - maxWidth;
        widths = ratioReduce(excessWidth, widths.map(() => 1), widths, widths);
        tableWidth = widths.reduce((a, b) => a + b, 0);
      }
      const reMeasured = columns.map((column, i) =>
        this.measureColumn(console, options.updateWidth(widths[i]), column),
      );
      widths = reMeasured.map((r) => r.maximum || 0);
      tableWidth = widths.reduce((a, b) => a + b, 0);
    }

    if (
      (tableWidth < maxWidth && this.expand) ||
      (this.minWidth !== null && tableWidth < this.minWidth - this.extraWidth)
    ) {
      const maxWidthAdjusted =
        this.minWidth === null ? maxWidth : Math.min(this.minWidth - this.extraWidth, maxWidth);
      const padWidths = ratioDistribute(maxWidthAdjusted - tableWidth, widths);
      widths = widths.map((w, i) => w + padWidths[i]);
    }

    return widths;
  }

  /**
   * Render the table.
   *
   * @param {ConsoleLike} console The console.
   * @param {ConsoleOptions} options The options.
   * @returns {string[]} The rendered lines.
   */
  render(console, options) {
    if (this.columns.length === 0) return [""];
    const maxWidth = options.maxWidth;
    const widths = this.calculateColumnWidths(console, options.updateWidth(maxWidth - this.extraWidth));
    const tableWidth = widths.reduce((a, b) => a + b, 0) + this.extraWidth;
    const renderOptions = options.update({ width: tableWidth, height: null });

    /** @type {string[]} */
    const output = [];

    // Build the column cells.
    const columnCells = this.columns.map((column, columnIndex) =>
      this.getCells(console, columnIndex, column),
    );
    const rowCount = columnCells.length > 0 ? columnCells[0].length : 0;
    const rows = [];
    for (let rowIdx = 0; rowIdx < rowCount; rowIdx += 1) {
      rows.push(columnCells.map((cells) => cells[rowIdx]));
    }

    for (let rowIndex = 0; rowIndex < rows.length; rowIndex += 1) {
      const cells = [];
      let maxHeight = 1;
      for (let colIdx = 0; colIdx < widths.length; colIdx += 1) {
        const width = widths[colIdx];
        const cell = rows[rowIndex][colIdx];
        const column = this.columns[colIdx];
        const cellOptions = renderOptions.update({
          maxWidth: width,
          justify: column.justify,
          noWrap: column.noWrap,
          overflow: column.overflow,
          height: null,
        });
        const lines = console.renderLines(cell.renderable, cellOptions, true);
        maxHeight = Math.max(maxHeight, lines.length);
        cells.push(lines);
      }
      for (let colIdx = 0; colIdx < widths.length; colIdx += 1) {
        const width = widths[colIdx];
        const cellLines = cells[colIdx];
        // Align top and pad to the row height.
        const shaped = [];
        for (const line of cellLines) shaped.push(adjustLineLength(line, width, true));
        while (shaped.length < maxHeight) shaped.push(" ".repeat(width));
        cells[colIdx] = shaped;
      }
      for (let lineNo = 0; lineNo < maxHeight; lineNo += 1) {
        output.push(cells.map((cell) => cell[lineNo]).join(""));
      }
    }
    return output;
  }

  /**
   * Measure the table.
   *
   * @param {ConsoleLike} console The console.
   * @param {ConsoleOptions} options The options.
   * @returns {Measurement} The measurement.
   */
  measure(console, options) {
    let maxWidth = options.maxWidth;
    if (this.width !== null) {
      maxWidth = this.width;
    }
    if (maxWidth < 0) {
      return new Measurement(0, 0);
    }

    const extraWidth = this.extraWidth;
    const sumWidths = this.calculateColumnWidths(console, options.updateWidth(maxWidth - extraWidth)).reduce(
      (a, b) => a + b,
      0,
    );
    maxWidth = sumWidths;

    const measurements = this.columns.map((column) =>
      this.measureColumn(console, options.updateWidth(maxWidth), column),
    );
    const minWidth = measurements.map((m) => m.minimum).reduce((a, b) => a + b, 0) + extraWidth;
    const maxWidthSum = measurements.map((m) => m.maximum).reduce((a, b) => a + b, 0) + extraWidth;
    const measurement = new Measurement(minWidth, this.width === null ? maxWidthSum : this.width);
    return measurement.clamp(this.minWidth);
  }
}

module.exports = { Column, Table, ratioDistribute, ratioReduce, collapseWidths };
