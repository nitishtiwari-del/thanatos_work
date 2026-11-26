'use strict';
/*
 * string.Template with substitute(): the placeholder syntax the tool needs
 * ($name, ${name}, $$) and the KeyError/ValueError CPython reports.
 */

const { PyError, pyRepr } = require('./pycompat');

// CPython's _re pattern for string.Template, with the (?a:...) groups
// expanded so it works as a JavaScript regular expression.  Template uses
// the IGNORECASE flag, so $Content is a placeholder too.
const MATCH_RE = new RegExp(
  '\\$(?:' +
    '(?<escaped>\\$)' +
    '|(?<named>[_a-z][_a-z0-9]*)' +
    '|\\{(?<braced>[_a-z][_a-z0-9]*)\\}' +
    '|(?<invalid>)' +
  ')', 'gim');

class Template {
  constructor(template) {
    this.template = template;
  }

  /** Template.substitute(mapping, **kwds) */
  substitute(mapping, kwds) {
    const combined = Object.assign({}, mapping, kwds);
    let index = 0;
    let out = '';
    for (const match of this.template.matchAll(MATCH_RE)) {
      out += this.template.slice(index, match.index);
      index = match.index + match[0].length;
      if (match.groups.escaped !== undefined) {
        out += '$';
      } else if (match.groups.named !== undefined) {
        out += this.convert(match.groups.named, combined);
      } else if (match.groups.braced !== undefined) {
        out += this.convert(match.groups.braced, combined);
      } else {
        // An invalid placeholder: the group is empty, right after the '$'.
        this.invalidPlaceholder(match.index + 1);
      }
    }
    out += this.template.slice(index);
    return out;
  }

  convert(name, mapping) {
    if (!Object.prototype.hasOwnProperty.call(mapping, name)) {
      // str(KeyError) is the repr of its argument.
      throw new PyError('KeyError', pyRepr(name));
    }
    return String(mapping[name]);
  }

  /** The ValueError for an invalid placeholder, with CPython's line/col. */
  invalidPlaceholder(index) {
    const before = this.template.slice(0, index);
    const lines = before.split(/(?<=\n)/);
    let lineno;
    let colno;
    if (lines.length === 0) {
      lineno = 1;
      colno = 1;
    } else {
      lineno = lines.length;
      colno = index - lines.slice(0, -1).join('').length;
    }
    throw new PyError('ValueError',
      'Invalid placeholder in string: line ' + lineno + ', col ' + colno);
  }
}

module.exports = { Template };
