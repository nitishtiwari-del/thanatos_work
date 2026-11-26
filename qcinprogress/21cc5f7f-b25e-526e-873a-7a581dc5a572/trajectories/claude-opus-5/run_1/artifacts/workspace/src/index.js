// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

/**
 * The pastel color library: a `Color` type in the sRGB gamut together with
 * conversions to and from the color spaces pastel understands.
 */

import { clamp, Fraction, interpolate, interpolateAngle, modPositive } from './helper.js';
import { asU8, displayFloat, fixedFloat, hexByte, maxPrecision, powi, round } from './number.js';
import * as deltaE from './delta-e.js';
import { Hue } from './types.js';

const DEG2RAD = Math.PI / 180;
const RAD2DEG = 180 / Math.PI;

// Illuminant D65 constants used for Lab color space conversions.
const D65_XN = 0.95047;
const D65_YN = 1.0;
const D65_ZN = 1.08883;

/** Whether a formatted color representation separates components with spaces. */
export const Format = Object.freeze({
  Spaces: 'Spaces',
  NoSpaces: 'NoSpaces',
});

/** The different kinds of colorblindness that can be simulated. */
export const ColorblindnessType = Object.freeze({
  Protanopia: 'Protanopia',
  Deuteranopia: 'Deuteranopia',
  Tritanopia: 'Tritanopia',
});

/**
 * @param {string} format one of the {@link Format} values
 * @returns {string} the separator used between components
 */
function space(format) {
  return format === Format.Spaces ? ' ' : '';
}

/**
 * Render the optional alpha suffix shared by the `rgb()`, `hsl()` and `Lab()`
 * style representations.
 *
 * @param {number} alpha
 * @param {string} sep
 * @returns {[string, string]} the `a` name suffix and the rendered component
 */
function alphaSuffix(alpha, sep) {
  if (alpha === 1) {
    return ['', ''];
  }
  return ['a', `,${sep}${maxPrecision(3, alpha)}`];
}

/**
 * The representation of a color.
 *
 * Note:
 * - Colors outside the sRGB gamut (which cannot be displayed on a typical
 *   computer screen) can not be represented by `Color`.
 * - Equality compares two `Color`s by comparing their (integer) RGB values.
 *   This is different from comparing the HSL values. For example, HSL has many
 *   different representations of black (arbitrary hue and saturation values).
 */
export class Color {
  /**
   * @param {Hue} hue
   * @param {number} saturation
   * @param {number} lightness
   * @param {number} alpha
   */
  constructor(hue, saturation, lightness, alpha) {
    /** @type {Hue} */
    this.hue = hue;
    /** @type {number} */
    this.saturation = saturation;
    /** @type {number} */
    this.lightness = lightness;
    /** @type {number} */
    this.alpha = alpha;
  }

  /** @returns {Color} */
  clone() {
    return new Color(this.hue, this.saturation, this.lightness, this.alpha);
  }

  /**
   * @param {{h: number, s: number, l: number, alpha: number}} hsla
   * @returns {Color}
   */
  static fromHSLAObject(hsla) {
    return new Color(
      Hue.from(hsla.h),
      clamp(0, 1, hsla.s),
      clamp(0, 1, hsla.l),
      clamp(0, 1, hsla.alpha),
    );
  }

  /**
   * @param {number} hue
   * @param {number} saturation
   * @param {number} lightness
   * @param {number} alpha
   * @returns {Color}
   */
  static fromHSLA(hue, saturation, lightness, alpha) {
    return Color.fromHSLAObject({ h: hue, s: saturation, l: lightness, alpha });
  }

  /**
   * @param {number} hue
   * @param {number} saturation
   * @param {number} lightness
   * @returns {Color}
   */
  static fromHSL(hue, saturation, lightness) {
    return Color.fromHSLA(hue, saturation, lightness, 1);
  }

  /**
   * @param {number} hue
   * @param {number} saturation
   * @param {number} value
   * @param {number} alpha
   * @returns {Color}
   */
  static fromHSVA(hue, saturation, value, alpha) {
    const lightness = value * (1 - saturation / 2);
    const newSaturation =
      lightness > 0 && lightness < 1 ? (value - lightness) / Math.min(lightness, 1 - lightness) : 0;

    return new Color(
      Hue.from(hue),
      clamp(0, 1, newSaturation),
      clamp(0, 1, lightness),
      clamp(0, 1, alpha),
    );
  }

  /**
   * @param {number} hue
   * @param {number} saturation
   * @param {number} value
   * @returns {Color}
   */
  static fromHSV(hue, saturation, value) {
    return Color.fromHSVA(hue, saturation, value, 1);
  }

