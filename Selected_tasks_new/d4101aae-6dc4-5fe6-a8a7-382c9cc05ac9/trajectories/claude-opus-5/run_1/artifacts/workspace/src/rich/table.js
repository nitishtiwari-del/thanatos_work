"use strict";

const { Text } = require("./text");
const { Padding, measure, renderLines, unpackPadding } = require("./render");

/**
 * Divide an integer total into parts based on ratios (rich's `ratio_reduce`).
 *
 * @param {number} total The total to subtract.
 * @param {number[]} ratios Integer ratios.
 * @param {number[]} maximums Maximum reduction per slot.
 * @param {number[]} values The values to reduce.
 * @returns {number[]} The reduced values.
 */
function ratioReduce(total, ratios, maximums, values) {
  const usableRatios = ratios.map((ratio, index) => (maximums[index] ? ratio : 0));
  let totalRatio = usableRatios.reduce((sum, ratio) => sum + ratio, 0);
  if (!totalRatio) return values.slice();
  let totalRemaining = total;
  const result = [];
  for (let index = 0; index < usableRatios.length; index++) {
    const ratio = usableRatios[index];
    if (ratio && totalRatio > 0) {
      const distributed = Math.min(maximums[index], pythonRound((ratio * totalRemaining) / totalRatio));
      result.push(values[index] - distributed);
      totalRemaining -= distributed;
      totalRatio -= ratio;
    } else {
      result.push(values[index]);
    }
  }
  return result;
}

/** Python's banker's rounding for `round()` with a single argument. */
function pythonRound(value) {
  const floor = Math.floor(value);
  const diff = value - floor;
  if (diff > 0.5) return floor + 1;
  if (diff < 0.5) return floor;
  return floor % 2 === 0 ? floor : floor + 1;
}

/**
 * Distribute an integer total into parts based on ratios (rich's `ratio_distribute`).
 *
 * @param {number} total The total to distribute.
 * @param {number[]} ratios Integer ratios.
 * @param {number[]|null} [minimums] Minimum value per slot.
 * @returns {number[]} The distributed values.
 */
function ratioDistribute(total, ratios, minimums = null) {
  let usableRatios = ratios;
  if (minimums) usableRatios = ratios.map((ratio, index) => (minimums[index] ? ratio : 0));
  let totalRatio = usableRatios.reduce((sum, ratio) => sum + ratio, 0);
  if (totalRatio <= 0) throw new Error("Sum of ratios must be > 0");
  let totalRemaining = total;
  const distributedTotal = [];
  const effectiveMinimums = minimums || new Array(ratios.length).fill(0);
  for (let index = 0; index < usableRatios.length; index++) {
    const ratio = usableRatios[index];
    let distributed;
    if (totalRatio > 0) {
      distributed = Math.max(effectiveMinimums[index], Math.ceil((ratio * totalRemaining) / totalRatio));
    } else {
      distributed = totalRemaining;
    }
    distributedTotal.push(distributed);
    totalRatio -= ratio;
    totalRemaining -= distributed;
  }
  return distributedTotal;
}

/** A column of a {@link Table}. */
class Column {
  /** @param {object} [options] Column options matching rich's `Column`. */
  constructor(options = {}) {
    this.header = options.header ?? "";
    this.justify = options.justify ?? "left";
    this.vertical = options.vertical ?? "top";
    this.overflow = options.overflow ?? "ellipsis";
    this.width = options.width ?? null;
    this.minWidth = options.minWidth ?? null;
    this.maxWidth = options.maxWidth ?? null;
    this.ratio = options.ratio ?? null;
    this.noWrap = options.noWrap ?? false;
    this.index = options.index ?? 0;
    this.cells = [];
  }

  /** @returns {boolean} Is the column flexible (has a ratio)? */
  get flexible() {
    return this.ratio !== null && this.ratio !== undefined;
  }
}

/** A port of rich's `Table` sufficient for rich-click's help output. */
class Table {
  /** @param {object} [options] Table options matching rich's `Table`. */
  constructor(options = {}) {
    this.box = options.box ?? null;
    this.padding = unpackPadding(options.padding ?? [0, 1]);
    this.collapsePadding = options.collapsePadding ?? false;
    this.padEdge = options.padEdge ?? true;
    this.showHeader = options.showHeader ?? true;
    this.showFooter = options.showFooter ?? false;
    this.showEdge = options.showEdge ?? true;
    this.showLines = options.showLines ?? false;
    this.leading = options.leading ?? 0;
    this.expand = options.expand ?? false;
    this.width = options.width ?? null;
    this.minWidth = options.minWidth ?? null;
    this.columns = [];
    this.rows = [];
  }

