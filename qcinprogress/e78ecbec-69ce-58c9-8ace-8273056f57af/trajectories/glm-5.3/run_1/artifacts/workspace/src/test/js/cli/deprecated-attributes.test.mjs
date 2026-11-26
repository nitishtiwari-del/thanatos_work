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
 * The tests of DeprecatedAttributes, ported from DeprecatedAttributesTest.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { DeprecatedAttributes, deprecatedAttributesBuilder } from '../../../main/js/index.js';

test('testBuilderNonDefaults', () => {
    const value = deprecatedAttributesBuilder()
        .setDescription('Use Bar instead!')
        .setForRemoval(true)
        .setSince('2.0')
        .get();
    assert.equal(value.getDescription(), 'Use Bar instead!');
    assert.equal(value.getSince(), '2.0');
    assert.equal(value.isForRemoval(), true);
});

test('testBuilderNonDefaultsToString', () => {
    assert.equal('Deprecated for removal since 2.0: Use Bar instead!', deprecatedAttributesBuilder()
        .setDescription('Use Bar instead!')
        .setForRemoval(true)
        .setSince('2.0')
        .get().toString());
    assert.equal('Deprecated for removal: Use Bar instead!', deprecatedAttributesBuilder()
        .setDescription('Use Bar instead!')
        .setForRemoval(true)
        .get().toString());
    assert.equal('Deprecated since 2.0: Use Bar instead!', deprecatedAttributesBuilder()
        .setDescription('Use Bar instead!')
        .setSince('2.0')
        .get().toString());
    assert.equal('Deprecated: Use Bar instead!', deprecatedAttributesBuilder()
        .setDescription('Use Bar instead!')
        .get().toString());
});

test('testDefaultBuilder', () => {
    const defaultValue = deprecatedAttributesBuilder().get();
    assert.equal(DeprecatedAttributes.DEFAULT.getDescription(), defaultValue.getDescription());
    assert.equal(DeprecatedAttributes.DEFAULT.getSince(), defaultValue.getSince());
    assert.equal(DeprecatedAttributes.DEFAULT.isForRemoval(), defaultValue.isForRemoval());
});

test('testDefaultToString', () => {
    assert.equal(DeprecatedAttributes.DEFAULT.toString(), 'Deprecated');
});
