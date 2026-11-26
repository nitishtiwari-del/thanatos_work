// The YAML reader shared by the filetypes database and the themes.

import { VividErrors } from './errors.js';
import { loadFromString } from './yaml/loader.js';
import { ScanError } from './yaml/scanner.js';

/** The documents of a YAML text, with scanner and parser errors reported. */
export function loadYamlDocuments(contents) {
  try {
    return loadFromString(contents);
  } catch (error) {
    if (error instanceof ScanError) throw VividErrors.yamlParsing(error);
    throw error;
  }
}
