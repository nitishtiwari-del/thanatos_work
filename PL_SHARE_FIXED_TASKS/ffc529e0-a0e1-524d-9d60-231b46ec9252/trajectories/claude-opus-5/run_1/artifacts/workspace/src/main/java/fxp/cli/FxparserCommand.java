/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * The command-line front end of the fast-xml-parser Java port: src/cli/cli.js without its file
 * system.
 */
package fxp.cli;

import fxp.js.JS;
import fxp.js.JSArray;
import fxp.js.JSInspect;
import fxp.js.JSJson;
import fxp.js.JSObject;
import fxp.parser.XMLParser;
import fxp.validator.XMLValidator;

/**
 * The deprecated {@code fxparser} command: the same option handling, output and exit status,
 * without the file arguments that would need a file system.
 */
final class FxparserCommand {

  /** The notice the command writes before anything else. */
  private static final String DEPRECATION =
      "\u001b[33m\u26a0\ufe0f  Warning: The built-in CLI interface is now deprecated.\u001b[0m\n"
      + "Please install the dedicated CLI package instead:\n"
      + "  npm install -g fxp-cli\n";

  private FxparserCommand() {
  }

  /**
   * Runs the command.
   *
   * @param request the request, whose {@code args} are the flags and {@code input} the document
   * @return the response, holding what the command wrote and the status it set
   */
  static JSObject run(JSObject request) {
    Object argsValue = request.get("args") == null ? new JSArray() : request.get("args");
    if (!(argsValue instanceof JSArray args) || !allStrings((JSArray) argsValue)) {
      throw RequestError.of("args must be an array of strings");
    }
    if (!(request.get("input") instanceof String input)) {
      throw RequestError.of("input must be a string");
    }
    JSObject options = new JSObject();
    options.put("removeNSPrefix", Boolean.TRUE);
    options.put("ignoreAttributes", Boolean.FALSE);
    options.put("parseTagValue", Boolean.TRUE);
    options.put("parseAttributeValue", Boolean.TRUE);
    boolean validate = false;
    boolean validateOnly = false;
    for (Object arg : args.items()) {
      String flag = (String) arg;
      switch (flag) {
        case "-ns":
          options.put("removeNSPrefix", Boolean.FALSE);
          break;
        case "-a":
          options.put("ignoreAttributes", Boolean.TRUE);
          break;
        case "-c":
          options.put("parseTagValue", Boolean.FALSE);
          options.put("parseAttributeValue", Boolean.FALSE);
          break;
        case "-v":
          validate = true;
          break;
        case "-V":
          validateOnly = true;
          break;
        default:
          throw RequestError.of("unsupported fxparser argument: " + flag);
      }
    }
    Object output;
    double exitCode = 0;
    if (validateOnly) {
      output = XMLValidator.validate(input, null);
      exitCode = JS.strictEquals(output, Boolean.TRUE) ? 0 : 1;
    } else {
      XMLParser parser = new XMLParser(options);
      String printed = JSJson.stringify(parser.parse(input, validate ? Boolean.TRUE : null), null,
          4);
      output = printed;
    }
    JSObject response = new JSObject();
    response.put("stdout", JSInspect.format(output) + "\n");
    response.put("stderr", DEPRECATION);
    response.put("exitCode", exitCode);
    return response;
  }

  private static boolean allStrings(JSArray args) {
    for (Object arg : args.items()) {
      if (!(arg instanceof String)) {
        return false;
      }
    }
    return true;
  }
}
