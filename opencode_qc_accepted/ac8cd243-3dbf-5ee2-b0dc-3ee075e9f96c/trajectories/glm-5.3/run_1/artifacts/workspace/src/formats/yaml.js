/**
 * The `confy/yaml` entry point format module: YAML through the `serde_yaml`
 * crate's `to_string` and `from_str`.
 * @module yaml
 */

import { kinds } from '../errors.js';
import { displayError, parseDocument } from './yaml-de.js';
import { serializeDocument } from './yaml-ser.js';

/**
 * The file extension of the format.
 * @type {string}
 */
export const EXTENSION = 'yml';

/**
 * The `ConfyError` kind of a decoding failure.
 * @type {string}
 */
export const badDataKind = kinds.BAD_YAML_DATA;

/**
 * The `ConfyError` message of a decoding failure.
 * @type {string}
 */
export const badDataMessage = 'Bad YAML data';

/**
 * The `ConfyError` kind of an encoding failure.
 * @type {string}
 */
export const serializeErrorKind = kinds.SERIALIZE_YAML_ERROR;

/**
 * The `ConfyError` message of an encoding failure.
 * @type {string}
 */
export const serializeErrorMessage = 'Failed to serialize configuration data into YAML';

/**
 * Encode a value as a YAML document.
 * @param {unknown} value - The value to encode.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @returns {string} The YAML text.
 */
export function serialize(value, schema) {
  return serializeDocument(value, schema);
}

/**
 * Decode a YAML document into a value checked against the schema.
 * @param {string} text - The document to decode.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @returns {unknown} The decoded value.
 * @throws {Error} When the document does not decode; the message is the
 * crate's `Display` text, location included.
 */
export function parse(text, schema) {
  try {
    return parseDocument(text, schema);
  } catch (error) {
    throw new Error(displayError(/** @type {Error} */ (error)));
  }
}
