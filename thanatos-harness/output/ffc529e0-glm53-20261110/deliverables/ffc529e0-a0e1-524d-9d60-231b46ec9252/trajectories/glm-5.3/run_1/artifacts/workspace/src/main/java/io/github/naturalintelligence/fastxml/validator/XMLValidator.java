// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.validator;

import io.github.naturalintelligence.fastxml.js.JsArray;
import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsRegExp;
import io.github.naturalintelligence.fastxml.js.JsStrings;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.json.JsonStringify;
import io.github.naturalintelligence.fastxml.parser.ParserUtil;

import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

/**
 * Validates an XML document: it checks the tag names, the attribute strings, the
 * processing instructions, comments, CDATA sections and character references, and it
 * reports the first error it finds with its code, message, line and column.
 */
public final class XMLValidator {

  /** One attribute token of an attribute string, as the scan produces them. */
  private static final class Token {
    int startIndex;
    String leadingWs;
    String name;
    String equalsGroup;
    boolean hasValue;
    char quoteChar;
    String value;
  }

  /** One open tag of the document, with its name and where it starts. */
  private static final class OpenTag {
    final String tagName;
    final int tagStartPos;

    OpenTag(String tagName, int tagStartPos) {
      this.tagName = tagName;
      this.tagStartPos = tagStartPos;
    }
  }

  /** The position of an error in the document. */
  private static final class Position {
    int line;
    int col = -1;

    Position(int line) {
      this.line = line;
    }

    Position(int line, int col) {
      this.line = line;
      this.col = col;
    }
  }

  private XMLValidator() {
  }

