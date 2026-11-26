/*
  Licensed to the Apache Software Foundation (ASF) under one or more
  contributor license agreements.  See the NOTICE file distributed with
  this work for additional information regarding copyright ownership.
  The ASF licenses this file to You under the Apache License, Version 2.0
  (the "License"); you may not use this file except in compliance with
  the License.  You may obtain a copy of the License at

      https://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
 */

/**
 * The values of the Java class library the library converts to: each knows the binary name of its Java class, the way
 * Java renders it and the way Java casts it, together with the collections whose iteration order a response reports.
 */

import { ClassCastException, NegativeArraySizeException, NullPointerException,
  IndexOutOfBoundsException } from './exceptions.js';
import { stringHashCode } from './chars.js';
import { dateToString } from './dates.js';

/**
 * A {@code java.lang.Class} value. The classes a request can name are interned, so that one name is always one
 * object, as it is in Java.
 */
export class JClass {
  #name;
  #isInterface;

  /**
   * Constructs a class value; {@link classForName} is the way to get one.
   *
   * @param {string} name the binary name of the class
   * @param {boolean} isInterface whether the class is an interface
   */
  constructor(name, isInterface) {
    this.#name = name;
    this.#isInterface = isInterface;
  }

  /** The binary name {@code Class.getName()} gives. */
  get name() {
    return this.#name;
  }

  /** The string {@code Class.toString()} gives, which names the kind of class. */
  toString() {
    return `${this.#isInterface ? 'interface' : 'class'} ${this.#name}`;
  }

