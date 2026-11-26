/*
  Licensed to the Apache Software Foundation (ASF) under one
  or more contributor license agreements.  See the NOTICE file distributed with
  this work for additional information regarding copyright ownership.  The ASF licenses this file to You under the
  Apache License, Version 2.0 (the "License"); you may not use this file except in compliance with
  the License.  You may obtain a copy of the License at

      https://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software is distributed on an
  "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
 */

/**
 * The {@code java.util.Properties} the library keeps: the concurrent hash map it keeps its entries in, whose order
 * the runtime reports when it prints the properties or walks their names, and the hash table it copies them into
 * when it answers the names, whose own order is the order of its buckets read backwards.
 */

/**
 * The hash of a string, as {@code java.lang.String.hashCode} does.
 *
 * @param {string} key the key
 * @returns {number} the hash
 */
function hashCode(key) {
  let hash = 0;
  for (let i = 0; i < key.length; i++) {
    hash = Math.imul(31, hash) + key.charCodeAt(i) | 0;
  }
  return hash;
}

/** The capacity the hash table behind the names of the properties starts with, as {@code Hashtable} does. */
const NAMES_CAPACITY = 11;

/**
 * The hash table the runtime copies the properties into when it answers their names. Its enumerator walks the buckets
 * from the last to the first and the entries of a bucket from the first added to the last, because a new entry goes
 * in front of the others of its bucket.
 */
class NamesTable {
  /** The buckets of the table, each a chain of entries. */
  #buckets = new Array(NAMES_CAPACITY).fill(null);
  #count = 0;
  #threshold = Math.trunc(NAMES_CAPACITY * 0.75);

  /**
   * Puts a key and value, as {@code Hashtable.put} does.
   *
   * @param {string} key the key
   * @param {string} value the value
   */
  put(key, value) {
    const hash = hashCode(key);
    for (let entry = this.#buckets[(hash & 0x7fffffff) % this.#buckets.length]; entry !== null; entry = entry.next) {
      if (entry.hash === hash && entry.key === key) {
        entry.value = value;
        return;
      }
    }
    if (this.#count >= this.#threshold) {
      const oldBuckets = this.#buckets;
      const length = oldBuckets.length * 2 + 1;
      const buckets = new Array(length).fill(null);
      for (let i = oldBuckets.length; i-- > 0;) {
        for (let old = oldBuckets[i]; old !== null;) {
          const entry = old;
          old = old.next;
          const index = (entry.hash & 0x7fffffff) % length;
          entry.next = buckets[index];
          buckets[index] = entry;
        }
      }
      this.#buckets = buckets;
      this.#threshold = Math.trunc(length * 0.75);
    }
    const index = (hash & 0x7fffffff) % this.#buckets.length;
    this.#buckets[index] = { hash, key, value, next: this.#buckets[index] };
    this.#count++;
  }

  /**
   * Answers the keys in the order the runtime's enumerator walks them.
   *
   * @returns {Array<string>} the keys
   */
  keys() {
    const out = [];
    for (let i = this.#buckets.length; i-- > 0;) {
      for (let entry = this.#buckets[i]; entry !== null; entry = entry.next) {
        out.push(entry.key);
      }
    }
    return out;
  }
}

/**
 * The properties the library keeps, whose order the runtime reports: the bins of the map it keeps them in, from the
 * first to the last, and within a bin the entries least recently added first.
 *
 * <p>The map has sixteen bins to begin with, an entry goes at the tail of its bin's chain, and the map doubles while
 * the number of entries reaches the size the map controls its growth by. Growing moves each chain to the two bins the
 * next bit of the hashes names, keeping the tail run of entries that share that bit as it is and putting the entries
 * before it in front of the run, in reverse order, which is the order the runtime's own transfer leaves them in.</p>
 */
export class JavaProperties {
  /** The name of the Java class the properties are. */
  className = 'java.util.Properties';

  /** The bins of the map, each a chain of entries, until the first entry makes them. */
  #bins = null;
  #binCount = 16;
  #sizeCtl = 12;
  #count = 0;

  /** Constructs an empty property list. */
  constructor() {}

  /**
   * Sets a property, as {@code Properties.setProperty} does, and gives the value the key had.
   *
   * @param {string} key the key
   * @param {string} value the value
   * @returns {string|null} the value the key had, or {@code null} when it had none
   */
  setProperty(key, value) {
    return this.#put(key, value);
  }

  /**
   * Puts a key and value, as {@code Properties.put} does, and gives the value the key had.
   *
   * @param {string} key the key
   * @param {string} value the value
   * @returns {string|null} the value the key had, or {@code null} when it had none
   */
  put(key, value) {
    return this.#put(key, value);
  }

