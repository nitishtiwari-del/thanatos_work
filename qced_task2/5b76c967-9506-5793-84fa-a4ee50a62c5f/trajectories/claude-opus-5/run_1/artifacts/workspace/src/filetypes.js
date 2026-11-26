// The filetypes database (`src/filetypes.rs` of the original).

import { VividErrors } from './errors.js';
import { loadYamlDocuments } from './yaml-file.js';
import { YamlType } from './yaml/yaml.js';

/** `FileTypes::get_code()`: the `LS_COLORS` key of a database entry. */
function getCode(filetype) {
  return filetype.startsWith('$') ? filetype.slice(1) : `*${filetype}`;
}

function getMapping(value, category) {
  const mapping = new Map();

  if (value.type === YamlType.Array) {
    for (const filetype of value.value) {
      if (filetype.type !== YamlType.String) throw VividErrors.unexpectedYamlType();
      const code = getCode(filetype.value);
      if (mapping.has(code)) throw VividErrors.duplicateFileType(filetype.value);
      mapping.set(code, category);
    }
    return mapping;
  }

  if (value.type === YamlType.Hash) {
    for (const [key, child] of value.value.entries()) {
      const childCategory =
        key.type === YamlType.String ? [...category, key.value] : [...category];
      const childMapping = getMapping(child, childCategory);

      for (const filetype of childMapping.keys()) {
        if (mapping.has(filetype)) throw VividErrors.duplicateFileType(filetype);
      }
      for (const [filetype, entryCategory] of childMapping) {
        mapping.set(filetype, entryCategory);
      }
    }
    return mapping;
  }

  throw VividErrors.unexpectedYamlType();
}

export class FileTypes {
  constructor(mapping) {
    /** The `LS_COLORS` key of every entry, in database order, with its category. */
    this.mapping = mapping;
  }

  /** `FileTypes::from_string()`: the first document of a database file. */
  static fromString(contents) {
    const docs = loadYamlDocuments(contents);
    if (docs.length === 0) throw VividErrors.unexpectedYamlType();
    return new FileTypes(getMapping(docs[0], []));
  }
}