  /**
   * Create a `Color` from integer RGB values between 0 and 255 and a floating
   * point alpha value between 0.0 and 1.0.
   *
   * @param {number} r
   * @param {number} g
   * @param {number} b
   * @param {number} alpha
   * @returns {Color}
   */
  static fromRGBA(r, g, b, alpha) {
    // RGB to HSL conversion algorithm adapted from
    // https://en.wikipedia.org/wiki/HSL_and_HSV
    const maxChroma = Math.max(r, g, b);
    const minChroma = Math.min(r, g, b);

    const chroma = maxChroma - minChroma;
    const chromaScaled = chroma / 255;

    const rs = r / 255;
    const gs = g / 255;
    const bs = b / 255;

    let hueFraction;
    if (chroma === 0) {
      hueFraction = 0;
    } else if (r === maxChroma) {
      hueFraction = modPositive((gs - bs) / chromaScaled, 6);
    } else if (g === maxChroma) {
      hueFraction = (bs - rs) / chromaScaled + 2;
    } else {
      hueFraction = (rs - gs) / chromaScaled + 4;
    }
    const hue = 60 * hueFraction;

    const lightness = (maxChroma + minChroma) / (255 * 2);
    const saturation = chroma === 0 ? 0 : chromaScaled / (1 - Math.abs(2 * lightness - 1));

    return Color.fromHSLA(hue, saturation, lightness, alpha);
  }

  /**
   * Create a `Color` from integer RGB values between 0 and 255.
   *
   * @param {number} r
   * @param {number} g
   * @param {number} b
   * @returns {Color}
   */
  static fromRGB(r, g, b) {
    return Color.fromRGBA(r, g, b, 1);
  }

  /**
   * Create a `Color` from RGB and alpha values between 0.0 and 1.0. Values
   * outside this range will be clamped.
   *
   * @param {number} r
   * @param {number} g
   * @param {number} b
   * @param {number} alpha
   * @returns {Color}
   */
  static fromRGBAFloat(r, g, b, alpha) {
    return Color.fromRGBA(
      asU8(round(clamp(0, 255, 255 * r))),
      asU8(round(clamp(0, 255, 255 * g))),
      asU8(round(clamp(0, 255, 255 * b))),
      alpha,
    );
  }

  /**
   * Create a `Color` from RGB values between 0.0 and 1.0. Values outside this
   * range will be clamped.
   *
   * @param {number} r
   * @param {number} g
   * @param {number} b
   * @returns {Color}
   */
  static fromRGBFloat(r, g, b) {
    return Color.fromRGBAFloat(r, g, b, 1);
  }

  /**
   * Create a `Color` from XYZ coordinates in the CIE 1931 color space. Note
   * that a `Color` always represents a color in the sRGB gamut while the XYZ
   * color space is bigger. Coordinates outside the sRGB range tend to create
   * fully saturated colors at the edge of the gamut.
   *
   * @param {number} x
   * @param {number} y
   * @param {number} z
   * @param {number} alpha
   * @returns {Color}
   */
  static fromXYZ(x, y, z, alpha) {
    const gamma = (c) => (c <= 0.0031308 ? 12.92 * c : 1.055 * Math.pow(c, 1 / 2.4) - 0.055);

    const r = gamma(3.2406 * x - 1.5372 * y - 0.4986 * z);
    const g = gamma(-0.9689 * x + 1.8758 * y + 0.0415 * z);
    const b = gamma(0.0557 * x - 0.204 * y + 1.057 * z);

    return Color.fromRGBAFloat(r, g, b, alpha);
  }

  /**
   * Create a `Color` from LMS coordinates.
   *
   * @param {number} l
   * @param {number} m
   * @param {number} s
   * @param {number} alpha
   * @returns {Color}
   */
  static fromLMS(l, m, s, alpha) {
    const x = 1.9102 * l - 1.11212 * m + 0.201908 * s;
    const y = 0.37095 * l + 0.629054 * m + 0.0 * s;
    const z = 0.0 * l + 0.0 * m + 1.0 * s;
    return Color.fromXYZ(x, y, z, alpha);
  }

  /**
   * Create a `Color` from L, a and b coordinates in the Lab color space.
   *
   * @param {number} l
   * @param {number} a
   * @param {number} b
   * @param {number} alpha
   * @returns {Color}
   */
  static fromLab(l, a, b, alpha) {
    const delta = 6 / 29;
    const finv = (t) =>
      t > delta ? Math.pow(t, 3) : 3 * delta * delta * (t - 4 / 29);

    const lScaled = (l + 16) / 116;
    const x = D65_XN * finv(lScaled + a / 500);
    const y = D65_YN * finv(lScaled);
    const z = D65_ZN * finv(lScaled - b / 200);

    return Color.fromXYZ(x, y, z, alpha);
  }

  /**
   * Create a `Color` from L, a and b coordinates in the OkLab color space.
   *
   * @param {number} l
   * @param {number} a
   * @param {number} b
   * @param {number} alpha
   * @returns {Color}
   */
  static fromOkLab(l, a, b, alpha) {
    const long = powi(1.0 * l + 0.39633779 * a + 0.21580376 * b, 3);
    const medium = powi(1.00000001 * l + -0.10556134 * a + -0.06385417 * b, 3);
    const short = powi(1.00000005 * l + -0.08948418 * a + -1.29148554 * b, 3);

    const x = 1.22701385 * long + -0.55779998 * medium + 0.28125615 * short;
    const y = -0.04058018 * long + 1.11225687 * medium + -0.07167668 * short;
    const z = -0.07638128 * long + -0.42148198 * medium + 1.58616322 * short;

    return Color.fromXYZ(x, y, z, alpha);
  }

