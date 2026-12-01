// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

/**
 * Randomization strategies for generating colors.
 *
 * The original uses the `rand` crate's thread-local generator, which is seeded
 * from the operating system. The generator below plays the same role: it is
 * seeded from `crypto.randomFillSync` and exposes the handful of primitives the
 * strategies need.
 */

import { randomFillSync } from 'node:crypto';

import { Color } from './index.js';

/** A random number generator seeded from the operating system. */
export class Rng {
  constructor() {
    /** @type {Uint8Array} */
    this.buffer = new Uint8Array(8);
    /** @type {DataView} */
    this.view = new DataView(this.buffer.buffer);
  }

  /**
   * @returns {bigint} 64 uniformly distributed random bits
   */
  nextU64() {
    randomFillSync(this.buffer);
    return this.view.getBigUint64(0);
  }

  /**
   * @returns {number} a uniformly distributed float in [0, 1)
   */
  nextFloat() {
    return Number(this.nextU64() >> 11n) * 2 ** -53;
  }

  /**
   * @returns {number} a uniformly distributed byte
   */
  nextByte() {
    return Number(this.nextU64() & 0xffn);
  }

  /**
   * @returns {boolean} a uniformly distributed boolean
   */
  nextBool() {
    return (this.nextU64() & 1n) === 1n;
  }

  /**
   * @returns {number} a uniformly distributed signed 32-bit integer
   */
  nextI32() {
    return Number(BigInt.asIntN(32, this.nextU64()));
  }

  /**
   * @param {number} low inclusive lower bound
   * @param {number} high exclusive upper bound
   * @returns {number} a uniformly distributed integer in [low, high)
   */
  nextRange(low, high) {
    return low + Number(this.nextU64() % BigInt(high - low));
  }
}

/** The shared generator, mirroring `rand::rng()`. */
export const defaultRng = new Rng();

/**
 * The randomization strategies, keyed by their command-line name.
 *
 * @type {Record<string, (rng: Rng) => Color>}
 */
export const strategies = {
  /** Random hue with limited saturation and lightness values. */
  vivid: (rng) => {
    const hue = rng.nextFloat() * 360;
    const saturation = 0.2 + 0.6 * rng.nextFloat();
    const lightness = 0.3 + 0.4 * rng.nextFloat();
    return Color.fromHSL(hue, saturation, lightness);
  },

  /** Uniform sampling in RGB space. */
  rgb: (rng) => Color.fromRGB(rng.nextByte(), rng.nextByte(), rng.nextByte()),

  /** A uniformly random gray tone. */
  gray: (rng) => Color.graytone(rng.nextFloat()),

  /** Random hue with fixed lightness and chroma. */
  lch_hue: (rng) => Color.fromLCh(70, 35, 360 * rng.nextFloat(), 1),
};
