// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import assert from 'node:assert/strict';
import { test } from 'node:test';

import {
  Color,
  ColorScale,
  Format,
  Fraction,
  HSLASpace,
  LabSpace,
  RGBAFloatSpace,
} from '../src/index.js';
import { parseColor } from '../src/parser.js';
import {
  assertColorAlmostEqual,
  assertColorEqual,
  assertColorNotEqual,
  assertRelativeEqual,
} from './helpers.js';

test('colors compare by their RGB values', () => {
  assertColorEqual(Color.fromHSL(120, 0.3, 0.5), Color.fromHSL(360 + 120, 0.3, 0.5));
  assertColorEqual(Color.fromRGBA(1, 2, 3, 0.3), Color.fromRGBA(1, 2, 3, 0.3));
  assertColorEqual(Color.black(), Color.fromHSL(123, 0.3, 0));
  assertColorEqual(Color.white(), Color.fromHSL(123, 0.3, 1));

  assertColorNotEqual(Color.fromHSL(120, 0.3, 0.5), Color.fromHSL(122, 0.3, 0.5));
  assertColorNotEqual(Color.fromHSL(120, 0.3, 0.5), Color.fromHSL(120, 0.32, 0.5));
  assertColorNotEqual(Color.fromHSL(120, 0.3, 0.5), Color.fromHSL(120, 0.3, 0.52));
  assertColorNotEqual(Color.fromHSLA(120, 0.3, 0.5, 0.9), Color.fromHSLA(120, 0.3, 0.5, 0.901));
  assertColorNotEqual(Color.fromRGBA(1, 2, 3, 0.3), Color.fromRGBA(2, 2, 3, 0.3));
  assertColorNotEqual(Color.fromRGBA(1, 2, 3, 0.3), Color.fromRGBA(1, 3, 3, 0.3));
  assertColorNotEqual(Color.fromRGBA(1, 2, 3, 0.3), Color.fromRGBA(1, 2, 4, 0.3));
});

test('RGB to HSL conversion', () => {
  assertColorEqual(Color.white(), Color.fromRGBFloat(1, 1, 1));
  assertColorEqual(Color.gray(), Color.fromRGBFloat(0.5, 0.5, 0.5));
  assertColorEqual(Color.black(), Color.fromRGBFloat(0, 0, 0));
  assertColorEqual(Color.red(), Color.fromRGBFloat(1, 0, 0));
  // yellow-green
  assertColorEqual(Color.fromHSL(60, 1, 0.375), Color.fromRGBFloat(0.75, 0.75, 0));
  assertColorEqual(Color.green(), Color.fromRGBFloat(0, 0.5, 0));
  // blue-ish
  assertColorEqual(Color.fromHSL(240, 1, 0.75), Color.fromRGBFloat(0.5, 0.5, 1));
  // yellow
  assertColorEqual(Color.fromHSL(49.5, 0.893, 0.497), Color.fromRGBFloat(0.941, 0.785, 0.053));
  // cyan 2
  assertColorEqual(Color.fromHSL(162.4, 0.779, 0.447), Color.fromRGBFloat(0.099, 0.795, 0.591));
});

test('RGB roundtrip conversion', () => {
  const roundtrip = (h, s, l) => {
    const color1 = Color.fromHSL(h, s, l);
    const rgb = color1.toRGBA();
    assertColorEqual(Color.fromRGB(rgb.r, rgb.g, rgb.b), color1);
  };

  roundtrip(0, 0, 1);
  roundtrip(0, 0, 0.5);
  roundtrip(0, 0, 0);
  roundtrip(60, 1, 0.375);
  roundtrip(120, 1, 0.25);
  roundtrip(240, 1, 0.75);
  roundtrip(49.5, 0.893, 0.497);
  roundtrip(162.4, 0.779, 0.447);

  for (let degree = 0; degree < 360; degree += 1) {
    roundtrip(degree, 0.5, 0.8);
  }
});

test('conversion to a 32-bit integer', () => {
  assert.equal(Color.black().toU32(), 0);
  assert.equal(Color.red().toU32(), 0xff0000);
  assert.equal(Color.white().toU32(), 0xffffff);
  assert.equal(Color.fromRGB(0xf4, 0x23, 0x0f).toU32(), 0xf4230f);
});

