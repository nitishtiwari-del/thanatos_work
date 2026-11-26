// Ported from the tests in src/filetypes.rs.

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { FileTypes } from '../src/filetypes.js';

test('basic', () => {
  const ft = FileTypes.fromString(
    `
                core:
                  - .ext1

                bar:
                  baz: [.ext2, .ext3]
`,
  );

  assert.deepEqual(['core'], ft.mapping.find((e) => e.filetype === '*.ext1').category);
  assert.deepEqual(
    ['bar', 'baz'],
    ft.mapping.find((e) => e.filetype === '*.ext2').category,
  );
  assert.deepEqual(
    ['bar', 'baz'],
    ft.mapping.find((e) => e.filetype === '*.ext3').category,
  );
});
