/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * Ported from src/xmlparser/DocTypeReader.js of fast-xml-parser.
 */
package fxp.parser;

import fxp.deps.xmlnaming.XmlNaming;
import fxp.js.JS;
import fxp.js.JSError;
import fxp.js.JSObject;
import fxp.js.JSString;

/**
 * Reads a DOCTYPE declaration and collects the internal entities it declares.
 *
 * <p>External and parameter entities are refused; element, attribute list and notation
 * declarations are parsed only far enough to be skipped.</p>
 */
public final class DocTypeReader {

  private final Object options;
  private final boolean suppressValidationErr;
  private double xmlVersion;

  /**
   * Creates a reader.
   *
   * @param options the normalized {@code processEntities} options, whose limits it enforces
   */
  public DocTypeReader(Object options) {
    this.options = options;
    this.suppressValidationErr = !JS.truthy(options);
    this.xmlVersion = 1.0;
  }

  /**
   * Sets the XML version the name productions follow.
   *
   * @param version the version, 1.1 or anything else for 1.0
   */
  public void setXmlVersion(Object version) {
    this.xmlVersion = version == null ? 1.0 : JS.toNumber(version);
  }

  /**
   * What a DOCTYPE declaration yielded.
   *
   * @param entities the entities it declares
   * @param index the index of its closing bracket
   */
  public record Result(JSObject entities, int index) {
  }

  /**
   * Reads a DOCTYPE declaration.
   *
   * @param xmlData the document
   * @param from the index of the {@code <}
   * @return the entities it declares and the index of its closing {@code >}
   */
  public Result readDocType(String xmlData, int from) {
    JSObject entities = JSObject.withoutPrototype();
    double entityCount = 0;
    int i = from;
    if (JSString.charIs(xmlData, i + 3, 'O') && JSString.charIs(xmlData, i + 4, 'C')
        && JSString.charIs(xmlData, i + 5, 'T') && JSString.charIs(xmlData, i + 6, 'Y')
        && JSString.charIs(xmlData, i + 7, 'P') && JSString.charIs(xmlData, i + 8, 'E')) {
      i = i + 9;
      int angleBracketsCount = 1;
      boolean hasBody = false;
      boolean comment = false;
      char quoteChar = 0;
      for (; i < xmlData.length(); i++) {
        char c = xmlData.charAt(i);
        if (quoteChar != 0) {
          if (c == quoteChar) {
            quoteChar = 0;
          }
          continue;
        }
        if (!hasBody && !comment && (c == '"' || c == '\'')) {
          quoteChar = c;
          continue;
        }
        if (c == '<' && !comment) {
          if (hasBody && hasSeq(xmlData, "!ENTITY", i)) {
            i += 7;
            EntityExp entity = readEntityExp(xmlData, i + 1);
            i = entity.index();
            if (entity.value().indexOf('&') == -1) {
              Object maxEntityCount = JS.getProperty(options, "maxEntityCount");
              if (!JS.strictEquals(JS.getProperty(options, "enabled"), Boolean.FALSE)
                  && maxEntityCount != null && maxEntityCount != fxp.js.JSNull.NULL
                  && JS.greaterOrEqual(entityCount, maxEntityCount)) {
                throw JSError.error("Entity count (" + fxp.js.JSNumber.toString(entityCount + 1)
                    + ") exceeds maximum allowed (" + JS.toStr(maxEntityCount) + ")");
              }
              entities.put(entity.name(), entity.value());
              entityCount++;
            }
          } else if (hasBody && hasSeq(xmlData, "!ELEMENT", i)) {
            i += 8;
            i = readElementExp(xmlData, i + 1);
          } else if (hasBody && hasSeq(xmlData, "!ATTLIST", i)) {
            i += 8;
          } else if (hasBody && hasSeq(xmlData, "!NOTATION", i)) {
            i += 9;
            i = readNotationExp(xmlData, i + 1);
          } else if (hasSeq(xmlData, "!--", i)) {
            comment = true;
          } else {
            throw JSError.error("Invalid DOCTYPE");
          }
          angleBracketsCount++;
        } else if (c == '>') {
          if (comment) {
            if (JSString.charIs(xmlData, i - 1, '-') && JSString.charIs(xmlData, i - 2, '-')) {
              comment = false;
              angleBracketsCount--;
            }
          } else {
            angleBracketsCount--;
          }
          if (angleBracketsCount == 0) {
            break;
          }
        } else if (c == '[') {
          hasBody = true;
        }
      }
      if (quoteChar != 0 || angleBracketsCount != 0) {
        throw JSError.error("Unclosed DOCTYPE");
      }
    } else {
      throw JSError.error("Invalid Tag instead of DOCTYPE");
    }
    return new Result(entities, i);
  }