  /**
   * Casts a value to this class as Java's {@code Class.cast(Object)} does, which never changes a {@code null}.
   *
   * @param {*} value the value to cast
   * @returns {*} the value
   * @throws {ClassCastException} when the value is not an instance of the class
   */
  cast(value) {
    if (value == null) {
      return value;
    }
    if (!isInstance(value, this)) {
      throw new ClassCastException(javaClassName(value), this.#name);
    }
    return value;
  }
}

/** The classes a request can name, by binary name. */
const CLASSES = new Map();

/**
 * Answers the class value of a binary name, the same object for the same name every time.
 *
 * @param {string} name the binary name of the class
 * @param {boolean} [isInterface] whether the class is an interface, for the names that are
 * @returns {JClass} the class value
 */
export function classForName(name, isInterface = false) {
  let value = CLASSES.get(name);
  if (value === undefined) {
    value = new JClass(name, isInterface);
    CLASSES.set(name, value);
  }
  return value;
}

/** The classes the library converts to. */
export const TYPE = {
  STRING: classForName('java.lang.String'),
  OBJECT: classForName('java.lang.Object'),
  NUMBER: classForName('java.lang.Number'),
  CLASS: classForName('java.lang.Class'),
  CHAR_SEQUENCE: classForName('java.lang.CharSequence', true),
  STRING_BUILDER: classForName('java.lang.StringBuilder'),
  BOOLEAN: classForName('java.lang.Boolean'),
  CHARACTER: classForName('java.lang.Character'),
  BYTE: classForName('java.lang.Byte'),
  SHORT: classForName('java.lang.Short'),
  INTEGER: classForName('java.lang.Integer'),
  LONG: classForName('java.lang.Long'),
  FLOAT: classForName('java.lang.Float'),
  DOUBLE: classForName('java.lang.Double'),
  BIG_INTEGER: classForName('java.math.BigInteger'),
  BIG_DECIMAL: classForName('java.math.BigDecimal'),
  DATE: classForName('java.util.Date'),
  FILE: classForName('java.io.File'),
  FILE_ARRAY: classForName('[Ljava.io.File;'),
  FILE_INPUT_STREAM: classForName('java.io.FileInputStream'),
  PATH: classForName('java.nio.file.Path', true),
  URL: classForName('java.net.URL')
};

/**
 * Answers the binary name of the Java class a value is an instance of.
 *
 * @param {*} value the value
 * @returns {string} the binary name of its Java class
 */
export function javaClassName(value) {
  if (value == null) {
    return 'java.lang.Object';
  }
  if (value instanceof JClass) {
    return 'java.lang.Class';
  }
  if (typeof value === 'string') {
    return 'java.lang.String';
  }
  if (typeof value === 'boolean') {
    return 'java.lang.Boolean';
  }
  const name = value.className ?? value.constructor?.javaClass;
  if (name === undefined) {
    throw new Error(`cannot name the Java class of ${String(value)}`);
  }
  return name;
}

/**
 * Answers the item a list holds at an index, as Java's {@code List.get(int)} does, which rejects an index that is
 * not within the list.
 *
 * @param {Array} list the list
 * @param {number} index the index
 * @returns {*} the item
 * @throws {IndexOutOfBoundsException} when the index is not within the list
 */
export function listGet(list, index) {
  if (index < 0 || index >= list.length) {
    throw new IndexOutOfBoundsException(index, list.length);
  }
  return list[index];
}

/**
 * Answers whether a value is an instance of a Java class, as {@code Class.isInstance(Object)} does.
 *
 * @param {*} value the value
 * @param {JClass} type the class
 * @returns {boolean} whether the value is an instance
 */
function isInstance(value, type) {
  if (type === TYPE.OBJECT) {
    return true;
  }
  if (type === TYPE.NUMBER) {
    return isJavaNumber(value);
  }
  // the conversions return classes that implement the type the option names
  const name = javaClassName(value);
  return name === type.name || (IMPLEMENTATIONS.get(type.name) ?? EMPTY).has(name);
}

/** No class at all, for the types whose implementations the table does not list. */
const EMPTY = new Set();

/**
 * The classes the conversions return, by the interface or superclass the option names: a value is an instance of a
 * type when its class is one of the implementations, or the type itself.
 */
const IMPLEMENTATIONS = new Map([
  ['java.lang.CharSequence', new Set(['java.lang.CharSequence', 'java.lang.String', 'java.lang.StringBuilder'])],
  ['java.nio.file.Path', new Set(['java.nio.file.Path', 'sun.nio.fs.UnixPath'])],
]);

/**
 * Answers whether a value is one of Java's numbers, an instance of {@code java.lang.Number}.
 *
 * @param {*} value the value
 * @returns {boolean} whether the value is a number
 */
export function isJavaNumber(value) {
  return value != null && typeof value !== 'string' && typeof value !== 'boolean'
    && value.className !== undefined
    && ['java.lang.Byte', 'java.lang.Short', 'java.lang.Integer', 'java.lang.Long', 'java.lang.Float',
      'java.lang.Double', 'java.math.BigInteger', 'java.math.BigDecimal'].includes(value.className);
}

/**
 * Answers the string Java's {@code String.valueOf(Object)} gives, which is {@code "null"} for a {@code null}.
 *
 * @param {*} value the value
 * @returns {string} the rendering of the value
 */
export function stringOf(value) {
  if (value == null) {
    return 'null';
  }
  if (typeof value === 'string' || typeof value === 'boolean') {
    return String(value);
  }
  if (value instanceof JDate) {
    return dateToString(value.time);
  }
  return String(value);
}

/**
 * A {@code java.lang.Character} value: one UTF-16 code unit.
 */
export class JChar {
  #char;

  /** The binary name of the Java class of the value. */
  static javaClass = 'java.lang.Character';

  /**
   * Constructs a character value.
   *
   * @param {string} char one UTF-16 code unit
   */
  constructor(char) {
    this.#char = char;
  }

  toString() {
    return this.#char;
  }

  /** The hash code of the character, as {@code Character.hashCode} gives it. */
  hashCode() {
    return this.#char.charCodeAt(0);
  }
}

/**
 * A {@code java.util.Date} value: a point in time, in milliseconds from the epoch.
 */
export class JDate {
  #time;

  /** The binary name of the Java class of the value. */
  static javaClass = 'java.util.Date';

  /**
   * Constructs a date value.
   *
   * @param {number} time the milliseconds from the epoch
   */
  constructor(time) {
    this.#time = time;
  }

  /** The milliseconds from the epoch the date names. */
  get time() {
    return this.#time;
  }
}

/**
 * A {@code java.io.File} value: a path name the file system interprets.
 */
export class JFile {
  #path;

  /** The binary name of the Java class of the value. */
  static javaClass = 'java.io.File';

  /**
   * Constructs a file value, with the path name the file system normalizes it to.
   *
   * @param {string} path the path name
   */
  constructor(path) {
    this.#path = normalize(path);
  }