  /**
   * Create a table with no lines, headers or footers.
   *
   * @param {object} [options] Grid options.
   * @returns {Table} The grid table.
   */
  static grid(options = {}) {
    return new Table({
      box: null,
      padding: options.padding ?? 0,
      collapsePadding: options.collapsePadding ?? true,
      showHeader: false,
      showFooter: false,
      showEdge: false,
      padEdge: options.padEdge ?? false,
      expand: options.expand ?? false,
    });
  }

  /** @returns {number} Extra width added by the box. */
  get extraWidth() {
    let width = 0;
    if (this.box && this.showEdge) width += 2;
    if (this.box) width += this.columns.length - 1;
    return width;
  }

  /**
   * Add a column.
   *
   * @param {object} [options] Column options.
   * @returns {Column} The new column.
   */
  addColumn(options = {}) {
    const column = new Column({ ...options, index: this.columns.length });
    this.columns.push(column);
    return column;
  }

  /**
   * Add a row of renderables; `null` cells render as empty text.
   *
   * @param {Array<object|null>} renderables The cells of the row.
   */
  addRow(...renderables) {
    const cellRenderables = renderables.slice();
    while (cellRenderables.length < this.columns.length) cellRenderables.push(null);
    for (let index = 0; index < cellRenderables.length; index++) {
      let column;
      if (index === this.columns.length) {
        column = new Column({ index });
        for (let i = 0; i < this.rows.length; i++) column.cells.push(new Text(""));
        this.columns.push(column);
      } else {
        column = this.columns[index];
      }
      const renderable = cellRenderables[index];
      column.cells.push(renderable === null || renderable === undefined ? new Text("") : renderable);
    }
    this.rows.push({});
  }

  /** @returns {number} The number of rows. */
  get rowCount() {
    return this.rows.length;
  }

  /**
   * Get the padded cells of a column, including the header when shown.
   *
   * @param {number} columnIndex The column index.
   * @param {Column} column The column.
   * @returns {object[]} The cell renderables.
   */
  getCells(columnIndex, column) {
    const anyPadding = this.padding.some((value) => value);
    const firstColumn = columnIndex === 0;
    const lastColumn = columnIndex === this.columns.length - 1;
    const getPadding = (firstRow, lastRow) => {
      let [top, right, bottom, left] = this.padding;
      if (this.collapsePadding) {
        if (!firstColumn) left = Math.max(0, left - right);
        if (!lastRow) bottom = Math.max(0, top - bottom);
      }
      if (!this.padEdge) {
        if (firstColumn) left = 0;
        if (lastColumn) right = 0;
        if (firstRow) top = 0;
        if (lastRow) bottom = 0;
      }
      return [top, right, bottom, left];
    };
    const rawCells = [];
    if (this.showHeader) rawCells.push(typeof column.header === "string" ? new Text(column.header) : column.header);
    for (const cell of column.cells) rawCells.push(cell);
    if (this.showFooter) rawCells.push(new Text(column.footer || ""));
    if (!anyPadding) return rawCells;
    return rawCells.map((renderable, index) => {
      const first = index === 0;
      const last = index === rawCells.length - 1;
      return new Padding(renderable, getPadding(first, last));
    });
  }

  /**
   * The extra width added by a column's padding.
   *
   * @param {number} columnIndex The column index.
   * @returns {number} The padding width.
   */
  getPaddingWidth(columnIndex) {
    let [, padRight, , padLeft] = this.padding;
    if (this.collapsePadding) {
      padLeft = 0;
      padRight = Math.abs(padLeft - padRight);
    }
    if (!this.padEdge) {
      if (columnIndex === 0) padLeft = 0;
      if (columnIndex === this.columns.length - 1) padRight = 0;
    }
    return padLeft + padRight;
  }

