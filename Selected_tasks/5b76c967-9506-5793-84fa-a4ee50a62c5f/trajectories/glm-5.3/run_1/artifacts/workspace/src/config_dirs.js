// Port of `etcetera`'s XDG base strategy (the one vivid uses on Linux). The
// paths are byte paths: environment variables may hold non-UTF-8 bytes, which
// `var_os` keeps as they are.

import { envVarOs, homeDir } from './env.js';
import { pathPush } from './paths.js';

export { homeDir };

// `Xdg::config_dir`: `$XDG_CONFIG_HOME` when it is an absolute path,
// otherwise `$HOME/.config`.
export function configDir(home) {
  const xdg = envVarOs('XDG_CONFIG_HOME');
  if (xdg !== null && xdg.length > 0 && xdg[0] === 0x2f) {
    return xdg;
  }
  return pathPush(home, Buffer.from('.config/', 'utf8'));
}
