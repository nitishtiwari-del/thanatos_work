/* The directories eva keeps its history and its previous answer in, as the
 * `directories` crate resolves them on Linux.
 * */

import { readFileSync } from 'node:fs';
import { join } from 'node:path';

/// The user's home directory: `$HOME` when it is set and not empty, otherwise
/// the home directory of the user's passwd entry.
export function homeDir() {
  const home = process.env.HOME;
  if (home !== undefined && home !== '') {
    return home;
  }
  return passwdHome() ?? '';
}

function passwdHome() {
  try {
    const uid = process.getuid();
    const entries = readFileSync('/etc/passwd', 'utf8').split('\n');
    for (const entry of entries) {
      const fields = entry.split(':');
      if (fields.length >= 6 && Number(fields[2]) === uid) {
        return fields[5];
      }
    }
  } catch (error) {
    // No passwd entry to look the home directory up in.
  }
  return null;
}

/// The data and cache directories of eva, `$XDG_DATA_HOME/eva` and
/// `$XDG_CACHE_HOME/eva`, falling back to the ones under the home directory.
export function projectDirs() {
  const home = homeDir();
  const dataEnv = process.env.XDG_DATA_HOME;
  const cacheEnv = process.env.XDG_CACHE_HOME;
  const data = isAbsolutePath(dataEnv) ? dataEnv : join(home, '.local/share');
  const cache = isAbsolutePath(cacheEnv) ? cacheEnv : join(home, '.cache');
  return { dataDir: join(data, 'eva'), cacheDir: join(cache, 'eva') };
}

function isAbsolutePath(path) {
  return typeof path === 'string' && path.startsWith('/');
}
