// The test of `src/filetypes.rs` of the original.

import assert from 'node:assert/strict';
import test from 'node:test';

import { FileTypes } from '../src/filetypes.js';

test('basic', () => {
  const filetypes = FileTypes.fromString(`
                core:
                  - .ext1

                bar:
                  baz: [.ext2, .ext3]
            `);

  assert.deepEqual(['core'], filetypes.mapping.get('*.ext1'));
  assert.deepEqual(['bar', 'baz'], filetypes.mapping.get('*.ext2'));
  assert.deepEqual(['bar', 'baz'], filetypes.mapping.get('*.ext3'));
});
