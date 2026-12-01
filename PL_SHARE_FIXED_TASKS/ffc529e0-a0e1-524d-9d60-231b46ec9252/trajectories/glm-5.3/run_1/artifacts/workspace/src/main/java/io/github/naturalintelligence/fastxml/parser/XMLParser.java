// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.parser;

import io.github.naturalintelligence.fastxml.js.JsArray;
import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsStrings;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.js.Utf8Decoder;
import io.github.naturalintelligence.fastxml.validator.XMLValidator;

/**
 * The XML parser of the library: it takes XML text or bytes, validates them when asked,
 * parses them into the ordered tree and compresses that tree into a JavaScript object,
 * with the entities added through addEntity merged into the entity decoder.
 */
public final class XMLParser {

  private final JsObject externalEntities = JsValue.object();
  private final ParserOptions options;

  /** Creates the parser with the given options, which may be anything. */
  public XMLParser(JsValue options) {
    this.options = ParserOptions.build(options);
  }

  /** Returns the options the parser was built with. */
  public ParserOptions options() {
    return options;
  }

  /**
   * Parses the XML data to a JavaScript value: an array when the preserveOrder option is
   * set, the compressed object otherwise.
   */
  public JsValue parse(JsValue xmlData, JsValue validationOption) {
    String data;
    if (xmlData.isString()) {
      data = xmlData.asString();
    } else if (xmlData.isUndefined() || xmlData.isNull()) {
      throw JsError.cannotRead(xmlData, "toString");
    } else if (xmlData.isBytes()) {
      data = Utf8Decoder.utf8(true).decode(xmlData.asBytes());
    } else {
      data = JsStrings.toString(xmlData);
    }
    if (validationOption.truthy()) {
      JsValue validatorOptions = validationOption.isBoolean() ? JsValue.object()
          : validationOption;
      JsValue result = XMLValidator.validate(data, validatorOptions);
      if (!result.isBoolean() || !result.asBoolean()) {
        JsObject err = result.asObject().value("err").asObject();
        throw JsError.error(JsStrings.toString(err.value("msg")) + ":"
            + JsStrings.toString(err.value("line")) + ":"
            + JsStrings.toString(err.value("col")));
      }
    }
    OrderedObjParser orderedObjParser = new OrderedObjParser(options, externalEntities);
    JsArray orderedResult = orderedObjParser.parseXml(data);
    if (options.truthy("preserveOrder") || orderedResult == null) {
      return orderedResult;
    }
    return new Node2Json(options).prettify(orderedResult, orderedObjParser.matcher(),
        orderedObjParser.readonlyMatcher());
  }

  /**
   * Adds an entity the library does not support by default, as the parser's addEntity
   * does, rejecting the values and names the original rejects.
   */
  public void addEntity(JsValue key, JsValue value) {
    if (jsIndexOf(value, "value", "&") != -1) {
      throw JsError.error("Entity value can't have '&'");
    } else if (jsIndexOf(key, "key", "&") != -1 || jsIndexOf(key, "key", ";") != -1) {
      throw JsError.error(
          "An entity must be set without '&' and ';'. Eg. use '#xD' for '&#xD;'");
    } else if (JsValue.strictEquals(value, JsValue.of("&"))) {
      throw JsError.error("An entity with value '&' is not permitted");
    }
    externalEntities.set(key.toDisplayString(), value);
  }

  /** Returns the position of the search value, as the runtime's indexOf does. */
  private static int jsIndexOf(JsValue value, String receiver, String search) {
    if (value.isString()) {
      return value.asString().indexOf(search);
    }
    if (value.isArray()) {
      JsArray elements = value.asArray();
      JsValue sought = JsValue.of(search);
      for (int i = 0; i < elements.size(); i++) {
        if (elements.at(i) == sought) {
          return i;
        }
      }
      return -1;
    }
    if (value.isUndefined() || value.isNull()) {
      throw JsError.cannotRead(value, "indexOf");
    }
    throw JsError.typeError(receiver + ".indexOf is not a function");
  }
}
