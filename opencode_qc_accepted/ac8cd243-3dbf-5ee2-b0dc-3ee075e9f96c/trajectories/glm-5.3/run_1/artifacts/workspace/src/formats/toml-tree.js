/**
 * The TOML value tree, a port of the `toml` crate's `de::parser` document
 * builder.
 *
 * The events the parser produced are folded into a tree of tables, arrays and
 * scalars, with the dotted key and table extension rules of the `toml` crate.
 * @module toml-tree
 */

import { compareUtf8 as compareUtf8Bytes } from '../rust.js';
import { EventKind, LIMIT, parseError } from './toml-parse.js';
import { decodeKey, decodeScalar } from './toml-decode.js';
import { parseDatetime } from './toml-datetime.js';

/** @typedef {{kind: string, encoding: string, start: number, end: number}} Event */
/** @typedef {{report: (error: Object) => void}} ErrorSink */

/**
 * A table of a TOML document.
 *
 * The entries are kept in the order the `toml` crate iterates them: sorted by
 * the UTF-8 bytes of their keys.
 */
export class DeTable {
  constructor() {
    /** @type {Map<string, {span: {start: number, end: number}, value: DeValue}>} The entries by key. */
    this.entries = new Map();
    /** @type {boolean} Whether the table was created by a super table. */
    this.implicit = false;
    /** @type {boolean} Whether the table was created by a dotted key. */
    this.dotted = false;
    /** @type {boolean} Whether the table was written inline. */
    this.inline = false;
  }

  /**
   * The entries in the order the `toml` crate iterates them.
   * @returns {[string, {span: {start: number, end: number}, value: DeValue}][]} The entries.
   */
  sortedEntries() {
    return [...this.entries.entries()].sort(([a], [b]) => compareUtf8Bytes(a, b));
  }
}

/**
 * Build a value tree from the events of a document.
 * @param {Event[]} events - The events.
 * @param {Uint8Array} bytes - The input the events point into.
 * @param {ErrorSink} errors - The error sink.
 * @returns {DeTable} The root table.
 */
export function buildDocument(events, bytes, errors) {
  const input = new EventInput(events);
  const state = new DocumentState();
  for (;;) {
    const event = input.next();
    if (event === null) {
      break;
    }
    switch (event.kind) {
      case EventKind.InlineTableOpen:
      case EventKind.InlineTableClose:
      case EventKind.ArrayOpen:
      case EventKind.ArrayClose:
      case EventKind.Scalar:
      case EventKind.ValueSep:
      case EventKind.Error:
      case EventKind.KeySep:
      case EventKind.KeyValSep:
      case EventKind.StdTableClose:
      case EventKind.ArrayTableClose:
        continue;
      case EventKind.StdTableOpen:
      case EventKind.ArrayTableOpen: {
        state.finishTable(errors);
        const header = onTable(event, input, bytes, errors);
        state.startTable(header, errors);
        break;
      }
      case EventKind.SimpleKey: {
        const { path, key } = onKey(event, input, bytes, errors);
        if (key === null) {
          return state.finishTable(errors);
        }
        let keyvalEvent = input.next();
        if (keyvalEvent === null) {
          return state.finishTable(errors);
        }
        if (keyvalEvent.kind === EventKind.Whitespace) {
          keyvalEvent = input.next();
          if (keyvalEvent === null) {
            return state.finishTable(errors);
          }
        }
        if (keyvalEvent.kind !== EventKind.KeyValSep) {
          break;
        }
        if (input.first() !== null && input.first().kind === EventKind.Whitespace) {
          input.next();
        }
        const value = nextValue(input, bytes, errors);
        state.captureKeyValue(path, key, value, errors);
        break;
      }
      default:
        state.captureTrailing(event);
        break;
    }
  }
  return state.finishTable(errors);
}

/**
 * The stream of events with the lookahead the builder needs.
 */
class EventInput {
  /**
   * Create an event input.
   * @param {Event[]} events - The events.
   */
  constructor(events) {
    this.events = events;
    this.index = 0;
  }