  /** One entity declaration: its name, its value and where reading it stopped. */
  private record EntityExp(String name, String value, int index) {
  }

  /**
   * Reads one {@code <!ENTITY>} declaration.
   *
   * @param xmlData the document
   * @param from the index after the keyword
   * @return the entity and where reading it stopped
   */
  private EntityExp readEntityExp(String xmlData, int from) {
    int i = skipWhitespace(xmlData, from);
    int startIndex = i;
    while (i < xmlData.length() && !isWhitespace(xmlData.charAt(i)) && xmlData.charAt(i) != '"'
        && xmlData.charAt(i) != '\'') {
      i++;
    }
    String entityName = xmlData.substring(startIndex, i);
    validateEntityName(entityName);
    i = skipWhitespace(xmlData, i);
    if (!suppressValidationErr) {
      if (JSString.toUpperCase(JSString.substring(xmlData, i, i + 6)).equals("SYSTEM")) {
        throw JSError.error("External entities are not supported");
      } else if (JSString.charIs(xmlData, i, '%')) {
        throw JSError.error("Parameter entities are not supported");
      }
    }
    Identifier value = readIdentifierVal(xmlData, i, "entity");
    Object maxEntitySize = JS.getProperty(options, "maxEntitySize");
    if (!JS.strictEquals(JS.getProperty(options, "enabled"), Boolean.FALSE)
        && maxEntitySize != null && maxEntitySize != fxp.js.JSNull.NULL
        && JS.greaterThan((double) value.value().length(), maxEntitySize)) {
      throw JSError.error("Entity \"" + entityName + "\" size (" + value.value().length()
          + ") exceeds maximum allowed size (" + JS.toStr(maxEntitySize) + ")");
    }
    return new EntityExp(entityName, value.value(), value.index() - 1);
  }

  /**
   * Reads one {@code <!NOTATION>} declaration.
   *
   * @param xmlData the document
   * @param from the index after the keyword
   * @return the index of its last character
   */
  private int readNotationExp(String xmlData, int from) {
    int i = skipWhitespace(xmlData, from);
    int startIndex = i;
    while (i < xmlData.length() && !isWhitespace(xmlData.charAt(i))) {
      i++;
    }
    String notationName = xmlData.substring(startIndex, i);
    if (!suppressValidationErr) {
      validateEntityName(notationName);
    }
    i = skipWhitespace(xmlData, i);
    String identifierType = JSString.toUpperCase(JSString.substring(xmlData, i, i + 6));
    if (!suppressValidationErr && !identifierType.equals("SYSTEM")
        && !identifierType.equals("PUBLIC")) {
      throw JSError.error("Expected SYSTEM or PUBLIC, found \"" + identifierType + "\"");
    }
    i += identifierType.length();
    i = skipWhitespace(xmlData, i);
    if (identifierType.equals("PUBLIC")) {
      Identifier publicIdentifier = readIdentifierVal(xmlData, i, "publicIdentifier");
      i = publicIdentifier.index();
      i = skipWhitespace(xmlData, i);
      if (JSString.charIs(xmlData, i, '"') || JSString.charIs(xmlData, i, '\'')) {
        i = readIdentifierVal(xmlData, i, "systemIdentifier").index();
      }
    } else if (identifierType.equals("SYSTEM")) {
      Identifier systemIdentifier = readIdentifierVal(xmlData, i, "systemIdentifier");
      i = systemIdentifier.index();
      if (!suppressValidationErr && !JS.truthy(systemIdentifier.value())) {
        throw JSError.error("Missing mandatory system identifier for SYSTEM notation");
      }
    }
    return i - 1;
  }

