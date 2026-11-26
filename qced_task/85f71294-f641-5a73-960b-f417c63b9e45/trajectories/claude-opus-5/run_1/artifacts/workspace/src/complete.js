/* File name completion, the completer eva's line editor uses. */

import fs from 'node:fs';
import path from 'node:path';

import { homeDirectory } from './paths.js';

const BREAK_CHARS = new Set([
  ' ', '\t', '\n', '"', '\\', "'", '`', '@', '$', '>', '<', '=', ';', '|', '&', '{', '(', '\0',
]);

/** Where the word under the cursor starts, backslash escapes respected. */
function wordStart(line, pos) {
  let start = pos;
  while (start > 0) {
    const letter = line[start - 1];
    if (BREAK_CHARS.has(letter) && !(start > 1 && line[start - 2] === '\\')) {
      break;
    }
    start -= 1;
  }
  return start;
}

function unescape(text) {
  return text.replaceAll(/\\(.)/g, '$1');
}

function escape(text) {
  return text.replaceAll(/([ \t\n"\\'`@$><=;|&{(])/g, '\\$1');
}

/** Expand a leading tilde the way the completer does. */
function expand(directory) {
  if (directory === '~' || directory.startsWith('~/')) {
    return path.join(homeDirectory(), directory.slice(1));
  }
  return directory;
}

/**
 * The candidates for the path under the cursor.
 *
 * Returns the index the replacement starts at and the candidates, each with
 * the text shown and the text put into the line.
 */
export function completeFilename(line, pos) {
  const start = wordStart(line, pos);
  const fragment = unescape(line.slice(start, pos));
  const slash = fragment.lastIndexOf('/');
  const directory = slash === -1 ? '.' : fragment.slice(0, slash + 1);
  const prefix = slash === -1 ? fragment : fragment.slice(slash + 1);
  let names;
  try {
    names = fs.readdirSync(expand(directory) === '' ? '/' : expand(directory));
  } catch (error) {
    if (error.errno === undefined) {
      throw error;
    }
    /* Nothing to complete when the directory cannot be read. */
    return { start, candidates: [] };
  }
  const candidates = [];
  for (const name of names.sort()) {
    if (!name.startsWith(prefix)) {
      continue;
    }
    const full = path.join(expand(directory), name);
    let suffix = '';
    try {
      suffix = fs.statSync(full).isDirectory() ? '/' : '';
    } catch (error) {
      if (error.errno === undefined) {
        throw error;
      }
      /* A broken link completes as a plain name. */
    }
    const text = slash === -1 ? name : fragment.slice(0, slash + 1) + name;
    candidates.push({ display: name + suffix, replacement: escape(text) + suffix });
  }
  return { start, candidates };
}
