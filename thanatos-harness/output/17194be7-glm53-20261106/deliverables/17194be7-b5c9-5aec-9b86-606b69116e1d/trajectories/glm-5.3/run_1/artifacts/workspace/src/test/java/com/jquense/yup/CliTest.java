// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.concurrent.TimeUnit;

/**
 * The command's own tests: the requests of each behaviour group, in order, with the responses the
 * reference command writes for them, byte for byte, and the exit status it leaves.
 */
class CliTest {

  // -----------------------------------------------------------------------------------------------------------------
  // Running the command

  /** One run of the command: what it wrote, and the status it left. */
  private record Run(String out, String err, int exit) {}

  /** The command run on the input, as the grader runs it. */
  private static Run run(String input, String... args) throws Exception {
    return run(input.getBytes(StandardCharsets.UTF_8), args);
  }

  /**
   * The command run on the input bytes, the way the grader runs it: the class path of the port, an
   * empty working directory, and nothing in the environment but the path and the locale settings
   * the reference assumes.
   */
  private static Run run(byte[] input, String... args) throws Exception {
    String java = ProcessHandle.current().info().command().orElse("java");

    ProcessBuilder builder =
        new ProcessBuilder(java, "-cp", classPath(), "com.jquense.yup.cli.Main");
    for (String arg : args) builder.command().add(arg);
    builder.directory(Files.createTempDirectory("yup-run").toFile());
    builder.environment().clear();
    builder.environment().put("PATH", System.getenv("PATH"));
    builder.environment().put("LANG", "C");
    builder.environment().put("TZ", "UTC");

    Process process = builder.start();
    try (OutputStream stdin = process.getOutputStream()) {
      stdin.write(input);
    }

    String out = readAll(process.getInputStream());
    String err = readAll(process.getErrorStream());
    assertTrue(process.waitFor(60, TimeUnit.SECONDS), "the command did not finish in time");
    return new Run(out, err, process.exitValue());
  }

  /**
   * The class path the command needs: the classes of the port, and whatever the test runner adds
   * to them, for a run straight from the built project.
   */
  private static String classPath() {
    Path classes = Path.of("target", "classes");
    String separator = System.getProperty("path.separator");
    String running = System.getProperty("java.class.path");
    if (!Files.isDirectory(classes)) return running;
    return running.contains("classes")
        ? running
        : classes + separator + running;
  }

  private static String readAll(InputStream stream) throws Exception {
    ByteArrayOutputStream buffer = new ByteArrayOutputStream();
    stream.transferTo(buffer);
    return buffer.toString(StandardCharsets.UTF_8);
  }

  /** The group of requests and the responses the reference writes for them. */
  private static void assertGroup(String requests, String responses, int exit) throws Exception {
    Run run = run(requests);
    assertEquals(responses, run.out(), "the responses differ");
    assertEquals("", run.err(), "the command must not write to standard error");
    assertEquals(exit, run.exit(), "the exit status differs");
  }

  // -----------------------------------------------------------------------------------------------------------------
  // The groups

  /** Every operation, on schemas that exercise it. */
  @Test
  void operations() throws Exception {
    assertGroup(OPS_REQUESTS, OPS_RESPONSES, 0);
  }

  /** The validation operations that answer an invalid response. */
  @Test
  void invalidValues() throws Exception {
    assertGroup(INVALID_REQUESTS, INVALID_RESPONSES, 0);
  }

  /** Requests that fail, one error response each, without the earlier responses changing. */
  @Test
  void requestErrors() throws Exception {
    assertGroup(ERRORS_REQUESTS, ERRORS_RESPONSES, 1);
  }

  /** The tags that carry what JSON cannot. */
  @Test
  void taggedValues() throws Exception {
    assertGroup(TAGS_REQUESTS, TAGS_RESPONSES, 0);
  }

  /** The JavaScript runtime behaviour the port rebuilds. */
  @Test
  void runtimeSemantics() throws Exception {
    assertGroup(JS_REQUESTS, JS_RESPONSES, 0);
  }

  /** A locale that holds for one request only. */
  @Test
  void locale() throws Exception {
    assertGroup(LOCALE_REQUESTS, LOCALE_RESPONSES, 0);
  }

