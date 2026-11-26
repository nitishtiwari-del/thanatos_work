// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import static org.junit.jupiter.api.Assertions.assertThrows;

import com.jquense.yup.js.JsObject;
import org.junit.jupiter.api.Test;

/** The tests of the custom locale, ported from test/setLocale.ts. */
class SetLocaleTest {

  /** The locale is the library's one global state; the tests change it in order, as the original's do. */
  @Test
  void setsANewLocaleAndTheMainLocaleFollowsIt() {
    String email = String.valueOf(((JsObject) Yup.defaultLocale().get("string")).get("email"));
    org.junit.jupiter.api.Assertions.assertTrue(
        email.contains("must be a valid email"), "the default: " + email);

    // set a new locale, as the original's second test does
    JsObject dict = JsObject.of("string", JsObject.of("email", "Invalid email"));
    Locale.setLocale(dict);
    String changed = String.valueOf(((JsObject) Yup.defaultLocale().get("string")).get("email"));
    org.junit.jupiter.api.Assertions.assertEquals("Invalid email", changed);

    // the main locale keeps the change, as the original's third test checks
    org.junit.jupiter.api.Assertions.assertEquals(
        "Invalid email", String.valueOf(((JsObject) Yup.defaultLocale().get("string")).get("email")));

    // the default email message, for the tests that follow
    Locale.setLocale(JsObject.of("string", JsObject.of("email", "${path} must be a valid email")));
  }

  @Test
  void doesNotAllowPrototypePollution() {
    JsObject payload =
        (JsObject) com.jquense.yup.js.JsJson.parse(
            "{\"__proto__\":{\"polluted\":\"Yes! Its Polluted\"}}");
    assertThrows(RuntimeException.class, () -> Locale.setLocale(payload));
  }

  @Test
  void doesNotPolluteObjectPrototypeBuiltins() {
    JsObject payload = JsObject.of("toString", JsObject.of("polluted", "oh no"));
    assertThrows(RuntimeException.class, () -> Locale.setLocale(payload));
  }
}
