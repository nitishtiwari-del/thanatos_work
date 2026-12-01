// The color output helpers of the `pastel` command, ported from
// `src/cli/output.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { Config } from './config.js';
import { Canvas } from './hdcanvas.js';
import { similarColors } from './utility.js';
import { Color, Format } from '../color.js';
import { Style } from '../ansi.js';

/** Writes the output of the color commands. */
export class Output {
  /**
   * @param {NodeJS.WritableStream} handle
   */
  constructor(handle) {
    this.handle = handle;
    this.colorsShown = 0;
  }

  /**
   * Show a color on a terminal: a checkerboard with a color panel and the
   * closest color names.
   *
   * @param {Config} config
   * @param {Color} color
   */
  showColorTty(config, color) {
    const checkerboardSize = 16;
    const colorPanelSize = 12;

    const checkerboardPositionY = 0;
    const checkerboardPositionX = config.padding;
    const colorPanelPositionY = checkerboardPositionY + (checkerboardSize - colorPanelSize) / 2;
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
    canvas.drawRect(colorPanelPositionY, colorPanelPositionX, colorPanelSize, colorPanelSize, color);

    let textYOffset = 0;
    const similar = similarColors(color);

    for (const [i, nc] of similar.slice(0, 3).entries()) {
      if (nc.color.equals(color)) {
        canvas.drawText(textPositionY, textPositionX, `Name: ${nc.name}`);
        textYOffset = 2;
        continue;
      }

      canvas.drawText(textPositionY + 10 + 2 * i, textPositionX + 7, nc.name);
      canvas.drawRect(textPositionY + 10 + 2 * i, textPositionX + 1, 2, 5, nc.color);
    }

    canvas.drawText(
      textPositionY + 0 + textYOffset,
      textPositionX,
      `Hex: ${color.toRgbHexString(true)}`,
    );
    canvas.drawText(
      textPositionY + 2 + textYOffset,
      textPositionX,
      `RGB: ${color.toRgbString(Format.Spaces)}`,
    );
    canvas.drawText(
      textPositionY + 4 + textYOffset,
      textPositionX,
      `HSL: ${color.toHslString(Format.Spaces)}`,
    );

    canvas.drawText(textPositionY + 8 + textYOffset, textPositionX, 'Most similar:');

    canvas.print(this.handle);
  }

  /**
   * Show a color: as a panel on a terminal, as an HSL string otherwise.
   *
   * @param {Config} config
   * @param {Color} color
   */
  showColor(config, color) {
    if (config.interactiveMode) {
      if (this.colorsShown < 1) {
        this.handle.write('\n');
      }
      this.showColorTty(config, color);
      this.handle.write('\n');
    } else {
      this.handle.write(`${color.toHslString(Format.NoSpaces)}\n`);
    }
    this.colorsShown += 1;
  }
}
