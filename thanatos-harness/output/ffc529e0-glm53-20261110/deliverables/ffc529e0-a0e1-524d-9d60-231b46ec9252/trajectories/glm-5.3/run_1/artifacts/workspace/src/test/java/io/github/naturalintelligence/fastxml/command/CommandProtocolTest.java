// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Tests the command's front end: the request operations, their responses and the errors
// a bad request reports.

package io.github.naturalintelligence.fastxml.command;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.json.JsonParser;
import io.github.naturalintelligence.fastxml.json.JsonStringify;
import io.github.naturalintelligence.fastxml.js.JsError;
import org.junit.jupiter.api.Test;

/** The tests of the command's request handling, one request per test. */
class CommandProtocolTest {

  /** Runs one request through the front end and returns its response as JSON. */
  private static String run(String request) {
    return JsonStringify.stringifyWithMetadata(FrontEnd.handle(JsonParser.parse(request)));
  }

  /** Runs one request through the front end and returns the error it reports. */
  private static JsError errorOf(String request) {
    try {
      FrontEnd.handle(JsonParser.parse(request));
    } catch (JsError error) {
      return error;
    }
    throw new AssertionError("the request was expected to fail: " + request);
  }

  @Test
  void parsesXmlWithoutOptions() {
    assertEquals("{\"result\":{\"root\":\"value\"}}",
        run("{\"op\":\"parse\",\"xml\":\"<root>value</root>\"}"));
  }

  @Test
  void parsesXmlWithOptions() {
    assertEquals("{\"result\":{\"root\":{\"#text\":\"value\",\"@_a\":\"1\"}}}",
        run("{\"op\":\"parse\",\"xml\":\"<root a=\\\"1\\\">value</root>\","
            + "\"options\":{\"ignoreAttributes\":false}}"));
  }

  @Test
  void parsesBytesAsUtf8() {
    assertEquals("{\"result\":{\"root\":\"caf\u00e9\"}}",
        run("{\"op\":\"parse\",\"bytes\":[60,114,111,111,116,62,99,97,102,195,169,"
            + "60,47,114,111,111,116,62]}"));
  }

  @Test
  void addsEntitiesBeforeParsing() {
    assertEquals("{\"result\":{\"root\":\"ok\"}}",
        run("{\"op\":\"parse\",\"xml\":\"<root>&done;</root>\","
            + "\"entities\":[[\"done\",\"ok\"]]}"));
  }

  @Test
  void validatesXml() {
    assertEquals("{\"result\":true}", run("{\"op\":\"validate\",\"xml\":\"<a/>\"}"));
  }

  @Test
  void reportsValidationError() {
    assertEquals("{\"result\":{\"err\":{\"code\":\"InvalidTag\",\"msg\":"
            + "\"Unclosed tag 'a'.\",\"line\":1,\"col\":1}}}",
        run("{\"op\":\"validate\",\"xml\":\"<a>\"}"));
  }

  @Test
  void buildsXmlFromData() {
    assertEquals("{\"result\":\"<root><a>1</a></root>\"}",
        run("{\"op\":\"build\",\"data\":{\"root\":{\"a\":1}}}"));
  }

  @Test
  void buildsPreservingOrder() {
    assertEquals("{\"result\":\"<root><b></b><a></a></root>\"}",
        run("{\"op\":\"build\",\"data\":[{\"root\":[{\"b\":[]},{\"a\":[]}]}],"
            + "\"options\":{\"preserveOrder\":true}}"));
  }

  @Test
  void runsTheCliOperation() {
    assertEquals("{\"stdout\":\"{}\\n\",\"stderr\":\"\\u001b[33m\u26a0\ufe0f  Warning: "
        + "The built-in CLI interface is now deprecated.\\u001b[0m\\nPlease install the "
        + "dedicated CLI package instead:\\n  npm install -g fxp-cli\\n\",\"exitCode\":0}",
        run("{\"op\":\"cli\",\"args\":[],\"input\":\"\"}"));
  }

  @Test
  void reportsTheErrorOfTheCliOperationWithFlags() {
    JsError error = errorOf("{\"op\":\"cli\",\"args\":[\"-v\"],\"input\":\"\"}");
    assertEquals("Error", error.getName());
    assertEquals("Start tag expected.:1:undefined", error.getMessageText());
  }

  @Test
  void reportsTheErrorOfAnUnknownOperation() {
    JsError error = errorOf("{\"op\":\"unknown\"}");
    assertEquals("RequestError", error.getName());
    assertEquals("unknown op: \"unknown\"", error.getMessageText());
  }

  @Test
  void reportsTheErrorOfAnInvalidRequest() {
    JsError error = errorOf("{\"op\":\"validate\"}");
    assertEquals("RequestError", error.getName());
    assertTrue(error.getMessageText().contains("xml"), error.getMessageText());
  }

