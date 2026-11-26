// Port of the YAML document model and loader from yaml-rust 0.4.5 (yaml.rs).

import { Parser } from './parser.js';
import { TScalarStyle } from './scanner.js';

// Parse f64 as the YAML core schema; returns null if `v` is not a valid float.
// Rust's `f64::from_str` accepts an optional sign, then "inf"/"infinity"/"nan"
// (case-insensitive) or a decimal number with optional fraction and exponent.
function parseF64(v) {
  switch (v) {
    case '.inf': case '.Inf': case '.INF':
    case '+.inf': case '+.Inf': case '+.INF':
      return Number.POSITIVE_INFINITY;
    case '-.inf': case '-.Inf': case '-.INF':
      return Number.NEGATIVE_INFINITY;
    case '.nan': case 'NaN': case '.NAN':
      return Number.NaN;
    default:
      return rustF64FromString(v);
  }
}

function rustF64FromString(s) {
  if (s.length === 0) {
    return null;
  }
  let rest = s;
  let sign = 1;
  if (rest[0] === '+' || rest[0] === '-') {
    if (rest[0] === '-') {
      sign = -1;
    }
    rest = rest.slice(1);
  }
  const lower = rest.toLowerCase();
  if (lower === 'inf' || lower === 'infinity') {
    return sign * Number.POSITIVE_INFINITY;
  }
  if (lower === 'nan') {
    return Number.NaN;
  }
  // number: digits [. digits] [ (e|E) [sign] digits ]
  const m = /^([0-9]*)(?:\.([0-9]*))?(?:[eE]([+-]?[0-9]+))?$/.exec(rest);
  if (m === null) {
    return null;
  }
  const intPart = m[1];
  const fracPart = m[2] === undefined ? '' : m[2];
  if (intPart.length === 0 && fracPart.length === 0) {
    return null;
  }
  if (m[3] !== undefined && intPart.length === 0 && fracPart.length === 0) {
    return null;
  }
  return sign * Number.parseFloat(rest);
}

const I64_MIN = -9223372036854775808n;
const I64_MAX = 9223372036854775807n;

// Rust's `i64::from_str`: optional sign, decimal digits, must fit in i64.
export function parseI64(v) {
  if (v.length === 0) {
    return null;
  }
  let rest = v;
  let negative = false;
  if (rest[0] === '+' || rest[0] === '-') {
    negative = rest[0] === '-';
    rest = rest.slice(1);
  }
  if (rest.length === 0 || !/^[0-9]+$/.test(rest)) {
    return null;
  }
  const n = BigInt(rest);
  if (negative) {
    const signed = -n;
    if (signed < I64_MIN) {
      return null;
    }
    return signed;
  }
  if (n > I64_MAX) {
    return null;
  }
  return n;
}

// Rust's `i64::from_str_radix`: a single leading '+' or '-' is allowed, then
// digits valid in the given radix; the value must fit in i64.
export function fromStrRadix(v, radix) {
  if (v.length === 0) {
    return null;
  }
  let rest = v;
  let negative = false;
  if (rest[0] === '+' || rest[0] === '-') {
    negative = rest[0] === '-';
    rest = rest.slice(1);
  }
  if (rest.length === 0) {
    return null;
  }
  const digits = '0123456789abcdefghijklmnopqrstuvwxyz'.slice(0, radix);
  let n = 0n;
  for (const c of rest.toLowerCase()) {
    const d = digits.indexOf(c);
    if (d < 0) {
      return null;
    }
    n = n * BigInt(radix) + BigInt(d);
  }
  if (negative) {
    const signed = -n;
    if (signed < I64_MIN) {
      return null;
    }
    return signed;
  }
  if (n > I64_MAX) {
    return null;
  }
  return n;
}

