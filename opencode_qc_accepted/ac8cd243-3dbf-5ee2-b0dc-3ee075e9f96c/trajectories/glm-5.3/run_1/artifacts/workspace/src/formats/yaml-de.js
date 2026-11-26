/**
 * The deserializer of the `serde_yaml` crate: a schema-driven walk of the
 * events libyaml reports, checking values against the schema like serde.
 * @module yaml-de
 */

import { SCALAR_RANGES, compareUtf8, debugStr, displayF64, roundToF32 } from '../rust.js';
import { EVENT, Parser } from './yaml-parser.js';
import {
  digitsButNotNumber,
  isYamlNull,
  parseNegativeInt,
  parseUnsignedInt,
  parseYamlBool,
  parseYamlF64,
} from './yaml-ser.js';

/** The plain scalar style of libyaml. */
const PLAIN = 'PLAIN';

/** The literal scalar style of libyaml. */
const LITERAL = 'LITERAL';

/** The tags of YAML's scalar types. */
const TAG_NULL = 'tag:yaml.org,2002:null';
const TAG_BOOL = 'tag:yaml.org,2002:bool';
const TAG_INT = 'tag:yaml.org,2002:int';
const TAG_FLOAT = 'tag:yaml.org,2002:float';

/** The integer types serde reads as unsigned. */
const UNSIGNED = new Set(['u8', 'u16', 'u32', 'u64', 'usize']);

/**
 * The error of a failed decode, carrying what the crate reports.
 *
 * A libyaml error keeps the problem and marks libyaml reports; a message
 * error carries the message serde builds, and gains a mark and path as it
 * unwinds.
 */
export class YamlError extends Error {
  /**
   * Create the error.
   * @param {string} message - The message, without any location.
   * @param {{line: number, column: number} | null} mark - The mark, or null.
   * @param {string | null} path - The path, or null.
   * @param {{line: number, column: number} | null} contextMark - The context mark, or null.
   */
  constructor(message, mark, path, contextMark) {
    super(message);
    this.message = message;
    this.mark = mark;
    this.path = path;
    this.contextMark = contextMark;
    this.libyaml = false;
    this.context = null;
  }
}

/**
 * The error text the crate shows, with the location the crate reports.
 * @param {YamlError} error - The error to show.
 * @returns {string} The text.
 */
export function displayError(error) {
  if (!(error instanceof YamlError)) {
    return String(error.message ?? error);
  }
  if (error.libyaml) {
    let text = error.message;
    if (error.mark !== null && (error.mark.line !== 0 || error.mark.column !== 0)) {
      text += ` at line ${error.mark.line + 1} column ${error.mark.column + 1}`;
    }
    if (error.context !== null) {
      text += `, ${error.context}`;
      if (
        error.contextMark !== null &&
        (error.contextMark.line !== 0 || error.contextMark.column !== 0) &&
        (error.mark === null ||
          error.contextMark.line !== error.mark.line ||
          error.contextMark.column !== error.mark.column)
      ) {
        text += ` at line ${error.contextMark.line + 1} column ${error.contextMark.column + 1}`;
      }
    }
    return text;
  }
  let text = error.message;
  if (error.path !== null && error.path !== '.') {
    text = `${error.path}: ${text}`;
  }
  if (error.mark !== null && (error.mark.line !== 0 || error.mark.column !== 0)) {
    text += ` at line ${error.mark.line + 1} column ${error.mark.column + 1}`;
  }
  return text;
}

/**
 * One event of a document, with the mark it starts at.
 * @typedef {Object} Event
 * @property {string} type - The kind of the event.
 * @property {{index: number, line: number, column: number}} mark - The mark of the event.
 * @property {string} [value] - The text of a scalar.
 * @property {string} [style] - The style of a scalar.
 * @property {string | null} [tag] - The tag of a scalar or collection.
 */

/**
 * A document: its events, its aliases and its parse error, if any.
 */
