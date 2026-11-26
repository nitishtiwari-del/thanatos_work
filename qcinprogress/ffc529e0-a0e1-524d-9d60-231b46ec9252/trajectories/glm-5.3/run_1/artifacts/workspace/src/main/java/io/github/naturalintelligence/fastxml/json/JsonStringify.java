// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.json;

import io.github.naturalintelligence.fastxml.js.JsArray;
import io.github.naturalintelligence.fastxml.js.JsNumbers;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;

import java.util.List;
import java.util.function.BiFunction;

/**
 * A JSON serialiser matching JavaScript's JSON.stringify: the same property order, the
 * same treatment of undefined, functions, numbers and lone surrogates, and the same
 * optional replacer and indentation.
 */
public final class JsonStringify {

  /** Replaces a value with another before it is serialised, as a replacer function does. */
  private final BiFunction<String, JsValue, JsValue> replacer;

  private final String indent;

  /** Whether objects carrying XML metadata are written with one more member. */
  private final boolean metadata;

  private JsonStringify(BiFunction<String, JsValue, JsValue> replacer, String indent,
      boolean metadata) {
    this.replacer = replacer;
    this.indent = indent;
    this.metadata = metadata;
  }

  /** Serialises the value as JSON.stringify(value) does. */
  public static String stringify(JsValue value) {
    return new JsonStringify(null, null, false).serialize(value, "");
  }

  /** Serialises the value as JSON.stringify(value, replacer) does. */
  public static String stringify(JsValue value, BiFunction<String, JsValue, JsValue> replacer) {
    return new JsonStringify(replacer, null, false).serialize(value, "");
  }

  /** Serialises the value as JSON.stringify(value, null, spaces) does. */
  public static String stringify(JsValue value, int spaces) {
    String indent = spaces > 0 ? " ".repeat(spaces) : null;
    return new JsonStringify(null, indent, false).serialize(value, "");
  }

  /**
   * Serialises the value the way the command's responses are serialised: objects carrying
   * XML metadata are written with one more member holding it.
   */
  public static String stringifyWithMetadata(JsValue value) {
    return new JsonStringify(null, null, true).serialize(value, "");
  }

  /** Serialises the root value, or null when JSON.stringify leaves it out. */
  public static String stringifyOrUndefined(JsValue value, int spaces) {
    String indent = spaces > 0 ? " ".repeat(spaces) : null;
    if (value == null || value.isUndefined() || value.isFunction()) {
      return null;
    }
    return new JsonStringify(null, indent, false).serialize(value, "");
  }

  /** Serialises the root value. */
  private String serialize(JsValue value, String key) {
    StringBuilder sb = new StringBuilder();
    writeValue(value, key, sb, 0);
    return sb.toString();
  }

  /** Applies the replacer, if any, to a value under the given key. */
  private JsValue applyReplacer(String key, JsValue value) {
    if (replacer == null) {
      return value;
    }
    return replacer.apply(key, value);
  }

  private void writeValue(JsValue value, String key, StringBuilder sb, int depth) {
    JsValue replaced = applyReplacer(key, value);
    writeReplaced(replaced, sb, depth);
  }

  private void writeReplaced(JsValue value, StringBuilder sb, int depth) {
    if (value == null || value.isUndefined() || value.isFunction()) {
      sb.append("null");
      return;
    }
    if (value.isNull()) {
      sb.append("null");
      return;
    }
    if (value.isBoolean()) {
      sb.append(value.asBoolean() ? "true" : "false");
      return;
    }
    if (value.isNumber()) {
      double number = value.asNumber();
      if (number != number || number == Double.POSITIVE_INFINITY
          || number == Double.NEGATIVE_INFINITY) {
        sb.append("null");
        return;
      }
      sb.append(JsNumbers.numberToString(number));
      return;
    }
    if (value.isString()) {
      writeString(value.asString(), sb);
      return;
    }
    if (value.isArray()) {
      writeArray(value.asArray(), sb, depth);
      return;
    }
    if (value.isObject()) {
      writeObject(value.asObject(), sb, depth);
      return;
    }
    // Host values such as regular expressions and matchers convert to their string form.
    writeString(value.toDisplayString(), sb);
  }

  private void writeArray(JsArray array, StringBuilder sb, int depth) {
    if (array.isEmpty()) {
      sb.append("[]");
      return;
    }
    String gap = indent != null ? "\n" + indent.repeat(depth + 1) : "";
    String closing = indent != null ? "\n" + indent.repeat(depth) : "";
    sb.append('[');
    for (int i = 0; i < array.size(); i++) {
      if (i > 0) {
        sb.append(',');
        if (indent == null) {
          // JSON.stringify writes no space between array elements.
        }
      }
      sb.append(gap);
      JsValue element = applyReplacer(Integer.toString(i), array.at(i));
      if (element == null || element.isUndefined() || element.isFunction()) {
        sb.append("null");
      } else {
        writeReplaced(element, sb, depth + 1);
      }
    }
    sb.append(closing).append(']');
  }

  private void writeObject(JsObject object, StringBuilder sb, int depth) {
    List<String> keys = object.keys();
    int written = 0;
    StringBuilder inner = new StringBuilder();
    String gap = indent != null ? "\n" + indent.repeat(depth + 1) : "";
    for (String key : keys) {
      JsValue property = object.value(key);
      JsValue element = applyReplacer(key, property);
      if (element == null || element.isUndefined() || element.isFunction()) {
        continue;
      }
      if (written > 0) {
        inner.append(',');
        if (indent == null) {
          // No space between members.
        }
      }
      inner.append(gap);
      writeString(key, inner);
      inner.append(':');
      if (indent != null) {
        inner.append(' ');
      }
      writeReplaced(element, inner, depth + 1);
      written++;
    }
    if (metadata && object.hasXmlMetadata()) {
      if (written > 0) {
        inner.append(',');
      }
      inner.append(gap);
      inner.append("\"@@xmlMetadata\":");
      if (indent != null) {
        inner.append(' ');
      }
      writeReplaced(object.getXmlMetadata(), inner, depth + 1);
      written++;
    }
    if (written == 0) {
      sb.append("{}");
      return;
    }
    sb.append('{').append(inner);
    if (indent != null) {
      sb.append("\n").append(indent.repeat(depth));
    }
    sb.append('}');
  }

  /** Writes a JSON string, escaping it so that it is well formed, lone surrogates included. */
  private void writeString(String text, StringBuilder sb) {
    sb.append('"');
    for (int i = 0; i < text.length(); i++) {
      char c = text.charAt(i);
      switch (c) {
        case '"': sb.append("\\\""); break;
        case '\\': sb.append("\\\\"); break;
        case '\b': sb.append("\\b"); break;
        case '\f': sb.append("\\f"); break;
        case '\n': sb.append("\\n"); break;
        case '\r': sb.append("\\r"); break;
        case '\t': sb.append("\\t"); break;
        default:
          if (c < 0x20) {
            sb.append(String.format("\\u%04x", (int) c));
          } else if (c >= 0xD800 && c <= 0xDFFF) {
            if (Character.isHighSurrogate(c) && i + 1 < text.length()
                && Character.isLowSurrogate(text.charAt(i + 1))) {
              sb.append(c);
            } else if (Character.isLowSurrogate(c) && i > 0
                && Character.isHighSurrogate(text.charAt(i - 1))) {
              sb.append(c);
            } else {
              sb.append(String.format("\\u%04x", (int) c));
            }
          } else {
            sb.append(c);
          }
          break;
      }
    }
    sb.append('"');
  }
}
