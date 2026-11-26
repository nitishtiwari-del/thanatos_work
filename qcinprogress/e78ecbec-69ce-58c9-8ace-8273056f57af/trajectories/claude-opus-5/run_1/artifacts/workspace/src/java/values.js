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
 * The boxed values a conversion can produce: the primitive wrappers of {@code java.lang}, arrays, and the file, path,
 * URL and date objects of the type handler. Each one knows the binary name of its Java class and prints itself as
 * {@code String.valueOf} would, which is all the library and the command need of them.
 *
 * <p>
 * A Java {@code String} is a JavaScript string and a Java {@code null} is {@code null}, so neither needs a wrapper.
 * </p>
 *
 * @module
 */

import { JavaBigDecimal, JavaBigInteger } from './bignum.js';
import { doubleHashCode, doubleToString, floatHashCode, floatToString, longHashCode } from './numbers.js';
import { stringHashCode } from './lang.js';

/**
 * The root of the boxed values.
 */
export class JavaValue {
    /**
     * Constructs a boxed value.
     *
     * @param {string} javaClass the binary name of the Java class.
     */
    constructor(javaClass) {
        this.javaClass = javaClass;
    }
}

/**
 * {@code java.lang.Boolean}.
 */
export class JavaBoolean extends JavaValue {
    /**
     * Constructs a boolean.
     *
     * @param {boolean} value the value.
     */
    constructor(value) {
        super('java.lang.Boolean');
        this.value = value;
    }

    /** @return {string} "true" or "false". */
    toString() {
        return this.value ? 'true' : 'false';
    }

    /** @return {number} {@code Boolean.hashCode()}. */
    hashCode() {
        return this.value ? 1231 : 1237;
    }
}

/**
 * {@code java.lang.Character}.
 */
export class JavaCharacter extends JavaValue {
    /**
     * Constructs a character.
     *
     * @param {string} value one UTF-16 code unit.
     */
    constructor(value) {
        super('java.lang.Character');
        this.value = value;
    }

    /** @return {string} the character. */
    toString() {
        return this.value;
    }

    /** @return {number} {@code Character.hashCode()}. */
    hashCode() {
        return this.value.charCodeAt(0);
    }
}

/**
 * An integral wrapper narrower than {@code long}: {@code Byte}, {@code Short} or {@code Integer}.
 */
export class JavaInt extends JavaValue {
    /**
     * Constructs an integral value.
     *
     * @param {string} javaClass the binary name of the Java class.
     * @param {number} value the value.
     * @param {number} bits the width of the type in bits, which decides the unsigned form of a negative value.
     */
    constructor(javaClass, value, bits) {
        super(javaClass);
        this.value = value;
        this.bits = bits;
    }

    /** @return {string} the value in decimal. */
    toString() {
        return String(this.value);
    }

    /** @return {number} the hash code, which is the value itself. */
    hashCode() {
        return this.value;
    }
}

/**
 * {@code java.lang.Byte}.
 */
export class JavaByte extends JavaInt {
    /**
     * Constructs a byte.
     *
     * @param {number} value the value.
     */
    constructor(value) {
        super('java.lang.Byte', value, 8);
    }
}

/**
 * {@code java.lang.Short}.
 */
export class JavaShort extends JavaInt {
    /**
     * Constructs a short.
     *
     * @param {number} value the value.
     */
    constructor(value) {
        super('java.lang.Short', value, 16);
    }
}

/**
 * {@code java.lang.Integer}.
 */
export class JavaInteger extends JavaInt {
    /**
     * Constructs an integer.
     *
     * @param {number} value the value.
     */
    constructor(value) {
        super('java.lang.Integer', value, 32);
    }
}

/**
 * {@code java.lang.Long}.
 */
export class JavaLong extends JavaValue {
    /**
     * Constructs a long.
     *
     * @param {bigint} value the value.
     */
    constructor(value) {
        super('java.lang.Long');
        this.value = value;
    }

    /** @return {string} the value in decimal. */
    toString() {
        return this.value.toString();
    }

    /** @return {number} {@code Long.hashCode()}. */
    hashCode() {
        return longHashCode(this.value);
    }
}

/**
 * {@code java.lang.Float}.
 */
export class JavaFloat extends JavaValue {
    /**
     * Constructs a float.
     *
     * @param {number} value the value, which is rounded to the precision of a float.
     */
    constructor(value) {
        super('java.lang.Float');
        this.value = Math.fround(value);
    }

    /** @return {string} the value, as {@code Float.toString} prints it. */
    toString() {
        return floatToString(this.value);
    }

    /** @return {number} {@code Float.hashCode()}. */
    hashCode() {
        return floatHashCode(this.value);
    }
}

/**
 * {@code java.lang.Double}.
 */
export class JavaDouble extends JavaValue {
    /**
     * Constructs a double.
     *
     * @param {number} value the value.
     */
    constructor(value) {
        super('java.lang.Double');
        this.value = value;
    }

    /** @return {string} the value, as {@code Double.toString} prints it. */
    toString() {
        return doubleToString(this.value);
    }

    /** @return {number} {@code Double.hashCode()}. */
    hashCode() {
        return doubleHashCode(this.value);
    }
}

/**
 * A Java array of objects.
 */
export class JavaArray extends JavaValue {
    /**
     * Constructs an array.
     *
     * @param {string} javaClass the binary name of the array class, such as "[Ljava.lang.String;".
     * @param {Array<*>} items the elements.
     */
    constructor(javaClass, items) {
        super(javaClass);
        this.items = items;
    }
}

/**
 * Returns the binary name of the Java class of a value, as {@code getClass().getName()} does.
 *
 * @param {*} value the value, not null.
 * @return {string} the binary class name.
 */
export function classNameOf(value) {
    return typeof value === 'string' ? 'java.lang.String' : value.javaClass;
}

/**
 * Formats a value as {@code String.valueOf(Object)} does.
 *
 * @param {*} value the value.
 * @return {string} the printed value.
 */
export function javaToString(value) {
    return value === null ? 'null' : String(value);
}

/**
 * Computes {@code hashCode()} of a boxed value.
 *
 * @param {*} value the value, not null.
 * @return {number} the hash code.
 */
export function javaHashCode(value) {
    if (typeof value === 'string') {
        return stringHashCode(value);
    }
    if (typeof value.hashCode === 'function') {
        return value.hashCode();
    }
    return stringHashCode(String(value));
}

export { JavaBigDecimal, JavaBigInteger };
