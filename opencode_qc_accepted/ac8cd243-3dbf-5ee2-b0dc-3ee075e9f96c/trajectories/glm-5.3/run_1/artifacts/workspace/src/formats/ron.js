/**
 * The `confy/ron` entry point format module: RON through the `ron` crate's
 * `to_string_pretty` with `PrettyConfig::default` and `from_str`.
 * @module ron
 */

import { kinds } from '../errors.js';
import { serialize as serializeTree } from './ron-ser.js';
import { parse as parseText, RonError } from './ron-de.js';

/**
 * The file extension of the format.
 * @type {string}
 */
export const EXTENSION = 'ron';

/**
 * The `ConfyError` kind of a decoding failure.
 * @type {string}
 */
export const badDataKind = kinds.BAD_RON_DATA;

/**
 * The `ConfyError` message of a decoding failure.
 * @type {string}
 */
export const badDataMessage = 'Bad RON data';

/**
 * The `ConfyError` kind of an encoding failure.
 * @type {string}
 */
export const serializeErrorKind = kinds.SERIALIZE_RON_ERROR;

/**
 * The `ConfyError` message of an encoding failure.
 * @type {string}
 */
export const serializeErrorMessage = 'Failed to serialize configuration data into RON';

/**
 * Encode a value as a RON document.
 * @param {unknown} value - The value to encode.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @returns {string} The RON text.
 */
export function serialize(value, schema) {
  return serializeTree(value, schema);
}

/**
 * Decode a RON document into a value checked against the schema.
 * @param {string} text - The document to decode.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @returns {unknown} The decoded value.
 * @throws {Error} When the document does not decode; the message is the
 * crate's `Display` text, span included.
 */
export function parse(text, schema) {
  try {
    return parseText(text, schema);
  } catch (error) {
    if (error instanceof RonError) {
      // The crate's Display text carries the span the error reports.
      throw new Error(/** @type {string} */ (error.display));
    }
    throw error;
  }
}