  /**
   * Create a `Color` from lightness, chroma and hue coordinates in the CIE LCh
   * color space.
   *
   * @param {number} l
   * @param {number} c
   * @param {number} h
   * @param {number} alpha
   * @returns {Color}
   */
  static fromLCh(l, c, h, alpha) {
    const a = c * Math.cos(h * DEG2RAD);
    const b = c * Math.sin(h * DEG2RAD);
    return Color.fromLab(l, a, b, alpha);
  }

  /**
   * Create a `Color` from lightness, chroma and hue coordinates in the OkLCh
   * color space.
   *
   * @param {number} l
   * @param {number} c
   * @param {number} h
   * @param {number} alpha
   * @returns {Color}
   */
  static fromOkLCh(l, c, h, alpha) {
    const a = c * Math.cos(h * DEG2RAD);
    const b = c * Math.sin(h * DEG2RAD);
    return Color.fromOkLab(l, a, b, alpha);
  }

  /**
   * Create a `Color` from the four colours of the CMYK model: Cyan, Magenta,
   * Yellow and Black. The CMYK colours are subtractive, which means the colours
   * get darker as you blend them together.
   *
   * @param {number} c
   * @param {number} m
   * @param {number} y
   * @param {number} k
   * @returns {Color}
   */
  static fromCMYK(c, m, y, k) {
    const r = 255 * ((1 - c) / 100) * ((1 - k) / 100);
    const g = 255 * ((1 - m) / 100) * ((1 - k) / 100);
    const b = 255 * ((1 - y) / 100) * ((1 - k) / 100);
    return Color.fromRGBAFloat(r, g, b, 1);
  }

  /**
   * Parse the RGBA representation (`0xAARRGGBB`) of a 32-bit integer.
   *
   * @param {number} n
   * @returns {Color}
   */
  static fromU32(n) {
    const a = n >>> 24;
    const r = (n >>> 16) & 0xff;
    const g = (n >>> 8) & 0xff;
    const b = n & 0xff;
    return Color.fromRGBA(r, g, b, a);
  }

  /**
   * Convert to hue, saturation, lightness and alpha values. The hue is given in
   * degrees between 0.0 and 360.0, the rest are numbers between 0.0 and 1.0.
   *
   * @returns {{h: number, s: number, l: number, alpha: number}}
   */
  toHSLA() {
    return {
      h: this.hue.value(),
      s: this.saturation,
      l: this.lightness,
      alpha: this.alpha,
    };
  }

  /**
   * Format as a HSL-representation string (`hsla(123, 50.3%, 80.1%, 0.4)`). If
   * the alpha channel is `1.0`, the simplified `hsl()` format is used instead.
   *
   * @param {string} format
   * @returns {string}
   */
  toHSLString(format) {
    const sep = space(format);
    const [prefix, alpha] = alphaSuffix(this.alpha, sep);
    const h = fixedFloat(this.hue.value(), 0);
    const s = fixedFloat(100 * this.saturation, 1);
    const l = fixedFloat(100 * this.lightness, 1);
    return `hsl${prefix}(${h},${sep}${s}%,${sep}${l}%${alpha})`;
  }

  /**
   * Convert to hue, saturation, value and alpha values.
   *
   * @returns {{h: number, s: number, v: number, alpha: number}}
   */
  toHSVA() {
    const lightness = this.lightness;
    const value = lightness + this.saturation * Math.min(lightness, 1 - lightness);
    const saturation = value > 0 ? 2 * (1 - lightness / value) : 0;

    return {
      h: this.hue.value(),
      s: saturation,
      v: value,
      alpha: this.alpha,
    };
  }

  /**
   * Format as a HSV-representation string (`hsva(123, 50.3%, 80.1%, 0.4)`).
   *
   * @param {string} format
   * @returns {string}
   */
  toHSVString(format) {
    const hsv = this.toHSVA();
    const sep = space(format);
    const [prefix, alpha] = alphaSuffix(hsv.alpha, sep);
    const h = fixedFloat(hsv.h, 0);
    const s = fixedFloat(100 * hsv.s, 1);
    const v = fixedFloat(100 * hsv.v, 1);
    return `hsv${prefix}(${h},${sep}${s}%,${sep}${v}%${alpha})`;
  }

  /**
   * Convert to red, green, blue and alpha values. The RGB values are integers
   * in the range from 0 to 255, the alpha channel is between 0.0 and 1.0.
   *
   * @returns {{r: number, g: number, b: number, alpha: number}}
   */
  toRGBA() {
    const c = this.toRGBAFloat();
    return {
      r: asU8(round(255 * c.r)),
      g: asU8(round(255 * c.g)),
      b: asU8(round(255 * c.b)),
      alpha: this.alpha,
    };
  }

  /**
   * Format as a RGB-representation string (`rgba(255, 127, 0, 0.5)`).
   *
   * @param {string} format
   * @returns {string}
   */
  toRGBString(format) {
    const rgba = this.toRGBA();
    const sep = space(format);
    const [prefix, alpha] = alphaSuffix(this.alpha, sep);
    return `rgb${prefix}(${rgba.r},${sep}${rgba.g},${sep}${rgba.b}${alpha})`;
  }

