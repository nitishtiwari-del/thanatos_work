// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's test/setLocale.ts: the custom messages merged into the locale, and the pollution
// the null-prototype locale object refuses.
package com.jquense.yup;

import static com.jquense.yup.TestValues.obj;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.Undefined;
import java.util.List;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.Test;

/** The tests of the custom locale: the default messages, the merges, and the sections that do not exist. */
class SetLocaleTest {
  /** The locale as it was, restored after each test that changes it. */
  private final List<Object> snapshot = Locale.snapshot();

  @AfterEach
  void restoreTheLocale() {
    Locale.restore(snapshot);
  }

  @Test
  void getsTheDefaultLocale() {
    assertEquals("${path} must be a valid email", Locale.message("string", "email"));
  }

  @Test
  void setsANewLocale() {
    Object dict = obj("string", obj("email", "Invalid email"));
    Locale.setLocale(dict);
    assertEquals("Invalid email", Locale.message("string", "email"));
  }

  @Test
  void updatesTheMainLocale() {
    Locale.setLocale(obj("string", obj("email", "Invalid email")));
    assertEquals("Invalid email", Locale.message("string", "email"));
  }

  @Test
  void doesNotAllowPrototypePollution() {
    // the locale object has no prototype, so the __proto__ section it is asked to assign to is undefined
    JsObject payload = new JsObject();
    payload.set("__proto__", obj("polluted", "Yes! Its Polluted"));
    assertThrows(RuntimeException.class, () -> Locale.setLocale(payload));
    // the payload is not polluted: reading the member the attempt would have added answers undefined
    assertEquals(Undefined.VALUE, com.jquense.yup.js.Js.getMember(payload, "polluted"));
  }

  @Test
  void doesNotPolluteTheObjectPrototypeBuiltins() {
    JsObject payload = new JsObject();
    payload.set("toString", obj("polluted", "oh no"));
    assertThrows(RuntimeException.class, () -> Locale.setLocale(payload));
  }
}
