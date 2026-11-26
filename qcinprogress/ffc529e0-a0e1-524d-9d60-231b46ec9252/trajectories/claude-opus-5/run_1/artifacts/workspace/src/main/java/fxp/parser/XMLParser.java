/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * Ported from src/xmlparser/XMLParser.js of fast-xml-parser.
 */
package fxp.parser;

import fxp.js.JS;
import fxp.js.JSArray;
import fxp.js.JSError;
import fxp.js.JSNull;
import fxp.js.JSObject;
import fxp.js.Utf8;
import fxp.validator.XMLValidator;

/**
 * The parser: XML text or bytes in, JavaScript values out.
 */
public final class XMLParser {

  private final JSObject externalEntities = new JSObject();
  private final JSObject options;

  /**
   * Creates a parser.
   *
   * @param options the options, which may be any value
   */
  public XMLParser(Object options) {
    this.options = ParserOptions.build(options);
  }

  /**
   * The name of the property that holds a node's metadata, which stands in for the symbol the
   * library uses where {@code Symbol} is available.
   *
   * @return the property name
   */
  public static String getMetaDataSymbol() {
    return XmlNode.METADATA_SYMBOL;
  }

  /**
   * Parses a document.
   *
   * @param xmlData the document, as a string, as bytes, or as any value that converts to a string
   * @param validationOption {@code true} to validate with the default options, an object of
   *     validator options, or a falsy value not to validate
   * @return the parsed value
   */
  public Object parse(Object xmlData, Object validationOption) {
    String text;
    if (!(xmlData instanceof String)) {
      if (xmlData == null || xmlData == JSNull.NULL) {
        throw JS.cannotRead(xmlData, "toString");
      }
      if (xmlData instanceof byte[] bytes) {
        text = Utf8.decode(bytes);
      } else {
        text = JS.toStr(xmlData);
      }
    } else {
      text = (String) xmlData;
    }
    if (JS.truthy(validationOption)) {
      Object validatorOptions = JS.strictEquals(validationOption, Boolean.TRUE) ? new JSObject()
          : validationOption;
      Object result = XMLValidator.validate(text, validatorOptions);
      if (!JS.strictEquals(result, Boolean.TRUE)) {
        JSObject error = (JSObject) JS.getProperty(result, "err");
        throw JSError.error(JS.toStr(error.get("msg")) + ":" + JS.toStr(error.get("line")) + ":"
            + JS.toStr(error.get("col")));
      }
    }
    OrderedObjParser orderedObjParser = new OrderedObjParser(options, externalEntities);
    JSArray orderedResult = orderedObjParser.parseXml(text);
    if (JS.truthy(options.get("preserveOrder"))) {
      return orderedResult;
    }
    return Node2Json.prettify(orderedResult, options, orderedObjParser.matcher(),
        orderedObjParser.readonlyMatcher());
  }

  /**
   * Adds an entity the document may use without declaring it.
   *
   * @param key the entity name, without the ampersand and the semicolon
   * @param value the replacement text, which may not hold an ampersand
   */
  public void addEntity(Object key, Object value) {
    if (indexOf(value, "&", "value") != -1) {
      throw JSError.error("Entity value can't have '&'");
    } else if (indexOf(key, "&", "key") != -1 || indexOf(key, ";", "key") != -1) {
      throw JSError.error(
          "An entity must be set without '&' and ';'. Eg. use '#xD' for '&#xD;'");
    } else if (JS.strictEquals(value, "&")) {
      throw JSError.error("An entity with value '&' is not permitted");
    } else if (!"__proto__".equals(JS.toStr(key))) {
      // assigning __proto__ on a plain object sets its prototype instead of a property
      externalEntities.put(JS.toStr(key), value);
    }
  }

  /**
   * The {@code indexOf} of a string or an array, as the library calls it on the entity it is
   * given.
   *
   * @param target the value
   * @param search what to look for
   * @param expression the source text of the call, used in the error message
   * @return the index, or -1 when the value is not found
   */
  private static int indexOf(Object target, Object search, String expression) {
    if (target == null || target == JSNull.NULL) {
      throw JS.cannotRead(target, "indexOf");
    }
    return JS.indexOf(target, search, expression);
  }
}
