// Port of src/filetypes.rs: the mapping from a file type code to its category.
//
// The mapping keeps the order of the database document, which decides which duplicate is
// reported, which entry without a style is reported, and the order of `preview` within a category.

import { couldNotLoadDatabaseFrom, duplicateFileType, unexpectedYamlType } from './errors.js';
import { readToString, toStringLossy } from './os.js';
import { KIND, loadYaml } from './yaml.js';

export const EMBEDDED_DATABASE_NAME = 'embedded defaults';

// `FileTypes::get_code`.
function fileTypeCode(fileType) {
  return fileType.startsWith('$') ? fileType.slice(1) : `*${fileType}`;
}

// `FileTypes::get_mapping`.
function getMapping(value, category) {
  const mapping = new Map();

  if (value.kind === KIND.array) {
    for (const item of value.value) {
      if (item.kind !== KIND.string) {
        throw unexpectedYamlType();
      }
      const code = fileTypeCode(item.value);
      if (mapping.has(code)) {
        throw duplicateFileType(item.value);
      }
      mapping.set(code, [...category]);
    }
    return mapping;
  }

  if (value.kind === KIND.hash) {
    for (const [key, child] of value.value.pairs()) {
      const childCategory = [...category];
      if (key.kind === KIND.string) {
        childCategory.push(key.value);
      }
      const childMapping = getMapping(child, childCategory);

      for (const code of childMapping.keys()) {
        if (mapping.has(code)) {
          throw duplicateFileType(code);
        }
      }
      for (const [code, childCategoryOfCode] of childMapping) {
        mapping.set(code, childCategoryOfCode);
      }
    }
    return mapping;
  }

  throw unexpectedYamlType();
}

// `FileTypes::from_string`.  Without a document the Rust version indexed an empty list.
export function fileTypesFromString(contents) {
  const documents = loadYaml(contents);
  if (documents.length === 0) {
    throw unexpectedYamlType();
  }
  return getMapping(documents[0], []);
}

// `FileTypes::from_path`: every failure to read the file is reported as the path.
export function fileTypesFromPath(path) {
  const { value, error } = readToString(path);
  if (error !== null) {
    throw couldNotLoadDatabaseFrom(toStringLossy(path));
  }
  return fileTypesFromString(value);
}