  @Test
  void keepsAnUnclosedTagUnparsed() {
    assertEquals("{\"result\":{\"root\":\"\"}}",
        run("{\"op\":\"parse\",\"xml\":\"<root>\"}"));
  }

  @Test
  void revivesAFunctionOption() {
    assertEquals("{\"result\":{\"root\":\"root\"}}",
        run("{\"op\":\"parse\",\"xml\":\"<root>value</root>\","
            + "\"options\":{\"tagValueProcessor\":{\"$fn\":{\"else\":{\"$arg\":\"0\"}}}}}"));
  }

  @Test
  void revivesARegularExpressionOption() {
    assertEquals("{\"result\":{\"root\":{\"a\":123}}}",
        run("{\"op\":\"parse\",\"xml\":\"<root><a>00123</a></root>\","
            + "\"options\":{\"ignoreAttributes\":false,"
            + "\"numberParseOptions\":{\"skipLike\":"
            + "{\"$regex\":\"^0+$\",\"$flags\":\"\"}}}}"));
  }

  @Test
  void capturesCallbackCallsWithLog() {
    assertEquals("{\"result\":{\"root\":\"value\"},\"calls\":"
        + "[[\"tagValueProcessor\",\"root\",\"value\",\"root\",false,true]]}",
        run("{\"op\":\"parse\",\"xml\":\"<root>value</root>\","
            + "\"options\":{\"tagValueProcessor\":{\"$fn\":{\"log\":\"tag\","
            + "\"else\":{\"$arg\":\"1\"}}}}}"));
  }

  @Test
  void keepsAnUnknownShapeMemberAsItIs() {
    assertEquals("{\"result\":{\"a\":\"\"}}",
        run("{\"op\":\"parse\",\"xml\":\"<a/>\","
            + "\"options\":{\"ignoreAttributes\":{\"$unknown\":1}}}"));
  }

  @Test
  void reportsAnInvalidRegularExpression() {
    JsError error = errorOf("{\"op\":\"parse\",\"xml\":\"<a/>\","
        + "\"options\":{\"ignoreAttributes\":{\"$regex\":\"[\",\"$flags\":\"\"}}}");
    assertEquals("SyntaxError", error.getName());
  }

  @Test
  void keepsTheOptionsValueOfAnAbsentMember() {
    assertEquals("{\"result\":{\"root\":1}}",
        run("{\"op\":\"parse\",\"xml\":\"<root>1</root>\"}"));
  }

  @Test
  void ignoresMembersTheProtocolDoesNotDefine() {
    assertEquals("{\"result\":{\"root\":\"value\"}}",
        run("{\"op\":\"parse\",\"xml\":\"<root>value</root>\",\"unknown\":true}"));
  }

  @Test
  void parsesMetadataWhenCaptureMetaDataIsOn() {
    String response = run("{\"op\":\"parse\",\"xml\":\"<a><c/></a>\","
        + "\"options\":{\"preserveOrder\":true,\"captureMetaData\":true}}");
    assertTrue(response.contains("\"@@xmlMetadata\""), response);
  }

  @Test
  void usesTheValidateOptionOfParse() {
    JsError error = errorOf("{\"op\":\"parse\",\"xml\":\"<a>\",\"validate\":true}");
    assertEquals("Error", error.getName());
    assertEquals("Unclosed tag 'a'.:1:1", error.getMessageText());
  }

  @Test
  void handlesAnyJsonValueAsXml() {
    assertEquals("{\"result\":{}}", run("{\"op\":\"parse\",\"xml\":1}"));
  }

  @Test
  void handlesAnyJsonValueAsData() {
    assertEquals("{\"result\":\"<0>t</0><1>e</1><2>x</2><3>t</3>\"}",
        run("{\"op\":\"build\",\"data\":\"text\"}"));
  }

  @Test
  void revivesAnExpressionOption() {
    assertEquals("{\"result\":{\"root\":{\"script\":\"a\"}}}",
        run("{\"op\":\"parse\",\"xml\":\"<root><script>a</script></root>\","
            + "\"options\":{\"stopNodes\":[{\"$expression\":\"..script\","
            + "\"$separator\":\".\"}]}}"));
  }

  @Test
  void revivesAnEntityDecoderOption() {
    String response = run("{\"op\":\"parse\",\"xml\":\"<root>&nbsp;</root>\","
        + "\"options\":{\"processEntities\":{\"decoder\":{\"$decoder\":{},"
            + "\"$external\":{}}}}}");
    assertTrue(response.contains("result"), response);
  }

  @Test
  void validatesWithOption() {
    assertEquals("{\"result\":{\"a\":\"\"}}",
        run("{\"op\":\"parse\",\"xml\":\"<a x=\\\"1\\\"/>\","
            + "\"options\":{\"ignoreAttributes\":true}}"));
  }
}
