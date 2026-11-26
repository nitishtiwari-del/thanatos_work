// Ported from the `verify_cli` test of src/main.rs, which ran `cli().debug_assert()`.

import assert from 'node:assert/strict';
import test from 'node:test';

import { debugAssert } from '../src/cli/debug-assert.js';
import { buildCommand } from '../src/cli/definition.js';

test('verify_cli', () => {
  assert.doesNotThrow(() => debugAssert(buildCommand()));
});
