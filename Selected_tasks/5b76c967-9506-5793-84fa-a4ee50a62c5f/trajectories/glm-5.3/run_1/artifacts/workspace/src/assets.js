// The bundled database and themes (the Rust build embeds them; here they are
// read from the repository, relative to the program).

import fs from 'node:fs';
import path from 'node:path';

import { isValidUtf8, lossyString } from './cli/lossy.js';

// `ThemeAssets::get`: the contents of the embedded file with exactly this
// name (rust_embed keys are the file names relative to the folder), or null.
export function getThemeAsset(root, nameBytes) {
  if (!isValidUtf8(nameBytes)) {
    return null;
  }
  const name = nameBytes.toString('utf8');
  if (!iterThemeAssets(root).includes(name)) {
    return null;
  }
  try {
    const data = fs.readFileSync(path.join(root, 'themes', name));
    if (!isValidUtf8(data)) {
      return null;
    }
    return data.toString('utf8');
  } catch {
    return null;
  }
}

// `ThemeAssets::iter`: the file names under `themes/` (including
// subdirectories, with the relative path as the name).
export function iterThemeAssets(root) {
  const dir = path.join(root, 'themes');
  const names = [];
  const walk = (sub, prefix) => {
    let entries;
    try {
      entries = fs.readdirSync(sub, { withFileTypes: true, encoding: 'buffer' });
    } catch {
      return;
    }
    for (const entry of entries) {
      const name = lossyString(entry.name);
      if (entry.isDirectory()) {
        walk(path.join(sub, name), `${prefix}${name}/`);
      } else {
        names.push(`${prefix}${name}`);
      }
    }
  };
  walk(dir, '');
  return names;
}

// `ConfigAssets::get("filetypes.yml")`
export function getDatabaseAsset(root) {
  try {
    return fs.readFileSync(path.join(root, 'config', 'filetypes.yml')).toString('utf8');
  } catch {
    return null;
  }
}
