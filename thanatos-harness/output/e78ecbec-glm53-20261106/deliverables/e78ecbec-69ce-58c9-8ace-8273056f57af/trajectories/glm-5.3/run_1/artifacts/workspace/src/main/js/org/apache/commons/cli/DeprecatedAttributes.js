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
 * The deprecation attributes of an option: a description, a version label and whether the option is subject to
 * removal.
 */

/** The empty string. */
const EMPTY_STRING = '';

/**
 * Builds deprecation attributes.
 */
export class Builder {
  #description;
  #forRemoval = false;
  #since;

  /**
   * Sets the description.
   *
   * @param {string} description the description
   * @returns {Builder} this instance
   */
  setDescription(description) {
    this.#description = description;
    return this;
  }

  /**
   * Sets whether the option is subject to removal in a future version.
   *
   * @param {boolean} forRemoval whether the option is subject to removal in a future version
   * @returns {Builder} this instance
   */
  setForRemoval(forRemoval) {
    this.#forRemoval = forRemoval;
    return this;
  }

  /**
   * Sets the version in which the option became deprecated.
   *
   * @param {string} since the version in which the option became deprecated
   * @returns {Builder} this instance
   */
  setSince(since) {
    this.#since = since;
    return this;
  }

  /** Constructs the deprecation attributes this builder describes. */
  get() {
    return new DeprecatedAttributes(this.#description, this.#since, this.#forRemoval);
  }
}

/**
 * The deprecation attributes of an option. A null description or version label is kept as the empty string.
 */
export class DeprecatedAttributes {
  /** The default value for deprecation attributes. */
  static DEFAULT = new DeprecatedAttributes('', '', false);

  #description;
  #forRemoval;
  #since;

  /**
   * Constructs a new instance.
   *
   * @param {string} description the description
   * @param {string} since the version label of the deprecation
   * @param {boolean} forRemoval whether the option will be removed
   */
  constructor(description, since, forRemoval) {
    this.#description = toEmpty(description);
    this.#since = toEmpty(since);
    this.#forRemoval = forRemoval;
  }

  /** The descriptions. */
  getDescription() {
    return this.#description;
  }

  /** The version in which the option became deprecated. */
  getSince() {
    return this.#since;
  }

  /** Whether this option is subject to removal in a future version. */
  isForRemoval() {
    return this.#forRemoval;
  }

  toString() {
    let builder = 'Deprecated';
    if (this.#forRemoval) {
      builder += ' for removal';
    }
    if (this.#since.length !== 0) {
      builder += ` since ${this.#since}`;
    }
    if (this.#description.length !== 0) {
      builder += `: ${this.#description}`;
    }
    return builder;
  }
}

/** A null value becomes the empty string, as the Java constructor does. */
function toEmpty(value) {
  return value !== null && value !== undefined ? value : EMPTY_STRING;
}

/**
 * Creates a new builder.
 *
 * @returns {Builder} a new builder
 */
export function builder() {
  return new Builder();
}
