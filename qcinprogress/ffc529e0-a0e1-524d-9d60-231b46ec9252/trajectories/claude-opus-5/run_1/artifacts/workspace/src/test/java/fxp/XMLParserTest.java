/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 */
package fxp;

import static fxp.TestSupport.parse;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import fxp.js.JSError;
import fxp.js.JSFunction;
import fxp.js.JSJson;
import fxp.js.JSObject;
import fxp.parser.XMLParser;
import org.junit.jupiter.api.Test;

/**
 * Tests of the parser, ported from {@code spec/xmlParser_spec.js},
 * {@code spec/attr_spec.js}, {@code spec/cdata_spec.js}, {@code spec/comments_spec.js},
 * {@code spec/pi_spec.js}, {@code spec/arrayMode_spec.js}, {@code spec/unpairedTags_spec.js},
 * {@code spec/stopNodes_spec.js}, {@code spec/valueProcessors_spec.js},
 * {@code spec/transform_tagname_spec.js}, {@code spec/transform_attributes_spec.js},
 * {@code spec/updateTag_spec.js}, {@code spec/startIndex_spec.js},
 * {@code spec/endIndex_spec.js}, {@code spec/inputType_spec.js} and {@code spec/data_spec.js}.
 */
class XMLParserTest {

  @Test
  void parsesValuesAsStringNumberBooleanAndHexadecimal() {
    String xml = "<rootNode><tag>value</tag><boolean>true</boolean><intTag>045</intTag>"
        + "<floatTag>65.34</floatTag><hexadecimal>0x15</hexadecimal></rootNode>";
    assertEquals("{\"rootNode\":{\"tag\":\"value\",\"boolean\":true,\"intTag\":45,"
        + "\"floatTag\":65.34,\"hexadecimal\":21}}", parse(xml, null));
  }

  @Test
  void parsesOnlyTrueNumbersWhenLeadingZerosAreNotAllowed() {
    String xml = "<rootNode><intTag>045</intTag><floatTag>65.340</floatTag>"
        + "<long>420926189200190257681175017717</long></rootNode>";
    assertEquals("{\"rootNode\":{\"intTag\":\"045\",\"floatTag\":65.34,"
        + "\"long\":4.209261892001902e+29}}",
        parse(xml, "{\"numberParseOptions\":{\"leadingZeros\":false}}"));
  }

  @Test
  void parsesNumbersEndingInZero() {
    String xml = "<rootNode><a>0.0</a><b>1.0</b><c>2.0000</c><d float=\"3.00\"/></rootNode>";
    assertEquals("{\"rootNode\":{\"a\":0,\"b\":1,\"c\":2,\"d\":{\"@_float\":3}}}",
        parse(xml, "{\"ignoreAttributes\":false,\"parseAttributeValue\":true,"
            + "\"numberParseOptions\":{\"leadingZeros\":false}}"));
  }

  @Test
  void doesNotParseValuesToPrimitiveTypes() {
    String xml = "<rootNode><tag>value</tag><boolean>true</boolean><intTag>045</intTag></rootNode>";
    assertEquals("{\"rootNode\":{\"tag\":\"value\",\"boolean\":\"true\",\"intTag\":\"045\"}}",
        parse(xml, "{\"parseTagValue\":false}"));
  }

  @Test
  void parsesAttributeValuesAsNumbers() {
    String xml = "<rootNode><tag int='045' float='65.34' neg='-65.34'>value</tag></rootNode>";
    assertEquals("{\"rootNode\":{\"tag\":{\"#text\":\"value\",\"@_int\":45,\"@_float\":65.34,"
        + "\"@_neg\":-65.34}}}",
        parse(xml, "{\"ignoreAttributes\":false,\"parseAttributeValue\":true}"));
  }

  @Test
  void collapsesRepeatedTagsIntoArrays() {
    String xml = "<rootNode><tag>value</tag><intTag>045</intTag><intTag>0</intTag></rootNode>";
    assertEquals("{\"rootNode\":{\"tag\":\"value\",\"intTag\":[45,0]}}", parse(xml, null));
  }

  @Test
  void skipsAttributesByDefault() {
    String xml = "<rootNode><tag ns:arg='value'>value</tag></rootNode>";
    assertEquals("{\"rootNode\":{\"tag\":\"value\"}}", parse(xml, null));
  }

