// Generation of visually distinct colors by simulated annealing, ported from
// `src/distinct.rs`.
//
// The optimization itself is deterministic, but the random numbers that drive
// it come from the operating system, like the original's thread-local random
// number generator.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { cie76, ciede2000 } from './delta-e.js';
import { Color } from './color.js';
import { randomStrategies, randomFloat, randomU8, randomBool } from './random.js';

/** The distance metrics of the `distinct` command. */
export const DistanceMetric = {
  CIE76: 'CIE76',
  CIEDE2000: 'CIEDE2000',
};

/** The property of the color set that the optimization maximizes. */
export const OptimizationTarget = {
  Mean: 'Mean',
  Min: 'Min',
};

/** Whether the optimization moves colors freely or only locally. */
export const OptimizationMode = {
  Global: 'Global',
  Local: 'Local',
};

/** The result of a distinct color optimization. */
export class DistanceResult {
  /**
   * @param {Lab[]} labValues
   * @param {string} distanceMetric
   * @param {number} numFixedColors
   */
  constructor(labValues, distanceMetric, numFixedColors) {
    this.closestDistances = labValues.map(() => [Number.MAX_VALUE, Number.MAX_SAFE_INTEGER]);
    this.closestPair = [Number.MAX_SAFE_INTEGER, Number.MAX_SAFE_INTEGER];
    this.meanClosestDistance = 0.0;
    this.minClosestDistance = Number.MAX_VALUE;
    this.distanceMetric = distanceMetric;
    this.numFixedColors = numFixedColors;

    for (let i = 0; i < labValues.length; i += 1) {
      this.updateDistances(labValues, i, false);
    }
    this.updateTotals();
  }

  /**
   * @param {DistanceResult} other
   * @returns {DistanceResult}
   */
  cloneFrom(other) {
    this.closestDistances = other.closestDistances.map((entry) => [...entry]);
    this.closestPair = [...other.closestPair];
    this.meanClosestDistance = other.meanClosestDistance;
    this.minClosestDistance = other.minClosestDistance;
    this.distanceMetric = other.distanceMetric;
    this.numFixedColors = other.numFixedColors;
    return this;
  }

  /**
   * @param {Lab[]} labValues
   * @param {number} changedColor
   * @returns {DistanceResult}
   */
  update(labValues, changedColor) {
    const result = new DistanceResult([], this.distanceMetric, this.numFixedColors);
    result.cloneFrom(this);
    result.updateDistances(labValues, changedColor, true);
    result.updateTotals();
    return result;
  }

