'use strict';

const beautifier = require('js-beautify');

const { PyError } = require('./pyerror');
const pyregex = require('./pyregex');
const { codePointLength } = require('./pyutil');

// Regex used
const regexStr = String.raw`

  (?:"|')                               # Start newline delimiter

  (
    ((?:[a-zA-Z]{1,10}://|//)           # Match a scheme [a-Z]*1-10 or //
    [^"'/]{1,}\.                        # Match a domainname (any character + dot)
    [a-zA-Z]{2,}[^"']{0,})              # The domainextension and/or path

    |

    ((?:/|\.\./|\./)                    # Start with /,../,./
    [^"'><,;| *()(%%$^/\\\[\]]          # Next character can't be...
    [^"'><,;|()]{1,})                   # Rest of the characters can't be

    |

    ([a-zA-Z0-9_\-/]{1,}/               # Relative endpoint with /
    [a-zA-Z0-9_\-/.]{1,}                # Resource name
    \.(?:[a-zA-Z]{1,4}|action)          # Rest + extension (length 1-4 or action)
    (?:[\?|#][^"|']{0,}|))              # ? or # mark with parameters

    |

    ([a-zA-Z0-9_\-/]{1,}/               # REST API (no extension) with /
    [a-zA-Z0-9_\-/]{3,}                 # Proper REST endpoints usually have 3+ chars
    (?:[\?|#][^"|']{0,}|))              # ? or # mark with parameters

    |

    ([a-zA-Z0-9_\-]{1,}                 # filename
    \.(?:php|asp|aspx|jsp|json|
         action|html|js|txt|xml)        # . + extension
    (?:[\?|#][^"|']{0,}|))              # ? or # mark with parameters

  )

  (?:"|')                               # End newline delimiter

`;

const contextDelimiterStr = '\n';

/**
 * A string indexed by code point, the way Python indexes one.
 */
class PyStr {
  constructor(text) {
    this.text = text;
    this.astral = /[\uD800-\uDBFF]/.test(text);
    if (this.astral) {
      this.chars = Array.from(text);
      this.offsets = new Int32Array(text.length + 1);
      let unit = 0;
      for (let i = 0; i < this.chars.length; i += 1) {
        for (let k = 0; k < this.chars[i].length; k += 1) {
          this.offsets[unit] = i;
          unit += 1;
        }
      }
      this.offsets[unit] = this.chars.length;
    }
  }

  get length() {
    return this.astral ? this.chars.length : this.text.length;
  }

  /** content[index], raising IndexError like Python does. */
  at(index) {
    if (index < 0 || index >= this.length) {
      throw new PyError('IndexError', 'string index out of range');
    }
    return this.astral ? this.chars[index] : this.text[index];
  }

  slice(start, end) {
    if (this.astral) return this.chars.slice(start, end).join('');
    return this.text.slice(start, end);
  }

  /** Turn an index into the JavaScript string into a code point index. */
  fromUnitIndex(index) {
    return this.astral ? this.offsets[index] : index;
  }
}

/**
 * list of [link, start_index, end_index] -> [{link, context}]
 */
function getContext(listMatches, content, includeDelimiter = 0, delimiter = '\n') {
  const items = [];
  for (const [matchStr, matchStart, matchEnd] of listMatches) {
    let contextStartIndex = matchStart;
    let contextEndIndex = matchEnd;
    const delimiterLen = codePointLength(delimiter);
    const contentMaxIndex = content.length - 1;

    while (content.at(contextStartIndex) !== delimiter && contextStartIndex > 0) {
      contextStartIndex -= 1;
    }

    while (content.at(contextEndIndex) !== delimiter && contextEndIndex < contentMaxIndex) {
      contextEndIndex += 1;
    }

    const context = includeDelimiter
      ? content.slice(contextStartIndex, contextEndIndex)
      : content.slice(contextStartIndex + delimiterLen, contextEndIndex);

    items.push({ link: matchStr, context });
  }
  return items;
}

/**
 * Search content for endpoints.
 *
 * mode:       1 keeps the surrounding context in the result
 * moreRegex:  regex filtering the found endpoints
 * noDup:      drop duplicated links
 */
function parserFile(content, pattern, mode = 1, moreRegex = null, noDup = 1) {
  if (mode === 1) {
    // Beautify
    if (codePointLength(content) > 1000000) {
      content = content.split(';').join(';\r\n').split(',').join(',\r\n');
    } else {
      content = beautifier.js(content);
    }
  }

  const regex = pyregex.compile(pattern, pyregex.FLAG_VERBOSE, true);

  let items;
  if (mode === 1) {
    const text = new PyStr(content);
    const allMatches = [];
    for (const match of pyregex.finditer(regex, content)) {
      allMatches.push([
        match[1],
        text.fromUnitIndex(match.index),
        text.fromUnitIndex(match.index + match[0].length),
      ]);
    }
    items = getContext(allMatches, text, 0, contextDelimiterStr);
  } else {
    items = [];
    for (const match of pyregex.finditer(regex, content)) {
      items.push({ link: match[1] });
    }
  }

  if (noDup) {
    const allLinks = new Set();
    const noDupItems = [];
    for (const item of items) {
      if (!allLinks.has(item.link)) {
        allLinks.add(item.link);
        noDupItems.push(item);
      }
    }
    items = noDupItems;
  }

  const filteredItems = [];
  let filter = null;
  for (const item of items) {
    if (moreRegex) {
      if (filter === null) filter = pyregex.compile(moreRegex);
      if (filter.test(item.link)) filteredItems.push(item);
    } else {
      filteredItems.push(item);
    }
  }

  return filteredItems;
}

module.exports = { regexStr, parserFile };
