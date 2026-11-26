// Tests of the YAML reader, which has to behave like yaml-rust 0.4.5.

import assert from 'node:assert/strict';
import test from 'node:test';

import { loadFromString } from '../src/yaml/loader.js';
import { ScanError } from '../src/yaml/scanner.js';

const typeOfValue = (text) => loadFromString(text)[0].value.get({ type: 'String', value: 'a' }).type;

test('scalars are typed like the Core schema of yaml-rust', () => {
  assert.equal(typeOfValue('a: 1\n'), 'Integer');
  assert.equal(typeOfValue('a: 0x1f\n'), 'Integer');
  assert.equal(typeOfValue('a: +5\n'), 'Integer');
  assert.equal(typeOfValue('a: 1.5\n'), 'Real');
  assert.equal(typeOfValue('a: .inf\n'), 'Real');
  assert.equal(typeOfValue('a: true\n'), 'Boolean');
  assert.equal(typeOfValue('a: yes\n'), 'String');
  assert.equal(typeOfValue('a: "1"\n'), 'String');
  assert.equal(typeOfValue('a: ~\n'), 'Null');
});

test('a repeated key keeps the new value at the back of the mapping', () => {
  const document = loadFromString('a: 1\nb: 2\na: 3\n')[0];
  const entries = [...document.value.entries()].map(([key, value]) => [key.value, String(value.value)]);
  assert.deepEqual(entries, [
    ['b', '2'],
    ['a', '3'],
  ]);
});

test('block scalars keep and fold their line breaks', () => {
  const documents = loadFromString('literal: |\n  one\n  two\nfolded: >\n  one\n  two\n')[0];
  assert.equal(documents.value.get({ type: 'String', value: 'literal' }).value, 'one\ntwo\n');
  assert.equal(documents.value.get({ type: 'String', value: 'folded' }).value, 'one two\n');
});

test('the documents of a stream are all read', () => {
  const documents = loadFromString('first\n---\nsecond\n');
  assert.deepEqual(
    documents.map((document) => document.value),
    ['first', 'second']
  );
});

test('an alias refers to the value of its anchor', () => {
  const document = loadFromString('a: &x [1]\nb: *x\n')[0];
  assert.equal(document.value.get({ type: 'String', value: 'b' }).value.length, 1);
});

test('errors name their position', () => {
  assert.throws(() => loadFromString('a: [1, 2\n'), (error) => {
    assert.ok(error instanceof ScanError);
    assert.equal(error.message, "while parsing a flow sequence, expected ',' or ']' at line 2 column 1");
    return true;
  });

  assert.throws(() => loadFromString('a: "unterminated\n'), (error) => {
    assert.equal(
      error.message,
      'while scanning a quoted scalar, found unexpected end of stream at line 1 column 4'
    );
    return true;
  });
});
