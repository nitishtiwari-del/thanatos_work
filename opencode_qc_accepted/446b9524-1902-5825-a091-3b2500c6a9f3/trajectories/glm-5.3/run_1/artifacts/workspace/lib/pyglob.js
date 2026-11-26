'use strict';
/*
 * glob.glob(): the non-recursive form used by the tool, with fnmatch's
 * pattern syntax (*, ?, [seq], [!seq]) and Python's rules for hidden files.
 */

const fs = require('fs');
const path = require('path');

/** Does the pattern contain any magic character? */
function hasMagic(pattern) {
  return /[*?[]/.test(pattern);
}

/**
 * Translate an fnmatch pattern to a regular expression source, following
 * fnmatch.translate().  Python's (?s:...) and \\Z are expressed in the syntax
 * JavaScript understands.
 */
function fnmatchSource(pattern) {
  let out = '';
  let i = 0;
  const n = pattern.length;
  while (i < n) {
    const c = pattern[i];
    i++;
    if (c === '*') {
      out += '[\\s\\S]*';
    } else if (c === '?') {
      out += '[\\s\\S]';
    } else if (c === '[') {
      let j = i;
      if (j < n && pattern[j] === '!') {
        j++;
      }
      if (j < n && pattern[j] === ']') {
        j++;
      }
      while (j < n && pattern[j] !== ']') {
        j++;
      }
      if (j >= n) {
        out += '\\[';
      } else {
        const stuff = pattern.slice(i, j).replace('\\', '\\\\').replace('[', '\\[');
        i = j + 1;
        if (stuff[0] === '!') {
          out += '[^' + stuff.slice(1) + ']';
        } else if (stuff[0] === '^') {
          out += '\\[' + stuff.slice(1) + ']';
        } else {
          out += '[' + stuff + ']';
        }
      }
    } else {
      out += c.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    }
  }
  return out + '$';
}

/** fnmatch(name, pattern) */
function fnmatch(name, pattern) {
  return new RegExp(fnmatchSource(pattern)).test(name);
}

/** os.path.split() */
function splitPath(p) {
  const index = p.lastIndexOf('/');
  if (index === -1) {
    return ['', p];
  }
  return [p.slice(0, index), p.slice(index + 1)];
}

/**
 * Match one path component inside dirname.
 */
function globInDir(dirname, pattern) {
  let names;
  try {
    names = fs.readdirSync(dirname === '' ? '.' : dirname);
  } catch (e) {
    return [];
  }
  if (pattern[0] !== '.') {
    names = names.filter((name) => name[0] !== '.');
  }
  const prefix = dirname === '' ? '' : dirname + '/';
  return names.filter((name) => fnmatch(name, pattern)).map((name) => prefix + name);
}

/** The component without magic must exist as given. */
function glob0(dirname, basename) {
  if (basename === '') {
    try {
      if (fs.statSync(dirname === '' ? '.' : dirname).isDirectory()) {
        return [dirname];
      }
    } catch (e) { /* does not exist */ }
    return [];
  }
  const full = dirname === '' ? basename : dirname + '/' + basename;
  try {
    fs.statSync(full);
    return [full];
  } catch (e) {
    return [];
  }
}

/** glob.glob(pathname) with recursive=False. */
function glob(pathname) {
  if (!hasMagic(pathname)) {
    const [dirname, basename] = splitPath(pathname);
    return glob0(dirname, basename);
  }
  const [dirname, basename] = splitPath(pathname);
  let dirs;
  if (hasMagic(dirname)) {
    dirs = glob(dirname);
    dirs = dirs.filter((d) => {
      try {
        return fs.statSync(d === '' ? '.' : d).isDirectory();
      } catch (e) {
        return false;
      }
    });
  } else {
    dirs = [dirname];
  }
  const results = [];
  for (const dir of dirs) {
    if (hasMagic(basename)) {
      results.push(...globInDir(dir, basename));
    } else if (basename !== '') {
      // Python checks the existence of the whole path in this case.
      const full = dir === '' ? basename : dir + '/' + basename;
      try {
        fs.statSync(full);
        results.push(full);
      } catch (e) { /* no match */ }
    } else {
      const found = glob0(dir, basename);
      results.push(...found);
    }
  }
  return results;
}

module.exports = { glob, fnmatch, fnmatchSource, hasMagic };
