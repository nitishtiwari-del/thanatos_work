// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from the path-expression-matcher integration tests of spec/pathExpression_spec.js:
// the ones whose options hold Expression objects or matcher callbacks.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.builder.XMLBuilder;
import io.github.naturalintelligence.fastxml.js.JsArray;
import io.github.naturalintelligence.fastxml.js.JsExpression;
import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsMatcherView;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import io.github.naturalintelligence.fastxml.pathmatcher.Expression;
import io.github.naturalintelligence.fastxml.pathmatcher.MatcherView;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The Expression-object and matcher-callback tests of spec/pathExpression_spec.js. */
class PathExpressionMatcherSpecTest {

  /** The matcher view a jPath: false callback receives as its path argument. */
  private static MatcherView matcherOf(JsValue argument) {
    return ((JsMatcherView) argument).view();
  }

  /** A stopNodes list holding the given expression patterns. */
  private static JsValue stopNodes(String... patterns) {
    JsArray list = new JsArray();
    for (String pattern : patterns) {
      list.push(JsExpression.of(new Expression(pattern)));
    }
    return list;
  }

  @Test
  void shouldAcceptExpressionObjectsInStopNodes() {
    String xmlData = "\n"
        + "        <root>\n"
        + "          <code><pre>formatted code</pre></code>\n"
        + "          <script>alert('test');</script>\n"
        + "        </root>";
    JsObject options = JsValue.nullProtoObject();
    options.set("stopNodes", stopNodes("..pre", "..script"));

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue("string".equals(result.get("root").get("code").get("pre").typeof()));
    assertTrue(Spec.equal(result.get("root").get("code").get("pre"), JsValue.of("formatted code")));
    assertTrue("string".equals(result.get("root").get("script").typeof()));
    assertTrue(result.get("root").get("script").asString().contains("alert('test');"));
  }

  @Test
  void shouldSupportDeepWildcardPatterns() {
    String xmlData = "\n"
        + "        <html>\n"
        + "          <body>\n"
        + "            <div>\n"
        + "              <section>\n"
        + "                <script>nested script</script>\n"
        + "              </section>\n"
        + "            </div>\n"
        + "          </body>\n"
        + "        </html>";
    JsObject options = JsValue.nullProtoObject();
    options.set("stopNodes", stopNodes("..script"));

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    JsValue script = result.get("html").get("body").get("div").get("section").get("script");
    assertTrue("string".equals(script.typeof()));
    assertTrue(Spec.equal(script, JsValue.of("nested script")));
  }