// Yaml value constructors. A Yaml value is an object with a `t` tag so that
// keys compare by typed value like the Rust `Yaml` enum.
export const Yaml = {
  real: (s) => ({ t: 'Real', s }),
  integer: (v) => ({ t: 'Integer', v }),
  string: (s) => ({ t: 'String', s }),
  boolean: (v) => ({ t: 'Boolean', v }),
  array: (v) => ({ t: 'Array', v }),
  hash: () => ({ t: 'Hash', v: new Map() }),
  alias: (v) => ({ t: 'Alias', v }),
  null: () => ({ t: 'Null' }),
  badValue: () => ({ t: 'BadValue' }),
};

// `Yaml::Hash` is a `LinkedHashMap` keyed by typed Yaml values. The JS `Map`
// is keyed by the canonical key string and stores `{ key, value }` records so
// iteration yields the original Yaml keys in insertion order. Like
// `LinkedHashMap::insert`, re-inserting a key keeps its position and replaces
// the value.
export function hashInsert(hash, key, value) {
  const k = yamlKey(key);
  const existing = hash.v.get(k);
  if (existing === undefined) {
    hash.v.set(k, { key, value });
  } else {
    existing.value = value;
  }
}

export function hashGet(hash, key) {
  const entry = hash.v.get(yamlKey(key));
  return entry === undefined ? undefined : entry.value;
}

export function hashContainsKey(hash, key) {
  return hash.v.has(yamlKey(key));
}

export function* hashEntries(hash) {
  for (const entry of hash.v.values()) {
    yield entry;
  }
}

const BAD_VALUE = Yaml.badValue();

// A key identifying a Yaml value for `Map` lookups. Mirrors the derived
// `Hash`/`Eq` of the Rust enum: arrays and hashes compare recursively, hashes
// entry-by-entry in insertion order (like `linked-hash-map`'s `PartialEq`).
// Length-prefixed encodings keep concatenations unambiguous.
export function yamlKey(y) {
  switch (y.t) {
    case 'Real': return `r${y.s}`;
    case 'Integer': return `i${y.v}`;
    case 'String': return `s${y.s}`;
    case 'Boolean': return `b${y.v}`;
    case 'Array': {
      let out = 'a[';
      for (const e of y.v) {
        const k = yamlKey(e);
        out += `${k.length}:${k}`;
      }
      return `${out}]`;
    }
    case 'Hash': {
      let out = 'h[';
      for (const [k, v] of y.v) {
        const kk = yamlKey(k);
        const vk = yamlKey(v);
        out += `${kk.length}:${kk}${vk.length}:${vk}`;
      }
      return `${out}]`;
    }
    case 'Alias': return `l${y.v}`;
    case 'Null': return 'n';
    default: return 'x';
  }
}

export function yamlEq(a, b) {
  return yamlKey(a) === yamlKey(b);
}

// `Yaml::from_str`: infers the type of a plain scalar.
export function yamlFromStr(v) {
  if (v.startsWith('0x')) {
    const i = fromStrRadix(v.slice(2), 16);
    if (i !== null) {
      return Yaml.integer(i);
    }
  }
  if (v.startsWith('0o')) {
    const i = fromStrRadix(v.slice(2), 8);
    if (i !== null) {
      return Yaml.integer(i);
    }
  }
  if (v.startsWith('+')) {
    const i = parseI64(v.slice(1));
    if (i !== null) {
      return Yaml.integer(i);
    }
  }
  if (v === '~' || v === 'null') {
    return Yaml.null();
  }
  if (v === 'true') {
    return Yaml.boolean(true);
  }
  if (v === 'false') {
    return Yaml.boolean(false);
  }
  const i = parseI64(v);
  if (i !== null) {
    return Yaml.integer(i);
  }
  if (parseF64(v) !== null) {
    return Yaml.real(v);
  }
  return Yaml.string(v);
}

// `Index<&str> for Yaml`: hash lookup or BAD_VALUE.
export function yamlIndex(y, key) {
  if (y.t === 'Hash') {
    const value = hashGet(y, Yaml.string(key));
    return value === undefined ? BAD_VALUE : value;
  }
  return BAD_VALUE;
}

