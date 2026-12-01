// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { Color, Format } from '../index.js';
import { Canvas } from './hdcanvas.js';
import { similarColors } from './utility.js';

/** Prints colors, either as a panel on a terminal or as one line of text. */
export class Output {
  /**
   * @param {import('./streams.js').StreamWriter} handle
   */
  constructor(handle) {
    /** @type {import('./streams.js').StreamWriter} */
    this.handle = handle;
    /** @type {number} */
    this.colorsShown = 0;
  }

  /**
   * Draw the interactive color panel.
   *
   * @param {import('./config.js').Config} config
   * @param {Color} color
   */
  showColorTty(config, color) {
    const checkerboardSize = 16;
    const colorPanelSize = 12;

    const checkerboardPositionY = 0;
    const checkerboardPositionX = config.padding;
    const colorPanelPositionY =
      checkerboardPositionY + (checkerboardSize - colorPanelSize) / 2;
    const colorPanelPositionX = config.padding + (checkerboardSize - colorPanelSize) / 2;
    const textPositionX = checkerboardSize + 2 * config.padding;
    const textPositionY = 0;

    const canvas = new Canvas(checkerboardSize, 60, config.brush);
    canvas.drawCheckerboard(
      checkerboardPositionY,
      checkerboardPositionX,
      checkerboardSize,
      checkerboardSize,
      Color.graytone(0.94),
      Color.graytone(0.71),
    );
    canvas.drawRect(
      colorPanelPositionY,
      colorPanelPositionX,
      colorPanelSize,
      colorPanelSize,
      color,
    );

    let textYOffset = 0;
    const similar = similarColors(color);

    for (const [i, namedColor] of similar.slice(0, 3).entries()) {
      if (namedColor.color.equals(color)) {
        canvas.drawText(textPositionY, textPositionX, `Name: ${namedColor.name}`);
        textYOffset = 2;
        continue;
      }

      canvas.drawText(textPositionY + 10 + 2 * i, textPositionX + 7, namedColor.name);
      canvas.drawRect(
        textPositionY + 10 + 2 * i,
        textPositionX + 1,
        2,
        5,
        namedColor.color,
      );
    }

    canvas.drawText(
      textPositionY + textYOffset,
      textPositionX,
      `Hex: ${color.toRGBHexString(true)}`,
    );
    canvas.drawText(
      textPositionY + 2 + textYOffset,
      textPositionX,
      `RGB: ${color.toRGBString(Format.Spaces)}`,
    );
    canvas.drawText(
      textPositionY + 4 + textYOffset,
      textPositionX,
      `HSL: ${color.toHSLString(Format.Spaces)}`,
    );

    canvas.drawText(textPositionY + 8 + textYOffset, textPositionX, 'Most similar:');

    canvas.print(this.handle);
  }

  /**
   * @param {import('./config.js').Config} config
   * @param {Color} color
   */
  showColor(config, color) {
    if (config.interactiveMode) {
      if (this.colorsShown < 1) {
        this.handle.writeLine();
      }
      this.showColorTty(config, color);
      this.handle.writeLine();
    } else {
      this.handle.writeLine(color.toHSLString(Format.NoSpaces));
    }
    this.colorsShown += 1;
  }
}