  @Test
  void parsesAttributesWithValidNames() {
    String xml = "<issue _ent-ity.23=\"Mjg2\" state=\"partial\" version=\"1\"></issue>";
    assertEquals("{\"issue\":{\"_ent-ity.23\":\"Mjg2\",\"state\":\"partial\",\"version\":1}}",
        parse(xml, "{\"attributeNamePrefix\":\"\",\"ignoreAttributes\":false,"
            + "\"parseAttributeValue\":true}"));
  }

  @Test
  void parsesAttributesSeparatedByNewline() {
    String xml = "<element\nid=\"7\" data=\"foo bar\" bug=\"true\"/>";
    assertEquals("{\"element\":{\"id\":7,\"data\":\"foo bar\",\"bug\":true}}",
        parse(xml, "{\"attributeNamePrefix\":\"\",\"ignoreAttributes\":false,"
            + "\"parseAttributeValue\":true}"));
  }

  @Test
  void parsesBooleanAttributes() {
    String xml = "<element id=\"7\" str=\"\" data><selfclosing/><selfclosing />"
        + "<selfclosingwith attr/></element>";
    assertEquals("{\"element\":{\"selfclosing\":[\"\",\"\"],"
        + "\"selfclosingwith\":{\"attr\":true},\"id\":7,\"str\":\"\","
        + "\"data\":true}}",
        parse(xml, "{\"attributeNamePrefix\":\"\",\"ignoreAttributes\":false,"
            + "\"parseAttributeValue\":true,\"allowBooleanAttributes\":true}"));
  }

  @Test
  void keepsNamespaceAttributesUnlessPrefixesAreRemoved() {
    String xml = "<project xmlns=\"urn:a\" xmlns:xsi=\"urn:b\" xsi:schemaLocation=\"urn:c\">"
        + "</project>";
    assertEquals("{\"project\":{\"xmlns\":\"urn:a\",\"xmlns:xsi\":\"urn:b\","
        + "\"xsi:schemaLocation\":\"urn:c\"}}",
        parse(xml, "{\"attributeNamePrefix\":\"\",\"ignoreAttributes\":false}"));
    assertEquals("{\"project\":{\"schemaLocation\":\"urn:c\"}}",
        parse(xml, "{\"attributeNamePrefix\":\"\",\"ignoreAttributes\":false,"
            + "\"removeNSPrefix\":true}"));
  }

  @Test
  void doesNotParseAttributeWhoseNameStartsWithANumber() {
    String xml = "<rootNode 123=\"1\"></rootNode>";
    assertEquals("{\"rootNode\":{\"@_123\":\"1\"}}",
        parse(xml, "{\"ignoreAttributes\":false}"));
  }

  @Test
  void ignoresAttributesOfAClosingTag() {
    String xml = "<rootNode><tag>value</tag ignored=\"1\"></rootNode>";
    assertEquals("{\"rootNode\":{\"tag\":\"value\"}}",
        parse(xml, "{\"ignoreAttributes\":false}"));
  }

  @Test
  void removesSpacesFromTheTagExpressionButNotFromAttributeValues() {
    String xml = "<rootNode    attr =   \" value \"   >text</rootNode>";
    assertEquals("{\"rootNode\":{\"#text\":\"text\",\"@_attr\":\" value \"}}",
        parse(xml, "{\"ignoreAttributes\":false,\"trimValues\":false}"));
  }

  @Test
  void groupsAttributesWhenAttributesGroupNameIsSet() {
    String xml = "<rootNode a=\"1\" b=\"2\">text</rootNode>";
    assertEquals("{\"rootNode\":{\"#text\":\"text\",\"$\":{\"@_a\":\"1\",\"@_b\":\"2\"}}}",
        parse(xml, "{\"ignoreAttributes\":false,\"attributesGroupName\":\"$\"}"));
  }

  @Test
  void parsesTagHavingCdata() {
    String xml = "<xml><a><![CDATA[ non ]]></a></xml>";
    assertEquals("{\"xml\":{\"a\":\" non \"}}", parse(xml, null));
    assertEquals("{\"xml\":{\"a\":{\"__cdata\":\" non \"}}}",
        parse(xml, "{\"cdataPropName\":\"__cdata\"}"));
  }

  @Test
  void parsesTextBeforeAndAfterCdata() {
    String xml = "<a>before<![CDATA[inside]]>after</a>";
    assertEquals("{\"a\":\"beforeinsideafter\"}", parse(xml, null));
    assertEquals("{\"a\":{\"__cdata\":\"inside\",\"#text\":\"beforeafter\"}}",
        parse(xml, "{\"cdataPropName\":\"__cdata\"}"));
  }

