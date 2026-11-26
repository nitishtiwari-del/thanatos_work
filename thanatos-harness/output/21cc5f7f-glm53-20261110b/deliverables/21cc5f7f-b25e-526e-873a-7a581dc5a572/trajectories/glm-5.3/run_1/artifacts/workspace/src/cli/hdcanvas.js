// A character grid that can be drawn on with colors, ported from
// `src/cli/hdcanvas.rs`.
//
// The canvas stores one color per half-row: two vertically adjacent pixels are
// rendered with a single half-block character, so that the drawing has twice
// the vertical resolution of the terminal.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { Brush, Style } from '../ansi.js';
import { Color } from '../color.js';

/** A character grid with colored pixels. */
export class Canvas {
  /**
   * @param {number} height - in pixels, twice the number of text rows
   * @param {number} width - in characters
   * @param {Brush} brush
   */
  constructor(height, width, brush) {
    if (height % 2 !== 0) {
      throw new Error('Canvas height must be even');
    }
    this.height = height;
    this.width = width;
    /** @type {(Color|null)[]} */
    this.pixels = new Array(height * width).fill(null);
    /** @type {(string|null)[]} */
    this.chars = new Array((height / 2) * width).fill(null);
    this.brush = brush;
  }

  /**
   * @param {number} row
   * @param {number} col
   * @returns {number}
   */
  pixelIndex(row, col) {
    return row * this.width + col;
  }

  /**
   * @param {number} row
   * @param {number} col
   * @returns {number}
   */
  charIndex(row, col) {
    return row * this.width + col;
  }

  /**
   * Fill a rectangle with the given color, alpha compositing over the backdrop.
   *
   * @param {number} row
   * @param {number} col
   * @param {number} height
   * @param {number} width
   * @param {Color} color
   */
  drawRect(row, col, height, width, color) {
    for (let i = 0; i < height; i += 1) {
      for (let j = 0; j < width; j += 1) {
        const index = this.pixelIndex(row + i, col + j);
        const backdrop = this.pixels[index];
        this.pixels[index] = backdrop === null ? color : backdrop.composite(color);
      }
    }
  }

  /**
   * Fill a rectangle with an alternating checkerboard pattern.
   *
   * @param {number} row
   * @param {number} col
   * @param {number} height
   * @param {number} width
   * @param {Color} dark
   * @param {Color} light
   */
  drawCheckerboard(row, col, height, width, dark, light) {
    for (let i = 0; i < height; i += 1) {
      for (let j = 0; j < width; j += 1) {
        this.pixels[this.pixelIndex(row + i, col + j)] = (i + j) % 2 === 0 ? dark : light;
      }
    }
  }

  /**
   * Draw a line of text. The row must be even.
   *
   * @param {number} row
   * @param {number} col
   * @param {string} text
   */
  drawText(row, col, text) {
    if (row % 2 !== 0) {
      throw new Error('Canvas text row must be even');
    }
    for (const [j, char] of [...text].entries()) {
      this.chars[this.charIndex(row / 2, col + j)] = char;
    }
  }

  /**
   * Render the canvas: characters take precedence over pixels, and two
   * vertically adjacent pixels of different colors are rendered as a half
   * block character.
   *
   * @param {NodeJS.WritableStream} out
   */
  print(out) {
    for (let iDiv2 = 0; iDiv2 < this.height / 2; iDiv2 += 1) {
      for (let j = 0; j < this.width; j += 1) {
        const char = this.chars[this.charIndex(iDiv2, j)];
        if (char !== null) {
          out.write(char);
          continue;
        }
        const top = this.pixels[this.pixelIndex(2 * iDiv2, j)];
        const bottom = this.pixels[this.pixelIndex(2 * iDiv2 + 1, j)];
        if (top !== null && bottom !== null) {
          const style = new Style();
          style.foreground(top);
          style.on(bottom);
          out.write(this.brush.paint(top.equals(bottom) ? ' ' : '▀', style));
        } else if (top !== null) {
          const style = new Style();
          style.foreground(top);
          out.write(this.brush.paint('▀', style));
        } else if (bottom !== null) {
          const style = new Style();
          style.foreground(bottom);
          out.write(this.brush.paint('▄', style));
        } else {
          out.write(' ');
        }
      }
      out.write('\n');
    }
  }
}
