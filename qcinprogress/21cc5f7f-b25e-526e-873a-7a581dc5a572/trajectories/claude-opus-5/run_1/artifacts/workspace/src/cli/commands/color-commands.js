// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { Color, ColorblindnessType, Fraction } from '../../index.js';
import { asU8, fmax, fmin } from '../../number.js';
import { getMixingFunction } from '../colorspace.js';
import { colorFromArg, numberArg, PrintSpectrum } from './io.js';

/**
 * @param {number} lower
 * @param {number} upper
 * @param {number} x
 * @returns {number}
 */
function clamp(lower, upper, x) {
  return fmax(fmin(upper, x), lower);
}

/**
 * The commands that map a single color to another one, keyed by their name.
 *
 * @type {Record<string, (matches: import('../clap/parser.js').ArgMatches, config: import('../config.js').Config, color: Color) => Color>}
 */
export const COLOR_TRANSFORMS = {
  saturate: (matches, config, color) => color.saturate(numberArg(matches, 'amount')),

  desaturate: (matches, config, color) => color.desaturate(numberArg(matches, 'amount')),

  lighten: (matches, config, color) => color.lighten(numberArg(matches, 'amount')),

  darken: (matches, config, color) => color.darken(numberArg(matches, 'amount')),

  rotate: (matches, config, color) => color.rotateHue(numberArg(matches, 'degrees')),

  complement: (matches, config, color) => color.complementary(),

  'to-gray': (matches, config, color) => color.toGray(),

  textcolor: (matches, config, color) => color.textColor(),

  mix: (matches, config, color) => {
    const printSpectrum = new PrintSpectrum();

    const base = colorFromArg(
      config,
      /** @type {string} */ (matches.getOne('base')),
      printSpectrum,
    );
    const fraction = Fraction.from(1 - numberArg(matches, 'fraction'));

    const mix = getMixingFunction(/** @type {string} */ (matches.getOne('colorspace')));

    return mix(base, color, fraction);
  },

  colorblind: (matches, config, color) => {
    // The type of colorblindness selected (protanopia, deuteranopia, tritanopia).
    const type = /** @type {string} */ (matches.getOne('type')).toLowerCase();

    const kind =
      type === 'prot'
        ? ColorblindnessType.Protanopia
        : type === 'deuter'
          ? ColorblindnessType.Deuteranopia
          : ColorblindnessType.Tritanopia;

    return color.simulateColorblindness(kind);
  },

  set: (matches, config, color) => {
    const property = /** @type {string} */ (matches.getOne('property')).toLowerCase();
    const value = numberArg(matches, 'value');

    switch (property) {
      case 'red':
      case 'green':
      case 'blue': {
        const rgba = color.toRGBA();
        const channel = asU8(clamp(0, 255, value));
        if (property === 'red') {
          rgba.r = channel;
        } else if (property === 'green') {
          rgba.g = channel;
        } else {
          rgba.b = channel;
        }
        return Color.fromRGBA(rgba.r, rgba.g, rgba.b, rgba.alpha);
      }
      case 'hsl-hue':
      case 'hsl-saturation':
      case 'hsl-lightness': {
        const hsla = color.toHSLA();
        if (property === 'hsl-hue') {
          hsla.h = value;
        } else if (property === 'hsl-saturation') {
          hsla.s = value;
        } else {
          hsla.l = value;
        }
        return Color.fromHSLA(hsla.h, hsla.s, hsla.l, hsla.alpha);
      }
      case 'oklab-l':
      case 'oklab-a':
      case 'oklab-b': {
        const oklab = color.toOkLab();
        if (property === 'oklab-l') {
          oklab.l = value;
        } else if (property === 'oklab-a') {
          oklab.a = value;
        } else {
          oklab.b = value;
        }
        return Color.fromOkLab(oklab.l, oklab.a, oklab.b, oklab.alpha);
      }
      case 'lightness':
      case 'lab-a':
      case 'lab-b': {
        const lab = color.toLab();
        if (property === 'lightness') {
          lab.l = value;
        } else if (property === 'lab-a') {
          lab.a = value;
        } else {
          lab.b = value;
        }
        return Color.fromLab(lab.l, lab.a, lab.b, lab.alpha);
      }
      case 'hue':
      case 'chroma': {
        const lch = color.toLCh();
        if (property === 'hue') {
          lch.h = value;
        } else {
          lch.c = value;
        }
        return Color.fromLCh(lch.l, lch.c, lch.h, lch.alpha);
      }
      default: {
        const hsla = color.toHSLA();
        hsla.alpha = value;
        return Color.fromHSLA(hsla.h, hsla.s, hsla.l, hsla.alpha);
      }
    }
  },
};