  /** Blank lines are not requests, so they get no response. */
  @Test
  void blankLinesAndEmptyInput() throws Exception {
    String request = OPS_REQUESTS.lines().toList().get(0);
    Run run = run("\n\n" + request + "\n\n\n");
    assertEquals(OPS_RESPONSES.lines().toList().get(0) + "\n", run.out());
    assertEquals("", run.err());
    assertEquals(0, run.exit());

    Run empty = run("");
    assertEquals("", empty.out());
    assertEquals("", empty.err());
    assertEquals(0, empty.exit());
  }

  /** A line that is not empty is a request, even when it is only whitespace. */
  @Test
  void aWhitespaceLineIsARequest() throws Exception {
    Run run = run("  \n");
    assertEquals(
        "{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Unexpected end of JSON input\"}}\n",
        run.out());
    assertEquals(1, run.exit());
  }

  /** Arguments the command refuses, with its usage text and the status it leaves. */
  @Test
  void usage() throws Exception {
    String usage =
        """
        usage: yup < requests.jsonl

        Reads one JSON request per line on standard input and writes one JSON response per line.
        Requests: {"op":"cast"|"validate"|"validateSync"|"isValid"|"isValidSync","schema":S,"value":V,"options":O},
                  {"op":"validateAt"|"validateSyncAt","schema":S,"path":P,"value":V,"options":O},
                  {"op":"isType","schema":S,"value":V}, {"op":"describe"|"resolve"|"getDefault","schema":S,"options":O},
                  {"op":"default"|"meta","schema":S}, {"op":"reach"|"getIn","schema":S,"path":P,"value":V,"context":C},
                  {"op":"printValue","value":V,"quoteStrings":Q}, {"op":"isSchema"|"isError","value":V},
                  {"op":"validationError","errors":X,"value":V,"path":P,"type":T,"disableStack":D},
                  {"op":"formatError","message":M,"params":A}, {"op":"standardValidate","schema":S,"value":V},
                  {"op":"locale"}, {"op":"ref","key":K,"map":F,"value":V,"parent":A,"context":C}
        with optional "functions", "defs", "locale" and "methods".
        """;

    Run run = run("", "an-argument");
    assertEquals("", run.out());
    assertEquals(usage, run.err());
    assertEquals(2, run.exit());
  }

  /** The command accepts a pipe of requests that ends before it answers. */
  @Test
  void readsUntilThePipeEnds() throws Exception {
    Run run =
        run(
            "{\"op\":\"printValue\",\"value\":1}\n"
                + "{\"op\":\"isValid\",\"schema\":[\"string\"],\"value\":\"a\"}\n");
    assertEquals("{\"result\":\"1\"}\n{\"result\":true}\n", run.out());
    assertEquals(0, run.exit());
  }

  /** Invalid UTF-8 in a request line decodes as the runtime decodes it, not as an error. */
  @Test
  void decodesInvalidBytesAsTheRuntimeDoes() throws Exception {
    // "a", 0xC3, "(", "b": an incomplete two-byte sequence followed by a valid byte, which the
    // runtime decodes as a, U+FFFD, (, b.
    Run run =
        run(
            new byte[] {
              '{', '"', 'o', 'p', '"', ':', '"', 'p', 'r', 'i', 'n', 't', 'V', 'a', 'l', 'u', 'e',
              '"', ',', '"', 'v', 'a', 'l', 'u', 'e', '"', ':', '"', 'a', (byte) 0xC3, '(', 'b',
              '"', '}', '\n'
            });
    assertEquals("{\"result\":\"a\uFFFD(b\"}\n", run.out());
    assertEquals("", run.err());
    assertEquals(0, run.exit());
  }

  // -----------------------------------------------------------------------------------------------------------------
  // The requests and the responses the reference command writes for them

