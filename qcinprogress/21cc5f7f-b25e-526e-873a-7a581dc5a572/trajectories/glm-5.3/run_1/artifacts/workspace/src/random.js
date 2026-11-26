// Random color generation, ported from `src/random.rs`.
//
// The random numbers come from the operating system, like the thread-local
// random number generator that the original uses.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { Color } from './color.js';

/**
 * A uniformly distributed random number in `[0, 1)`.
 *
 * @returns {number}
 */
export function randomFloat() {
  const buffer = new Uint32Array(2);
  globalThis.crypto.getRandomValues(buffer);
  // 53 bits of randomness, like `rand`'s `random::<f64>()`.
  return (buffer[0] * 2 ** 21 + (buffer[1] >>> 11)) / 2 ** 53;
}

/**
 * A uniformly distributed random byte.
 *
 * @returns {number}
 */
export function randomU8() {
  const buffer = new Uint8Array(1);
  globalThis.crypto.getRandomValues(buffer);
  return buffer[0];
}

/**
 * A uniformly distributed random boolean.
 *
 * @returns {boolean}
 */
export function randomBool() {
  return randomU8() < 128;
}

/**
 * Generate a color with random hue, a random saturation between 0.2 and 0.8
 * and a random lightness between 0.3 and 0.7.
 *
 * @returns {Color}
 */
function vivid() {
  const hue = randomFloat() * 360.0;
  const saturation = 0.2 + 0.6 * randomFloat();
  const lightness = 0.3 + 0.4 * randomFloat();
  return Color.fromHsl(hue, saturation, lightness);
}

/**
 * Generate a color sampled uniformly from the RGB cube.
 *
 * @returns {Color}
 */
function uniformRgb() {
  return Color.fromRgb(randomU8(), randomU8(), randomU8());
}

/**
 * Generate a random gray tone.
 *
 * @returns {Color}
 */
function uniformGray() {
  return Color.graytone(randomFloat());
}

/**
 * Generate a color with a fixed lightness and chroma but a random hue.
 *
 * @returns {Color}
 */
function uniformHueLch() {
  return Color.fromLch(70.0, 35.0, 360.0 * randomFloat(), 1.0);
}

/** The randomization strategies of the `random` command. */
export const randomStrategies = {
  vivid,
  rgb: uniformRgb,
  gray: uniformGray,
  lch_hue: uniformHueLch,
};