class Document {
  /**
   * Create a document.
   */
  constructor() {
    /** @type {Event[]} */
    this.events = [];
    /** @type {YamlError | null} */
    this.error = null;
    /** @type {Map<number, number>} */
    this.aliases = new Map();
  }
}

/**
 * The loader of documents from a stream, like serde_yaml's loader.
 */
class Loader {
  /**
   * Create a loader.
   * @param {string} text - The stream text.
   */
  constructor(text) {
    this.parser = new Parser(text);
    this.documentCount = 0;
  }

  /**
   * The next document of the stream.
   * @returns {Document | null} The document, or null when the stream is over.
   */
  nextDocument() {
    if (this.parser === null) {
      return null;
    }
    const first = this.documentCount === 0;
    this.documentCount += 1;
    const document = new Document();
    const anchors = new Map();
    for (;;) {
      let event;
      try {
        event = this.parser.next();
      } catch (error) {
        document.error = libyamlError(/** @type {Error} */ (error));
        return document;
      }
      if (event.type === EVENT.STREAM_START || event.type === EVENT.DOCUMENT_START) {
        continue;
      }
      if (event.type === EVENT.STREAM_END) {
        this.parser = null;
        if (first) {
          if (document.events.length === 0) {
            document.events.push({ type: 'VOID', mark: event.mark });
          }
          return document;
        }
        return null;
      }
      if (event.type === EVENT.DOCUMENT_END) {
        return document;
      }
      if (event.type === EVENT.ALIAS) {
        const anchor = /** @type {string} */ (event.anchor);
        if (anchors.has(anchor)) {
          document.events.push({
            type: 'ALIAS',
            mark: event.mark,
            anchor: /** @type {number} */ (anchors.get(anchor)),
          });
        } else {
          document.error = variantError('unknown anchor', markOf(event));
          return document;
        }
        continue;
      }
      if (event.anchor) {
        const id = anchors.size;
        anchors.set(event.anchor, id);
        document.aliases.set(id, document.events.length);
      }
      document.events.push(event);
    }
  }
}

/**
 * Decode a YAML document into a value checked against a schema, like
 * `serde_yaml::from_str`.
 * @param {string} text - The document text.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @returns {unknown} The decoded value.
 * @throws {YamlError} When the document is invalid or does not match the
 * schema.
 */
export function parseDocument(text, schema) {
  const loader = new Loader(text);
  const document = loader.nextDocument();
  const de = new De(document, { value: 0 }, { value: 0 }, { kind: 'root' }, 128);
  const result = de.deserialize(schema);
  if (document.error !== null) {
    throw document.error;
  }
  if (loader.nextDocument() !== null) {
    throw variantError(
      'deserializing from YAML containing more than one document is not supported',
      null,
    );
  }
  return result;
}

/**
 * The walk of a document's events, playing serde's visitors against a schema.
 *
 * The position in the document and the alias count are shared by the walk and
 * its children, the way serde_yaml shares them.
 */
class De {
  /**
   * Create the walk.
   * @param {Document} document - The document to walk.
   * @param {{value: number}} posCell - The shared position in the events.
   * @param {{value: number}} jumpCell - The shared count of alias jumps.
   * @param {{kind: string, parent?: *, index?: number, key?: string}} path - The path of the value.
   * @param {number} remainingDepth - The recursion budget.
   */
  constructor(document, posCell, jumpCell, path, remainingDepth) {
    this.document = document;
    this.posCell = posCell;
    this.jumpCell = jumpCell;
    this.path = path;
    this.remainingDepth = remainingDepth;
  }

  /**
   * The position of the value being deserialized.
   * @returns {number} The position.
   */
  get pos() {
    return this.posCell.value;
  }

  /**
   * The next event, without taking it.
   * @returns {Event} The event.
   * @throws {YamlError} When the document is over.
   */
  peekEvent() {
    const event = this.document.events[this.posCell.value];
    if (event === undefined) {
      if (this.document.error !== null) {
        throw this.document.error;
      }
      throw variantError('EOF while parsing a value', null);
    }
    return event;
  }