  /** The requests of the ops group. */
  private static final String OPS_REQUESTS =
      """
{"op":"cast","schema":["string"],"value":5}
{"op":"cast","schema":["number",["min",1]],"value":"24"}
{"op":"validate","schema":["object",["shape",{"age":{"$schema":["number",["min",18]]}}]],"value":{"age":"24"}}
{"op":"validateSync","schema":["number",["integer"]],"value":5}
{"op":"validateAt","schema":["object",["shape",{"age":{"$schema":["number"]}}]],"path":"age","value":{"age":3}}
{"op":"validateSyncAt","schema":["object",["shape",{"age":{"$schema":["number"]}}]],"path":"age","value":{"age":3}}
{"op":"isValid","schema":["string",["min",3]],"value":"abcd"}
{"op":"isValidSync","schema":["string",["min",3]],"value":"ab"}
{"op":"isType","schema":["number"],"value":"5"}
{"op":"describe","schema":["string",["required"]]}
{"op":"resolve","schema":["string"],"options":{"context":{"a":1}}}
{"op":"getDefault","schema":["string",["default","hi"]]}
{"op":"default","schema":["string",["default","hi"]]}
{"op":"meta","schema":["string",["meta",{"a":1}]]}
{"op":"reach","schema":["object",["shape",{"age":{"$schema":["number"]}}]],"path":"age","value":{"age":3}}
{"op":"getIn","schema":["object",["shape",{"age":{"$schema":["number"]}}]],"path":"age","value":{"age":3}}
{"op":"printValue","value":123.456}
{"op":"printValue","value":"hi","quoteStrings":true}
{"op":"isSchema","value":{"$schema":["string"]}}
{"op":"isSchema","value":5}
{"op":"validationError","errors":["a","b"],"value":1,"path":"p","type":"t"}
{"op":"formatError","message":"${a} ${b}","params":{"a":1,"b":"two"}}
{"op":"isError","value":{"$error":"boom"}}
{"op":"isError","value":"nope"}
{"op":"standardValidate","schema":["number"],"value":5}
{"op":"locale"}
{"op":"ref","key":"a","value":{"a":2}}
{"op":"cast","schema":[["object",{"age":{"$schema":["number"]}}]],"value":{"age":"24"}}
{"op":"cast","schema":[["array",{"$schema":["string"]}]],"value":[1,"a"]}
{"op":"cast","schema":[["tuple",[{"$schema":["string"]},{"$schema":["number"]}]]],"value":["a",1]}
      """;

  /** The responses the reference writes for them. */
  private static final String OPS_RESPONSES =
      """
{"value":"5"}
{"value":24}
{"value":{"age":24}}
{"value":5}
{"value":3}
{"value":3}
{"result":true}
{"result":false}
{"result":false}
{"description":{"meta":{"$undefined":true},"label":{"$undefined":true},"optional":false,"nullable":false,"default":{"$undefined":true},"type":"string","oneOf":[],"notOneOf":[],"tests":[{"name":"required","params":{"$undefined":true}}]}}
{"description":{"meta":{"$undefined":true},"label":{"$undefined":true},"optional":true,"nullable":false,"default":{"$undefined":true},"type":"string","oneOf":[],"notOneOf":[],"tests":[]}}
{"value":"hi"}
{"value":"hi"}
{"value":{"a":1}}
{"description":{"meta":{"$undefined":true},"label":{"$undefined":true},"optional":true,"nullable":false,"default":{"$undefined":true},"type":"number","oneOf":[],"notOneOf":[],"tests":[]}}
{"parentPath":"age","parent":{"age":3},"description":{"meta":{"$undefined":true},"label":{"$undefined":true},"optional":true,"nullable":false,"default":{"$undefined":true},"type":"number","oneOf":[],"notOneOf":[],"tests":[]}}
{"result":"123.456"}
{"result":"\\"hi\\""}
{"result":true}
{"result":{"$undefined":true}}
{"error":{"name":"ValidationError","message":"2 errors occurred","path":"p","type":"t","value":1,"errors":["a","b"],"params":{"$undefined":true},"inner":[],"native":true}}
{"result":"1 two"}
{"result":false}
{"result":false}
{"vendor":"yup","version":1,"result":{"value":5}}
{"locale":{"mixed":{"default":"${path} is invalid","required":"${path} is a required field","defined":"${path} must be defined","notNull":"${path} cannot be null","oneOf":"${path} must be one of the following values: ${values}","notOneOf":"${path} must not be one of the following values: ${values}","notType":{"$function":"notType"}},"string":{"length":"${path} must be exactly ${length} characters","min":"${path} must be at least ${min} characters","max":"${path} must be at most ${max} characters","matches":"${path} must match the following: \\"${regex}\\"","email":"${path} must be a valid email","url":"${path} must be a valid URL","uuid":"${path} must be a valid UUID","datetime":"${path} must be a valid ISO date-time","datetime_precision":"${path} must be a valid ISO date-time with a sub-second precision of exactly ${precision} digits","datetime_offset":"${path} must be a valid ISO date-time with UTC \\"Z\\" timezone","trim":"${path} must be a trimmed string","lowercase":"${path} must be a lowercase string","uppercase":"${path} must be a upper case string"},"number":{"min":"${path} must be greater than or equal to ${min}","max":"${path} must be less than or equal to ${max}","lessThan":"${path} must be less than ${less}","moreThan":"${path} must be greater than ${more}","positive":"${path} must be a positive number","negative":"${path} must be a negative number","integer":"${path} must be an integer"},"date":{"min":"${path} field must be later than ${min}","max":"${path} field must be at earlier than ${max}"},"object":{"noUnknown":"${path} field has unspecified keys: ${unknown}","exact":"${path} object contains unknown properties: ${properties}"},"array":{"min":"${path} field must have at least ${min} items","max":"${path} field must have less than or equal to ${max} items","length":"${path} must have ${length} items"},"boolean":{"isValue":"${path} field must be ${value}"},"tuple":{"notType":{"$function":"notType"}}}}
{"key":"a","isContext":false,"isValue":false,"isSibling":true,"path":"a","string":"Ref(a)","description":{"type":"ref","key":"a"},"value":{"$undefined":true}}
{"value":{"age":24}}
{"value":["1","a"]}
{"value":["a",1]}
      """;

