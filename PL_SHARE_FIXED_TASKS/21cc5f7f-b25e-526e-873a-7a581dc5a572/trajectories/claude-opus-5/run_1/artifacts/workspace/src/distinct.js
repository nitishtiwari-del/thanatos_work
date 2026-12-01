// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

/**
 * Generation of visually distinct color sets by simulated annealing.
 */

import * as deltaE from './delta-e.js';
import { asI32 } from './number.js';
import { Color } from './index.js';
import { defaultRng, strategies } from './random.js';

const SCALAR_MAX = Number.MAX_VALUE;
const USIZE_MAX = Number.MAX_SAFE_INTEGER;
const I32_MAX = 2147483647;
const I32_MIN = -2147483648;

/** The distance metrics that can be used to compare colors. */
export const DistanceMetric = Object.freeze({
  CIE76: 'CIE76',
  CIEDE2000: 'CIEDE2000',
});

/** What the optimization procedure maximizes. */
export const OptimizationTarget = Object.freeze({
  Mean: 'Mean',
  Min: 'Min',
});

/** How a color is modified in an optimization step. */
export const OptimizationMode = Object.freeze({
  Global: 'Global',
  Local: 'Local',
});

/**
 * @param {string} metric one of the {@link DistanceMetric} values
 * @returns {(a: {l: number, a: number, b: number}, b: {l: number, a: number, b: number}) => number}
 */
function labDistance(metric) {
  return metric === DistanceMetric.CIE76 ? deltaE.cie76 : deltaE.ciede2000;
}

/**
 * @param {string} metric one of the {@link DistanceMetric} values
 * @returns {(a: Color, b: Color) => number}
 */
export function colorDistance(metric) {
  return metric === DistanceMetric.CIE76
    ? (c1, c2) => c1.distanceDeltaE76(c2)
    : (c1, c2) => c1.distanceDeltaE2000(c2);
}

/** The nearest-neighbour statistics of a set of colors. */
export class DistanceResult {
  /**
   * @param {{l: number, a: number, b: number}[]} labValues
   * @param {string} distanceMetric
   * @param {number} numFixedColors
   */
  constructor(labValues, distanceMetric, numFixedColors) {
    /** The closest distance between any two colors. */
    this.minClosestDistance = SCALAR_MAX;
    /** The average over all nearest-neighbor distances. */
    this.meanClosestDistance = 0;
    /** Indices of the colors that were closest to each other. */
    this.closestPair = [USIZE_MAX, USIZE_MAX];
    /** The closest distance and the index of the nearest neighbor. */
    this.closestDistances = labValues.map(() => [SCALAR_MAX, USIZE_MAX]);
    /** @type {string} */
    this.distanceMetric = distanceMetric;
    /** @type {number} */
    this.numFixedColors = numFixedColors;

    for (let i = 0; i < labValues.length; i += 1) {
      this.updateDistances(labValues, i, false);
    }
    this.updateTotals();
  }

  /** @returns {DistanceResult} a shallow copy with independent distance state */
  clone() {
    const copy = Object.create(DistanceResult.prototype);
    copy.minClosestDistance = this.minClosestDistance;
    copy.meanClosestDistance = this.meanClosestDistance;
    copy.closestPair = [...this.closestPair];
    copy.closestDistances = this.closestDistances.map((entry) => [...entry]);
    copy.distanceMetric = this.distanceMetric;
    copy.numFixedColors = this.numFixedColors;
    return copy;
  }

  /**
   * @param {{l: number, a: number, b: number}[]} labValues
   * @param {number} changedColor
   * @returns {DistanceResult}
   */
  update(labValues, changedColor) {
    const result = this.clone();
    result.updateDistances(labValues, changedColor, true);
    result.updateTotals();
    return result;
  }