test('HSV conversion', () => {
  assertColorEqual(Color.fromHSVA(0, 1, 1, 0.5), Color.fromHSLA(0, 1, 0.5, 0.5));

  for (let hue = 0; hue < 360; hue += 1) {
    const color1 = Color.fromHSL(hue, 0.2, 0.8);
    const hsva = color1.toHSVA();
    assertColorAlmostEqual(Color.fromHSVA(hsva.h, hsva.s, hsva.v, hsva.alpha), color1);
  }
});

test('XYZ conversion', () => {
  assertColorEqual(Color.fromXYZ(0.9505, 1, 1.089, 1), Color.white());
  assertColorEqual(Color.fromXYZ(0.4123, 0.2126, 0.01933, 1), Color.red());
  assertColorEqual(
    Color.fromXYZ(0.13123, 0.15372, 0.13174, 1),
    Color.fromHSL(109.999, 0.08654, 0.407843),
  );

  for (let hue = 0; hue < 360; hue += 1) {
    const color1 = Color.fromHSL(hue, 0.2, 0.8);
    const xyz = color1.toXYZ();
    assertColorAlmostEqual(Color.fromXYZ(xyz.x, xyz.y, xyz.z, 1), color1);
  }
});

test('LMS conversion', () => {
  for (let hue = 0; hue < 360; hue += 1) {
    const color1 = Color.fromHSL(hue, 0.2, 0.8);
    const lms = color1.toLMS();
    assertColorAlmostEqual(Color.fromLMS(lms.l, lms.m, lms.s, 1), color1);
  }
});

test('Lab conversion', () => {
  assertColorEqual(Color.fromLab(53.233, 80.109, 67.22, 1), Color.red());

  for (let hue = 0; hue < 360; hue += 1) {
    const color1 = Color.fromHSL(hue, 0.2, 0.8);
    const lab = color1.toLab();
    assertColorAlmostEqual(Color.fromLab(lab.l, lab.a, lab.b, 1), color1);
  }
});

test('OkLab conversion', () => {
  assertColorEqual(Color.fromOkLab(0.51976, -0.14032, 0.10763, 1), Color.green());

  for (let hue = 0; hue < 360; hue += 1) {
    const color1 = Color.fromHSL(hue, 0.2, 0.8);
    const oklab = color1.toOkLab();
    assertColorAlmostEqual(Color.fromOkLab(oklab.l, oklab.a, oklab.b, 1), color1);
  }
});

test('LCh conversion', () => {
  assertColorEqual(Color.fromLCh(24.829, 60.093, 38.18, 1), Color.fromHSL(0, 1, 0.245));

  for (let hue = 0; hue < 360; hue += 1) {
    const color1 = Color.fromHSL(hue, 0.2, 0.8);
    const lch = color1.toLCh();
    assertColorAlmostEqual(Color.fromLCh(lch.l, lch.c, lch.h, 1), color1);
  }
});

test('OkLCh conversion', () => {
  assertColorEqual(Color.fromOkLCh(0.5, 0.205, 29.23, 1), Color.fromHSL(0, 1, 0.369));
  assertColorEqual(Color.fromOkLCh(0.452, 0.3132, 264.1, 1), Color.blue());

  for (let hue = 0; hue < 360; hue += 1) {
    const color1 = Color.fromHSL(hue, 0.2, 0.8);
    const oklch = color1.toOkLCh();
    assertColorAlmostEqual(Color.fromOkLCh(oklch.l, oklch.c, oklch.h, 1), color1);
  }
});

test('hue rotation', () => {
  assertColorEqual(Color.red().rotateHue(120), Color.lime());
});

test('complementary colors', () => {
  assertColorEqual(Color.lime().complementary(), Color.fuchsia());
  assertColorEqual(Color.fuchsia().complementary(), Color.lime());
});

test('lightening', () => {
  assertColorEqual(Color.fromHSL(90, 0.5, 0.3).lighten(0.4), Color.fromHSL(90, 0.5, 0.7));
  assertColorEqual(Color.fromHSL(90, 0.5, 0.3).lighten(0.8), Color.fromHSL(90, 0.5, 1));
});

test('conversion to gray', () => {
  const salmon = Color.fromRGB(250, 128, 114);
  assert.equal(salmon.toGray().toHSLA().s, 0);
  assertRelativeEqual(salmon.toGray().luminance(), salmon.luminance(), 0.01);

  assertColorEqual(Color.graytone(0.3).toGray(), Color.graytone(0.3));
});

