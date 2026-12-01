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
 * Thrown when more than one option in an option group has been provided.
 *
 * @module
 */

import { ParseException } from './ParseException.js';

/**
 * Thrown when more than one option in an option group has been provided.
 */
export class AlreadySelectedException extends ParseException {
    /**
     * Constructs a new exception for the option that could not be selected, or with a message of its own.
     *
     * @param {?string|import('./OptionGroup.js').OptionGroup} messageOrGroup the detail message, or the group of the
     *        option that was already selected.
     * @param {import('./Option.js').Option} [option] the option that triggered the exception.
     */
    constructor(messageOrGroup, option = null) {
        if (typeof messageOrGroup === 'string' || messageOrGroup === null) {
            super(messageOrGroup, 'org.apache.commons.cli.AlreadySelectedException');
            this.optionGroup = null;
            this.option = null;
            return;
        }
        super(`The option '${option.getKey()}' was specified but an option from this group has already been`
            + ` selected: '${messageOrGroup.getSelected()}'`, 'org.apache.commons.cli.AlreadySelectedException');
        this.optionGroup = messageOrGroup;
        this.option = option;
    }

    /**
     * Gets the option that was added to the group and triggered the exception.
     *
     * @return {?import('./Option.js').Option} the related option.
     */
    getOption() {
        return this.option;
    }

    /**
     * Gets the option group where another option has been selected.
     *
     * @return {?import('./OptionGroup.js').OptionGroup} the related option group.
     */
    getOptionGroup() {
        return this.optionGroup;
    }
}
