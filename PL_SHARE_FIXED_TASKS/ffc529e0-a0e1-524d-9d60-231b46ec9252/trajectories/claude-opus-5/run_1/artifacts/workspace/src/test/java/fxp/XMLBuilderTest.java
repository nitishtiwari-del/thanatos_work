/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 */
package fxp;

import static fxp.TestSupport.build;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import fxp.builder.XMLBuilder;
import fxp.js.JSError;
import fxp.js.JSFunction;
import fxp.js.JSJson;
import fxp.js.JSObject;
import org.junit.jupiter.api.Test;

/**
 * Tests of the builder, covering the cases {@code spec/html_spec.js},
 * {@code spec/pi_spec.js}, {@code spec/pathExpression_spec.js} and {@code spec/nfr_spec.js}
 * build, and the round trips the parser's ordered output goes through.
 */
class XMLBuilderTest {

  @Test
  void buildsATagFromEachMember() {
    assertEquals("<a>text</a>", build("{\"a\":\"text\"}", null));
    assertEquals("<a>1</a><b>2</b>", build("{\"a\":1,\"b\":2}", null));
    assertEquals("<a>true</a>", build("{\"a\":true}", null));
  }

  @Test
  void buildsRepeatedTagsFromAnArray() {
    assertEquals("<a>1</a><a>2</a>", build("{\"a\":[1,2]}", null));
    assertEquals("<a><b>1</b></a><a><b>2</b></a>",
        build("{\"a\":[{\"b\":1},{\"b\":2}]}", null));
  }

  @Test
  void writesAttributesFromPrefixedMembers() {
    assertEquals("<a b=\"1\">text</a>",
        build("{\"a\":{\"@_b\":\"1\",\"#text\":\"text\"}}", "{\"ignoreAttributes\":false}"));
    assertEquals("<a><@_b>1</@_b>text</a>",
        build("{\"a\":{\"@_b\":\"1\",\"#text\":\"text\"}}", null));
  }

  @Test
  void suppressesABooleanAttributeValue() {
    assertEquals("<a b></a>",
        build("{\"a\":{\"@_b\":\"true\"}}", "{\"ignoreAttributes\":false}"));
    assertEquals("<a b=\"true\"></a>", build("{\"a\":{\"@_b\":\"true\"}}",
        "{\"ignoreAttributes\":false,\"suppressBooleanAttributes\":false}"));
  }

  @Test
  void closesAnEmptyTagAccordingToTheOptions() {
    assertEquals("<a></a>", build("{\"a\":\"\"}", null));
    assertEquals("<a/>", build("{\"a\":\"\"}", "{\"suppressEmptyNode\":true}"));
    assertEquals("<a/>", build("{\"a\":null}", null));
  }

  @Test
  void writesAnUnpairedTagWithoutAClosingTag() {
    assertEquals("<br>", build("{\"br\":\"\"}", "{\"unpairedTags\":[\"br\"]}"));
    assertEquals("<br/>", build("{\"br\":\"\"}",
        "{\"unpairedTags\":[\"br\"],\"suppressUnpairedNode\":false}"));
  }

  @Test
  void escapesTheCharactersOfTheEntitiesOption() {
    assertEquals("<a>&amp;&lt;&gt;&apos;&quot;</a>", build("{\"a\":\"&<>'\\\"\"}", null));
    assertEquals("<a>&<>'\"</a>", build("{\"a\":\"&<>'\\\"\"}",
        "{\"processEntities\":false}"));
  }

  @Test
  void escapesTheQuotesOfAnAttributeValue() {
    assertEquals("<a b=\"&amp;&quot;&apos;\"></a>",
        build("{\"a\":{\"@_b\":\"&\\\"'\"}}", "{\"ignoreAttributes\":false}"));
  }

  @Test
  void writesCdataAndCommentMembers() {
    assertEquals("<a><![CDATA[x<y]]></a>",
        build("{\"a\":{\"__cdata\":\"x<y\"}}", "{\"cdataPropName\":\"__cdata\"}"));
    assertEquals("<a><!--note--></a>",
        build("{\"a\":{\"#comment\":\"note\"}}", "{\"commentPropName\":\"#comment\"}"));
    assertEquals("<a><![CDATA[]]]]><![CDATA[>]]></a>",
        build("{\"a\":{\"__cdata\":\"]]>\"}}", "{\"cdataPropName\":\"__cdata\"}"));
    assertEquals("<a><!--- - - x- --></a>",
        build("{\"a\":{\"#comment\":\"--- x-\"}}", "{\"commentPropName\":\"#comment\"}"));
  }

