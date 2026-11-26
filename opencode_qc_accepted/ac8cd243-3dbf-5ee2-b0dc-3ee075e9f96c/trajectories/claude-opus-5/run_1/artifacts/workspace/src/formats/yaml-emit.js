/**
 * A YAML writer.
 *
 * serde_yaml emits through libyaml with unicode output and no line width limit;
 * this module follows the same scalar analysis, style selection and writers, so
 * that documents come out byte for byte the way the crate writes them.
 */

const BEST_INDENT = 2;

function isPrintable(code) {
  return (
    code === 0x0a ||
    (code >= 0x20 && code <= 0x7e) ||
    code === 0x85 ||
    (code >= 0xa0 && code <= 0xd7ff) ||
    (code >= 0xe000 && code <= 0xfffd) ||
    (code >= 0x10000 && code <= 0x10ffff)
  );
}

function isBreak(char) {
  return char === '\n' || char === '\r' || char === '\u0085' || char === '\u2028' || char === '\u2029';
}

function isSpace(char) {
  return char === ' ';
}

function isBlankOrEnd(char) {
  return char === undefined || char === ' ' || char === '\t' || isBreak(char);
}

/** The scalar analysis libyaml performs to pick a style. */
export function analyzeScalar(value) {
  const chars = [...value];
  if (chars.length === 0) {
    return {
      multiline: false,
      flowPlainAllowed: false,
      blockPlainAllowed: true,
      singleQuotedAllowed: true,
      blockAllowed: false,
      length: 0,
    };
  }
  let blockIndicators = false;
  let flowIndicators = false;
  let lineBreaks = false;
  let specialCharacters = false;
  let leadingSpace = false;
  let leadingBreak = false;
  let trailingSpace = false;
  let trailingBreak = false;
  let breakSpace = false;
  let spaceBreak = false;
  let previousSpace = false;
  let previousBreak = false;
  let precededByWhitespace = true;

  if (value.startsWith('---') || value.startsWith('...')) {
    blockIndicators = true;
    flowIndicators = true;
  }

  for (let index = 0; index < chars.length; index += 1) {
    const char = chars[index];
    const first = index === 0;
    const last = index === chars.length - 1;
    const followedByWhitespace = isBlankOrEnd(chars[index + 1]);
    if (first) {
      if ('#,[]{}&*!|>\'"%@`'.includes(char)) {
        flowIndicators = true;
        blockIndicators = true;
      }
      if (char === '?' || char === ':') {
        flowIndicators = true;
        if (followedByWhitespace) {
          blockIndicators = true;
        }
      }
      if (char === '-' && followedByWhitespace) {
        flowIndicators = true;
        blockIndicators = true;
      }
    } else {
      if (',?[]{}'.includes(char)) {
        flowIndicators = true;
      }
      if (char === ':') {
        flowIndicators = true;
        if (followedByWhitespace) {
          blockIndicators = true;
        }
      }
      if (char === '#' && precededByWhitespace) {
        flowIndicators = true;
        blockIndicators = true;
      }
    }
    if (!isPrintable(char.codePointAt(0))) {
      specialCharacters = true;
    }
    if (isBreak(char)) {
      lineBreaks = true;
    }
    if (isSpace(char)) {
      if (first) {
        leadingSpace = true;
      }
      if (last) {
        trailingSpace = true;
      }
      if (previousBreak) {
        breakSpace = true;
      }
      previousSpace = true;
      previousBreak = false;
    } else if (isBreak(char)) {
      if (first) {
        leadingBreak = true;
      }
      if (last) {
        trailingBreak = true;
      }
      if (previousSpace) {
        spaceBreak = true;
      }
      previousSpace = false;
      previousBreak = true;
    } else {
      previousSpace = false;
      previousBreak = false;
    }
    precededByWhitespace = char === ' ' || char === '\t' || isBreak(char);
  }

  const analysis = {
    multiline: lineBreaks,
    flowPlainAllowed: true,
    blockPlainAllowed: true,
    singleQuotedAllowed: true,
    blockAllowed: true,
    length: chars.length,
  };
  if (leadingSpace || leadingBreak || trailingSpace || trailingBreak) {
    analysis.flowPlainAllowed = false;
    analysis.blockPlainAllowed = false;
  }
  if (trailingSpace) {
    analysis.blockAllowed = false;
  }
  if (breakSpace) {
    analysis.flowPlainAllowed = false;
    analysis.blockPlainAllowed = false;
    analysis.singleQuotedAllowed = false;
  }
  if (spaceBreak || specialCharacters) {
    analysis.flowPlainAllowed = false;
    analysis.blockPlainAllowed = false;
    analysis.singleQuotedAllowed = false;
    analysis.blockAllowed = false;
  }
  if (lineBreaks) {
    analysis.flowPlainAllowed = false;
    analysis.blockPlainAllowed = false;
  }
  if (flowIndicators) {
    analysis.flowPlainAllowed = false;
  }
  if (blockIndicators) {
    analysis.blockPlainAllowed = false;
  }
  return analysis;
}

