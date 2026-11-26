/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import os from 'node:os';

/** Name of the project the files of the REPL live under. */
const PROJECT = 'eva';

/** @returns {string} the home directory of the user */
export function homeDir() {
  const home = process.env.HOME;
  if (home !== undefined && home !== '') {
    return home;
  }
  const info = os.userInfo();
  return info.homedir;
}

/**
 * A directory of the project, following the XDG base directory specification
 * the way the `directories` crate does.
 *
 * @param {string} variable environment variable holding the base directory
 * @param {string} fallback path relative to the home directory
 * @returns {string}
 */
function projectDir(variable, fallback) {
  const value = process.env[variable];
  if (value !== undefined && value !== '' && value.startsWith('/')) {
    return `${value}/${PROJECT}`;
  }
  return `${homeDir()}/${fallback}/${PROJECT}`;
}

/** @returns {string} the directory eva stores its history in */
export function dataDir() {
  return projectDir('XDG_DATA_HOME', '.local/share');
}

/** @returns {string} the directory eva stores the previous answer in */
export function cacheDir() {
  return projectDir('XDG_CACHE_HOME', '.cache');
}
