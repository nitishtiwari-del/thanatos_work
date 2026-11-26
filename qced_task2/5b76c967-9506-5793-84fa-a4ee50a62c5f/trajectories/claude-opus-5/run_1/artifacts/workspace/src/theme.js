// Color themes (`src/theme.rs` of the original).

import { ColorType, getColorStyle, parseColor, tryParseColor } from './color.js';
import { VividErrors } from './errors.js';
import { fontStyleFromYaml, formatFontStyle } from './font-style.js';
import { loadYamlDocuments } from './yaml-file.js';
import { YamlType, asStr, index, yamlString } from './yaml/yaml.js';

const STYLE_KEYS = ['foreground', 'background', 'font-style'];

export class Theme {
  constructor(colors, categories, colorMode) {
    this.colors = colors;
    this.categories = categories;
    this.colorMode = colorMode;
  }

  /** `Theme::from_string()`: the last document of a theme file. */
  static fromString(contents, colorMode) {
    const docs = loadYamlDocuments(contents);
    const doc = docs.pop();
    if (doc === undefined) throw VividErrors.emptyThemeFile();

    const colors = new Map();
    const colorsNode = index(doc, 'colors');
    if (colorsNode.type !== YamlType.Hash) throw VividErrors.unexpectedYamlType();

    for (const [key, value] of colorsNode.value.entries()) {
      if (key.type !== YamlType.String || value.type !== YamlType.String) {
        throw VividErrors.unexpectedYamlType();
      }
      colors.set(key.value, parseColor(value.value));
    }

    return new Theme(colors, doc, colorMode);
  }

  getColor(colorString) {
    const named = this.colors.get(colorString);
    if (named !== undefined) return named;
    const parsed = tryParseColor(colorString);
    if (parsed === null) throw VividErrors.unknownColor(colorString);
    return parsed;
  }

  /** `Theme::get_style()`: the ANSI style of a database category. */
  getStyle(category) {
    let item = this.categories;
    for (const key of category) {
      if (item.type !== YamlType.Hash) throw VividErrors.unexpectedYamlType();

      const map = item.value;
      const child = map.get(yamlString(key));
      if (STYLE_KEYS.some((styleKey) => map.containsKey(yamlString(styleKey))) && child === undefined) {
        // We can not specialize further
        break;
      }

      if (child === undefined) throw VividErrors.couldNotFindStyleFor(category.join('.'));
      item = child;
    }

    if (item.type !== YamlType.Hash) throw VividErrors.unexpectedYamlType();
    const map = item.value;

    const fontStyle = fontStyleFromYaml(map);
    const foreground = this.resolveColor(map, 'foreground');
    const background = this.resolveColor(map, 'background');

    let style = formatFontStyle(fontStyle);
    if (foreground !== null) {
      style += `;${getColorStyle(foreground, ColorType.Foreground, this.colorMode)}`;
    }
    if (background !== null) {
      style += `;${getColorStyle(background, ColorType.Background, this.colorMode)}`;
    }
    return style;
  }

  resolveColor(map, key) {
    const value = map.get(yamlString(key));
    if (value === undefined) return null;
    const name = asStr(value);
    if (name === null) throw VividErrors.invalidStyleValue();
    return this.getColor(name);
  }
}
