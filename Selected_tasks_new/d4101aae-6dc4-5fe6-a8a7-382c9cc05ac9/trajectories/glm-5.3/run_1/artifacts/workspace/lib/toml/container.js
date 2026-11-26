/**
 * The TOML container, mirroring tomlkit's `Container`: a body of (key, item)
 * pairs with a map for lookup, and the rendering of tables and values.
 */

const { AoT, InlineTable, Table, MergedFragments, deepMerge, isPlainObject } = require("./items2.js");
const { item: makeItem } = require("./items2.js");
const { NullItem, singleKey, Whitespace } = require("./items.js");

/**
 * Whether an item is an array of tables with no elements left.
 *
 * @param {*} item The item.
 * @returns {boolean} Whether it is empty.
 */
function isEmptyAot(item) {
  return item instanceof AoT && item.body.length === 0;
}

/**
 * Whether rendering a table emits a header, like tomlkit's `_emits_header`.
 *
 * @param {object} key The key.
 * @param {Table} table The table.
 * @returns {boolean} Whether a header is emitted.
 */
function emitsHeader(key, table) {
  return (
    !table.isSuperTable() ||
    (table.value.body.some(([, v]) => !(v instanceof Table || v instanceof AoT || v.isWhitespace === true)) &&
      !key.isDotted) ||
    table.value.body.some(
      ([k, v]) => k !== null && k.isDotted && v instanceof Table
    ) ||
    (key.isDotted && table.value.body.some(([, v]) => v instanceof AoT))
  );
}

/**
 * Every emptied array of tables reachable without crossing a header.
 *
 * @param {Array} body The body.
 * @param {string} prefix The key prefix.
 * @returns {Array<[string, AoT]>} The pairs.
 */
function headerLessAots(body, prefix = "") {
  const found = [];
  for (const [k, v] of body) {
    if (k === null) continue;
    const path = prefix === "" ? k.asString() : `${prefix}.${k.asString()}`;
    if (isEmptyAot(v)) {
      found.push([path, v]);
    } else if (v instanceof Table && !emitsHeader(k, v)) {
      found.push(...headerLessAots(v.value.body, path));
    }
  }
  return found;
}

/**
 * Render an emptied array of tables as an inline empty array.
 *
 * @param {string} key The key.
 * @param {AoT} aot The array of tables.
 * @returns {string} The text.
 */
function renderEmptyAot(key, aot) {
  return (
    `${aot.trivia.indent}${key} = []${aot.trivia.commentWs}${aot.trivia.comment}` +
    `${aot.trivia.trail || "\n"}`
  );
}

/**
 * Whether an item is a table or array of tables ending with whitespace, like
 * tomlkit's `ends_with_whitespace`.
 *
 * @param {*} item The item.
 * @returns {boolean} Whether it ends with whitespace.
 */
function endsWithWhitespace(item) {
  if (item instanceof Whitespace) return true;
  if (item instanceof Table) {
    const previous = item.value.body[item.value.body.length - 1];
    return previous !== undefined && endsWithWhitespace(previous[1]);
  }
  return item instanceof AoT && item.body.length > 0 && endsWithWhitespace(item.body[item.body.length - 1]);
}

/** A container of TOML items. */
class Container {
  /**
   * @param {boolean} [parsed] Whether the container was created by parsing.
   */
  constructor(parsed = false) {
    /** @type {Map<string, number|number[]>} */
    this.map = new Map();
    /** @type {Array<[object|null, *]>} */
    this.body = [];
    this.parsed = parsed;
    this._proxies = new Map();
  }

  /**
   * The number of keys.
   */
  get length() {
    return this.map.size;
  }

  /**
   * The value for a key, walking out-of-order fragments like tomlkit's proxy.
   *
   * @param {string} key The key.
   * @returns {*} The item.
   */
  get(key) {
    const item = this.item(key);
    if (item === undefined) return undefined;
    if (item instanceof Table || item instanceof AoT || item instanceof InlineTable) return item;
    return item.value;
  }

  /**
   * Look up an item by key, merging out-of-order table fragments.
   *
   * @param {string} key The key.
   * @returns {*} The item, or undefined.
   */
  item(key) {
    const idx = this.map.get(key);
    if (idx === undefined) return undefined;
    if (Array.isArray(idx)) {
      return new MergedFragments(idx.map((i) => this.body[i][1]));
    }
    return this.body[idx][1];
  }

