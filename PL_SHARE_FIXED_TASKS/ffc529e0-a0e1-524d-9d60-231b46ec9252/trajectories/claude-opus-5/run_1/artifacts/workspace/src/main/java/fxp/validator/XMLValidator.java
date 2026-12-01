/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * Ported from src/validator.js of fast-xml-parser.
 */
package fxp.validator;

import fxp.js.JS;
import fxp.js.JSArray;
import fxp.js.JSObject;
import fxp.js.JSString;
import fxp.parser.ParserUtil;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

/**
 * Validates XML text without building anything from it.
 *
 * <p>Validation returns {@code true} for a valid document and, for an invalid one, an object
 * holding the code, the message and the line and column of the first error found.</p>
 */
public final class XMLValidator {

  private XMLValidator() {
  }

  /** The error of an invalid document, thrown to leave the scan where it is. */
  private static final class Failure extends RuntimeException {

    private static final long serialVersionUID = 1L;

    /** The error object to return; the failure itself is never serialised. */
    private final transient JSObject error;

    Failure(JSObject error) {
      super(null, null, false, false);
      this.error = error;
    }
  }

  /** One opened tag that is waiting for its closing tag. */
  private record OpenTag(String tagName, int tagStartPos) {
  }

  /** One attribute token of a tag's attribute string. */
  private record Token(int startIndex, String leadingWhitespace, String name, String equalsGroup,
      boolean hasValue, String value) {
  }

  /** Where in the document something was found. */
  private record Position(int line, Integer column) {
  }

  /**
   * Validates a document.
   *
   * @param xmlData the document text
   * @param options the validator options, of which {@code allowBooleanAttributes} and
   *     {@code unpairedTags} are read
   * @return {@code true} when the document is valid, otherwise an object describing the error
   */
  public static Object validate(String xmlData, Object options) {
    JSObject built = new JSObject();
    built.put("allowBooleanAttributes", Boolean.FALSE);
    built.put("unpairedTags", new JSArray());
    JS.assign(built, options);
    try {
      return scan(xmlData, built);
    } catch (Failure failure) {
      return failure.error;
    }
  }

