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
 * The file name types of the type handler: {@code java.io.File} and {@code java.nio.file.Path}, which only normalize
 * the name they are given, and the input stream the deprecated {@code openFile} opens.
 *
 * @module
 */

import { InvalidPathException, JavaThrowable, NullPointerException } from './errors.js';

/**
 * Normalizes a file name as {@code UnixFileSystem.normalize} does: duplicate slashes collapse and one trailing slash
 * goes away, except in the root.
 *
 * @param {string} pathname the name.
 * @return {string} the normalized name.
 */
function normalizeFileName(pathname) {
    let normalized = '';
    let previous = '';
    for (const character of pathname) {
        if (!(character === '/' && previous === '/')) {
            normalized += character;
        }
        previous = character;
    }
    if (previous === '/' && normalized.length > 1) {
        normalized = normalized.substring(0, normalized.length - 1);
    }
    return normalized;
}

/**
 * {@code java.io.File}, a normalized file name.
 */
export class JavaFile {
    /**
     * Constructs a file, as {@code new File(String)} does.
     *
     * @param {?string} pathname the file name.
     */
    constructor(pathname) {
        if (pathname === null) {
            throw new NullPointerException(null);
        }
        this.path = normalizeFileName(pathname);
        this.javaClass = 'java.io.File';
    }

    /** @return {string} the file name. */
    toString() {
        return this.path;
    }
}

/**
 * {@code java.nio.file.Path} on a Unix file system, whose implementation class the command reports.
 */
export class JavaPath {
    /**
     * Constructs a path, as {@code Paths.get(String)} does.
     *
     * @param {?string} input the path name.
     */
    constructor(input) {
        if (input === null) {
            throw new NullPointerException(null);
        }
        const nul = input.indexOf('\u0000');
        if (nul >= 0) {
            throw new InvalidPathException(`Nul character not allowed: ${input}`);
        }
        this.path = normalizeFileName(input);
        this.javaClass = 'sun.nio.fs.UnixPath';
    }

    /** @return {string} the path name. */
    toString() {
        return this.path;
    }
}

/**
 * Opens a file as {@code new FileInputStream(String)} does.
 *
 * <p>
 * The command never reaches a file that exists, so the stream is always the exception the runtime raises for a missing
 * one. Conversions that touch the file system are outside the behaviour the command promises.
 * </p>
 *
 * @param {?string} name the file name.
 * @return {never} never returns.
 */
export function openFileInputStream(name) {
    if (name === null) {
        throw new NullPointerException(null);
    }
    throw new JavaThrowable('java.io.FileNotFoundException', `${name} (No such file or directory)`);
}
