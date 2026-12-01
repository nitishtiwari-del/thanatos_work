/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 */
package fxp;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import fxp.cli.Main;
import fxp.js.Utf8;
import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import org.junit.jupiter.api.Test;

/**
 * Tests of the {@code fast-xml-parser} command: the request and response protocol, the four
 * operations, the error responses and the exit status.
 */
class CommandTest {

  /** What one run of the command produced. */
  private record Run(int status, String out, String err) {
  }

  /**
   * Runs the command on the given requests.
   *
   * @param input the standard input text
   * @param args the command line arguments
   * @return what the command wrote and the status it returned
   */
  private static Run run(String input, String... args) {
    ByteArrayOutputStream out = new ByteArrayOutputStream();
    ByteArrayOutputStream err = new ByteArrayOutputStream();
    int status = Main.run(args, new ByteArrayInputStream(Utf8.encode(input)), out, err);
    return new Run(status, Utf8.decode(out.toByteArray()), Utf8.decode(err.toByteArray()));
  }

  /**
   * Runs one request.
   *
   * @param request the request line
   * @return the response line, without its newline
   */
  private static String response(String request) {
    Run run = run(request + "\n");
    return run.out().endsWith("\n") ? run.out().substring(0, run.out().length() - 1) : run.out();
  }

  @Test
  void answersAParseRequest() {
    assertEquals("{\"result\":{\"a\":\"text\"}}",
        response("{\"op\":\"parse\",\"xml\":\"<a>text</a>\"}"));
    assertEquals("{\"result\":{\"a\":{\"#text\":\"text\",\"@_b\":\"1\"}}}",
        response("{\"op\":\"parse\",\"xml\":\"<a b=\\\"1\\\">text</a>\","
            + "\"options\":{\"ignoreAttributes\":false}}"));
  }

  @Test
  void answersAValidateRequest() {
    assertEquals("{\"result\":true}",
        response("{\"op\":\"validate\",\"xml\":\"<a/>\"}"));
    assertEquals("{\"result\":{\"err\":{\"code\":\"InvalidTag\",\"msg\":\"Unclosed tag 'a'.\","
        + "\"line\":1,\"col\":1}}}", response("{\"op\":\"validate\",\"xml\":\"<a>\"}"));
  }

  @Test
  void answersABuildRequest() {
    assertEquals("{\"result\":\"<a>text</a>\"}",
        response("{\"op\":\"build\",\"data\":{\"a\":\"text\"}}"));
  }

  @Test
  void answersACliRequest() {
    String response = response("{\"op\":\"cli\",\"args\":[],\"input\":\"<a>1</a>\"}");
    assertEquals("{\"stdout\":\"{\\n    \\\"a\\\": 1\\n}\\n\",\"stderr\":"
        + "\"\\u001b[33m\u26a0\ufe0f  Warning: The built-in CLI interface is now deprecated."
        + "\\u001b[0m\\nPlease install the dedicated CLI package instead:\\n  npm install -g "
        + "fxp-cli\\n\",\"exitCode\":0}", response);
  }

  @Test
  void writesTheValidatorErrorOfTheCliAsNodeInspectsIt() {
    assertTrue(response("{\"op\":\"cli\",\"args\":[\"-V\"],\"input\":\"<a>\"}")
        .startsWith("{\"stdout\":\"{\\n  err: { code: 'InvalidTag', msg: \\\"Unclosed tag 'a'.\\\""
            + ", line: 1, col: 1 }\\n}\\n\""));
    assertTrue(response("{\"op\":\"cli\",\"args\":[\"-V\"],\"input\":\"<a/>\"}")
        .startsWith("{\"stdout\":\"true\\n\""));
  }

  @Test
  void readsTheBytesOfAParseRequest() {
    assertEquals("{\"result\":{\"a\":\"\u00e9\"}}",
        response("{\"op\":\"parse\",\"bytes\":[60,97,62,195,169,60,47,97,62]}"));
  }

  @Test
  void addsTheEntitiesOfAParseRequest() {
    assertEquals("{\"result\":{\"a\":\"X\"}}",
        response("{\"op\":\"parse\",\"xml\":\"<a>&x;</a>\",\"entities\":[[\"x\",\"X\"]]}"));
  }

  @Test
  void revivesTheShapesOfTheOptions() {
    assertEquals("{\"result\":{\"a\":{\"@_keep\":\"1\"}}}",
        response("{\"op\":\"parse\",\"xml\":\"<a drop=\\\"1\\\" keep=\\\"1\\\"/>\","
            + "\"options\":{\"ignoreAttributes\":[{\"$regex\":\"^drop$\"}]}}"));
    assertEquals("{\"result\":{\"a\":{\"b\":\"<c/>\"}}}",
        response("{\"op\":\"parse\",\"xml\":\"<a><b><c/></b></a>\","
            + "\"options\":{\"stopNodes\":[{\"$expression\":\"a.b\"}]}}"));
    assertEquals("{\"result\":{\"a\":\"X\"}}",
        response("{\"op\":\"parse\",\"xml\":\"<a>&x;</a>\",\"options\":{\"entityDecoder\":"
            + "{\"$decoder\":{\"namedEntities\":{\"x\":\"X\"}}}}}"));
  }

