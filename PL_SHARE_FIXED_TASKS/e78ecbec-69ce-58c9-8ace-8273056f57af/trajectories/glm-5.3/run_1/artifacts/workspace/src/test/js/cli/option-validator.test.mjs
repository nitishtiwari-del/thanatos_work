/*
  Licensed to the Apache Software Foundation (ASF) under one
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
 * The tests of OptionValidator, ported from OptionValidatorTest: the whole
 * character grid of the original's parameterized test.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { validate, ADDITIONAL_LONG_CHARS, ADDITIONAL_OPTION_CHARS } from '../../../main/js/index.js';
import { isJavaIdentifierPart } from '../../../main/js/java/character.js';
import { IllegalArgumentException } from '../../../main/js/java/errors.js';

/** a and Ñ */
const LETTERS = 'a\u00D1';

// '\u0660' through '\u0669', Arabic-Indic digits, '\u06F0' through '\u06F9',
// Extended Arabic-Indic digits, '\u0966' through '\u096F', Devanagari digits,
// '\uFF10' through '\uFF19', Fullwidth digits
const DIGITS = '1\u0661\u06f2\u0968\uFF14';

const CURRENCY = '€$';

// this is the complete punctuation set do not modify it as Character.isJavaIdentifierPart filters
// the good and bad ones out in the setup.
const PUNCTUATION = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~";

const COMBINING_MARK = '\u0303';

const NON_SPACING_MARK = '\u0CBF';

const IDENTIFIER_IGNORABLE = '\u0000\u0001\u0002\u0003\u0004\u0005\u0006\u0007\u0008';

/**
 * Splits the characters the ADDITIONAL strings do not allow out of the
 * punctuation, the original test's setup does.
 */
function splitPunctuation() {
    const acceptable = [];
    const notAcceptable = [];
    for (const c of PUNCTUATION) {
        if (isJavaIdentifierPart(c)) {
            acceptable.push(c);
        } else {
            notAcceptable.push(c);
        }
    }
    return [acceptable.join(''), notAcceptable.join('')];
}

/**
 * The character sets the original's setup builds.
 */
function setup() {
    const [acceptablePunctuation, notAcceptablePunctuation] = splitPunctuation();
    const additionalLongChars = ADDITIONAL_LONG_CHARS;
    const additionalOptonChars = ADDITIONAL_OPTION_CHARS;

    const javaIdentifierPart = LETTERS + DIGITS + CURRENCY + acceptablePunctuation + COMBINING_MARK
        + NON_SPACING_MARK + IDENTIFIER_IGNORABLE;

    const firstChars = additionalOptonChars + javaIdentifierPart;

    let notFirst = notAcceptablePunctuation + additionalLongChars;
    for (const c of ADDITIONAL_OPTION_CHARS) {
        notFirst = notFirst.split(c).join('');
    }
    const notFirstChars = notFirst;

    const restChars = additionalLongChars + javaIdentifierPart;
    let notRest = notAcceptablePunctuation + additionalOptonChars;
    for (const c of ADDITIONAL_LONG_CHARS) {
        notRest = notRest.split(c).join('');
    }
    const notRestChars = notRest;

    return { acceptablePunctuation, notAcceptablePunctuation, additionalLongChars, additionalOptonChars,
        firstChars, notFirstChars, restChars, notRestChars };
}

const SETS = setup();

/**
 * The option names the original's parameterized test validates: the name,
 * whether it is expected to be valid, and the assertion message.
 */
function optionParameters() {
    const args = [
        ['CamelCase', true, 'Camel case error'],
        ['Snake_case', true, 'Snake case error'],
        ['_leadingUnderscore', true, 'Leading underscore error'],
        ['kabob-case', true, 'Kabob case error'],
        ['-leadingDash', false, 'Leading dash error'],
        ['lowercase', true, 'Lower case error'],
        ['UPPERCASE', true, 'Upper case error']
    ];

    // build passing test cases
    for (const c of SETS.firstChars) {
        args.push([`${c}MoreText`, true, `testing: First character '${c}'`]);
    }

    for (const c of SETS.restChars) {
        args.push([`Some${c}Text`, true, `testing: Middle character '${c}'`]);
    }

    // build failing test cases
    for (const c of SETS.notFirstChars) {
        args.push([`${c}MoreText`, false, `testing: Bad first character '${c}'`]);
    }

    for (const c of SETS.notRestChars) {
        args.push([`Some${c}Text`, false, `testing: Bad middle character '${c}'`]);
    }

    return args;
}

test('testExclusivity', () => {
    /* since we modify acceptable chars by add and removing ADDITIONAL* chars we must verify that they do not exist in the
     * base javaIdentiferPart that is used in OptionValidator to validate basic characters  */
    for (const c of ADDITIONAL_LONG_CHARS) {
        assert.ok(!isJavaIdentifierPart(c), `'${c}' should not be in 'ADDITIONAL_LONG_CHARS`);
    }
    for (const c of ADDITIONAL_OPTION_CHARS) {
        assert.ok(!isJavaIdentifierPart(c), `'${c}' should not be in 'ADDITIONAL_OPTION_CHARS`);
    }
});

for (const [str, expected, name] of optionParameters()) {
    test(`testValidate: ${JSON.stringify(name)}`, () => {
        if (expected) {
            assert.equal(validate(str), str);
        } else {
            assert.throws(() => validate(str),
                (e) => e instanceof IllegalArgumentException);
        }
    });
}
