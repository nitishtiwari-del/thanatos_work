"use strict";

/** A box drawing character set, as rich's `Box`. */
class Box {
  /** @param {string} boxText The eight line box definition used by rich. */
  constructor(boxText) {
    const lines = boxText.split("\n");
    [this.topLeft, this.top, this.topDivider, this.topRight] = Array.from(lines[0]);
    [this.headLeft, this.head, this.headVertical, this.headRight] = Array.from(lines[1]);
    [this.headRowLeft, this.headRowHorizontal, this.headRowCross, this.headRowRight] = Array.from(lines[2]);
    [this.midLeft, this.mid, this.midVertical, this.midRight] = Array.from(lines[3]);
    [this.rowLeft, this.rowHorizontal, this.rowCross, this.rowRight] = Array.from(lines[4]);
    [this.footRowLeft, this.footRowHorizontal, this.footRowCross, this.footRowRight] = Array.from(lines[5]);
    [this.footLeft, this.foot, this.footVertical, this.footRight] = Array.from(lines[6]);
    [this.bottomLeft, this.bottom, this.bottomDivider, this.bottomRight] = Array.from(lines[7]);
  }

  /**
   * The top border of a box with the given column widths.
   *
   * @param {number[]} widths Column widths.
   * @returns {string} The rendered border.
   */
  getTop(widths) {
    const parts = [this.topLeft];
    widths.forEach((width, index) => {
      parts.push(this.top.repeat(Math.max(0, width)));
      if (index !== widths.length - 1) parts.push(this.topDivider);
    });
    parts.push(this.topRight);
    return parts.join("");
  }

  /**
   * The bottom border of a box with the given column widths.
   *
   * @param {number[]} widths Column widths.
   * @returns {string} The rendered border.
   */
  getBottom(widths) {
    const parts = [this.bottomLeft];
    widths.forEach((width, index) => {
      parts.push(this.bottom.repeat(Math.max(0, width)));
      if (index !== widths.length - 1) parts.push(this.bottomDivider);
    });
    parts.push(this.bottomRight);
    return parts.join("");
  }
}

const ROUNDED = new Box("╭─┬╮\n│ ││\n├─┼┤\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n╰─┴╯\n");
const SQUARE = new Box("┌─┬┐\n│ ││\n├─┼┤\n│ ││\n├─┼┤\n├─┼┤\n│ ││\n└─┴┘\n");
const HEAVY = new Box("┏━┳┓\n┃ ┃┃\n┣━╋┫\n┃ ┃┃\n┣━╋┫\n┣━╋┫\n┃ ┃┃\n┗━┻┛\n");
const DOUBLE = new Box("╔═╦╗\n║ ║║\n╠═╬╣\n║ ║║\n╠═╬╣\n╠═╬╣\n║ ║║\n╚═╩╝\n");
const ASCII = new Box("+--+\n| ||\n|-+|\n| ||\n|-+|\n|-+|\n| ||\n+--+\n");
const SIMPLE = new Box("    \n    \n ── \n    \n    \n ── \n    \n    \n");

const BOXES = { ROUNDED, SQUARE, HEAVY, DOUBLE, ASCII, SIMPLE };

/**
 * Look up a box by name as rich-click's `get_box` does.
 *
 * @param {string|Box|null} box A box or its name.
 * @returns {Box|null} The box.
 */
function getBox(box) {
  if (box === null || box === undefined) return null;
  if (box instanceof Box) return box;
  const found = BOXES[String(box).toUpperCase()];
  if (!found) throw new Error(`Invalid box style: ${box}`);
  return found;
}

module.exports = { Box, ROUNDED, SQUARE, HEAVY, DOUBLE, ASCII, SIMPLE, getBox };