  /**
   * Convert to cyan, magenta, yellow and black values, all smaller than or
   * equal to 1.0.
   *
   * @returns {{c: number, m: number, y: number, k: number}}
   */
  toCMYK() {
    const rgba = this.toRGBA();
    const r = rgba.r / 255;
    const g = rgba.g / 255;
    const b = rgba.b / 255;
    let biggest;
    if (r >= g && r >= b) {
      biggest = r;
    } else if (g >= r && g >= b) {
      biggest = g;
    } else {
      biggest = b;
    }
    const k = 1 - biggest;
    const c = (1 - r - k) / biggest;
    const m = (1 - g - k) / biggest;
    const y = (1 - b - k) / biggest;

    return {
      c: Number.isNaN(c) ? 0 : c,
      m: Number.isNaN(m) ? 0 : m,
      y: Number.isNaN(y) ? 0 : y,
      k,
    };
  }

  /**
   * Format as a CMYK-representation string (`cmyk(0, 50, 100, 100)`).
   *
   * @param {string} format
   * @returns {string}
   */
  toCMYKString(format) {
    const cmyk = this.toCMYK();
    const sep = space(format);
    const c = displayFloat(round(cmyk.c * 100));
    const m = displayFloat(round(cmyk.m * 100));
    const y = displayFloat(round(cmyk.y * 100));
    const k = displayFloat(round(cmyk.k * 100));
    return `cmyk(${c},${sep}${m},${sep}${y},${sep}${k})`;
  }

  /**
   * Format as a floating point RGB-representation string
   * (`rgb(1.000, 0.500, 0.000)`).
   *
   * @param {string} format
   * @returns {string}
   */
  toRGBFloatString(format) {
    const rgba = this.toRGBAFloat();
    const sep = space(format);
    const [prefix, alpha] = alphaSuffix(this.alpha, sep);
    const r = fixedFloat(rgba.r, 3);
    const g = fixedFloat(rgba.g, 3);
    const b = fixedFloat(rgba.b, 3);
    return `rgb${prefix}(${r},${sep}${g},${sep}${b}${alpha})`;
  }

  /**
   * Format as a RGB hexadecimal string (`#fc0070`). The output contains 6 hex
   * digits if the alpha channel is `1.0`, or 8 hex digits otherwise.
   *
   * @param {boolean} leadingHash
   * @returns {string}
   */
  toRGBHexString(leadingHash) {
    const rgba = this.toRGBA();
    const alpha = rgba.alpha === 1 ? '' : hexByte(asU8(round(rgba.alpha * 255)));
    return `${leadingHash ? '#' : ''}${hexByte(rgba.r)}${hexByte(rgba.g)}${hexByte(rgba.b)}${alpha}`;
  }

  /**
   * Convert to red, green, blue and alpha values between 0.0 and 1.0.
   *
   * @returns {{r: number, g: number, b: number, alpha: number}}
   */
  toRGBAFloat() {
    const hs = this.hue.value() / 60;
    const chroma = (1 - Math.abs(2 * this.lightness - 1)) * this.saturation;
    const m = this.lightness - chroma / 2;
    const x = chroma * (1 - Math.abs((hs % 2) - 1));

    let col;
    if (hs < 1) {
      col = [chroma, x, 0];
    } else if (hs >= 1 && hs < 2) {
      col = [x, chroma, 0];
    } else if (hs >= 2 && hs < 3) {
      col = [0, chroma, x];
    } else if (hs >= 3 && hs < 4) {
      col = [0, x, chroma];
    } else if (hs >= 4 && hs < 5) {
      col = [x, 0, chroma];
    } else {
      col = [chroma, 0, x];
    }

    return {
      r: col[0] + m,
      g: col[1] + m,
      b: col[2] + m,
      alpha: this.alpha,
    };
  }

  /**
   * Return the color as an integer in RGB representation (`0xRRGGBB`).
   *
   * @returns {number}
   */
  toU32() {
    const rgba = this.toRGBA();
    return ((rgba.r << 16) + (rgba.g << 8) + rgba.b) >>> 0;
  }

  /**
   * Get XYZ coordinates according to the CIE 1931 color space.
   *
   * @returns {{x: number, y: number, z: number, alpha: number}}
   */
  toXYZ() {
    const finv = (c) => (c <= 0.04045 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4));

    const rec = this.toRGBAFloat();
    const r = finv(rec.r);
    const g = finv(rec.g);
    const b = finv(rec.b);

