/* The directories eva keeps its history and its previous answer in, the
 * layout the `directories` crate gives it on Linux. */

import os from 'node:os';
import path from 'node:path';

const PROJECT = 'eva';

/** `$HOME`, or the home directory of the user's passwd entry. */
export function homeDirectory() {
  const home = process.env.HOME;
  if (home !== undefined && home !== '') {
    return home;
  }
  return os.userInfo().homedir;
}

function xdgDirectory(variable, fallback) {
  const base = process.env[variable];
  if (base !== undefined && path.isAbsolute(base)) {
    return path.join(base, PROJECT);
  }
  return path.join(homeDirectory(), ...fallback, PROJECT);
}

/** `$XDG_DATA_HOME/eva` or `<home>/.local/share/eva`. */
export function dataDirectory() {
  return xdgDirectory('XDG_DATA_HOME', ['.local', 'share']);
}

/** `$XDG_CACHE_HOME/eva` or `<home>/.cache/eva`. */
export function cacheDirectory() {
  return xdgDirectory('XDG_CACHE_HOME', ['.cache']);
}
