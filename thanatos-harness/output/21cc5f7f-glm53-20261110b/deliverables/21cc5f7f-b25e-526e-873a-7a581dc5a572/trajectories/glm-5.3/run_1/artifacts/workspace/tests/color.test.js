// Unit tests of the color library, ported from the tests in `src/lib.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import assert from 'node:assert/strict';
import { test } from 'node:test';

import {
  Color,
  ColorScale,
  Fraction,
  Format,
  ColorSpace,
  mixInColorSpace,
} from '../src/color.js';
import { parseColor } from '../src/parser.js';

/**
 * Colors are equal when their 8-bit RGBA representations are equal, like the
 * `PartialEq` implementation of the original.
 *
 * @param {Color} actual
 * @param {Color} expected
 */
function assertColorEqual(actual, expected) {
  assert.ok(
    actual.equals(expected),
    `expected ${expected.toString()}, got ${actual.toString()}`,
  );
}

/**
 * @param {Color} actual
 * @param {Color} expected
 */
function assertColorNotEqual(actual, expected) {
  assert.ok(
    !actual.equals(expected),
    `expected a color different from ${expected.toString()}`,
  );
}

/**
 * The `assert_almost_equal` helper of the original: colors that round-trip
 * through a conversion may differ by one in the 8-bit RGB channels.
 *
 * @param {Color} c1
 * @param {Color} c2
 */
function assertAlmostEqual(c1, c2) {
  const a = c1.toRgba();
  const b = c2.toRgba();
  assert.ok(Math.abs(a.r - b.r) <= 1);
  assert.ok(Math.abs(a.g - b.g) <= 1);
  assert.ok(Math.abs(a.b - b.b) <= 1);
}

test('color partial eq', () => {
  assertColorEqual(Color.fromHsl(120.0, 0.3, 0.5), Color.fromHsl(360.0 + 120.0, 0.3, 0.5));
  assertColorEqual(Color.fromRgba(1, 2, 3, 0.3), Color.fromRgba(1, 2, 3, 0.3));
  assertColorEqual(Color.black(), Color.fromHsl(123.0, 0.3, 0.0));
  assertColorEqual(Color.white(), Color.fromHsl(123.0, 0.3, 1.0));

  assertColorNotEqual(Color.fromHsl(120.0, 0.3, 0.5), Color.fromHsl(122.0, 0.3, 0.5));
  assertColorNotEqual(Color.fromHsl(120.0, 0.3, 0.5), Color.fromHsl(120.0, 0.32, 0.5));
  assertColorNotEqual(Color.fromHsl(120.0, 0.3, 0.5), Color.fromHsl(120.0, 0.3, 0.52));
  assertColorNotEqual(
    Color.fromHsla(120.0, 0.3, 0.5, 0.9),
    Color.fromHsla(120.0, 0.3, 0.5, 0.901),
  );
  assertColorNotEqual(Color.fromRgba(1, 2, 3, 0.3), Color.fromRgba(2, 2, 3, 0.3));
  assertColorNotEqual(Color.fromRgba(1, 2, 3, 0.3), Color.fromRgba(1, 3, 3, 0.3));
  assertColorNotEqual(Color.fromRgba(1, 2, 3, 0.3), Color.fromRgba(1, 2, 4, 0.3));
});

test('rgb to hsl conversion', () => {
  assertColorEqual(Color.white(), Color.fromRgbFloat(1.0, 1.0, 1.0));
  assertColorEqual(Color.gray(), Color.fromRgbFloat(0.5, 0.5, 0.5));
  assertColorEqual(Color.black(), Color.fromRgbFloat(0.0, 0.0, 0.0));
  assertColorEqual(Color.red(), Color.fromRgbFloat(1.0, 0.0, 0.0));
  assertColorEqual(Color.fromHsl(60.0, 1.0, 0.375), Color.fromRgbFloat(0.75, 0.75, 0.0));
  assertColorEqual(Color.green(), Color.fromRgbFloat(0.0, 0.5, 0.0));
  assertColorEqual(Color.fromHsl(240.0, 1.0, 0.75), Color.fromRgbFloat(0.5, 0.5, 1.0));
  assertColorEqual(Color.fromHsl(49.5, 0.893, 0.497), Color.fromRgbFloat(0.941, 0.785, 0.053));
  assertColorEqual(Color.fromHsl(162.4, 0.779, 0.447), Color.fromRgbFloat(0.099, 0.795, 0.591));
});