    return {
      x: 0.4124 * r + 0.3576 * g + 0.1805 * b,
      y: 0.2126 * r + 0.7152 * g + 0.0722 * b,
      z: 0.0193 * r + 0.1192 * g + 0.9505 * b,
      alpha: this.alpha,
    };
  }

  /**
   * Get coordinates according to the LMS color space.
   *
   * @returns {{l: number, m: number, s: number, alpha: number}}
   */
  toLMS() {
    const { x, y, z, alpha } = this.toXYZ();
    return {
      l: 0.38971 * x + 0.68898 * y - 0.07868 * z,
      m: -0.22981 * x + 1.1834 * y + 0.04641 * z,
      s: 0.0 * x + 0.0 * y + 1.0 * z,
      alpha,
    };
  }

  /**
   * Get L, a and b coordinates according to the Lab color space.
   *
   * @returns {{l: number, a: number, b: number, alpha: number}}
   */
  toLab() {
    const rec = this.toXYZ();

    const cut = Math.pow(6 / 29, 3);
    const f = (t) =>
      t > cut ? Math.pow(t, 1 / 3) : (1 / 3) * Math.pow(29 / 6, 2) * t + 4 / 29;

    const fy = f(rec.y / D65_YN);

    return {
      l: 116 * fy - 16,
      a: 500 * (f(rec.x / D65_XN) - fy),
      b: 200 * (fy - f(rec.z / D65_ZN)),
      alpha: this.alpha,
    };
  }

  /**
   * Format as a Lab-representation string (`Lab(41, 83, -93, 0.5)`).
   *
   * @param {string} format
   * @returns {string}
   */
  toLabString(format) {
    const lab = this.toLab();
    const sep = space(format);
    const [, alpha] = alphaSuffix(this.alpha, sep);
    const l = fixedFloat(lab.l, 0);
    const a = fixedFloat(lab.a, 0);
    const b = fixedFloat(lab.b, 0);
    return `Lab(${l},${sep}${a},${sep}${b}${alpha})`;
  }

  /**
   * Get L, a and b coordinates according to the OkLab color space.
   *
   * @returns {{l: number, a: number, b: number, alpha: number}}
   */
  toOkLab() {
    const rec = this.toXYZ();

    // https://bottosson.github.io/posts/oklab/?#converting-from-xyz-to-oklab

    // multiply with M1 and apply non-linearity
    const long = Math.pow(0.8189330101 * rec.x + 0.3618667424 * rec.y + -0.1288597137 * rec.z, 1 / 3);
    const medium = Math.pow(0.0329845436 * rec.x + 0.9293118715 * rec.y + 0.0361456387 * rec.z, 1 / 3);
    const short = Math.pow(0.0482003018 * rec.x + 0.2643662691 * rec.y + 0.633851707 * rec.z, 1 / 3);

    // multiply with M2
    return {
      l: 0.2104542553 * long + 0.793617785 * medium + -0.0040720468 * short,
      a: 1.9779984951 * long + -2.428592205 * medium + 0.4505937099 * short,
      b: 0.0259040371 * long + 0.7827717662 * medium + -0.808675766 * short,
      alpha: rec.alpha,
    };
  }

  /**
   * Format as an OkLab-representation string (`OkLab(0.4, 0.2, -0.1, 0.5)`).
   *
   * @param {string} format
   * @returns {string}
   */
  toOkLabString(format) {
    const oklab = this.toOkLab();
    const sep = space(format);
    const [, alpha] = alphaSuffix(this.alpha, sep);
    const l = fixedFloat(oklab.l, 4);
    const a = fixedFloat(oklab.a, 4);
    const b = fixedFloat(oklab.b, 4);
    return `OkLab(${l},${sep}${a},${sep}${b}${alpha})`;
  }

  /**
   * Get L, C and h coordinates according to the CIE LCh color space.
   *
   * @returns {{l: number, c: number, h: number, alpha: number}}
   */
  toLCh() {
    const { l, a, b, alpha } = this.toLab();
    return {
      l,
      c: Math.sqrt(a * a + b * b),
      h: modPositive(Math.atan2(b, a) * RAD2DEG, 360),
      alpha,
    };
  }

  /**
   * Format as a LCh-representation string (`LCh(52, 44, 271)`).
   *
   * @param {string} format
   * @returns {string}
   */
  toLChString(format) {
    const lch = this.toLCh();
    const sep = space(format);
    const [, alpha] = alphaSuffix(this.alpha, sep);
    const l = fixedFloat(lch.l, 0);
    const c = fixedFloat(lch.c, 0);
    const h = fixedFloat(lch.h, 0);
    return `LCh(${l},${sep}${c},${sep}${h}${alpha})`;
  }

  /**
   * Get L, C and h coordinates according to the OkLCh color space.
   *
   * @returns {{l: number, c: number, h: number, alpha: number}}
   */
  toOkLCh() {
    const { l, a, b, alpha } = this.toOkLab();
    return {
      l,
      c: Math.sqrt(a * a + b * b),
      h: modPositive(Math.atan2(b, a) * RAD2DEG, 360),
      alpha,
    };
  }

  /**
   * Format as an OkLCh-representation string (`OkLCh(0.4, 0.2, 1.0, 0.5)`).
   *
   * @param {string} format
   * @returns {string}
   */
  toOkLChString(format) {
    const oklch = this.toOkLCh();
    const sep = space(format);
    const [, alpha] = alphaSuffix(this.alpha, sep);
    const l = fixedFloat(oklch.l, 4);
    const c = fixedFloat(oklch.c, 4);
    const h = fixedFloat(oklch.h, 4);
    return `OkLCh(${l},${sep}${c},${sep}${h}${alpha})`;
  }

  /** @returns {Color} Pure black. */
  static black() {
    return Color.fromHSL(0, 0, 0);
  }

  /** @returns {Color} Pure white. */
  static white() {
    return Color.fromHSL(0, 0, 1);
  }

  /** @returns {Color} Red (`#ff0000`) */
  static red() {
    return Color.fromRGB(255, 0, 0);
  }

  /** @returns {Color} Green (`#008000`) */
  static green() {
    return Color.fromRGB(0, 128, 0);
  }

  /** @returns {Color} Blue (`#0000ff`) */
  static blue() {
    return Color.fromRGB(0, 0, 255);
  }

  /** @returns {Color} Yellow (`#ffff00`) */
  static yellow() {
    return Color.fromRGB(255, 255, 0);
  }

  /** @returns {Color} Fuchsia (`#ff00ff`) */
  static fuchsia() {
    return Color.fromRGB(255, 0, 255);
  }

  /** @returns {Color} Aqua (`#00ffff`) */
  static aqua() {
    return Color.fromRGB(0, 255, 255);
  }

  /** @returns {Color} Lime (`#00ff00`) */
  static lime() {
    return Color.fromRGB(0, 255, 0);
  }

  /** @returns {Color} Maroon (`#800000`) */
  static maroon() {
    return Color.fromRGB(128, 0, 0);
  }

  /** @returns {Color} Olive (`#808000`) */
  static olive() {
    return Color.fromRGB(128, 128, 0);
  }

  /** @returns {Color} Navy (`#000080`) */
  static navy() {
    return Color.fromRGB(0, 0, 128);
  }

  /** @returns {Color} Purple (`#800080`) */
  static purple() {
    return Color.fromRGB(128, 0, 128);
  }

  /** @returns {Color} Teal (`#008080`) */
  static teal() {
    return Color.fromRGB(0, 128, 128);
  }

  /** @returns {Color} Silver (`#c0c0c0`) */
  static silver() {
    return Color.fromRGB(192, 192, 192);
  }

  /** @returns {Color} Gray (`#808080`) */
  static gray() {
    return Color.fromRGB(128, 128, 128);
  }

  /**
   * Create a gray tone from a lightness value (0.0 is black, 1.0 is white).
   *
   * @param {number} lightness
   * @returns {Color}
   */
  static graytone(lightness) {
    return Color.fromHSL(0, 0, lightness);
  }

  /**
   * Rotate along the "hue" axis.
   *
   * @param {number} delta
   * @returns {Color}
   */
  rotateHue(delta) {
    return Color.fromHSLA(this.hue.value() + delta, this.saturation, this.lightness, this.alpha);
  }

  /**
   * Get the complementary color (hue rotated by 180°).
   *
   * @returns {Color}
   */
  complementary() {
    return this.rotateHue(180);
  }

  /**
   * Lighten a color by adding a certain amount to the lightness channel.
   *
   * @param {number} f
   * @returns {Color}
   */
  lighten(f) {
    return Color.fromHSLA(this.hue.value(), this.saturation, this.lightness + f, this.alpha);
  }

  /**
   * Darken a color by subtracting a certain amount from the lightness channel.
   *
   * @param {number} f
   * @returns {Color}
   */
  darken(f) {
    return this.lighten(-f);
  }

  /**
   * Increase the saturation of a color by adding a certain amount to the
   * saturation channel.
   *
   * @param {number} f
   * @returns {Color}
   */
  saturate(f) {
    return Color.fromHSLA(this.hue.value(), this.saturation + f, this.lightness, this.alpha);
  }

  /**
   * Decrease the saturation of a color by subtracting a certain amount from the
   * saturation channel.
   *
   * @param {number} f
   * @returns {Color}
   */
  desaturate(f) {
    return this.saturate(-f);
  }

  /**
   * Adjust the long-, medium-, and short-wavelength cone perception of a color
   * to simulate what a colorblind person sees.
   *
   * @param {string} type one of the {@link ColorblindnessType} values
   * @returns {Color}
   */
  simulateColorblindness(type) {
    // Coefficients here are taken from
    // https://ixora.io/projects/colorblindness/color-blindness-simulation-research/
    const lms = this.toLMS();
    let { l, m, s } = lms;
    switch (type) {
      case ColorblindnessType.Protanopia:
        l = 1.05118294 * m - 0.05116099 * s;
        break;
      case ColorblindnessType.Deuteranopia:
        m = 0.9513092 * l + 0.04866992 * s;
        break;
      default:
        s = -0.86744736 * l + 1.86727089 * m;
        break;
    }
    return Color.fromLMS(l, m, s, lms.alpha);
  }

  /**
   * Convert a color to a gray tone with the same perceived luminance.
   *
   * @returns {Color}
   */
  toGray() {
    const hue = this.hue;
    const c = this.toLCh();

    // The desaturation step is only needed to correct minor rounding errors.
    const gray = Color.fromLCh(c.l, 0, 0, 1).desaturate(1);

    // Restore the hue value (does not alter the color, but makes it able to add
    // saturation again).
    gray.hue = hue;

    return gray;
  }

  /**
   * The perceived brightness of the color (a number between 0.0 and 1.0).
   *
   * See: https://www.w3.org/TR/AERT#color-contrast
   *
   * @returns {number}
   */
  brightness() {
    const c = this.toRGBAFloat();
    return (299 * c.r + 587 * c.g + 114 * c.b) / 1000;
  }

  /**
   * Determine whether a color is perceived as a light color.
   *
   * @returns {boolean}
   */
  isLight() {
    return this.brightness() > 0.5;
  }

  /**
   * The relative brightness of a color according to the WCAG definition.
   *
   * See: https://www.w3.org/TR/2008/REC-WCAG20-20081211/#relativeluminancedef
   *
   * @returns {number}
   */
  luminance() {
    const f = (s) => (s <= 0.03928 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4));

    const c = this.toRGBAFloat();
    return 0.2126 * f(c.r) + 0.7152 * f(c.g) + 0.0722 * f(c.b);
  }

  /**
   * Contrast ratio between two colors as defined by the WCAG.
   *
   * @param {Color} other
   * @returns {number}
   */
  contrastRatio(other) {
    const lSelf = this.luminance();
    const lOther = other.luminance();

    if (lSelf > lOther) {
      return (lSelf + 0.05) / (lOther + 0.05);
    }
    return (lOther + 0.05) / (lSelf + 0.05);
  }

  /**
   * Return a readable foreground text color (either black or white) for this
   * background color.
   *
   * @returns {Color}
   */
  textColor() {
    // This threshold can be easily computed by solving
    //   contrast(L_threshold, L_black) == contrast(L_threshold, L_white)
    const threshold = 0.179;
    return this.luminance() > threshold ? Color.black() : Color.white();
  }

  /**
   * Compute the perceived 'distance' between two colors according to the CIE76
   * delta-E standard.
   *
   * @param {Color} other
   * @returns {number}
   */
  distanceDeltaE76(other) {
    return deltaE.cie76(this.toLab(), other.toLab());
  }

  /**
   * Compute the perceived 'distance' between two colors according to the
   * CIEDE2000 delta-E standard.
   *
   * @param {Color} other
   * @returns {number}
   */
  distanceDeltaE2000(other) {
    return deltaE.ciede2000(this.toLab(), other.toLab());
  }

  /**
   * Mix two colors by linearly interpolating between them in the specified
   * color space. For angle-like components the shortest path along the unit
   * circle is chosen.
   *
   * @param {{fromColor: (c: Color) => object, intoColor: (v: object) => Color, mix: (a: object, b: object, f: Fraction) => object}} colorSpace
   * @param {Color} other
   * @param {Fraction} fraction
   * @returns {Color}
   */
  mix(colorSpace, other, fraction) {
    const mixed = colorSpace.mix(colorSpace.fromColor(this), colorSpace.fromColor(other), fraction);
    return colorSpace.intoColor(mixed);
  }

  /**
   * Alpha composite two colors, placing the second over the first.
   *
   * @param {Color} source
   * @returns {Color}
   */
  composite(source) {
    const backdrop = this.toRGBA();
    const src = source.toRGBA();

    // Composite A over B (see https://en.wikipedia.org/wiki/Alpha_compositing)
    const channel = (ca, aa, cb, ab, ao) => asU8(Math.floor((ca * aa + cb * ab * (1 - aa)) / ao));

    const a = src.alpha + backdrop.alpha * (1 - src.alpha);
    const r = channel(src.r, src.alpha, backdrop.r, backdrop.alpha, a);
    const g = channel(src.g, src.alpha, backdrop.g, backdrop.alpha, a);
    const b = channel(src.b, src.alpha, backdrop.b, backdrop.alpha, a);

    return Color.fromRGBA(r, g, b, a);
  }

  /**
   * Colors compare equal when their integer RGB values are equal.
   *
   * @param {Color} other
   * @returns {boolean}
   */
  equals(other) {
    const a = this.toRGBA();
    const b = other.toRGBA();
    return a.r === b.r && a.g === b.g && a.b === b.b && a.alpha === b.alpha;
  }

  /** @returns {string} the default HSLA representation */
  toString() {
    const hsla = this.toHSLA();
    return `hsl(${displayFloat(hsla.h)}, ${displayFloat(hsla.s)}, ${displayFloat(hsla.l)})`;
  }
}