  /**
   * Whether the container has a key.
   *
   * @param {string} key The key.
   * @returns {boolean} Whether it has the key.
   */
  has(key) {
    return this.map.has(key);
  }

  /**
   * The keys of the container.
   */
  get keys() {
    const out = [];
    for (const [k, v] of this.body) {
      if (k !== null && !out.includes(k.key)) out.push(k.key);
    }
    return out;
  }

  /**
   * Set a value, replacing an existing key or appending a new one.
   *
   * @param {string|object} key The key.
   * @param {*} value The value.
   */
  set(key, value) {
    if (this.has(typeof key === "string" ? key : key.key)) {
      this.replaceItem(key, value);
    } else {
      this.append(key, value);
    }
  }

  /**
   * Replace an existing item, copying trivia, like tomlkit's `_replace_at`.
   *
   * @param {string} key The key.
   * @param {*} value The new value.
   */
  replaceItem(key, value) {
    const name = typeof key === "string" ? key : key.key;
    let idx = this.map.get(name);
    if (Array.isArray(idx)) {
      for (const i of idx.slice(1)) {
        this.body[i] = [null, makeItem(null)];
      }
      idx = idx[0];
    }
    const newValue = makeItem(value);
    const [oldKey, oldValue] = this.body[idx];
    const newKey = typeof key === "string" ? oldKey : key;
    const isTableValue = newValue instanceof Table || newValue instanceof AoT;
    const wasTableValue = oldValue instanceof Table || oldValue instanceof AoT;
    if (isTableValue === wasTableValue && typeof key === "string") {
      // Copying trivia
      newValue.trivia.indent = oldValue.trivia.indent;
      newValue.trivia.commentWs = newValue.trivia.commentWs || oldValue.trivia.commentWs;
      newValue.trivia.comment = newValue.trivia.comment || oldValue.trivia.comment;
      newValue.trivia.trail = oldValue.trivia.trail;
      this.body[idx] = [newKey, newValue];
    } else {
      this.remove(name);
      this.append(newKey, newValue);
    }
    if (isTableValue && newValue instanceof Table) {
      newValue.invalidateDisplayName();
    }
  }

  /**
   * Append a key-value pair, like tomlkit's `append`, merging tables with the
   * same name and bundling arrays of tables.
   *
   * @param {string|object|null} key The key.
   * @param {*} value The value.
   */
  /**
   * The last body index that is not a table, like tomlkit's
   * `_get_last_index_before_table`.
   *
   * @returns {number|null} The index to insert at, or null when appending.
   */
  getLastIndexBeforeTable() {
    let lastIndex = -1;
    for (let i = 0; i < this.body.length; i += 1) {
      const [k, v] = this.body[i];
      if (v instanceof NullItem) continue;
      if (v instanceof Whitespace && !v.isFixed) continue;
      if ((v instanceof Table || v instanceof AoT) && k !== null && !k.isDotted) break;
      if (v instanceof Table && k !== null && k.isDotted && this.rendersTableHeader(v)) break;
      lastIndex = i;
    }
    return lastIndex + 1 === this.body.length ? null : lastIndex + 1;
  }

  /**
   * Whether the table renders a header, like tomlkit's `_renders_table_header`.
   *
   * @param {object} table The table.
   * @returns {boolean} Whether it renders a header.
   */
  rendersTableHeader(table) {
    for (const [k, v] of table.value.body) {
      if (v instanceof AoT) return true;
      if (v instanceof Table && k !== null && k.isDotted && v.isSuperTable()) {
        if (this.rendersTableHeader(v)) return true;
      }
    }
    return false;
  }

  /**
   * Rebuild the key index after a body mutation.
   */
  reindex() {
    this.map = new Map();
    for (let i = 0; i < this.body.length; i += 1) {
      const [k] = this.body[i];
      if (k === null) continue;
      const existing = this.map.get(k.key);
      if (existing === undefined) {
        this.map.set(k.key, i);
      } else if (Array.isArray(existing)) {
        existing.push(i);
      } else {
        this.map.set(k.key, [existing, i]);
      }
    }
  }