test('rgb roundtrip conversion', () => {
  /**
   * @param {number} h
   * @param {number} s
   * @param {number} l
   */
  const roundtrip = (h, s, l) => {
    const color1 = Color.fromHsl(h, s, l);
    const rgb = color1.toRgba();
    const color2 = Color.fromRgb(rgb.r, rgb.g, rgb.b);
    assertColorEqual(color1, color2);
  };

  roundtrip(0.0, 0.0, 1.0);
  roundtrip(0.0, 0.0, 0.5);
  roundtrip(0.0, 0.0, 0.0);
  roundtrip(60.0, 1.0, 0.375);
  roundtrip(120.0, 1.0, 0.25);
  roundtrip(240.0, 1.0, 0.75);
  roundtrip(49.5, 0.893, 0.497);
  roundtrip(162.4, 0.779, 0.447);

  for (let degree = 0; degree < 360; degree += 1) {
    roundtrip(degree, 0.5, 0.8);
  }
});

test('to u32', () => {
  assert.equal(0, Color.black().toU32());
  assert.equal(0xff0000, Color.red().toU32());
  assert.equal(0xffffff, Color.white().toU32());
  assert.equal(0xf4230f, Color.fromRgb(0xf4, 0x23, 0x0f).toU32());
});

test('hsva conversion', () => {
  assertColorEqual(
    Color.fromHsla(0.0, 1.0, 0.5, 0.5),
    Color.fromHsva(0.0, 1.0, 1.0, 0.5),
  );

  /**
   * @param {number} h
   * @param {number} s
   * @param {number} l
   */
  const roundtrip = (h, s, l) => {
    const color1 = Color.fromHsl(h, s, l);
    const hsva1 = color1.toHsva();
    const color2 = Color.fromHsva(hsva1.h, hsva1.s, hsva1.v, hsva1.alpha);
    assertAlmostEqual(color1, color2);
  };

  for (let hue = 0; hue < 360; hue += 1) {
    roundtrip(hue, 0.2, 0.8);
  }
});

test('xyz conversion', () => {
  assertColorEqual(Color.white(), Color.fromXyz(0.9505, 1.0, 1.089, 1.0));
  assertColorEqual(Color.red(), Color.fromXyz(0.4123, 0.2126, 0.01933, 1.0));
  assertColorEqual(
    Color.fromHsl(109.999, 0.08654, 0.407843),
    Color.fromXyz(0.13123, 0.15372, 0.13174, 1.0),
  );

  /**
   * @param {number} h
   * @param {number} s
   * @param {number} l
   */
  const roundtrip = (h, s, l) => {
    const color1 = Color.fromHsl(h, s, l);
    const xyz1 = color1.toXyz();
    const color2 = Color.fromXyz(xyz1.x, xyz1.y, xyz1.z, 1.0);
    assertAlmostEqual(color1, color2);
  };

  for (let hue = 0; hue < 360; hue += 1) {
    roundtrip(hue, 0.2, 0.8);
  }
});

test('lms conversion', () => {
  /**
   * @param {number} h
   * @param {number} s
   * @param {number} l
   */
  const roundtrip = (h, s, l) => {
    const color1 = Color.fromHsl(h, s, l);
    const lms1 = color1.toLms();
    const color2 = Color.fromLms(lms1.l, lms1.m, lms1.s, 1.0);
    assertAlmostEqual(color1, color2);
  };

  for (let hue = 0; hue < 360; hue += 1) {
    roundtrip(hue, 0.2, 0.8);
  }
});

test('lab conversion', () => {
  assertColorEqual(Color.red(), Color.fromLab(53.233, 80.109, 67.22, 1.0));

  /**
   * @param {number} h
   * @param {number} s
   * @param {number} l
   */
  const roundtrip = (h, s, l) => {
    const color1 = Color.fromHsl(h, s, l);
    const lab1 = color1.toLab();
    const color2 = Color.fromLab(lab1.l, lab1.a, lab1.b, 1.0);
    assertAlmostEqual(color1, color2);
  };

  for (let hue = 0; hue < 360; hue += 1) {
    roundtrip(hue, 0.2, 0.8);
  }
});