  /** Validates the XML data with the given options, which may be anything. */
  public static JsValue validate(String xmlData, JsValue optionsValue) {
    JsObject options = JsValue.object();
    options.set("allowBooleanAttributes", JsValue.FALSE);
    options.set("unpairedTags", JsValue.array());
    JsObject.assignFrom(options, optionsValue);
    String data = xmlData;
    List<OpenTag> tags = new ArrayList<>();
    boolean tagFound = false;
    boolean reachedRoot = false;
    if (!data.isEmpty() && data.charAt(0) == '\uFEFF') {
      data = data.substring(1);
    }
    int length = data.length();
    for (int i = 0; i < length; i++) {
      char current = charAt(data, i);
      if (current == '<' && charAt(data, i + 1) == '?') {
        Object pi = readPi(data, i + 2);
        if (pi instanceof JsObject) {
          return (JsValue) pi;
        }
        i = (Integer) pi;
      } else if (current == '<') {
        int tagStartPos = i;
        i++;
        if (charAt(data, i) == '!') {
          i = readCommentAndCdata(data, i);
          continue;
        }
        boolean closingTag = false;
        if (charAt(data, i) == '/') {
          closingTag = true;
          i++;
        }
        StringBuilder tagNameBuilder = new StringBuilder();
        for (; i < length && data.charAt(i) != '>' && data.charAt(i) != ' '
            && data.charAt(i) != '\t' && data.charAt(i) != '\n'
            && data.charAt(i) != '\r'; i++) {
          tagNameBuilder.append(data.charAt(i));
        }
        String tagName = JsStrings.trim(tagNameBuilder.toString());
        if (!tagName.isEmpty() && tagName.charAt(tagName.length() - 1) == '/') {
          tagName = tagName.substring(0, tagName.length() - 1);
          i--;
        }
        if (!ParserUtil.isName(tagName)) {
          String msg;
          if (JsStrings.trim(tagName).isEmpty()) {
            msg = "Invalid space after '<'.";
          } else {
            msg = "Tag '" + tagName + "' is an invalid name.";
          }
          return error("InvalidTag", msg, lineNumberForPosition(data, i));
        }
        Object result = readAttributeStr(data, i);
        if (result instanceof Boolean) {
          return error("InvalidAttr",
              "Attributes for '" + tagName + "' have open quote.",
              lineNumberForPosition(data, i));
        }
        AttributeRead read = (AttributeRead) result;
        String attrStr = read.value;
        i = read.index;
        if (!attrStr.isEmpty() && attrStr.charAt(attrStr.length() - 1) == '/') {
          int attrStrStart = i - attrStr.length();
          attrStr = attrStr.substring(0, attrStr.length() - 1);
          JsValue valid = validateAttributeString(attrStr, options);
          if (valid.isBoolean() && valid.asBoolean()) {
            tagFound = true;
          } else {
            JsObject err = valid.asObject().value("err").asObject();
            return error(err.value("code").asString(), err.value("msg").asString(),
                lineNumberForPosition(data, attrStrStart + (int) err.value("line").asNumber()));
          }
        } else if (closingTag) {
          if (!read.tagClosed) {
            return error("InvalidTag",
                "Closing tag '" + tagName + "' doesn't have proper closing.",
                lineNumberForPosition(data, i));
          } else if (!JsStrings.trim(attrStr).isEmpty()) {
            return error("InvalidTag",
                "Closing tag '" + tagName + "' can't have attributes or invalid starting.",
                lineNumberForPosition(data, tagStartPos));
          } else if (tags.isEmpty()) {
            return error("InvalidTag",
                "Closing tag '" + tagName + "' has not been opened.",
                lineNumberForPosition(data, tagStartPos));
          } else {
            OpenTag opened = tags.remove(tags.size() - 1);
            if (!tagName.equals(opened.tagName)) {
              Position openPos = lineNumberForPosition(data, opened.tagStartPos);
              return error("InvalidTag",
                  "Expected closing tag '" + opened.tagName + "' (opened in line "
                      + openPos.line + ", col " + openPos.col + ") instead of closing tag '"
                      + tagName + "'.", lineNumberForPosition(data, tagStartPos));
            }
            if (tags.isEmpty()) {
              reachedRoot = true;
            }
          }
        } else {
          JsValue valid = validateAttributeString(attrStr, options);
          if (!(valid.isBoolean() && valid.asBoolean())) {
            JsObject err = valid.asObject().value("err").asObject();
            return error(err.value("code").asString(), err.value("msg").asString(),
                lineNumberForPosition(data, i - attrStr.length()
                    + (int) err.value("line").asNumber()));
          }
          if (reachedRoot) {
            return error("InvalidXml", "Multiple possible root nodes found.",
                lineNumberForPosition(data, i));
          } else if (indexOfTag(options.value("unpairedTags"), tagName) != -1) {
            // An unpaired tag is not pushed onto the stack.
          } else {
            tags.add(new OpenTag(tagName, tagStartPos));
          }
          tagFound = true;
        }
        for (i++; i < length; i++) {
          if (data.charAt(i) == '<') {
            if (charAt(data, i + 1) == '!') {
              i++;
              i = readCommentAndCdata(data, i);
              continue;
            } else if (charAt(data, i + 1) == '?') {
              Object pi = readPi(data, i + 1);
              if (pi instanceof JsObject) {
                return (JsValue) pi;
              }
              i = (Integer) pi;
            } else {
              break;
            }
          } else if (data.charAt(i) == '&') {
            int afterAmp = validateAmpersand(data, i);
            if (afterAmp == -1) {
              return error("InvalidChar", "char '&' is not expected.",
                  lineNumberForPosition(data, i));
            }
            i = afterAmp;
          } else {
            if (reachedRoot && !isWhiteSpace(data.charAt(i))) {
              return error("InvalidXml", "Extra text at the end",
                  lineNumberForPosition(data, i));
            }
          }
        }
        if (charAt(data, i) == '<') {
          i--;
        }
      } else {
        if (isWhiteSpace(current)) {
          continue;
        }
        return error("InvalidChar", "char '" + current + "' is not expected.",
            lineNumberForPosition(data, i));
      }
    }
    if (!tagFound) {
      return error("InvalidXml", "Start tag expected.", new Position(1));
    } else if (tags.size() == 1) {
      return error("InvalidTag", "Unclosed tag '" + tags.get(0).tagName + "'.",
          lineNumberForPosition(data, tags.get(0).tagStartPos));
    } else if (!tags.isEmpty()) {
      JsArray names = JsValue.array();
      for (OpenTag tag : tags) {
        names.push(JsValue.of(tag.tagName));
      }
      String listed = JsRegExp.create("\\r?\\n", "g").replace(
          JsonStringify.stringify(names, 4), "");
      return error("InvalidXml", "Invalid '" + listed + "' found.", new Position(1, 1));
    }
    return JsValue.TRUE;
  }

  /** Returns the index of the tag in the unpaired tags option, as indexOf does. */
  private static int indexOfTag(JsValue unpairedTags, String tagName) {
    if (unpairedTags.isArray()) {
      for (int i = 0; i < unpairedTags.length(); i++) {
        JsValue member = unpairedTags.getElement(i);
        if (member.isString() && member.asString().equals(tagName)) {
          return i;
        }
      }
      return -1;
    }
    if (unpairedTags.isString()) {
      return unpairedTags.asString().indexOf(tagName);
    }
    throw JsError.typeError("options.unpairedTags.indexOf is not a function");
  }

  /** Returns true when the character is one of the four XML whitespace characters. */
  private static boolean isWhiteSpace(char value) {
    return value == ' ' || value == '\t' || value == '\n' || value == '\r';
  }

  /** Returns the character at the position, or 0 when it is out of range. */
  private static char charAt(String data, int index) {
    return index >= 0 && index < data.length() ? data.charAt(index) : '\0';
  }

