// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/comments_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import org.junit.jupiter.api.Test;

/** The tests of spec/comments_spec.js, ported one by one. */
class CommentsSpecTest {

  @Test
  void shouldParseCommentAndBuildThemBack() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"commentPropName\": \"#comment\", \"preserveOrder\": true}"));
    JsValue result = parser.parse(Spec.json("\"\\n    <!--Students grades are uploaded by months-->\\n    <class_list>\\n       <student>\\n         <!--Student details-->\\n         <!--A second comment-->\\n         <!-- A third comment -->\\n         <name>Tanmay</name>\\n         <!-->> ISO DICTIONARY TYPES <<-->\\n         <grade>A</grade>\\n       </student>\\n    </class_list>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("[{\"#comment\": [{\"#text\": \"Students grades are uploaded by months\"}]}, {\"class_list\": [{\"student\": [{\"#comment\": [{\"#text\": \"Student details\"}]}, {\"#comment\": [{\"#text\": \"A second comment\"}]}, {\"#comment\": [{\"#text\": \" A third comment \"}]}, {\"name\": [{\"#text\": \"Tanmay\"}]}, {\"#comment\": [{\"#text\": \">> ISO DICTIONARY TYPES <<\"}]}, {\"grade\": [{\"#text\": \"A\"}]}]}]}]")));
  }
}