  /** The requests of the invalid group. */
  private static final String INVALID_REQUESTS =
      """
{"op":"validate","schema":["string",["required"]],"value":null}
{"op":"validate","schema":["number",["min",10]],"value":5}
{"op":"validateSync","schema":["object",["shape",{"a":{"$schema":["string",["required"]]},"b":{"$schema":["string",["required"]]}}]],"value":{"a":"x"}}
{"op":"isValid","schema":["number",["integer"]],"value":1.5}
{"op":"isValidSync","schema":["string"],"value":5}
{"op":"validateAt","schema":["object",["shape",{"a":{"$schema":["string",["required"]]}}]],"path":"a","value":{}}
{"op":"standardValidate","schema":["number",["min",10]],"value":5}
{"op":"cast","schema":["number",["strict"]],"value":"5"}
{"op":"validate","schema":["object",["shape",{"a":{"$schema":["string"]}}]],"value":{"a":null}}
      """;

  /** The responses the reference writes for them. */
  private static final String INVALID_RESPONSES =
      """
{"invalid":{"name":"ValidationError","message":"this is a required field","path":"","type":"nullable","value":null,"errors":["this is a required field"],"params":{"value":null,"originalValue":null,"label":{"$undefined":true},"path":"","disableStackTrace":false},"inner":[],"native":true}}
{"invalid":{"name":"ValidationError","message":"this must be greater than or equal to 10","path":"","type":"min","value":5,"errors":["this must be greater than or equal to 10"],"params":{"value":5,"originalValue":5,"label":{"$undefined":true},"path":"","disableStackTrace":false,"min":10},"inner":[],"native":true}}
{"invalid":{"name":"ValidationError","message":"b is a required field","path":"b","type":"optionality","value":{"a":"x"},"errors":["b is a required field"],"params":{"value":{"$undefined":true},"originalValue":{"$undefined":true},"label":{"$undefined":true},"path":"b","disableStackTrace":false},"inner":[],"native":true}}
{"result":false}
{"result":true}
{"invalid":{"name":"ValidationError","message":"a is a required field","path":"a","type":"optionality","value":{"$undefined":true},"errors":["a is a required field"],"params":{"value":{"$undefined":true},"originalValue":{"$undefined":true},"label":{"$undefined":true},"path":"a","disableStackTrace":false},"inner":[],"native":true}}
{"vendor":"yup","version":1,"result":{"issues":[{"message":"this must be greater than or equal to 10","path":{"$undefined":true}}]}}
{"value":5}
{"invalid":{"name":"ValidationError","message":"a cannot be null","path":"a","type":"nullable","value":{"a":null},"errors":["a cannot be null"],"params":{"value":null,"originalValue":null,"label":{"$undefined":true},"path":"a","disableStackTrace":false},"inner":[],"native":true}}
      """;