  @Test
  void parsesCdataHoldingZero() {
    assertEquals("{\"a\":0}", parse("<a><![CDATA[0]]></a>", null));
  }

  @Test
  void doesNotProcessEntitiesInsideCdata() {
    assertEquals("{\"a\":\"&amp;\"}", parse("<a><![CDATA[&amp;]]></a>", null));
  }

  @Test
  void ignoresCommentsUnlessTheyAreNamed() {
    String xml = "<a>text<!-- a comment -->more</a>";
    assertEquals("{\"a\":\"textmore\"}", parse(xml, null));
    assertEquals("{\"a\":{\"#comment\":\" a comment \",\"#text\":\"textmore\"}}",
        parse(xml, "{\"commentPropName\":\"#comment\"}"));
  }

  @Test
  void parsesProcessingInstructions() {
    String xml = "<?xml version=\"1.0\"?><a><?pi custom=\"1\"?></a>";
    assertEquals("{\"?xml\":{\"@_version\":\"1.0\"},\"a\":{\"?pi\":{\"@_custom\":\"1\"}}}",
        parse(xml, "{\"ignoreAttributes\":false}"));
    assertEquals("{\"a\":{\"?pi\":\"\"}}",
        parse(xml, "{\"ignoreDeclaration\":true}"));
    assertEquals("{\"a\":\"\"}", parse(xml, "{\"ignorePiTags\":true}"));
  }

  @Test
  void keepsTheOrderOfNodesWhenAsked() {
    String xml = "<a><b>1</b>text<c x=\"2\"/></a>";
    assertEquals("[{\"a\":[{\"b\":[{\"#text\":1}]},{\"#text\":\"text\"},"
        + "{\"c\":[],\":@\":{\"@_x\":\"2\"}}]}]",
        parse(xml, "{\"preserveOrder\":true,\"ignoreAttributes\":false}"));
  }

  @Test
  void alwaysCreatesATextNodeWhenAsked() {
    assertEquals("{\"a\":{\"#text\":\"x\"}}", parse("<a>x</a>",
        "{\"alwaysCreateTextNode\":true}"));
    assertEquals("{\"a\":{\"#text\":\"\"}}", parse("<a/>",
        "{\"alwaysCreateTextNode\":true}"));
  }

  @Test
  void makesEveryMatchingTagAnArrayWhenIsArraySaysSo() {
    JSObject options = new JSObject();
    options.put("isArray", (JSFunction) args -> "b".equals(args[0]));
    assertEquals("{\"a\":{\"b\":[1]}}", parse("<a><b>1</b></a>", options));
  }

  @Test
  void handlesUnpairedTags() {
    String xml = "<a><br><b>1</b></a>";
    assertEquals("{\"a\":{\"br\":\"\",\"b\":1}}",
        parse(xml, "{\"unpairedTags\":[\"br\"]}"));
    assertThrows(JSError.class, () -> parse("<a><br></br></a>",
        "{\"unpairedTags\":[\"br\"]}"));
  }

  @Test
  void keepsTheContentOfAStopNodeAsItIs() {
    String xml = "<a><b><c>1</c>&amp;</b></a>";
    assertEquals("{\"a\":{\"b\":\"<c>1</c>&amp;\"}}",
        parse(xml, "{\"stopNodes\":[\"a.b\"]}"));
    assertEquals("{\"a\":{\"b\":\"<c>1</c>&amp;\"}}",
        parse(xml, "{\"stopNodes\":[\"*.b\"]}"));
    assertEquals("{\"a\":{\"b\":\"<c>1</c>&amp;\"}}",
        parse(xml, "{\"stopNodes\":[\"..b\"]}"));
  }

  @Test
  void letsTheValueProcessorsSeeTheValues() {
    JSObject options = new JSObject();
    options.put("ignoreAttributes", Boolean.FALSE);
    options.put("tagValueProcessor",
        (JSFunction) args -> "<" + args[0] + ":" + args[1] + ":" + args[2] + ">");
    options.put("attributeValueProcessor",
        (JSFunction) args -> "[" + args[0] + ":" + args[1] + ":" + args[2] + "]");
    assertEquals("{\"a\":{\"#text\":\"<a:text:a>\",\"@_b\":\"[b:1:a]\"}}",
        parse("<a b=\"1\">text</a>", options));
  }

