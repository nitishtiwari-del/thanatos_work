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
 * {@code java.util.Properties}, whose iteration order the parsers pass on to their results.
 *
 * <p>
 * A {@code Properties} keeps its entries in a {@code ConcurrentHashMap}, so {@code entrySet} and {@code toString}
 * follow that map's buckets, while {@code propertyNames} copies the entries into a {@code Hashtable} and enumerates
 * that one, whose buckets run the other way. Both hash tables are modelled here because the order in which a parser
 * sees the properties decides the order of the options of the command line it builds.
 * </p>
 *
 * <p>
 * The map grows the way Java grows it while a bucket holds fewer than eight keys. Java turns a bucket of eight into
 * a tree, which it walks by a chain of its own, and the order of a map that holds such a bucket is not modelled
 * here.
 * </p>
 *
 * @module
 */

import { stringHashCode } from './lang.js';

/** The initial number of buckets of a {@code ConcurrentHashMap}. */
const MAP_CAPACITY = 16;

/** The initial number of buckets of a {@code Hashtable}. */
const TABLE_CAPACITY = 11;

/** The load factor of both hash tables. */
const LOAD_FACTOR = 0.75;

/**
 * Spreads a hash code as {@code ConcurrentHashMap.spread} does.
 *
 * @param {number} hash the hash code of the key.
 * @return {number} the spread hash.
 */
function spread(hash) {
    return (hash ^ hash >>> 16) & 0x7fffffff;
}

/**
 * The entries of a hash table, in the order the table holds them.
 *
 * <p>
 * Each bucket is an array of entries whose first element is the head of the bucket's chain.
 * </p>
 */
class HashBuckets {
    /**
     * Constructs an empty table.
     *
     * @param {number} capacity the number of buckets.
     */
    constructor(capacity) {
        this.buckets = Array.from({ length: capacity }, () => []);
        this.size = 0;
    }

    /**
     * Returns the number of buckets.
     *
     * @return {number} the capacity.
     */
    get capacity() {
        return this.buckets.length;
    }
}

/**
 * A faithful enough model of {@code java.util.concurrent.ConcurrentHashMap} for string keys: buckets indexed by the
 * spread hash, chains that grow at the tail, and a table that doubles when it fills up.
 */
class ConcurrentHashMap {
    /** Constructs an empty map. */
    constructor() {
        this.table = new HashBuckets(MAP_CAPACITY);
    }

    /**
     * Returns the index of the bucket of a key.
     *
     * @param {string} key the key.
     * @param {number} capacity the number of buckets.
     * @return {number} the index.
     */
    static indexOf(key, capacity) {
        return spread(stringHashCode(key)) & capacity - 1;
    }

    /**
     * Associates a value with a key, keeping the position of a key that is already present.
     *
     * @param {string} key the key.
     * @param {*} value the value.
     */
    put(key, value) {
        const bucket = this.table.buckets[ConcurrentHashMap.indexOf(key, this.table.capacity)];
        const existing = bucket.find(entry => entry.key === key);
        if (existing !== undefined) {
            existing.value = value;
            return;
        }
        bucket.push({ key, value });
        this.table.size++;
        if (this.table.size >= this.table.capacity * LOAD_FACTOR) {
            this.resize();
        }
    }

    /**
     * Doubles the table, splitting every bucket into a low and a high one as {@code transfer} does: the last run of
     * entries that go the same way keeps its order, the entries before it are prepended one by one and so end up
     * reversed.
     */
    resize() {
        const oldTable = this.table;
        const bit = oldTable.capacity;
        const resized = new HashBuckets(bit * 2);
        resized.size = oldTable.size;
        for (let index = oldTable.capacity - 1; index >= 0; index--) {
            const entries = oldTable.buckets[index];
            if (entries.length === 0) {
                continue;
            }
            const high = entry => (spread(stringHashCode(entry.key)) & bit) !== 0;
            let lastRun = 0;
            for (let at = 1; at < entries.length; at++) {
                if (high(entries[at]) !== high(entries[at - 1])) {
                    lastRun = at;
                }
            }
            const low = [];
            const up = [];
            for (let at = 0; at < lastRun; at++) {
                (high(entries[at]) ? up : low).unshift(entries[at]);
            }
            const suffix = entries.slice(lastRun);
            (high(suffix[0]) ? up : low).push(...suffix);
            resized.buckets[index].push(...low);
            resized.buckets[index + bit].push(...up);
        }
        this.table = resized;
    }