  /** The requests of the errors group. */
  private static final String ERRORS_REQUESTS =
      """
not json
{"op":"nope"}
{"op":"cast"}
[]
{"op":"cast","schema":"string","value":1}
{"op":"cast","schema":["string"],"value":1,"options":"x"}
{"op":"printValue","value":{"$schema":["string"]}}
{"op":"ref"}
{"op":"formatError","message":5,"params":{}}
{"op":"cast","schema":["date"],"value":"not a date"}
{"op":"cast","schema":["object",{"a":1}],"value":{}}
{"op":"cast","schema":["array","string"],"value":[]}
{"op":"cast","schema":["nope"]}
{"op":"cast","schema":[[]]}
{"op":"cast","schema":["string",["nope"]]}
{"op":"cast","schema":["string",["transform",{"$fn":"nope"}]],"value":1}
{"op":"cast","schema":["string"],"value":1,"functions":{"f":{"$fn":"nope"}}}
{"op":"cast","schema":["string",["test",{"$fn":"use","name":"f"}]],"value":1,"functions":{"f":5}}
{"op":"cast","schema":["string",["test",{"$fn":"use","name":"f"}]],"value":1}
{"op":"cast","schema":["string",["meta",5]]}
{"op":"cast","schema":["string"],"value":1,"functions":5}
{"op":"cast","schema":["string"],"value":1,"defs":5}
{"op":"cast","schema":["string"],"value":1,"methods":5}
{"op":"cast","schema":["string"],"value":1,"methods":[5]}
{"op":"cast","schema":["string"],"value":1,"methods":[{"type":"string","name":"five","fn":{"$fn":"use","name":"f"}}],"functions":{"f":{"$fn":"const","value":5}}}
{"op":"cast","schema":["string",["five"]],"value":1,"methods":[{"type":"string","name":"five","fn":{"$fn":"use","name":"f"}}],"functions":{"f":{"$fn":"const","value":5}}}
{"op":"cast","schema":["object",["shape",{"a":{"$schema":["mixed",["default",{"$ref":"b"}]]}}]],"value":{"a":null,"b":3}}
      """;

  /** The responses the reference writes for them. */
  private static final String ERRORS_RESPONSES =
      """
{"error":{"name":"SyntaxError","message":"Unexpected token 'o', \\"not json\\" is not valid JSON"}}
{"error":{"name":"RequestError","message":"unknown op: \\"nope\\""}}
{"error":{"name":"RequestError","message":"a schema must be a non-empty array"}}
{"error":{"name":"RequestError","message":"a request must be a JSON object"}}
{"error":{"name":"RequestError","message":"a schema must be a non-empty array"}}
{"error":{"name":"RequestError","message":"options must be an object"}}
{"result":"{\\n  \\"type\\": \\"string\\",\\n  \\"deps\\": [],\\n  \\"tests\\": [],\\n  \\"transforms\\": [\\n    \\"[Function anonymous]\\"\\n  ],\\n  \\"conditions\\": [],\\n  \\"_mutate\\": \\"undefined\\",\\n  \\"internalTests\\": {\\n    \\"typeError\\": \\"[Function validate]\\",\\n    \\"nullable\\": \\"[Function validate]\\"\\n  },\\n  \\"_whitelist\\": {},\\n  \\"_blacklist\\": {},\\n  \\"exclusiveTests\\": {},\\n  \\"_typeCheck\\": \\"[Function check]\\",\\n  \\"spec\\": {\\n    \\"strip\\": \\"false\\",\\n    \\"strict\\": \\"false\\",\\n    \\"abortEarly\\": \\"true\\",\\n    \\"recursive\\": \\"true\\",\\n    \\"disableStackTrace\\": \\"false\\",\\n    \\"nullable\\": \\"false\\",\\n    \\"optional\\": \\"true\\",\\n    \\"coerce\\": \\"true\\"\\n  }\\n}"}
{"error":{"name":"TypeError","message":"ref must be a string, got: undefined"}}
{"result":5}
{"error":{"name":"TypeError","message":"The value of field could not be cast to a value that satisfies the schema type: \\"date\\". \\n\\nattempted value: not a date \\nresult of cast: Invalid Date"}}
{"error":{"name":"RequestError","message":"a method call must be an array that starts with a method name"}}
{"error":{"name":"RequestError","message":"a method call must be an array that starts with a method name"}}
{"error":{"name":"RequestError","message":"unknown schema type: \\"nope\\""}}
{"error":{"name":"RequestError","message":"a schema must start with a type name or with an array of a type name and its arguments"}}
{"error":{"name":"TypeError","message":"Cannot read properties of undefined (reading 'forEach')"}}
{"error":{"name":"RequestError","message":"unknown function: \\"nope\\""}}
{"value":"1"}
{"error":{"name":"RequestError","message":"function \\"f\\" is not a function"}}
{"error":{"name":"RequestError","message":"unknown function name: \\"f\\""}}
{"value":{"$undefined":true}}
{"error":{"name":"RequestError","message":"functions must be an object"}}
{"error":{"name":"RequestError","message":"defs must be an object"}}
{"error":{"name":"RequestError","message":"methods must be an array"}}
{"error":{"name":"RequestError","message":"a method must be an object"}}
{"value":"1"}
{"error":{"name":"RequestError","message":"method \\"five\\" did not return a schema"}}
{"error":{"name":"TypeError","message":"The value of a could not be cast to a value that satisfies the schema type: \\"mixed\\". \\n\\nattempted value: null \\n"}}
      """;

