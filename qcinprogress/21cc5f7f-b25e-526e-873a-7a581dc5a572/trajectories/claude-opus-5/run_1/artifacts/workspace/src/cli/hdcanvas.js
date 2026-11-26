// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { ansiStyle } from '../ansi.js';

/**
 * A character grid that draws two vertical pixels per cell using the half block
 * characters `▀` and `▄`.
 */
export class Canvas {
  /**
   * @param {number} height must be even
   * @param {number} width
   * @param {import('../ansi.js').Brush} brush
   */
  constructor(height, width, brush) {
    /** @type {number} */
    this.height = height;
    /** @type {number} */
    this.width = width;
    /** @type {(import('../index.js').Color|null)[]} */
    this.pixels = new Array(height * width).fill(null);
    /** @type {(string|null)[]} */
    this.chars = new Array((height / 2) * width).fill(null);
    /** @type {import('../ansi.js').Brush} */
    this.brush = brush;
  }

  /**
   * @param {number} row
   * @param {number} col
   * @param {number} height
   * @param {number} width
   * @param {import('../index.js').Color} color
   */
  drawRect(row, col, height, width, color) {
    for (let i = 0; i < height; i += 1) {
      for (let j = 0; j < width; j += 1) {
        const index = (row + i) * this.width + col + j;
        const backdrop = this.pixels[index];
        this.pixels[index] = backdrop === null ? color.clone() : backdrop.composite(color);
      }
    }
  }

  /**
   * @param {number} row
   * @param {number} col
   * @param {number} height
   * @param {number} width
   * @param {import('../index.js').Color} dark
   * @param {import('../index.js').Color} light
   */
  drawCheckerboard(row, col, height, width, dark, light) {
    for (let i = 0; i < height; i += 1) {
      for (let j = 0; j < width; j += 1) {
        const color = (i + j) % 2 === 0 ? dark : light;
        this.pixels[(row + i) * this.width + col + j] = color.clone();
      }
    }
  }

  /**
   * @param {number} row must be even
   * @param {number} col
   * @param {string} text
   */
  drawText(row, col, text) {
    let offset = 0;
    for (const character of text) {
      this.chars[(row / 2) * this.width + col + offset] = character;
      offset += 1;
    }
  }

  /**
   * Render the canvas.
   *
   * The kitty terminal has a feature text_fg_override_threshold that checks the
   * difference in luminosity between text and background and changes the text
   * to black or white to make it readable if the luminosity difference
   * percentage is below the specified threshold. Using block characters for
   * graphics display can trigger this, causing black or white lines or blocks,
   * if the color is the same or too close. The checkerboard should be ok unless
   * the threshold is set fairly high.
   *
   * @param {import('./streams.js').StreamWriter} out
   */
  print(out) {
    for (let halfRow = 0; halfRow < this.height / 2; halfRow += 1) {
      for (let j = 0; j < this.width; j += 1) {
        const character = this.chars[halfRow * this.width + j];
        if (character !== null) {
          out.write(character);
          continue;
        }

        const top = this.pixels[2 * halfRow * this.width + j];
        const bottom = this.pixels[(2 * halfRow + 1) * this.width + j];

        if (top !== null && bottom !== null) {
          const glyph = top.equals(bottom) ? ' ' : '▀';
          out.write(this.brush.paint(glyph, ansiStyle(top).on(bottom)));
        } else if (top !== null) {
          out.write(this.brush.paint('▀', top));
        } else if (bottom !== null) {
          out.write(this.brush.paint('▄', bottom));
        } else {
          out.write(' ');
        }
      }
      out.writeLine();
    }
  }
}
