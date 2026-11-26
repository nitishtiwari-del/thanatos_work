/**
 * JSON reading and writing with the semantics of the Jackson mapper Spring Boot configures.
 *
 * Reading keeps the source text of numbers, because Jackson coerces a number to a string by its
 * textual representation (`1.50` binds to `"1.50"`, not to `"1.5"`), and it reports every
 * failure the same way: as an unreadable message.
 */

/** A document Jackson cannot parse, or a value it cannot bind. */
export class JsonBindError extends Error {}

const WHITESPACE = new Set([' ', '\t', '\n', '\r']);

class Reader {
  #text;
  #index = 0;

  constructor(text) {
    this.#text = text;
  }

  parseDocument() {
    this.#skipWhitespace();
    if (this.#index >= this.#text.length) {
      throw new JsonBindError('No content to map due to end-of-input');
    }
    const value = this.#parseValue();
    this.#skipWhitespace();
    if (this.#index < this.#text.length) {
      throw new JsonBindError(`Unexpected trailing content at position ${this.#index}`);
    }
    return value;
  }

  #parseValue() {
    const char = this.#peek();
    switch (char) {
      case '{':
        return this.#parseObject();
      case '[':
        return this.#parseArray();
      case '"':
        return { kind: 'string', value: this.#parseString() };
      case 't':
        this.#expectWord('true');
        return { kind: 'boolean', value: true };
      case 'f':
        this.#expectWord('false');
        return { kind: 'boolean', value: false };
      case 'n':
        this.#expectWord('null');
        return { kind: 'null' };
      default:
        return this.#parseNumber();
    }
  }

  #parseObject() {
    this.#index++;
    const entries = new Map();
    this.#skipWhitespace();
    if (this.#peek() === '}') {
      this.#index++;
      return { kind: 'object', entries };
    }
    for (;;) {
      this.#skipWhitespace();
      if (this.#peek() !== '"') {
        throw new JsonBindError(`Unexpected character at position ${this.#index}: expected a field name`);
      }
      const name = this.#parseString();
      this.#skipWhitespace();
      if (this.#peek() !== ':') {
        throw new JsonBindError(`Unexpected character at position ${this.#index}: expected ':'`);
      }
      this.#index++;
      this.#skipWhitespace();
      // Duplicate field names are not rejected; the last one wins.
      entries.set(name, this.#parseValue());
      this.#skipWhitespace();
      const next = this.#peek();
      this.#index++;
      if (next === '}') {
        return { kind: 'object', entries };
      }
      if (next !== ',') {
        throw new JsonBindError(`Unexpected character at position ${this.#index}: expected ',' or '}'`);
      }
    }
  }

  #parseArray() {
    this.#index++;
    const items = [];
    this.#skipWhitespace();
    if (this.#peek() === ']') {
      this.#index++;
      return { kind: 'array', items };
    }
    for (;;) {
      this.#skipWhitespace();
      items.push(this.#parseValue());
      this.#skipWhitespace();
      const next = this.#peek();
      this.#index++;
      if (next === ']') {
        return { kind: 'array', items };
      }
      if (next !== ',') {
        throw new JsonBindError(`Unexpected character at position ${this.#index}: expected ',' or ']'`);
      }
    }
  }

  #parseString() {
    this.#index++;
    let value = '';
    for (;;) {
      if (this.#index >= this.#text.length) {
        throw new JsonBindError('Unexpected end-of-input in a string value');
      }
      const char = this.#text[this.#index++];
      if (char === '"') {
        return value;
      }
      if (char === '\\') {
        const escape = this.#text[this.#index++];
        switch (escape) {
          case '"':
          case '\\':
          case '/':
            value += escape;
            break;
          case 'b':
            value += '\b';
            break;
          case 'f':
            value += '\f';
            break;
          case 'n':
            value += '\n';
            break;
          case 'r':
            value += '\r';
            break;
          case 't':
            value += '\t';
            break;
          case 'u': {
            const hex = this.#text.slice(this.#index, this.#index + 4);
            if (!/^[0-9a-fA-F]{4}$/.test(hex)) {
              throw new JsonBindError('Invalid unicode escape sequence');
            }
            value += String.fromCharCode(Number.parseInt(hex, 16));
            this.#index += 4;
            break;
          }
          default:
            throw new JsonBindError(`Unrecognized character escape '${escape}'`);
        }
      } else if (char.charCodeAt(0) < 0x20) {
        throw new JsonBindError('Illegal unquoted character in a string value');
      } else {
        value += char;
      }
    }
  }

  #parseNumber() {
    const match = /^-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?/.exec(
      this.#text.slice(this.#index),
    );
    if (match === null || match[0].length === 0) {
      throw new JsonBindError(`Unrecognized token at position ${this.#index}`);
    }
    this.#index += match[0].length;
    return { kind: 'number', raw: match[0] };
  }

  #expectWord(word) {
    if (this.#text.startsWith(word, this.#index)) {
      this.#index += word.length;
      return;
    }
    throw new JsonBindError(`Unrecognized token at position ${this.#index}: expected '${word}'`);
  }

  #peek() {
    if (this.#index >= this.#text.length) {
      throw new JsonBindError('Unexpected end-of-input');
    }
    return this.#text[this.#index];
  }

  #skipWhitespace() {
    while (this.#index < this.#text.length && WHITESPACE.has(this.#text[this.#index])) {
      this.#index++;
    }
  }
}

/** Parses a JSON document into a value tree. */
export function readJson(text) {
  return new Reader(text).parseDocument();
}

/** Binds a JSON value to a `String` property, as Jackson's string deserializer does. */
export function bindString(value, field) {
  switch (value.kind) {
    case 'string':
      return value.value;
    case 'null':
      return null;
    case 'number':
      return value.raw;
    case 'boolean':
      return String(value.value);
    default:
      throw new JsonBindError(
        `Cannot deserialize value of type \`java.lang.String\` from ${value.kind} (field '${field}')`,
      );
  }
}

/**
 * Binds a JSON value to a `List<E>` of enum constants. A name must match a constant exactly, a
 * number selects one by ordinal, and an empty or blank string is coerced to null.
 */
export function bindEnumList(value, constants, field, type) {
  if (value.kind === 'null') {
    return null;
  }
  if (value.kind !== 'array') {
    throw new JsonBindError(
      `Cannot deserialize value of type \`java.util.List<${type}>\` from ${value.kind} (field '${field}')`,
    );
  }
  return value.items.map((item) => {
    switch (item.kind) {
      case 'string': {
        if (item.value.trim().length === 0) {
          return null;
        }
        if (!constants.includes(item.value)) {
          throw new JsonBindError(
            `Cannot deserialize value of type \`${type}\` from String "${item.value}": not one of the values accepted for Enum class`,
          );
        }
        return item.value;
      }
      case 'number': {
        const ordinal = Number(item.raw);
        if (!Number.isInteger(ordinal) || ordinal < 0 || ordinal >= constants.length) {
          throw new JsonBindError(
            `Cannot deserialize value of type \`${type}\` from number ${item.raw}: index value outside legal index range`,
          );
        }
        return constants[ordinal];
      }
      case 'null':
        return null;
      default:
        throw new JsonBindError(
          `Cannot deserialize value of type \`${type}\` from ${item.kind}`,
        );
    }
  });
}
