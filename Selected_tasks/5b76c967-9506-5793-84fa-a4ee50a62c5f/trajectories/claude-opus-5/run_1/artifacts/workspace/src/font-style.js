// The `font-style` entry of a category: a list of ANSI style codes.

import { unexpectedYamlTypeFatal, unknownFontStyle } from './errors.js';
import { KIND, asString, yamlString } from './yaml.js';

const ANSI_STYLES = new Map([
  ['regular', 0],
  ['bold', 1],
  ['faint', 2],
  ['italic', 3],
  ['underline', 4],
  ['blink', 5],
  ['rapid-blink', 6],
  ['overline', 53],
]);

function styleCode(name) {
  const code = ANSI_STYLES.get(name);
  if (code === undefined) {
    throw unknownFontStyle(name);
  }
  return code;
}

// `FontStyle::from_yaml`.
export function fontStyleFromHash(hash) {
  const value = hash.get(yamlString('font-style'));
  if (value === undefined) {
    return [0];
  }
  if (value.kind === KIND.string) {
    return [styleCode(value.value)];
  }
  if (value.kind === KIND.array) {
    return value.value.map((item) => {
      const name = asString(item);
      if (name === null) {
        throw unexpectedYamlTypeFatal();
      }
      return styleCode(name);
    });
  }
  throw unexpectedYamlTypeFatal();
}

// `impl Display for FontStyle`.
export function fontStyleToString(codes) {
  return codes.join(';');
}