  /**
   * The next event, or null at the end.
   * @returns {Event | null} The event.
   */
  next() {
    if (this.index >= this.events.length) {
      return null;
    }
    return this.events[this.index++];
  }

  /**
   * The next event without consuming it.
   * @param {number} offset - The offset to look at.
   * @returns {Event | null} The event.
   */
  first(offset = 0) {
    const index = this.index + offset;
    if (index >= this.events.length) {
      return null;
    }
    return this.events[index];
  }
}

/**
 * The header of a table.
 */
class TableHeader {
  /**
   * Create a table header.
   * @param {{key: string, span: {start: number, end: number}}[]} path - The path of the table.
   * @param {{key: string, span: {start: number, end: number}} | null} key - The key of the table.
   * @param {{start: number, end: number}} span - The span of the header.
   * @param {boolean} isArray - Whether the table is an array table.
   */
  constructor(path, key, span, isArray) {
    this.path = path;
    this.key = key;
    this.span = span;
    this.isArray = isArray;
  }
}

/**
 * The state of the document builder.
 */
class DocumentState {
  constructor() {
    /** @type {DeTable} The root table. */
    this.root = new DeTable();
    /** @type {DeTable} The table being filled. */
    this.currentTable = new DeTable();
    /** @type {TableHeader | null} The header of the current table. */
    this.currentHeader = null;
  }

  /**
   * Ignore a trailing event.
   * @param {Event} _event - The event.
   * @returns {void}
   */
  captureTrailing(_event) {}

  /**
   * Store a key-value pair of the current table.
   * @param {{key: string, span: {start: number, end: number}}[]} path - The dotted key path.
   * @param {{key: string, span: {start: number, end: number}}} key - The key.
   * @param {DeValue} value - The value.
   * @param {ErrorSink} errors - The error sink.
   * @returns {void}
   */
  captureKeyValue(path, key, value, errors) {
    const dotted = path.length > 0;
    const parentTable = descendPath(this.currentTable, path, dotted, errors);
    if (parentTable === null) {
      return;
    }
    const mixedTableTypes = dotted && !parentTable.implicit;
    if (mixedTableTypes) {
      errors.report(parseError('duplicate key').withUnexpected(key.span.start, key.span.end));
      return;
    }
    const existing = parentTable.entries.get(key.key);
    if (existing === undefined) {
      parentTable.entries.set(key.key, { span: key.span, value });
    } else {
      errors.report(
        parseError('duplicate key')
          .withUnexpected(key.span.start, key.span.end)
          .withContext(existing.span.start, existing.span.end),
      );
    }
  }

  /**
   * Move the current table into the document.
   * @param {ErrorSink} errors - The error sink.
   * @returns {DeTable} The root table.
   */
  finishTable(errors) {
    const previousTable = this.currentTable;
    this.currentTable = new DeTable();
    const header = this.currentHeader;
    this.currentHeader = null;
    if (header === null) {
      this.root = previousTable;
      return this.root;
    }
    const key = header.key;
    if (key === null) {
      return this.root;
    }
    const previous = { kind: 'Table', table: previousTable, span: header.span };
    const parentTable = descendPath(this.root, header.path, false, errors);
    if (parentTable === null) {
      return this.root;
    }
    if (header.isArray) {
      let entry = parentTable.entries.get(key.key);
      if (entry === undefined) {
        entry = {
          span: key.span,
          value: { kind: 'Array', items: [], arrayOfTables: true, span: header.span },
        };
        parentTable.entries.set(key.key, entry);
      }
      if (entry.value.kind !== 'Array' || !entry.value.arrayOfTables) {
        errors.report(
          parseError('duplicate key')
            .withUnexpected(key.span.start, key.span.end)
            .withContext(entry.span.start, entry.span.end),
        );
        return this.root;
      }
      entry.value.items.push(previous);
    } else {
      parentTable.entries.set(key.key, { span: key.span, value: previous });
    }
    return this.root;
  }