test('oklab conversion', () => {
  assertColorEqual(Color.green(), Color.fromOkLab(0.51976, -0.14032, 0.10763, 1.0));

  /**
   * @param {number} h
   * @param {number} s
   * @param {number} l
   */
  const roundtrip = (h, s, l) => {
    const color1 = Color.fromHsl(h, s, l);
    const oklab1 = color1.toOkLab();
    const color2 = Color.fromOkLab(oklab1.l, oklab1.a, oklab1.b, 1.0);
    assertAlmostEqual(color1, color2);
  };

  for (let hue = 0; hue < 360; hue += 1) {
    roundtrip(hue, 0.2, 0.8);
  }
});

test('lch conversion', () => {
  assertColorEqual(Color.fromHsl(0.0, 1.0, 0.245), Color.fromLch(24.829, 60.093, 38.18, 1.0));

  /**
   * @param {number} h
   * @param {number} s
   * @param {number} l
   */
  const roundtrip = (h, s, l) => {
    const color1 = Color.fromHsl(h, s, l);
    const lch1 = color1.toLch();
    const color2 = Color.fromLch(lch1.l, lch1.c, lch1.h, 1.0);
    assertAlmostEqual(color1, color2);
  };

  for (let hue = 0; hue < 360; hue += 1) {
    roundtrip(hue, 0.2, 0.8);
  }
});

test('oklch conversion', () => {
  assertColorEqual(Color.fromHsl(0.0, 1.0, 0.369), Color.fromOkLch(0.5, 0.205, 29.23, 1.0));
  assertColorEqual(Color.blue(), Color.fromOkLch(0.452, 0.3132, 264.1, 1.0));

  /**
   * @param {number} h
   * @param {number} s
   * @param {number} l
   */
  const roundtrip = (h, s, l) => {
    const color1 = Color.fromHsl(h, s, l);
    const oklch1 = color1.toOkLch();
    const color2 = Color.fromOkLch(oklch1.l, oklch1.c, oklch1.h, 1.0);
    assertAlmostEqual(color1, color2);
  };

  for (let hue = 0; hue < 360; hue += 1) {
    roundtrip(hue, 0.2, 0.8);
  }
});

test('rotate hue', () => {
  assertColorEqual(Color.lime(), Color.red().rotateHue(120.0));
});

test('complementary', () => {
  assertColorEqual(Color.fuchsia(), Color.lime().complementary());
  assertColorEqual(Color.lime(), Color.fuchsia().complementary());
});

test('lighten', () => {
  assertColorEqual(Color.fromHsl(90.0, 0.5, 0.7), Color.fromHsl(90.0, 0.5, 0.3).lighten(0.4));
  assertColorEqual(Color.fromHsl(90.0, 0.5, 1.0), Color.fromHsl(90.0, 0.5, 0.3).lighten(0.8));
});

test('to gray', () => {
  const salmon = Color.fromRgb(250, 128, 114);
  assert.equal(0.0, salmon.toGray().toHsla().s);
  assert.ok(
    Math.abs(salmon.luminance() - salmon.toGray().luminance()) <=
      0.01 * Math.abs(salmon.luminance()),
  );

  assertColorEqual(Color.graytone(0.3), Color.graytone(0.3).toGray());
});

test('brightness', () => {
  assert.equal(0.0, Color.black().brightness());
  assert.equal(1.0, Color.white().brightness());
  assert.equal(0.5, Color.graytone(0.5).brightness());
});

test('luminance', () => {
  assert.equal(1.0, Color.white().luminance());
  const hotpink = Color.fromRgb(255, 105, 180);
  assert.ok(Math.abs(0.347 - hotpink.luminance()) <= 0.01 * 0.347);
  assert.equal(0.0, Color.black().luminance());
});

test('contrast ratio', () => {
  assert.ok(Math.abs(21.0 - Color.black().contrastRatio(Color.white())) < 1e-9);
  assert.ok(Math.abs(21.0 - Color.white().contrastRatio(Color.black())) < 1e-9);
  assert.ok(Math.abs(1.0 - Color.white().contrastRatio(Color.white())) < 1e-9);
  assert.ok(Math.abs(1.0 - Color.red().contrastRatio(Color.red())) < 1e-9);
  const ratio = Color.fromRgb(255, 119, 153).contrastRatio(Color.fromRgb(0, 68, 85));
  assert.ok(Math.abs(4.26 - ratio) <= 0.01 * 4.26);
});

