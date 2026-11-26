/**
 * Panel rendering mirroring rich's `panel.Panel`, including the rounded and
 * ASCII box characters and left/center aligned titles.
 */

const { Measurement, Padding, renderToLines } = require("./renderables.js");
const { cellLen, setCellSize } = require("./cells.js");
const { Text } = require("./text.js");

/**
 * Box definitions (rich's `box.Box`). Each entry lists the eight border lines.
 */
const BOXES = {
  ROUNDED: {
    top_left: "╭",
    top: "─",
    top_divider: "┬",
    top_right: "╮",
    head_left: "│",
    head_vertical: "│",
    head_right: "│",
    head_row_left: "├",
    head_row_horizontal: "─",
    head_row_cross: "┼",
    head_row_right: "┤",
    mid_left: "│",
    mid_vertical: "│",
    mid_right: "│",
    row_left: "├",
    row_horizontal: "─",
    row_cross: "┼",
    row_right: "┤",
    foot_row_left: "├",
    foot_row_horizontal: "─",
    foot_row_cross: "┼",
    foot_row_right: "┤",
    foot_left: "│",
    foot_vertical: "│",
    foot_right: "│",
    bottom_left: "╰",
    bottom: "─",
    bottom_divider: "┴",
    bottom_right: "╯",
  },
  ASCII: {
    top_left: "+",
    top: "-",
    top_divider: "+",
    top_right: "+",
    head_left: "|",
    head_vertical: "|",
    head_right: "|",
    head_row_left: "|",
    head_row_horizontal: "-",
    head_row_cross: "+",
    head_row_right: "|",
    mid_left: "|",
    mid_vertical: "|",
    mid_right: "|",
    row_left: "+",
    row_horizontal: "-",
    row_cross: "+",
    row_right: "+",
    foot_row_left: "|",
    foot_row_horizontal: "-",
    foot_row_cross: "+",
    foot_row_right: "|",
    foot_left: "|",
    foot_vertical: "|",
    foot_right: "|",
    bottom_left: "+",
    bottom: "-",
    bottom_divider: "+",
    bottom_right: "+",
  },
  HEAVY: {
    top_left: "┏",
    top: "━",
    top_divider: "┳",
    top_right: "┓",
    head_left: "┃",
    head_vertical: "┃",
    head_right: "┃",
    head_row_left: "┣",
    head_row_horizontal: "━",
    head_row_cross: "╋",
    head_row_right: "┫",
    mid_left: "┃",
    mid_vertical: "┃",
    mid_right: "┃",
    row_left: "┣",
    row_horizontal: "━",
    row_cross: "╋",
    row_right: "┫",
    foot_row_left: "┣",
    foot_row_horizontal: "━",
    foot_row_cross: "╋",
    foot_row_right: "┫",
    foot_left: "┃",
    foot_vertical: "┃",
    foot_right: "┃",
    bottom_left: "┗",
    bottom: "━",
    bottom_divider: "┻",
    bottom_right: "┛",
  },
};

/**
 * A panel that draws a border around its contents.
 */
class Panel {
  /**
   * @param {object|string} renderable The content.
   * @param {object} [opts] Panel options.
   * @param {object} [opts.box] The box characters.
   * @param {string|Text} [opts.title] The panel title.
   * @param {string} [opts.titleAlign] The title alignment.
   * @param {boolean} [opts.expand] Whether the panel expands to the full width.
   * @param {number|number[]} [opts.padding] The padding inside the panel.
   * @param {number} [opts.width] An explicit panel width.
   * @param {number} [opts.titlePadding] Padding added around the title text.
   */
  constructor(
    renderable,
    {
      box = BOXES.ROUNDED,
      title = null,
      titleAlign = "center",
      expand = true,
      padding = [0, 1],
      width = null,
      titlePadding = 1,
    } = {},
  ) {
    this.renderable = renderable;
    this.box = box;
    this.title = title;
    this.titleAlign = titleAlign;
    this.expand = expand;
    this.padding = padding;
    this.width = width;
    this.titlePadding = titlePadding;
  }

