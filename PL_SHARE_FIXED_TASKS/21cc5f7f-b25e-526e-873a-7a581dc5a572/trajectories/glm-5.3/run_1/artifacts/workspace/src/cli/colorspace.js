// The mixing functions of the `mix` and `gradient` commands, ported from
// `src/cli/colorspace.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { Fraction, ColorSpace, mixInColorSpace } from '../color.js';

/** The names of the color spaces, as accepted on the command line. */
const COLORSPACES = {
  rgb: ColorSpace.RGB,
  hsl: ColorSpace.HSL,
  lab: ColorSpace.Lab,
  lch: ColorSpace.LCh,
  oklab: ColorSpace.OkLab,
  oklch: ColorSpace.OkLCh,
};

/**
 * The mixing function for the given colorspace name.
 *
 * @param {string} colorspaceName
 * @returns {(c1: import('../color.js').Color, c2: import('../color.js').Color, f: Fraction) => import('../color.js').Color}
 */
export function getMixingFunction(colorspaceName) {
  const space = COLORSPACES[colorspaceName.toLowerCase()];
  return (c1, c2, f) => mixInColorSpace(c1, c2, f, space);
}