  @Test
  void logsTheCallsOfACallbackThatAsksForIt() {
    assertEquals("{\"result\":{\"a\":\"text\"},\"calls\":[[\"tagValueProcessor\",\"a\",\"text\","
        + "\"a\",false,true]]}",
        response("{\"op\":\"parse\",\"xml\":\"<a>text</a>\",\"options\":"
            + "{\"tagValueProcessor\":{\"$fn\":{\"log\":true,\"else\":{\"$arg\":1}}}}}"));
  }

  @Test
  void describesAMatcherInTheCallLog() {
    assertEquals("{\"result\":{\"a\":\"text\"},\"calls\":[[\"tagValueProcessor\",\"a\",\"text\","
        + "{\"$matcher\":{\"path\":\"a\",\"tag\":\"a\",\"depth\":1,\"position\":0,\"counter\":0}},"
        + "false,true]]}",
        response("{\"op\":\"parse\",\"xml\":\"<a>text</a>\",\"options\":{\"jPath\":false,"
            + "\"tagValueProcessor\":{\"$fn\":{\"log\":true,\"else\":{\"$arg\":1}}}}}"));
  }

  @Test
  void writesTheMetadataOfANodeAsOneMoreMember() {
    assertEquals("{\"result\":{\"a\":{\"b\":1,\"@@xmlMetadata\":{\"startIndex\":0,"
        + "\"endIndex\":15}}}}",
        response("{\"op\":\"parse\",\"xml\":\"<a><b>1</b></a>\",\"options\":"
            + "{\"captureMetaData\":true}}"));
  }

  @Test
  void reportsAnErrorOfTheLibrary() {
    assertEquals("{\"error\":{\"name\":\"Error\",\"message\":\"Multiple DOCTYPE declarations "
        + "found.\"}}", response("{\"op\":\"parse\",\"xml\":\"<!DOCTYPE a><!DOCTYPE a><a/>\"}"));
  }

  @Test
  void reportsAnErrorOfTheRequestItself() {
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"a request must be a JSON "
        + "object\"}}", response("[]"));
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown op: \\\"x\\\"\"}}",
        response("{\"op\":\"x\"}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown op: undefined\"}}",
        response("{}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"xml must be a string\"}}",
        response("{\"op\":\"validate\",\"xml\":5}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"bytes must be an array of "
        + "integers from 0 to 255\"}}", response("{\"op\":\"parse\",\"bytes\":[256]}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"entities must be an array "
        + "of [name, value] pairs\"}}",
        response("{\"op\":\"parse\",\"xml\":\"<a/>\",\"entities\":[[\"x\"]]}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"unsupported fxparser "
        + "argument: -o\"}}", response("{\"op\":\"cli\",\"args\":[\"-o\"],\"input\":\"\"}"));
  }

  @Test
  void reportsASyntaxErrorOfALineThatIsNotJson() {
    assertEquals("{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Unexpected end of JSON "
        + "input\"}}", response("["));
    assertEquals("{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Unexpected token 'x', "
        + "\\\"x\\\" is not valid JSON\"}}", response("x"));
    assertEquals("{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Expected ':' after property "
        + "name in JSON at position 5 (line 1 column 6)\"}}", response("{\"a\" 1}"));
  }

  @Test
  void reportsASyntaxErrorOfAPatternThatIsNotValid() {
    assertEquals("{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Invalid regular expression: "
        + "/a(/: Unterminated group\"}}",
        response("{\"op\":\"parse\",\"xml\":\"<a/>\",\"options\":{\"ignoreAttributes\":"
            + "[{\"$regex\":\"a(\"}]}}"));
  }

  @Test
  void skipsEmptyLinesAndKeepsTheOrderOfTheResponses() {
    Run run = run("\n{\"op\":\"validate\",\"xml\":\"<a/>\"}\n\n"
        + "{\"op\":\"validate\",\"xml\":\"<b/>\"}\n");
    assertEquals("{\"result\":true}\n{\"result\":true}\n", run.out());
    assertEquals(0, run.status());
    assertEquals("", run.err());
  }

  @Test
  void returnsOneWhenARequestFailed() {
    Run run = run("{\"op\":\"validate\",\"xml\":\"<a/>\"}\n{\"op\":\"nope\"}\n");
    assertEquals(1, run.status());
    assertTrue(run.out().startsWith("{\"result\":true}\n{\"error\":"));
  }

  @Test
  void returnsZeroForAnEmptyInput() {
    Run run = run("");
    assertEquals(0, run.status());
    assertEquals("", run.out());
  }

  @Test
  void refusesCommandLineArguments() {
    Run run = run("", "whatever");
    assertEquals(2, run.status());
    assertEquals("", run.out());
    assertTrue(run.err().startsWith("usage: fast-xml-parser < requests.jsonl\n"));
  }
}