  /** Builds the error object the validator returns. */
  private static JsValue error(String code, String message, Position position) {
    JsObject err = JsValue.object();
    err.set("code", JsValue.of(code));
    err.set("msg", JsValue.of(message));
    err.set("line", JsValue.of(position.line));
    err.set("col", position.col >= 0 ? JsValue.of(position.col) : JsValue.UNDEFINED);
    JsObject result = JsValue.object();
    result.set("err", err);
    return result;
  }

  /** Reads a processing instruction, returning the index after it or an error object. */
  private static Object readPi(String xmlData, int start) {
    int i = start;
    for (; i < xmlData.length(); i++) {
      char current = charAt(xmlData, i);
      if (current == '?' || current == ' ') {
        String tagname = xmlData.substring(start, i);
        if (i > 5 && "xml".equals(tagname)) {
          return error("InvalidXml",
              "XML declaration allowed only at the start of the document.",
              lineNumberForPosition(xmlData, i));
        } else if (current == '?' && charAt(xmlData, i + 1) == '>') {
          i++;
          break;
        }
      }
    }
    return i;
  }

  /** Reads a comment, DOCTYPE declaration or CDATA section, skipping its content. */
  private static int readCommentAndCdata(String xmlData, int i) {
    if (xmlData.length() > i + 5 && xmlData.charAt(i + 1) == '-'
        && xmlData.charAt(i + 2) == '-') {
      for (i += 3; i < xmlData.length(); i++) {
        if (xmlData.charAt(i) == '-' && charAt(xmlData, i + 1) == '-'
            && charAt(xmlData, i + 2) == '>') {
          i += 2;
          break;
        }
      }
    } else if (xmlData.length() > i + 8 && xmlData.charAt(i + 1) == 'D'
        && xmlData.charAt(i + 2) == 'O' && xmlData.charAt(i + 3) == 'C'
        && xmlData.charAt(i + 4) == 'T' && xmlData.charAt(i + 5) == 'Y'
        && xmlData.charAt(i + 6) == 'P' && xmlData.charAt(i + 7) == 'E') {
      int angleBracketsCount = 1;
      for (i += 8; i < xmlData.length(); i++) {
        if (xmlData.charAt(i) == '<') {
          angleBracketsCount++;
        } else if (xmlData.charAt(i) == '>') {
          angleBracketsCount--;
          if (angleBracketsCount == 0) {
            break;
          }
        }
      }
    } else if (xmlData.length() > i + 9 && xmlData.charAt(i + 1) == '['
        && xmlData.charAt(i + 2) == 'C' && xmlData.charAt(i + 3) == 'D'
        && xmlData.charAt(i + 4) == 'A' && xmlData.charAt(i + 5) == 'T'
        && xmlData.charAt(i + 6) == 'A' && xmlData.charAt(i + 7) == '[') {
      for (i += 8; i < xmlData.length(); i++) {
        if (xmlData.charAt(i) == ']' && charAt(xmlData, i + 1) == ']'
            && charAt(xmlData, i + 2) == '>') {
          i += 2;
          break;
        }
      }
    }
    return i;
  }

  /** The attribute string of a tag, where it ends and whether the tag is closed. */
  private static final class AttributeRead {
    final String value;
    final int index;
    final boolean tagClosed;

    AttributeRead(String value, int index, boolean tagClosed) {
      this.value = value;
      this.index = index;
      this.tagClosed = tagClosed;
    }
  }

  /** Reads the attribute string of a tag until its closing character. */
  private static Object readAttributeStr(String xmlData, int start) {
    StringBuilder attrStr = new StringBuilder();
    char startChar = 0;
    boolean tagClosed = false;
    int i = start;
    for (; i < xmlData.length(); i++) {
      char current = xmlData.charAt(i);
      if (current == '"' || current == '\'') {
        if (startChar == 0) {
          startChar = current;
        } else if (startChar == current) {
          startChar = 0;
        }
      } else if (current == '>') {
        if (startChar == 0) {
          tagClosed = true;
          break;
        }
      }
      attrStr.append(current);
    }
    if (startChar != 0) {
      return Boolean.FALSE;
    }
    return new AttributeRead(attrStr.toString(), i, tagClosed);
  }