  /**
   * The next event, taking it.
   * @returns {Event} The event.
   * @throws {YamlError} When the document is over.
   */
  nextEvent() {
    const event = this.peekEvent();
    this.posCell.value += 1;
    return event;
  }

  /**
   * Continue at an alias's target.
   * @param {Event} event - The alias event.
   * @returns {De} The walk of the target.
   * @throws {YamlError} When the aliases repeat too much.
   */
  jump(event) {
    this.jumpCell.value += 1;
    if (this.jumpCell.value > this.document.events.length * 100) {
      throw variantError('repetition limit exceeded', null);
    }
    const target = /** @type {number} */ (this.document.aliases.get(event.anchor));
    return new De(
      this.document,
      { value: target },
      this.jumpCell,
      { kind: 'alias', parent: this.path },
      this.remainingDepth,
    );
  }

  /**
   * Consume a value without checking it against a schema.
   * @returns {void}
   * @throws {YamlError} When the document is over.
   */
  ignoreAny() {
    let depth = 0;
    for (;;) {
      const event = this.nextEvent();
      if (event.type === EVENT.SEQUENCE_START || event.type === EVENT.MAPPING_START) {
        depth += 1;
      } else if (event.type === EVENT.SEQUENCE_END || event.type === EVENT.MAPPING_END) {
        if (depth === 0) {
          throw new Error('unexpected end of collection');
        }
        depth -= 1;
      }
      if (depth === 0) {
        return;
      }
    }
  }

  /**
   * Deserialize the next value against a schema.
   * @param {import('../schema.js').Schema} schema - The schema of the value.
   * @returns {unknown} The decoded value.
   * @throws {YamlError} When the value does not match the schema.
   */
  deserialize(schema) {
    const mark = markOf(this.peekEvent());
    try {
      return this.deserializeInner(schema);
    } catch (error) {
      throw this.fixMark(/** @type {YamlError} */ (error), mark);
    }
  }

  /**
   * Deserialize the next value against a schema, without locating errors.
   * @param {import('../schema.js').Schema} schema - The schema of the value.
   * @returns {unknown} The decoded value.
   * @throws {YamlError} When the value does not match the schema.
   */
  deserializeInner(schema) {
    if (schema.type === 'option') {
      return this.deserializeOption(schema);
    }
    const event = this.nextEvent();
    if (event.type === 'ALIAS') {
      const target = this.jump(event);
      const mark = markOf(target.peekEvent());
      try {
        return target.deserializeInner(schema);
      } catch (error) {
        throw target.fixMark(/** @type {YamlError} */ (error), mark);
      }
    }
    switch (schema.type) {
      case 'bool':
        return this.deserializeBool(event);
      case 'string':
        return this.deserializeStr(event);
      case 'f32':
      case 'f64':
        return this.deserializeF64(event, schema);
      case 'vec':
        return this.deserializeSeq(event, schema);
      case 'map':
      case 'struct':
        return this.deserializeMap(event, schema);
      default:
        return this.deserializeInteger(event, schema);
    }
  }

  /**
   * Deserialize a boolean.
   * @param {Event} event - The event.
   * @returns {unknown} The value.
   * @throws {YamlError} When the value is not a boolean.
   */
  deserializeBool(event) {
    if (event.type === EVENT.SCALAR && isPlainOrTaggedLiteral(TAG_BOOL, event)) {
      const boolean = parseYamlBool(/** @type {string} */ (event.value));
      if (boolean !== null) {
        return boolean;
      }
    }
    throw invalidType(event, 'a boolean');
  }

  /**
   * Deserialize a string.
   * @param {Event} event - The event.
   * @returns {unknown} The value.
   * @throws {YamlError} When the value is not a string.
   */
  deserializeStr(event) {
    if (event.type === EVENT.SCALAR) {
      return /** @type {string} */ (event.value);
    }
    throw invalidType(event, 'a string');
  }