  private static Object scan(String text, JSObject options) {
    List<OpenTag> tags = new ArrayList<>();
    boolean tagFound = false;
    boolean reachedRoot = false;
    String xmlData = text;
    if (JSString.charIs(xmlData, 0, '\ufeff')) {
      xmlData = JSString.substr(xmlData, 1);
    }
    for (int i = 0; i < xmlData.length(); i++) {
      if (JSString.charIs(xmlData, i, '<') && JSString.charIs(xmlData, i + 1, '?')) {
        i += 2;
        i = readProcessingInstruction(xmlData, i);
      } else if (JSString.charIs(xmlData, i, '<')) {
        int tagStartPos = i;
        i++;
        if (JSString.charIs(xmlData, i, '!')) {
          i = readCommentAndCdata(xmlData, i);
          continue;
        }
        boolean closingTag = false;
        if (JSString.charIs(xmlData, i, '/')) {
          closingTag = true;
          i++;
        }
        StringBuilder name = new StringBuilder();
        for (; i < xmlData.length() && xmlData.charAt(i) != '>' && xmlData.charAt(i) != ' '
            && xmlData.charAt(i) != '\t' && xmlData.charAt(i) != '\n'
            && xmlData.charAt(i) != '\r'; i++) {
          name.append(xmlData.charAt(i));
        }
        String tagName = JSString.trim(name.toString());
        if (tagName.endsWith("/")) {
          tagName = tagName.substring(0, tagName.length() - 1);
          i--;
        }
        if (!ParserUtil.isName(tagName)) {
          String message = JSString.trim(tagName).isEmpty()
              ? "Invalid space after '<'."
              : "Tag '" + tagName + "' is an invalid name.";
          throw failure("InvalidTag", message, lineNumberForPosition(xmlData, i));
        }
        AttributeString result = readAttributeString(xmlData, i);
        if (result == null) {
          throw failure("InvalidAttr", "Attributes for '" + tagName + "' have open quote.",
              lineNumberForPosition(xmlData, i));
        }
        String attrStr = result.value();
        i = result.index();
        if (attrStr.endsWith("/")) {
          int attrStrStart = i - attrStr.length();
          attrStr = attrStr.substring(0, attrStr.length() - 1);
          JSObject invalid = validateAttributeString(attrStr, options);
          if (invalid == null) {
            tagFound = true;
          } else {
            JSObject error = (JSObject) invalid.get("err");
            throw failure(JS.toStr(error.get("code")), JS.toStr(error.get("msg")),
                lineNumberForPosition(xmlData,
                    attrStrStart + (int) JS.toNumber(error.get("line"))));
          }
        } else if (closingTag) {
          if (!result.tagClosed()) {
            throw failure("InvalidTag",
                "Closing tag '" + tagName + "' doesn't have proper closing.",
                lineNumberForPosition(xmlData, i));
          } else if (!JSString.trim(attrStr).isEmpty()) {
            throw failure("InvalidTag",
                "Closing tag '" + tagName + "' can't have attributes or invalid starting.",
                lineNumberForPosition(xmlData, tagStartPos));
          } else if (tags.isEmpty()) {
            throw failure("InvalidTag", "Closing tag '" + tagName + "' has not been opened.",
                lineNumberForPosition(xmlData, tagStartPos));
          } else {
            OpenTag opened = tags.remove(tags.size() - 1);
            if (!tagName.equals(opened.tagName())) {
              Position openPos = lineNumberForPosition(xmlData, opened.tagStartPos());
              throw failure("InvalidTag",
                  "Expected closing tag '" + opened.tagName() + "' (opened in line "
                      + openPos.line() + ", col " + openPos.column() + ") instead of closing tag '"
                      + tagName + "'.",
                  lineNumberForPosition(xmlData, tagStartPos));
            }
            if (tags.isEmpty()) {
              reachedRoot = true;
            }
          }
        } else {
          JSObject invalid = validateAttributeString(attrStr, options);
          if (invalid != null) {
            JSObject error = (JSObject) invalid.get("err");
            throw failure(JS.toStr(error.get("code")), JS.toStr(error.get("msg")),
                lineNumberForPosition(xmlData,
                    i - attrStr.length() + (int) JS.toNumber(error.get("line"))));
          }
          if (reachedRoot) {
            throw failure("InvalidXml", "Multiple possible root nodes found.",
                lineNumberForPosition(xmlData, i));
          } else if (JS.indexOf(options.get("unpairedTags"), tagName,
              "options.unpairedTags") != -1) {
            // an unpaired tag is not pushed on the stack
          } else {
            tags.add(new OpenTag(tagName, tagStartPos));
          }
          tagFound = true;
        }
        for (i++; i < xmlData.length(); i++) {
          if (xmlData.charAt(i) == '<') {
            if (JSString.charIs(xmlData, i + 1, '!')) {
              i++;
              i = readCommentAndCdata(xmlData, i);
              continue;
            } else if (JSString.charIs(xmlData, i + 1, '?')) {
              i = readProcessingInstruction(xmlData, ++i);
            } else {
              break;
            }
          } else if (xmlData.charAt(i) == '&') {
            int afterAmp = validateAmpersand(xmlData, i);
            if (afterAmp == -1) {
              throw failure("InvalidChar", "char '&' is not expected.",
                  lineNumberForPosition(xmlData, i));
            }
            i = afterAmp;
          } else {
            if (reachedRoot && !isWhiteSpace(xmlData.charAt(i))) {
              throw failure("InvalidXml", "Extra text at the end",
                  lineNumberForPosition(xmlData, i));
            }
          }
        }
        if (JSString.charIs(xmlData, i, '<')) {
          i--;
        }
      } else {
        if (isWhiteSpace(xmlData.charAt(i))) {
          continue;
        }
        throw failure("InvalidChar", "char '" + xmlData.charAt(i) + "' is not expected.",
            lineNumberForPosition(xmlData, i));
      }
    }
    if (!tagFound) {
      throw failure("InvalidXml", "Start tag expected.", new Position(1, null));
    } else if (tags.size() == 1) {
      throw failure("InvalidTag", "Unclosed tag '" + tags.get(0).tagName() + "'.",
          lineNumberForPosition(xmlData, tags.get(0).tagStartPos()));
    } else if (!tags.isEmpty()) {
      JSArray names = new JSArray();
      for (OpenTag tag : tags) {
        names.push(tag.tagName());
      }
      String printed = fxp.js.JSJson.stringify(names, null, 4);
      printed = fxp.js.regexp.StringMatching.replaceAll(printed,
          fxp.js.regexp.RegExpPattern.compile("\\r?\\n", "g"), "");
      throw failure("InvalidXml", "Invalid '" + printed + "' found.", new Position(1, 1));
    }
    return Boolean.TRUE;
  }

  /**
   * Builds the error of an invalid document.
   *
   * @param code the error code
   * @param message the message
   * @param position where the error was found
   * @return the failure to throw
   */
  private static Failure failure(String code, String message, Position position) {
    JSObject error = new JSObject();
    error.put("code", code);
    error.put("msg", message);
    error.put("line", (double) position.line());
    error.put("col", position.column() == null ? null : (double) position.column());
    JSObject wrapper = new JSObject();
    wrapper.put("err", error);
    return new Failure(wrapper);
  }

