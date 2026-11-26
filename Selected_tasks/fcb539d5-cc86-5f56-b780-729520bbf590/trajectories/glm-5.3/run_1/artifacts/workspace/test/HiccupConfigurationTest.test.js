'use strict';

// Port of the original JUnit test org.jhiccup.HiccupConfigurationTest.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { HiccupMeterConfiguration } from '../src/index.js';

test('testHelp', () => {
  const config = new HiccupMeterConfiguration(['-h'], null);
  assert.ok(config.error); // NB: a bug
});
