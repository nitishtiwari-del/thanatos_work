/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.cli;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

/** The protocol of the command: one JSON request in, one JSON response out. */
public class CommandTest {
  /** The response to one request, as the command writes it. */
  private static String answer(String request) {
    boolean[] failed = {false};
    return Main.responseFor(request, failed);
  }

  /** Whether a request is answered with an error response. */
  private static boolean failed(String request) {
    boolean[] failed = {false};
    Main.responseFor(request, failed);
    return failed[0];
  }

  /** Lets the runtime tests reach the UTF-8 decoding of the command. */
  public static String decodeInput(byte[] bytes) {
    return Utf8.decode(bytes);
  }

  @Test
  void castAndValidate() {
    assertEquals("{\"value\":\"5\"}",
        answer("{\"op\":\"cast\",\"schema\":[\"string\"],\"value\":5}"));
    assertEquals("{\"result\":true}",
        answer("{\"op\":\"isValidSync\",\"schema\":[\"string\"],\"value\":\"a\"}"));
    assertEquals("{\"result\":false}",
        answer("{\"op\":\"isValidSync\",\"schema\":[\"number\"],\"value\":\"a\"}"));
  }

  @Test
  void aFailedValidationIsNotAnErrorResponse() {
    String response = answer(
        "{\"op\":\"validateSync\",\"schema\":[\"string\",[\"min\",3]],\"value\":\"a\"}");
    assertTrue(response.startsWith("{\"invalid\":{\"name\":\"ValidationError\""));
    assertFalse(failed(
        "{\"op\":\"validateSync\",\"schema\":[\"string\",[\"min\",3]],\"value\":\"a\"}"));
  }

  @Test
  void asynchronousOperationsAreAwaited() {
    assertEquals("{\"result\":true}",
        answer("{\"op\":\"isValid\",\"schema\":[\"string\"],\"value\":\"a\"}"));
    assertEquals("{\"value\":\"a\"}",
        answer("{\"op\":\"validate\",\"schema\":[\"string\"],\"value\":\"a\"}"));
    assertEquals("{\"vendor\":\"yup\",\"version\":1,\"result\":{\"value\":\"a\"}}",
        answer("{\"op\":\"standardValidate\",\"schema\":[\"string\"],\"value\":\"a\"}"));
  }

  @Test
  void tagsCarryWhatJsonCannot() {
    assertEquals("{\"result\":\"NaN\"}",
        answer("{\"op\":\"printValue\",\"value\":{\"$number\":\"NaN\"}}"));
    assertEquals("{\"value\":{\"$undefined\":true}}",
        answer("{\"op\":\"cast\",\"schema\":[\"mixed\"],\"value\":{\"$undefined\":true}}"));
    assertEquals("{\"value\":{\"$date\":\"1970-01-01T00:00:00.000Z\"}}",
        answer("{\"op\":\"cast\",\"schema\":[\"date\"],\"value\":{\"$date\":0}}"));
    assertEquals("{\"value\":{\"$regex\":\"a\",\"flags\":\"g\"}}",
        answer("{\"op\":\"cast\",\"schema\":[\"mixed\"],"
            + "\"value\":{\"$regex\":\"a\",\"flags\":\"g\"}}"));
    assertEquals("{\"value\":[\"1\",{\"$hole\":true},\"3\"]}",
        answer("{\"op\":\"cast\",\"schema\":[[\"array\",{\"$schema\":[\"string\"]}]],"
            + "\"value\":[1,{\"$hole\":true},3]}"));
    assertEquals("{\"value\":{\"$object\":{\"$a\":1}}}",
        answer("{\"op\":\"cast\",\"schema\":[\"mixed\"],"
            + "\"value\":{\"$object\":{\"$a\":1}}}"));
  }