  /** Puts a key and value into the map the properties keep their entries in. */
  #put(key, value) {
    if (this.#bins === null) {
      this.#bins = new Array(this.#binCount).fill(null);
    }
    const hash = (hashCode(key) ^ hashCode(key) >>> 16) & 0x7fffffff;
    const index = hash & this.#binCount - 1;
    let chain = 0;
    for (let entry = this.#bins[index]; entry !== null; entry = entry.next) {
      chain++;
      if (entry.hash === hash && entry.key === key) {
        const old = entry.value;
        entry.value = value;
        return old;
      }
    }
    this.#add(index, hash, key, value);
    this.#count++;
    // a chain of eight entries makes the map grow while it holds fewer than sixty four bins
    if (chain >= 8 && this.#binCount < 64) {
      while (this.#binCount < this.#count + this.#binCount) {
        this.#grow(this.#binCount * 2);
        if (this.#count < this.#sizeCtl) {
          break;
        }
      }
    }
    while (this.#count >= this.#sizeCtl) {
      this.#grow(this.#binCount * 2);
    }
    return null;
  }

  /** Adds an entry at the tail of a bin's chain. */
  #add(index, hash, key, value) {
    const entry = { hash, key, value, next: null };
    let last = this.#bins[index];
    if (last === null) {
      this.#bins[index] = entry;
      return;
    }
    while (last.next !== null) {
      last = last.next;
    }
    last.next = entry;
  }

  /** Moves every chain to the bins of a map of twice the size, as the runtime's transfer does. */
  #grow(newBinCount) {
    const oldBins = this.#bins;
    const oldBinCount = this.#binCount;
    const bins = new Array(newBinCount).fill(null);
    for (let i = 0; i < oldBinCount; i++) {
      const head = oldBins[i];
      if (head === null) {
        continue;
      }
      // the entries at the tail that share the bit the growth splits by move as they are
      let runBit = head.hash & oldBinCount;
      let lastRun = head;
      for (let entry = head.next; entry !== null; entry = entry.next) {
        const bit = entry.hash & oldBinCount;
        if (bit !== runBit) {
          runBit = bit;
          lastRun = entry;
        }
      }
      let low = runBit === 0 ? lastRun : null;
      let high = runBit === 0 ? null : lastRun;
      for (let entry = head; entry !== lastRun; entry = entry.next) {
        if ((entry.hash & oldBinCount) === 0) {
          low = { hash: entry.hash, key: entry.key, value: entry.value, next: low };
        } else {
          high = { hash: entry.hash, key: entry.key, value: entry.value, next: high };
        }
      }
      bins[i] = low;
      bins[i + oldBinCount] = high;
    }
    this.#bins = bins;
    this.#binCount = newBinCount;
    this.#sizeCtl = newBinCount - (newBinCount >>> 2);
  }

  /**
   * Answers the value of a property, as {@code Properties.getProperty} does.
   *
   * @param {string} key the key
   * @returns {string|null} the value, or {@code null} when the list holds none
   */
  getProperty(key) {
    if (this.#bins === null) {
      return null;
    }
    const hash = (hashCode(key) ^ hashCode(key) >>> 16) & 0x7fffffff;
    for (let entry = this.#bins[hash & this.#binCount - 1]; entry !== null; entry = entry.next) {
      if (entry.hash === hash && entry.key === key) {
        return entry.value;
      }
    }
    return null;
  }

  /** Answers the number of entries the list holds. */
  size() {
    return this.#count;
  }

  /**
   * Answers the entries in the order the runtime iterates the map the properties keep: the bins from the first to the
   * last, the entries of a bin from the first added to the last.
   *
   * @returns {Array<[string, string]>} the key and value pairs
   */
  entries() {
    const out = [];
    if (this.#bins !== null) {
      for (const bin of this.#bins) {
        for (let entry = bin; entry !== null; entry = entry.next) {
          out.push([entry.key, entry.value]);
        }
      }
    }
    return out;
  }

  /** Answers the keys in the order the runtime iterates the map the properties keep. */
  keys() {
    return this.entries().map(entry => entry[0]);
  }

  /**
   * Answers the names of the properties in the order {@code Properties.propertyNames} iterates them: the order of a
   * fresh hash table the properties are copied into, whose own order reads the buckets backwards.
   *
   * @returns {Array<string>} the property names
   */
  propertyNames() {
    const table = new NamesTable();
    for (const [key, value] of this.entries()) {
      table.put(key, value);
    }
    return table.keys();
  }

  /**
   * Answers the text {@code Properties.toString} writes, the entries of the map in the order it iterates them.
   *
   * @returns {string} the text
   */
  toString() {
    return `{${this.entries().map(([key, value]) => `${key}=${value}`).join(', ')}}`;
  }
}
