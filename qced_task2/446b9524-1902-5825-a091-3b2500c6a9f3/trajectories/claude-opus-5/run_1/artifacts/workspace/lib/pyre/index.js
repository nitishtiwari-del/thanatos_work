'use strict';

/**
 * A Python 3.9 `re` front end for JavaScript.
 *
 * The `-r/--regex` filter of the original tool is a Python pattern, so it is
 * parsed like CPython parses it and translated into an equivalent JavaScript
 * regular expression, which keeps Python's syntax, semantics and errors.
 */

const { FLAG, parse } = require('./parse');
const { toRegExp } = require('./translate');

const cache = new Map();

/** Compile a Python pattern, caching like Python's re module does. */
function compile(pattern, flags = 0) {
  const key = `${flags}:${pattern}`;
  let regex = cache.get(key);
  if (regex === undefined) {
    regex = toRegExp(parse(pattern, flags));
    cache.set(key, regex);
  }
  return regex;
}

/** re.search(): scan through `string` looking for a match. */
function search(pattern, string, flags = 0) {
  return compile(pattern, flags).exec(string);
}

module.exports = { FLAG, compile, search };
