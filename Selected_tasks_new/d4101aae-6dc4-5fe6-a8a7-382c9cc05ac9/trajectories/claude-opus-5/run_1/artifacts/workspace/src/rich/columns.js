"use strict";

const { Table } = require("./table");
const { measure, unpackPadding } = require("./render");

/** A port of rich's `Columns` for laying renderables out in columns. */
class Columns {
  /**
   * @param {object[]} renderables The renderables to lay out.
   * @param {{padding?: number|number[], expand?: boolean, equal?: boolean, width?: number|null}} [options]
   *   Options matching rich's `Columns`.
   */
  constructor(renderables, options = {}) {
    this.renderables = renderables.filter((item) => item !== null && item !== undefined);
    this.padding = options.padding ?? [0, 1];
    this.expand = options.expand ?? false;
    this.equal = options.equal ?? false;
    this.width = options.width ?? null;
  }

  /**
   * Build the grid table that lays out the renderables.
   *
   * @param {{maxWidth: number}} options Render options.
   * @returns {Table|null} The grid, or `null` when there is nothing to render.
   */
  buildTable(options) {
    if (!this.renderables.length) return null;
    const [, right, , left] = unpackPadding(this.padding);
    const widthPadding = Math.max(left, right);
    const maxWidth = options.maxWidth;
    let columnCount = this.renderables.length;
    const renderableWidths = this.renderables.map((renderable) => measure(renderable, options).maximum);

    const iterRenderables = (count) => {
      const items = this.renderables.map((renderable, index) => [renderableWidths[index], renderable]);
      const itemCount = items.length;
      if (itemCount % count) {
        for (let i = 0; i < count - (itemCount % count); i++) items.push([0, null]);
      }
      return items;
    };

    const table = Table.grid({ padding: this.padding, collapsePadding: true, padEdge: false });
    table.expand = this.expand;

    if (this.width !== null) {
      columnCount = Math.floor(maxWidth / (this.width + widthPadding));
      for (let i = 0; i < columnCount; i++) table.addColumn({ width: this.width });
    } else {
      while (columnCount > 1) {
        const widths = new Map();
        let columnNo = 0;
        let broke = false;
        for (const [renderableWidth] of iterRenderables(columnCount)) {
          widths.set(columnNo, Math.max(widths.get(columnNo) ?? 0, renderableWidth));
          const totalWidth =
            [...widths.values()].reduce((sum, value) => sum + value, 0) + widthPadding * (widths.size - 1);
          if (totalWidth > maxWidth) {
            columnCount = widths.size - 1;
            broke = true;
            break;
          }
          columnNo = (columnNo + 1) % columnCount;
        }
        if (!broke) break;
      }
    }
    const rowRenderables = iterRenderables(columnCount).map(([, renderable]) => renderable);
    for (let start = 0; start < rowRenderables.length; start += columnCount) {
      table.addRow(...rowRenderables.slice(start, start + columnCount));
    }
    return table;
  }

  /** @returns {string[]} The rendered lines. */
  renderLines(options) {
    const table = this.buildTable(options);
    if (!table) return [];
    return table.renderLines(options);
  }

  /**
   * rich's `Columns` has no `__rich_measure__`, so the console assumes it can
   * use all the available width.
   *
   * @returns {{minimum: number, maximum: number}} The measurement.
   */
  measure(options) {
    return { minimum: 0, maximum: options.maxWidth };
  }
}

module.exports = { Columns };