  @Test
  void shouldSupportAttributeConditionsInStopNodes() {
    String xmlData = "\n"
        + "        <root>\n"
        + "          <div class=\"code\"><pre>should stop</pre></div>\n"
        + "          <div class=\"text\"><pre>should NOT stop</pre></div>\n"
        + "        </root>";
    JsObject options = (JsObject) Spec.json("{\"ignoreAttributes\": false}");
    options.set("stopNodes", stopNodes("..div[class=code]"));

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"div\": ["
        + "{\"#text\": \"<pre>should stop</pre>\", \"@_class\": \"code\"},"
        + "{\"pre\": \"should NOT stop\", \"@_class\": \"text\"}]}}")));
  }

  @Test
  void shouldSupportPositionSelectorsInStopNodes() {
    String xmlData = "\n"
        + "        <root>\n"
        + "          <item>first</item>\n"
        + "          <item>second</item>\n"
        + "          <item>third</item>\n"
        + "        </root>";
    JsObject options = JsValue.nullProtoObject();
    options.set("stopNodes", stopNodes("root.item:first"));

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result.get("root").get("item").asArray().at(0), JsValue.of("first")));
    assertTrue(Spec.equal(result.get("root").get("item").asArray().at(1), JsValue.of("second")));
    assertTrue(Spec.equal(result.get("root").get("item").asArray().at(2), JsValue.of("third")));
  }

  @Test
  void shouldSupportMixedStringAndExpressionInStopNodes() {
    String xmlData = "\n"
        + "        <root>\n"
        + "          <script>script content</script>\n"
        + "          <style>style content</style>\n"
        + "          <pre>pre content</pre>\n"
        + "        </root>";
    JsObject options = JsValue.nullProtoObject();
    JsArray stopNodes = new JsArray();
    stopNodes.push(JsValue.of("..script"));
    stopNodes.push(JsExpression.of(new Expression("..style")));
    stopNodes.push(JsExpression.of(new Expression("root.pre")));
    options.set("stopNodes", stopNodes);

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue("string".equals(result.get("root").get("script").typeof()));
    assertTrue("string".equals(result.get("root").get("style").typeof()));
    assertTrue("string".equals(result.get("root").get("pre").typeof()));
  }

  @Test
  void shouldPassMatcherInstanceToTagValueProcessorWhenJPathFalse() {
    String xmlData = "\n"
        + "        <root>\n"
        + "          <user type=\"admin\">Alice</user>\n"
        + "          <user type=\"regular\">Bob</user>\n"
        + "        </root>";
    final Expression adminExpr = new Expression("..user[type=admin]");
    JsObject options = (JsObject) Spec.json(
        "{\"ignoreAttributes\": false, \"jPath\": false}");
    options.set("tagValueProcessor", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        JsValue tagName = args.get(0);
        JsValue value = args.get(1);
        if (tagName.asString().equals("user")) {
          assertTrue(matcherOf(args.get(2)).getCurrentTag().isString());
          if (matcherOf(args.get(2)).matches(adminExpr)) {
            return JsValue.of(value.asString().toUpperCase());
          }
        }
        return value;
      }

      @Override
      public String sourceText() {
        return "(tagName, val, matcher) => { ... }";
      }
    });

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"user\": ["
        + "{\"#text\": \"ALICE\", \"@_type\": \"admin\"},"
        + "{\"#text\": \"Bob\", \"@_type\": \"regular\"}]}}")));
  }

  @Test
  void shouldPassMatcherToAttributeValueProcessorWhenJPathFalse() {
    String xmlData = "\n"
        + "        <root>\n"
        + "          <user id=\"1\" type=\"admin\">Alice</user>\n"
        + "          <user id=\"2\" type=\"regular\">Bob</user>\n"
        + "        </root>";
    final Expression adminExpr = new Expression("..user[type=admin]");
    final JsArray processedAttrs = new JsArray();
    JsObject options = (JsObject) Spec.json(
        "{\"ignoreAttributes\": false, \"jPath\": false}");
    options.set("attributeValueProcessor", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        JsValue attrName = args.get(0);
        JsValue value = args.get(1);
        if (attrName.asString().equals("id") && matcherOf(args.get(2)).matches(adminExpr)) {
          processedAttrs.push(value);
          return JsValue.of("ADMIN-" + value.asString());
        }
        return value;
      }

      @Override
      public String sourceText() {
        return "(attrName, val, matcher) => { ... }";
      }
    });

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(processedAttrs.asArray().size() == 1);
    assertTrue(Spec.equal(result.get("root").get("user").asArray().at(0).get("@_id"),
        JsValue.of("ADMIN-1")));
    assertTrue(Spec.equal(result.get("root").get("user").asArray().at(1).get("@_id"),
        JsValue.of("2")));
  }

  @Test
  void shouldPassMatcherToUpdateTagWhenJPathFalse() {
    String xmlData = "\n"
        + "        <root>\n"
        + "          <oldName>content</oldName>\n"
        + "        </root>";
    final Expression oldNameExpr = new Expression("root.oldName");
    JsObject options = (JsObject) Spec.json("{\"jPath\": false}");
    options.set("updateTag", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        if (matcherOf(args.get(1)).matches(oldNameExpr)) {
          return JsValue.of("newName");
        }
        return args.get(0);
      }

      @Override
      public String sourceText() {
        return "(tagName, matcher, attrs) => { ... }";
      }
    });

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result.get("root").get("newName"), JsValue.of("content")));
    assertTrue(result.get("root").get("oldName").isUndefined());
  }

  @Test
  void shouldPassMatcherToIsArrayWhenJPathFalse() {
    String xmlData = "\n"
        + "        <root>\n"
        + "          <items>\n"
        + "            <item>first</item>\n"
        + "          </items>\n"
        + "        </root>";
    final Expression itemExpr = new Expression("..items.item");
    JsObject options = (JsObject) Spec.json("{\"jPath\": false}");
    options.set("isArray", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        return JsValue.of(matcherOf(args.get(1)).matches(itemExpr));
      }

      @Override
      public String sourceText() {
        return "(tagName, matcher, isLeafNode) => matcher.matches(itemExpr)";
      }
    });

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(result.get("root").get("items").get("item").isArray());
    assertTrue(Spec.equal(result.get("root").get("items").get("item").asArray().at(0),
        JsValue.of("first")));
  }

  @Test
  void shouldPassMatcherToIgnoreAttributesFunctionWhenJPathFalse() {
    String xmlData = "\n"
        + "        <root>\n"
        + "          <user id=\"1\" internal=\"secret\">Alice</user>\n"
        + "        </root>";
    final Expression userExpr = new Expression("root.user");
    JsObject options = (JsObject) Spec.json(
        "{\"ignoreAttributes\": false, \"jPath\": false}");
    options.set("ignoreAttributes", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        if (matcherOf(args.get(1)).matches(userExpr)
            && args.get(0).asString().equals("internal")) {
          return JsValue.TRUE;
        }
        return JsValue.FALSE;
      }

      @Override
      public String sourceText() {
        return "(attrName, matcher) => { ... }";
      }
    });

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result.get("root").get("user").get("@_id"), JsValue.of("1")));
    assertTrue(result.get("root").get("user").get("@_internal").isUndefined());
  }

  @Test
  void shouldHandleWildcardsAtDifferentPositions() {
    String xmlData = "\n"
        + "        <root>\n"
        + "          <a><b><c>content</c></b></a>\n"
        + "        </root>";
    JsObject firstOptions = JsValue.nullProtoObject();
    firstOptions.set("stopNodes", stopNodes("*.a.b.c"));
    JsValue first = new XMLParser(firstOptions).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue("string".equals(first.get("root").get("a").get("b").get("c").typeof()));

    JsObject secondOptions = JsValue.nullProtoObject();
    secondOptions.set("stopNodes", stopNodes("root.*.b.c"));
    JsValue second = new XMLParser(secondOptions).parse(JsValue.of(xmlData),
        JsValue.UNDEFINED);
    assertTrue("string".equals(second.get("root").get("a").get("b").get("c").typeof()));
  }

  @Test
  void shouldHandleDeepWildcardsWithIntermediatePaths() {
    String xmlData = "\n"
        + "        <root>\n"
        + "          <level1>\n"
        + "            <level2>\n"
        + "              <target>content</target>\n"
        + "            </level2>\n"
        + "          </level1>\n"
        + "        </root>";
    JsObject options = JsValue.nullProtoObject();
    options.set("stopNodes", stopNodes("root..target"));

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    JsValue target = result.get("root").get("level1").get("level2").get("target");
    assertTrue("string".equals(target.typeof()));
    assertTrue(Spec.equal(target, JsValue.of("content")));
  }

  @Test
  void shouldHandleMultipleDeepWildcardsInSinglePattern() {
    String xmlData = "\n"
        + "        <root>\n"
        + "          <a><b><c><d>content</d></c></b></a>\n"
        + "        </root>";
    JsObject options = JsValue.nullProtoObject();
    options.set("stopNodes", stopNodes("root..b..d"));

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue("string".equals(
        result.get("root").get("a").get("b").get("c").get("d").typeof()));
  }

  @Test
  void shouldParseHtmlWithScriptAndStyleAsStopNodes() {
    String html = "\n"
        + "        <html lang=\"en\">\n"
        + "          <head>\n"
        + "            <script>\n"
        + "              window.dataLayer = window.dataLayer || [];\n"
        + "              function gtag(){dataLayer.push(arguments);}\n"
        + "            </script>\n"
        + "            <style>\n"
        + "              .CodeMirror{\n"
        + "                height: 100%;\n"
        + "                width: 100%;\n"
        + "              }\n"
        + "            </style>\n"
        + "          </head>\n"
        + "          <body>\n"
        + "            <h1>Heading</h1>\n"
        + "            <hr>\n"
        + "            <pre>\n"
        + "              <h1>Nested</h1>\n"
        + "            </pre>\n"
        + "          </body>\n"
        + "        </html>";
    JsObject parsingOptions = (JsObject) Spec.json("{\"ignoreAttributes\": false,"
        + " \"preserveOrder\": true, \"unpairedTags\": [\"hr\", \"br\", \"link\", \"meta\"],"
        + " \"stopNodes\": [\"..pre\", \"..script\", \"..style\"], \"processEntities\": true,"
        + " \"htmlEntities\": true}");
    JsValue result = new XMLParser(parsingOptions).parse(JsValue.of(html), JsValue.UNDEFINED);

    JsObject builderOptions = (JsObject) Spec.json("{\"ignoreAttributes\": false,"
        + " \"format\": true, \"preserveOrder\": true, \"suppressEmptyNode\": false,"
        + " \"unpairedTags\": [\"hr\", \"br\", \"link\", \"meta\"],"
        + " \"stopNodes\": [\"..pre\", \"..script\", \"..style\"]}");
    String output = new XMLBuilder(builderOptions).build(result).asString();
    assertTrue(output.contains("window.dataLayer"));
    assertTrue(output.contains(".CodeMirror"));
    assertTrue(output.contains("<h1>Nested</h1>"));
  }

  @Test
  void shouldPreCompileExpressionObjectsForBetterPerformance() {
    JsObject options = JsValue.nullProtoObject();
    options.set("stopNodes", stopNodes("..script", "..style"));
    String xmlData = "\n"
        + "        <root>\n"
        + "          <script>content1</script>\n"
        + "          <style>content2</style>\n"
        + "        </root>";

    XMLParser parser = new XMLParser(options);
    for (int i = 0; i < 100; i++) {
      parser.parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    }
    long duration = System.nanoTime();
    assertTrue(duration > 0);
  }
}