  /**
   * @param {{l: number, a: number, b: number}[]} labValues
   * @param {number} color
   * @param {boolean} changed
   */
  updateDistances(labValues, color, changed) {
    this.closestDistances[color] = [SCALAR_MAX, USIZE_MAX];

    // We need to recalculate distances for nodes where the previous minimal
    // distance was with `color` but may not be anymore.
    /** @type {number[]} */
    const toRecalc = [];
    const atLab = labValues[color];
    const distance = labDistance(this.distanceMetric);

    for (let i = 0; i < labValues.length; i += 1) {
      if (i === color) {
        continue;
      }

      const dist = distance(labValues[i], atLab);

      if (dist < this.closestDistances[i][0]) {
        this.closestDistances[i] = [dist, color];
      } else if (changed && this.closestDistances[i][1] === color) {
        // `color` was the best before, but we cannot say it still is because
        // the distance between the two increased. Play it safe and recalculate.
        toRecalc.push(i);
      }

      if (dist < this.closestDistances[color][0]) {
        this.closestDistances[color] = [dist, i];
      }
    }

    for (const i of toRecalc) {
      this.updateDistances(labValues, i, false);
    }
  }

  updateTotals() {
    this.meanClosestDistance = 0;
    this.minClosestDistance = SCALAR_MAX;

    let closestPairSet = false;

    for (let i = 0; i < this.closestDistances.length; i += 1) {
      const [dist, closestIndex] = this.closestDistances[i];
      if (i < this.numFixedColors && closestIndex < this.numFixedColors) {
        continue;
      }

      this.meanClosestDistance += dist;

      // The closest pair must ignore pairs of fixed colors because we cannot
      // change them.
      if (
        (i >= this.numFixedColors || closestIndex >= this.numFixedColors) &&
        (dist < this.minClosestDistance || !closestPairSet)
      ) {
        this.closestPair = [i, closestIndex];
        closestPairSet = true;
      }

      this.minClosestDistance = Math.min(this.minClosestDistance, dist);
    }

    this.meanClosestDistance /= this.closestDistances.length - this.numFixedColors;
  }
}

/** Simulated annealing over a set of colors. */
export class SimulatedAnnealing {
  /**
   * @param {Color[]} initialColors
   * @param {{initialTemperature: number, coolingRate: number, numIterations: number, optTarget: string, optMode: string, distanceMetric: string, numFixedColors: number}} parameters
   * @param {import('./random.js').Rng} [rng]
   */
  constructor(initialColors, parameters, rng = defaultRng) {
    /** @type {Color[]} */
    this.colors = [...initialColors];
    /** @type {{l: number, a: number, b: number}[]} */
    this.labValues = this.colors.map((color) => color.toLab());
    /** @type {number} */
    this.temperature = parameters.initialTemperature;
    this.parameters = parameters;
    this.rng = rng;
  }

  /** @returns {Color[]} */
  getColors() {
    return [...this.colors];
  }

  /**
   * @param {number} channel
   * @returns {number}
   */
  modifyChannel(channel) {
    if (this.rng.nextBool()) {
      return Math.min(255, channel + (this.rng.nextByte() % 10));
    }
    return Math.max(0, channel - (this.rng.nextByte() % 10));
  }

  /**
   * @param {number} index
   * @returns {Color}
   */
  modifyColor(index) {
    if (this.parameters.optMode === OptimizationMode.Local) {
      const rgb = this.colors[index].toRGBA();
      return Color.fromRGB(
        this.modifyChannel(rgb.r),
        this.modifyChannel(rgb.g),
        this.modifyChannel(rgb.b),
      );
    }
    return strategies.rgb(this.rng);
  }

