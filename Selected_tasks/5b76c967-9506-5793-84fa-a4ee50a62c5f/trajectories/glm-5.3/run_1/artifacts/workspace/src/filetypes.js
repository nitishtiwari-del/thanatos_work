// Port of src/filetypes.rs.

import { VividError } from './vivid_error.js';
import { ScanError } from './yaml/scanner.js';
import { hashEntries, isString, loadFromStr } from './yaml/yaml.js';

// A filetype database. `mapping` holds the entries in database order.
export class FileTypes {
  constructor(mapping) {
    this.mapping = mapping; // [{ filetype, category }]
  }

  // `FileTypes::from_string`. The original indexes `docs[0]` and panics on an
  // empty document set; that crash becomes an error.
  static fromString(contents) {
    const docs = loadYaml(contents);
    if (docs.length === 0) {
      throw new VividError('UnexpectedYamlType');
    }
    return FileTypes.getMapping(docs[0], []);
  }

  // `FileTypes::get_code`
  static getCode(filetype) {
    if (filetype.startsWith('$')) {
      return filetype.slice(1);
    }
    return `*${filetype}`;
  }

  // `FileTypes::get_mapping`
  static getMapping(value, category) {
    const mapping = [];

    if (value.t === 'Array') {
      for (const filetype of value.v) {
        if (!isString(filetype)) {
          throw new VividError('UnexpectedYamlType');
        }
        const code = FileTypes.getCode(filetype.s);
        if (mapping.some((e) => e.filetype === code)) {
          throw new VividError('DuplicateFileType', filetype.s);
        }
        mapping.push({ filetype: code, category: category.slice() });
      }
    } else if (value.t === 'Hash') {
      for (const { key, value: childValue } of hashEntries(value)) {
        const childCategory = category.slice();
        if (isString(key)) {
          childCategory.push(key.s);
        }
        const childMapping = FileTypes.getMapping(childValue, childCategory);
        for (const child of childMapping.mapping) {
          if (mapping.some((e) => e.filetype === child.filetype)) {
            throw new VividError('DuplicateFileType', child.filetype);
          }
        }
        for (const child of childMapping.mapping) {
          mapping.push(child);
        }
      }
    } else {
      throw new VividError('UnexpectedYamlType');
    }

    return new FileTypes(mapping);
  }
}

// Load the YAML documents, mapping parse errors to `VividError`.
function loadYaml(contents) {
  try {
    return loadFromStr(contents);
  } catch (err) {
    if (err instanceof ScanError) {
      throw new VividError('YamlParsingError', err.toString());
    }
    throw err;
  }
}
