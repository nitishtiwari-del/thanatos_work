'use strict';

const test = require('node:test');
const assert = require('node:assert');

const { regexStr, parserFile } = require('../src/parser');

// Imitate cli_output function
function getParseCli(text) {
  const endpoints = parserFile(text, regexStr, 0);
  return endpoints.map((endpoint) => endpoint.link);
}

const equal = (actual, expected) => assert.deepStrictEqual(actual, expected);
const sameSet = (actual, expected) =>
  assert.deepStrictEqual(new Set(actual), new Set(expected));

test('test_parser_cli', () => {
  equal(getParseCli('"http://example.com"'), ['http://example.com']);
  equal(getParseCli('"smb://example.com"'), ['smb://example.com']);
  equal(getParseCli('"https://www.example.co.us"'), ['https://www.example.co.us']);

  equal(getParseCli('"/path/to/file"'), ['/path/to/file']);
  equal(getParseCli('"../path/to/file"'), ['../path/to/file']);
  equal(getParseCli('"./path/to/file"'), ['./path/to/file']);
  equal(getParseCli('"/user/create.action?user=Test"'), ['/user/create.action?user=Test']);
  equal(getParseCli('"/api/create.php?user=test&pass=test#home"'), [
    '/api/create.php?user=test&pass=test#home',
  ]);
  equal(getParseCli('"/wrong/file/test<>b"'), []);

  equal(getParseCli('"api/create.php"'), ['api/create.php']);
  equal(getParseCli('"api/create.php?user=test"'), ['api/create.php?user=test']);
  equal(getParseCli('"api/create.php?user=test&pass=test"'), [
    'api/create.php?user=test&pass=test',
  ]);
  equal(getParseCli('"api/create.php?user=test#home"'), ['api/create.php?user=test#home']);
  equal(getParseCli('"user/create.action?user=Test"'), ['user/create.action?user=Test']);
  equal(getParseCli('"user/create.notaext?user=Test"'), []);

  equal(getParseCli('"/path/to/file"'), ['/path/to/file']);
  equal(getParseCli('"../path/to/file"'), ['../path/to/file']);
  equal(getParseCli('"./path/to/file"'), ['./path/to/file']);
  equal(getParseCli('"/wrong/file/test<>b"'), []);

  // REST API (no extension)
  equal(getParseCli('"api/user"'), ['api/user']);
  equal(getParseCli('"v1/create"'), ['v1/create']);
  equal(getParseCli('"api/v1/user/2"'), ['api/v1/user/2']);
  equal(getParseCli('"api/v1/search?text=Test Hello"'), ['api/v1/search?text=Test Hello']);

  equal(getParseCli('"test_1.json"'), ['test_1.json']);
  equal(getParseCli('"test2.aspx?arg1=tmp1+tmp2&arg2=tmp3"'), [
    'test2.aspx?arg1=tmp1+tmp2&arg2=tmp3',
  ]);
  equal(getParseCli('"addUser.action"'), ['addUser.action']);
  equal(getParseCli('"main.js"'), ['main.js']);
  equal(getParseCli('"index.html"'), ['index.html']);
  equal(getParseCli('"robots.txt"'), ['robots.txt']);
  equal(getParseCli('"users.xml"'), ['users.xml']);
  equal(getParseCli('"UserModel.name"'), []);

  equal(getParseCli('"app/admin/admin.controller.js"'), ['app/admin/admin.controller.js']);
  equal(getParseCli('"services/customer.services.js"'), ['services/customer.services.js']);
});

test('test_parser_cli_multi', () => {
  sameSet(getParseCli('href="http://example.com";href="/api/create.php"'), [
    'http://example.com',
    '/api/create.php',
  ]);
});

test('test_parser_unique', () => {
  // Should return only unique link
  equal(
    getParseCli('href="http://example.com";document.window.location="http://example.com"'),
    ['http://example.com']
  );
  sameSet(
    getParseCli('href="http://example.com";<img src="http://example.com">;href="/api/create.php"'),
    ['http://example.com', '/api/create.php']
  );
});
