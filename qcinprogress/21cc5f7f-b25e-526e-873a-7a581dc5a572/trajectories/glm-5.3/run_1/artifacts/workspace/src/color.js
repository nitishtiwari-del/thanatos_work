// Color representation, conversion and formatting, ported from the original
// `pastel` library (`src/lib.rs`).
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import * as numbers from './numbers.js';
import { clamp, interpolate, interpolateAngle, modPositive, maxPrecision } from './helper.js';
import { Hue } from './types.js';
import { Style } from './ansi.js';
import { ciede2000 } from './delta-e.js';

/** Illuminant D65 constants used for Lab color space conversions. */
const D65_XN = 0.950470;
const D65_YN = 1.0;
const D65_ZN = 1.088830;

/** Conversion factor between radians and degrees. */
const DEG2RAD = Math.PI / 180.0;
const RAD2DEG = 180.0 / Math.PI;

/** Integer power computed by repeated multiplication, like Rust's `powi`. */
function powi(base, exponent) {
  let result = base;
  for (let i = 1; i < exponent; i += 1) {
    result *= base;
  }
  return result;
}

/**
 * The representation of a color: a hue, saturation and lightness triple in the
 * HSL color space plus an alpha channel, together with the converters of every
 * color space the original supports.
 */
export class Color {
  /**
   * @param {number} hue - unclipped hue angle in degrees
   * @param {number} saturation - in the 0..1 range
   * @param {number} lightness - in the 0..1 range
   * @param {number} alpha - in the 0..1 range
   */
  constructor(hue, saturation, lightness, alpha) {
    this.hue = new Hue(hue);
    this.saturation = saturation;
    this.lightness = lightness;
    this.alpha = alpha;
  }

  /**
   * Create a color from HSL components. Values outside the 0..1 range will be
   * clamped.
   *
   * @param {number} hue
   * @param {number} saturation
   * @param {number} lightness
   * @param {number} alpha
   * @returns {Color}
   */
  static fromHsla(hue, saturation, lightness, alpha) {
    return new Color(
      hue,
      clamp(0.0, 1.0, saturation),
      clamp(0.0, 1.0, lightness),
      clamp(0.0, 1.0, alpha),
    );
  }

  /**
   * @param {number} hue
   * @param {number} saturation
   * @param {number} lightness
   * @returns {Color}
   */
  static fromHsl(hue, saturation, lightness) {
    return Color.fromHsla(hue, saturation, lightness, 1.0);
  }

  /**
   * Create a color from HSV components.
   *
   * @param {number} hue
   * @param {number} saturation
   * @param {number} value
   * @param {number} alpha
   * @returns {Color}
   */
  static fromHsva(hue, saturation, value, alpha) {
    const lightness = value * (1.0 - saturation / 2.0);
    const saturationHsl =
      lightness > 0.0 && lightness < 1.0
        ? (value - lightness) / Math.min(lightness, 1.0 - lightness)
        : 0.0;
    return Color.fromHsla(hue, saturationHsl, lightness, alpha);
  }

  /**
   * @param {number} hue
   * @param {number} saturation
   * @param {number} value
   * @returns {Color}
   */
  static fromHsv(hue, saturation, value) {
    return Color.fromHsva(hue, saturation, value, 1.0);
  }

  /**
   * Create a color from integer RGB values between 0 and 255 and a floating
   * point alpha value between 0.0 and 1.0.
   *
   * @param {number} r
   * @param {number} g
   * @param {number} b
   * @param {number} alpha
   * @returns {Color}
   */
  static fromRgba(r, g, b, alpha) {
    const maxChroma = Math.max(r, g, b);
    const minChroma = Math.min(r, g, b);
    const chroma = maxChroma - minChroma;
    const chromaS = chroma / 255.0;

    const rS = r / 255.0;
    const gS = g / 255.0;
    const bS = b / 255.0;

    const hue =
      60.0 *
      (chroma === 0
        ? 0.0
        : r === maxChroma
          ? modPositive((gS - bS) / chromaS, 6.0)
          : g === maxChroma
            ? (bS - rS) / chromaS + 2.0
            : (rS - gS) / chromaS + 4.0);

    const lightness = (maxChroma + minChroma) / (255.0 * 2.0);
    const saturation =
      chroma === 0 ? 0.0 : chromaS / (1.0 - Math.abs(2.0 * lightness - 1.0));

    return Color.fromHsla(hue, saturation, lightness, alpha);
  }

  /**
   * @param {number} r
   * @param {number} g
   * @param {number} b
   * @returns {Color}
   */
  static fromRgb(r, g, b) {
    return Color.fromRgba(r, g, b, 1.0);
  }

  /**
   * Create a color from RGB and alpha values between 0.0 and 1.0. Values
   * outside this range will be clamped.
   *
   * @param {number} r
   * @param {number} g
   * @param {number} b
   * @param {number} alpha
   * @returns {Color}
   */
  static fromRgbaFloat(r, g, b, alpha) {
    return Color.fromRgba(
      numbers.toU8(numbers.round(clamp(0.0, 255.0, 255.0 * r))),
      numbers.toU8(numbers.round(clamp(0.0, 255.0, 255.0 * g))),
      numbers.toU8(numbers.round(clamp(0.0, 255.0, 255.0 * b))),
      alpha,
    );
  }