  /** One quoted identifier: its text and where reading it stopped. */
  private record Identifier(int index, String value) {
  }

  /**
   * Reads a quoted value.
   *
   * @param xmlData the document
   * @param from the index of the opening quote
   * @param type what is being read, for the error message
   * @return the value and the index after the closing quote
   */
  private Identifier readIdentifierVal(String xmlData, int from, String type) {
    int i = from;
    String startChar = JSString.charAt(xmlData, i);
    if (!"\"".equals(startChar) && !"'".equals(startChar)) {
      throw JSError.error("Expected quoted string, found \"" + JS.toStr(startChar) + "\"");
    }
    i++;
    int startIndex = i;
    while (i < xmlData.length() && xmlData.charAt(i) != startChar.charAt(0)) {
      i++;
    }
    String identifierVal = xmlData.substring(startIndex, i);
    if (!JSString.charIs(xmlData, i, startChar.charAt(0))) {
      throw JSError.error("Unterminated " + type + " value");
    }
    i++;
    return new Identifier(i, identifierVal);
  }

  /**
   * Reads one {@code <!ELEMENT>} declaration.
   *
   * @param xmlData the document
   * @param from the index after the keyword
   * @return the index of its last character
   */
  private int readElementExp(String xmlData, int from) {
    int i = skipWhitespace(xmlData, from);
    int startIndex = i;
    while (i < xmlData.length() && !isWhitespace(xmlData.charAt(i))) {
      i++;
    }
    String elementName = xmlData.substring(startIndex, i);
    if (!suppressValidationErr && !XmlNaming.qName(elementName, false)) {
      throw JSError.error("Invalid element name: \"" + elementName + "\"");
    }
    i = skipWhitespace(xmlData, i);
    if (JSString.charIs(xmlData, i, 'E') && hasSeq(xmlData, "MPTY", i)) {
      i += 4;
    } else if (JSString.charIs(xmlData, i, 'A') && hasSeq(xmlData, "NY", i)) {
      i += 2;
    } else if (JSString.charIs(xmlData, i, '(')) {
      i++;
      while (i < xmlData.length() && xmlData.charAt(i) != ')') {
        i++;
      }
      if (!JSString.charIs(xmlData, i, ')')) {
        throw JSError.error("Unterminated content model");
      }
    } else if (!suppressValidationErr) {
      throw JSError.error("Invalid Element Expression, found \""
          + JS.toStr(JSString.charAt(xmlData, i)) + "\"");
    }
    return i;
  }

  private static boolean isWhitespace(char c) {
    return JSString.isWhitespace(c);
  }

  private static int skipWhitespace(String data, int from) {
    int index = from;
    while (index < data.length() && isWhitespace(data.charAt(index))) {
      index++;
    }
    return index;
  }

  /**
   * Tells whether a keyword follows the character at an index.
   *
   * @param data the document
   * @param seq the keyword
   * @param at the index of the character before it
   * @return true when the keyword is there
   */
  private static boolean hasSeq(String data, String seq, int at) {
    for (int j = 0; j < seq.length(); j++) {
      if (!JSString.charIs(data, at + j + 1, seq.charAt(j))) {
        return false;
      }
    }
    return true;
  }

  /**
   * Refuses a name that is not an XML name.
   *
   * @param name the name
   */
  private void validateEntityName(String name) {
    if (!XmlNaming.qName(name, false)) {
      throw JSError.error("Invalid entity name " + name);
    }
  }
}
