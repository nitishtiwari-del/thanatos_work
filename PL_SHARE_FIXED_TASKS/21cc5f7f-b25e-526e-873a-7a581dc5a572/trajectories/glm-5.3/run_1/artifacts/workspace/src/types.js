// Shared value types, ported from the original `pastel` library
// (`src/types.rs`).
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { modPositive } from './helper.js';

/**
 * A hue angle in degrees, kept unclipped so that hue rotations can be applied
 * repeatedly without losing precision. The value 360 is returned as-is.
 */
export class Hue {
  /**
   * @param {number} degrees - unclipped angle in degrees
   */
  constructor(degrees) {
    this.unclipped = degrees;
  }

  /**
   * The hue angle normalized to the range [0, 360].
   *
   * @returns {number}
   */
  value() {
    if (this.unclipped === 360.0) {
      return 360.0;
    }
    return modPositive(this.unclipped, 360.0);
  }

  /**
   * @param {Hue} other
   * @returns {boolean}
   */
  equals(other) {
    return this.value() === other.value();
  }
}