  /**
   * Deserialize a float.
   * @param {Event} event - The event.
   * @param {import('../schema.js').Schema} schema - The schema of the float.
   * @returns {unknown} The value.
   * @throws {YamlError} When the value is not a float.
   */
  deserializeF64(event, schema) {
    if (event.type === EVENT.SCALAR && isPlainOrTaggedLiteral(TAG_FLOAT, event)) {
      const float = parseYamlF64(/** @type {string} */ (event.value));
      if (float !== null) {
        return schema.type === 'f32' ? roundToF32(float) : float;
      }
    }
    throw invalidType(event, 'f64');
  }

  /**
   * Deserialize an integer.
   * @param {Event} event - The event.
   * @param {import('../schema.js').Schema} schema - The schema of the integer.
   * @returns {unknown} The value.
   * @throws {YamlError} When the value is not the integer.
   */
  deserializeInteger(event, schema) {
    if (event.type === EVENT.SCALAR && isPlainOrTaggedLiteral(TAG_INT, event)) {
      const text = /** @type {string} */ (event.value);
      const int = UNSIGNED.has(schema.type)
        ? parseUnsignedInt(text, 'u64')
        : parseNegativeInt(text, 'i64');
      if (int !== null) {
        return checkInteger(/** @type {bigint} */ (int), schema);
      }
    }
    throw invalidType(event, schema.type);
  }

  /**
   * Deserialize an optional value.
   * @param {import('../schema.js').Schema} schema - The schema of the inner value.
   * @returns {unknown} The value.
   * @throws {YamlError} When the inner value does not match the schema.
   */
  deserializeOption(schema) {
    const event = this.peekEvent();
    if (event.type === 'ALIAS') {
      this.posCell.value += 1;
      const target = this.jump(event);
      const mark = markOf(target.peekEvent());
      try {
        return target.deserializeOption(schema);
      } catch (error) {
        throw target.fixMark(/** @type {YamlError} */ (error), mark);
      }
    }
    let isSome;
    if (event.type === EVENT.SCALAR) {
      if (event.style !== PLAIN) {
        isSome = true;
      } else if (event.tag !== null && event.tag !== undefined) {
        if (event.tag === TAG_NULL) {
          if (isYamlNull(/** @type {string} */ (event.value))) {
            isSome = false;
          } else {
            throw variantError(
              `invalid value: string ${debugStr(/** @type {string} */ (event.value))}, expected null`,
              null,
            );
          }
        } else {
          isSome = true;
        }
      } else {
        const value = /** @type {string} */ (event.value);
        isSome = value !== '' && !isYamlNull(value);
      }
    } else if (event.type === EVENT.SEQUENCE_START || event.type === EVENT.MAPPING_START) {
      isSome = true;
    } else if (event.type === 'VOID') {
      isSome = false;
    } else {
      throw new Error('unexpected end of collection');
    }
    if (isSome) {
      return this.deserializeInner(schema.inner);
    }
    this.posCell.value += 1;
    return null;
  }

  /**
   * Deserialize a sequence.
   * @param {Event} event - The event.
   * @param {import('../schema.js').Schema} schema - The schema of the elements.
   * @returns {unknown} The value.
   * @throws {YamlError} When the value is not a sequence.
   */
  deserializeSeq(event, schema) {
    if (event.type === EVENT.SEQUENCE_START) {
      const elements = this.visitSequence(schema, markOf(event));
      this.endSequence(elements.length);
      return elements;
    }
    if (isEmptyPlainScalar(event)) {
      return [];
    }
    throw invalidType(event, 'a sequence');
  }

