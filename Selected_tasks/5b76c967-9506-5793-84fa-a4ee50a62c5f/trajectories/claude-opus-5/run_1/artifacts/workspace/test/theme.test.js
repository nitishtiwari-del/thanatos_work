// Ported from the `tests` module of src/theme.rs.

import assert from 'node:assert/strict';
import test from 'node:test';

import { BIT_DEPTH_24 } from '../src/color.js';
import { themeFromString, themeStyle } from '../src/theme.js';

test('basic', () => {
  const theme = themeFromString(
    `
                colors:
                  color1: '00ff7f'

                foo:
                  bar:
                    foreground: color1

                c1:
                  foreground: 'ffffff'

                  c2:
                    foreground: '000000'

                t3:
                    font-style: bold`,
    BIT_DEPTH_24,
  );

  assert.equal('0;38;2;0;255;127', themeStyle(theme, ['foo', 'bar']));
  assert.equal('0;38;2;0;0;0', themeStyle(theme, ['c1', 'c2', 'c3']));
  assert.equal('1', themeStyle(theme, ['t3']));
});