test('brightness', () => {
  assert.equal(Color.black().brightness(), 0);
  assert.equal(Color.white().brightness(), 1);
  assert.equal(Color.graytone(0.5).brightness(), 0.5);
});

test('luminance', () => {
  assert.equal(Color.white().luminance(), 1);
  assertRelativeEqual(Color.fromRGB(255, 105, 180).luminance(), 0.347, 0.01);
  assert.equal(Color.black().luminance(), 0);
});

test('contrast ratio', () => {
  assertRelativeEqual(Color.black().contrastRatio(Color.white()), 21);
  assertRelativeEqual(Color.white().contrastRatio(Color.black()), 21);

  assertRelativeEqual(Color.white().contrastRatio(Color.white()), 1);
  assertRelativeEqual(Color.red().contrastRatio(Color.red()), 1);

  assertRelativeEqual(
    Color.fromRGB(255, 119, 153).contrastRatio(Color.fromRGB(0, 68, 85)),
    4.26,
    0.01,
  );
});

test('text color', () => {
  assertColorEqual(Color.graytone(0.4).textColor(), Color.white());
  assertColorEqual(Color.graytone(0.6).textColor(), Color.black());
});

test('CIE76 distance', () => {
  const c = Color.fromRGB(255, 127, 14);
  assert.equal(c.distanceDeltaE76(c), 0);

  const c1 = Color.fromRGB(50, 100, 200);
  const c2 = Color.fromRGB(200, 10, 0);
  assert.equal(Math.round(c1.distanceDeltaE76(c2)), 123);
});

test('HSL representation', () => {
  assert.equal(Color.fromHSL(91.3, 0.541, 0.983).toHSLString(Format.Spaces), 'hsl(91, 54.1%, 98.3%)');
});

test('RGB representation', () => {
  assert.equal(Color.fromRGB(255, 127, 4).toRGBString(Format.Spaces), 'rgb(255, 127, 4)');
});

test('floating point RGB representation', () => {
  assert.equal(Color.black().toRGBFloatString(Format.Spaces), 'rgb(0.000, 0.000, 0.000)');
  assert.equal(Color.white().toRGBFloatString(Format.Spaces), 'rgb(1.000, 1.000, 1.000)');

  // Some minor rounding errors here, but that is to be expected.
  assert.equal(
    Color.fromRGBFloat(0.12, 0.45, 0.78).toRGBFloatString(Format.Spaces),
    'rgb(0.122, 0.451, 0.780)',
  );
});

test('hexadecimal representation', () => {
  const c = Color.fromRGB(255, 127, 4);
  assert.equal(c.toRGBHexString(false), 'ff7f04');
  assert.equal(c.toRGBHexString(true), '#ff7f04');
});

test('Lab representation', () => {
  assert.equal(Color.fromLab(41, 83, -93, 1).toLabString(Format.Spaces), 'Lab(41, 83, -93)');
});

test('OkLab representation', () => {
  assert.equal(
    Color.fromOkLab(0.52, -0.14, 0.108, 1).toOkLabString(Format.Spaces),
    'OkLab(0.5201, -0.1398, 0.1077)',
  );
});

test('LCh representation', () => {
  assert.equal(Color.fromLCh(52, 44, 271, 1).toLChString(Format.Spaces), 'LCh(52, 44, 271)');
});

test('CMYK representation', () => {
  assert.equal(Color.fromRGB(255, 255, 255).toCMYKString(Format.Spaces), 'cmyk(0, 0, 0, 0)');
  assert.equal(Color.fromRGB(0, 0, 0).toCMYKString(Format.Spaces), 'cmyk(0, 0, 0, 100)');
  assert.equal(Color.fromRGB(19, 19, 1).toCMYKString(Format.Spaces), 'cmyk(0, 0, 95, 93)');
  assert.equal(Color.fromRGB(55, 55, 55).toCMYKString(Format.Spaces), 'cmyk(0, 0, 0, 78)');
  assert.equal(Color.fromRGB(136, 117, 78).toCMYKString(Format.Spaces), 'cmyk(0, 14, 43, 47)');
  assert.equal(Color.fromRGB(143, 111, 76).toCMYKString(Format.Spaces), 'cmyk(0, 22, 47, 44)');
});

