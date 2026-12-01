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
 * Deprecated attributes, the port of org.apache.commons.cli.DeprecatedAttributes.
 * The class is not called "Deprecated" to avoid clashing with the annotation of
 * the same name.
 */

/** The empty string. */
const EMPTY_STRING = '';

/**
 * Builds DeprecatedAttributes instances.
 */
export class Builder {
    constructor() {
        /** The description. */
        this.description = null;
        /** Whether this option is subject to removal in a future version. */
        this.forRemoval = false;
        /** The version in which the option became deprecated. */
        this.since = null;
    }

    /**
     * Creates the new instance.
     * @returns {DeprecatedAttributes} the new instance
     */
    get() {
        return new DeprecatedAttributes(this.description, this.since, this.forRemoval);
    }

    /**
     * Sets the description.
     * @param {?string} description the description
     * @returns {Builder} this instance
     */
    setDescription(description) {
        this.description = description;
        return this;
    }

    /**
     * Sets whether this option is subject to removal in a future version.
     * @param {boolean} forRemoval whether this is subject to removal
     * @returns {Builder} this instance
     */
    setForRemoval(forRemoval) {
        this.forRemoval = forRemoval;
        return this;
    }

    /**
     * Sets the version in which the option became deprecated.
     * @param {?string} since the version
     * @returns {Builder} this instance
     */
    setSince(since) {
        this.since = since;
        return this;
    }
}

/**
 * Deprecated attributes. Instances are immutable.
 */
export class DeprecatedAttributes {
    /**
     * Constructs a new instance.
     * @param {?string} description the description
     * @param {?string} since the version label for removal
     * @param {boolean} forRemoval whether this option will be removed
     */
    constructor(description, since, forRemoval) {
        this.description = toEmpty(description);
        this.since = toEmpty(since);
        this.forRemoval = forRemoval;
    }

    /**
     * Gets the description.
     * @returns {string} the description
     */
    getDescription() {
        return this.description;
    }

    /**
     * Gets the version in which the option became deprecated.
     * @returns {string} the version
     */
    getSince() {
        return this.since;
    }

    /**
     * Tests whether this option is subject to removal in a future version.
     * @returns {boolean} whether this option is subject to removal
     */
    isForRemoval() {
        return this.forRemoval;
    }

    /**
     * The text toString() gives.
     * @returns {string} the stringified version
     */
    toString() {
        let text = 'Deprecated';
        if (this.forRemoval) {
            text += ' for removal';
        }
        if (this.since.length > 0) {
            text += ` since ${this.since}`;
        }
        if (this.description.length > 0) {
            text += `: ${this.description}`;
        }
        return text;
    }
}

/**
 * The default value for a DeprecatedAttributes.
 * @type {DeprecatedAttributes}
 */
export const DEFAULT = new Builder().setDescription(EMPTY_STRING).setSince(EMPTY_STRING).setForRemoval(false).get();

// The public static constant of the class.
DeprecatedAttributes.DEFAULT = DEFAULT;

/**
 * Creates a new builder.
 * @returns {Builder} a new builder
 */
export function builder() {
    return new Builder();
}

/**
 * Replaces null with the empty string.
 * @param {?string} text the text
 * @returns {string} the text or the empty string
 */
function toEmpty(text) {
    return text !== null && text !== undefined ? text : EMPTY_STRING;
}
