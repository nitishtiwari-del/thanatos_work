'use strict';
/*
 * The original tool's pytest suite, under Node's test runner.  Every
 * assertion of test_parser.py is kept, in the order it was written.
 */

const test = require('node:test');

const { regex_str, parser_file } = require('../linkfinder.js');

/** The original suite's get_parse_cli helper. */
function get_parse_cli(text) {
  const endpoints = parser_file(text, regex_str, 0);
  const ret = [];
  for (const endpoint of endpoints) {
    ret.push(endpoint['link']);
  }
  return ret;
}

test('test_parser_cli', () => {
  assertEqual(get_parse_cli('"http://example.com"'), ['http://example.com']);
  assertEqual(get_parse_cli('"smb://example.com"'), ['smb://example.com']);
  assertEqual(get_parse_cli('"https://www.example.co.us"'), ['https://www.example.co.us']);

  assertEqual(get_parse_cli('"/path/to/file"'), ['/path/to/file']);
  assertEqual(get_parse_cli('"../path/to/file"'), ['../path/to/file']);
  assertEqual(get_parse_cli('"./path/to/file"'), ['./path/to/file']);
  assertEqual(get_parse_cli('"/user/create.action?user=Test"'), ['/user/create.action?user=Test']);
  assertEqual(
    get_parse_cli('"/api/create.php?user=test&pass=test#home"'),
    ['/api/create.php?user=test&pass=test#home']);
  assertEqual(get_parse_cli('"/wrong/file/test<>b"'), []);

  assertEqual(get_parse_cli('"api/create.php"'), ['api/create.php']);
  assertEqual(get_parse_cli('"api/create.php?user=test"'), ['api/create.php?user=test']);
  assertEqual(
    get_parse_cli('"api/create.php?user=test&pass=test"'),
    ['api/create.php?user=test&pass=test']);
  assertEqual(
    get_parse_cli('"api/create.php?user=test#home"'),
    ['api/create.php?user=test#home']);
  assertEqual(
    get_parse_cli('"user/create.action?user=Test"'),
    ['user/create.action?user=Test']);
  assertEqual(get_parse_cli('"user/create.notaext?user=Test"'), []);

  assertEqual(get_parse_cli('"/path/to/file"'), ['/path/to/file']);
  assertEqual(get_parse_cli('"../path/to/file"'), ['../path/to/file']);
  assertEqual(get_parse_cli('"./path/to/file"'), ['./path/to/file']);
  assertEqual(get_parse_cli('"/wrong/file/test<>b"'), []);

  // REST API (no extension)
  assertEqual(get_parse_cli('"api/user"'), ['api/user']);
  assertEqual(get_parse_cli('"v1/create"'), ['v1/create']);
  assertEqual(get_parse_cli('"api/v1/user/2"'), ['api/v1/user/2']);
  assertEqual(
    get_parse_cli('"api/v1/search?text=Test Hello"'),
    ['api/v1/search?text=Test Hello']);

  assertEqual(get_parse_cli('"test_1.json"'), ['test_1.json']);
  assertEqual(
    get_parse_cli('"test2.aspx?arg1=tmp1+tmp2&arg2=tmp3"'),
    ['test2.aspx?arg1=tmp1+tmp2&arg2=tmp3']);
  assertEqual(get_parse_cli('"addUser.action"'), ['addUser.action']);
  assertEqual(get_parse_cli('"main.js"'), ['main.js']);
  assertEqual(get_parse_cli('"index.html"'), ['index.html']);
  assertEqual(get_parse_cli('"robots.txt"'), ['robots.txt']);
  assertEqual(get_parse_cli('"users.xml"'), ['users.xml']);
  assertEqual(get_parse_cli('"UserModel.name"'), []);

  assertEqual(
    get_parse_cli('"app/admin/admin.controller.js"'),
    ['app/admin/admin.controller.js']);
  assertEqual(
    get_parse_cli('"services/customer.services.js"'),
    ['services/customer.services.js']);
});

test('test_parser_cli_multi', () => {
  assertEqual(
    new Set(get_parse_cli('href="http://example.com";href="/api/create.php"')),
    new Set(['http://example.com', '/api/create.php']));
});

test('test_parser_unique', () => {
  // Should return only unique link
  assertEqual(
    get_parse_cli('href="http://example.com";document.window.location="http://example.com"'),
    ['http://example.com']);
  assertEqual(
    new Set(
      get_parse_cli('href="http://example.com";<img src="http://example.com">;href="/api/create.php"')),
    new Set(['http://example.com', '/api/create.php']));
});

/** assertEqual stands in for pytest's bare assert on containers. */
function assertEqual(actual, expected) {
  const text = (value) => {
    if (value instanceof Set) {
      return 'set(' + JSON.stringify([...value].sort()) + ')';
    }
    return JSON.stringify(value);
  };
  if (JSON.stringify(actual) !== JSON.stringify(expected) &&
      !(actual instanceof Set && expected instanceof Set &&
        JSON.stringify([...actual].sort()) === JSON.stringify([...expected].sort()))) {
    throw new Error('assertion failed: ' + text(actual) + ' != ' + text(expected));
  }
}
