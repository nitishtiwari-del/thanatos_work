// The `Yaml` value model of yaml-rust 0.4.5 (src/yaml.rs).

export const YamlType = {
  Real: 'Real',
  Integer: 'Integer',
  String: 'String',
  Boolean: 'Boolean',
  Array: 'Array',
  Hash: 'Hash',
  Alias: 'Alias',
  Null: 'Null',
  BadValue: 'BadValue',
};

export const YAML_NULL = { type: YamlType.Null };
export const YAML_BAD_VALUE = { type: YamlType.BadValue };

export const yamlReal = (value) => ({ type: YamlType.Real, value });
export const yamlInteger = (value) => ({ type: YamlType.Integer, value });
export const yamlString = (value) => ({ type: YamlType.String, value });
export const yamlBoolean = (value) => ({ type: YamlType.Boolean, value });
export const yamlArray = (value) => ({ type: YamlType.Array, value });
export const yamlHash = (value) => ({ type: YamlType.Hash, value });
export const yamlAlias = (value) => ({ type: YamlType.Alias, value });

const I64_MIN = -(2n ** 63n);
const I64_MAX = 2n ** 63n - 1n;

/** `str::parse::<i64>()` of the Rust standard library. */
export function parseI64(text) {
  if (!/^[+-]?[0-9]+$/.test(text)) return null;
  const value = BigInt(text);
  if (value < I64_MIN || value > I64_MAX) return null;
  return value;
}

/** `i64::from_str_radix()` of the Rust standard library. */
export function parseI64Radix(text, radix) {
  const digits = '0123456789abcdefghijklmnopqrstuvwxyz'.slice(0, radix);
  const pattern = new RegExp(`^[+-]?[${digits}]+$`, 'i');
  if (!pattern.test(text)) return null;
  const negative = text.startsWith('-');
  const body = text.replace(/^[+-]/, '');
  let value = 0n;
  const base = BigInt(radix);
  for (const digit of body.toLowerCase()) {
    value = value * base + BigInt(digits.indexOf(digit));
  }
  if (negative) value = -value;
  if (value < I64_MIN || value > I64_MAX) return null;
  return value;
}

/** `str::parse::<f64>()` of the Rust standard library. */
function isRustFloat(text) {
  if (/^[+-]?(inf|infinity|nan)$/i.test(text)) return true;
  return /^[+-]?([0-9]+|[0-9]+\.[0-9]*|[0-9]*\.[0-9]+)([eE][+-]?[0-9]+)?$/.test(text);
}

/** `parse_f64()` of yaml-rust: decides whether a scalar is a float. */
export function isYamlFloat(text) {
  switch (text) {
    case '.inf':
    case '.Inf':
    case '.INF':
    case '+.inf':
    case '+.Inf':
    case '+.INF':
    case '-.inf':
    case '-.Inf':
    case '-.INF':
    case '.nan':
    case 'NaN':
    case '.NAN':
      return true;
    default:
      return isRustFloat(text);
  }
}

/** `Yaml::from_str()`: the implicit typing of plain scalars. */
export function yamlFromStr(text) {
  if (text.startsWith('0x')) {
    const value = parseI64Radix(text.slice(2), 16);
    if (value !== null) return yamlInteger(value);
  }
  if (text.startsWith('0o')) {
    const value = parseI64Radix(text.slice(2), 8);
    if (value !== null) return yamlInteger(value);
  }
  if (text.startsWith('+')) {
    const value = parseI64(text.slice(1));
    if (value !== null) return yamlInteger(value);
  }
  if (text === '~' || text === 'null') return YAML_NULL;
  if (text === 'true') return yamlBoolean(true);
  if (text === 'false') return yamlBoolean(false);
  const integer = parseI64(text);
  if (integer !== null) return yamlInteger(integer);
  if (isYamlFloat(text)) return yamlReal(text);
  return yamlString(text);
}

/** A unique, comparable representation of a value, standing in for Rust's `Eq`/`Hash`. */
export function yamlKey(value) {
  switch (value.type) {
    case YamlType.Real:
      return `R${JSON.stringify(value.value)}`;
    case YamlType.Integer:
      return `I${value.value}`;
    case YamlType.String:
      return `S${JSON.stringify(value.value)}`;
    case YamlType.Boolean:
      return `B${value.value}`;
    case YamlType.Array:
      return `A[${value.value.map(yamlKey).join(',')}]`;
    case YamlType.Hash:
      return `H{${[...value.value.entries()].map(([k, v]) => `${yamlKey(k)}:${yamlKey(v)}`).join(',')}}`;
    case YamlType.Alias:
      return `L${value.value}`;
    case YamlType.Null:
      return 'N';
    default:
      return 'X';
  }
}

/**
 * An insertion-ordered map with `Yaml` keys, standing in for
 * `linked_hash_map::LinkedHashMap`: re-inserting a key keeps the key but moves
 * the entry to the back.
 */
export class Hash {
  constructor() {
    this.entriesByKey = new Map();
  }

  get size() {
    return this.entriesByKey.size;
  }

  get(key) {
    const entry = this.entriesByKey.get(yamlKey(key));
    return entry === undefined ? undefined : entry.value;
  }

  containsKey(key) {
    return this.entriesByKey.has(yamlKey(key));
  }

  insert(key, value) {
    const id = yamlKey(key);
    const existing = this.entriesByKey.get(id);
    if (existing === undefined) {
      this.entriesByKey.set(id, { key, value });
      return undefined;
    }
    this.entriesByKey.delete(id);
    this.entriesByKey.set(id, { key: existing.key, value });
    return existing.value;
  }

  *entries() {
    for (const entry of this.entriesByKey.values()) yield [entry.key, entry.value];
  }

  [Symbol.iterator]() {
    return this.entries();
  }
}

/** `Yaml::as_str()`: the text of a string value, else null. */
export function asStr(value) {
  return value !== undefined && value.type === YamlType.String ? value.value : null;
}

/** `Index<&str> for Yaml`: a key of a mapping, or `BadValue`. */
export function index(value, key) {
  if (value.type !== YamlType.Hash) return YAML_BAD_VALUE;
  const found = value.value.get(yamlString(key));
  return found === undefined ? YAML_BAD_VALUE : found;
}
