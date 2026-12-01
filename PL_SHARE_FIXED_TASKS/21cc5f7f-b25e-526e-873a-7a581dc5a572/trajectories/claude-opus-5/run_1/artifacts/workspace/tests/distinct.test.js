// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { test } from 'node:test';

import {
  DistanceMetric,
  OptimizationMode,
  OptimizationTarget,
  SimulatedAnnealing,
  rearrangeSequence,
} from '../src/distinct.js';
import { Color } from '../src/index.js';
import { Rng } from '../src/random.js';
import { assertColorEqual } from './helpers.js';

/** A generator with a fixed sequence of bits, so that runs are reproducible. */
class SeededRng extends Rng {
  /**
   * @param {bigint} seed
   */
  constructor(seed) {
    super();
    /** @type {bigint} */
    this.state = seed | 1n;
  }

  /** @returns {bigint} */
  nextU64() {
    // A 64-bit linear congruential generator; its quality does not matter here,
    // only that it is deterministic.
    this.state = (this.state * 6364136223846793005n + 1442695040888963407n) & 0xffffffffffffffffn;
    return this.state;
  }
}

test('rearranging a sequence maximizes the distance to the predecessors', () => {
  const colors = [
    Color.white(),
    Color.graytone(0.25),
    Color.graytone(0.5),
    Color.graytone(0.8),
    Color.black(),
  ];

  rearrangeSequence(colors, DistanceMetric.CIE76);

  const expected = [
    Color.white(),
    Color.black(),
    Color.graytone(0.5),
    Color.graytone(0.25),
    Color.graytone(0.8),
  ];
  for (const [index, color] of colors.entries()) {
    assertColorEqual(color, expected[index]);
  }
});

test('fixed colors are never changed', () => {
  const colors = [Color.red(), Color.olive(), Color.yellow()];

  const simulation = new SimulatedAnnealing(
    colors,
    {
      initialTemperature: 3.0,
      coolingRate: 0.95,
      numIterations: 100,
      optTarget: OptimizationTarget.Min,
      optMode: OptimizationMode.Local,
      distanceMetric: DistanceMetric.CIE76,
      numFixedColors: 3,
    },
    new SeededRng(21n),
  );
  simulation.run(() => {});

  for (const [index, color] of simulation.getColors().entries()) {
    assertColorEqual(color, colors[index]);
  }
});

test('the first color stays fixed while the second is optimized', () => {
  const simulation = new SimulatedAnnealing(
    [Color.red(), Color.yellow()],
    {
      initialTemperature: 3.0,
      coolingRate: 0.95,
      numIterations: 100,
      optTarget: OptimizationTarget.Min,
      optMode: OptimizationMode.Local,
      distanceMetric: DistanceMetric.CIE76,
      numFixedColors: 1,
    },
    new SeededRng(42n),
  );
  simulation.run(() => {});

  assertColorEqual(simulation.getColors()[0], Color.red());
});