/** Linear interpolation in the floating point RGB color space. */
export const RGBAFloatSpace = {
  /**
   * @param {Color} c
   * @returns {{r: number, g: number, b: number, alpha: number}}
   */
  fromColor: (c) => c.toRGBAFloat(),
  /**
   * @param {{r: number, g: number, b: number, alpha: number}} v
   * @returns {Color}
   */
  intoColor: (v) => Color.fromRGBAFloat(v.r, v.g, v.b, v.alpha),
  /**
   * @param {{r: number, g: number, b: number, alpha: number}} a
   * @param {{r: number, g: number, b: number, alpha: number}} b
   * @param {Fraction} f
   * @returns {{r: number, g: number, b: number, alpha: number}}
   */
  mix: (a, b, f) => ({
    r: interpolate(a.r, b.r, f),
    g: interpolate(a.g, b.g, f),
    b: interpolate(a.b, b.b, f),
    alpha: interpolate(a.alpha, b.alpha, f),
  }),
};

/** Linear interpolation in the HSL color space. */
export const HSLASpace = {
  fromColor: (c) => c.toHSLA(),
  intoColor: (v) => Color.fromHSLA(v.h, v.s, v.l, v.alpha),
  mix: (a, b, f) => {
    // Make sure that the hue is preserved when mixing with gray colors.
    const aHue = a.s < 0.0001 ? b.h : a.h;
    const bHue = b.s < 0.0001 ? a.h : b.h;
    return {
      h: interpolateAngle(aHue, bHue, f),
      s: interpolate(a.s, b.s, f),
      l: interpolate(a.l, b.l, f),
      alpha: interpolate(a.alpha, b.alpha, f),
    };
  },
};

