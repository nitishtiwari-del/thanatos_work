// Port of src/theme.rs: the color names and the category tree of a theme.

import { BACKGROUND, FOREGROUND, colorStyle, parseColor, tryParseColor } from './color.js';
import {
  couldNotLoadTheme,
  emptyThemeFile,
  couldNotFindStyleFor,
  unexpectedYamlType,
  unexpectedYamlTypeFatal,
  unknownColor,
} from './errors.js';
import { fontStyleFromHash, fontStyleToString } from './font-style.js';
import { readToString, toStringLossy } from './os.js';
import { KIND, asString, index, isHash, loadYaml, yamlString } from './yaml.js';

const FOREGROUND_KEY = yamlString('foreground');
const BACKGROUND_KEY = yamlString('background');
const FONT_STYLE_KEY = yamlString('font-style');

// `Theme::from_string`.
export function themeFromString(contents, colorMode) {
  const documents = loadYaml(contents);
  if (documents.length === 0) {
    throw emptyThemeFile();
  }
  const document = documents[documents.length - 1];

  const colors = new Map();
  const declared = index(document, 'colors');
  if (declared.kind !== KIND.hash) {
    throw unexpectedYamlType();
  }
  for (const [key, value] of declared.value.pairs()) {
    if (key.kind !== KIND.string || value.kind !== KIND.string) {
      throw unexpectedYamlType();
    }
    colors.set(key.value, parseColor(value.value));
  }

  return { colors, categories: document, colorMode };
}

// `Theme::from_path`: every failure to read the file is reported as the path.
export function themeFromPath(path, colorMode) {
  const { value, error } = readToString(path);
  if (error !== null) {
    throw couldNotLoadTheme(toStringLossy(path));
  }
  return themeFromString(value, colorMode);
}

// `Theme::get_color`.
function themeColor(theme, name) {
  const declared = theme.colors.get(name);
  if (declared !== undefined) {
    return declared;
  }
  const parsed = tryParseColor(name);
  if (parsed === null) {
    throw unknownColor(name);
  }
  return parsed;
}

function colorOf(theme, hash, key, colorType) {
  const value = hash.get(key);
  if (value === undefined) {
    return '';
  }
  const name = asString(value);
  if (name === null) {
    throw unexpectedYamlTypeFatal();
  }
  return `;${colorStyle(themeColor(theme, name), colorType, theme.colorMode)}`;
}

// `Theme::get_style`.  An empty category describes the root of the theme, where the Rust version
// gave up with a panic.
export function themeStyle(theme, category) {
  let item = theme.categories;
  for (const key of category) {
    if (!isHash(item)) {
      throw unexpectedYamlType();
    }
    const hash = item.value;
    const child = hash.get(yamlString(key));
    if (
      (hash.has(FOREGROUND_KEY) || hash.has(BACKGROUND_KEY) || hash.has(FONT_STYLE_KEY)) &&
      child === undefined
    ) {
      break; // We can not specialize further.
    }
    if (child === undefined) {
      throw couldNotFindStyleFor(category.join('.'));
    }
    item = child;
  }

  if (!isHash(item)) {
    throw unexpectedYamlType();
  }
  const hash = item.value;

  let style = fontStyleToString(fontStyleFromHash(hash));
  style += colorOf(theme, hash, FOREGROUND_KEY, FOREGROUND);
  style += colorOf(theme, hash, BACKGROUND_KEY, BACKGROUND);
  return style;
}