  private static boolean isWhiteSpace(char c) {
    return c == ' ' || c == '\t' || c == '\n' || c == '\r';
  }

  /**
   * Skips a processing instruction.
   *
   * @param xmlData the document
   * @param from where the instruction's name starts
   * @return the index of its last character
   */
  private static int readProcessingInstruction(String xmlData, int from) {
    int start = from;
    int i = from;
    for (; i < xmlData.length(); i++) {
      if (xmlData.charAt(i) == '?' || xmlData.charAt(i) == ' ') {
        String tagname = JSString.substr(xmlData, start, i - start);
        if (i > 5 && tagname.equals("xml")) {
          throw failure("InvalidXml",
              "XML declaration allowed only at the start of the document.",
              lineNumberForPosition(xmlData, i));
        } else if (xmlData.charAt(i) == '?' && JSString.charIs(xmlData, i + 1, '>')) {
          i++;
          break;
        }
      }
    }
    return i;
  }

  /**
   * Skips a comment, a DOCTYPE declaration or a CDATA section.
   *
   * @param xmlData the document
   * @param from the index of the {@code !}
   * @return the index of its last character
   */
  private static int readCommentAndCdata(String xmlData, int from) {
    int i = from;
    if (xmlData.length() > i + 5 && JSString.charIs(xmlData, i + 1, '-')
        && JSString.charIs(xmlData, i + 2, '-')) {
      for (i += 3; i < xmlData.length(); i++) {
        if (xmlData.charAt(i) == '-' && JSString.charIs(xmlData, i + 1, '-')
            && JSString.charIs(xmlData, i + 2, '>')) {
          i += 2;
          break;
        }
      }
    } else if (xmlData.length() > i + 8 && JSString.charIs(xmlData, i + 1, 'D')
        && JSString.charIs(xmlData, i + 2, 'O') && JSString.charIs(xmlData, i + 3, 'C')
        && JSString.charIs(xmlData, i + 4, 'T') && JSString.charIs(xmlData, i + 5, 'Y')
        && JSString.charIs(xmlData, i + 6, 'P') && JSString.charIs(xmlData, i + 7, 'E')) {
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
    } else if (xmlData.length() > i + 9 && JSString.charIs(xmlData, i + 1, '[')
        && JSString.charIs(xmlData, i + 2, 'C') && JSString.charIs(xmlData, i + 3, 'D')
        && JSString.charIs(xmlData, i + 4, 'A') && JSString.charIs(xmlData, i + 5, 'T')
        && JSString.charIs(xmlData, i + 6, 'A') && JSString.charIs(xmlData, i + 7, '[')) {
      for (i += 8; i < xmlData.length(); i++) {
        if (xmlData.charAt(i) == ']' && JSString.charIs(xmlData, i + 1, ']')
            && JSString.charIs(xmlData, i + 2, '>')) {
          i += 2;
          break;
        }
      }
    }
    return i;
  }

  /** The attribute text of a tag, and where reading it stopped. */
  private record AttributeString(String value, int index, boolean tagClosed) {
  }

  /**
   * Reads the attribute text of a tag, up to the {@code >} that is outside a quoted value.
   *
   * @param xmlData the document
   * @param from where the attributes start
   * @return the attribute text, or null when a quote is left open
   */
  private static AttributeString readAttributeString(String xmlData, int from) {
    StringBuilder attrStr = new StringBuilder();
    char startChar = 0;
    boolean tagClosed = false;
    int i = from;
    for (; i < xmlData.length(); i++) {
      char c = xmlData.charAt(i);
      if (c == '"' || c == '\'') {
        if (startChar == 0) {
          startChar = c;
        } else if (startChar == c) {
          startChar = 0;
        }
      } else if (c == '>') {
        if (startChar == 0) {
          tagClosed = true;
          break;
        }
      }
      attrStr.append(c);
    }
    if (startChar != 0) {
      return null;
    }
    return new AttributeString(attrStr.toString(), i, tagClosed);
  }

