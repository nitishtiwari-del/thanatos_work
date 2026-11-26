/**
 * The `confy` entry point format module: TOML through the `toml` crate's
 * `to_string_pretty` and `from_str`.
 * @module toml
 */

import { kinds } from '../errors.js';
import { buildTree } from './value-tree.js';
import { serializeDocument } from './toml-writer.js';
import { parseDocument } from './toml-deser.js';

/**
 * The file extension of the format.
 * @type {string}
 */
export const EXTENSION = 'toml';

/**
 * The `ConfyError` kind of a decoding failure.
 * @type {string}
 */
export const badDataKind = kinds.BAD_TOML_DATA;

/**
 * The `ConfyError` message of a decoding failure.
 * @type {string}
 */
export const badDataMessage = 'Bad TOML data';

/**
 * The `ConfyError` kind of an encoding failure.
 * @type {string}
 */
export const serializeErrorKind = kinds.SERIALIZE_TOML_ERROR;

/**
 * The `ConfyError` message of an encoding failure.
 * @type {string}
 */
export const serializeErrorMessage = 'Failed to serialize configuration data into TOML';

/**
 * Encode a value as a TOML document.
 * @param {unknown} value - The value to encode.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @returns {string} The TOML text.
 */
export function serialize(value, schema) {
  return serializeDocument(buildTree(value, schema));
}

/**
 * Decode a TOML document into a value checked against the schema.
 * @param {string} text - The document to decode.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @returns {unknown} The decoded value.
 */
export function parse(text, schema) {
  return parseDocument(text, schema);
}
