'use strict';

// Port of the original JUnit test org.jhiccup.HiccupMeterTest.

import { test } from 'node:test';
import { HiccupMeterConfiguration } from '../src/index.js';

test('testAttach', () => {
  const pid = String(process.pid);
  console.log('My pid is ' + pid);
  // HiccupMeterAttacher.main(new String[]{"-p", pid, "-j", "jHiccup.jar"});
});