  /**
   * Measure a single column.
   *
   * @param {{maxWidth: number}} options Render options.
   * @param {Column} column The column to measure.
   * @returns {{minimum: number, maximum: number}} The measurement.
   */
  measureColumn(options, column) {
    const maxWidth = options.maxWidth;
    if (maxWidth < 1) return { minimum: 0, maximum: 0 };
    const paddingWidth = this.getPaddingWidth(column.index);
    if (column.width !== null) {
      const value = column.width + paddingWidth;
      return { minimum: Math.min(value, maxWidth), maximum: Math.min(value, maxWidth) };
    }
    const minWidths = [];
    const maxWidths = [];
    for (const cell of this.getCells(column.index, column)) {
      const cellMeasurement = measure(cell, options);
      minWidths.push(cellMeasurement.minimum);
      maxWidths.push(cellMeasurement.maximum);
    }
    let minimum = minWidths.length ? Math.max(...minWidths) : 1;
    let maximum = maxWidths.length ? Math.max(...maxWidths) : maxWidth;
    minimum = Math.min(minimum, maxWidth);
    maximum = Math.min(maximum, maxWidth);
    if (column.minWidth !== null) {
      const floor = Math.max(0, column.minWidth + paddingWidth);
      minimum = Math.max(minimum, floor);
      maximum = Math.max(maximum, floor);
    }
    if (column.maxWidth !== null) {
      const ceiling = column.maxWidth + paddingWidth;
      minimum = Math.min(minimum, ceiling);
      maximum = Math.min(maximum, ceiling);
    }
    return { minimum, maximum };
  }

  /**
   * Calculate the width of each column, excluding borders.
   *
   * @param {{maxWidth: number}} options Render options.
   * @returns {number[]} The column widths.
   */
  calculateColumnWidths(options) {
    const maxWidth = options.maxWidth;
    const columns = this.columns;
    let widthRanges = columns.map((column) => this.measureColumn(options, column));
    let widths = widthRanges.map((range) => range.maximum || 1);
    const extraWidth = this.extraWidth;
    const expand = this.expand || this.width !== null;
    if (expand) {
      const ratios = columns.filter((column) => column.flexible).map((column) => column.ratio || 0);
      if (ratios.some((ratio) => ratio)) {
        const fixedWidths = columns.map((column, index) => (column.flexible ? 0 : widthRanges[index].maximum));
        const flexMinimum = columns
          .filter((column) => column.flexible)
          .map((column) => (column.width || 1) + this.getPaddingWidth(column.index));
        const flexibleWidth = maxWidth - fixedWidths.reduce((sum, value) => sum + value, 0);
        const flexWidths = ratioDistribute(flexibleWidth, ratios, flexMinimum);
        let flexIndex = 0;
        columns.forEach((column, index) => {
          if (column.flexible) widths[index] = fixedWidths[index] + flexWidths[flexIndex++];
        });
      }
    }
    let tableWidth = widths.reduce((sum, value) => sum + value, 0);
    if (tableWidth > maxWidth) {
      widths = Table.collapseWidths(
        widths,
        columns.map((column) => column.width === null && !column.noWrap),
        maxWidth
      );
      tableWidth = widths.reduce((sum, value) => sum + value, 0);
      if (tableWidth > maxWidth) {
        const excessWidth = tableWidth - maxWidth;
        widths = ratioReduce(excessWidth, new Array(widths.length).fill(1), widths, widths);
        tableWidth = widths.reduce((sum, value) => sum + value, 0);
      }
      widthRanges = columns.map((column, index) =>
        this.measureColumn({ ...options, maxWidth: widths[index] }, column)
      );
      widths = widthRanges.map((range) => range.maximum || 0);
      tableWidth = widths.reduce((sum, value) => sum + value, 0);
    }
    if (
      (tableWidth < maxWidth && expand) ||
      (this.minWidth !== null && tableWidth < this.minWidth - extraWidth)
    ) {
      const limit = this.minWidth === null ? maxWidth : Math.min(this.minWidth - extraWidth, maxWidth);
      const padWidths = ratioDistribute(limit - tableWidth, widths);
      widths = widths.map((width, index) => width + padWidths[index]);
    }
    return widths;
  }

  /**
   * Reduce widths so that their total is under `maxWidth`.
   *
   * @param {number[]} widths The widths.
   * @param {boolean[]} wrapable Which columns may shrink.
   * @param {number} maxWidth The maximum total width.
   * @returns {number[]} The reduced widths.
   */
  static collapseWidths(widths, wrapable, maxWidth) {
    let result = widths.slice();
    let totalWidth = result.reduce((sum, value) => sum + value, 0);
    let excessWidth = totalWidth - maxWidth;
    if (wrapable.some((value) => value)) {
      while (totalWidth && excessWidth > 0) {
        const wrapableWidths = result.filter((width, index) => wrapable[index]);
        const maxColumn = Math.max(...wrapableWidths);
        const secondMaxColumn = Math.max(
          ...result.map((width, index) => (wrapable[index] && width !== maxColumn ? width : 0))
        );
        const columnDifference = maxColumn - secondMaxColumn;
        const ratios = result.map((width, index) => (width === maxColumn && wrapable[index] ? 1 : 0));
        if (!ratios.some((ratio) => ratio) || !columnDifference) break;
        const maxReduce = new Array(result.length).fill(Math.min(excessWidth, columnDifference));
        result = ratioReduce(excessWidth, ratios, maxReduce, result);
        totalWidth = result.reduce((sum, value) => sum + value, 0);
        excessWidth = totalWidth - maxWidth;
      }
    }
    return result;
  }

