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
 * A nested builder class to create {@code DeprecatedAttributes} instances.
 *
 * @module
 */

/** The empty string, the value of an attribute that was not given. */
const EMPTY_STRING = '';

/**
 * Builds {@code DeprecatedAttributes}.
 */
export class Builder {
    /** Constructs a new instance. */
    constructor() {
        this.description = null;
        this.forRemoval = false;
        this.since = null;
    }

    /**
     * Builds the attributes.
     *
     * @return {DeprecatedAttributes} a new instance.
     */
    get() {
        return new DeprecatedAttributes(this.description, this.since, this.forRemoval);
    }

    /**
     * Sets the description.
     *
     * @param {?string} description the description.
     * @return {Builder} this.
     */
    setDescription(description) {
        this.description = description;
        return this;
    }

    /**
     * Sets whether the option is planned to be removed.
     *
     * @param {boolean} forRemoval whether the option is planned to be removed.
     * @return {Builder} this.
     */
    setForRemoval(forRemoval) {
        this.forRemoval = forRemoval;
        return this;
    }

    /**
     * Sets the version in which the option became deprecated.
     *
     * @param {?string} since the version.
     * @return {Builder} this.
     */
    setSince(since) {
        this.since = since;
        return this;
    }
}

/**
 * The attributes of a deprecated option: since when, whether for removal, and why.
 */
export class DeprecatedAttributes {
    /**
     * Constructs a new instance.
     *
     * @param {?string} description the description.
     * @param {?string} since the version in which the option became deprecated.
     * @param {boolean} forRemoval whether the option is planned to be removed.
     */
    constructor(description, since, forRemoval) {
        this.description = description === null ? EMPTY_STRING : description;
        this.since = since === null ? EMPTY_STRING : since;
        this.forRemoval = forRemoval;
    }

    /**
     * Creates a new builder.
     *
     * @return {Builder} a new builder.
     */
    static builder() {
        return new Builder();
    }

    /**
     * Gets the descriptive text.
     *
     * @return {string} the descriptive text.
     */
    getDescription() {
        return this.description;
    }

    /**
     * Gets the version in which the option became deprecated.
     *
     * @return {string} the version.
     */
    getSince() {
        return this.since;
    }

    /**
     * Tests whether the option is planned to be removed.
     *
     * @return {boolean} whether the option is planned to be removed.
     */
    isForRemoval() {
        return this.forRemoval;
    }

    /**
     * Prints the attributes as a sentence.
     *
     * @return {string} the printed attributes.
     */
    toString() {
        let builder = 'Deprecated';
        if (this.forRemoval) {
            builder += ' for removal';
        }
        if (this.since.length > 0) {
            builder += ` since ${this.since}`;
        }
        if (this.description.length > 0) {
            builder += `: ${this.description}`;
        }
        return builder;
    }
}

/** The default attributes, which say no more than that the option is deprecated. */
export const DEFAULT = new DeprecatedAttributes('', '', false);