  toString() {
    return this.#path;
  }
}

/**
 * Answers the path name the file system keeps, which collapses the repeated separators and drops the trailing one.
 *
 * @param {string} name the path name
 * @returns {string} the normalized path name
 */
function normalize(name) {
  let path = '';
  let separator = false;
  for (const c of name) {
    if (c === '/') {
      if (!separator) {
        path += c;
      }
      separator = true;
    } else {
      path += c;
      separator = false;
    }
  }
  if (path.length > 1 && path.endsWith('/')) {
    path = path.substring(0, path.length - 1);
  }
  return path;
}

/**
 * A {@code java.nio.file.Path} value: a path the default file system parses.
 */
export class JPath {
  #path;

  /** The binary name of the Java class of the value, the class the runtime's implementation gives. */
  static javaClass = 'sun.nio.fs.UnixPath';

  /**
   * Constructs a path value.
   *
   * @param {string} path the path as Java renders it
   */
  constructor(path) {
    this.#path = path;
  }

  toString() {
    return this.#path;
  }
}

/**
 * A {@code java.net.URL} value: the parts of a URL and the way Java writes it back out.
 */
export class JURL {
  #externalForm;

  /** The binary name of the Java class of the value. */
  static javaClass = 'java.net.URL';

  /**
   * Constructs a URL value.
   *
   * @param {string} externalForm the external form of the URL
   */
  constructor(externalForm) {
    this.#externalForm = externalForm;
  }

  toString() {
    return this.#externalForm;
  }
}

/**
 * An array of Java values: the class of its component names the class Java gives the array.
 */
export class JArray {
  /** The items of the array. */
  #items;
  /** The class of the array's component. */
  #componentType;

  /**
   * Constructs an array of a component class and length.
   *
   * @param {JClass} componentType the class of every item
   * @param {number} length the length of the array
   */
  constructor(componentType, length) {
    if (length < 0) {
      throw new NegativeArraySizeException(length);
    }
    this.#items = new Array(length).fill(null);
    this.#componentType = componentType;
    this.className = `[L${componentType.name};`;
  }

  /** The items of the array, as Java's iteration over it gives them. */
  get items() {
    return this.#items;
  }