  @Test
  void writesAProcessingInstructionWithoutContent() {
    assertEquals("<?xml version=\"1.0\"?><a>x</a>",
        build("{\"?xml\":{\"@_version\":\"1.0\"},\"a\":\"x\"}",
            "{\"ignoreAttributes\":false}"));
  }

  @Test
  void indentsWhenFormatIsOn() {
    assertEquals("<a>\n  <b>1</b>\n</a>\n", build("{\"a\":{\"b\":1}}", "{\"format\":true}"));
    assertEquals("<a>\n\t<b>1</b>\n</a>\n",
        build("{\"a\":{\"b\":1}}", "{\"format\":true,\"indentBy\":\"\\t\"}"));
  }

  @Test
  void buildsFromTheOrderedForm() {
    assertEquals("<a><b>1</b>text</a>",
        build("[{\"a\":[{\"b\":[{\"#text\":1}]},{\"#text\":\"text\"}]}]",
            "{\"preserveOrder\":true}"));
    assertEquals("<a b=\"1\"></a>",
        build("[{\"a\":[],\":@\":{\"@_b\":\"1\"}}]",
            "{\"preserveOrder\":true,\"ignoreAttributes\":false}"));
  }

  @Test
  void roundTripsADocumentThroughTheOrderedForm() {
    String xml = "<?xml version=\"1.0\"?><root a=\"1\"><item>1</item><item>2</item>"
        + "<!--c--><![CDATA[raw]]>text</root>";
    String options = "{\"preserveOrder\":true,\"ignoreAttributes\":false,"
        + "\"cdataPropName\":\"__cdata\",\"commentPropName\":\"#comment\"}";
    Object ordered = new fxp.parser.XMLParser(JSJson.parse(options)).parse(xml, null);
    assertEquals(xml, new XMLBuilder(JSJson.parse(options)).build(ordered));
  }

  @Test
  void groupsOneListWhenAsked() {
    assertEquals("<a><b>1</b><b>2</b></a>",
        build("{\"a\":{\"b\":[1,2]}}", null));
    assertEquals("<a><b>12</b></a>",
        build("{\"a\":{\"b\":[1,2]}}", "{\"oneListGroup\":true}"));
  }

  @Test
  void wrapsAnArrayInTheNamedNode() {
    assertEquals("<item>1</item><item>2</item>",
        build("[1,2]", "{\"arrayNodeName\":\"item\"}"));
  }

  @Test
  void keepsTheContentOfAStopNodeAsItIs() {
    assertEquals("<a><b>x<y></b></a>",
        build("{\"a\":{\"b\":{\"#text\":\"x<y>\"}}}", "{\"stopNodes\":[\"a.b\"]}"));
  }

  @Test
  void letsTheValueProcessorsSeeTheValues() {
    JSObject options = new JSObject();
    options.put("ignoreAttributes", Boolean.FALSE);
    options.put("tagValueProcessor", (JSFunction) args -> "[" + args[0] + ":" + args[1] + "]");
    options.put("attributeValueProcessor", (JSFunction) args -> "(" + args[0] + ":" + args[1]
        + ")");
    assertEquals("<a b=\"(b:1)\">[#text:x]</a>",
        new XMLBuilder(options).build(JSJson.parse("{\"a\":{\"@_b\":\"1\",\"#text\":\"x\"}}")));
  }

  @Test
  void sanitizesNamesWhenAskedTo() {
    JSObject options = new JSObject();
    options.put("sanitizeName", (JSFunction) args -> "fixed");
    assertEquals("<fixed>x</fixed>", new XMLBuilder(options).build(JSJson.parse("{\"a b\":\"x\"}")));
    assertEquals("<a>x</a>", new XMLBuilder(options).build(JSJson.parse("{\"a\":\"x\"}")));
  }

  @Test
  void refusesANestingDeeperThanMaxNestedTags() {
    JSError error = assertThrows(JSError.class,
        () -> build("{\"a\":{\"b\":{\"c\":1}}}", "{\"maxNestedTags\":2}"));
    assertEquals("Maximum nested tags exceeded", error.getMessage());
  }

  @Test
  void writesNumbersAsJavaScriptWritesThem() {
    assertEquals("<a>1e+21</a>", build("{\"a\":1e21}", null));
    assertEquals("<a>0.000001</a>", build("{\"a\":1e-6}", null));
    assertEquals("<a>1e-7</a>", build("{\"a\":1e-7}", null));
    assertEquals("<a>0</a>", build("{\"a\":-0}", null));
  }
}