  /**
   * Deserialize a mapping.
   * @param {Event} event - The event.
   * @param {import('../schema.js').Schema} schema - The schema of the struct or
   * of the map's values.
   * @returns {unknown} The value.
   * @throws {YamlError} When the value is not a mapping.
   */
  deserializeMap(event, schema) {
    if (event.type === EVENT.MAPPING_START) {
      const result = this.visitMapping(schema, markOf(event));
      this.endMapping(result.count);
      return result.value;
    }
    if (isEmptyPlainScalar(event)) {
      if (schema.type === 'map') {
        return {};
      }
      const values = {};
      const missing = missingField(schema, values);
      if (missing !== null) {
        throw messageError(missing, null);
      }
      return values;
    }
    throw invalidType(event, schema.type === 'map' ? 'a map' : `struct ${schema.name}`);
  }

  /**
   * Walk the elements of a sequence.
   * @param {import('../schema.js').Schema} schema - The schema of the elements.
   * @param {{line: number, column: number}} mark - The mark of the sequence.
   * @returns {unknown[]} The elements.
   * @throws {YamlError} When the nesting is too deep or an element does not
   * match the schema.
   */
  visitSequence(schema, mark) {
    this.checkDepth(mark);
    const elements = [];
    let index = 0;
    for (;;) {
      const event = this.peekEvent();
      if (event.type === EVENT.SEQUENCE_END || event.type === 'VOID') {
        break;
      }
      const child = new De(
        this.document,
        this.posCell,
        this.jumpCell,
        { kind: 'seq', parent: this.path, index },
        this.remainingDepth,
      );
      elements.push(child.deserialize(schema.inner));
      index += 1;
    }
    this.remainingDepth += 1;
    return elements;
  }

  /**
   * Walk the entries of a mapping.
   * @param {import('../schema.js').Schema} schema - The schema of the struct or
   * of the map's values.
   * @param {{line: number, column: number}} mark - The mark of the mapping.
   * @returns {{value: unknown, count: number}} The mapping and its entry count.
   * @throws {YamlError} When the nesting is too deep or an entry does not match
   * the schema.
   */
  visitMapping(schema, mark) {
    this.checkDepth(mark);
    /** @type {Map<string, unknown>} */
    const entries = new Map();
    /** @type {Object<string, unknown>} */
    const values = {};
    /** @type {Set<string>} */
    const seen = new Set();
    let count = 0;
    for (;;) {
      const event = this.peekEvent();
      if (event.type === EVENT.MAPPING_END || event.type === 'VOID') {
        break;
      }
      const key = this.nextKey(schema);
      count += 1;
      const child = new De(
        this.document,
        this.posCell,
        this.jumpCell,
        key === null
          ? { kind: 'unknown', parent: this.path }
          : { kind: 'map', parent: this.path, key },
        this.remainingDepth,
      );
      if (schema.type === 'map') {
        entries.set(/** @type {string} */ (key), child.deserialize(schema.inner));
      } else if (schema.type === 'struct') {
        if (key === null || !Object.prototype.hasOwnProperty.call(schema.fields, key)) {
          child.ignoreAny();
        } else if (seen.has(key)) {
          throw messageError(`duplicate field \`${key}\``, null);
        } else {
          seen.add(key);
          values[key] = child.deserialize(schema.fields[key]);
        }
      } else {
        child.ignoreAny();
      }
    }
    this.remainingDepth += 1;
    if (schema.type === 'map') {
      return { value: entriesToMap(entries), count };
    }
    const missing = missingField(schema, values);
    if (missing !== null) {
      throw messageError(missing, null);
    }
    return { value: values, count };
  }

  /**
   * Read the key of the next entry of a mapping.
   * @param {import('../schema.js').Schema} schema - The schema of the mapping.
   * @returns {string | null} The key, or null when it is not a string.
   * @throws {YamlError} When the key is not a string.
   */
  nextKey(schema) {
    const event = this.peekEvent();
    if (event.type === EVENT.SCALAR) {
      this.nextEvent();
      return /** @type {string} */ (event.value);
    }
    if (event.type === 'ALIAS') {
      this.nextEvent();
      const target = this.jump(event);
      const scalar = target.nextEvent();
      if (scalar.type !== EVENT.SCALAR) {
        const error = invalidType(
          scalar,
          schema.type === 'map' ? 'a string' : 'field identifier',
        );
        error.mark = markOf(scalar);
        error.path = displayPath(target.path);
        throw error;
      }
      return /** @type {string} */ (scalar.value);
    }
    this.nextEvent();
    throw invalidType(event, schema.type === 'map' ? 'a string' : 'field identifier');
  }