  append(key, value) {
    const item = makeItem(value);
    const name = typeof key === "string" ? key : key === null ? null : key.key;
    if (name === null) {
      this.body.push([null, item]);
      return;
    }
    const newKey = typeof key === "string" ? makeKeyItem(key) : key;
    const prev = this.body.length > 0 ? this.body[this.body.length - 1][1] : null;
    const prevWs = prev !== null && endsWithWhitespace(prev);
    if (item instanceof Table) {
      if (!this.parsed) item.invalidateDisplayName();
      if (
        this.body.length > 0 &&
        !(this.parsed || item.trivia.indent) &&
        !prevWs &&
        newKey !== null &&
        !newKey.isDotted
      ) {
        item.trivia.indent = "\n";
      }
    }
    // tomlkit inserts plain values before the first table entry, so that they
    // stay in the table's own scope, but only once parsing has finished.
    const isTableItem = item instanceof Table || item instanceof AoT;
    if (
      !this.parsed &&
      this.body.length > 0 &&
      (!isTableItem || (newKey !== null && newKey.isDotted))
    ) {
      const lastIdx = this.getLastIndexBeforeTable();
      if (lastIdx !== null && lastIdx < this.body.length) {
        const afterItem = this.body[lastIdx][1];
        if (!(endsWithWhitespace(afterItem) || afterItem.trivia.indent.includes("\n"))) {
          afterItem.trivia.indent = `\n${afterItem.trivia.indent}`;
        }
        this.body.splice(lastIdx, 0, [newKey, item]);
        this.reindex();
        return this;
      }
    }
    if (item instanceof AoT && this.body.length > 0 && !this.parsed) {
      item.invalidateDisplayName();
      if (item.body.length > 0 && !(item.body[0].trivia.indent.includes("\n") || prevWs)) {
        item.body[0].trivia.indent = `\n${item.body[0].trivia.indent}`;
      }
    }
    const existing = this.map.get(name);
    if (existing !== undefined) {
      const currentIdx = Array.isArray(existing) ? existing[existing.length - 1] : existing;
      const current = this.body[currentIdx][1];
      if (item instanceof Table && current instanceof Table) {
        if (item.isSuperTable() && current.isSuperTable()) {
          // Merge the new super table's body into the existing one in place.
          for (const [childKey, childItem] of item.value.body) {
            current.value.append(childKey, childItem);
          }
          return this;
        }
        // A concrete table extending another table: an out-of-order fragment.
        this.body.push([newKey, item]);
        if (Array.isArray(existing)) existing.push(this.body.length - 1);
        else this.map.set(name, [existing, this.body.length - 1]);
        return this;
      }
      if (item instanceof Table && current instanceof AoT) {
        if (item.isSuperTable() && current.body.length > 0) {
          // A sub-table header after an array of tables extends the last element.
          const last = current.body[current.body.length - 1];
          for (const [childKey, childItem] of item.value.body) {
            last.value.append(childKey, childItem);
          }
          return this;
        }
        current.append(item);
        return this;
      }
      if (item instanceof AoT && current instanceof AoT) {
        for (const table of item.body) current.append(table);
        return this;
      }
      if (item instanceof AoT && current instanceof Table) {
        this.body.push([newKey, item]);
        if (Array.isArray(existing)) existing.push(this.body.length - 1);
        else this.map.set(name, [existing, this.body.length - 1]);
        return this;
      }
      throw new Error(`Key ${name} already exists`);
    }
    this.map.set(name, this.body.length);
    this.body.push([newKey, item]);
    return this;
  }

  /**
   * Remove a key.
   *
   * @param {string} key The key.
   */
  remove(key) {
    const idx = this.map.get(key);
    if (idx === undefined) return;
    if (Array.isArray(idx)) {
      for (const i of idx) {
        const bodyKey = this.body[i][0];
        if (bodyKey !== null) this.map.delete(bodyKey.key);
        this.body[i] = [null, makeItem(null)];
      }
    } else {
      const bodyKey = this.body[idx][0];
      this.map.delete(key);
      this.body[idx] = [null, makeItem(null)];
    }
  }