  @Test
  void transformsTagAndAttributeNames() {
    JSObject options = new JSObject();
    options.put("ignoreAttributes", Boolean.FALSE);
    options.put("transformTagName", (JSFunction) args -> ((String) args[0]).toUpperCase());
    options.put("transformAttributeName", (JSFunction) args -> ((String) args[0]).toUpperCase());
    assertEquals("{\"A\":{\"#text\":\"x\",\"@_B\":\"1\"}}", parse("<a b=\"1\">x</a>", options));
  }

  @Test
  void letsUpdateTagRenameAndDropNodes() {
    JSObject rename = new JSObject();
    rename.put("updateTag", (JSFunction) args -> "b".equals(args[0]) ? "renamed" : args[0]);
    assertEquals("{\"a\":{\"renamed\":1}}", parse("<a><b>1</b></a>", rename));
    JSObject drop = new JSObject();
    drop.put("updateTag", (JSFunction) args -> "b".equals(args[0]) ? Boolean.FALSE : args[0]);
    assertEquals("{\"a\":\"\"}", parse("<a><b>1</b></a>", drop));
  }

  @Test
  void capturesTheStartAndEndIndexOfEachNode() {
    String xml = "<a><b>1</b></a>";
    Object result = new XMLParser(JSJson.parse("{\"captureMetaData\":true,"
        + "\"preserveOrder\":true}")).parse(xml, null);
    assertEquals("[{\"a\":[{\"b\":[{\"#text\":1}]}]}]",
        JSJson.stringify(result, null, 0));
    assertEquals("[{\"a\":[{\"b\":[{\"#text\":1}],\"@@xmlMetadata\":{\"startIndex\":3,"
        + "\"endIndex\":11}}],\"@@xmlMetadata\":{\"startIndex\":0,\"endIndex\":15}}]",
        JSJson.stringify(result, XMLParserTest::withMetadata, 0));
  }

  private static Object withMetadata(String key, Object value) {
    if (value instanceof JSObject object && object.metadata() != null) {
      JSObject copy = new JSObject();
      for (String member : object.keys()) {
        copy.put(member, object.get(member));
      }
      copy.put("@@xmlMetadata", object.metadata());
      return copy;
    }
    return value;
  }

  @Test
  void acceptsBytesAsInput() {
    byte[] bytes = {'<', 'a', '>', (byte) 0xc3, (byte) 0xa9, '<', '/', 'a', '>'};
    assertEquals("{\"a\":\"\u00e9\"}",
        JSJson.stringify(new XMLParser(null).parse(bytes, null), null, 0));
  }

  @Test
  void refusesInputThatIsNotAStringOrBytes() {
    JSError error = assertThrows(JSError.class, () -> new XMLParser(null).parse(null, null));
    assertEquals("TypeError", error.name());
    assertEquals("Cannot read properties of undefined (reading 'toString')", error.getMessage());
  }

  @Test
  void validatesBeforeParsingWhenAsked() {
    JSError error = assertThrows(JSError.class,
        () -> new XMLParser(null).parse("<a><b></a>", Boolean.TRUE));
    assertEquals("Expected closing tag 'b' (opened in line 1, col 4) instead of closing tag "
        + "'a'.:1:7", error.getMessage());
  }

  @Test
  void refusesANestingDeeperThanMaxNestedTags() {
    JSError error = assertThrows(JSError.class,
        () -> parse("<a><b><c><d>x</d></c></b></a>", "{\"maxNestedTags\":2}"));
    assertEquals("Maximum nested tags exceeded", error.getMessage());
  }

  @Test
  void refusesTagNamesThatWouldPolluteThePrototype() {
    JSError error = assertThrows(JSError.class, () -> parse("<__proto__>x</__proto__>", null));
    assertEquals("[SECURITY] Invalid name: \"__proto__\" is a reserved JavaScript keyword that "
        + "could cause prototype pollution", error.getMessage());
    assertEquals("{\"__toString\":\"x\"}", parse("<toString>x</toString>", null));
  }

  @Test
  void parsesTheRepositorySampleFile() {
    String xml = TestSupport.asset("mini-sample.xml");
    assertEquals("{\"?xml\":\"\",\"any_name\":{\"person\":[{\"phone\":[122233344550,"
        + "122233344551],\"name\":\"Jack\",\"age\":33,\"emptyNode\":\"\","
        + "\"booleanNode\":[false,true],\"selfclosing\":\"\"},{\"phone\":[122233344553,"
        + "122233344554],\"name\":\"Boris\"}]}}", parse(xml, null));
  }
}