  /**
   * @param {number} r
   * @param {number} g
   * @param {number} b
   * @returns {Color}
   */
  static fromRgbFloat(r, g, b) {
    return Color.fromRgbaFloat(r, g, b, 1.0);
  }

  /**
   * Create a color from XYZ coordinates in the CIE 1931 color space.
   *
   * @param {number} x
   * @param {number} y
   * @param {number} z
   * @param {number} alpha
   * @returns {Color}
   */
  static fromXyz(x, y, z, alpha) {
    const gamma = (c) =>
      c <= 0.0031308 ? 12.92 * c : 1.055 * Math.pow(c, 1.0 / 2.4) - 0.055;
    const r = gamma(3.2406 * x - 1.5372 * y - 0.4986 * z);
    const g = gamma(-0.9689 * x + 1.8758 * y + 0.0415 * z);
    const b = gamma(0.0557 * x - 0.2040 * y + 1.0570 * z);
    return Color.fromRgbaFloat(r, g, b, alpha);
  }

  /**
   * Create a color from LMS coordinates.
   *
   * @param {number} long
   * @param {number} medium
   * @param {number} short
   * @param {number} alpha
   * @returns {Color}
   */
  static fromLms(long, medium, short, alpha) {
    const x = 1.9102 * long - 1.11212 * medium + 0.201908 * short;
    const y = 0.37095 * long + 0.629054 * medium + 0.0 * short;
    const z = 0.0 * long + 0.0 * medium + 1.0 * short;
    return Color.fromXyz(x, y, z, alpha);
  }

  /**
   * Create a color from CIE L*a*b* components.
   *
   * @param {number} l
   * @param {number} a
   * @param {number} b
   * @param {number} alpha
   * @returns {Color}
   */
  static fromLab(l, a, b, alpha) {
    const delta = 6.0 / 29.0;
    const finv = (t) => (t > delta ? Math.pow(t, 3.0) : 3.0 * delta * delta * (t - 4.0 / 29.0));

    const l_ = (l + 16.0) / 116.0;
    const x = D65_XN * finv(l_ + a / 500.0);
    const y = D65_YN * finv(l_);
    const z = D65_ZN * finv(l_ - b / 200.0);
    return Color.fromXyz(x, y, z, alpha);
  }

  /**
   * Create a color from CIE LCh components.
   *
   * @param {number} l
   * @param {number} c
   * @param {number} h - hue in degrees
   * @param {number} alpha
   * @returns {Color}
   */
  static fromLch(l, c, h, alpha) {
    const a = c * Math.cos(h * DEG2RAD);
    const b = c * Math.sin(h * DEG2RAD);
    return Color.fromLab(l, a, b, alpha);
  }

  /**
   * Create a color from OkLab components.
   *
   * @param {number} l
   * @param {number} a
   * @param {number} b
   * @param {number} alpha
   * @returns {Color}
   */
  static fromOkLab(l, a, b, alpha) {
    const lCubed = powi(1.0 * l + 0.39633779 * a + 0.21580376 * b, 3);
    const mCubed = powi(1.00000001 * l + -0.10556134 * a + -0.06385417 * b, 3);
    const sCubed = powi(1.00000005 * l + -0.08948418 * a + -1.29148554 * b, 3);

    const x = 1.22701385 * lCubed + -0.55779998 * mCubed + 0.28125615 * sCubed;
    const y = -0.04058018 * lCubed + 1.11225687 * mCubed + -0.07167668 * sCubed;
    const z = -0.07638128 * lCubed + -0.42148198 * mCubed + 1.58616322 * sCubed;
    return Color.fromXyz(x, y, z, alpha);
  }

  /**
   * Create a color from OkLCh components.
   *
   * @param {number} l
   * @param {number} c
   * @param {number} h - hue in degrees
   * @param {number} alpha
   * @returns {Color}
   */
  static fromOkLch(l, c, h, alpha) {
    const a = c * Math.cos(h * DEG2RAD);
    const b = c * Math.sin(h * DEG2RAD);
    return Color.fromOkLab(l, a, b, alpha);
  }

  /**
   * Create a color from the four colours of the CMYK model (values in the
   * 0..100 range).
   *
   * @param {number} c
   * @param {number} m
   * @param {number} y
   * @param {number} k
   * @returns {Color}
   */
  static fromCmyk(c, m, y, k) {
    const r = 255.0 * ((1.0 - c) / 100.0) * ((1.0 - k) / 100.0);
    const g = 255.0 * ((1.0 - m) / 100.0) * ((1.0 - k) / 100.0);
    const b = 255.0 * ((1.0 - y) / 100.0) * ((1.0 - k) / 100.0);
    return Color.fromRgbaFloat(r, g, b, 1.0);
  }

  /**
   * Create a color from an 8-bit ANSI escape code.
   *
   * See: <https://en.wikipedia.org/wiki/ANSI_escape_code>
   *
   * @param {number} code
   * @returns {Color}
   */
  static fromAnsi8bit(code) {
    if (code <= 15) {
      const [r, g, b] = ANSI8BIT_BASE[code];
      return Color.fromRgb(r, g, b);
    }
    if (code <= 231) {
      // 6 x 6 x 6 cube of 216 colors. We need to decode from
      //
      //    code = 16 + 36 × r + 6 × g + b
      const codeRgb = code - 16;
      const blue = codeRgb % 6;
      const codeRg = (codeRgb - blue) / 6;
      const green = codeRg % 6;
      const red = (codeRg - green) / 6;
      return Color.fromRgb(cubeTo8bit(red), cubeTo8bit(green), cubeTo8bit(blue));
    }
    // grayscale from (almost) black to (almost) white in 24 steps
    const grayValue = 10 * (code - 232) + 8;
    return Color.fromRgb(grayValue, grayValue, grayValue);
  }

