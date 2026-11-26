// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/nfr_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The tests of spec/nfr_spec.js, ported one by one. */
class NfrSpecTest {

  @Test
  void shouldThrowErrorForDeeplyNestedXML() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsError error = assertThrows(JsError.class, () -> parser.parse(Spec.json("\"<a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a><a>x</a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a></a>\""), JsValue.UNDEFINED));
    assertEquals("Error", error.getName());
    assertEquals("Maximum nested tags exceeded", error.getMessageText());
  }

  @Test
  void shouldThrowErrorForTagNameWithReservedName() {
    XMLParser parser = new XMLParser(Spec.json("{\"commentPropName\": \"__comment\"}"));
    JsError error = assertThrows(JsError.class, () -> parser.parse(Spec.json("\"\\n        <root>\\n          <__comment>1</__comment>\\n        </root>\\n        \""), JsValue.UNDEFINED));
    assertEquals("Error", error.getName());
    assertEquals("Invalid tag name: __comment", error.getMessageText());
  }

  @Test
  void shouldNotThrowErrorForTagNameWithReservedNameWhenStrictReservedNamesIsFalse() {
    XMLParser parser = new XMLParser(Spec.json("{\"commentPropName\": \"__comment\", \"strictReservedNames\": false}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <root>\\n          <__comment>1</__comment>\\n        </root>\\n        \""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"__comment\": 1}}")));
  }

  @Test
  void shouldThrowErrorForOptionConfiguredWithDangerousName() {
    JsError error = assertThrows(JsError.class, () -> new XMLParser(Spec.json("{\"textNodeName\": \"hasOwnProperty\"}")));
    assertEquals("Error", error.getName());
    assertEquals("[SECURITY] Invalid textNodeName: \"hasOwnProperty\" is a reserved JavaScript keyword that could cause prototype pollution", error.getMessageText());
  }

  @Test
  void shouldThrowErrorForOptionConfiguredWithDangerousName2() {
    JsError error = assertThrows(JsError.class, () -> new XMLParser(Spec.json("{\"textNodeName\": \"toString\"}")));
    assertEquals("Error", error.getName());
    assertEquals("[SECURITY] Invalid textNodeName: \"toString\" is a reserved JavaScript keyword that could cause prototype pollution", error.getMessageText());
  }

  @Test
  void shouldThrowErrorForOptionConfiguredWithDangerousName3() {
    JsError error = assertThrows(JsError.class, () -> new XMLParser(Spec.json("{\"textNodeName\": \"valueOf\"}")));
    assertEquals("Error", error.getName());
    assertEquals("[SECURITY] Invalid textNodeName: \"valueOf\" is a reserved JavaScript keyword that could cause prototype pollution", error.getMessageText());
  }

  @Test
  void shouldThrowErrorForOptionConfiguredWithDangerousName4() {
    JsError error = assertThrows(JsError.class, () -> new XMLParser(Spec.json("{\"textNodeName\": \"__defineGetter__\"}")));
    assertEquals("Error", error.getName());
    assertEquals("[SECURITY] Invalid textNodeName: \"__defineGetter__\" is a reserved JavaScript keyword that could cause prototype pollution", error.getMessageText());
  }

  @Test
  void shouldThrowErrorForOptionConfiguredWithDangerousName5() {
    JsError error = assertThrows(JsError.class, () -> new XMLParser(Spec.json("{\"textNodeName\": \"__defineSetter__\"}")));
    assertEquals("Error", error.getName());
    assertEquals("[SECURITY] Invalid textNodeName: \"__defineSetter__\" is a reserved JavaScript keyword that could cause prototype pollution", error.getMessageText());
  }

  @Test
  void shouldThrowErrorForOptionConfiguredWithDangerousName6() {
    JsError error = assertThrows(JsError.class, () -> new XMLParser(Spec.json("{\"textNodeName\": \"__lookupGetter__\"}")));
    assertEquals("Error", error.getName());
    assertEquals("[SECURITY] Invalid textNodeName: \"__lookupGetter__\" is a reserved JavaScript keyword that could cause prototype pollution", error.getMessageText());
  }

  @Test
  void shouldThrowErrorForOptionConfiguredWithDangerousName7() {
    JsError error = assertThrows(JsError.class, () -> new XMLParser(Spec.json("{\"textNodeName\": \"__lookupSetter__\"}")));
    assertEquals("Error", error.getName());
    assertEquals("[SECURITY] Invalid textNodeName: \"__lookupSetter__\" is a reserved JavaScript keyword that could cause prototype pollution", error.getMessageText());
  }

  @Test
  void shouldThrowErrorForOptionConfiguredWithDangerousName8() {
    JsError error = assertThrows(JsError.class, () -> new XMLParser(Spec.json("{\"textNodeName\": \"__proto__\"}")));
    assertEquals("Error", error.getName());
    assertEquals("[SECURITY] Invalid textNodeName: \"__proto__\" is a reserved JavaScript keyword that could cause prototype pollution", error.getMessageText());
  }

  @Test
  void shouldThrowErrorForOptionConfiguredWithDangerousName9() {
    JsError error = assertThrows(JsError.class, () -> new XMLParser(Spec.json("{\"textNodeName\": \"constructor\"}")));
    assertEquals("Error", error.getName());
    assertEquals("[SECURITY] Invalid textNodeName: \"constructor\" is a reserved JavaScript keyword that could cause prototype pollution", error.getMessageText());
  }

  @Test
  void shouldThrowErrorForOptionConfiguredWithDangerousName10() {
    JsError error = assertThrows(JsError.class, () -> new XMLParser(Spec.json("{\"textNodeName\": \"prototype\"}")));
    assertEquals("Error", error.getName());
    assertEquals("[SECURITY] Invalid textNodeName: \"prototype\" is a reserved JavaScript keyword that could cause prototype pollution", error.getMessageText());
  }

  /** The dangerous property names the library guards against, as spec/util.js lists them. */
  private static final List<String> DANGEROUS_PROPERTY_NAMES = List.of(
      "hasOwnProperty", "toString", "valueOf", "__defineGetter__", "__defineSetter__",
      "__lookupGetter__", "__lookupSetter__");

  /** The critical property names, as spec/util.js lists them. */
  private static final List<String> CRITICAL_PROPERTIES = List.of(
      "__proto__", "constructor", "prototype");

  /** A function renaming every dangerous property the library hands it. */
  private static JsFunction renamingDangerousProperty() {
    return new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        return JsValue.of("__" + args.get(0).asString());
      }

      @Override
      public String sourceText() {
        return "(name) => \"__\" + name";
      }
    };
  }

  /** A function rejecting every dangerous property the library hands it. */
  private static JsFunction throwingOnDangerousProperty() {
    return new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        throw new JsError("Error",
            "Invalid tag name: \"" + args.get(0).asString() + "\"");
      }

      @Override
      public String sourceText() {
        return "(name) => { throw new Error(`Invalid tag name: \"${name}\"`) }";
      }
    };
  }

  @Test
  void shouldSanitizeDangerousTagName() {
    JsObject options = JsValue.nullProtoObject();
    options.set("onDangerousProperty", renamingDangerousProperty());
    for (String propertyName : DANGEROUS_PROPERTY_NAMES) {
      XMLParser parser = new XMLParser(options);
      JsValue result = parser.parse(JsValue.of(
          "<root><" + propertyName + ">hello</" + propertyName + "></root>"),
          JsValue.UNDEFINED);
      JsValue sanitized = result.get("root").get("__" + propertyName);
      assertTrue("string".equals(sanitized.typeof()));
      assertTrue(Spec.equal(sanitized, JsValue.of("hello")));
    }
  }

  @Test
  void shouldThrowErrorForDangerousTagName() {
    JsObject options = JsValue.nullProtoObject();
    options.set("onDangerousProperty", throwingOnDangerousProperty());
    for (String propertyName : DANGEROUS_PROPERTY_NAMES) {
      XMLParser parser = new XMLParser(options);
      JsError error = assertThrows(JsError.class, () -> parser.parse(
          JsValue.of("<root><" + propertyName + ">hello</" + propertyName + "></root>"),
          JsValue.UNDEFINED));
      assertEquals("Error", error.getName());
      assertEquals("Invalid tag name: \"" + propertyName + "\"", error.getMessageText());
    }
  }

  @Test
  void shouldThrowErrorForCriticalProperties() {
    JsObject options = JsValue.nullProtoObject();
    options.set("onDangerousProperty", renamingDangerousProperty());
    for (String propertyName : CRITICAL_PROPERTIES) {
      XMLParser parser = new XMLParser(options);
      JsError error = assertThrows(JsError.class, () -> parser.parse(
          JsValue.of("<root><" + propertyName + ">hello</" + propertyName + "></root>"),
          JsValue.UNDEFINED));
      assertEquals("[SECURITY] Invalid name: \"" + propertyName + "\" is a reserved"
          + " JavaScript keyword that could cause prototype pollution", error.getMessageText());
    }
  }

  @Test
  void shouldThrowErrorForCriticalAttributeNames() {
    JsObject options = (JsObject) Spec.json(
        "{\"ignoreAttributes\": false, \"attributeNamePrefix\": \"\"}");
    options.set("onDangerousProperty", renamingDangerousProperty());
    for (String propertyName : CRITICAL_PROPERTIES) {
      XMLParser parser = new XMLParser(options);
      JsError error = assertThrows(JsError.class, () -> parser.parse(
          JsValue.of("<root " + propertyName + "=\"" + propertyName + "\"></root>"),
          JsValue.UNDEFINED));
      assertEquals("[SECURITY] Invalid name: \"" + propertyName + "\" is a reserved"
          + " JavaScript keyword that could cause prototype pollution", error.getMessageText());
    }
  }
}
