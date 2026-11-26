/*
  Licensed to the Apache Software Foundation (ASF) under one
  or more contributor license agreements.  See the NOTICE file distributed with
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
 * The handler of the pluggable conversion of option values: the mapping of the classes of the runtime to their
 * converters, and the default conversion when a class has no converter of its own.
 */

import { IllegalArgumentException, UnsupportedOperationException } from '../../../../internal/java/exceptions.js';
import { TYPE } from '../../../../internal/java/objects.js';
import { ParseException } from './exceptions.js';
import * as Converter from './Converter.js';

/**
 * The converters of the classes of the runtime, from the class of a value to its converter.
 *
 * @returns {Map} the converter map
 */
export function createDefaultMap() {
  const map = new Map();
  putDefaultMap(map);
  return map;
}

function putDefaultMap(map) {
  map.set(TYPE.OBJECT, Converter.OBJECT);
  map.set(TYPE.CLASS, Converter.CLASS);
  map.set(TYPE.DATE, Converter.DATE);
  map.set(TYPE.FILE, Converter.FILE);
  map.set(TYPE.PATH, Converter.PATH);
  map.set(TYPE.NUMBER, Converter.NUMBER);
  map.set(TYPE.URL, Converter.URL);
  map.set(TYPE.FILE_INPUT_STREAM, Converter.FILE_INPUT_STREAM);
  map.set(TYPE.LONG, Converter.LONG);
  map.set(TYPE.INTEGER, Converter.INTEGER);
  map.set(TYPE.SHORT, Converter.SHORT);
  map.set(TYPE.BYTE, Converter.BYTE);
  map.set(TYPE.CHARACTER, Converter.CHARACTER);
  map.set(TYPE.DOUBLE, Converter.DOUBLE);
  map.set(TYPE.FLOAT, Converter.FLOAT);
  map.set(TYPE.BIG_INTEGER, Converter.BIG_INTEGER);
  map.set(TYPE.BIG_DECIMAL, Converter.BIG_DECIMAL);
  return map;
}

/**
 * The type handler of a set of converters, which answers the converter of a class, or the default converter when the
 * class has no converter of its own.
 */
export class TypeHandler {
  #converterMap;

  /**
   * Constructs a handler from a map of converters.
   *
   * @param {Map} converterMap the converter map, from the class of a value to its converter
   */
  constructor(converterMap) {
    this.#converterMap = converterMap;
  }

  /**
   * The registered converter for the class, or the default converter when there is none.
   *
   * @param {*} clazz the class of the value
   * @returns {Function} the converter of the class, which may be {@code null} when the map holds none
   */
  getConverter(clazz) {
    return this.#converterMap.has(clazz) ? this.#converterMap.get(clazz) : Converter.DEFAULT;
  }
}

/**
 * Answers the class whose name is the given one, which the runtime must define.
 *
 * @param {string} className the class name
 * @returns {*} the class
 * @throws {ParseException} when the class could not be found
 */
export function createClass(className) {
  return createValue(className, TYPE.CLASS);
}

/**
 * Answers the date the string represents, with the format string {@code "EEE MMM dd HH:mm:ss zzz yyyy"}.
 *
 * @param {string} string the date string
 * @returns {*} the date
 */
export function createDate(string) {
  return createValueUnchecked(string, TYPE.DATE);
}

/**
 * Answers the file of the path name.
 *
 * @param {string} string the file location
 * @returns {*} the file
 */
export function createFile(string) {
  return createValueUnchecked(string, TYPE.FILE);
}

/**
 * The files of the path names, which the library does not implement.
 *
 * @param {string} string the paths to the files
 * @returns {*} never
 * @throws {UnsupportedOperationException} always
 */
export function createFiles(string) {
  throw new UnsupportedOperationException('Not yet implemented');
}

/**
 * A number from the string: a double when the string holds a decimal point, a long otherwise.
 *
 * @param {string} string the value
 * @returns {*} the number
 * @throws {ParseException} when the string is not a number
 */
export function createNumber(string) {
  return createValue(string, TYPE.NUMBER);
}

/**
 * An instance of the class the name names, which the runtime must define.
 *
 * @param {string} className the argument value
 * @returns {*} the initialized object
 * @throws {ParseException} when the class could not be found or the object could not be created
 */
export function createObject(className) {
  return createValue(className, TYPE.OBJECT);
}

/**
 * The URL the string represents.
 *
 * @param {string} string the URL string
 * @returns {*} the URL
 * @throws {ParseException} when the string is not a well-formed URL
 */
export function createURL(string) {
  return createValue(string, TYPE.URL);
}

/**
 * The value of the type the string is converted to, with the converter of the type.
 *
 * @param {string} string the command line value
 * @param {*} clazz the class representing the type of the argument
 * @returns {*} the instance of the class initialized with the value of the string
 * @throws {ParseException} when the conversion threw an error
 */
export function createValue(string, clazz) {
  try {
    return getDefault().getConverter(clazz).apply(string);
  } catch (error) {
    throw ParseException.wrap(error);
  }
}

/**
 * The value of the type the string is converted to, with the error of the conversion turned into an illegal argument
 * error, as the deprecated methods of the handler do.
 *
 * @param {string} string the command line value
 * @param {*} clazz the class representing the type of the argument
 * @returns {*} the instance of the class initialized with the value of the string
 * @throws {IllegalArgumentException} when the conversion threw an error
 */
function createValueUnchecked(string, clazz) {
  try {
    return createValue(string, clazz);
  } catch (error) {
    if (error instanceof ParseException) {
      throw new IllegalArgumentException(error.toJavaString());
    }
    throw error;
  }
}

/**
 * The opened file input stream of the file location, which the library does not implement for the file system.
 *
 * @param {string} string the file location
 * @returns {*} never
 * @throws {ParseException} always, as the file is not read
 */
export function openFile(string) {
  return createValue(string, TYPE.FILE_INPUT_STREAM);
}

/** The default handler, which holds the converters of the classes of the runtime. */
const DEFAULT = new TypeHandler(createDefaultMap());

/**
 * Answers the default type handler.
 *
 * @returns {TypeHandler} the default handler
 */
export function getDefault() {
  return DEFAULT;
}