test('text color', () => {
  assertColorEqual(Color.white(), Color.graytone(0.4).textColor());
  assertColorEqual(Color.black(), Color.graytone(0.6).textColor());
});

test('distance delta e cie76', () => {
  const c = Color.fromRgb(255, 127, 14);
  assert.equal(0.0, c.distanceDeltaECie76(c));

  const c1 = Color.fromRgb(50, 100, 200);
  const c2 = Color.fromRgb(200, 10, 0);
  assert.equal(123.0, Math.round(c1.distanceDeltaECie76(c2)));
});

test('to hsl string', () => {
  const c = Color.fromHsl(91.3, 0.541, 0.983);
  assert.equal('hsl(91, 54.1%, 98.3%)', c.toHslString(Format.Spaces));
});

test('to rgb string', () => {
  const c = Color.fromRgb(255, 127, 4);
  assert.equal('rgb(255, 127, 4)', c.toRgbString(Format.Spaces));
});

test('to rgb float string', () => {
  assert.equal('rgb(0.000, 0.000, 0.000)', Color.black().toRgbFloatString(Format.Spaces));
  assert.equal('rgb(1.000, 1.000, 1.000)', Color.white().toRgbFloatString(Format.Spaces));

  const c = Color.fromRgbFloat(0.12, 0.45, 0.78);
  assert.equal('rgb(0.122, 0.451, 0.780)', c.toRgbFloatString(Format.Spaces));
});

test('to rgb hex string', () => {
  const c = Color.fromRgb(255, 127, 4);
  assert.equal('ff7f04', c.toRgbHexString(false));
  assert.equal('#ff7f04', c.toRgbHexString(true));
});

test('to lab string', () => {
  const c = Color.fromLab(41.0, 83.0, -93.0, 1.0);
  assert.equal('Lab(41, 83, -93)', c.toLabString(Format.Spaces));
});

test('to oklab string', () => {
  const c = Color.fromOkLab(0.52, -0.14, 0.108, 1.0);
  assert.equal('OkLab(0.5201, -0.1398, 0.1077)', c.toOkLabString(Format.Spaces));
});

test('to lch string', () => {
  const c = Color.fromLch(52.0, 44.0, 271.0, 1.0);
  assert.equal('LCh(52, 44, 271)', c.toLchString(Format.Spaces));
});

test('mix', () => {
  assertColorEqual(
    Color.purple(),
    mixInColorSpace(Color.red(), Color.blue(), Fraction.from(0.5), ColorSpace.RGB),
  );
  assertColorEqual(
    Color.fuchsia(),
    mixInColorSpace(Color.red(), Color.blue(), Fraction.from(0.5), ColorSpace.HSL),
  );
});

test('mixing with gray preserves hue', () => {
  const hue = 123.0;
  const input = Color.fromHsla(hue, 0.5, 0.5, 1.0);

  /**
   * @param {Color} other
   */
  const hueAfterMixing = (other) =>
    mixInColorSpace(input, other, Fraction.from(0.5), ColorSpace.HSL).toHsla().h;

  assert.equal(hue, hueAfterMixing(Color.black()));
  assert.equal(hue, hueAfterMixing(Color.graytone(0.2)));
  assert.equal(hue, hueAfterMixing(Color.graytone(0.7)));
  assert.equal(hue, hueAfterMixing(Color.white()));
});

test('color scale add preserves ordering', () => {
  const colorScale = new ColorScale();
  colorScale.addStop(Color.red(), Fraction.from(0.5));
  colorScale.addStop(Color.gray(), Fraction.from(0.0));
  colorScale.addStop(Color.blue(), Fraction.from(1.0));

  assertColorEqual(colorScale.colorStops[0].color, Color.gray());
  assertColorEqual(colorScale.colorStops[1].color, Color.red());
  assertColorEqual(colorScale.colorStops[2].color, Color.blue());
});

test('color scale empty sample none', () => {
  const colorScale = new ColorScale();
  const color = colorScale.sample(Fraction.from(0.0), mixInColorSpace);
  assert.equal(color, null);
});

test('color scale one color sample none', () => {
  const colorScale = new ColorScale();
  colorScale.addStop(Color.red(), Fraction.from(0.0));
  const color = colorScale.sample(Fraction.from(0.0), mixInColorSpace);
  assert.equal(color, null);
});

