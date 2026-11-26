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
 * The parts of java.io.File and java.nio.file.Path the type handlers build:
 * both hold a pathname and print it back the way the Unix runtime normalizes
 * it, so a run of slashes becomes a single one and one trailing slash is
 * dropped, unless the whole path is a single slash.
 */

import { InvalidPathException, NullPointerException } from './errors.js';
import { CLASS_FILE, CLASS_PATH } from './numbers.js';

/**
 * Normalizes a pathname the way the runtime's UnixFileSystem.normalize and
 * sun.nio.fs.UnixPath.normalizeAndCheck do: runs of slashes collapse to one,
 * and a single trailing slash is dropped, unless the path is empty or a single
 * slash. A nul character is rejected first, before the path is normalized.
 * @param {string} path the path to normalize
 * @returns {string} the normalized path
 * @throws {InvalidPathException} when the path holds a nul character
 */
function normalizeUnixPath(path) {
    if (path.indexOf('\u0000') >= 0) {
        throw new InvalidPathException(`Nul character not allowed: ${path}`);
    }
    let normalized = path;
    while (normalized.indexOf('//') !== -1) {
        normalized = normalized.split('//').join('/');
    }
    if (normalized.length > 1 && normalized.endsWith('/')) {
        normalized = normalized.substring(0, normalized.length - 1);
    }
    return normalized;
}

/** The base class of the values that print as a pathname. */
class Pathname {
    constructor(path) {
        this.path = path;
    }

    toString() {
        return this.path;
    }
}

/** java.io.File, as far as the library uses it: the pathname it prints. */
export class File extends Pathname {
    /**
     * @param {?string} pathname the path this file names
     * @throws {NullPointerException} when the pathname is null
     */
    constructor(pathname) {
        super(normalizeFile(pathname));
    }

    getClass() {
        return CLASS_FILE;
    }
}

/**
 * Normalizes the pathname the way java.io.File's constructor does: the Unix
 * file system removes redundant slashes and one trailing slash.
 * @param {?string} pathname the pathname
 * @returns {string} the normalized pathname
 * @throws {NullPointerException} when the pathname is null
 */
function normalizeFile(pathname) {
    if (pathname === null || pathname === undefined) {
        throw new NullPointerException(null);
    }
    return normalizeUnixPath(pathname);
}

/**
 * sun.nio.fs.UnixPath, the class java.nio.file.Paths.get builds on this
 * platform.
 */
export class UnixPath extends Pathname {
    /**
     * @param {string} path the path
     */
    constructor(path) {
        super(path);
    }

    getClass() {
        return CLASS_PATH;
    }
}

/**
 * The way java.nio.file.Paths.get builds a path: the pathname is normalized
 * and a nul character is rejected.
 * @param {?string} path the path
 * @returns {UnixPath} the path
 * @throws {NullPointerException} when the path is null
 * @throws {InvalidPathException} when the path holds a nul character
 */
export function getPath(path) {
    if (path === null || path === undefined) {
        throw new NullPointerException(null);
    }
    return new UnixPath(normalizeUnixPath(path));
}
