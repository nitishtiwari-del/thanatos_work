'use strict';

const assert = require('node:assert');
const { test } = require('node:test');

const pyre = require('../lib/pyre');
const { ReError } = require('../lib/errors');

function search(pattern, string) {
  return pyre.search(pattern, string) !== null;
}

test('python anchors', () => {
  assert.ok(search('api$', 'api\n'));
  assert.ok(!search('api\\Z', 'api\n'));
  assert.ok(search('\\Aapi', 'api/v1'));
  assert.ok(!search('\\Aapi', '/api/v1'));
  assert.ok(search('(?m)^v1$', 'api\nv1\n'));
  assert.ok(!search('^v1$', 'api\nv1\n'));
});

test('unicode aware classes and boundaries', () => {
  assert.ok(search('\\w', 'é'));
  assert.ok(search('\\d', '٣'));
  assert.ok(!search('(?a)\\w', 'é'));
  assert.ok(search('\\bapi\\b', 'an api call'));
  assert.ok(!search('\\B', ''));
  assert.ok(search('\\s', '\u001c'));
});

test('brace repeats and inline flags', () => {
  assert.ok(search('^a{,3}$', 'aa'));
  assert.ok(!search('^a{,3}$', 'aaaa'));
  assert.ok(search('(?i)API', '/api/'));
  assert.ok(search('(?i:api)/v1', 'API/v1'));
  assert.ok(!search('(?i:api)/v1', 'API/V1'));
});

test('named groups and back-references', () => {
  assert.ok(search('(?P<name>api)/(?P=name)', 'api/api'));
  assert.ok(!search('(?P<name>api)/(?P=name)', 'api/v1'));
  assert.ok(search('(api)\\1', 'apiapi'));
});

test('character class syntax and escapes', () => {
  assert.ok(search('[]]', ']'));
  assert.ok(search('[\\d-]', '-'));
  assert.ok(search('\\x41', 'A'));
  assert.ok(search('\\101', 'A'));
  assert.ok(search('[^\\W]', '_'));
  assert.ok(!search('a.b', 'a\nb'));
  assert.ok(search('(?s)a.b', 'a\nb'));
});

test('invalid patterns report the Python message and position', () => {
  const cases = [
    ['(', 'missing ), unterminated subpattern at position 0'],
    [')', 'unbalanced parenthesis at position 0'],
    ['[a-', 'unterminated character set at position 0'],
    ['a**', 'multiple repeat at position 2'],
    ['*a', 'nothing to repeat at position 0'],
    ['a{3,1}', 'min repeat greater than max repeat at position 2'],
    ['(?P<1>x)', "bad character in group name '1' at position 4"],
    ['(?P=foo)', "unknown group name 'foo' at position 4"],
    ['\\q', 'bad escape \\q at position 0'],
    ['[z-a]', 'bad character range z-a at position 1'],
    ['(?y)', 'unknown extension ?y at position 1'],
  ];
  for (const [pattern, message] of cases) {
    assert.throws(
      () => pyre.compile(pattern),
      (err) => err instanceof ReError && err.message === message,
      pattern
    );
  }
});
