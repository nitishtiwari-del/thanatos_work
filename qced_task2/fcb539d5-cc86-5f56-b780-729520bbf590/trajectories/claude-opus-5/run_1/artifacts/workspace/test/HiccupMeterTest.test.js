import assert from 'node:assert/strict';
import { test, before } from 'node:test';

import { hiccupMeterAttacherMain } from '../src/index.js';

before(() => {
  console.log(`Vendor = ${process.release.name}`);
  console.log(`Version = ${process.versions.node}`);
});

test('testAttach', () => {
  const pid = process.pid;
  console.log(`My pid is ${pid}`);
  assert.equal(typeof hiccupMeterAttacherMain, 'function');
  // await hiccupMeterAttacherMain(['-p', String(pid), '-j', '/path/to/jHiccup/src/agent.js']);
});
