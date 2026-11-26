// Port of src/theme.rs.

import { Color } from './color.js';
import { FontStyle } from './font_style.js';
import { VividError, fatalVividError } from './vivid_error.js';
import { ScanError } from './yaml/scanner.js';
import {
  hashGet,
  isString,
  loadFromStr,
  Yaml,
  hashEntries,
  yamlIndex,
} from './yaml/yaml.js';

export class Theme {
  constructor(colors, categories, colorMode) {
    this.colors = colors; // Map<string, Color>
    this.categories = categories; // Yaml
    this.colorMode = colorMode;
  }

  // `Theme::from_string`
  static fromString(contents, colorMode) {
    const docs = loadYaml(contents);
    if (docs.length === 0) {
      throw new VividError('EmptyThemeFile');
    }
    const doc = docs[docs.length - 1];

    const colors = new Map();
    const colorsMap = yamlIndex(doc, 'colors');
    if (colorsMap.t !== 'Hash') {
      throw new VividError('UnexpectedYamlType');
    }
    for (const { key, value } of hashEntries(colorsMap)) {
      if (!isString(key) || !isString(value)) {
        throw new VividError('UnexpectedYamlType');
      }
      const parsed = Color.fromStr(value.s);
      if (parsed.error !== undefined) {
        throw new VividError('ColorParseError', value.s);
      }
      colors.set(key.s, parsed.value);
    }

    return new Theme(colors, doc, colorMode);
  }

  // `Theme::get_color`
  getColor(colorStr) {
    const color = this.colors.get(colorStr);
    if (color !== undefined) {
      return color;
    }
    const parsed = Color.fromStr(colorStr);
    if (parsed.error !== undefined) {
      throw new VividError('UnknownColor', colorStr);
    }
    return parsed.value;
  }

  // `Theme::get_style`. The original panics while checking the style values;
  // those crash paths become errors (marked fatal, so `preview` still fails
  // on them). Regular errors are thrown as ordinary `VividError`s for the
  // callers to handle.
  getStyle(category) {
    let item = this.categories;
    for (const key of category) {
      if (item.t !== 'Hash') {
        throw new VividError('UnexpectedYamlType');
      }
      const hasStyleKey = hashGet(item, Yaml.string('foreground')) !== undefined ||
        hashGet(item, Yaml.string('background')) !== undefined ||
        hashGet(item, Yaml.string('font-style')) !== undefined;
      if (hasStyleKey && hashGet(item, Yaml.string(key)) === undefined) {
        // We can not specialize further
        break;
      }
      const value = hashGet(item, Yaml.string(key));
      if (value === undefined) {
        throw new VividError('CouldNotFindStyleFor', category.join('.'));
      }
      item = value;
    }

    if (item.t !== 'Hash') {
      throw new VividError('UnexpectedYamlType');
    }

    const fontStyle = FontStyle.fromYaml(item);

    let style = `${fontStyle}`;
    const foreground = hashGet(item, Yaml.string('foreground'));
    if (foreground !== undefined) {
      if (!isString(foreground)) {
        throw fatalVividError('UnexpectedYamlType');
      }
      const color = this.getColor(foreground.s);
      style += `;${color.getStyle('Foreground', this.colorMode)}`;
    }

    const background = hashGet(item, Yaml.string('background'));
    if (background !== undefined) {
      if (!isString(background)) {
        throw fatalVividError('UnexpectedYamlType');
      }
      const color = this.getColor(background.s);
      style += `;${color.getStyle('Background', this.colorMode)}`;
    }

    return style;
  }
}

// Load the YAML documents, mapping parse errors to `VividError`.
function loadYaml(contents) {
  try {
    return loadFromStr(contents);
  } catch (err) {
    if (err instanceof ScanError) {
      throw new VividError('YamlParsingError', err.toString());
    }
    throw err;
  }
}