const DOUBLE_ESCAPES = new Map([
  [0x00, '0'],
  [0x07, 'a'],
  [0x08, 'b'],
  [0x09, 't'],
  [0x0a, 'n'],
  [0x0b, 'v'],
  [0x0c, 'f'],
  [0x0d, 'r'],
  [0x1b, 'e'],
  [0x22, '"'],
  [0x5c, '\\'],
  [0x85, 'N'],
  [0xa0, '_'],
  [0x2028, 'L'],
  [0x2029, 'P'],
]);

/** The YAML emitter, a port of the parts of libyaml that serde_yaml drives. */
export class YamlEmitter {
  constructor() {
    this.out = '';
    this.column = 0;
    this.indent = -1;
    this.indents = [];
    this.whitespace = true;
    this.indention = true;
    this.flowLevel = 0;
    this.simpleKeyContext = false;
    this.mappingContext = false;
  }

  put(text) {
    this.out += text;
    this.column += [...text].length;
  }

  putBreak() {
    this.out += '\n';
    this.column = 0;
  }

  writeIndent() {
    const indent = this.indent >= 0 ? this.indent : 0;
    if (!this.indention || this.column > indent || (this.column === indent && !this.whitespace)) {
      this.putBreak();
    }
    while (this.column < indent) {
      this.put(' ');
    }
    this.whitespace = true;
    this.indention = true;
  }

  writeIndicator(indicator, needWhitespace, isWhitespace, isIndention) {
    if (needWhitespace && !this.whitespace) {
      this.put(' ');
    }
    this.put(indicator);
    this.whitespace = isWhitespace;
    this.indention = this.indention && isIndention;
  }

  increaseIndent(flow, indentless) {
    this.indents.push(this.indent);
    if (this.indent < 0) {
      this.indent = flow ? BEST_INDENT : 0;
    } else if (!indentless) {
      this.indent += BEST_INDENT;
    }
  }

  /** Write a whole document, including the line break that closes it. */
  writeDocument(node) {
    this.writeNode(node, { sequence: false, mapping: false, simpleKey: false });
    this.writeIndent();
    return this.out;
  }

  writeNode(node, context) {
    const previous = {
      mappingContext: this.mappingContext,
      simpleKeyContext: this.simpleKeyContext,
    };
    this.mappingContext = context.mapping;
    this.simpleKeyContext = context.simpleKey;
    if (node.type === 'scalar') {
      this.increaseIndent(true, false);
      this.writeScalar(node);
      this.indent = this.indents.pop();
    } else if (node.type === 'sequence') {
      this.writeSequence(node, context);
    } else {
      this.writeMapping(node);
    }
    this.mappingContext = previous.mappingContext;
    this.simpleKeyContext = previous.simpleKeyContext;
  }

  writeScalar(node) {
    const analysis = analyzeScalar(node.value);
    const style = this.selectStyle(node.style, analysis);
    switch (style) {
      case 'plain':
        this.writePlain(node.value);
        return;
      case 'single':
        this.writeSingleQuoted(node.value);
        return;
      case 'literal':
        this.writeLiteral(node.value);
        return;
      default:
        this.writeDoubleQuoted(node.value);
    }
  }

  selectStyle(requested, analysis) {
    let style = requested === 'any' ? 'plain' : requested;
    if (this.simpleKeyContext && analysis.multiline) {
      style = 'double';
    }
    if (style === 'plain') {
      if (
        (this.flowLevel !== 0 && !analysis.flowPlainAllowed) ||
        (this.flowLevel === 0 && !analysis.blockPlainAllowed)
      ) {
        style = 'single';
      }
      if (analysis.length === 0 && (this.flowLevel !== 0 || this.simpleKeyContext)) {
        style = 'single';
      }
    }
    if (style === 'single' && !analysis.singleQuotedAllowed) {
      style = 'double';
    }
    if (style === 'literal' && (!analysis.blockAllowed || this.flowLevel !== 0 || this.simpleKeyContext)) {
      style = 'double';
    }
    return style;
  }

  writePlain(value) {
    const chars = [...value];
    if (!this.whitespace && (chars.length !== 0 || this.flowLevel !== 0)) {
      this.put(' ');
    }
    let breaks = false;
    for (let index = 0; index < chars.length; index += 1) {
      const char = chars[index];
      if (isSpace(char)) {
        this.put(char);
      } else if (isBreak(char)) {
        if (!breaks && char === '\n') {
          this.putBreak();
        }
        this.putBreak();
        this.indention = true;
        breaks = true;
      } else {
        if (breaks) {
          this.writeIndent();
        }
        this.put(char);
        this.indention = false;
        breaks = false;
      }
    }
    this.whitespace = false;
    this.indention = false;
  }

