package org.formulajs;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.formulajs.cli.Main;
import org.formulajs.cli.Registry;
import org.junit.jupiter.api.Test;

/** The command: one JSON request per line in, one JSON response per line out. */
class CommandTest {
  private static String answers(String requests) {
    StringBuilder output = new StringBuilder();
    Main.run(requests, output);
    return output.toString();
  }

  private static boolean failed(String requests) {
    return Main.run(requests, new StringBuilder());
  }

  @Test
  void everyRequestGetsOneResponseLine() {
    assertEquals("{\"result\":3}\n{\"result\":10}\n",
        answers("{\"op\":\"ABS\",\"args\":[-3]}\n{\"op\":\"SUM\",\"args\":[[1,2,3],4]}\n"));
    assertEquals("{\"result\":1}\n", answers("{\"op\":\"ABS\",\"args\":[-1]}"));
    assertEquals("{\"result\":1}\n", answers("\n\n{\"op\":\"ABS\",\"args\":[-1]}\n\n"));
    assertEquals("", answers(""));
    assertEquals("", answers("\n\n"));
  }

  @Test
  void theValueNotationIsReadAndWritten() {
    // A NaN is not a number the library parses, so ABS answers an error value for it.
    assertEquals("{\"result\":{\"error\":\"#VALUE!\"}}\n",
        answers("{\"op\":\"ABS\",\"args\":[{\"number\":\"NaN\"}]}"));
    assertEquals("{\"result\":{\"number\":\"NaN\"}}\n",
        answers("{\"op\":\"utils.date.dateToSerial\",\"args\":[\"x\"]}"));
    assertEquals("{\"result\":{\"number\":\"Infinity\"}}\n",
        answers("{\"op\":\"ABS\",\"args\":[{\"number\":\"-Infinity\"}]}"));
    assertEquals("{\"result\":{\"number\":\"-0\"}}\n",
        answers("{\"op\":\"utils.symbols.MULTIPLY\",\"args\":[-1,0]}"));
    assertEquals("{\"result\":{\"error\":\"#DIV/0!\"}}\n",
        answers("{\"op\":\"utils.symbols.DIVIDE\",\"args\":[1,0]}"));
    assertEquals("{\"result\":{\"error\":\"#VALUE!\"}}\n",
        answers("{\"op\":\"ABS\",\"args\":[{\"error\":\"#VALUE!\"}]}"));
    assertEquals("{\"result\":{\"date\":\"2020-01-01T00:00:00.000Z\"}}\n",
        answers("{\"op\":\"DATEVALUE\",\"args\":[\"2020-01-01\"]}"));
    assertEquals("{\"result\":{\"date\":null}}\n",
        answers("{\"op\":\"DATE\",\"args\":[{\"date\":\"2020-01-01\"}]}"));
    assertEquals("{\"result\":{\"undefined\":true}}\n", answers("{\"op\":\"TYPE\",\"args\":[{\"undefined\":true}]}"));
    assertEquals("{\"result\":[[1,0],[0,1]]}\n", answers("{\"op\":\"MUNIT\",\"args\":[2]}"));
    assertEquals("{\"result\":[[1,3],[2,4]]}\n", answers("{\"op\":\"TRANSPOSE\",\"args\":[[[1,2],[3,4]]]}"));
    assertEquals("{\"result\":3}\n", answers("{\"op\":\"LEN\",\"args\":[\"\\ud83d\\ude00a\"]}"));
  }

  @Test
  void theSerialMemberSwitchesTheDateFunctions() {
    assertEquals("{\"result\":39507}\n", answers("{\"op\":\"DATE\",\"args\":[2008,2,29],\"serial\":true}"));
    assertEquals("{\"result\":{\"date\":\"2008-02-29T00:00:00.000Z\"}}\n",
        answers("{\"op\":\"DATE\",\"args\":[2008,2,29],\"serial\":false}"));
    assertEquals("{\"result\":{\"date\":\"2008-02-29T00:00:00.000Z\"}}\n",
        answers("{\"op\":\"DATE\",\"args\":[2008,2,29]}"));
    // The switch is turned back off even when the call throws.
    answers("{\"op\":\"DATEDIF\",\"args\":[1,2,3],\"serial\":true}");
    assertEquals("{\"result\":{\"date\":\"2008-02-29T00:00:00.000Z\"}}\n",
        answers("{\"op\":\"DATE\",\"args\":[2008,2,29]}"));
  }

