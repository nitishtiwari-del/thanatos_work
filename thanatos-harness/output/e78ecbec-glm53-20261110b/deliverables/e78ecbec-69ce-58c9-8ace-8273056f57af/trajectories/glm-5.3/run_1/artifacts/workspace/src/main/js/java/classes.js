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
 * The class objects the library's value types belong to, the mapping of a class
 * name to its class, and Class.forName: the part of java.lang.Class the type
 * handlers need to turn a class name into a class.
 */

import { ClassNotFoundException, NullPointerException } from './errors.js';
import { JClass, JNumber, CLASS_CLASS, CLASS_BYTE, CLASS_SHORT, CLASS_INTEGER, CLASS_LONG, CLASS_FLOAT,
    CLASS_DOUBLE, CLASS_BOOLEAN, CLASS_CHARACTER, CLASS_STRING, CLASS_NUMBER, CLASS_OBJECT,
    CLASS_STRING_BUILDER, CLASS_DATE, CLASS_URL, CLASS_FILE, CLASS_FILE_INPUT_STREAM, CLASS_PATH } from './numbers.js';
import { CLASS_BIGINTEGER, CLASS_BIGDECIMAL } from './bignum.js';
import { CLASS_HASHTABLE, CLASS_PROPERTIES } from './hashtable.js';
import { UnixPath } from './file.js';

/** java.lang.CharSequence, an interface a Java String implements. */
export const CLASS_CHAR_SEQUENCE = new JClass('java.lang.CharSequence', true, (o) => typeof o === 'string');

/** java.nio.file.Path, the interface sun.nio.fs.UnixPath implements. */
export const CLASS_PATH_INTERFACE = new JClass('java.nio.file.Path', true, (o) => o instanceof UnixPath);

/** java.io.File[]. */
export const CLASS_FILE_ARRAY = new JClass('[Ljava.io.File;', false, (o) => o instanceof JNumber, true);

/** java.lang.Object[]. */
export const CLASS_OBJECT_ARRAY = new JClass('[Ljava.lang.Object;', false, (o) => false, true);

/** org.apache.commons.cli.ParseException. */
export const CLASS_PARSE_EXCEPTION = new JClass('org.apache.commons.cli.ParseException', false);

/**
 * The classes of the types a request may name, by binary name: what the
 * Class parameters of the library stand for.
 */
export const TYPE_CLASSES = new Map();
for (const [name, clazz] of [
    ['java.lang.String', CLASS_STRING],
    ['java.lang.Object', CLASS_OBJECT],
    ['java.lang.Number', CLASS_NUMBER],
    ['java.lang.Class', CLASS_CLASS],
    ['java.lang.CharSequence', CLASS_CHAR_SEQUENCE],
    ['java.lang.StringBuilder', CLASS_STRING_BUILDER],
    ['java.lang.Boolean', CLASS_BOOLEAN],
    ['java.lang.Character', CLASS_CHARACTER],
    ['java.lang.Byte', CLASS_BYTE],
    ['java.lang.Short', CLASS_SHORT],
    ['java.lang.Integer', CLASS_INTEGER],
    ['java.lang.Long', CLASS_LONG],
    ['java.lang.Float', CLASS_FLOAT],
    ['java.lang.Double', CLASS_DOUBLE],
    ['java.math.BigInteger', CLASS_BIGINTEGER],
    ['java.math.BigDecimal', CLASS_BIGDECIMAL],
    ['java.util.Date', CLASS_DATE],
    ['java.io.File', CLASS_FILE],
    ['[Ljava.io.File;', CLASS_FILE_ARRAY],
    ['java.io.FileInputStream', CLASS_FILE_INPUT_STREAM],
    ['java.nio.file.Path', CLASS_PATH_INTERFACE],
    ['java.net.URL', CLASS_URL],
]) {
    TYPE_CLASSES.set(name, clazz);
}

/**
 * The classes the port models, by name, for Class.forName. Every value the
 * type handlers build has one of these, so casting and printing report the
 * class the Java runtime would.
 */
const KNOWN_CLASSES = new Map();
for (const [name, clazz] of [
    ...TYPE_CLASSES,
    ['sun.nio.fs.UnixPath', CLASS_PATH],
    ['java.util.Hashtable', CLASS_HASHTABLE],
    ['java.util.Properties', CLASS_PROPERTIES],
    ['org.apache.commons.cli.ParseException', CLASS_PARSE_EXCEPTION],
]) {
    KNOWN_CLASSES.set(name, clazz);
}

/** The interfaces Class.forName finds, by name. */
const KNOWN_INTERFACES = new Map();
for (const name of ['java.lang.Comparable', 'java.lang.Iterable', 'java.lang.Runnable', 'java.util.Collection',
    'java.util.List', 'java.util.Map', 'java.util.Set', 'java.util.Enumeration', 'java.io.Serializable',
    'org.apache.commons.cli.Converter']) {
    KNOWN_INTERFACES.set(name, new JClass(name, true));
}

/**
 * Class.forName: returns the class with the given binary name, or throws
 * ClassNotFoundException. The classes the port models are known, as are the
 * interfaces the front end names; anything else the runtime would find raises
 * a ClassNotFoundException here, which only the non-contractual Class and Object
 * conversions observe.
 * @param {?string} name the binary name of the class
 * @returns {JClass} the class
 * @throws {ClassNotFoundException} when the class is not found
 */
export function forName(name) {
    if (name === null || name === undefined) {
        throw new NullPointerException(null);
    }
    const known = KNOWN_CLASSES.get(name);
    if (known !== undefined) {
        return known;
    }
    const knownInterface = KNOWN_INTERFACES.get(name);
    if (knownInterface !== undefined) {
        return knownInterface;
    }
    if (name !== null && name !== undefined && name.startsWith('[')) {
        return new JClass(name, false, (o) => false, true);
    }
    throw new ClassNotFoundException(name);
}