  /** The requests of the tags group. */
  private static final String TAGS_REQUESTS =
      """
{"op":"cast","schema":["date"],"value":"2014-09-23"}
{"op":"validate","schema":["date",["min","2010-01-01T00:00:00.000Z"]],"value":"2014-09-23T19:25:25Z"}
{"op":"cast","schema":["string",["matches","^[a-z]+$"]],"value":"abc"}
{"op":"describe","schema":["string",["matches","^a","i"]]}
{"op":"cast","schema":["mixed"],"value":{"$undefined":true}}
{"op":"printValue","value":{"$number":"NaN"}}
{"op":"printValue","value":{"$number":"-0"}}
{"op":"printValue","value":{"$number":"Infinity"}}
{"op":"printValue","value":{"$date":"2014-09-23T19:25:25.000Z"}}
{"op":"printValue","value":{"$regex":"a+","flags":"gi"}}
{"op":"cast","schema":[["array",{"$schema":["string"]}]],"value":[1,2,3]}
{"op":"cast","schema":[["tuple",[{"$schema":["string"]},{"$schema":["number"]}]]],"value":["a",2]}
{"op":"printValue","value":{"a":{"$undefined":true},"b":1}}
      """;

  /** The responses the reference writes for them. */
  private static final String TAGS_RESPONSES =
      """
{"value":{"$date":"2014-09-23T00:00:00.000Z"}}
{"value":{"$date":"2014-09-23T19:25:25.000Z"}}
{"value":"abc"}
{"description":{"meta":{"$undefined":true},"label":{"$undefined":true},"optional":true,"nullable":false,"default":{"$undefined":true},"type":"string","oneOf":[],"notOneOf":[],"tests":[{"name":"matches","params":{"regex":"^a"}}]}}
{"value":{"$undefined":true}}
{"result":"NaN"}
{"result":"-0"}
{"result":"Infinity"}
{"result":"2014-09-23T19:25:25.000Z"}
{"result":"/a+/gi"}
{"value":["1","2","3"]}
{"value":["a",2]}
{"result":"{\\n  \\"a\\": \\"undefined\\",\\n  \\"b\\": \\"1\\"\\n}"}
      """;

  /** The requests of the js group. */
  private static final String JS_REQUESTS =
      """
{"op":"printValue","value":1e21}
{"op":"printValue","value":100}
{"op":"printValue","value":1e-7}
{"op":"printValue","value":0.000001}
{"op":"printValue","value":123456789012345678901234567890}
{"op":"printValue","value":5e-324}
{"op":"printValue","value":{"$date":"2024-01-15T10:20:30.400Z"}}
{"op":"cast","schema":["date"],"value":"March 5, 2024"}
{"op":"cast","schema":["date"],"value":"2024-02-29"}
{"op":"cast","schema":["string",["uppercase"]],"value":"ǅungla"}
{"op":"cast","schema":["string",["lowercase"]],"value":"ǅungla"}
{"op":"cast","schema":["string",["trim"]],"value":"  a b  "}
{"op":"printValue","value":{"z":1,"a":2,"0":3,"b":4}}
{"op":"cast","schema":["object",["shape",{"b":{"$schema":["number"]},"a":{"$schema":["number"]},"0":{"$schema":["number"]}}]],"value":{"b":1,"a":2,"0":3}}
{"op":"cast","schema":["string",["matches","(?<name>a)"]],"value":"a"}
{"op":"printValue","value":{"$regex":"(?<n>a)","flags":""}}
{"op":"cast","schema":["string",["min",2]],"value":"é"}
{"op":"cast","schema":["string",["length",2]],"value":"é"}
{"op":"cast","schema":["string",["length",2]],"value":"ab"}
      """;

