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
 * The interface of the targets the help is written to, the port of
 * org.apache.commons.cli.help.HelpAppendable: its default methods and the
 * members the implementations provide.
 */

import { format } from '../java/formatter.js';

/**
 * Appends the formatted text, the way the original's default method does.
 * @param {Object} self the implementation
 * @param {string} formatSpec the format string
 * @param {Array} args the arguments
 */
export function appendFormat(self, formatSpec, args) {
    self.append(format(formatSpec, args));
}

/**
 * Appends the formatted text as a paragraph, the way the original's default
 * method does.
 * @param {Object} self the implementation
 * @param {string} formatSpec the format string
 * @param {Array} args the arguments
 */
export function appendParagraphFormat(self, formatSpec, args) {
    self.appendParagraph(format(formatSpec, args));
}

/**
 * The members every HelpAppendable implementation has. The implementations of
 * the port provide append, appendHeader, appendList, appendParagraph,
 * appendTable and appendTitle, or inherit this module's default methods by
 * delegating to them.
 * @see appendFormat
 * @see appendParagraphFormat
 */
export const HelpAppendable = {
    appendFormat,
    appendParagraphFormat,
};
