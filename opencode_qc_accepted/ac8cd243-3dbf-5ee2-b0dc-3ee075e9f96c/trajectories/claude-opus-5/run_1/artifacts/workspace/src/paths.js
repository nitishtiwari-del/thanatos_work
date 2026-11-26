import os from 'node:os';

import { badConfigDirectory } from './errors.js';
import { isAbsolutePath, joinPath } from './rustpath.js';

/**
 * Determine what strategy confy should use.
 *
 * `App` is the default and places the configuration file in the XDG
 * directories; `Native` follows the host system's own convention.
 */
export const ConfigStrategy = Object.freeze({ App: 'App', Native: 'Native' });

let currentStrategy = ConfigStrategy.App;

/**
 * Change the strategy used to place the configuration file, either
 * `ConfigStrategy.App` (the default) or `ConfigStrategy.Native`.
 */
export function changeConfigStrategy(changer) {
  if (changer !== ConfigStrategy.App && changer !== ConfigStrategy.Native) {
    throw new TypeError('the strategy must be ConfigStrategy.App or ConfigStrategy.Native');
  }
  currentStrategy = changer;
}

function homeDirectory() {
  const fromEnvironment = process.env.HOME;
  if (fromEnvironment) {
    return fromEnvironment;
  }
  if (process.platform === 'win32') {
    const profile = process.env.USERPROFILE;
    if (profile) {
      return profile;
    }
  }
  try {
    const { homedir } = os.userInfo();
    if (homedir) {
      return homedir;
    }
  } catch {
    // The user has no passwd entry, so there is no home directory to find.
  }
  throw badConfigDirectory(
    'could not determine home directory path: could not locate home directory',
  );
}

function environmentDirectory(name) {
  const value = process.env[name];
  return value !== undefined && isAbsolutePath(value) ? value : undefined;
}

function xdgConfigDirectory() {
  // The strategy needs the home directory even when the environment names the
  // configuration directory, so a missing home is reported either way.
  const home = homeDirectory();
  return environmentDirectory('XDG_CONFIG_HOME') ?? joinPath(home, '.config/');
}

function unixyName(appName) {
  return appName.toLowerCase().replaceAll(' ', '-');
}

function bundleId(appName) {
  return ['rs', appName.replaceAll(' ', '-')].filter((part) => part !== '').join('.');
}

/** The directory the current strategy places an application's configuration in. */
export function applicationConfigDirectory(appName) {
  if (typeof appName !== 'string') {
    throw new TypeError('an application name must be a string');
  }
  if (process.platform === 'win32') {
    const roaming =
      environmentDirectory('APPDATA') ?? joinPath(homeDirectory(), 'AppData\\Roaming');
    return joinPath(joinPath(roaming, appName), 'config');
  }
  if (process.platform === 'darwin' && currentStrategy === ConfigStrategy.Native) {
    return joinPath(joinPath(homeDirectory(), 'Library/Preferences/'), bundleId(appName));
  }
  return joinPath(xdgConfigDirectory(), unixyName(appName));
}