  /**
   * Consume the rest of a sequence, checking the count the visitor took.
   * @param {number} len - The number of elements taken.
   * @returns {void}
   * @throws {YamlError} When the visitor did not take everything.
   */
  endSequence(len) {
    let total = len;
    for (;;) {
      const event = this.peekEvent();
      if (event.type === EVENT.SEQUENCE_END || event.type === 'VOID') {
        break;
      }
      this.ignoreAny();
      total += 1;
    }
    this.nextEvent();
    if (total !== len) {
      throw messageError(
        `invalid length ${total}, expected ${
          len === 1 ? 'sequence of 1 element' : `sequence of ${len} elements`
        }`,
        null,
      );
    }
  }

  /**
   * Consume the rest of a mapping, checking the count the visitor took.
   * @param {number} len - The number of entries taken.
   * @returns {void}
   * @throws {YamlError} When the visitor did not take everything.
   */
  endMapping(len) {
    let total = len;
    for (;;) {
      const event = this.peekEvent();
      if (event.type === EVENT.MAPPING_END || event.type === 'VOID') {
        break;
      }
      this.ignoreAny();
      total += 1;
    }
    this.nextEvent();
    if (total !== len) {
      throw messageError(
        `invalid length ${total}, expected ${
          len === 1 ? 'map containing 1 entry' : `map containing ${len} entries`
        }`,
        null,
      );
    }
  }

  /**
   * Check the recursion limit before walking into a collection, reporting the
   * mark of the collection that is one too deep.
   * @param {{line: number, column: number}} mark - The mark of the collection.
   * @returns {void}
   * @throws {YamlError} When the nesting is too deep.
   */
  checkDepth(mark) {
    if (this.remainingDepth === 0) {
      throw variantError('recursion limit exceeded', mark);
    }
    this.remainingDepth -= 1;
  }

  /**
   * Give a message error its mark and path when it has none.
   * @param {YamlError} error - The error to fix.
   * @param {{line: number, column: number}} mark - The mark to give it.
   * @returns {YamlError} The error.
   */
  fixMark(error, mark) {
    if (!error.libyaml && !error.variant && error.mark === null) {
      error.mark = mark;
      error.path = displayPath(this.path);
    }
    return error;
  }
}

/**
 * The error text for a missing field, or null when all fields are present.
 * @param {import('../schema.js').Schema} schema - The schema of the struct.
 * @param {Object<string, unknown>} values - The fields that were read.
 * @returns {string | null} The error, or null.
 */
function missingField(schema, values) {
  for (const key of Object.keys(schema.fields)) {
    if (Object.prototype.hasOwnProperty.call(values, key)) {
      continue;
    }
    if (schema.fields[key].type === 'option') {
      values[key] = null;
      continue;
    }
    return `missing field \`${key}\``;
  }
  return null;
}

/**
 * Whether a scalar may be read as a typed value of the given tag.
 * @param {string} tag - The tag to allow.
 * @param {Event} event - The scalar event.
 * @returns {boolean} True when the scalar may be read.
 */
function isPlainOrTaggedLiteral(tag, event) {
  if (event.style === PLAIN) {
    return true;
  }
  return event.style === LITERAL && event.tag === tag;
}

/**
 * Whether an event is the empty plain scalar of a null value.
 * @param {Event} event - The event.
 * @returns {boolean} True when the event stands for no value.
 */
function isEmptyPlainScalar(event) {
  if (event.type === 'VOID') {
    return true;
  }
  return event.type === EVENT.SCALAR && event.style === PLAIN && event.value === '';
}

/**
 * The mark of an event.
 * @param {Event} event - The event.
 * @returns {{line: number, column: number}} The mark.
 */