  /**
   * Begin a new table.
   * @param {TableHeader} header - The header of the table.
   * @param {ErrorSink} errors - The error sink.
   * @returns {void}
   */
  startTable(header, errors) {
    if (!header.isArray) {
      const parentTable = descendPath(this.root, header.path, false, errors);
      if (parentTable !== null && header.key !== null) {
        const existing = parentTable.entries.get(header.key.key);
        if (existing !== undefined) {
          const old = existing.value;
          if (old.kind === 'Table' && old.table.implicit && !old.table.dotted) {
            this.currentTable = old.table;
          } else {
            errors.report(
              parseError('duplicate key')
                .withUnexpected(header.key.span.start, header.key.span.end)
                .withContext(existing.span.start, existing.span.end),
            );
            if (old.kind === 'Table') {
              this.currentTable = old.table;
            }
          }
        }
      }
    }
    this.currentTable.implicit = false;
    this.currentTable.dotted = false;
    this.currentHeader = header;
  }
}

/**
 * Read the header of a table.
 * @param {Event} openEvent - The opening event.
 * @param {EventInput} input - The remaining events.
 * @param {Uint8Array} bytes - The input the events point into.
 * @param {ErrorSink} errors - The error sink.
 * @returns {TableHeader} The header.
 */
function onTable(openEvent, input, bytes, errors) {
  const isArray = openEvent.kind === EventKind.ArrayTableOpen;
  let currentPath = [];
  let currentKey = null;
  let spanStart = openEvent.start;
  let spanEnd = openEvent.end;
  for (;;) {
    const event = input.next();
    if (event === null) {
      break;
    }
    switch (event.kind) {
      case EventKind.ArrayTableClose:
      case EventKind.StdTableClose:
        spanEnd = event.end;
        return new TableHeader(currentPath, currentKey, { start: spanStart, end: spanEnd }, isArray);
      case EventKind.SimpleKey: {
        const { path, key } = onKey(event, input, bytes, errors);
        currentPath = path;
        currentKey = key;
        break;
      }
      default:
        break;
    }
  }
  return new TableHeader(currentPath, currentKey, { start: spanStart, end: spanEnd }, isArray);
}

/**
 * Read a possibly dotted key.
 * @param {Event} keyEvent - The key event.
 * @param {EventInput} input - The remaining events.
 * @param {Uint8Array} bytes - The input the events point into.
 * @param {ErrorSink} errors - The error sink.
 * @returns {{path: {key: string, span: {start: number, end: number}}[], key: {key: string, span: {start: number, end: number}} | null}} The key path and the key.
 */
function onKey(keyEvent, input, bytes, errors) {
  /** @type {{key: string, span: {start: number, end: number}}[]} */
  const resultPath = [];
  let resultKey = null;
  let currentKey = keyEvent;
  if (moreKey(input)) {
    for (;;) {
      const event = input.next();
      if (event === null) {
        break;
      }
      if (event.kind === EventKind.SimpleKey) {
        currentKey = event;
        if (!moreKey(input)) {
          break;
        }
      } else if (event.kind === EventKind.KeySep) {
        const previous = closeKey(currentKey, bytes, errors);
        currentKey = null;
        if (previous !== null) {
          if (resultKey !== null) {
            resultPath.push(resultKey);
          }
          resultKey = previous;
        }
      }
    }
  }
  const last = closeKey(currentKey, bytes, errors);
  currentKey = null;
  if (last !== null) {
    if (resultKey !== null) {
      resultPath.push(resultKey);
    }
    resultKey = last;
  }
  if (LIMIT <= resultPath.length) {
    errors.report(parseError('recursion limit'));
    return { path: [], key: null };
  }
  return { path: resultPath, key: resultKey };
}