/** Linear interpolation in the HSV color space. */
export const HSVASpace = {
  fromColor: (c) => c.toHSVA(),
  intoColor: (v) => Color.fromHSVA(v.h, v.s, v.v, v.alpha),
  mix: (a, b, f) => {
    const aHue = a.s < 0.0001 ? b.h : a.h;
    const bHue = b.s < 0.0001 ? a.h : b.h;
    return {
      h: interpolateAngle(aHue, bHue, f),
      s: interpolate(a.s, b.s, f),
      v: interpolate(a.v, b.v, f),
      alpha: interpolate(a.alpha, b.alpha, f),
    };
  },
};

/** Linear interpolation in the Lab color space. */
export const LabSpace = {
  fromColor: (c) => c.toLab(),
  intoColor: (v) => Color.fromLab(v.l, v.a, v.b, v.alpha),
  mix: (a, b, f) => ({
    l: interpolate(a.l, b.l, f),
    a: interpolate(a.a, b.a, f),
    b: interpolate(a.b, b.b, f),
    alpha: interpolate(a.alpha, b.alpha, f),
  }),
};

/** Linear interpolation in the OkLab color space. */
export const OkLabSpace = {
  fromColor: (c) => c.toOkLab(),
  intoColor: (v) => Color.fromOkLab(v.l, v.a, v.b, v.alpha),
  mix: (a, b, f) => ({
    l: interpolate(a.l, b.l, f),
    a: interpolate(a.a, b.a, f),
    b: interpolate(a.b, b.b, f),
    alpha: interpolate(a.alpha, b.alpha, f),
  }),
};

