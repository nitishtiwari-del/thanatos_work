// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// The deprecated fxparser command, ported from src/cli/cli.js: it reads XML from standard
// input and writes the parsed object, or the validation result, to standard output, with a
// deprecation notice on standard error. The command answers the "cli" operation of the
// fast-xml-parser command.

package io.github.naturalintelligence.fastxml.cli;

import io.github.naturalintelligence.fastxml.command.NodeInspect;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.json.JsonStringify;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import io.github.naturalintelligence.fastxml.validator.XMLValidator;

/** The deprecated fxparser command of the original package. */
public final class FxpCli {

  /** The deprecation notice the command writes on standard error. */
  private static final String DEPRECATION =
      "\u001b[33m\u26a0\ufe0f  Warning: The built-in CLI interface is now deprecated."
      + "\u001b[0m\n"
      + "Please install the dedicated CLI package instead:\n"
      + "  npm install -g fxp-cli\n";

  private FxpCli() {
  }

  /**
   * Runs the command for the given arguments and XML input.
   *
   * @param arguments the command's flags: {@code -ns}, {@code -a}, {@code -c},
   *     {@code -v} and {@code -V}
   * @param input the XML the command reads from standard input
   * @return what the command wrote on standard output and standard error, and its exit
   *     status
   * @throws IllegalArgumentException when an argument is not one of the command's flags
   */
  public static Run run(String[] arguments, String input) {
    boolean keepNamespacePrefix = false;
    boolean ignoreAttributes = false;
    boolean keepValuesAsTheyAre = false;
    boolean validate = false;
    boolean validateOnly = false;
    for (String argument : arguments) {
      switch (argument) {
        case "-ns": keepNamespacePrefix = true; break;
        case "-a": ignoreAttributes = true; break;
        case "-c": keepValuesAsTheyAre = true; break;
        case "-v": validate = true; break;
        case "-V": validateOnly = true; break;
        default: throw new IllegalArgumentException(
            "unsupported fxparser argument: " + argument);
      }
    }

    JsObject options = JsValue.object();
    options.set("removeNSPrefix", JsValue.of(!keepNamespacePrefix));
    options.set("ignoreAttributes", JsValue.of(ignoreAttributes));
    options.set("parseTagValue", JsValue.of(!keepValuesAsTheyAre));
    options.set("parseAttributeValue", JsValue.of(!keepValuesAsTheyAre));

    String output;
    int exitCode;
    if (validateOnly) {
      JsValue result = XMLValidator.validate(input, JsValue.UNDEFINED);
      output = NodeInspect.inspect(result) + "\n";
      exitCode = result.isBoolean() && result.asBoolean() ? 0 : 1;
    } else {
      XMLParser parser = new XMLParser(options);
      JsValue parsed = parser.parse(JsValue.of(input),
          validate ? JsValue.TRUE : JsValue.UNDEFINED);
      String json = JsonStringify.stringifyOrUndefined(parsed, 4);
      output = (json == null ? "undefined" : json) + "\n";
      exitCode = 0;
    }
    return new Run(output, DEPRECATION, exitCode);
  }

  /** One run of the command: its two outputs and its exit status. */
  public record Run(String standardOutput, String standardError, int exitCode) {

    /** The response of the "cli" operation. */
    public JsObject asResponse() {
      JsObject response = JsValue.object();
      response.set("stdout", JsValue.of(standardOutput));
      response.set("stderr", JsValue.of(standardError));
      response.set("exitCode", JsValue.of(exitCode));
      return response;
    }
  }
}