  /** @returns {{minimum: number, maximum: number}} The table measurement. */
  measure(options) {
    let maxWidth = options.maxWidth;
    if (this.width !== null) maxWidth = this.width;
    if (maxWidth < 0) return { minimum: 0, maximum: 0 };
    const extraWidth = this.extraWidth;
    const calculated = this.calculateColumnWidths({ ...options, maxWidth: maxWidth - extraWidth });
    const summed = calculated.reduce((sum, value) => sum + value, 0);
    const measurements = this.columns.map((column) => this.measureColumn({ ...options, maxWidth: summed }, column));
    const minimum = measurements.reduce((sum, item) => sum + item.minimum, 0) + extraWidth;
    const maximum =
      this.width === null ? measurements.reduce((sum, item) => sum + item.maximum, 0) + extraWidth : this.width;
    let result = { minimum, maximum };
    if (this.minWidth !== null) {
      result = {
        minimum: Math.max(result.minimum, this.minWidth),
        maximum: Math.max(result.maximum, this.minWidth),
      };
    }
    return result;
  }

  /** @returns {string[]} The rendered table lines. */
  renderLines(options) {
    if (!this.columns.length) return [""];
    let maxWidth = options.maxWidth;
    if (this.width !== null) maxWidth = this.width;
    const extraWidth = this.extraWidth;
    const widths = this.calculateColumnWidths({ ...options, maxWidth: maxWidth - extraWidth });
    const tableWidth = widths.reduce((sum, value) => sum + value, 0) + extraWidth;
    const renderOptions = { ...options, maxWidth: tableWidth };
    return this.renderRows(renderOptions, widths);
  }

  /**
   * Render all rows of the table.
   *
   * @param {{maxWidth: number}} options Render options.
   * @param {number[]} widths The column widths.
   * @returns {string[]} The rendered lines.
   */
  renderRows(options, widths) {
    const columnCells = this.columns.map((column, index) => this.getCells(index, column));
    const rowCount = columnCells.length ? columnCells[0].length : 0;
    const output = [];
    const box = this.box;
    if (box && this.showEdge) output.push(box.getTop(widths));
    for (let rowIndex = 0; rowIndex < rowCount; rowIndex++) {
      const first = rowIndex === 0;
      const last = rowIndex === rowCount - 1;
      const cells = [];
      let maxHeight = 1;
      for (let columnIndex = 0; columnIndex < this.columns.length; columnIndex++) {
        const column = this.columns[columnIndex];
        const cellOptions = {
          ...options,
          maxWidth: widths[columnIndex],
          justify: column.justify,
          noWrap: column.noWrap,
          overflow: column.overflow,
        };
        const lines = renderLines(columnCells[columnIndex][rowIndex], cellOptions, true);
        maxHeight = Math.max(maxHeight, lines.length);
        cells.push(lines);
      }
      const shaped = cells.map((lines, index) => {
        const result = lines.slice();
        while (result.length < maxHeight) result.push(" ".repeat(widths[index]));
        return result;
      });
      for (let lineNo = 0; lineNo < maxHeight; lineNo++) {
        let line = "";
        if (box && this.showEdge) line += first ? box.headLeft : last ? box.footLeft : box.midLeft;
        for (let columnIndex = 0; columnIndex < shaped.length; columnIndex++) {
          line += shaped[columnIndex][lineNo];
          if (box && columnIndex !== shaped.length - 1) line += box.midVertical;
        }
        if (box && this.showEdge) line += first ? box.headRight : last ? box.footRight : box.midRight;
        output.push(line);
      }
      if (this.leading && !last) {
        for (let i = 0; i < this.leading; i++) output.push(" ".repeat(options.maxWidth));
      }
    }
    if (box && this.showEdge) output.push(box.getBottom(widths));
    return output;
  }
}

module.exports = { Table, Column, ratioDistribute, ratioReduce, pythonRound };