/** Linear interpolation in the CIE LCh color space. */
export const LChSpace = {
  fromColor: (c) => c.toLCh(),
  intoColor: (v) => Color.fromLCh(v.l, v.c, v.h, v.alpha),
  mix: (a, b, f) => {
    // Make sure that the hue is preserved when mixing with gray colors.
    const aHue = a.c < 0.1 ? b.h : a.h;
    const bHue = b.c < 0.1 ? a.h : b.h;
    return {
      l: interpolate(a.l, b.l, f),
      c: interpolate(a.c, b.c, f),
      h: interpolateAngle(aHue, bHue, f),
      alpha: interpolate(a.alpha, b.alpha, f),
    };
  },
};

/** Linear interpolation in the OkLCh color space. */
export const OkLChSpace = {
  fromColor: (c) => c.toOkLCh(),
  intoColor: (v) => Color.fromOkLCh(v.l, v.c, v.h, v.alpha),
  mix: (a, b, f) => {
    const aHue = a.c < 0.0003 ? b.h : a.h;
    const bHue = b.c < 0.0003 ? a.h : b.h;
    return {
      l: interpolate(a.l, b.l, f),
      c: interpolate(a.c, b.c, f),
      h: interpolateAngle(aHue, bHue, f),
      alpha: interpolate(a.alpha, b.alpha, f),
    };
  },
};

/**
 * The representation of a color scale: a list of color stops, where the
 * position defines where the color is placed from left (0.0) to right (1.0).
 */
export class ColorScale {
  constructor() {
    /** @type {{color: Color, position: Fraction}[]} */
    this.colorStops = [];
  }

  /** @returns {ColorScale} an empty color scale */
  static empty() {
    return new ColorScale();
  }

  /**
   * Add a `Color` at the given position.
   *
   * @param {Color} color
   * @param {Fraction} position
   * @returns {ColorScale} this scale, for chaining
   */
  addStop(color, position) {
    const existing = this.colorStops.find((stop) => position.value === stop.position.value);

    if (existing !== undefined) {
      existing.color = color;
    } else {
      const nextIndex = this.colorStops.findIndex((stop) => position.value < stop.position.value);
      const index = nextIndex === -1 ? this.colorStops.length : nextIndex;
      this.colorStops.splice(index, 0, { color, position });
    }

    return this;
  }

  /**
   * Get the color at the given position using the mixing function. No color is
   * returned if the position is not between two color stops or the scale holds
   * fewer than two stops.
   *
   * @param {Fraction} position
   * @param {(a: Color, b: Color, f: Fraction) => Color} mix
   * @returns {Color|null}
   */
  sample(position, mix) {
    if (this.colorStops.length < 2) {
      return null;
    }

    let leftStop = null;
    for (let i = this.colorStops.length - 1; i >= 0; i -= 1) {
      if (position.value >= this.colorStops[i].position.value) {
        leftStop = this.colorStops[i];
        break;
      }
    }

    const rightStop = this.colorStops.find((stop) => position.value <= stop.position.value) ?? null;

    if (leftStop === null || rightStop === null) {
      return null;
    }

    const diffColorStops = rightStop.position.value - leftStop.position.value;
    const diffPosition = position.value - leftStop.position.value;
    const localPosition = Fraction.from(diffPosition / diffColorStops);

    return mix(leftStop.color, rightStop.color, localPosition);
  }
}

export { Fraction } from './helper.js';
