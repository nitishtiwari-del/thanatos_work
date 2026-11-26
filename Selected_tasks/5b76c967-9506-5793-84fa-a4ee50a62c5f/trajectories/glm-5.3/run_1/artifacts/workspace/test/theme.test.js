// Ported from the tests in src/theme.rs.

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { Theme } from '../src/theme.js';

const ColorMode = { BitDepth24: 'BitDepth24', BitDepth8: 'BitDepth8' };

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
                    font-style: bold
`,
    ColorMode.BitDepth24,
  );

  const style1 = theme.getStyle(['foo', 'bar']);
  assert.equal('0;38;2;0;255;127', style1);

  const style2 = theme.getStyle(['c1', 'c2', 'c3']);
  assert.equal('0;38;2;0;0;0', style2);

  const style3 = theme.getStyle(['t3']);
  assert.equal('1', style3);
});
