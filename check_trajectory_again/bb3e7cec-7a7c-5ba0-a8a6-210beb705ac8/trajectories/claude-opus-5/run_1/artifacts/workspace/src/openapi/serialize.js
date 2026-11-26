/**
 * Serialization of the OpenAPI document to JSON and to YAML.
 *
 * `Map`s are used wherever the key order matters and would otherwise be lost (JavaScript
 * reorders integer-like keys of plain objects, which would reshuffle response codes).
 *
 * The YAML form follows the Jackson YAML writer the document is rendered with: no document
 * start marker, two-space indentation, sequences at the indentation of their key, and quotes
 * only where a plain scalar would be ambiguous.
 */

/** An object whose key order is preserved exactly as given. */
export function omap(entries) {
  return new Map(entries);
}

function entriesOf(value) {
  return value instanceof Map ? [...value.entries()] : Object.entries(value);
}

function isMapping(value) {
  return value instanceof Map || (typeof value === 'object' && value !== null && !Array.isArray(value));
}

export function toJsonText(value) {
  // Plain objects reorder integer-like keys, so the tree is written key by key instead.
  return writeJsonValue(value);
}

function writeJsonValue(value) {
  if (value === null || value === undefined) {
    return 'null';
  }
  if (Array.isArray(value)) {
    return `[${value.map(writeJsonValue).join(',')}]`;
  }
  if (isMapping(value)) {
    const body = entriesOf(value)
      .filter(([, item]) => item !== undefined)
      .map(([key, item]) => `${JSON.stringify(String(key))}:${writeJsonValue(item)}`)
      .join(',');
    return `{${body}}`;
  }
  return JSON.stringify(value);
}

/** The words the YAML writer quotes because they would otherwise read as another type. */
const RESERVED_SCALARS = new Set([
  'y',
  'n',
  'yes',
  'no',
  'true',
  'false',
  'on',
  'off',
  'null',
  '~',
]);

/** `YAMLGenerator`'s number lookalike check. */
const NUMBER_LOOKALIKE = /^-?[0-9]*(\.[0-9]*)?$/;

/** Characters that make a plain scalar unsafe for the emitter, at the start of the value. */
const LEADING_INDICATOR = /^[-?:,[\]{}#&*!|>'"%@`]/;

function needsQuoting(text) {
  return (
    text.length === 0 ||
    RESERVED_SCALARS.has(text.toLowerCase()) ||
    NUMBER_LOOKALIKE.test(text) ||
    LEADING_INDICATOR.test(text) ||
    text !== text.trim() ||
    text.endsWith(':') ||
    text.includes(': ') ||
    text.includes(' #') ||
    /[\u0000-\u001f\u007f]/.test(text)
  );
}

function yamlScalar(value) {
  if (value === null || value === undefined) {
    return 'null';
  }
  if (typeof value === 'boolean' || typeof value === 'number') {
    return String(value);
  }
  const text = String(value);
  return needsQuoting(text) ? JSON.stringify(text) : text;
}

function yamlKey(key) {
  const text = String(key);
  return needsQuoting(text) ? JSON.stringify(text) : text;
}

export function toYamlText(value) {
  return `${writeYamlMapping(value, '')}`;
}

function writeYamlMapping(value, indent) {
  let out = '';
  for (const [key, item] of entriesOf(value)) {
    if (item === undefined) {
      continue;
    }
    out += `${indent}${yamlKey(key)}:${writeYamlChild(item, indent)}`;
  }
  return out;
}

function writeYamlChild(item, indent) {
  if (Array.isArray(item)) {
    if (item.length === 0) {
      return ' []\n';
    }
    let out = '\n';
    for (const element of item) {
      if (isMapping(element)) {
        const nested = writeYamlMapping(element, `${indent}  `);
        // The first key of the element sits on the dash line.
        out += `${indent}- ${nested.slice(indent.length + 2)}`;
      } else {
        out += `${indent}- ${yamlScalar(element)}\n`;
      }
    }
    return out;
  }
  if (isMapping(item)) {
    const entries = entriesOf(item).filter(([, element]) => element !== undefined);
    if (entries.length === 0) {
      return ' {}\n';
    }
    return `\n${writeYamlMapping(item, `${indent}  `)}`;
  }
  return ` ${yamlScalar(item)}\n`;
}