  /** Splits the attribute string into its attribute tokens. */
  private static List<Token> scanAttributeTokens(String attrStr) {
    List<Token> tokens = new ArrayList<>();
    int len = attrStr.length();
    int i = 0;
    while (i < len) {
      int tokenStart = i;
      while (i < len && isWhiteSpace(attrStr.charAt(i))) {
        i++;
      }
      if (i >= len) {
        break;
      }
      if (attrStr.charAt(i) == '=') {
        i = tokenStart + 1;
        continue;
      }
      Token token = new Token();
      token.startIndex = tokenStart;
      token.leadingWs = attrStr.substring(tokenStart, i);
      int nameStart = i;
      while (i < len && !isWhiteSpace(attrStr.charAt(i)) && attrStr.charAt(i) != '=') {
        i++;
      }
      token.name = attrStr.substring(nameStart, i);
      int j = i;
      while (j < len && isWhiteSpace(attrStr.charAt(j))) {
        j++;
      }
      if (j < len && attrStr.charAt(j) == '=') {
        token.equalsGroup = attrStr.substring(i, j + 1);
        i = j + 1;
      }
      int k = i;
      while (k < len && isWhiteSpace(attrStr.charAt(k))) {
        k++;
      }
      if (k < len && (attrStr.charAt(k) == '"' || attrStr.charAt(k) == '\'')) {
        int valueStart = k + 1;
        int closeIdx = attrStr.indexOf(attrStr.charAt(k), valueStart);
        if (closeIdx != -1) {
          token.quoteChar = attrStr.charAt(k);
          token.value = attrStr.substring(valueStart, closeIdx);
          token.hasValue = true;
          i = closeIdx + 1;
        }
      }
      tokens.add(token);
    }
    return tokens;
  }

  /** Validates an attribute string, returning true or an error object. */
  private static JsValue validateAttributeString(String attrStr, JsObject options) {
    List<Token> matches = scanAttributeTokens(attrStr);
    Set<String> attrNames = new HashSet<>();
    boolean allowBooleanAttributes = options.value("allowBooleanAttributes").truthy();
    for (Token match : matches) {
      if (match.leadingWs.length() == 0) {
        return error("InvalidAttr",
            "Attribute '" + match.name + "' has no space in starting.",
            new Position(match.startIndex + match.leadingWs.length()));
      } else if (match.equalsGroup != null && !match.hasValue) {
        return error("InvalidAttr",
            "Attribute '" + match.name + "' is without value.",
            new Position(match.startIndex + match.leadingWs.length()));
      } else if (match.equalsGroup == null && !allowBooleanAttributes) {
        return error("InvalidAttr",
            "boolean attribute '" + match.name + "' is not allowed.",
            new Position(match.startIndex + match.leadingWs.length()));
      }
      String attrName = match.name;
      if (!ParserUtil.isName(attrName)) {
        return error("InvalidAttr",
            "Attribute '" + attrName + "' is an invalid name.",
            new Position(match.startIndex + match.leadingWs.length()));
      }
      if (!attrNames.contains(attrName)) {
        attrNames.add(attrName);
      } else {
        return error("InvalidAttr", "Attribute '" + attrName + "' is repeated.",
            new Position(match.startIndex + match.leadingWs.length()));
      }
    }
    return JsValue.TRUE;
  }

  /** Validates a numeric character reference, returning the index of its semicolon. */
  private static int validateNumberAmpersand(String xmlData, int start) {
    int i = start;
    boolean hex = false;
    if (charAt(xmlData, i) == 'x') {
      i++;
      hex = true;
    }
    for (; i < xmlData.length(); i++) {
      if (xmlData.charAt(i) == ';') {
        return i;
      }
      char current = xmlData.charAt(i);
      boolean digit = current >= '0' && current <= '9';
      boolean hexDigit = hex && ((current >= 'a' && current <= 'f')
          || (current >= 'A' && current <= 'F'));
      if (!(digit || hexDigit)) {
        break;
      }
    }
    return -1;
  }

  /** Validates an entity reference, returning the index of its semicolon or -1. */
  private static int validateAmpersand(String xmlData, int start) {
    int i = start + 1;
    if (charAt(xmlData, i) == ';') {
      return -1;
    }
    if (charAt(xmlData, i) == '#') {
      i++;
      return validateNumberAmpersand(xmlData, i);
    }
    int count = 0;
    for (; i < xmlData.length(); i++, count++) {
      char current = xmlData.charAt(i);
      if (isWordChar(current) && count < 20) {
        continue;
      }
      if (current == ';') {
        break;
      }
      return -1;
    }
    return i;
  }

  /** Returns true when the character is one the \w class matches. */
  private static boolean isWordChar(char value) {
    return (value >= '0' && value <= '9') || (value >= 'a' && value <= 'z')
        || (value >= 'A' && value <= 'Z') || value == '_';
  }

  /** Returns the line and column of the character at the index. */
  private static Position lineNumberForPosition(String xmlData, int index) {
    List<String> lines = JsRegExp.create("\\r?\\n", "").split(
        xmlData.substring(0, Math.max(0, Math.min(index, xmlData.length()))),
        Integer.MAX_VALUE);
    String last = lines.get(lines.size() - 1);
    return new Position(lines.size(), last.length() + 1);
  }
}