  @Test
  void requestErrorsAreReported() {
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"a request must be a JSON object\"}}\n",
        answers("[1]"));
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"op must be a string\"}}\n",
        answers("{\"args\":[1]}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown op: \\\"NOPE\\\"\"}}\n",
        answers("{\"op\":\"NOPE\"}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"args must be an array\"}}\n",
        answers("{\"op\":\"ABS\",\"args\":1}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"serial must be a boolean\"}}\n",
        answers("{\"op\":\"ABS\",\"serial\":1}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"a tagged value must have one member\"}}\n",
        answers("{\"op\":\"ABS\",\"args\":[{}]}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown tag: \\\"nope\\\"\"}}\n",
        answers("{\"op\":\"ABS\",\"args\":[{\"nope\":1}]}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"bad number tag: \\\"nan\\\"\"}}\n",
        answers("{\"op\":\"ABS\",\"args\":[{\"number\":\"nan\"}]}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"bad error tag: \\\"#OTHER!\\\"\"}}\n",
        answers("{\"op\":\"ABS\",\"args\":[{\"error\":\"#OTHER!\"}]}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"bad date tag: null\"}}\n",
        answers("{\"op\":\"ABS\",\"args\":[{\"date\":null}]}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"bad undefined tag: false\"}}\n",
        answers("{\"op\":\"ABS\",\"args\":[{\"undefined\":false}]}"));
  }

  @Test
  void brokenLinesAreReportedAsSyntaxErrors() {
    assertEquals("{\"error\":{\"name\":\"SyntaxError\",\"message\":\"Unexpected end of JSON input\"}}\n",
        answers("[1,"));
    assertEquals("{\"error\":{\"name\":\"SyntaxError\",\"message\":"
        + "\"Expected property name or '}' in JSON at position 1 (line 1 column 2)\"}}\n",
        answers("{"));
    assertTrue(answers("x").contains("\"name\":\"SyntaxError\""));
  }

  @Test
  void errorsThrownByTheLibraryKeepTheirNameAndMessage() {
    assertEquals("{\"error\":{\"name\":\"TypeError\","
        + "\"message\":\"unit.toUpperCase is not a function\"}}\n",
        answers("{\"op\":\"DATEDIF\",\"args\":[1,2,3]}"));
    assertEquals("{\"error\":{\"name\":\"TypeError\","
        + "\"message\":\"Cannot read properties of undefined (reading 'length')\"}}\n",
        answers("{\"op\":\"HSTACK\",\"args\":[]}"));
    assertEquals("{\"error\":{\"name\":\"RangeError\",\"message\":\"Invalid array length\"}}\n",
        answers("{\"op\":\"REPT\",\"args\":[\"a\",-2]}"));
  }

  @Test
  void theStatusTellsWhetherEveryRequestSucceeded() {
    assertFalse(failed("{\"op\":\"ABS\",\"args\":[-1]}\n"));
    assertFalse(failed(""));
    assertTrue(failed("{\"op\":\"NOPE\"}\n"));
    assertTrue(failed("{\"op\":\"ABS\",\"args\":[-1]}\nbad\n"));
    // An error value is a result, not a failure.
    assertFalse(failed("{\"op\":\"ABS\",\"args\":[\"x\"]}\n"));
  }

  @Test
  void theOperationsAreTheFunctionsOfTheLibrary() {
    assertEquals(455, Registry.operations().size());
    assertTrue(Registry.operations().containsKey("ISO.CEILING.PRECISE"));
    assertTrue(Registry.operations().containsKey("utils.date.serialToDate"));
    assertTrue(Registry.operations().containsKey("utils.symbols.POW"));
    assertTrue(Registry.operations().containsKey("T.DIST.2T"));
    assertTrue(Registry.operations().containsKey("TAKE"));
    // The functions whose answers are not deterministic are left out.
    assertFalse(Registry.operations().containsKey("NOW"));
    assertFalse(Registry.operations().containsKey("TODAY"));
    assertFalse(Registry.operations().containsKey("RAND"));
    assertFalse(Registry.operations().containsKey("RANDBETWEEN"));
    assertFalse(Registry.operations().containsKey("ERFPRECISE"));
  }
}