function markOf(event) {
  return { line: event.mark.line, column: event.mark.column };
}

/**
 * Turn a libyaml failure into the error serde_yaml reports.
 * @param {Error} error - The scanner or parser error.
 * @returns {YamlError} The error.
 */
function libyamlError(error) {
  const yamlError = new YamlError(/** @type {string} */ (error.message), null, null, null);
  const problemMark = /** @type {*} */ (/** @type {*} */ (error).problemMark);
  const contextMark = /** @type {*} */ (/** @type {*} */ (error).contextMark);
  yamlError.libyaml = true;
  yamlError.mark = { line: problemMark.line, column: problemMark.column };
  yamlError.context = /** @type {string | null} */ (/** @type {*} */ (error).context);
  yamlError.contextMark = { line: contextMark.line, column: contextMark.column };
  return yamlError;
}

/**
 * Create a message error with no location.
 * @param {string} message - The message.
 * @param {{line: number, column: number} | null} mark - The mark, or null.
 * @returns {YamlError} The error.
 */
function messageError(message, mark) {
  return new YamlError(message, mark, null, null);
}

/**
 * Create an error of a variant the crate reports without a location, which
 * the walk must not give one.
 * @param {string} message - The message.
 * @param {{line: number, column: number} | null} mark - The mark, or null.
 * @returns {YamlError} The error.
 */
function variantError(message, mark) {
  const error = messageError(message, mark);
  error.variant = true;
  return error;
}

/**
 * The display of the path of the current value, like serde_yaml's `Path`.
 * @param {{kind: string, parent?: *, index?: number, key?: string}} path - The path.
 * @returns {string} The display.
 */
function displayPath(path) {
  switch (path.kind) {
    case 'root':
      return '.';
    case 'seq':
      return `${displayPath(path.parent)}[${path.index}]`;
    case 'map':
      return `${parentPrefix(path.parent)}${path.key}`;
    case 'unknown':
      return `${parentPrefix(path.parent)}?`;
    default:
      return displayPath(path.parent);
  }
}

/**
 * The display of a path, with a dot when it is not the root.
 * @param {{kind: string}} path - The path.
 * @returns {string} The display.
 */
function parentPrefix(path) {
  if (path.kind === 'root') {
    return '';
  }
  return `${displayPath(path)}.`;
}

/**
 * Check an integer against its schema's range.
 * @param {bigint} int - The integer.
 * @param {import('../schema.js').Schema} schema - The schema.
 * @returns {number | bigint} The integer as a number when it is safe.
 * @throws {YamlError} When the integer is out of range.
 */
function checkInteger(int, schema) {
  const [min, max] = SCALAR_RANGES[schema.type];
  if (int < min || int > max) {
    throw messageError(`invalid value: integer \`${int}\`, expected ${schema.type}`, null);
  }
  return toJsInteger(int);
}

/**
 * Turn a decoded integer into the number or BigInt the library reports.
 * @param {bigint} int - The integer.
 * @returns {number | bigint} The integer.
 */
function toJsInteger(int) {
  if (int >= -(2n ** 53n - 1n) && int <= 2n ** 53n - 1n) {
    return Number(int);
  }
  return int;
}

/**
 * The error for a value that does not match the expected type, describing the
 * value the way serde does.
 * @param {Event} event - The event.
 * @param {string} expected - The expected type.
 * @returns {YamlError} The error.
 */
function invalidType(event, expected) {
  if (event.type === EVENT.SCALAR) {
    return describeScalar(event, expected);
  }
  if (event.type === EVENT.SEQUENCE_START) {
    return messageError(`invalid type: sequence, expected ${expected}`, null);
  }
  if (event.type === EVENT.MAPPING_START) {
    return messageError(`invalid type: map, expected ${expected}`, null);
  }
  return messageError(`invalid type: unit value, expected ${expected}`, null);
}

/**
 * Describe a scalar the way serde does for an invalid type error.
 * @param {Event} event - The scalar event.
 * @param {string} expected - The expected type.
 * @returns {YamlError} The error.
 */