  /**
   * Splits an attribute string into tokens by one forward scan.
   *
   * @param attrStr the attribute text
   * @return the tokens, each holding what the attribute checks need
   */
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
      String leadingWs = attrStr.substring(tokenStart, i);
      int nameStart = i;
      while (i < len && !isWhiteSpace(attrStr.charAt(i)) && attrStr.charAt(i) != '=') {
        i++;
      }
      String name = attrStr.substring(nameStart, i);
      String equalsGroup = null;
      int j = i;
      while (j < len && isWhiteSpace(attrStr.charAt(j))) {
        j++;
      }
      if (j < len && attrStr.charAt(j) == '=') {
        equalsGroup = attrStr.substring(i, j + 1);
        i = j + 1;
      }
      String value = null;
      boolean hasValue = false;
      int k = i;
      while (k < len && isWhiteSpace(attrStr.charAt(k))) {
        k++;
      }
      if (k < len && (attrStr.charAt(k) == '"' || attrStr.charAt(k) == '\'')) {
        int valueStart = k + 1;
        int closeIdx = attrStr.indexOf(attrStr.charAt(k), valueStart);
        if (closeIdx != -1) {
          hasValue = true;
          value = attrStr.substring(valueStart, closeIdx);
          i = closeIdx + 1;
        }
      }
      tokens.add(new Token(tokenStart, leadingWs, name, equalsGroup, hasValue, value));
    }
    return tokens;
  }

  /**
   * Checks the attributes of one tag.
   *
   * @param attrStr the attribute text
   * @param options the validator options
   * @return null when the attributes are valid, otherwise the error object
   */
  private static JSObject validateAttributeString(String attrStr, JSObject options) {
    List<Token> tokens = scanAttributeTokens(attrStr);
    Set<String> attrNames = new HashSet<>();
    for (Token token : tokens) {
      if (token.leadingWhitespace().isEmpty()) {
        return error("InvalidAttr", "Attribute '" + token.name() + "' has no space in starting.",
            positionFromToken(token));
      } else if (token.equalsGroup() != null && !token.hasValue()) {
        return error("InvalidAttr", "Attribute '" + token.name() + "' is without value.",
            positionFromToken(token));
      } else if (token.equalsGroup() == null
          && !JS.truthy(options.get("allowBooleanAttributes"))) {
        return error("InvalidAttr", "boolean attribute '" + token.name() + "' is not allowed.",
            positionFromToken(token));
      }
      String attrName = token.name();
      if (!ParserUtil.isName(attrName)) {
        return error("InvalidAttr", "Attribute '" + attrName + "' is an invalid name.",
            positionFromToken(token));
      }
      if (!attrNames.add(attrName)) {
        return error("InvalidAttr", "Attribute '" + attrName + "' is repeated.",
            positionFromToken(token));
      }
    }
    return null;
  }

  private static JSObject error(String code, String message, int position) {
    JSObject error = new JSObject();
    error.put("code", code);
    error.put("msg", message);
    error.put("line", (double) position);
    error.put("col", null);
    JSObject wrapper = new JSObject();
    wrapper.put("err", error);
    return wrapper;
  }

  private static int positionFromToken(Token token) {
    return token.startIndex() + token.leadingWhitespace().length();
  }

  private static int validateNumberAmpersand(String xmlData, int from) {
    int i = from;
    boolean hex = false;
    if (JSString.charIs(xmlData, i, 'x')) {
      i++;
      hex = true;
    }
    for (; i < xmlData.length(); i++) {
      char c = xmlData.charAt(i);
      if (c == ';') {
        return i;
      }
      boolean digit = hex
          ? (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
          : c >= '0' && c <= '9';
      if (!digit) {
        break;
      }
    }
    return -1;
  }

  /**
   * Checks the character reference that starts at an ampersand.
   *
   * @param xmlData the document
   * @param at the index of the ampersand
   * @return the index of the semicolon, or -1 when the reference is not valid
   */
  private static int validateAmpersand(String xmlData, int at) {
    int i = at + 1;
    if (JSString.charIs(xmlData, i, ';')) {
      return -1;
    }
    if (JSString.charIs(xmlData, i, '#')) {
      i++;
      return validateNumberAmpersand(xmlData, i);
    }
    int count = 0;
    for (; i < xmlData.length(); i++, count++) {
      char c = xmlData.charAt(i);
      boolean word = (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
          || c == '_';
      if (word && count < 20) {
        continue;
      }
      if (c == ';') {
        break;
      }
      return -1;
    }
    return i;
  }

  /**
   * The line and column of a position in the document.
   *
   * @param xmlData the document
   * @param index the position
   * @return its line and column, both counted from 1
   */
  private static Position lineNumberForPosition(String xmlData, int index) {
    int line = 1;
    int lastBreak = -1;
    int end = Math.min(Math.max(index, 0), xmlData.length());
    for (int i = 0; i < end; i++) {
      if (xmlData.charAt(i) == '\n') {
        line++;
        lastBreak = i;
      }
    }
    return new Position(line, end - lastBreak);
  }
}
