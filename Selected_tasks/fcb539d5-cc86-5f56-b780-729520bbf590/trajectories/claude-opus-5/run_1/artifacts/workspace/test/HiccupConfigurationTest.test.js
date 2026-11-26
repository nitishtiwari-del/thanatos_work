'use strict';

const test = require('node:test');
const assert = require('node:assert');

const { HiccupMeterConfiguration } = require('../src/index');

test('testHelp', () => {
  const config = new HiccupMeterConfiguration(['-h'], null);
  assert.ok(config.error); // NB: a bug
});