  writeSingleQuoted(value) {
    this.writeIndicator("'", true, false, false);
    const chars = [...value];
    let breaks = false;
    for (const char of chars) {
      if (isSpace(char)) {
        this.put(char);
      } else if (isBreak(char)) {
        if (!breaks && char === '\n') {
          this.putBreak();
        }
        this.putBreak();
        this.indention = true;
        breaks = true;
      } else {
        if (breaks) {
          this.writeIndent();
        }
        if (char === "'") {
          this.put("'");
        }
        this.put(char);
        this.indention = false;
        breaks = false;
      }
    }
    if (breaks) {
      this.writeIndent();
    }
    this.writeIndicator("'", false, false, false);
    this.whitespace = false;
    this.indention = false;
  }

  writeDoubleQuoted(value) {
    this.writeIndicator('"', true, false, false);
    for (const char of value) {
      const code = char.codePointAt(0);
      if (!isPrintable(code) || code === 0xfeff || isBreak(char) || char === '"' || char === '\\') {
        const escape = DOUBLE_ESCAPES.get(code);
        if (escape !== undefined) {
          this.put(`\\${escape}`);
        } else if (code <= 0xff) {
          this.put(`\\x${code.toString(16).toUpperCase().padStart(2, '0')}`);
        } else if (code <= 0xffff) {
          this.put(`\\u${code.toString(16).toUpperCase().padStart(4, '0')}`);
        } else {
          this.put(`\\U${code.toString(16).toUpperCase().padStart(8, '0')}`);
        }
      } else {
        this.put(char);
      }
    }
    this.writeIndicator('"', false, false, false);
    this.whitespace = false;
    this.indention = false;
  }

  writeBlockScalarHints(value) {
    const chars = [...value];
    if (chars.length > 0 && (isSpace(chars[0]) || isBreak(chars[0]))) {
      this.writeIndicator(String(BEST_INDENT), false, false, false);
    }
    if (chars.length === 0) {
      this.writeIndicator('-', false, false, false);
      return;
    }
    const last = chars[chars.length - 1];
    if (!isBreak(last)) {
      this.writeIndicator('-', false, false, false);
    } else if (chars.length === 1 || isBreak(chars[chars.length - 2])) {
      this.writeIndicator('+', false, false, false);
    }
  }

  writeLiteral(value) {
    this.writeIndicator('|', true, false, false);
    this.writeBlockScalarHints(value);
    this.putBreak();
    this.indention = true;
    this.whitespace = true;
    let breaks = true;
    for (const char of value) {
      if (isBreak(char)) {
        this.putBreak();
        this.indention = true;
        breaks = true;
      } else {
        if (breaks) {
          this.writeIndent();
        }
        this.put(char);
        this.indention = false;
        breaks = false;
      }
    }
  }

  writeSequence(node, context) {
    if (this.flowLevel !== 0 || node.items.length === 0) {
      this.writeFlowSequence(node);
      return;
    }
    this.increaseIndent(false, context.mapping && !this.indention);
    for (const item of node.items) {
      this.writeIndent();
      this.writeIndicator('-', true, false, true);
      this.writeNode(item, { sequence: true, mapping: false, simpleKey: false });
    }
    this.indent = this.indents.pop();
  }

  writeFlowSequence(node) {
    this.writeIndicator('[', true, true, false);
    this.flowLevel += 1;
    this.increaseIndent(true, false);
    let first = true;
    for (const item of node.items) {
      if (!first) {
        this.writeIndicator(',', false, false, false);
      }
      first = false;
      this.writeNode(item, { sequence: true, mapping: false, simpleKey: false });
    }
    this.flowLevel -= 1;
    this.indent = this.indents.pop();
    this.writeIndicator(']', false, false, false);
  }

  writeMapping(node) {
    if (this.flowLevel !== 0 || node.entries.length === 0) {
      this.writeFlowMapping(node);
      return;
    }
    this.increaseIndent(false, false);
    for (const [key, value] of node.entries) {
      this.writeIndent();
      this.writeNode(key, { sequence: false, mapping: true, simpleKey: true });
      this.writeIndicator(':', false, false, false);
      this.writeNode(value, { sequence: false, mapping: true, simpleKey: false });
    }
    this.indent = this.indents.pop();
  }

  writeFlowMapping(node) {
    this.writeIndicator('{', true, true, false);
    this.flowLevel += 1;
    this.increaseIndent(true, false);
    let first = true;
    for (const [key, value] of node.entries) {
      if (!first) {
        this.writeIndicator(',', false, false, false);
      }
      first = false;
      this.writeNode(key, { sequence: false, mapping: true, simpleKey: true });
      this.writeIndicator(':', false, false, false);
      this.writeNode(value, { sequence: false, mapping: true, simpleKey: false });
    }
    this.flowLevel -= 1;
    this.indent = this.indents.pop();
    this.writeIndicator('}', false, false, false);
  }
}
