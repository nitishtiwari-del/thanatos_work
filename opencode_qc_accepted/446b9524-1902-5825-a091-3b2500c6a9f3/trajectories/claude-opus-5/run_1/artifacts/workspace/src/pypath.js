'use strict';

const fs = require('fs');

/** posixpath.normpath() */
function normpath(input) {
  if (input === '') return '.';
  let initialSlashes = input.startsWith('/') ? 1 : 0;
  if (initialSlashes && input.startsWith('//') && !input.startsWith('///')) {
    initialSlashes = 2;
  }
  const components = [];
  for (const component of input.split('/')) {
    if (component === '' || component === '.') continue;
    if (
      component !== '..' ||
      (!initialSlashes && !components.length) ||
      (components.length && components[components.length - 1] === '..')
    ) {
      components.push(component);
    } else if (components.length) {
      components.pop();
    }
  }
  const joined = '/'.repeat(initialSlashes) + components.join('/');
  return joined || '.';
}

/** os.path.abspath() */
function abspath(input) {
  if (!input.startsWith('/')) return normpath(process.cwd() + '/' + input);
  return normpath(input);
}

function exists(target) {
  try {
    fs.statSync(target);
    return true;
  } catch (err) {
    return false;
  }
}

function lexists(target) {
  try {
    fs.lstatSync(target);
    return true;
  } catch (err) {
    return false;
  }
}

function isFile(target) {
  try {
    return fs.statSync(target).isFile();
  } catch (err) {
    return false;
  }
}

function hasMagic(pattern) {
  return /[*?[]/.test(pattern);
}

/** fnmatch.translate() */
function translate(pattern) {
  let result = '';
  let i = 0;
  while (i < pattern.length) {
    const c = pattern[i];
    i += 1;
    if (c === '*') result += '.*';
    else if (c === '?') result += '.';
    else if (c === '[') {
      let j = i;
      if (j < pattern.length && pattern[j] === '!') j += 1;
      if (j < pattern.length && pattern[j] === ']') j += 1;
      while (j < pattern.length && pattern[j] !== ']') j += 1;
      if (j >= pattern.length) {
        result += '\\[';
      } else {
        let stuff = pattern.slice(i, j).replace(/\\/g, '\\\\');
        i = j + 1;
        if (stuff[0] === '!') stuff = '^' + stuff.slice(1);
        else if (stuff[0] === '^' || stuff[0] === '[') stuff = '\\' + stuff;
        result += `[${stuff}]`;
      }
    } else {
      result += c.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    }
  }
  return new RegExp(`^(?:${result})$`, 's');
}

function listdir(directory) {
  try {
    return fs.readdirSync(directory === '' ? '.' : directory);
  } catch (err) {
    return [];
  }
}

/** glob.glob() for an absolute pattern. */
function glob(pattern) {
  const components = pattern.split('/');
  let results = [''];
  if (components[0] === '') components.shift();
  else results = ['.'];
  for (const component of components) {
    const next = [];
    if (hasMagic(component)) {
      const matcher = translate(component);
      const hidden = component.startsWith('.');
      for (const base of results) {
        for (const name of listdir(base)) {
          if (!hidden && name.startsWith('.')) continue;
          if (matcher.test(name)) next.push(`${base}/${name}`);
        }
      }
    } else {
      for (const base of results) {
        const candidate = `${base}/${component}`;
        if (component === '' || lexists(candidate)) next.push(candidate);
      }
    }
    results = next;
  }
  return results;
}

module.exports = { abspath, exists, isFile, glob };