test('color scale sample same position', () => {
  const colorScale = new ColorScale();
  colorScale.addStop(Color.red(), Fraction.from(0.0));
  colorScale.addStop(Color.green(), Fraction.from(1.0));
  colorScale.addStop(Color.blue(), Fraction.from(0.0));
  colorScale.addStop(Color.white(), Fraction.from(1.0));

  /**
   * @param {number} position
   */
  const sample = (position) =>
    colorScale.sample(Fraction.from(position), (a, b, f) =>
      mixInColorSpace(a, b, f, ColorSpace.Lab));

  assertColorEqual(sample(0.0), Color.blue());
  assertColorEqual(sample(1.0), Color.white());
});

test('color scale sample', () => {
  const colorScale = new ColorScale();
  colorScale.addStop(Color.green(), Fraction.from(1.0));
  colorScale.addStop(Color.red(), Fraction.from(0.0));

  const sampleRedGreen = colorScale.sample(
    Fraction.from(0.5),
    (a, b, f) => mixInColorSpace(a, b, f, ColorSpace.Lab),
  );
  const mixRedGreen = mixInColorSpace(Color.red(), Color.green(), Fraction.from(0.5), ColorSpace.Lab);

  assertColorEqual(sampleRedGreen, mixRedGreen);
});

test('color scale sample position', () => {
  const colorScale = new ColorScale();
  colorScale.addStop(Color.green(), Fraction.from(0.5));
  colorScale.addStop(Color.red(), Fraction.from(0.0));
  colorScale.addStop(Color.blue(), Fraction.from(1.0));

  /** @param {number} position */
  const sample = (position) =>
    colorScale.sample(Fraction.from(position), (a, b, f) =>
      mixInColorSpace(a, b, f, ColorSpace.Lab));

  assertColorEqual(sample(0.0), Color.red());
  assertColorEqual(sample(0.5), Color.green());
  assertColorEqual(sample(1.0), Color.blue());

  assertColorEqual(
    sample(0.25),
    mixInColorSpace(Color.red(), Color.green(), Fraction.from(0.5), ColorSpace.Lab),
  );
  assertColorEqual(
    sample(0.75),
    mixInColorSpace(Color.green(), Color.blue(), Fraction.from(0.5), ColorSpace.Lab),
  );
});

test('to cmyk string', () => {
  const white = Color.fromRgb(255, 255, 255);
  assert.equal('cmyk(0, 0, 0, 0)', white.toCmykString(Format.Spaces));

  const black = Color.fromRgb(0, 0, 0);
  assert.equal('cmyk(0, 0, 0, 100)', black.toCmykString(Format.Spaces));

  const c = Color.fromRgb(19, 19, 1);
  assert.equal('cmyk(0, 0, 95, 93)', c.toCmykString(Format.Spaces));

  const c1 = Color.fromRgb(55, 55, 55);
  assert.equal('cmyk(0, 0, 0, 78)', c1.toCmykString(Format.Spaces));

  const c2 = Color.fromRgb(136, 117, 78);
  assert.equal('cmyk(0, 14, 43, 47)', c2.toCmykString(Format.Spaces));

  const c3 = Color.fromRgb(143, 111, 76);
  assert.equal('cmyk(0, 22, 47, 44)', c3.toCmykString(Format.Spaces));
});

test('alpha roundtrip hex to decimal', () => {
  // At most 3 decimal places are used when showing RGB floating point alpha
  // values; that is enough to go from hex to float and back.
  for (let alphaInt = 0; alphaInt < 255; alphaInt += 1) {
    const hexString = `#000000${alphaInt.toString(16).padStart(2, '0')}`;
    const parsedFromHex = parseColorOrThrow(hexString);
    const rgbaString = parsedFromHex.toRgbFloatString(Format.Spaces);
    const parsedFromRgba = parseColorOrThrow(rgbaString);
    assert.equal(hexString, parsedFromRgba.toRgbHexString(true));
  }
});

/**
 * Parse a color, throwing if it cannot be parsed.
 *
 * @param {string} input
 * @returns {Color}
 */
function parseColorOrThrow(input) {
  const color = parseColor(input);
  assert.ok(color !== null, `could not parse ${input}`);
  return color;
}
