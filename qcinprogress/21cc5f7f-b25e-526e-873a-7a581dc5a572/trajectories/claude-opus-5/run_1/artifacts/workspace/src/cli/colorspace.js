// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import {
  HSLASpace,
  LChSpace,
  LabSpace,
  OkLChSpace,
  OkLabSpace,
  RGBAFloatSpace,
} from '../index.js';

const COLOR_SPACES = {
  rgb: RGBAFloatSpace,
  hsl: HSLASpace,
  lab: LabSpace,
  lch: LChSpace,
  oklab: OkLabSpace,
  oklch: OkLChSpace,
};

/**
 * Get the mixing function of a color space.
 *
 * @param {string} colorspaceName
 * @returns {(c1: import('../index.js').Color, c2: import('../index.js').Color, f: import('../helper.js').Fraction) => import('../index.js').Color}
 */
export function getMixingFunction(colorspaceName) {
  const space = COLOR_SPACES[colorspaceName.toLowerCase()];
  return (c1, c2, fraction) => c1.mix(space, c2, fraction);
}
