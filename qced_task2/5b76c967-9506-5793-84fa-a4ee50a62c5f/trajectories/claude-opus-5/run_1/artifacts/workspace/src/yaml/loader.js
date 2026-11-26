// Port of the yaml-rust 0.4.5 `YamlLoader` (src/yaml.rs).

import { EventType, Parser } from './parser.js';
import { TScalarStyle } from './scanner.js';
import {
  Hash,
  YAML_BAD_VALUE,
  YAML_NULL,
  YamlType,
  isYamlFloat,
  parseI64,
  yamlArray,
  yamlBoolean,
  yamlFromStr,
  yamlHash,
  yamlInteger,
  yamlReal,
  yamlString,
} from './yaml.js';

function taggedScalar(value, tag) {
  if (tag.handle !== '!!') return yamlString(value);
  switch (tag.suffix) {
    case 'bool':
      if (value === 'true') return yamlBoolean(true);
      if (value === 'false') return yamlBoolean(false);
      return YAML_BAD_VALUE;
    case 'int': {
      const parsed = parseI64(value);
      return parsed === null ? YAML_BAD_VALUE : yamlInteger(parsed);
    }
    case 'float':
      return isYamlFloat(value) ? yamlReal(value) : YAML_BAD_VALUE;
    case 'null':
      return value === '~' || value === 'null' ? YAML_NULL : YAML_BAD_VALUE;
    default:
      return yamlString(value);
  }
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
      case EventType.DocumentStart:
        break;
      case EventType.DocumentEnd:
        if (this.docStack.length === 0) this.docs.push(YAML_BAD_VALUE);
        else this.docs.push(this.docStack.pop().node);
        break;
      case EventType.SequenceStart:
        this.docStack.push({ node: yamlArray([]), anchorId: ev.anchorId });
        break;
      case EventType.SequenceEnd:
        this.insertNewNode(this.docStack.pop());
        break;
      case EventType.MappingStart:
        this.docStack.push({ node: yamlHash(new Hash()), anchorId: ev.anchorId });
        this.keyStack.push(YAML_BAD_VALUE);
        break;
      case EventType.MappingEnd:
        this.keyStack.pop();
        this.insertNewNode(this.docStack.pop());
        break;
      case EventType.Scalar: {
        let node;
        if (ev.style !== TScalarStyle.Plain) {
          node = yamlString(ev.value);
        } else if (ev.tag !== null && ev.tag !== undefined) {
          node = taggedScalar(ev.value, ev.tag);
        } else {
          node = yamlFromStr(ev.value);
        }
        this.insertNewNode({ node, anchorId: ev.anchorId });
        break;
      }
      case EventType.Alias: {
        const found = this.anchorMap.get(ev.anchorId);
        this.insertNewNode({ node: found === undefined ? YAML_BAD_VALUE : found, anchorId: 0 });
        break;
      }
      default:
        break;
    }
  }

  insertNewNode({ node, anchorId }) {
    if (anchorId > 0) this.anchorMap.set(anchorId, node);

    if (this.docStack.length === 0) {
      this.docStack.push({ node, anchorId });
      return;
    }

    const parent = this.docStack[this.docStack.length - 1].node;
    if (parent.type === YamlType.Array) {
      parent.value.push(node);
    } else if (parent.type === YamlType.Hash) {
      const currentKey = this.keyStack[this.keyStack.length - 1];
      if (currentKey.type === YamlType.BadValue) {
        this.keyStack[this.keyStack.length - 1] = node;
      } else {
        this.keyStack[this.keyStack.length - 1] = YAML_BAD_VALUE;
        parent.value.insert(currentKey, node);
      }
    }
  }
}

/**
 * `YamlLoader::load_from_str()`: all documents of a YAML stream.
 *
 * Throws a `ScanError` for input that is not valid YAML.
 */
export function loadFromString(source) {
  const loader = new YamlLoader();
  const parser = new Parser(source);
  parser.load((ev) => loader.onEvent(ev));
  return loader.docs;
}