test('mixing', () => {
  assertColorEqual(
    Color.red().mix(RGBAFloatSpace, Color.blue(), Fraction.from(0.5)),
    Color.purple(),
  );
  assertColorEqual(
    Color.red().mix(HSLASpace, Color.blue(), Fraction.from(0.5)),
    Color.fuchsia(),
  );
});

test('mixing with gray preserves the hue', () => {
  const hue = 123;
  const input = Color.fromHSLA(hue, 0.5, 0.5, 1);
  const hueAfterMixing = (other) => input.mix(HSLASpace, other, Fraction.from(0.5)).toHSLA().h;

  assert.equal(hueAfterMixing(Color.black()), hue);
  assert.equal(hueAfterMixing(Color.graytone(0.2)), hue);
  assert.equal(hueAfterMixing(Color.graytone(0.7)), hue);
  assert.equal(hueAfterMixing(Color.white()), hue);
});

test('color scale stops keep their ordering', () => {
  const colorScale = ColorScale.empty();

  colorScale
    .addStop(Color.red(), Fraction.from(0.5))
    .addStop(Color.gray(), Fraction.from(0))
    .addStop(Color.blue(), Fraction.from(1));

  assertColorEqual(colorScale.colorStops[0].color, Color.gray());
  assertColorEqual(colorScale.colorStops[1].color, Color.red());
  assertColorEqual(colorScale.colorStops[2].color, Color.blue());
});

test('sampling a color scale with fewer than two stops yields nothing', () => {
  const mix = (a, b, f) => a.mix(LabSpace, b, f);

  assert.equal(ColorScale.empty().sample(Fraction.from(0), mix), null);

  const oneStop = ColorScale.empty();
  oneStop.addStop(Color.red(), Fraction.from(0));
  assert.equal(oneStop.sample(Fraction.from(0), mix), null);
});

test('adding a stop at an existing position replaces it', () => {
  const mix = (a, b, f) => a.mix(LabSpace, b, f);

  const colorScale = ColorScale.empty();
  colorScale
    .addStop(Color.red(), Fraction.from(0))
    .addStop(Color.green(), Fraction.from(1))
    .addStop(Color.blue(), Fraction.from(0))
    .addStop(Color.white(), Fraction.from(1));

  assertColorEqual(colorScale.sample(Fraction.from(0), mix), Color.blue());
  assertColorEqual(colorScale.sample(Fraction.from(1), mix), Color.white());
});

test('sampling a color scale interpolates between the stops', () => {
  const mix = (a, b, f) => a.mix(LabSpace, b, f);

  const colorScale = ColorScale.empty();
  colorScale
    .addStop(Color.green(), Fraction.from(0.5))
    .addStop(Color.red(), Fraction.from(0))
    .addStop(Color.blue(), Fraction.from(1));

  assertColorEqual(colorScale.sample(Fraction.from(0), mix), Color.red());
  assertColorEqual(colorScale.sample(Fraction.from(0.5), mix), Color.green());
  assertColorEqual(colorScale.sample(Fraction.from(1), mix), Color.blue());

  assertColorEqual(
    colorScale.sample(Fraction.from(0.25), mix),
    mix(Color.red(), Color.green(), Fraction.from(0.5)),
  );
  assertColorEqual(
    colorScale.sample(Fraction.from(0.75), mix),
    mix(Color.green(), Color.blue(), Fraction.from(0.5)),
  );
});

test('the alpha channel survives a hexadecimal to decimal roundtrip', () => {
  // We use a max of 3 decimal places when displaying RGB floating point alpha
  // values. This test ensures that is sufficient to "roundtrip" from hex
  // (0 < n < 255) to float (0 < n < 1) and back again, e.g. hex `80` is float
  // `0.502`, which parses to hex `80`, and so on.
  for (let alpha = 0; alpha < 255; alpha += 1) {
    const hexString = `#000000${alpha.toString(16).padStart(2, '0')}`;
    const parsedFromHex = /** @type {Color} */ (parseColor(hexString));
    const rgbaString = parsedFromHex.toRGBFloatString(Format.Spaces);
    const parsedFromRgba = /** @type {Color} */ (parseColor(rgbaString));
    assert.equal(parsedFromRgba.toRGBHexString(true), hexString);
  }
});