  /**
   * Answers the item at an index as Java's {@code Array.get} does.
   *
   * @param {number} index the index
   * @returns {*} the item
   * @throws {IndexOutOfBoundsException} when the index is out of bounds
   */
  get(index) {
    if (index < 0 || index >= this.#items.length) {
      throw new IndexOutOfBoundsException(index, this.#items.length);
    }
    return this.#items[index];
  }

  /**
   * Stores the item at an index as Java's {@code Array.set} does.
   *
   * @param {number} index the index
   * @param {*} value the item
   * @throws {IndexOutOfBoundsException} when the index is out of bounds
   */
  set(index, value) {
    if (index < 0 || index >= this.#items.length) {
      throw new IndexOutOfBoundsException(index, this.#items.length);
    }
    this.#items[index] = value;
  }
}

/** One entry of a {@code java.util.Hashtable}, which links to the next entry of its bucket. */
class HashEntry {
  constructor(hash, key, value, next) {
    this.hash = hash;
    this.key = key;
    this.value = value;
    this.next = next;
  }
}

/**
 * A {@code java.util.Hashtable}, whose iteration order a response can report: the buckets from the last to the first,
 * and within a bucket the entries most recently added first, as Java's implementation has it.
 */
export class JHashtable {
  /** The buckets of the table, each a chain of entries. */
  #buckets = new Array(11).fill(null);
  #count = 0;
  #threshold = 8;

  /** Constructs an empty table. */
  constructor() {}

  /**
   * Puts a key and value as Java's {@code Hashtable.put} does, and gives the value the key had.
   *
   * @param {string} key the key
   * @param {string} value the value
   * @returns {string|null} the value the key had, or {@code null} when it had none
   */
  put(key, value) {
    if (key == null || value == null) {
      throw new NullPointerException();
    }
    const hash = stringHashCode(key);
    let index = (hash & 0x7fffffff) % this.#buckets.length;
    for (let entry = this.#buckets[index]; entry != null; entry = entry.next) {
      if (entry.hash === hash && entry.key === key) {
        const old = entry.value;
        entry.value = value;
        return old;
      }
    }
    if (this.#count >= this.#threshold) {
      this.#rehash();
      index = (hash & 0x7fffffff) % this.#buckets.length;
    }
    this.#buckets[index] = new HashEntry(hash, key, value, this.#buckets[index]);
    this.#count++;
    return null;
  }

  /** Grows the table, keeping the entries in the buckets Java's implementation puts them in. */
  #rehash() {
    const oldBuckets = this.#buckets;
    const newLength = oldBuckets.length * 2 + 1;
    const newBuckets = new Array(newLength).fill(null);
    for (let i = oldBuckets.length; i-- > 0;) {
      for (let old = oldBuckets[i]; old != null;) {
        const entry = old;
        old = old.next;
        const index = (entry.hash & 0x7fffffff) % newLength;
        entry.next = newBuckets[index];
        newBuckets[index] = entry;
      }
    }
    this.#buckets = newBuckets;
    this.#threshold = Math.trunc(newLength * 0.75);
  }

  /**
   * Answers the value of a key as Java's {@code Hashtable.get} does.
   *
   * @param {string} key the key
   * @returns {string|null} the value, or {@code null} when the table holds none
   */
  get(key) {
    if (key == null) {
      throw new NullPointerException();
    }
    const hash = stringHashCode(key);
    const index = (hash & 0x7fffffff) % this.#buckets.length;
    for (let entry = this.#buckets[index]; entry != null; entry = entry.next) {
      if (entry.hash === hash && entry.key === key) {
        return entry.value;
      }
    }
    return null;
  }

  /** Answers the entries of the table in the order Java's enumerator walks them. */
  entries() {
    const out = [];
    for (let i = this.#buckets.length; i-- > 0;) {
      for (let entry = this.#buckets[i]; entry != null; entry = entry.next) {
        out.push([entry.key, entry.value]);
      }
    }
    return out;
  }

  /** Answers the keys of the table in the order Java's enumerator walks them. */
  keys() {
    return this.entries().map(entry => entry[0]);
  }

  /** Answers the string {@code Hashtable.toString()} gives. */
  toString() {
    const entries = this.entries();
    let out = '{';
    for (let i = 0; i < entries.length; i++) {
      if (i > 0) {
        out += ', ';
      }
      out += `${entries[i][0]}=${stringOf(entries[i][1])}`;
    }
    return `${out}}`;
  }
}

/** One node of the map a {@code java.util.Properties} keeps its entries in. */
class MapNode {
  constructor(hash, key, value, next) {
    this.hash = hash;
    this.key = key;
    this.value = value;
    this.next = next ?? null;
  }
}

/**
 * The {@code ConcurrentHashMap} a {@code java.util.Properties} keeps its entries in, whose iteration order Java
 * reports: the bins in order, and within a bin the nodes least recently added first.
 *
 * <p>The table has 16 bins to begin with, a node is added at the tail of its bin's chain, and the table doubles while
 * the number of entries reaches the size the table controls the growth by. A bin that holds eight nodes makes the
 * table grow to the size that leaves the growth control above the size a bin of eight asks for, in steps, until a
 * table of at least 64 bins can hold a tree of nodes instead. Growing moves each chain to the bin the low bits of its
 * hashes name, which reverses the part of the chain before the last run of nodes that share the bit the growth splits
 * by.</p>
 */
export class JProperties {
  /** The bins of the table, each a chain of nodes. */
  #bins = null;
  #binCount = 16;
  #sizeCtl = 12;
  #count = 0;

  /** Constructs an empty property list. */
  constructor() {}

  /** The number of entries. */
  get size() {
    return this.#count;
  }

  /** Prepares the table the first entry needs. */
  #initTable() {
    this.#bins = new Array(this.#binCount).fill(null);
    this.#sizeCtl = this.#binCount - (this.#binCount >>> 2);
  }

  /**
   * Sets a property as Java's {@code Properties.setProperty} does, and gives the value the key had.
   *
   * @param {string} key the key
   * @param {string} value the value
   * @returns {string|null} the value the key had, or {@code null} when it had none
   */
  setProperty(key, value) {
    return this.#put(key, value);
  }