export function yamlAsHash(y) {
  return y.t === 'Hash' ? y.v : null;
}

// `Yaml::as_str().is_some()`
export function isString(y) {
  return y.t === 'String';
}

export function yamlAsString(y) {
  return y.t === 'String' ? y.s : null;
}

class YamlLoader {
  constructor() {
    this.docs = [];
    this.docStack = [];
    this.keyStack = [];
    this.anchorMap = new Map();
  }

  onEvent(ev) {
    switch (ev.type) {
      case 'DocumentStart':
        break;
      case 'DocumentEnd':
        if (this.docStack.length === 0) {
          this.docs.push(Yaml.badValue());
        } else {
          this.docs.push(this.docStack.pop()[0]);
        }
        break;
      case 'SequenceStart':
        this.docStack.push([Yaml.array([]), ev.anchor]);
        break;
      case 'SequenceEnd': {
        const node = this.docStack.pop();
        this.insertNewNode(node);
        break;
      }
      case 'MappingStart':
        this.docStack.push([Yaml.hash(), ev.anchor]);
        this.keyStack.push(Yaml.badValue());
        break;
      case 'MappingEnd':
        this.keyStack.pop();
        this.insertNewNode(this.docStack.pop());
        break;
      case 'Scalar':
        this.insertNewNode([this.scalarNode(ev), ev.anchor]);
        break;
      case 'Alias': {
        const n = this.anchorMap.get(ev.id);
        this.insertNewNode([n === undefined ? Yaml.badValue() : n, 0]);
        break;
      }
      default:
        break;
    }
  }

  insertNewNode(node) {
    // valid anchor id starts from 1
    if (node[1] > 0) {
      this.anchorMap.set(node[1], node[0]);
    }
    if (this.docStack.length === 0) {
      this.docStack.push(node);
    } else {
      const parent = this.docStack[this.docStack.length - 1];
      if (parent[0].t === 'Array') {
        parent[0].v.push(node[0]);
      } else if (parent[0].t === 'Hash') {
        const curKey = this.keyStack[this.keyStack.length - 1];
        // current node is a key
        if (curKey.t === 'BadValue') {
          this.keyStack[this.keyStack.length - 1] = node[0];
        } else {
          // current node is a value
          const newKey = this.keyStack[this.keyStack.length - 1];
          this.keyStack[this.keyStack.length - 1] = Yaml.badValue();
          hashInsert(parent[0], newKey, node[0]);
        }
      } else {
        throw new Error('unreachable');
      }
    }
  }

  scalarNode(ev) {
    if (ev.style !== TScalarStyle.Plain) {
      return Yaml.string(ev.value);
    }
    if (ev.tag !== null && ev.tag.type === 'Tag' && ev.tag.handle === '!!') {
      const v = ev.value;
      switch (ev.tag.suffix) {
        case 'bool':
          // "true" or "false"
          if (v === 'true') {
            return Yaml.boolean(true);
          }
          if (v === 'false') {
            return Yaml.boolean(false);
          }
          return Yaml.badValue();
        case 'int': {
          const i = parseI64(v);
          return i === null ? Yaml.badValue() : Yaml.integer(i);
        }
        case 'float':
          return parseF64(v) === null ? Yaml.badValue() : Yaml.real(v);
        case 'null':
          if (v === '~' || v === 'null') {
            return Yaml.null();
          }
          return Yaml.badValue();
        default:
          return Yaml.string(v);
      }
    }
    if (ev.tag !== null) {
      return Yaml.string(ev.value);
    }
    return yamlFromStr(ev.value);
  }
}

// `YamlLoader::load_from_str`: parses all documents of a YAML stream.
export function loadFromStr(source) {
  const loader = new YamlLoader();
  const parser = new Parser(Array.from(source));
  parser.load(loader, true);
  return loader.docs;
}
