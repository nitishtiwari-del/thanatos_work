/**
 * Configuration file paths, following the etcetera crate's strategies.
 * @module paths
 */

import fs from 'node:fs';
import { badConfigDirectory } from './errors.js';
import { currentConfigStrategy, ConfigStrategy } from './strategy.js';
import { isAbsolute, pathPush, toLowercase } from './rust.js';

/**
 * The message Rust reports when no home directory can be determined.
 */
const NO_HOME_DIRECTORY =
  'could not determine home directory path: could not locate home directory';

/**
 * Determine the home directory the way Rust's `std::env::home_dir` does on
 * Linux: a non-empty `$HOME`, otherwise the current user's passwd entry.
 * @returns {string} The home directory.
 */
function homeDirectory() {
  const home = process.env.HOME;
  if (home !== undefined && home !== '') {
    return home;
  }
  const passwdHome = passwdHomeDirectory();
  if (passwdHome === null || passwdHome === '') {
    return '';
  }
  return passwdHome;
}

/**
 * Read the home directory of the current user from `/etc/passwd`.
 * @returns {string | null} The home directory, or null when there is none.
 */
function passwdHomeDirectory() {
  let content;
  try {
    content = fs.readFileSync('/etc/passwd', 'utf8');
  } catch {
    return null;
  }
  const uid = process.getuid();
  for (const line of content.split('\n')) {
    const fields = line.split(':');
    if (fields.length < 6) continue;
    if (fields[2] === String(uid)) {
      return fields[5];
    }
  }
  return null;
}

/**
 * The configuration directory base for the current platform and strategy.
 * @returns {string} The base configuration directory.
 */
function baseConfigDirectory() {
  const strategy = currentConfigStrategy();
  const home = homeDirectory();
  if (home === '') {
    throw badConfigDirectory(NO_HOME_DIRECTORY);
  }
  if (process.platform === 'win32') {
    const appData = process.env.APPDATA;
    return appData !== undefined && appData !== '' ? appData : pathPush(pathPush(home, 'AppData'), 'Roaming');
  }
  if (process.platform === 'darwin') {
    // macOS: XDG for the App strategy, Library/Preferences for Native.
    if (strategy === ConfigStrategy.App) {
      return xdgConfigDirectory(home);
    }
    return pathPush(home, 'Library/Preferences/');
  }
  return xdgConfigDirectory(home);
}

/**
 * The XDG configuration directory: `$XDG_CONFIG_HOME` when it is absolute,
 * otherwise `<home>/.config`.
 * @param {string} home - The home directory.
 * @returns {string} The configuration directory.
 */
function xdgConfigDirectory(home) {
  const value = process.env.XDG_CONFIG_HOME;
  if (value !== undefined && isAbsolute(value)) {
    return value;
  }
  return pathPush(home, '.config/');
}

/**
 * Compute the configuration directory of an application, following the
 * etcetera app strategies.
 * @param {string} appName - The application name.
 * @returns {string} The application's configuration directory.
 */
function appConfigDirectory(appName) {
  const base = baseConfigDirectory();
  const strategy = currentConfigStrategy();
  if (process.platform === 'win32') {
    return pathPush(pathPush(base, appName), 'config');
  }
  if (process.platform === 'darwin' && strategy === ConfigStrategy.Native) {
    // Apple strategy: the bundle identifier of top level domain and app name.
    const bundleId = ['rs', appName.replaceAll(' ', '-')]
      .filter((part) => part !== '')
      .join('.');
    return pathPush(base, bundleId);
  }
  return pathPush(base, toLowercase(appName).replaceAll(' ', '-'));
}

/**
 * Get the configuration file path used by `load` and `store`.
 * @param {string} extension - The file extension of the entry point.
 * @param {string} appName - The application name.
 * @param {string | undefined | null} configName - The configuration name, or
 * null for the default.
 * @returns {string} The configuration file path.
 */
export function configurationFilePath(extension, appName, configName) {
  const name = configName === undefined || configName === null ? 'default-config' : configName;
  const directory = appConfigDirectory(appName);
  return pathPush(directory, `${name}.${extension}`);
}

/**
 * Check that a home directory can be determined, raising the same error as the
 * Rust crate when it cannot.
 * @returns {void}
 */
export function ensureHomeDirectory() {
  if (homeDirectory() === '') {
    throw badConfigDirectory(NO_HOME_DIRECTORY);
  }
}