/**
 * Decode a key event, closing it into the path.
 * @param {Event | null} currentKey - The key event, or null when the key was
 * already closed.
 * @param {EventInput} input - The remaining events.
 * @param {Uint8Array} bytes - The input the events point into.
 * @param {ErrorSink} errors - The error sink.
 * @returns {{key: string, span: {start: number, end: number}} | null} The decoded key.
 */
function closeKey(currentKey, bytes, errors) {
  if (currentKey === null) {
    return null;
  }
  const key = decodeKey(bytes, currentKey.start, currentKey.end, currentKey.encoding, errors);
  return { key, span: { start: currentKey.start, end: currentKey.end } };
}

/**
 * Whether another dotted key part follows.
 * @param {EventInput} input - The remaining events.
 * @returns {boolean} True when a key separator follows.
 */
function moreKey(input) {
  const first = input.first();
  const second = input.first(1);
  if (first !== null && first.kind === EventKind.KeySep) {
    return true;
  }
  return first !== null && first.kind === EventKind.Whitespace && second !== null && second.kind === EventKind.KeySep;
}

/**
 * Walk a dotted key path down a table, creating the missing tables.
 * @param {DeTable} table - The table to walk from.
 * @param {{key: string, span: {start: number, end: number}}[]} path - The path to walk.
 * @param {boolean} dotted - Whether the path comes from a dotted key.
 * @param {ErrorSink} errors - The error sink.
 * @returns {DeTable | null} The table the path leads to.
 */
function descendPath(table, path, dotted, errors) {
  let current = table;
  for (const key of path) {
    const existing = current.entries.get(key.key);
    if (existing === undefined) {
      const newTable = new DeTable();
      newTable.implicit = true;
      newTable.dotted = dotted;
      const value = { kind: 'Table', table: newTable, span: key.span };
      current.entries.set(key.key, { span: key.span, value });
      current = newTable;
      continue;
    }
    const old = existing.value;
    if (old.kind === 'Array') {
      if (!old.arrayOfTables) {
        errors.report(
          parseError('cannot extend value of type array with a dotted key')
            .withUnexpected(key.span.start, key.span.end)
            .withContext(existing.span.start, existing.span.end),
        );
        return null;
      }
      const lastChild = old.items[old.items.length - 1];
      if (lastChild === undefined || lastChild.kind !== 'Table') {
        errors.report(
          parseError(`cannot extend value of type ${deValueKind(lastChild)} with a dotted key`)
            .withUnexpected(key.span.start, key.span.end)
            .withContext(existing.span.start, existing.span.end),
        );
        return null;
      }
      current = lastChild.table;
      continue;
    }
    if (old.kind === 'Table') {
      if (old.table.inline) {
        errors.report(
          parseError('cannot extend value of type inline table with a dotted key').withUnexpected(
            key.span.start,
            key.span.end,
          ),
        );
        return null;
      }
      if (dotted && old.table.implicit) {
        old.table.dotted = true;
      }
      const mixedTableTypes = dotted && !old.table.implicit;
      if (mixedTableTypes) {
        errors.report(parseError('duplicate key').withUnexpected(key.span.start, key.span.end));
        return null;
      }
      current = old.table;
      continue;
    }
    errors.report(
      parseError(`cannot extend value of type ${deValueKind(old)} with a dotted key`)
        .withUnexpected(key.span.start, key.span.end)
        .withContext(existing.span.start, existing.span.end),
    );
    return null;
  }
  return current;
}

/**
 * The type name of a value, as the `toml` crate reports it.
 * @param {DeValue} value - The value.
 * @returns {string} The type name.
 */
function deValueKind(value) {
  switch (value.kind) {
    case 'String':
      return 'string';
    case 'Integer':
      return 'integer';
    case 'Float':
      return 'float';
    case 'Boolean':
      return 'boolean';
    case 'Datetime':
      return 'datetime';
    case 'Array':
      return 'array';
    default:
      return 'table';
  }
}

/**
 * Read a value whose opening event has been consumed.
 * @param {Event} event - The opening event of the value.
 * @param {EventInput} input - The remaining events.
 * @param {Uint8Array} bytes - The input the events point into.
 * @param {ErrorSink} errors - The error sink.
 * @returns {DeValue} The value.
 */
