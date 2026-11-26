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
 * java.util.Hashtable as java.util.Properties extends it. The library reads
 * properties with propertyNames() and prints them with toString(), and both
 * walk the table in bucket order, so the bucket order has to match Java's:
 * a table of eleven buckets doubling to 2n+1 on rehash, new entries going to
 * the head of their bucket, and String.hashCode() spread over the table.
 */

import { JClass, JObject } from './numbers.js';

/**
 * The String.hashCode() of a string.
 * @param {string} s the string
 * @returns {number} the hash code, as a signed 32-bit value
 */
export function stringHashCode(s) {
    let h = 0;
    for (let i = 0; i < s.length; i++) {
        h = (Math.imul(h, 31) + s.charCodeAt(i)) | 0;
    }
    return h;
}

/**
 * A bucket entry.
 */
class Entry {
    /**
     * @param {number} hash the hash code of the key
     * @param {string} key the key
     * @param {string} value the value
     * @param {Entry|null} next the next entry in the bucket
     */
    constructor(hash, key, value, next) {
        this.hash = hash;
        this.key = key;
        this.value = value;
        this.next = next;
    }
}

/** java.util.Hashtable, with String keys and String values. */
export class Hashtable extends JObject {
    constructor() {
        super();
        this.table = new Array(11).fill(null);
        this.loadFactor = 0.75;
        this.threshold = 8;
        this.count = 0;
    }
    getClass() { return CLASS_HASHTABLE; }
    size() { return this.count; }
    /**
     * Associates the key with the value.
     * @param {string} key the key
     * @param {string} value the value
     * @returns {string|null} the previous value
     */
    put(key, value) {
        let hash = stringHashCode(key);
        let index = (hash & 0x7fffffff) % this.table.length;
        for (let e = this.table[index]; e !== null; e = e.next) {
            if (e.hash === hash && e.key === key) {
                const old = e.value;
                e.value = value;
                return old;
            }
        }
        if (this.count >= this.threshold) {
            this.rehash();
            hash = stringHashCode(key);
            index = (hash & 0x7fffffff) % this.table.length;
        }
        this.table[index] = new Entry(hash, key, value, this.table[index]);
        this.count += 1;
        return null;
    }
    /**
     * Gets the value of the key, or null.
     * @param {string} key the key
     * @returns {string|null} the value
     */
    get(key) {
        const hash = stringHashCode(key);
        const index = (hash & 0x7fffffff) % this.table.length;
        for (let e = this.table[index]; e !== null; e = e.next) {
            if (e.hash === hash && e.key === key) {
                return e.value;
            }
        }
        return null;
    }
    /**
     * Tests whether the key is present.
     * @param {string} key the key
     * @returns {boolean} whether the key is present
     */
    containsKey(key) {
        return this.get(key) !== null;
    }
    /**
     * Removes the key.
     * @param {string} key the key
     * @returns {string|null} the removed value
     */
    remove(key) {
        const hash = stringHashCode(key);
        const index = (hash & 0x7fffffff) % this.table.length;
        let previous = null;
        for (let e = this.table[index]; e !== null; previous = e, e = e.next) {
            if (e.hash === hash && e.key === key) {
                if (previous === null) {
                    this.table[index] = e.next;
                } else {
                    previous.next = e.next;
                }
                this.count -= 1;
                return e.value;
            }
        }
        return null;
    }
    /**
     * The keys in table order: the JDK's Hashtable Enumerator walks the buckets
     * downwards and each bucket's chain from its head (the newest entry).
     * @returns {string[]} the keys
     */
    keys() {
        const result = [];
        for (let i = this.table.length - 1; i >= 0; i--) {
            for (let e = this.table[i]; e !== null; e = e.next) {
                result.push(e.key);
            }
        }
        return result;
    }
    /**
     * The entries in table order, the way the entrySet iterator walks them.
     * @returns {{key: string, value: string}[]} the entries
     */
    entries() {
        const result = [];
        for (let i = this.table.length - 1; i >= 0; i--) {
            for (let e = this.table[i]; e !== null; e = e.next) {
                result.push({ key: e.key, value: e.value });
            }
        }
        return result;
    }
    /**
     * A copy of this table, built the way Properties.propertyNames builds its
     * copy: the entries are re-added in iteration order, so every bucket's
     * chain keeps its relative order.
     * @returns {Hashtable} the copy
     */
    copyTable() {
        const h = new Hashtable();
        for (const e of this.entries()) {
            h.put(e.key, e.value);
        }
        return h;
    }
    /**
     * Grows the table the way Hashtable.rehash does in the JDK: the old buckets
     * are walked downwards and each entry is put at the head of its new bucket.
     */
    rehash() {
        const oldTable = this.table;
        const newCapacity = oldTable.length * 2 + 1;
        const newTable = new Array(newCapacity).fill(null);
        this.threshold = Math.trunc(newCapacity * this.loadFactor);
        for (let i = oldTable.length - 1; i >= 0; i--) {
            let e = oldTable[i];
            while (e !== null) {
                const current = e;
                e = e.next;
                const index = (current.hash & 0x7fffffff) % newCapacity;
                current.next = newTable[index];
                newTable[index] = current;
            }
        }
        this.table = newTable;
    }
    toString() {
        const parts = [];
        for (const { key, value } of this.entries()) {
            parts.push(`${key}=${value}`);
        }
        return `{${parts.join(', ')}}`;
    }
}