  @Test
  void requestErrors() {
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown op: \\\"nope\\\"\"}}",
        answer("{\"op\":\"nope\"}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown op: undefined\"}}",
        answer("{}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\","
        + "\"message\":\"a request must be a JSON object\"}}", answer("5"));
    assertEquals("{\"error\":{\"name\":\"RequestError\","
            + "\"message\":\"a schema must be a non-empty array\"}}",
        answer("{\"op\":\"cast\",\"schema\":[]}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\","
            + "\"message\":\"string schema has no method \\\"bogus\\\"\"}}",
        answer("{\"op\":\"cast\",\"schema\":[\"string\",[\"bogus\"]]}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\","
            + "\"message\":\"unknown tag: \\\"$nope\\\"\"}}",
        answer("{\"op\":\"printValue\",\"value\":{\"$nope\":1}}"));
    assertTrue(failed("{\"op\":\"nope\"}"));
  }

  @Test
  void aLineThatIsNotJsonIsASyntaxError() {
    assertEquals("{\"error\":{\"name\":\"SyntaxError\","
        + "\"message\":\"Unexpected end of JSON input\"}}", answer(" "));
    assertEquals("{\"error\":{\"name\":\"SyntaxError\","
        + "\"message\":\"Unexpected token 'x', \\\"x\\\" is not valid JSON\"}}", answer("x"));
  }

  @Test
  void functionsComeFromTheCatalog() {
    assertEquals("{\"value\":4}", answer("{\"op\":\"cast\",\"schema\":[\"number\","
        + "[\"transform\",{\"$fn\":\"double\"}]],\"value\":2}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\","
            + "\"message\":\"unknown function: \\\"nope\\\"\"}}",
        answer("{\"op\":\"cast\",\"schema\":[\"number\",[\"transform\",{\"$fn\":\"nope\"}]],"
            + "\"value\":2}"));
  }

  @Test
  void definitionsAreBuiltOncePerRequest() {
    assertEquals("{\"value\":[\"a\",\"1\"]}",
        answer("{\"op\":\"cast\",\"schema\":[[\"array\",{\"$def\":\"s\"}]],"
            + "\"value\":[\"a\",1],\"defs\":{\"s\":[\"string\"]}}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\","
            + "\"message\":\"definition \\\"loop\\\" refers to itself\"}}",
        answer("{\"op\":\"cast\",\"schema\":[[\"array\",{\"$def\":\"loop\"}]],"
            + "\"defs\":{\"loop\":[[\"array\",{\"$def\":\"loop\"}]]}}"));
  }

  @Test
  void methodsLastOnlyForTheirRequest() {
    assertEquals("{\"value\":\"x\"}",
        answer("{\"op\":\"cast\",\"schema\":[\"string\",[\"twice\"]],\"value\":\"x\","
            + "\"methods\":[{\"type\":\"string\",\"name\":\"twice\","
            + "\"fn\":{\"$fn\":\"method\",\"calls\":[[\"min\",2]]}}]}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\","
            + "\"message\":\"string schema has no method \\\"twice\\\"\"}}",
        answer("{\"op\":\"cast\",\"schema\":[\"string\",[\"twice\"]],\"value\":\"x\"}"));
    assertEquals("{\"error\":{\"name\":\"RequestError\","
            + "\"message\":\"addMethod would replace the existing member \\\"min\\\"\"}}",
        answer("{\"op\":\"cast\",\"schema\":[\"string\"],\"value\":\"x\","
            + "\"methods\":[{\"type\":\"string\",\"name\":\"min\","
            + "\"fn\":{\"$fn\":\"method\",\"calls\":[]}}]}"));
  }

  @Test
  void theLocaleIsRestoredAfterTheRequest() {
    assertEquals("{\"invalid\":{\"name\":\"ValidationError\",\"message\":\"CUSTOM\","
        + "\"path\":\"\",\"type\":\"optionality\",\"value\":{\"$undefined\":true},"
        + "\"errors\":[\"CUSTOM\"],\"params\":{\"value\":{\"$undefined\":true},"
        + "\"originalValue\":{\"$undefined\":true},\"label\":{\"$undefined\":true},"
        + "\"path\":\"\",\"disableStackTrace\":false},\"inner\":[],\"native\":true}}",
        answer("{\"op\":\"validateSync\",\"schema\":[\"string\",[\"required\"]],"
            + "\"value\":{\"$undefined\":true},\"locale\":{\"mixed\":{\"required\":\"CUSTOM\"}}}"));
    assertTrue(answer("{\"op\":\"validateSync\",\"schema\":[\"string\",[\"required\"]],"
        + "\"value\":{\"$undefined\":true}}").contains("this is a required field"));
  }

  @Test
  void introspection() {
    assertEquals("{\"description\":{\"type\":\"ref\",\"key\":\"a\"}}",
        answer("{\"op\":\"reach\",\"schema\":[[\"object\",{\"a\":{\"$schema\":"
            + "[\"string\"]},\"b\":{\"$ref\":\"a\"}}]],\"path\":\"b\"}"));
    assertEquals("{\"key\":\"$a\",\"isContext\":true,\"isValue\":false,\"isSibling\":false,"
        + "\"path\":\"a\",\"string\":\"Ref($a)\",\"description\":{\"type\":\"ref\","
        + "\"key\":\"$a\"},\"value\":7}",
        answer("{\"op\":\"ref\",\"key\":\"$a\",\"context\":{\"a\":7}}"));
    assertEquals("{\"result\":true}",
        answer("{\"op\":\"isSchema\",\"value\":{\"$schema\":[\"string\"]}}"));
    assertEquals("{\"result\":null}", answer("{\"op\":\"isError\",\"value\":null}"));
  }
}
