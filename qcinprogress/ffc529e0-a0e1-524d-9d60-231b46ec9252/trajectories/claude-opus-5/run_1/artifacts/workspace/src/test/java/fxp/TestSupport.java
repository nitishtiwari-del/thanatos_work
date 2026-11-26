/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 */
package fxp;

import fxp.builder.XMLBuilder;
import fxp.js.JSJson;
import fxp.parser.XMLParser;
import fxp.validator.XMLValidator;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;

/**
 * Helpers the tests share: they run the library and compare results as JSON text, which is how
 * the command reports them.
 */
final class TestSupport {

  private TestSupport() {
  }

  /**
   * Parses a document and writes the result as JSON.
   *
   * @param xml the document
   * @param optionsJson the options as JSON text, or null for none
   * @return the result as JSON text
   */
  static String parse(String xml, String optionsJson) {
    Object options = optionsJson == null ? null : JSJson.parse(optionsJson);
    return JSJson.stringify(new XMLParser(options).parse(xml, null), null, 0);
  }

  /**
   * Parses a document with options the caller built, which may hold callbacks.
   *
   * @param xml the document
   * @param options the options
   * @return the result as JSON text
   */
  static String parse(String xml, Object options) {
    return JSJson.stringify(new XMLParser(options).parse(xml, null), null, 0);
  }

  /**
   * Validates a document and writes the result as JSON.
   *
   * @param xml the document
   * @param optionsJson the options as JSON text, or null for none
   * @return {@code "true"} or the error as JSON text
   */
  static String validate(String xml, String optionsJson) {
    Object options = optionsJson == null ? null : JSJson.parse(optionsJson);
    return JSJson.stringify(XMLValidator.validate(xml, options), null, 0);
  }

  /**
   * Builds XML from a value given as JSON text.
   *
   * @param dataJson the value as JSON text
   * @param optionsJson the options as JSON text, or null for none
   * @return the XML text
   */
  static String build(String dataJson, String optionsJson) {
    Object options = optionsJson == null ? null : JSJson.parse(optionsJson);
    return (String) new XMLBuilder(options).build(JSJson.parse(dataJson));
  }

  /**
   * Reads one of the test assets of the repository.
   *
   * @param name the file name under {@code spec/assets}
   * @return its text
   */
  static String asset(String name) {
    try {
      return Files.readString(Path.of("spec", "assets", name));
    } catch (IOException failure) {
      throw new IllegalStateException("asset " + name + " could not be read", failure);
    }
  }
}
