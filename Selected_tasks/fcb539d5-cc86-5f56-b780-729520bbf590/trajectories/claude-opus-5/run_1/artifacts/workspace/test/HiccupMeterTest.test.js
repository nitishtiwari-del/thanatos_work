'use strict';

const test = require('node:test');

test.before(() => {
  console.log(`Runtime = ${process.release.name}`);
  console.log(`Version = ${process.versions.node}`);
});

test('testAttach', () => {
  const pid = String(process.pid);
  console.log(`My pid is ${pid}`);
  // const { main } = require('../src/attacher');
  // main(['-p', pid, '-j', '/path/to/jHiccup/src/agent.js']);
});