  /**
   * Render the container as TOML text, like tomlkit's `as_string`.
   *
   * @returns {string} The text.
   */
  asString() {
    let text = "";
    for (const [path, aot] of headerLessAots(this.body)) {
      text += renderEmptyAot(path, aot);
    }
    for (const [key, value] of this.body) {
      if (key !== null) {
        if (isEmptyAot(value)) continue;
        if (value instanceof Table) {
          if (text.replace(/ /g, "") !== "" && !text.replace(/ /g, "").endsWith("\n") && !value.trivia.indent.includes("\n")) {
            text += "\n";
          }
          text += renderTable(key, value);
        } else if (value instanceof AoT) {
          if (text.replace(/ /g, "") !== "" && !text.replace(/ /g, "").endsWith("\n") && !value.trivia.indent.includes("\n")) {
            text += "\n";
          }
          text += renderAot(key, value);
        } else {
          text += renderSimpleItem(key, value);
        }
      } else {
        text += renderSimpleItem(key, value);
      }
    }
    return text;
  }

  /**
   * The plain values of the container, like tomlkit's `unwrap`.
   *
   * Out-of-order table fragments merge, as tomlkit's proxy does.
   *
   * @returns {object} The values.
   */
  unwrap() {
    const out = {};
    for (const [key, value] of this.body) {
      if (key === null) continue;
      if (value instanceof NullItem) continue;
      const unwrapped = value instanceof Table || value instanceof AoT || value instanceof InlineTable || value instanceof MergedFragments ? value.unwrap() : value.value;
      if (Object.prototype.hasOwnProperty.call(out, key.key) && isPlainObject(unwrapped) && isPlainObject(out[key.key])) {
        out[key.key] = deepMerge(out[key.key], unwrapped);
      } else {
        out[key.key] = unwrapped;
      }
    }
    return out;
  }
}

/**
 * Create a key item for a plain string key.
 *
 * @param {string} key The key.
 * @returns {object} The key.
 */
function makeKeyItem(key) {
  const { singleKey } = require("./items.js");
  return singleKey(key);
}

/**
 * Render a table, like tomlkit's `_render_table`.
 *
 * @param {object} key The key.
 * @param {Table} table The table.
 * @param {string} [prefix] The key prefix.
 * @returns {string} The text.
 */
function renderTable(key, table, prefix = null) {
  let text = "";
  let tableKey;
  if (table.displayName !== null) {
    tableKey = table.displayName;
  } else {
    tableKey = key.asString();
    if (prefix !== null) tableKey = `${prefix}.${tableKey}`;
  }
  const emit = emitsHeader(key, table);
  if (emit) {
    const [open, close] = table.isAotElement ? ["[[", "]]"] : ["[", "]"];
    const newlineInTableTrivia = !table.trivia.trail.includes("\n") && table.value.body.length > 0 ? "\n" : "";
    text += `${table.trivia.indent}${open}${tableKey}${close}${table.trivia.commentWs}${table.trivia.comment}${table.trivia.trail}${newlineInTableTrivia}`;
  } else if (table.trivia.indent === "\n") {
    text += table.trivia.indent;
  }
  if (emit) {
    for (const [path, aot] of headerLessAots(table.value.body)) {
      text += renderEmptyAot(path, aot);
    }
  }
  for (const [k, v] of table.value.body) {
    if (k !== null && isEmptyAot(v)) continue;
    if (k === null) {
      text += renderSimpleItem(k, v);
    } else if (v instanceof Table) {
      text += renderTable(k, v, tableKey);
    } else if (v instanceof AoT) {
      text += renderAot(k, v, tableKey);
    } else {
      text += renderSimpleItem(k, v);
    }
  }
  return text;
}

/**
 * Render an array of tables, like tomlkit's `_render_aot`.
 *
 * @param {object} key The key.
 * @param {AoT} aot The array of tables.
 * @param {string} [prefix] The key prefix.
 * @returns {string} The text.
 */
function renderAot(key, aot, prefix = null) {
  return aot.body
    .map((table) => renderTable(key, table, prefix))
    .join("");
}

/**
 * Render a simple item, like tomlkit's `_render_simple_item`.
 *
 * @param {object|null} key The key.
 * @param {*} item The item.
 * @returns {string} The text.
 */
function renderSimpleItem(key, item) {
  if (key === null) {
    return item.asString();
  }
  return (
    `${item.trivia.indent}${key.asString()}${key.sep ?? " = "}` +
    `${item.asString()}${item.trivia.commentWs}${item.trivia.comment}${item.trivia.trail}`
  );
}

module.exports = {
  Container,
  emitsHeader,
  headerLessAots,
  isEmptyAot,
  renderAot,
  renderSimpleItem,
  renderTable,
};