/**
 * java.util.Properties as the JDK 25 runtime implements it: a wrapper around a
 * ConcurrentHashMap. The table starts empty, is created with 16 buckets by the
 * first put and doubles when the count reaches n - (n >>> 2) (12, 24, ...);
 * every bucket keeps its entries in insertion order (put appends at the tail
 * and replacing a value leaves the entry in place), and iteration walks the
 * buckets upwards. propertyNames() instead enumerates a fresh classic
 * Hashtable (see Hashtable above) filled with this map's entries in iteration
 * order, so its order differs from this map's own iteration.
 */
export class Properties {
    constructor() {
        this.buckets = null;
        this.count = 0;
        this.sizeCtl = 12;
        this.defaults = null;
    }

    getClass() { return CLASS_PROPERTIES; }

    /**
     * The index of the bucket a key belongs in, the way ConcurrentHashMap
     * spreads the hash code: (h ^ (h >>> 16)) & 0x7fffffff.
     */
    bucketOf(key, buckets) {
        const h = stringHashCode(key);
        const spread = (h ^ (h >>> 16)) & 0x7fffffff;
        return spread & (buckets.length - 1);
    }

    /**
     * Doubles the table the way ConcurrentHashMap's transfer does: the entries
     * of each bucket are split over the new table keeping their order.
     */
    transfer() {
        const oldBuckets = this.buckets;
        const newLength = oldBuckets.length * 2;
        const newBuckets = new Array(newLength).fill(null);
        for (const chain of oldBuckets) {
            if (!chain) {
                continue;
            }
            for (const entry of chain) {
                const index = entry.spread & (newLength - 1);
                const list = newBuckets[index];
                if (list) {
                    list.push(entry);
                } else {
                    newBuckets[index] = [entry];
                }
            }
        }
        this.buckets = newBuckets;
        this.sizeCtl = newLength - (newLength >>> 2);
    }

    /**
     * Associates the key with the value.
     * @param {string} key the key
     * @param {string} value the value
     * @returns {string|null} the previous value
     */
    put(key, value) {
        if (this.buckets === null) {
            this.buckets = new Array(16).fill(null);
        }
        const spread = (stringHashCode(key) ^ (stringHashCode(key) >>> 16)) & 0x7fffffff;
        const index = spread & (this.buckets.length - 1);
        const chain = this.buckets[index];
        if (chain === null || chain === undefined) {
            this.buckets[index] = [{ spread, key, value }];
            this.count += 1;
            if (this.count >= this.sizeCtl) {
                this.transfer();
            }
            return null;
        }
        for (const entry of chain) {
            if (entry.key === key) {
                const old = entry.value;
                entry.value = value;
                return old;
            }
        }
        chain.push({ spread, key, value });
        this.count += 1;
        if (chain.length >= 9 && this.buckets.length < 64 || this.count >= this.sizeCtl) {
            this.transfer();
        }
        return null;
    }

    /**
     * Sets the property.
     * @param {string} key the key
     * @param {string} value the value
     * @returns {string|null} the previous value
     */
    setProperty(key, value) {
        return this.put(key, value);
    }

    /**
     * Gets the value of the key, or null.
     * @param {string} key the key
     * @returns {string|null} the value
     */
    get(key) {
        if (this.buckets === null) {
            return null;
        }
        const index = this.bucketOf(key, this.buckets);
        const chain = this.buckets[index];
        if (chain) {
            for (const entry of chain) {
                if (entry.key === key) {
                    return entry.value;
                }
            }
        }
        return null;
    }

    /**
     * Tests whether the key is present.
     * @param {string} key the key
     * @returns {boolean} whether the key is present
     */
    containsKey(key) {
        return this.get(key) !== null;
    }

    /**
     * The number of keys in this property list, ignoring the defaults.
     * @returns {number} the number of keys
     */
    size() {
        return this.count;
    }

    /**
     * Gets the property, searching the defaults chain.
     * @param {string} key the key
     * @returns {string|null} the value
     */
    getProperty(key) {
        let current = this;
        while (current !== null) {
            const value = current.get(key);
            if (value !== null) {
                return value;
            }
            current = current.defaults;
        }
        return null;
    }

    /**
     * The entries in ConcurrentHashMap iteration order.
     * @returns {{key: string, value: string}[]} the entries
     */
    entries() {
        const result = [];
        if (this.buckets !== null) {
            for (const chain of this.buckets) {
                if (chain) {
                    for (const entry of chain) {
                        result.push({ key: entry.key, value: entry.value });
                    }
                }
            }
        }
        return result;
    }

    /**
     * The keys in ConcurrentHashMap iteration order, the order keys() and
     * entrySet() walk them in.
     * @returns {string[]} the keys
     */
    keys() {
        return this.entries().map((e) => e.key);
    }

    /**
     * The property names the way propertyNames() enumerates them: a fresh
     * classic Hashtable is filled with this map's entries in iteration order
     * and enumerated downwards.
     * @returns {string[]} the names
     */
    propertyNames() {
        if (this.count === 0) {
            return [];
        }
        const h = new Hashtable();
        for (const e of this.entries()) {
            h.put(e.key, e.value);
        }
        return h.keys();
    }

    toString() {
        const parts = [];
        for (const { key, value } of this.entries()) {
            parts.push(`${key}=${value}`);
        }
        return `{${parts.join(', ')}}`;
    }
}

export const CLASS_HASHTABLE = new JClass('java.util.Hashtable', false);
export const CLASS_PROPERTIES = new JClass('java.util.Properties', false);
