// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { modPositive } from './helper.js';

/** The hue of a color, represented by an angle (degrees). */
export class Hue {
  /**
   * @param {number} unclipped
   */
  constructor(unclipped) {
    /** @type {number} */
    this.unclipped = unclipped;
  }

  /**
   * @param {number} unclipped
   * @returns {Hue}
   */
  static from(unclipped) {
    return new Hue(unclipped);
  }

  /**
   * Return a hue value in the interval [0, 360].
   *
   * @returns {number}
   */
  value() {
    if (this.unclipped === 360) {
      return this.unclipped;
    }
    return modPositive(this.unclipped, 360);
  }
}