  /** Pure black. @returns {Color} */
  static black() {
    return Color.fromHsl(0.0, 0.0, 0.0);
  }

  /** Pure white. @returns {Color} */
  static white() {
    return Color.fromHsl(0.0, 0.0, 1.0);
  }

  /** Red (`#ff0000`) @returns {Color} */
  static red() {
    return Color.fromRgb(255, 0, 0);
  }

  /** Green (`#008000`) @returns {Color} */
  static green() {
    return Color.fromRgb(0, 128, 0);
  }

  /** Blue (`#0000ff`) @returns {Color} */
  static blue() {
    return Color.fromRgb(0, 0, 255);
  }

  /** Yellow (`#ffff00`) @returns {Color} */
  static yellow() {
    return Color.fromRgb(255, 255, 0);
  }

  /** Fuchsia (`#ff00ff`) @returns {Color} */
  static fuchsia() {
    return Color.fromRgb(255, 0, 255);
  }

  /** Aqua (`#00ffff`) @returns {Color} */
  static aqua() {
    return Color.fromRgb(0, 255, 255);
  }

  /** Lime (`#00ff00`) @returns {Color} */
  static lime() {
    return Color.fromRgb(0, 255, 0);
  }

  /** Maroon (`#800000`) @returns {Color} */
  static maroon() {
    return Color.fromRgb(128, 0, 0);
  }

  /** Olive (`#808000`) @returns {Color} */
  static olive() {
    return Color.fromRgb(128, 128, 0);
  }

  /** Navy (`#000080`) @returns {Color} */
  static navy() {
    return Color.fromRgb(0, 0, 128);
  }

  /** Purple (`#800080`) @returns {Color} */
  static purple() {
    return Color.fromRgb(128, 0, 128);
  }

  /** Teal (`#008080`) @returns {Color} */
  static teal() {
    return Color.fromRgb(0, 128, 128);
  }

  /** Silver (`#c0c0c0`) @returns {Color} */
  static silver() {
    return Color.fromRgb(192, 192, 192);
  }

  /** Gray (`#808080`) @returns {Color} */
  static gray() {
    return Color.fromRgb(128, 128, 128);
  }

  /**
   * Create a gray tone from a lightness value (0.0 is black, 1.0 is white).
   *
   * @param {number} lightness
   * @returns {Color}
   */
  static graytone(lightness) {
    return Color.fromHsl(0.0, 0.0, lightness);
  }

  /**
   * Return the color as an integer in RGB representation (`0xRRGGBB`).
   *
   * @returns {number}
   */
  toU32() {
    const rgba = this.toRgba();
    return (rgba.r * 65536 + rgba.g * 256 + rgba.b) >>> 0;
  }

  /**
   * Parse the RGBA representation (`0xAARRGGBB`) of an u32 into a Color.
   *
   * @param {number} n
   * @returns {Color}
   */
  static fromU32(n) {
    const a = n >>> 24;
    const r = (n >>> 16) & 0xff;
    const g = (n >>> 8) & 0xff;
    const b = n & 0xff;
    return Color.fromRgba(r, g, b, a);
  }

  /**
   * Convert the color to hue, saturation, lightness and alpha values.
   *
   * @returns {{ h: number, s: number, l: number, alpha: number }}
   */
  toHsla() {
    return {
      h: this.hue.value(),
      s: this.saturation,
      l: this.lightness,
      alpha: this.alpha,
    };
  }

  /**
   * Convert the color to hue, saturation, value and alpha values.
   *
   * @returns {{ h: number, s: number, v: number, alpha: number }}
   */
  toHsva() {
    const lightness = this.lightness;
    const value = lightness + this.saturation * Math.min(lightness, 1.0 - lightness);
    const saturation = value > 0.0 ? 2.0 * (1.0 - lightness / value) : 0.0;
    return { h: this.hue.value(), s: saturation, v: value, alpha: this.alpha };
  }

  /**
   * Convert the color to red, green, blue (integers in 0..255) and alpha values.
   *
   * @returns {{ r: number, g: number, b: number, alpha: number }}
   */
  toRgba() {
    const c = this.toRgbaFloat();
    return {
      r: numbers.toU8(numbers.round(255.0 * c.r)),
      g: numbers.toU8(numbers.round(255.0 * c.g)),
      b: numbers.toU8(numbers.round(255.0 * c.b)),
      alpha: this.alpha,
    };
  }

