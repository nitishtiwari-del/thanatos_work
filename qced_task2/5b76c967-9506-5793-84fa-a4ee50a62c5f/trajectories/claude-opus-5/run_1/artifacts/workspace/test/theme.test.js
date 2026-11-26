// The test of `src/theme.rs` of the original.

import assert from 'node:assert/strict';
import test from 'node:test';

import { ColorMode } from '../src/color.js';
import { Theme } from '../src/theme.js';

test('basic', () => {
  const theme = Theme.fromString(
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
    ColorMode.BitDepth24
  );

  assert.equal('0;38;2;0;255;127', theme.getStyle(['foo', 'bar']));
  assert.equal('0;38;2;0;0;0', theme.getStyle(['c1', 'c2', 'c3']));
  assert.equal('1', theme.getStyle(['t3']));
});
