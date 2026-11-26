// Unit tests of the distinct-color optimizer, ported from the tests in
// `src/distinct.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { Color } from '../src/color.js';
import {
  DistanceMetric,
  OptimizationMode,
  OptimizationTarget,
  SimulationParameters,
  SimulatedAnnealing,
  rearrangeSequence,
} from '../src/distinct.js';

test('rearrange sequence', () => {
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
  for (let i = 0; i < expected.length; i += 1) {
    assert.ok(colors[i].equals(expected[i]), `color ${i}`);
  }
});

test('distinct all fixed colors', () => {
  const colors = [Color.red(), Color.olive(), Color.yellow()];

  const sim = new SimulatedAnnealing(
    colors,
    new SimulationParameters({
      initialTemperature: 3.0,
      coolingRate: 0.95,
      numIterations: 100,
      optTarget: OptimizationTarget.Min,
      optMode: OptimizationMode.Local,
      distanceMetric: DistanceMetric.CIE76,
      numFixedColors: 3,
    }),
  );
  sim.run(() => {});

  assert.ok(sim.colors[0].equals(Color.red()));
  assert.ok(sim.colors[1].equals(Color.olive()));
  assert.ok(sim.colors[2].equals(Color.yellow()));
});

test('distinct keeps fixed colors', () => {
  const colors = [Color.red(), Color.yellow()];

  const sim = new SimulatedAnnealing(
    colors,
    new SimulationParameters({
      initialTemperature: 3.0,
      coolingRate: 0.95,
      numIterations: 100,
      optTarget: OptimizationTarget.Min,
      optMode: OptimizationMode.Local,
      distanceMetric: DistanceMetric.CIE76,
      numFixedColors: 1,
    }),
  );
  sim.run(() => {});

  assert.ok(sim.colors[0].equals(Color.red()));
});