  /**
   * Convert the color to red, green, blue and alpha values, all in the 0..1
   * range.
   *
   * @returns {{ r: number, g: number, b: number, alpha: number }}
   */
  toRgbaFloat() {
    const h_s = this.hue.value() / 60.0;
    const chr = (1.0 - Math.abs(2.0 * this.lightness - 1.0)) * this.saturation;
    const m = this.lightness - chr / 2.0;
    const x = chr * (1.0 - Math.abs((h_s % 2.0) - 1.0));

    let r;
    let g;
    let b;
    if (h_s < 1.0) {
      [r, g, b] = [chr, x, 0.0];
    } else if (h_s >= 1.0 && h_s < 2.0) {
      [r, g, b] = [x, chr, 0.0];
    } else if (h_s >= 2.0 && h_s < 3.0) {
      [r, g, b] = [0.0, chr, x];
    } else if (h_s >= 3.0 && h_s < 4.0) {
      [r, g, b] = [0.0, x, chr];
    } else if (h_s >= 4.0 && h_s < 5.0) {
      [r, g, b] = [x, 0.0, chr];
    } else {
      [r, g, b] = [chr, 0.0, x];
    }

    return { r: r + m, g: g + m, b: b + m, alpha: this.alpha };
  }

  /**
   * Get XYZ coordinates according to the CIE 1931 color space.
   *
   * @returns {{ x: number, y: number, z: number, alpha: number }}
   */
  toXyz() {
    const finv = (c) =>
      c <= 0.04045 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4);
    const rec = this.toRgbaFloat();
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
   * @returns {{ l: number, m: number, s: number, alpha: number }}
   */
  toLms() {
    const { x, y, z } = this.toXyz();
    return {
      l: 0.38971 * x + 0.68898 * y - 0.07868 * z,
      m: -0.22981 * x + 1.1834 * y + 0.04641 * z,
      s: 0.0 * x + 0.0 * y + 1.0 * z,
      alpha: this.alpha,
    };
  }

  /**
   * Get L, a and b coordinates according to the Lab color space.
   *
   * @returns {{ l: number, a: number, b: number, alpha: number }}
   */
  toLab() {
    const rec = this.toXyz();
    const cut = Math.pow(6.0 / 29.0, 3.0);
    const f = (t) =>
      t > cut ? Math.pow(t, 1.0 / 3.0) : (1.0 / 3.0) * Math.pow(29.0 / 6.0, 2.0) * t + 4.0 / 29.0;

    const fy = f(rec.y / D65_YN);
    return {
      l: 116.0 * fy - 16.0,
      a: 500.0 * (f(rec.x / D65_XN) - fy),
      b: 200.0 * (fy - f(rec.z / D65_ZN)),
      alpha: this.alpha,
    };
  }

  /**
   * Get L, C and h coordinates according to the CIE LCh color space.
   *
   * @returns {{ l: number, c: number, h: number, alpha: number }}
   */
  toLch() {
    const { l, a, b } = this.toLab();
    return {
      l,
      c: Math.sqrt(a * a + b * b),
      h: modPositive(Math.atan2(b, a) * RAD2DEG, 360.0),
      alpha: this.alpha,
    };
  }

  /**
   * Get L, a and b coordinates according to the OkLab color space.
   *
   * @returns {{ l: number, a: number, b: number, alpha: number }}
   */
  toOkLab() {
    const rec = this.toXyz();

    // https://bottosson.github.io/posts/oklab/#converting-from-xyz-to-oklab
    const long = Math.pow(0.8189330101 * rec.x + 0.3618667424 * rec.y + -0.1288597137 * rec.z, 1.0 / 3.0);
    const medium = Math.pow(0.0329845436 * rec.x + 0.9293118715 * rec.y + 0.0361456387 * rec.z, 1.0 / 3.0);
    const short = Math.pow(0.0482003018 * rec.x + 0.2643662691 * rec.y + 0.633851707 * rec.z, 1.0 / 3.0);

    return {
      l: 0.2104542553 * long + 0.793617785 * medium + -0.0040720468 * short,
      a: 1.9779984951 * long + -2.428592205 * medium + 0.4505937099 * short,
      b: 0.0259040371 * long + 0.7827717662 * medium + -0.808675766 * short,
      alpha: rec.alpha,
    };
  }

  /**
   * Get L, C and h coordinates according to the OkLCh color space.
   *
   * @returns {{ l: number, c: number, h: number, alpha: number }}
   */
  toOkLch() {
    const { l, a, b } = this.toOkLab();
    return {
      l,
      c: Math.sqrt(a * a + b * b),
      h: modPositive(Math.atan2(b, a) * RAD2DEG, 360.0),
      alpha: this.alpha,
    };
  }

  /**
   * Convert the color to its cyan, magenta, yellow, and black values.
   *
   * @returns {{ c: number, m: number, y: number, k: number }}
   */
  toCmyk() {
    const rgba = this.toRgba();
    const r = rgba.r / 255.0;
    const g = rgba.g / 255.0;
    const b = rgba.b / 255.0;
    const biggest = r >= g && r >= b ? r : g >= r && g >= b ? g : b;
    const outK = 1.0 - biggest;
    const outC = (1.0 - r - outK) / biggest;
    const outM = (1.0 - g - outK) / biggest;
    const outY = (1.0 - b - outK) / biggest;

    return {
      c: Number.isNaN(outC) ? 0.0 : outC,
      m: Number.isNaN(outM) ? 0.0 : outM,
      y: Number.isNaN(outY) ? 0.0 : outY,
      k: outK,
    };
  }

  /**
   * Rotate along the "hue" axis.
   *
   * @param {number} delta - angle in degrees
   * @returns {Color}
   */
  rotateHue(delta) {
    return Color.fromHsla(
      this.hue.value() + delta,
      this.saturation,
      this.lightness,
      this.alpha,
    );
  }