function readValue(event, input, bytes, errors) {
  switch (event.kind) {
    case EventKind.InlineTableOpen:
      return onInlineTable(event, input, bytes, errors);
    case EventKind.ArrayOpen:
      return onArray(event, input, bytes, errors);
    case EventKind.Scalar:
      return onScalar(event, bytes, errors);
    default:
      return { kind: 'Integer', text: '0', radix: 10, span: { start: 0, end: 0 } };
  }
}

/**
 * Read the next value from the events.
 * @param {EventInput} input - The remaining events.
 * @param {Uint8Array} bytes - The input the events point into.
 * @param {ErrorSink} errors - The error sink.
 * @returns {DeValue} The value.
 */
function nextValue(input, bytes, errors) {
  const event = input.next();
  if (event === null) {
    return { kind: 'Integer', text: '0', radix: 10, span: { start: 0, end: 0 } };
  }
  return readValue(event, input, bytes, errors);
}

/**
 * Read an array value.
 * @param {Event} openEvent - The opening event.
 * @param {EventInput} input - The remaining events.
 * @param {Uint8Array} bytes - The input the events point into.
 * @param {ErrorSink} errors - The error sink.
 * @returns {DeValue} The value.
 */
function onArray(openEvent, input, bytes, errors) {
  const items = [];
  let closeSpan = { start: openEvent.start, end: openEvent.end };
  let currentValue = null;
  for (;;) {
    const event = input.next();
    if (event === null) {
      break;
    }
    closeSpan = { start: event.start, end: event.end };
    switch (event.kind) {
      case EventKind.StdTableOpen:
      case EventKind.ArrayTableOpen:
      case EventKind.InlineTableClose:
      case EventKind.SimpleKey:
      case EventKind.KeySep:
      case EventKind.KeyValSep:
      case EventKind.StdTableClose:
      case EventKind.ArrayTableClose:
        return {
          kind: 'Array',
          items,
          arrayOfTables: false,
          span: { start: openEvent.start, end: closeSpan.end },
        };
      case EventKind.Error:
        continue;
      case EventKind.InlineTableOpen:
      case EventKind.ArrayOpen:
      case EventKind.Scalar:
        currentValue = readValue(event, input, bytes, errors);
        break;
      case EventKind.ValueSep:
        if (currentValue !== null) {
          items.push(currentValue);
          currentValue = null;
        }
        break;
      case EventKind.ArrayClose:
        if (currentValue !== null) {
          items.push(currentValue);
          currentValue = null;
        }
        return {
          kind: 'Array',
          items,
          arrayOfTables: false,
          span: { start: openEvent.start, end: event.end },
        };
      default:
        break;
    }
  }
  return { kind: 'Array', items, arrayOfTables: false, span: { start: openEvent.start, end: closeSpan.end } };
}

/**
 * Read an inline table value.
 * @param {Event} openEvent - The opening event.
 * @param {EventInput} input - The remaining events.
 * @param {Uint8Array} bytes - The input the events point into.
 * @param {ErrorSink} errors - The error sink.
 * @returns {DeValue} The value.
 */