  /** Puts a key and value as Java's {@code Properties.put} does, and gives the value the key had. */
  #put(key, value) {
    if (this.#bins == null) {
      this.#initTable();
    }
    const hash = spreadHashCode(stringHashCode(key));
    const index = hash & this.#binCount - 1;
    let chainLength = 0;
    for (let node = this.#bins[index]; node != null; node = node.next) {
      chainLength++;
      if (node.hash === hash && node.key === key) {
        const old = node.value;
        node.value = value;
        return old;
      }
    }
    this.#append(index, new MapNode(hash, key, value));
    this.#count++;
    if (chainLength >= 8 && this.#binCount < 64) {
      const target = tableSizeFor((this.#binCount << 1) + (this.#binCount >> 1) + 1);
      while (target > this.#sizeCtl) {
        this.#transfer(this.#binCount << 1);
      }
    }
    while (this.#count >= this.#sizeCtl) {
      this.#transfer(this.#binCount << 1);
    }
    return null;
  }

  /** Adds a node at the tail of a bin's chain. */
  #append(index, node) {
    const head = this.#bins[index];
    if (head == null) {
      this.#bins[index] = node;
      return;
    }
    let last = head;
    while (last.next != null) {
      last = last.next;
    }
    last.next = node;
  }

  /** Moves every chain to the bins of a table of twice the size, the way Java's transfer does. */
  #transfer(newBinCount) {
    const oldBins = this.#bins;
    const oldBinCount = this.#binCount;
    const newBins = new Array(newBinCount).fill(null);
    for (let i = 0; i < oldBinCount; i++) {
      const head = oldBins[i];
      if (head == null) {
        continue;
      }
      let runBit = head.hash & oldBinCount;
      let lastRun = head;
      for (let node = head.next; node != null; node = node.next) {
        const bit = node.hash & oldBinCount;
        if (bit !== runBit) {
          runBit = bit;
          lastRun = node;
        }
      }
      let low = runBit === 0 ? lastRun : null;
      let high = runBit === 0 ? null : lastRun;
      for (let node = head; node !== lastRun; node = node.next) {
        if ((node.hash & oldBinCount) === 0) {
          low = new MapNode(node.hash, node.key, node.value, low);
        } else {
          high = new MapNode(node.hash, node.key, node.value, high);
        }
      }
      newBins[i] = low;
      newBins[i + oldBinCount] = high;
    }
    this.#bins = newBins;
    this.#binCount = newBinCount;
    this.#sizeCtl = newBinCount - (newBinCount >>> 2);
  }

  /**
   * Answers the value of a property as Java's {@code Properties.getProperty} does.
   *
   * @param {string} key the key
   * @returns {string|null} the value, or {@code null} when the list holds none
   */
  getProperty(key) {
    if (key == null) {
      throw new NullPointerException();
    }
    const hash = spreadHashCode(stringHashCode(key));
    const index = hash & this.#binCount - 1;
    for (let node = this.#bins == null ? null : this.#bins[index]; node != null; node = node.next) {
      if (node.hash === hash && node.key === key) {
        return node.value;
      }
    }
    return null;
  }

  /** Answers the keys of the properties in the order Java iterates the map it keeps them in. */
  keys() {
    const out = [];
    if (this.#bins != null) {
      for (const bin of this.#bins) {
        for (let node = bin; node != null; node = node.next) {
          out.push(node.key);
        }
      }
    }
    return out;
  }

  /** Answers the entries of the properties in the order Java iterates the map it keeps them in. */
  entries() {
    return this.keys().map(key => [key, this.getProperty(key)]);
  }

  /**
   * Answers the names of the properties in the order Java's {@code Properties.propertyNames} iterates them: the order
   * of a fresh hashtable the properties are copied into.
   *
   * @returns {string[]} the property names
   */
  propertyNames() {
    const copy = new JHashtable();
    for (const [key, value] of this.entries()) {
      copy.put(key, value);
    }
    return copy.keys();
  }

  /** Answers the string {@code Properties.toString()} gives. */
  toString() {
    const entries = this.entries();
    let out = '{';
    for (let i = 0; i < entries.length; i++) {
      if (i > 0) {
        out += ', ';
      }
      out += `${entries[i][0]}=${stringOf(entries[i][1])}`;
    }
    return `${out}}`;
  }
}

/** Answers the hash Java's map spreads a hash code over its table with. */
function spreadHashCode(hash) {
  return (hash ^ (hash >>> 16)) & 0x7fffffff;
}

/** Answers the power of two Java's map sizes a table with, the smallest that holds the size. */
function tableSizeFor(size) {
  let n = size - 1;
  n |= n >>> 1;
  n |= n >>> 2;
  n |= n >>> 4;
  n |= n >>> 8;
  n |= n >>> 16;
  return n < 0 ? 1 : n + 1;
}