  /**
   * The title as rich renders it: newlines replaced, tabs expanded, padded.
   *
   * @returns {Text|null} The title text or null.
   */
  get _title() {
    if (!this.title) return null;
    const titleText = this.title instanceof Text ? this.title.copy() : new Text(String(this.title));
    titleText.end = "";
    titleText.plain = titleText.plain.replace(/\n/g, " ");
    titleText.noWrap = true;
    titleText.expandTabs();
    if (this.titlePadding === 0) return titleText;
    const pad = " ".repeat(this.titlePadding);
    return new Text("").join([new Text(pad), titleText, new Text(pad)]);
  }

  /**
   * Render the panel.
   *
   * @param {ConsoleLike} console The console.
   * @param {ConsoleOptions} options The options.
   * @returns {string[]} The rendered lines.
   */
  render(console, options) {
    const [padTop, padRight, padBottom, padLeft] = this._unpackPadding();
    const innerPad = [padTop, padRight, padBottom, padLeft];
    const hasPadding = innerPad.some((p) => p !== 0);
    const inner = hasPadding ? new Padding(this.renderable, innerPad) : this.renderable;

    let width = this.width === null ? options.maxWidth : Math.min(options.maxWidth, this.width);
    const box = this.box;

    const titleText = this._title;

    let childWidth;
    if (this.expand) {
      childWidth = width - 2;
    } else {
      childWidth = Measurement.get(console, options.updateWidth(width - 2), inner).maximum;
    }
    if (titleText !== null) {
      childWidth = Math.min(options.maxWidth - 2, Math.max(childWidth, titleText.cellLen + 2));
    }
    width = childWidth + 2;

    const childOptions = options.update({ maxWidth: childWidth, height: null });
    const lines = console.renderLines(inner, childOptions, true);

    /** @type {string[]} */
    const output = [];

    if (titleText === null || width <= 4) {
      output.push(this._getTop([width - 2], box));
    } else {
      const alignedTitle = this._alignText(titleText, width - 4, this.titleAlign, box.top);
      output.push(box.top_left + box.top + alignedTitle + box.top + box.top_right);
    }

    for (const line of lines) {
      output.push(box.mid_left + line + box.mid_right);
    }

    output.push(this._getBottom([width - 2], box));
    return output;
  }

  /**
   * Render the panel's top border.
   *
   * @param {number[]} widths The inner widths.
   * @param {object} box The box characters.
   * @returns {string} The border line.
   */
  _getTop(widths, box) {
    let result = box.top_left;
    widths.forEach((w, i) => {
      result += box.top.repeat(Math.max(0, w));
      if (i < widths.length - 1) result += box.top_divider;
    });
    result += box.top_right;
    return result;
  }

  /**
   * Render the panel's bottom border.
   *
   * @param {number[]} widths The inner widths.
   * @param {object} box The box characters.
   * @returns {string} The border line.
   */
  _getBottom(widths, box) {
    let result = box.bottom_left;
    widths.forEach((w, i) => {
      result += box.bottom.repeat(Math.max(0, w));
      if (i < widths.length - 1) result += box.bottom_divider;
    });
    result += box.bottom_right;
    return result;
  }

  /**
   * Align the title text to the given width with the border character.
   *
   * @param {Text} text The title text.
   * @param {number} width The target width.
   * @param {string} align The alignment method.
   * @param {string} character The fill character.
   * @returns {string} The aligned title.
   */
  _alignText(text, width, align, character) {
    const copy = text.copy();
    copy.truncate(width);
    const excessSpace = width - cellLen(copy.plain);
    if (excessSpace > 0) {
      if (align === "left") return copy.plain + character.repeat(excessSpace);
      if (align === "center") {
        const left = Math.floor(excessSpace / 2);
        return (
          character.repeat(left) + copy.plain + character.repeat(excessSpace - left)
        );
      }
      return character.repeat(excessSpace) + copy.plain;
    }
    return copy.plain;
  }

  /**
   * Unpack the panel padding.
   *
   * @returns {[number, number, number, number]} The padding.
   */
  _unpackPadding() {
    const p = this.padding;
    if (typeof p === "number") return [p, p, p, p];
    if (p.length === 1) return [p[0], p[0], p[0], p[0]];
    if (p.length === 2) return [p[0], p[1], p[0], p[1]];
    return [p[0], p[1], p[2], p[3]];
  }
}

module.exports = { Panel, BOXES };
