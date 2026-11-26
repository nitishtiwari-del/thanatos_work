'use strict';

const beautifier = require('js-beautify');

const { IndexError } = require('./errors');
const pyre = require('./pyre');

/**
 * The endpoint regex, a one to one port of the original Python pattern.
 * The endpoint itself is captured by group 1.
 */
const REGEX_SOURCE = [
  '(?:"|\')', //                                 Start newline delimiter

  '(',
  '((?:[a-zA-Z]{1,10}://|//)', //                Match a scheme [a-Z]*1-10 or //
  '[^"\'/]{1,}\\.', //                           Match a domainname (any character + dot)
  '[a-zA-Z]{2,}[^"\']{0,})', //                  The domainextension and/or path

  '|',

  '((?:/|\\.\\./|\\./)', //                      Start with /,../,./
  '[^"\'><,;| *()(%%$^/\\\\\\[\\]]', //          Next character can't be...
  '[^"\'><,;|()]{1,})', //                       Rest of the characters can't be

  '|',

  '([a-zA-Z0-9_\\-/]{1,}/', //                   Relative endpoint with /
  '[a-zA-Z0-9_\\-/.]{1,}', //                    Resource name
  '\\.(?:[a-zA-Z]{1,4}|action)', //              Rest + extension (length 1-4 or action)
  '(?:[\\?|#][^"|\']{0,}|))', //                 ? or # mark with parameters

  '|',

  '([a-zA-Z0-9_\\-/]{1,}/', //                   REST API (no extension) with /
  '[a-zA-Z0-9_\\-/]{3,}', //                     Proper REST endpoints usually have 3+ chars
  '(?:[\\?|#][^"|\']{0,}|))', //                 ? or # mark with parameters

  '|',

  '([a-zA-Z0-9_\\-]{1,}', //                     filename
  '\\.(?:php|asp|aspx|jsp|json|',
  'action|html|js|txt|xml)', //                  . + extension
  '(?:[\\?|#][^"|\']{0,}|))', //                 ? or # mark with parameters

  ')',

  '(?:"|\')', //                                 End newline delimiter
].join('');

const CONTEXT_DELIMITER = '\n';

/**
 * Python style indexing: negative indices count from the end and reading past
 * the end of the string raises IndexError, like the original does.
 */
function charAt(content, index) {
  const offset = index < 0 ? content.length + index : index;
  if (offset < 0 || offset >= content.length) {
    throw new IndexError('string index out of range');
  }
  return content[offset];
}

/**
 * Pair every match with the line of `content` that surrounds it.
 *
 * matches:           list of [link, startIndex, endIndex]
 * includeDelimiter:  set to 1 to include the delimiter in the context
 */
function getContext(matches, content, includeDelimiter = 0, contextDelimiter = CONTEXT_DELIMITER) {
  const items = [];
  for (const [matchStr, matchStart, matchEnd] of matches) {
    let contextStartIndex = matchStart;
    let contextEndIndex = matchEnd;
    const delimiterLen = contextDelimiter.length;
    const contentMaxIndex = content.length - 1;

    while (charAt(content, contextStartIndex) !== contextDelimiter && contextStartIndex > 0) {
      contextStartIndex -= 1;
    }

    while (charAt(content, contextEndIndex) !== contextDelimiter && contextEndIndex < contentMaxIndex) {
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
 * Search `content` for endpoints.
 *
 * content:    string of content to be searched
 * mode:       mode of parsing. Set 1 to include surrounding contexts in the result
 * moreRegex:  Python regex (as a string) to filter the result
 * noDup:      remove duplicated links (context is NOT counted)
 *
 * Returns the list of {link, context}. The context is only present for mode 1.
 */
function parserFile(content, { mode = 1, moreRegex = null, noDup = 1 } = {}) {
  if (mode === 1) {
    // Beautify
    if (content.length > 1000000) {
      content = content.split(';').join(';\r\n').split(',').join(',\r\n');
    } else {
      content = beautifier.js(content);
    }
  }

  const regex = new RegExp(REGEX_SOURCE, 'gu');

  let items;
  if (mode === 1) {
    const allMatches = [];
    for (const m of content.matchAll(regex)) {
      allMatches.push([m[1], m.index, m.index + m[0].length]);
    }
    items = getContext(allMatches, content);
  } else {
    items = [...content.matchAll(regex)].map((m) => ({ link: m[1] }));
  }

  if (noDup) {
    // Remove duplication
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

  // Match Regex
  const filteredItems = [];
  for (const item of items) {
    if (moreRegex) {
      if (pyre.search(moreRegex, item.link)) {
        filteredItems.push(item);
      }
    } else {
      filteredItems.push(item);
    }
  }

  return filteredItems;
}

module.exports = { REGEX_SOURCE, parserFile };
