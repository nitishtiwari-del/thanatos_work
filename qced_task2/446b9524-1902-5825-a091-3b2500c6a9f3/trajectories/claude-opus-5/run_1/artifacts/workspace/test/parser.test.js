'use strict';

const assert = require('node:assert');
const { test } = require('node:test');

const { parserFile } = require('../lib/parser');

// Imitate cli_output function
function getParseCli(str) {
  return parserFile(str, { mode: 0 }).map((endpoint) => endpoint.link);
}

test('test_parser_cli', () => {
  assert.deepStrictEqual(getParseCli('"http://example.com"'), ['http://example.com']);
  assert.deepStrictEqual(getParseCli('"smb://example.com"'), ['smb://example.com']);
  assert.deepStrictEqual(getParseCli('"https://www.example.co.us"'), ['https://www.example.co.us']);

  assert.deepStrictEqual(getParseCli('"/path/to/file"'), ['/path/to/file']);
  assert.deepStrictEqual(getParseCli('"../path/to/file"'), ['../path/to/file']);
  assert.deepStrictEqual(getParseCli('"./path/to/file"'), ['./path/to/file']);
  assert.deepStrictEqual(getParseCli('"/user/create.action?user=Test"'), ['/user/create.action?user=Test']);
  assert.deepStrictEqual(getParseCli('"/api/create.php?user=test&pass=test#home"'), ['/api/create.php?user=test&pass=test#home']);
  assert.deepStrictEqual(getParseCli('"/wrong/file/test<>b"'), []);

  assert.deepStrictEqual(getParseCli('"api/create.php"'), ['api/create.php']);
  assert.deepStrictEqual(getParseCli('"api/create.php?user=test"'), ['api/create.php?user=test']);
  assert.deepStrictEqual(getParseCli('"api/create.php?user=test&pass=test"'), ['api/create.php?user=test&pass=test']);
  assert.deepStrictEqual(getParseCli('"api/create.php?user=test#home"'), ['api/create.php?user=test#home']);
  assert.deepStrictEqual(getParseCli('"user/create.action?user=Test"'), ['user/create.action?user=Test']);
  assert.deepStrictEqual(getParseCli('"user/create.notaext?user=Test"'), []);

  assert.deepStrictEqual(getParseCli('"/path/to/file"'), ['/path/to/file']);
  assert.deepStrictEqual(getParseCli('"../path/to/file"'), ['../path/to/file']);
  assert.deepStrictEqual(getParseCli('"./path/to/file"'), ['./path/to/file']);
  assert.deepStrictEqual(getParseCli('"/wrong/file/test<>b"'), []);

  // REST API (no extension)
  assert.deepStrictEqual(getParseCli('"api/user"'), ['api/user']);
  assert.deepStrictEqual(getParseCli('"v1/create"'), ['v1/create']);
  assert.deepStrictEqual(getParseCli('"api/v1/user/2"'), ['api/v1/user/2']);
  assert.deepStrictEqual(getParseCli('"api/v1/search?text=Test Hello"'), ['api/v1/search?text=Test Hello']);

  assert.deepStrictEqual(getParseCli('"test_1.json"'), ['test_1.json']);
  assert.deepStrictEqual(getParseCli('"test2.aspx?arg1=tmp1+tmp2&arg2=tmp3"'), ['test2.aspx?arg1=tmp1+tmp2&arg2=tmp3']);
  assert.deepStrictEqual(getParseCli('"addUser.action"'), ['addUser.action']);
  assert.deepStrictEqual(getParseCli('"main.js"'), ['main.js']);
  assert.deepStrictEqual(getParseCli('"index.html"'), ['index.html']);
  assert.deepStrictEqual(getParseCli('"robots.txt"'), ['robots.txt']);
  assert.deepStrictEqual(getParseCli('"users.xml"'), ['users.xml']);
  assert.deepStrictEqual(getParseCli('"UserModel.name"'), []);

  assert.deepStrictEqual(getParseCli('"app/admin/admin.controller.js"'), ['app/admin/admin.controller.js']);
  assert.deepStrictEqual(getParseCli('"services/customer.services.js"'), ['services/customer.services.js']);
});

test('test_parser_cli_multi', () => {
  assert.deepStrictEqual(
    new Set(getParseCli('href="http://example.com";href="/api/create.php"')),
    new Set(['http://example.com', '/api/create.php'])
  );
});

test('test_parser_unique', () => {
  // Should return only unique link
  assert.deepStrictEqual(
    getParseCli('href="http://example.com";document.window.location="http://example.com"'),
    ['http://example.com']
  );
  assert.deepStrictEqual(
    new Set(getParseCli('href="http://example.com";<img src="http://example.com">;href="/api/create.php"')),
    new Set(['http://example.com', '/api/create.php'])
  );
});
