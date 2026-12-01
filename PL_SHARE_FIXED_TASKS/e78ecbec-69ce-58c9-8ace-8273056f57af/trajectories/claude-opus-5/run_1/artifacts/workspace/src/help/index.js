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
 * Provides the classes that print the help of a command line: the formatter that lays the options out, the appendable
 * that writes the parts of a help page and the styles they use.
 *
 * @module
 */

export * as Util from './Util.js';
export { AbstractHelpFormatter, DEFAULT_COMPARATOR, DEFAULT_OPTION_GROUP_SEPARATOR } from './AbstractHelpFormatter.js';
export { Alignment, TextStyle, UNSET_MAX_WIDTH } from './TextStyle.js';
export { FilterHelpAppendable } from './FilterHelpAppendable.js';
export { HelpAppendable } from './HelpAppendable.js';
export { HelpFormatter } from './HelpFormatter.js';
export { OptionFormatter } from './OptionFormatter.js';
export { TableDefinition } from './TableDefinition.js';
export { TextHelpAppendable, indexOfWrap } from './TextHelpAppendable.js';
