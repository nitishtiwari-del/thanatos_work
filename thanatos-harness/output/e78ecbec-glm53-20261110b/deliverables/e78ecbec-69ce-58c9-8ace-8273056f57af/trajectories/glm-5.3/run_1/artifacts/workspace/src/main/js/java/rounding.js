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
 * The decimal rounding the formatter applies to floating point values: it
 * rounds the shortest decimal representation of the value half up, the way
 * java.util.Formatter does.
 */

/**
 * Rounds the value whose shortest decimal representation is the given digits
 * with the given decimal point position to the place 10^de, half up.
 * @param {string} digits the digits of the shortest representation
 * @param {number} pointPos the number of digits before the decimal point
 * @param {number} de the decimal exponent of the place to round to
 * @returns {string} the digits of the rounded value, so that the rounded value
 *          is parseInt(digits) * 10^de
 */
export function roundHalfUpOnDigits(digits, pointPos, de) {
    const length = digits.length;
    // The scaled value is int(digits) * 10^k.
    const k = pointPos - length - de;
    if (k >= 0) {
        return digits + '0'.repeat(k);
    }
    const cut = length + k;
    const dropped = cut >= 0 ? digits[cut] : '0';
    if (dropped >= '5') {
        return increment(cut > 0 ? digits.slice(0, cut) : '');
    }
    return cut > 0 ? digits.slice(0, cut) : '0';
}

/**
 * Increments a digit string, carrying to the left.
 * @param {string} digits the digits to increment
 * @returns {string} the incremented digits
 */
function increment(digits) {
    if (digits.length === 0) {
        return '1';
    }
    const result = digits.split('');
    let i = result.length - 1;
    while (i >= 0 && result[i] === '9') {
        result[i] = '0';
        i -= 1;
    }
    if (i < 0) {
        result.unshift('1');
    } else {
        result[i] = String.fromCharCode(result[i].charCodeAt(0) + 1);
    }
    return result.join('');
}