function describeScalar(event, expected) {
  const value = /** @type {string} */ (event.value);
  const tag = event.tag === undefined ? null : event.tag;
  if (tag !== null) {
    if (tag === TAG_BOOL) {
      const boolean = parseYamlBool(value);
      if (boolean === null) {
        return messageError(`invalid value: string ${debugStr(value)}, expected a boolean`, null);
      }
      return messageError(`invalid type: boolean \`${boolean}\`, expected ${expected}`, null);
    }
    if (tag === TAG_INT) {
      const int = parseScalarInteger(value);
      if (int === null) {
        return messageError(`invalid value: string ${debugStr(value)}, expected an integer`, null);
      }
      return messageError(`invalid type: integer \`${int}\`, expected ${expected}`, null);
    }
    if (tag === TAG_FLOAT) {
      const float = parseYamlF64(value);
      if (float === null) {
        return messageError(`invalid value: string ${debugStr(value)}, expected a float`, null);
      }
      return messageError(
        `invalid type: floating point \`${withDecimalPoint(float)}\`, expected ${expected}`,
        null,
      );
    }
    if (tag === TAG_NULL) {
      if (isYamlNull(value)) {
        return messageError(`invalid type: unit value, expected ${expected}`, null);
      }
      return messageError(`invalid value: string ${debugStr(value)}, expected null`, null);
    }
    if (tag.startsWith('!') && event.style === PLAIN) {
      return describeUntagged(value, expected);
    }
  } else if (event.style === PLAIN) {
    return describeUntagged(value, expected);
  }
  return messageError(`invalid type: string ${debugStr(value)}, expected ${expected}`, null);
}

/**
 * Describe an untagged plain scalar the way serde does, for an invalid type
 * error.
 * @param {string} value - The text of the scalar.
 * @param {string} expected - The expected type.
 * @returns {YamlError} The error.
 */
function describeUntagged(value, expected) {
  if (value === '' || isYamlNull(value)) {
    return messageError(`invalid type: unit value, expected ${expected}`, null);
  }
  const boolean = parseYamlBool(value);
  if (boolean !== null) {
    return messageError(`invalid type: boolean \`${boolean}\`, expected ${expected}`, null);
  }
  const int = parseScalarInteger(value);
  if (int !== null) {
    return messageError(`invalid type: integer \`${int}\`, expected ${expected}`, null);
  }
  if (!digitsButNotNumber(value)) {
    const float = parseYamlF64(value);
    if (float !== null) {
      return messageError(
        `invalid type: floating point \`${withDecimalPoint(float)}\`, expected ${expected}`,
        null,
      );
    }
  }
  return messageError(`invalid type: string ${debugStr(value)}, expected ${expected}`, null);
}

/**
 * The display of a float as serde shows it in an error, which always carries a
 * decimal point.
 * @param {number} float - The float.
 * @returns {string} The display.
 */
function withDecimalPoint(float) {
  const text = displayF64(float);
  if (Number.isFinite(float) && !text.includes('.')) {
    return `${text}.0`;
  }
  return text;
}

/**
 * Parse a scalar as any integer serde_yaml recognises.
 * @param {string} value - The scalar.
 * @returns {bigint | null} The integer, or null.
 */
function parseScalarInteger(value) {
  return (
    parseUnsignedInt(value, 'u64') ??
    parseNegativeInt(value, 'i64') ??
    parseUnsignedInt(value, 'u128') ??
    parseNegativeInt(value, 'i128')
  );
}

/**
 * Turn a map's entries into a plain object with its keys in byte order.
 * @param {Map<string, unknown>} entries - The entries.
 * @returns {Object} The object.
 */
function entriesToMap(entries) {
  const value = {};
  const keys = [...entries.keys()].sort(compareUtf8);
  for (const key of keys) {
    value[key] = /** @type {unknown} */ (entries.get(key));
  }
  return value;
}