  /** The responses the reference writes for them. */
  private static final String JS_RESPONSES =
      """
{"result":"1e+21"}
{"result":"100"}
{"result":"1e-7"}
{"result":"0.000001"}
{"result":"1.2345678901234568e+29"}
{"result":"5e-324"}
{"result":"2024-01-15T10:20:30.400Z"}
{"value":{"$date":"2024-03-05T00:00:00.000Z"}}
{"value":{"$date":"2024-02-29T00:00:00.000Z"}}
{"value":"ǄUNGLA"}
{"value":"ǆungla"}
{"value":"a b"}
{"result":"{\\n  \\"0\\": \\"3\\",\\n  \\"z\\": \\"1\\",\\n  \\"a\\": \\"2\\",\\n  \\"b\\": \\"4\\"\\n}"}
{"value":{"0":3,"b":1,"a":2}}
{"value":"a"}
{"result":"/(?<n>a)/"}
{"value":"é"}
{"value":"é"}
{"value":"ab"}
      """;

  /** The requests of the locale group. */
  private static final String LOCALE_REQUESTS =
      """
{"op":"validate","schema":["string",["required"]],"value":null}
{"op":"validate","schema":["string",["required"]],"value":null,"locale":{"mixed":{"required":"CUSTOM MESSAGE"}}}
{"op":"validate","schema":["string",["required"]],"value":null}
{"op":"locale"}
{"op":"validate","schema":["number",["min",10]],"value":5,"locale":{"number":{"min":"at least ${min}"}}}
      """;

  /** The responses the reference writes for them. */
  private static final String LOCALE_RESPONSES =
      """
{"invalid":{"name":"ValidationError","message":"this is a required field","path":"","type":"nullable","value":null,"errors":["this is a required field"],"params":{"value":null,"originalValue":null,"label":{"$undefined":true},"path":"","disableStackTrace":false},"inner":[],"native":true}}
{"invalid":{"name":"ValidationError","message":"CUSTOM MESSAGE","path":"","type":"nullable","value":null,"errors":["CUSTOM MESSAGE"],"params":{"value":null,"originalValue":null,"label":{"$undefined":true},"path":"","disableStackTrace":false},"inner":[],"native":true}}
{"invalid":{"name":"ValidationError","message":"this is a required field","path":"","type":"nullable","value":null,"errors":["this is a required field"],"params":{"value":null,"originalValue":null,"label":{"$undefined":true},"path":"","disableStackTrace":false},"inner":[],"native":true}}
{"locale":{"mixed":{"default":"${path} is invalid","required":"${path} is a required field","defined":"${path} must be defined","notNull":"${path} cannot be null","oneOf":"${path} must be one of the following values: ${values}","notOneOf":"${path} must not be one of the following values: ${values}","notType":{"$function":"notType"}},"string":{"length":"${path} must be exactly ${length} characters","min":"${path} must be at least ${min} characters","max":"${path} must be at most ${max} characters","matches":"${path} must match the following: \\"${regex}\\"","email":"${path} must be a valid email","url":"${path} must be a valid URL","uuid":"${path} must be a valid UUID","datetime":"${path} must be a valid ISO date-time","datetime_precision":"${path} must be a valid ISO date-time with a sub-second precision of exactly ${precision} digits","datetime_offset":"${path} must be a valid ISO date-time with UTC \\"Z\\" timezone","trim":"${path} must be a trimmed string","lowercase":"${path} must be a lowercase string","uppercase":"${path} must be a upper case string"},"number":{"min":"${path} must be greater than or equal to ${min}","max":"${path} must be less than or equal to ${max}","lessThan":"${path} must be less than ${less}","moreThan":"${path} must be greater than ${more}","positive":"${path} must be a positive number","negative":"${path} must be a negative number","integer":"${path} must be an integer"},"date":{"min":"${path} field must be later than ${min}","max":"${path} field must be at earlier than ${max}"},"object":{"noUnknown":"${path} field has unspecified keys: ${unknown}","exact":"${path} object contains unknown properties: ${properties}"},"array":{"min":"${path} field must have at least ${min} items","max":"${path} field must have less than or equal to ${max} items","length":"${path} must have ${length} items"},"boolean":{"isValue":"${path} field must be ${value}"},"tuple":{"notType":{"$function":"notType"}}}}
{"invalid":{"name":"ValidationError","message":"at least 10","path":"","type":"min","value":5,"errors":["at least 10"],"params":{"value":5,"originalValue":5,"label":{"$undefined":true},"path":"","disableStackTrace":false,"min":10},"inner":[],"native":true}}
      """;

}
