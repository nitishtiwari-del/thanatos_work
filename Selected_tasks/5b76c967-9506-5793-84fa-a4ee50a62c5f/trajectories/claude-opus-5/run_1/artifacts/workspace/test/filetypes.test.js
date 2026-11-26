// Ported from the `tests` module of src/filetypes.rs.

import assert from 'node:assert/strict';
import test from 'node:test';

import { fileTypesFromString } from '../src/filetypes.js';

test('basic', () => {
  const mapping = fileTypesFromString(`
                core:
                  - .ext1

                bar:
                  baz: [.ext2, .ext3]
            `);

  assert.deepEqual(['core'], mapping.get('*.ext1'));
  assert.deepEqual(['bar', 'baz'], mapping.get('*.ext2'));
  assert.deepEqual(['bar', 'baz'], mapping.get('*.ext3'));
});