  /**
   * @param {Lab[]} labValues
   * @param {number} color
   * @param {boolean} changed
   */
  updateDistances(labValues, color, changed) {
    this.closestDistances[color] = [Number.MAX_VALUE, Number.MAX_SAFE_INTEGER];

    const toRecalc = [];
    const atLab = labValues[color];

    for (let i = 0; i < labValues.length; i += 1) {
      if (i === color) {
        continue;
      }
      const dist = this.distance(labValues[i], atLab);
      if (dist < this.closestDistances[i][0]) {
        this.closestDistances[i] = [dist, color];
      } else if (changed && this.closestDistances[i][1] === color) {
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

  /**
   * Recompute the mean and minimal nearest-neighbor distances.
   */
  updateTotals() {
    this.meanClosestDistance = 0.0;
    this.minClosestDistance = Number.MAX_VALUE;

    let closestPairSet = false;

    for (const [i, [dist, closestI]] of this.closestDistances.entries()) {
      if (i < this.numFixedColors && closestI < this.numFixedColors) {
        continue;
      }

      this.meanClosestDistance += dist;

      if (
        (i >= this.numFixedColors || closestI >= this.numFixedColors) &&
        (dist < this.minClosestDistance || !closestPairSet)
      ) {
        this.closestPair = [i, closestI];
        closestPairSet = true;
      }

      this.minClosestDistance = Math.min(this.minClosestDistance, dist);
    }

    this.meanClosestDistance /= this.closestDistances.length - this.numFixedColors;
  }

  /**
   * @param {Lab} a
   * @param {Lab} b
   * @returns {number}
   */
  distance(a, b) {
    if (this.distanceMetric === DistanceMetric.CIE76) {
      return cie76(a, b);
    }
    return ciede2000(a, b);
  }
}

/** The parameters of the simulated annealing. */
export class SimulationParameters {
  /**
   * @param {object} options
   * @param {number} options.initialTemperature
   * @param {number} options.coolingRate
   * @param {number} options.numIterations
   * @param {string} options.optTarget
   * @param {string} options.optMode
   * @param {string} options.distanceMetric
   * @param {number} options.numFixedColors
   */
  constructor(options) {
    this.initialTemperature = options.initialTemperature;
    this.coolingRate = options.coolingRate;
    this.numIterations = options.numIterations;
    this.optTarget = options.optTarget;
    this.optMode = options.optMode;
    this.distanceMetric = options.distanceMetric;
    this.numFixedColors = options.numFixedColors;
  }
}

/** The simulated annealing optimizer. */
export class SimulatedAnnealing {
  /**
   * @param {Color[]} initialColors
   * @param {SimulationParameters} parameters
   */
  constructor(initialColors, parameters) {
    this.colors = [...initialColors];
    this.labValues = initialColors.map((color) => color.toLab());
    this.temperature = parameters.initialTemperature;
    this.parameters = parameters;
  }

  /**
   * @param {number} channel
   * @returns {number}
   */
  modifyChannel(channel) {
    if (randomBool()) {
      return Math.min(255, channel + (randomU8() % 10));
    }
    return Math.max(0, channel - (randomU8() % 10));
  }

  /**
   * @param {number} index
   * @returns {[Color, Lab]}
   */
  modifyColorAndLab(index) {
    let color = this.colors[index];
    if (this.parameters.optMode === OptimizationMode.Local) {
      const rgb = color.toRgba();
      color = Color.fromRgb(
        this.modifyChannel(rgb.r),
        this.modifyChannel(rgb.g),
        this.modifyChannel(rgb.b),
      );
    } else {
      color = randomStrategies.rgb();
    }
    return [color, color.toLab()];
  }

  /**
   * Run the optimization.
   *
   * @param {(stats: { iteration: number, temperature: number, distanceResult: DistanceResult, colors: Color[] }) => void} callback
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
        randomIndex =
          this.parameters.numFixedColors +
          Math.floor(randomFloat() * (this.colors.length - this.parameters.numFixedColors));
      } else if (result.closestPair[0] < this.parameters.numFixedColors) {
        randomIndex = result.closestPair[1];
      } else if (result.closestPair[1] < this.parameters.numFixedColors) {
        randomIndex = result.closestPair[0];
      } else if (randomBool()) {
        randomIndex = result.closestPair[0];
      } else {
        randomIndex = result.closestPair[1];
      }

      const [newColor, newLab] = this.modifyColorAndLab(randomIndex);
      const newLabValues = this.labValues.map((lab) => ({ ...lab }));
      newLabValues[randomIndex] = newLab;

      const newResult = result.update(newLabValues, randomIndex);

      const [score, newScore] =
        this.parameters.optTarget === OptimizationTarget.Mean
          ? [result.meanClosestDistance, newResult.meanClosestDistance]
          : [result.minClosestDistance, newResult.minClosestDistance];

      if (newScore > score) {
        result = newResult;
        this.colors[randomIndex] = newColor;
        this.labValues = newLabValues;
      } else {
        const boltzmann = Math.exp(-(score - newScore) / this.temperature);
        if (randomFloat() <= boltzmann) {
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
 * See: <https://en.wikipedia.org/wiki/Farthest-first_traversal>
 *
 * @param {Color[]} colors
 * @param {string} metric
 */
export function rearrangeSequence(colors, metric) {
  const distance = (c1, c2) =>
    metric === DistanceMetric.CIE76
      ? c1.distanceDeltaECie76(c2)
      : c1.distanceDeltaECiede2000(c2);

  const minDistances = new Array(colors.length).fill(2147483647);

  for (let i = 1; i < colors.length; i += 1) {
    let maxI = colors.length;
    let maxD = -2147483648;

    for (let j = i; j < colors.length; j += 1) {
      minDistances[j] = Math.min(
        minDistances[j],
        toI32(distance(colors[j], colors[i - 1]) * 1000.0),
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
 * Cast a double to a 32-bit signed integer like Rust's `as i32`.
 *
 * @param {number} value
 * @returns {number}
 */
function toI32(value) {
  if (Number.isNaN(value)) {
    return 0;
  }
  if (value >= 2147483647) {
    return 2147483647;
  }
  if (value <= -2147483648) {
    return -2147483648;
  }
  return Math.trunc(value);
}

/**
 * Generate a set of visually distinct colors.
 *
 * @param {number} count
 * @param {string} distanceMetric
 * @param {Color[]} fixedColors
 * @param {(stats: { iteration: number, temperature: number, distanceResult: DistanceResult, colors: Color[] }) => void} callback
 * @returns {{ colors: Color[], distanceResult: DistanceResult }}
 */
export function distinctColors(count, distanceMetric, fixedColors, callback) {
  if (count <= 1) {
    throw new Error('count must be larger than one');
  }
  if (fixedColors.length > count) {
    throw new Error('too many fixed colors');
  }

  const numFixedColors = fixedColors.length;
  const colors = [...fixedColors];

  while (colors.length < count) {
    colors.push(randomStrategies.rgb());
  }

  const annealing = new SimulatedAnnealing(
    colors,
    new SimulationParameters({
      initialTemperature: 3.0,
      coolingRate: 0.95,
      numIterations: 100_000,
      optTarget: OptimizationTarget.Mean,
      optMode: OptimizationMode.Global,
      distanceMetric,
      numFixedColors,
    }),
  );

  annealing.run(callback);

  annealing.parameters.initialTemperature = 0.5;
  annealing.parameters.coolingRate = 0.98;
  annealing.parameters.numIterations = 200_000;
  annealing.parameters.optTarget = OptimizationTarget.Min;
  annealing.parameters.optMode = OptimizationMode.Local;

  const result = annealing.run(callback);

  return { colors: annealing.colors, distanceResult: result };
}