  /**
   * Get the complementary color (hue rotated by 180°).
   *
   * @returns {Color}
   */
  complementary() {
    return this.rotateHue(180.0);
  }

  /**
   * Lighten a color by adding a certain amount (number between -1.0 and 1.0)
   * to the lightness channel. If the number is negative, the color is darkened.
   *
   * @param {number} f
   * @returns {Color}
   */
  lighten(f) {
    return Color.fromHsla(this.hue.value(), this.saturation, this.lightness + f, this.alpha);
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
    return Color.fromHsla(this.hue.value(), this.saturation + f, this.lightness, this.alpha);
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
   * Adjust the cone perception of a color to simulate what a colorblind person
   * sees.
   *
   * @param {string} cbTy - one of 'prot', 'deuter', 'trit'
   * @returns {Color}
   */
  simulateColorblindness(cbTy) {
    // Coefficients taken from
    // https://ixora.io/projects/colorblindness/color-blindness-simulation-research/
    let l;
    let m;
    let s;
    let alpha;
    if (cbTy === 'prot') {
      const lms = this.toLms();
      alpha = lms.alpha;
      l = 1.05118294 * lms.m - 0.05116099 * lms.s;
      m = lms.m;
      s = lms.s;
    } else if (cbTy === 'deuter') {
      const lms = this.toLms();
      alpha = lms.alpha;
      l = lms.l;
      m = 0.9513092 * lms.l + 0.04866992 * lms.s;
      s = lms.s;
    } else {
      const lms = this.toLms();
      alpha = lms.alpha;
      l = lms.l;
      m = lms.m;
      s = -0.86744736 * lms.l + 1.86727089 * lms.m;
    }
    return Color.fromLms(l, m, s, alpha);
  }

  /**
   * Convert a color to a gray tone with the same perceived luminance.
   *
   * @returns {Color}
   */
  toGray() {
    const hue = this.hue;
    const c = this.toLch();

    // the desaturation step is only needed to correct minor rounding errors.
    const gray = Color.fromLch(c.l, 0.0, 0.0, 1.0).desaturate(1.0);

    // Restore the hue value (does not alter the color, but makes it able to
    // add saturation again)
    gray.hue = hue;

    return gray;
  }

  /**
   * The perceived brightness of the color (a number between 0.0 and 1.0).
   *
   * @returns {number}
   */
  brightness() {
    const c = this.toRgbaFloat();
    return (299.0 * c.r + 587.0 * c.g + 114.0 * c.b) / 1000.0;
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
   * @returns {number}
   */
  luminance() {
    const f = (s) => (s <= 0.03928 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4));
    const c = this.toRgbaFloat();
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
   * Return a readable foreground text color (either `black` or `white`) for a
   * given background color.
   *
   * @returns {Color}
   */
  textColor() {
    const THRESHOLD = 0.179;
    return this.luminance() > THRESHOLD ? Color.black() : Color.white();
  }

  /**
   * A style with this color as the foreground, like the `ToAnsiStyle` trait of
   * the original.
   *
   * @returns {Style}
   */
  ansiStyle() {
    const style = new Style();
    style.foreground(this);
    return style;
  }

  /**
   * Compute the perceived 'distance' between two colors according to the CIE76
   * delta-E standard.
   *
   * @param {Color} other
   * @returns {number}
   */
  distanceDeltaECie76(other) {
    const a = this.toLab();
    const b = other.toLab();
    return Math.sqrt(powi(a.l - b.l, 2) + powi(a.a - b.a, 2) + powi(a.b - b.b, 2));
  }

  /**
   * Compute the perceived 'distance' between two colors according to the
   * CIEDE2000 delta-E standard.
   *
   * @param {Color} other
   * @returns {number}
   */
  distanceDeltaECiede2000(other) {
    return ciede2000(this.toLab(), other.toLab());
  }

  /**
   * Mix two colors by linearly interpolating between them in the specified
   * color space. For the angle-like components (hue), the shortest path along
   * the unit circle is chosen.
   *
   * @param {Color} other
   * @param {Fraction} fraction
   * @param {string} colorSpace
   * @returns {Color}
   */
  mix(other, fraction, colorSpace) {
    return mixInColorSpace(this, other, fraction, colorSpace);
  }

  /**
   * Alpha composite two colors, placing the second over the first.
   *
   * @param {Color} source
   * @returns {Color}
   */
  composite(source) {
    const backdrop = this.toRgba();
    const src = source.toRgba();

    /**
     * @param {number} cA
     * @param {number} aA
     * @param {number} cB
     * @param {number} aB
     * @param {number} aO
     * @returns {number}
     */
    const compositeChannel = (cA, aA, cB, aB, aO) =>
      numbers.toU8((cA * aA + cB * aB * (1.0 - aA)) / aO);

    const a = src.alpha + backdrop.alpha * (1.0 - src.alpha);
    const r = compositeChannel(src.r, src.alpha, backdrop.r, backdrop.alpha, a);
    const g = compositeChannel(src.g, src.alpha, backdrop.g, backdrop.alpha, a);
    const b = compositeChannel(src.b, src.alpha, backdrop.b, backdrop.alpha, a);

    return Color.fromRgba(r, g, b, a);
  }

  /**
   * Check equality against another color by comparing the (integer) RGB and
   * alpha values.
   *
   * @param {Color} other
   * @returns {boolean}
   */
  equals(other) {
    const a = this.toRgba();
    const b = other.toRgba();
    return a.r === b.r && a.g === b.g && a.b === b.b && a.alpha === b.alpha;
  }

  /**
   * Approximate the color by its closest 8-bit ANSI color (as measured by the
   * perceived color distance).
   *
   * See: <https://en.wikipedia.org/wiki/ANSI_escape_code>
   *
   * @returns {number}
   */
  toAnsi8bit() {
    const selfLab = this.toLab();
    if (ansiLabRepresentations === null) {
      const codes = [];
      const labs = [];
      for (let code = 16; code <= 255; code += 1) {
        codes.push(code);
        labs.push(Color.fromAnsi8bit(code).toLab());
      }
      ansiLabRepresentations = { codes, labs };
    }
    const { codes, labs } = ansiLabRepresentations;
    let best = codes[0];
    let bestDistance = Number.MAX_VALUE;
    for (let i = 0; i < codes.length; i += 1) {
      // The original compares the distances as whole numbers.
      const distance = Math.trunc(ciede2000(selfLab, labs[i]));
      if (distance < bestDistance) {
        bestDistance = distance;
        best = codes[i];
      }
    }
    return best;
  }

  /**
   * Return an ANSI escape sequence in 8-bit or 24-bit representation:
   * 8-bit: `ESC[38;5;CODEm`, 24-bit: `ESC[38;2;R;G;Bm`.
   *
   * @param {string} mode - one of the `Mode` values of `ansi.js`
   * @returns {string}
   */
  toAnsiSequence(mode) {
    if (mode === 'Ansi8Bit') {
      return `\x1b[38;5;${this.toAnsi8bit()}m`;
    }
    const rgba = this.toRgba();
    return `\x1b[38;2;${rgba.r};${rgba.g};${rgba.b}m`;
  }

  /**
   * Format the color like the original's `Display` implementation (HSL with
   * shortest float representation).
   *
   * @returns {string}
   */
  toString() {
    const hsl = this.toHsla();
    return `hsl(${numbers.displayFloat(hsl.h)}, ${numbers.displayFloat(hsl.s)}, ${numbers.displayFloat(hsl.l)})`;
  }

  /**
   * Format the color as an HSL-representation string
   * (`hsla(123, 50.3%, 80.1%, 0.4)`).
   *
   * @param {string} format - `Format.Spaces` or `Format.NoSpaces`
   * @returns {string}
   */
  toHslString(format) {
    const space = format === Format.Spaces ? ' ' : '';
    const [aPrefix, a] =
      this.alpha === 1.0
        ? ['', '']
        : ['a', `${',' + space}${maxPrecision(this.alpha)}`];
    return `hsl${aPrefix}(${numbers.formatFixed(this.hue.value(), 0)},${space}${numbers.formatFixed(100.0 * this.saturation, 1)}%,${space}${numbers.formatFixed(100.0 * this.lightness, 1)}%${a})`;
  }

  /**
   * Format the color as an HSV-representation string.
   *
   * @param {string} format
   * @returns {string}
   */
  toHsvString(format) {
    const hsv = this.toHsva();
    const space = format === Format.Spaces ? ' ' : '';
    const [aPrefix, a] =
      hsv.alpha === 1.0
        ? ['', '']
        : ['a', `${',' + space}${maxPrecision(hsv.alpha)}`];
    return `hsv${aPrefix}(${numbers.formatFixed(hsv.h, 0)},${space}${numbers.formatFixed(100.0 * hsv.s, 1)}%,${space}${numbers.formatFixed(100.0 * hsv.v, 1)}%${a})`;
  }

  /**
   * Format the color as a RGB-representation string (`rgba(255, 127, 0, 0.5)`).
   *
   * @param {string} format
   * @returns {string}
   */
  toRgbString(format) {
    const rgba = this.toRgba();
    const space = format === Format.Spaces ? ' ' : '';
    const [aPrefix, a] =
      this.alpha === 1.0
        ? ['', '']
        : ['a', `${',' + space}${maxPrecision(rgba.alpha)}`];
    return `rgb${aPrefix}(${rgba.r},${space}${rgba.g},${space}${rgba.b}${a})`;
  }

  /**
   * Format the color as a floating point RGB-representation string.
   *
   * @param {string} format
   * @returns {string}
   */
  toRgbFloatString(format) {
    const rgba = this.toRgbaFloat();
    const space = format === Format.Spaces ? ' ' : '';
    const [aPrefix, a] =
      this.alpha === 1.0
        ? ['', '']
        : ['a', `${',' + space}${maxPrecision(rgba.alpha)}`];
    return `rgb${aPrefix}(${numbers.formatFixed(rgba.r, 3)},${space}${numbers.formatFixed(rgba.g, 3)},${space}${numbers.formatFixed(rgba.b, 3)}${a})`;
  }

  /**
   * Format the color as a RGB-representation string (`#fc0070`).
   *
   * @param {boolean} leadingHash
   * @returns {string}
   */
  toRgbHexString(leadingHash) {
    const rgba = this.toRgba();
    const alpha =
      rgba.alpha === 1.0
        ? ''
        : numbers
            .toU8(numbers.round(rgba.alpha * 255.0))
            .toString(16)
            .padStart(2, '0');
    return `${leadingHash ? '#' : ''}${rgba.r.toString(16).padStart(2, '0')}${rgba.g.toString(16).padStart(2, '0')}${rgba.b.toString(16).padStart(2, '0')}${alpha}`;
  }

  /**
   * Format the color as a CMYK-representation string (`cmyk(0, 50, 100, 100)`).
   *
   * @param {string} format
   * @returns {string}
   */
  toCmykString(format) {
    const cmyk = this.toCmyk();
    const space = format === Format.Spaces ? ' ' : '';
    const c = numbers.displayFloat(numbers.round(cmyk.c * 100.0));
    const m = numbers.displayFloat(numbers.round(cmyk.m * 100.0));
    const y = numbers.displayFloat(numbers.round(cmyk.y * 100.0));
    const k = numbers.displayFloat(numbers.round(cmyk.k * 100.0));
    return `cmyk(${c},${space}${m},${space}${y},${space}${k})`;
  }

  /**
   * Format the color as a Lab-representation string (`Lab(41, 83, -93, 0.5)`).
   *
   * @param {string} format
   * @returns {string}
   */
  toLabString(format) {
    const lab = this.toLab();
    const space = format === Format.Spaces ? ' ' : '';
    const alpha =
      this.alpha === 1.0 ? '' : `${',' + space}${maxPrecision(this.alpha)}`;
    return `Lab(${numbers.formatFixed(lab.l, 0)},${space}${numbers.formatFixed(lab.a, 0)},${space}${numbers.formatFixed(lab.b, 0)}${alpha})`;
  }

  /**
   * Format the color as an OkLab-representation string.
   *
   * @param {string} format
   * @returns {string}
   */
  toOkLabString(format) {
    const oklab = this.toOkLab();
    const space = format === Format.Spaces ? ' ' : '';
    const alpha =
      this.alpha === 1.0 ? '' : `${',' + space}${maxPrecision(this.alpha)}`;
    return `OkLab(${numbers.formatFixed(oklab.l, 4)},${space}${numbers.formatFixed(oklab.a, 4)},${space}${numbers.formatFixed(oklab.b, 4)}${alpha})`;
  }

  /**
   * Format the color as a LCh-representation string (`LCh(0.3, 0.2, 0.1, 0.5)`).
   *
   * @param {string} format
   * @returns {string}
   */
  toLchString(format) {
    const lch = this.toLch();
    const space = format === Format.Spaces ? ' ' : '';
    const alpha =
      this.alpha === 1.0 ? '' : `${',' + space}${maxPrecision(this.alpha)}`;
    return `LCh(${numbers.formatFixed(lch.l, 0)},${space}${numbers.formatFixed(lch.c, 0)},${space}${numbers.formatFixed(lch.h, 0)}${alpha})`;
  }

  /**
   * Format the color as an OkLCh-representation string.
   *
   * @param {string} format
   * @returns {string}
   */
  toOkLchString(format) {
    const oklch = this.toOkLch();
    const space = format === Format.Spaces ? ' ' : '';
    const alpha =
      this.alpha === 1.0 ? '' : `${',' + space}${maxPrecision(this.alpha)}`;
    return `OkLCh(${numbers.formatFixed(oklch.l, 4)},${space}${numbers.formatFixed(oklch.c, 4)},${space}${numbers.formatFixed(oklch.h, 4)}${alpha})`;
  }
}

/** Output format for the `to_*_string` functions: with or without spaces. */
export const Format = {
  Spaces: 'Spaces',
  NoSpaces: 'NoSpaces',
};

/**
 * The 8-bit color codes 16..=255 with their Lab representations, computed once
 * on first use (like the original's `Lazy` static).
 *
 * @type {{ codes: number[], labs: { l: number, a: number, b: number }[] } | null}
 */
let ansiLabRepresentations = null;

/**
 * @param {number} code - cube coordinate, smaller than 6
 * @returns {number}
 */
function cubeTo8bit(code) {
  return code === 0 ? 0 : 55 + 40 * code;
}

/** The RGB values of the 16 base ANSI colors. */
const ANSI8BIT_BASE = [
  [0, 0, 0],
  [128, 0, 0],
  [0, 128, 0],
  [128, 128, 0],
  [0, 0, 128],
  [128, 0, 128],
  [0, 128, 128],
  [192, 192, 192],
  [128, 128, 128],
  [255, 0, 0],
  [0, 255, 0],
  [255, 255, 0],
  [0, 0, 255],
  [255, 0, 255],
  [0, 255, 255],
  [255, 255, 255],
];

/**
 * Create a color from an 8-bit ANSI escape code.
 *
 * See: <https://en.wikipedia.org/wiki/ANSI_escape_code>
 *
 * @param {number} code
 * @returns {Color}
 */
/**
 * Fraction of a mix, clamped to the 0..1 range.
 */
export class Fraction {
  /**
   * @param {number} value - fraction in the 0..1 range
   */
  constructor(value) {
    this.value = clamp(0.0, 1.0, value);
  }

  /**
   * @param {number} value
   * @returns {Fraction}
   */
  static from(value) {
    return new Fraction(value);
  }

  /** @returns {Fraction} */
  inverse() {
    return new Fraction(1 - this.value);
  }
}

/**
 * Mix two colors in the given color space.
 *
 * @param {Color} first - color at fraction 0
 * @param {Color} second - color at fraction 1
 * @param {Fraction} fraction
 * @param {string} colorSpace
 * @returns {Color}
 */
export function mixInColorSpace(first, second, fraction, colorSpace) {
  const f = fraction.value;
  switch (colorSpace) {
    case ColorSpace.RGB: {
      const a = first.toRgbaFloat();
      const b = second.toRgbaFloat();
      return Color.fromRgbaFloat(
        interpolate(a.r, b.r, f),
        interpolate(a.g, b.g, f),
        interpolate(a.b, b.b, f),
        interpolate(a.alpha, b.alpha, f),
      );
    }
    case ColorSpace.HSL: {
      const a = first.toHsla();
      const b = second.toHsla();
      // make sure that the hue is preserved when mixing with gray colors
      const aHue = a.s < 0.0001 ? b.h : a.h;
      const bHue = b.s < 0.0001 ? a.h : b.h;
      return Color.fromHsla(
        interpolateAngle(aHue, bHue, f),
        interpolate(a.s, b.s, f),
        interpolate(a.l, b.l, f),
        interpolate(a.alpha, b.alpha, f),
      );
    }
    case ColorSpace.Lab: {
      const a = first.toLab();
      const b = second.toLab();
      return Color.fromLab(
        interpolate(a.l, b.l, f),
        interpolate(a.a, b.a, f),
        interpolate(a.b, b.b, f),
        interpolate(a.alpha, b.alpha, f),
      );
    }
    case ColorSpace.LCh: {
      const a = first.toLch();
      const b = second.toLch();
      // make sure that the hue is preserved when mixing with gray colors
      const aHue = a.c < 0.1 ? b.h : a.h;
      const bHue = b.c < 0.1 ? a.h : b.h;
      return Color.fromLch(
        interpolate(a.l, b.l, f),
        interpolate(a.c, b.c, f),
        interpolateAngle(aHue, bHue, f),
        interpolate(a.alpha, b.alpha, f),
      );
    }
    case ColorSpace.OkLab: {
      const a = first.toOkLab();
      const b = second.toOkLab();
      return Color.fromOkLab(
        interpolate(a.l, b.l, f),
        interpolate(a.a, b.a, f),
        interpolate(a.b, b.b, f),
        interpolate(a.alpha, b.alpha, f),
      );
    }
    case ColorSpace.OkLCh: {
      const a = first.toOkLch();
      const b = second.toOkLch();
      // make sure that the hue is preserved when mixing with gray colors
      const aHue = a.c < 0.0003 ? b.h : a.h;
      const bHue = b.c < 0.0003 ? a.h : b.h;
      return Color.fromOkLch(
        interpolate(a.l, b.l, f),
        interpolate(a.c, b.c, f),
        interpolateAngle(aHue, bHue, f),
        interpolate(a.alpha, b.alpha, f),
      );
    }
    default:
      throw new Error(`unsupported color space for mixing: ${colorSpace}`);
  }
}

/** The color spaces supported by the mixing function. */
export const ColorSpace = {
  RGB: 'RGB',
  HSL: 'HSL',
  HSV: 'HSV',
  Lab: 'Lab',
  LCh: 'LCh',
  OkLab: 'OkLab',
  OkLCh: 'OkLCh',
  XYZ: 'XYZ',
  LMS: 'LMS',
};

/**
 * A representation of a color scale.
 *
 * The first `ColorStop` (position 0.0) defines the left end color, the last
 * (position 1.0) the right end color.
 */
export class ColorScale {
  constructor() {
    /** @type {{ color: Color, position: Fraction }[]} */
    this.colorStops = [];
  }

  /**
   * Add a color at the given position.
   *
   * @param {Color} color
   * @param {Fraction} position
   * @returns {ColorScale}
   */
  addStop(color, position) {
    const samePosition = this.colorStops.find(
      (stop) => position.value === stop.position.value,
    );
    if (samePosition !== undefined) {
      samePosition.color = color;
    } else {
      const nextIndex = this.colorStops.findIndex(
        (stop) => position.value < stop.position.value,
      );
      const index = nextIndex === -1 ? this.colorStops.length : nextIndex;
      this.colorStops.splice(index, 0, { color, position });
    }
    return this;
  }

  /**
   * Get the color at the given position using the given mixing function.
   *
   * @param {Fraction} position
   * @param {(a: Color, b: Color, f: Fraction) => Color} mix
   * @returns {Color|null} null if there are fewer than two color stops or the
   *     position is outside the scale
   */
  sample(position, mix) {
    if (this.colorStops.length < 2) {
      return null;
    }

    const leftStop = [...this.colorStops]
      .reverse()
      .find((stop) => position.value >= stop.position.value);
    const rightStop = this.colorStops.find(
      (stop) => position.value <= stop.position.value,
    );

    if (leftStop === undefined || rightStop === undefined) {
      return null;
    }

    const diffColorStops = rightStop.position.value - leftStop.position.value;
    const diffPosition = position.value - leftStop.position.value;
    const localPosition = new Fraction(diffPosition / diffColorStops);

    return mix(leftStop.color, rightStop.color, localPosition);
  }
}
