// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import assert from 'node:assert/strict';

/**
 * Assert that two colors are equal, comparing them the way the library does:
 * by their integer RGB values.
 *
 * @param {import('../src/index.js').Color} actual
 * @param {import('../src/index.js').Color} expected
 * @param {string} [message]
 */
export function assertColorEqual(actual, expected, message) {
  assert.ok(
    actual.equals(expected),
    message ??
      `expected ${expected.toRGBHexString(true)} but got ${actual.toRGBHexString(true)}`,
  );
}

/**
 * Assert that two colors are not equal.
 *
 * @param {import('../src/index.js').Color} actual
 * @param {import('../src/index.js').Color} expected
 */
export function assertColorNotEqual(actual, expected) {
  assert.ok(
    !actual.equals(expected),
    `expected a color other than ${expected.toRGBHexString(true)}`,
  );
}

/**
 * Assert that two colors differ by at most one in every RGB channel.
 *
 * @param {import('../src/index.js').Color} actual
 * @param {import('../src/index.js').Color} expected
 */
export function assertColorAlmostEqual(actual, expected) {
  const a = actual.toRGBA();
  const b = expected.toRGBA();
  for (const channel of ['r', 'g', 'b']) {
    assert.ok(
      Math.abs(a[channel] - b[channel]) <= 1,
      `channel ${channel}: ${a[channel]} is not within 1 of ${b[channel]}`,
    );
  }
}

/**
 * Assert that two numbers agree to within a relative tolerance.
 *
 * @param {number} actual
 * @param {number} expected
 * @param {number} [maxRelative]
 */
export function assertRelativeEqual(actual, expected, maxRelative = 1e-6) {
  if (actual === expected) {
    return;
  }
  const scale = Math.max(Math.abs(actual), Math.abs(expected));
  assert.ok(
    Math.abs(actual - expected) <= maxRelative * scale,
    `${actual} is not within a relative ${maxRelative} of ${expected}`,
  );
}