    /**
     * Returns the entries in the order the map iterates them: by bucket, then by chain.
     *
     * @return {Array<{key: string, value: *}>} the entries.
     */
    entries() {
        return this.table.buckets.flat();
    }

    /**
     * Gets the value of a key.
     *
     * @param {string} key the key.
     * @return {*} the value, or null when the key is absent.
     */
    get(key) {
        const bucket = this.table.buckets[ConcurrentHashMap.indexOf(key, this.table.capacity)];
        const entry = bucket.find(candidate => candidate.key === key);
        return entry === undefined ? null : entry.value;
    }
}

/**
 * Enumerates keys the way {@code Hashtable.keys()} does: the entries are inserted at the head of their bucket and the
 * enumeration walks the buckets from the last to the first.
 *
 * @param {Array<{key: string, value: *}>} entries the entries, in the order they are inserted.
 * @return {string[]} the keys in enumeration order.
 */
function enumerateAsHashtable(entries) {
    let table = new HashBuckets(TABLE_CAPACITY);
    let threshold = Math.trunc(TABLE_CAPACITY * LOAD_FACTOR);
    const indexOf = (key, capacity) => (stringHashCode(key) & 0x7fffffff) % capacity;
    for (const entry of entries) {
        const bucket = table.buckets[indexOf(entry.key, table.capacity)];
        const existing = bucket.find(candidate => candidate.key === entry.key);
        if (existing !== undefined) {
            existing.value = entry.value;
            continue;
        }
        if (table.size >= threshold) {
            const rehashed = new HashBuckets(table.capacity * 2 + 1);
            rehashed.size = table.size;
            threshold = Math.trunc(rehashed.capacity * LOAD_FACTOR);
            for (let index = table.capacity - 1; index >= 0; index--) {
                for (const moved of table.buckets[index]) {
                    rehashed.buckets[indexOf(moved.key, rehashed.capacity)].unshift(moved);
                }
            }
            table = rehashed;
        }
        table.buckets[indexOf(entry.key, table.capacity)].unshift({ key: entry.key, value: entry.value });
        table.size++;
    }
    const keys = [];
    for (let index = table.capacity - 1; index >= 0; index--) {
        for (const entry of table.buckets[index]) {
            keys.push(entry.key);
        }
    }
    return keys;
}

/**
 * {@code java.util.Properties}, with the string keys and values the library uses.
 */
export class JavaProperties {
    /** Constructs an empty properties object. */
    constructor() {
        this.map = new ConcurrentHashMap();
        this.javaClass = 'java.util.Properties';
    }

    /**
     * Sets a property, as {@code setProperty(String, String)} does.
     *
     * @param {string} key the key.
     * @param {string} value the value.
     */
    setProperty(key, value) {
        this.map.put(key, value);
    }

    /**
     * Puts an entry, as {@code put(Object, Object)} does.
     *
     * @param {string} key the key.
     * @param {string} value the value.
     */
    put(key, value) {
        this.map.put(key, value);
    }

    /**
     * Gets a property, as {@code getProperty(String)} does.
     *
     * @param {string} key the key.
     * @return {?string} the value, or null.
     */
    getProperty(key) {
        return this.map.get(key);
    }

    /**
     * Returns the property names in the order {@code propertyNames()} enumerates them.
     *
     * @return {string[]} the keys.
     */
    propertyNames() {
        return enumerateAsHashtable(this.map.entries());
    }

    /**
     * Formats the properties as {@code Hashtable.toString()} does over the entries of the backing map.
     *
     * @return {string} the printed map.
     */
    toString() {
        return `{${this.map.entries().map(entry => `${entry.key}=${entry.value}`).join(', ')}}`;
    }
}
