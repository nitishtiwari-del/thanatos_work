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
 * The {@code java.lang.Class} objects the type handler maps to converters. An option carries one as its type, prints
 * it in its own {@code toString}, and the command line casts converted values to it.
 *
 * @module
 */

import { ClassCastException } from './errors.js';
import { classNameOf } from './values.js';

/** The Java classes of the boxed values, each with the types it may be cast to. */
const SUPERTYPES = new Map([
    ['java.lang.String', ['java.lang.CharSequence']],
    ['java.lang.StringBuilder', ['java.lang.CharSequence']],
    ['java.lang.Byte', ['java.lang.Number']],
    ['java.lang.Short', ['java.lang.Number']],
    ['java.lang.Integer', ['java.lang.Number']],
    ['java.lang.Long', ['java.lang.Number']],
    ['java.lang.Float', ['java.lang.Number']],
    ['java.lang.Double', ['java.lang.Number']],
    ['java.math.BigInteger', ['java.lang.Number']],
    ['java.math.BigDecimal', ['java.lang.Number']],
    ['sun.nio.fs.UnixPath', ['java.nio.file.Path']],
]);

/**
 * A {@code java.lang.Class}.
 */
export class JavaClass {
    /**
     * Constructs a class.
     *
     * @param {string} name the binary name of the class.
     * @param {boolean} [isInterface] whether the type is an interface, which {@code toString} tells.
     */
    constructor(name, isInterface = false) {
        this.name = name;
        this.isInterface = isInterface;
        this.javaClass = 'java.lang.Class';
    }

    /**
     * Gets the binary name of the class.
     *
     * @return {string} the name.
     */
    getName() {
        return this.name;
    }

    /**
     * Prints the class as {@code Class.toString()} does.
     *
     * @return {string} the kind of the type and its name.
     */
    toString() {
        return `${this.isInterface ? 'interface' : 'class'} ${this.name}`;
    }

    /**
     * Tests whether a value is an instance of this class.
     *
     * @param {*} value the value, not null.
     * @return {boolean} whether the value is an instance.
     */
    isInstance(value) {
        if (this.name === 'java.lang.Object') {
            return true;
        }
        const valueClass = classNameOf(value);
        return valueClass === this.name || (SUPERTYPES.get(valueClass) ?? []).includes(this.name);
    }

    /**
     * Casts a value to this class, as {@code Class.cast(Object)} does.
     *
     * @param {*} value the value.
     * @return {*} the value.
     */
    cast(value) {
        if (value !== null && !this.isInstance(value)) {
            throw new ClassCastException(`Cannot cast ${classNameOf(value)} to ${this.name}`);
        }
        return value;
    }

    /**
     * Returns the class of an array with this class as its component type.
     *
     * @return {JavaClass} the array class.
     */
    arrayClass() {
        return classForName(this.name.startsWith('[') ? `[${this.name}` : `[L${this.name};`);
    }
}

/** The classes a request may name, by their binary name. */
const CLASSES = new Map();

/**
 * Interns a class by its binary name.
 *
 * @param {string} name the binary name.
 * @param {boolean} [isInterface] whether the type is an interface.
 * @return {JavaClass} the class.
 */
export function classForName(name, isInterface = false) {
    let known = CLASSES.get(name);
    if (known === undefined) {
        known = new JavaClass(name, isInterface);
        CLASSES.set(name, known);
    }
    return known;
}

export const STRING = classForName('java.lang.String');
export const OBJECT = classForName('java.lang.Object');
export const NUMBER = classForName('java.lang.Number');
export const CLASS = classForName('java.lang.Class');
export const CHAR_SEQUENCE = classForName('java.lang.CharSequence', true);
export const STRING_BUILDER = classForName('java.lang.StringBuilder');
export const BOOLEAN = classForName('java.lang.Boolean');
export const CHARACTER = classForName('java.lang.Character');
export const BYTE = classForName('java.lang.Byte');
export const SHORT = classForName('java.lang.Short');
export const INTEGER = classForName('java.lang.Integer');
export const LONG = classForName('java.lang.Long');
export const FLOAT = classForName('java.lang.Float');
export const DOUBLE = classForName('java.lang.Double');
export const BIG_INTEGER = classForName('java.math.BigInteger');
export const BIG_DECIMAL = classForName('java.math.BigDecimal');
export const DATE = classForName('java.util.Date');
export const FILE = classForName('java.io.File');
export const FILE_ARRAY = classForName('[Ljava.io.File;');
export const FILE_INPUT_STREAM = classForName('java.io.FileInputStream');
export const PATH = classForName('java.nio.file.Path', true);
export const URL = classForName('java.net.URL');