function onInlineTable(openEvent, input, bytes, errors) {
  const result = new DeTable();
  result.inline = true;
  let closeSpan = { start: openEvent.start, end: openEvent.end };
  let currentKey = null;
  let currentValue = null;
  for (;;) {
    const event = input.next();
    if (event === null) {
      break;
    }
    closeSpan = { start: event.start, end: event.end };
    switch (event.kind) {
      case EventKind.StdTableOpen:
      case EventKind.ArrayTableOpen:
      case EventKind.StdTableClose:
      case EventKind.ArrayClose:
      case EventKind.ArrayTableClose:
      case EventKind.KeySep:
        return { kind: 'Table', table: result, span: { start: openEvent.start, end: closeSpan.end } };
      case EventKind.Error:
        continue;
      case EventKind.SimpleKey: {
        const { path, key } = onKey(event, input, bytes, errors);
        if (key !== null) {
          currentKey = { path, key };
        }
        break;
      }
      case EventKind.KeyValSep:
        break;
      case EventKind.InlineTableOpen:
      case EventKind.ArrayOpen:
      case EventKind.Scalar:
        currentValue = readValue(event, input, bytes, errors);
        break;
      case EventKind.ValueSep:
      case EventKind.InlineTableClose: {
        const pairKey = currentKey;
        const pairValue = currentValue;
        currentKey = null;
        currentValue = null;
        if (pairKey !== null && pairValue !== null) {
          const { path, key } = pairKey;
          const table = descendInlinePath(result, path, errors);
          if (table !== null) {
            const mixedTableTypes = table.dotted === (path.length === 0);
            if (mixedTableTypes) {
              errors.report(parseError('duplicate key').withUnexpected(key.span.start, key.span.end));
            } else {
              const existing = table.entries.get(key.key);
              if (existing === undefined) {
                table.entries.set(key.key, { span: key.span, value: pairValue });
              } else {
                errors.report(
                  parseError('duplicate key')
                    .withUnexpected(key.span.start, key.span.end)
                    .withContext(existing.span.start, existing.span.end),
                );
              }
            }
          }
        }
        if (event.kind === EventKind.InlineTableClose) {
          return { kind: 'Table', table: result, span: { start: openEvent.start, end: event.end } };
        }
        break;
      }
      default:
        break;
    }
  }
  return { kind: 'Table', table: result, span: { start: openEvent.start, end: closeSpan.end } };
}

/**
 * Walk the dotted key path of an inline table.
 * @param {DeTable} table - The table to walk from.
 * @param {{key: string, span: {start: number, end: number}}[]} path - The path to walk.
 * @param {ErrorSink} errors - The error sink.
 * @returns {DeTable | null} The table the path leads to.
 */
function descendInlinePath(table, path, errors) {
  let current = table;
  for (const key of path) {
    const existing = current.entries.get(key.key);
    if (existing === undefined) {
      const newTable = new DeTable();
      newTable.implicit = true;
      newTable.dotted = true;
      newTable.inline = true;
      const value = { kind: 'Table', table: newTable, span: key.span };
      current.entries.set(key.key, { span: key.span, value });
      current = newTable;
      continue;
    }
    const old = existing.value;
    if (old.kind === 'Table') {
      const mixedTableTypes = true && !old.table.implicit;
      if (mixedTableTypes) {
        errors.report(parseError('duplicate key').withUnexpected(key.span.start, key.span.end));
        return null;
      }
      current = old.table;
      continue;
    }
    errors.report(
      parseError(`cannot extend value of type ${deValueKind(old)} with a dotted key`)
        .withUnexpected(key.span.start, key.span.end)
        .withContext(existing.span.start, existing.span.end),
    );
    return null;
  }
  return current;
}

/**
 * Read a scalar value.
 * @param {Event} event - The scalar event.
 * @param {Uint8Array} bytes - The input the events point into.
 * @param {ErrorSink} errors - The error sink.
 * @returns {DeValue} The value.
 */
function onScalar(event, bytes, errors) {
  const span = { start: event.start, end: event.end };
  const decoded = decodeScalar(bytes, event.start, event.end, event.encoding, errors);
  switch (decoded.kind) {
    case 'String':
      return { kind: 'String', text: decoded.text, span };
    case 'Boolean':
      return { kind: 'Boolean', value: decoded.boolean, span };
    case 'DateTime':
      try {
        parseDatetime(decoded.text);
      } catch (error) {
        errors.report(parseError(error.message).withUnexpected(span.start, span.end));
      }
      return { kind: 'Datetime', span };
    case 'Float':
      return { kind: 'Float', text: decoded.text, span };
    default:
      return { kind: 'Integer', text: decoded.text, radix: decoded.radix, span };
  }
}
