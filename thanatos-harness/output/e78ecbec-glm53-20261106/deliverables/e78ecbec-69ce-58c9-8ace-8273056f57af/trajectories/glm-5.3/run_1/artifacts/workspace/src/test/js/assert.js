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
 * The assertions the tests the Java build runs use, as one module the ports of those tests share: the equality and
 * truth of JUnit's assertions, and the errors it expects a call to throw.
 */

import { strictEqual, deepStrictEqual, ok, fail } from 'node:assert/strict';

/**
 * Asserts that two values are equal, as {@code assertEquals} does.
 *
 * @param {*} expected the expected value
 * @param {*} actual the actual value
 * @param {string} [message] the message a failure reports
 */
export function assertEquals(expected, actual, message) {
  strictEqual(actual, expected, message);
}

/**
 * Asserts that two arrays are equal, as {@code assertArrayEquals} does.
 *
 * @param {Array} expected the expected array
 * @param {Array} actual the actual array
 * @param {string} [message] the message a failure reports
 */
export function assertArrayEquals(expected, actual, message) {
  deepStrictEqual(Array.from(actual ?? []), Array.from(expected), message);
}

/**
 * Asserts that a condition holds, as {@code assertTrue} does.
 *
 * @param {*} condition the condition
 * @param {string} [message] the message a failure reports
 */
export function assertTrue(condition, message) {
  ok(condition, message);
}

/**
 * Asserts that a condition does not hold, as {@code assertFalse} does.
 *
 * @param {*} condition the condition
 * @param {string} [message] the message a failure reports
 */
export function assertFalse(condition, message) {
  ok(!condition, message);
}

/**
 * Asserts that a value is not null, as {@code assertNotNull} does.
 *
 * @param {*} value the value
 * @param {string} [message] the message a failure reports
 */
export function assertNotNull(value, message) {
  ok(value !== null && value !== undefined, message);
}

/**
 * Asserts that a value is null, as {@code assertNull} does.
 *
 * @param {*} value the value
 * @param {string} [message] the message a failure reports
 */
export function assertNull(value, message) {
  strictEqual(value, null, message ?? 'expected null');
}

/**
 * Asserts that a call throws an error of a class, as {@code assertThrows} does, and gives it to the test.
 *
 * @param {Function} type the class of the error the call is expected to throw
 * @param {Function} call the call, as a function that takes nothing
 * @param {string} [message] the message a failure reports
 * @returns {Error} the error the call threw
 */
export function assertThrows(type, call, message) {
  try {
    call();
  } catch (e) {
    ok(e instanceof type, `${message ?? 'unexpected error type'}: ${String(e)}`);
    return e;
  }
  fail(message ?? 'the call was expected to throw');
}

/**
 * Asserts that a call throws nothing, as {@code assertDoesNotThrow} does.
 *
 * @param {Function} call the call, as a function that takes nothing
 * @param {string} [message] the message a failure reports
 */
export function assertDoesNotThrow(call, message) {
  try {
    call();
  } catch (e) {
    fail(`${message ?? 'the call was expected not to throw'}: ${String(e)}`);
  }
}
