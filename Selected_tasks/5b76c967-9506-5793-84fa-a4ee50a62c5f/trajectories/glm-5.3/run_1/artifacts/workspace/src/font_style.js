// Port of src/font_style.rs.

import { fatalVividError } from './vivid_error.js';
import { hashGet, isString, Yaml } from './yaml/yaml.js';

// `ANSI_STYLES`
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

// A list of font styles.
export class FontStyle {
  constructor(codes) {
    this.codes = codes;
  }

  // `FontStyle::from_yaml`. The original panics on unknown names and on
  // non-string values; these become errors.
  static fromYaml(map) {
    const value = hashGet(map, Yaml.string('font-style'));
    if (value === undefined) {
      return new FontStyle([0]);
    }
    if (isString(value)) {
      const code = ANSI_STYLES[value.s];
      if (code === undefined) {
        throw fatalVividError('UnknownFontStyle', value.s);
      }
      return new FontStyle([code]);
    }
    if (value.t === 'Array') {
      const codes = [];
      for (const item of value.v) {
        if (!isString(item)) {
          throw fatalVividError('UnexpectedYamlType');
        }
        const code = ANSI_STYLES[item.s];
        if (code === undefined) {
          throw fatalVividError('UnknownFontStyle', item.s);
        }
        codes.push(code);
      }
      return new FontStyle(codes);
    }
    throw fatalVividError('UnexpectedYamlType');
  }

  // `impl Display for FontStyle`: the codes joined with ';'.
  toString() {
    return this.codes.join(';');
  }
}
