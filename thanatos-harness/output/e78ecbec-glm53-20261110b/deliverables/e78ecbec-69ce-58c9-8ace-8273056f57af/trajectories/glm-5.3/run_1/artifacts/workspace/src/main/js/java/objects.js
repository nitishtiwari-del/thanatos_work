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
 * The java.lang.Objects behaviour the library relies on.
 */

/**
 * Whether two values are equal, the way Objects.equals compares them: two
 * nulls are equal, and otherwise the first value's equals decides, which for a
 * String is the value equality of the ported strings and for a class that does
 * not override Object.equals is the identity of the values.
 * @param {*} a the first value
 * @param {*} b the second value
 * @returns {boolean} whether the values are equal
 */
export function equals(a, b) {
    if (a === null || a === undefined) {
        return b === null || b === undefined;
    }
    if (typeof a === 'string' || typeof a === 'number' || typeof a === 'boolean') {
        // String, the boxed numbers and Boolean: the value itself.
        return a === b;
    }
    if (typeof a.equals === 'function') {
        return a.equals(b);
    }
    // Object.equals: the identity.
    return a === b;
}
