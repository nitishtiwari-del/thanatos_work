// Font styles of a theme category (`src/font_style.rs` of the original).

import { VividErrors } from './errors.js';
import { YamlType, asStr, yamlString } from './yaml/yaml.js';

const ANSI_STYLES = {
  regular: 0,
  bold: 1,
  faint: 2,
  italic: 3,
  underline: 4,
  blink: 5,
  'rapid-blink': 6,
  overline: 53,
};

function ansiStyle(name) {
  if (!Object.hasOwn(ANSI_STYLES, name)) throw VividErrors.unknownFontStyle(name);
  return ANSI_STYLES[name];
}

/** `FontStyle::from_yaml()`: the list of style codes of a category node. */
export function fontStyleFromYaml(map) {
  const value = map.get(yamlString('font-style'));
  if (value === undefined) return [0];

  if (value.type === YamlType.String) return [ansiStyle(value.value)];

  if (value.type === YamlType.Array) {
    return value.value.map((item) => {
      const name = asStr(item);
      if (name === null) throw VividErrors.invalidStyleValue();
      return ansiStyle(name);
    });
  }

  throw VividErrors.invalidStyleValue();
}

/** The `Display` implementation of `FontStyle`. */
export function formatFontStyle(styles) {
  return styles.join(';');
}
