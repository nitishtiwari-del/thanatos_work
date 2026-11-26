// Paths and files, with the semantics of Rust's `Path`, `PathBuf` and `fs`.

import fs from 'node:fs';

import { VividErrors } from './errors.js';
import { homeDirectory, varOs } from './environment.js';
import { toStr, toStringLossy } from './utf8.js';

/** `PathBuf::join()`: an absolute part replaces the base. */
export function joinPath(base, part) {
  if (part.startsWith('/')) return part;
  if (base.length === 0) return part;
  return base.endsWith('/') ? base + part : `${base}/${part}`;
}

/** `Path::exists()`: whether the path can be read through symbolic links. */
export function pathExists(path) {
  return fs.existsSync(path);
}

export function firstExistingPath(paths) {
  return paths.find((path) => pathExists(path)) ?? null;
}

export function allExistingPaths(paths) {
  return paths.filter((path) => pathExists(path));
}

/** The contents of a UTF-8 file, or null if it cannot be read as text. */
export function readFileToString(path) {
  const bytes = readFileBytes(path);
  return bytes === null ? null : toStr(bytes);
}

function readFileBytes(path) {
  try {
    return fs.readFileSync(path);
  } catch (error) {
    if (error instanceof Error && typeof error.code === 'string') return null;
    throw error;
  }
}

/**
 * The names of the entries of a directory. A name that is not valid UTF-8 is
 * an error, as it is for the original.
 */
export function readDirectoryNames(path) {
  let entries;
  try {
    entries = fs.readdirSync(path, { encoding: 'buffer' });
  } catch (error) {
    if (error instanceof Error && typeof error.code === 'string') throw VividErrors.io(error);
    throw error;
  }

  return entries.map((entry) => {
    const name = toStr(entry);
    if (name === null) throw VividErrors.invalidFileName(toStringLossy(entry));
    return name;
  });
}

/** The configuration directory of the user, as etcetera determines it. */
export function configDirectory() {
  const configHome = varOs('XDG_CONFIG_HOME');
  if (configHome !== null) {
    const path = toStringLossy(configHome);
    if (path.startsWith('/')) return path;
  }
  return joinPath(homeDirectory(), '.config/');
}

/** `std::env::var()`: the value of an environment variable as text. */
export function envVar(name) {
  const value = varOs(name);
  return value === null ? null : toStr(value);
}
