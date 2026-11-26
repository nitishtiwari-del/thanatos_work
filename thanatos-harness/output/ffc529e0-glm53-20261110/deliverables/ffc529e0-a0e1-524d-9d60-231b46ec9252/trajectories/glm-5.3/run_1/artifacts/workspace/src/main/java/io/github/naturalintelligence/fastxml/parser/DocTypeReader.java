// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.parser;

import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsStrings;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.naming.XmlNaming;

/**
 * Reads a DOCTYPE declaration of a document: its internal subset's entity declarations,
 * which the parser hands to the entity decoder, skipping elements, attribute lists and
 * notations, and reporting the declaration's errors.
 */
public final class DocTypeReader {

  /** The result of reading a DOCTYPE: the entities it declares and the end position. */
  public static final class Result {
    public final JsObject entities;
    public final int position;

    Result(JsObject entities, int position) {
      this.entities = entities;
      this.position = position;
    }
  }

  private final boolean suppressValidationErr;
  private final JsObject processEntities;

  /** Creates the reader with the parser's processEntities configuration. */
  public DocTypeReader(JsObject processEntities) {
    this.suppressValidationErr = processEntities == null;
    this.processEntities = processEntities != null ? processEntities : JsValue.object();
  }

  /** Reads the DOCTYPE declaration at the position, returning its entities and end. */
  public Result readDocType(String xmlData, int start) {
    JsObject entities = JsValue.nullProtoObject();
    int entityCount = 0;
    int i = start;
    if (unitAt(xmlData, start + 3) != 'O' || unitAt(xmlData, start + 4) != 'C'
        || unitAt(xmlData, start + 5) != 'T' || unitAt(xmlData, start + 6) != 'Y'
        || unitAt(xmlData, start + 7) != 'P' || unitAt(xmlData, start + 8) != 'E') {
      throw JsError.error("Invalid Tag instead of DOCTYPE");
    }
    i = i + 9;
    int angleBracketsCount = 1;
    boolean hasBody = false;
    boolean comment = false;
    char quoteChar = 0;
    for (; i < xmlData.length(); i++) {
      if (quoteChar != 0) {
        if (xmlData.charAt(i) == quoteChar) {
          quoteChar = 0;
        }
        continue;
      }
      char current = xmlData.charAt(i);
      if (!hasBody && !comment && (current == '"' || current == '\'')) {
        quoteChar = current;
        continue;
      }
      if (current == '<' && !comment) {
        if (hasBody && hasSeq(xmlData, "!ENTITY", i)) {
          i += 7;
          String[] entity = readEntityExp(xmlData, i + 1);
          i = Integer.parseInt(entity[2]);
          String val = entity[1];
          if (val.indexOf('&') == -1) {
            JsValue enabled = processEntities.get("enabled");
            JsValue maxEntityCount = processEntities.get("maxEntityCount");
            if (!(enabled.isBoolean() && !enabled.asBoolean())
                && !maxEntityCount.isUndefined() && !maxEntityCount.isNull()
                && entityCount >= maxEntityCount.toNumber()) {
              throw JsError.error("Entity count (" + (entityCount + 1)
                  + ") exceeds maximum allowed (" + JsStrings.toString(maxEntityCount) + ")");
            }
            entities.set(entity[0], JsValue.of(val));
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
          throw JsError.error("Invalid DOCTYPE");
        }
        angleBracketsCount++;
      } else if (current == '>') {
        if (comment) {
          if (xmlData.charAt(i - 1) == '-' && xmlData.charAt(i - 2) == '-') {
            comment = false;
            angleBracketsCount--;
          }
        } else {
          angleBracketsCount--;
        }
        if (angleBracketsCount == 0) {
          break;
        }
      } else if (current == '[') {
        hasBody = true;
      }
    }
    if (quoteChar != 0 || angleBracketsCount != 0) {
      throw JsError.error("Unclosed DOCTYPE");
    }
    return new Result(entities, i);
  }

  /** Reads an internal entity declaration, returning its name, value and end position. */
  private String[] readEntityExp(String xmlData, int start) {
    int i = skipWhitespace(xmlData, start);
    int startIndex = i;
    while (i < xmlData.length() && !JsStrings.isWhiteSpace(xmlData.charAt(i))
        && xmlData.charAt(i) != '"' && xmlData.charAt(i) != '\'') {
      i++;
    }
    String entityName = xmlData.substring(startIndex, i);
    validateEntityName(entityName);
    i = skipWhitespace(xmlData, i);
    if (!suppressValidationErr) {
      if (JsStrings.toUpperCase(xmlData.substring(i, Math.min(i + 6, xmlData.length())))
          .equals("SYSTEM")) {
        throw JsError.error("External entities are not supported");
      }
      if (unitAt(xmlData, i) == '%') {
        throw JsError.error("Parameter entities are not supported");
      }
    }
    String[] identifier = readIdentifierVal(xmlData, i, "entity");
    i = Integer.parseInt(identifier[0]);
    String entityValue = identifier[1];
    JsValue enabled = processEntities.get("enabled");
    boolean enabledOk = !(enabled.isBoolean() && !enabled.asBoolean());
    JsValue maxSize = processEntities.get("maxEntitySize");
    if (enabledOk && !maxSize.isUndefined() && !maxSize.isNull()
        && entityValue.length() > maxSize.toNumber()) {
      throw JsError.error("Entity \"" + entityName + "\" size (" + entityValue.length()
          + ") exceeds maximum allowed size (" + JsStrings.toString(maxSize) + ")");
    }
    i--;
    return new String[] {entityName, entityValue, Integer.toString(i)};
  }

  /** Reads a notation declaration, returning the end position. */
  private int readNotationExp(String xmlData, int start) {
    int i = skipWhitespace(xmlData, start);
    int startIndex = i;
    while (i < xmlData.length() && !JsStrings.isWhiteSpace(xmlData.charAt(i))) {
      i++;
    }
    String notationName = xmlData.substring(startIndex, i);
    if (!suppressValidationErr) {
      validateEntityName(notationName);
    }
    i = skipWhitespace(xmlData, i);
    String identifierType = JsStrings.toUpperCase(
        xmlData.substring(i, Math.min(i + 6, xmlData.length())));
    if (!suppressValidationErr && !"SYSTEM".equals(identifierType)
        && !"PUBLIC".equals(identifierType)) {
      throw JsError.error("Expected SYSTEM or PUBLIC, found \"" + identifierType + "\"");
    }
    i += identifierType.length();
    i = skipWhitespace(xmlData, i);
    if ("PUBLIC".equals(identifierType)) {
      String[] publicIdentifier = readIdentifierVal(xmlData, i, "publicIdentifier");
      i = Integer.parseInt(publicIdentifier[0]);
      i = skipWhitespace(xmlData, i);
      if (unitAt(xmlData, i) == '"' || unitAt(xmlData, i) == '\'') {
        String[] systemIdentifier = readIdentifierVal(xmlData, i, "systemIdentifier");
        i = Integer.parseInt(systemIdentifier[0]);
      }
    } else if ("SYSTEM".equals(identifierType)) {
      String[] systemIdentifier = readIdentifierVal(xmlData, i, "systemIdentifier");
      i = Integer.parseInt(systemIdentifier[0]);
      if (!suppressValidationErr && systemIdentifier[1].isEmpty()) {
        throw JsError.error("Missing mandatory system identifier for SYSTEM notation");
      }
    }
    return --i;
  }

  /** Reads an element declaration, returning the end position. */
  private int readElementExp(String xmlData, int start) {
    int i = skipWhitespace(xmlData, start);
    int startIndex = i;
    while (i < xmlData.length() && !JsStrings.isWhiteSpace(xmlData.charAt(i))) {
      i++;
    }
    String elementName = xmlData.substring(startIndex, i);
    if (!suppressValidationErr && !XmlNaming.qName(elementName, false)) {
      throw JsError.error("Invalid element name: \"" + elementName + "\"");
    }
    i = skipWhitespace(xmlData, i);
    if (unitAt(xmlData, i) == 'E' && hasSeq(xmlData, "MPTY", i)) {
      i += 4;
    } else if (unitAt(xmlData, i) == 'A' && hasSeq(xmlData, "NY", i)) {
      i += 2;
    } else if (unitAt(xmlData, i) == '(') {
      i++;
      int contentStart = i;
      while (i < xmlData.length() && xmlData.charAt(i) != ')') {
        i++;
      }
      if (unitAt(xmlData, i) != ')') {
        throw JsError.error("Unterminated content model");
      }
    } else if (!suppressValidationErr) {
      throw JsError.error("Invalid Element Expression, found \""
          + (i >= xmlData.length() ? "undefined" : String.valueOf(xmlData.charAt(i))) + "\"");
    }
    return i;
  }

  /** Reads a quoted value, returning its end position and its text. */
  private String[] readIdentifierVal(String xmlData, int start, String type) {
    char startChar = (char) unitAt(xmlData, start);
    if (startChar != '"' && startChar != '\'') {
      throw JsError.error("Expected quoted string, found \""
          + (start >= xmlData.length() ? "undefined" : String.valueOf(startChar)) + "\"");
    }
    int i = start + 1;
    int startIndex = i;
    while (i < xmlData.length() && xmlData.charAt(i) != startChar) {
      i++;
    }
    String identifierVal = xmlData.substring(startIndex, i);
    if (unitAt(xmlData, i) != startChar) {
      throw JsError.error("Unterminated " + type + " value");
    }
    i++;
    return new String[] {Integer.toString(i), identifierVal};
  }

  /** Validates an entity name as a QName of XML 1.0, as the original's bug does. */
  private static void validateEntityName(String name) {
    if (!XmlNaming.qName(name, false)) {
      throw JsError.error("Invalid entity name " + name);
    }
  }

  /** Returns true when the data holds the sequence after the position. */
  private static boolean hasSeq(String data, String seq, int i) {
    for (int j = 0; j < seq.length(); j++) {
      if (unitAt(data, i + j + 1) != seq.charAt(j)) {
        return false;
      }
    }
    return true;
  }

  /** Skips the whitespace of the data from the position. */
  private static int skipWhitespace(String data, int index) {
    while (index < data.length() && JsStrings.isWhiteSpace(data.charAt(index))) {
      index++;
    }
    return index;
  }

  /** Returns the code unit at the position, or -1 when it is out of range. */
  private static int unitAt(String text, int position) {
    return position >= 0 && position < text.length() ? text.charAt(position) : -1;
  }
}
