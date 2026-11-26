// The shared configuration of the `pastel` command, ported from
// `src/cli/config.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { Brush } from '../ansi.js';

/** The configuration shared by all subcommands. */
export class Config {
  /**
   * @param {object} options
   * @param {Brush} options.brush
   * @param {boolean} options.interactiveMode
   * @param {string | null} options.colorpicker
   */
  constructor(options) {
    /** Padding around the color panels and spectra. */
    this.padding = 2;
    /** Width of the color picker spectrum. */
    this.colorpickerWidth = 48;
    /** Width of the color check panels. */
    this.colorcheckWidth = 8;
    this.colorpicker = options.colorpicker;
    this.interactiveMode = options.interactiveMode;
    this.brush = options.brush;
  }
}