  /**
   * @param {(stats: {iteration: number, temperature: number, distanceResult: DistanceResult, colors: Color[]}) => void} callback
   * @returns {DistanceResult}
   */
  run(callback) {
    this.temperature = this.parameters.initialTemperature;

    let result = new DistanceResult(
      this.labValues,
      this.parameters.distanceMetric,
      this.parameters.numFixedColors,
    );

    if (this.parameters.numFixedColors === this.colors.length) {
      return result;
    }

    for (let iter = 0; iter < this.parameters.numIterations; iter += 1) {
      let randomIndex;
      if (this.parameters.optTarget === OptimizationTarget.Mean) {
        randomIndex = this.rng.nextRange(this.parameters.numFixedColors, this.colors.length);
      } else if (result.closestPair[0] < this.parameters.numFixedColors) {
        randomIndex = result.closestPair[1];
      } else if (result.closestPair[1] < this.parameters.numFixedColors) {
        randomIndex = result.closestPair[0];
      } else {
        randomIndex = this.rng.nextBool() ? result.closestPair[0] : result.closestPair[1];
      }

      const newColor = this.modifyColor(randomIndex);
      const newLabValues = [...this.labValues];
      newLabValues[randomIndex] = newColor.toLab();

      const newResult = result.update(newLabValues, randomIndex);

      const score =
        this.parameters.optTarget === OptimizationTarget.Mean
          ? result.meanClosestDistance
          : result.minClosestDistance;
      const newScore =
        this.parameters.optTarget === OptimizationTarget.Mean
          ? newResult.meanClosestDistance
          : newResult.minClosestDistance;

      if (newScore > score) {
        result = newResult;
        this.colors[randomIndex] = newColor;
        this.labValues = newLabValues;
      } else {
        const boltzmann = Math.exp(-(score - newScore) / this.temperature);
        if (this.rng.nextFloat() <= boltzmann) {
          result = newResult;
          this.colors[randomIndex] = newColor;
          this.labValues = newLabValues;
        }
      }

      if (iter % 5000 === 0) {
        callback({
          iteration: iter,
          temperature: this.temperature,
          distanceResult: result,
          colors: [...this.colors],
        });
      }

      if (iter % 1000 === 0) {
        this.temperature *= this.parameters.coolingRate;
      }
    }

    return result;
  }
}

/**
 * Re-arrange the sequence of colors such that the minimal difference between a
 * given color and any of its predecessors is maximized.
 *
 * Note: this is only a heuristic and will not yield optimal results (especially
 * at the end of the sequence).
 *
 * See: https://en.wikipedia.org/wiki/Farthest-first_traversal
 *
 * @param {Color[]} colors
 * @param {string} metric one of the {@link DistanceMetric} values
 */
export function rearrangeSequence(colors, metric) {
  const distance = colorDistance(metric);

  // Vector where the i-th element contains the minimum distance to the colors
  // from 0 to i-1.
  const minDistances = colors.map(() => I32_MAX);

  for (let i = 1; i < colors.length; i += 1) {
    let maxI = colors.length;
    let maxD = I32_MIN;

    for (let j = i; j < colors.length; j += 1) {
      minDistances[j] = Math.min(
        minDistances[j],
        asI32(distance(colors[j], colors[i - 1]) * 1000),
      );

      if (minDistances[j] > maxD) {
        maxI = j;
        maxD = minDistances[j];
      }
    }

    [colors[i], colors[maxI]] = [colors[maxI], colors[i]];
    [minDistances[i], minDistances[maxI]] = [minDistances[maxI], minDistances[i]];
  }
}

/**
 * Generate a set of visually distinct colors.
 *
 * @param {number} count
 * @param {string} distanceMetric
 * @param {Color[]} fixedColors
 * @param {(stats: object) => void} callback
 * @returns {{colors: Color[], distanceResult: DistanceResult}}
 */
export function distinctColors(count, distanceMetric, fixedColors, callback) {
  const numFixedColors = fixedColors.length;
  const colors = [...fixedColors];

  for (let i = numFixedColors; i < count; i += 1) {
    colors.push(strategies.rgb(defaultRng));
  }

  const annealing = new SimulatedAnnealing(colors, {
    initialTemperature: 3.0,
    coolingRate: 0.95,
    numIterations: 100000,
    optTarget: OptimizationTarget.Mean,
    optMode: OptimizationMode.Global,
    distanceMetric,
    numFixedColors,
  });

  annealing.run(callback);

  annealing.parameters.initialTemperature = 0.5;
  annealing.parameters.coolingRate = 0.98;
  annealing.parameters.numIterations = 200000;
  annealing.parameters.optTarget = OptimizationTarget.Min;
  annealing.parameters.optMode = OptimizationMode.Local;

  const distanceResult = annealing.run(callback);

  return { colors: annealing.colors, distanceResult };
}
