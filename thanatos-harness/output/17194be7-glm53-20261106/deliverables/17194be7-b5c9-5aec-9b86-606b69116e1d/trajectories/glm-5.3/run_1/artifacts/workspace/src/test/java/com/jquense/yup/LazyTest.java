// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import static com.jquense.yup.TestSupport.assertSameValue;
import static com.jquense.yup.TestSupport.await;
import static com.jquense.yup.TestSupport.optionsOf;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import org.junit.jupiter.api.Test;

/** The tests of the lazy schema, ported from test/lazy.ts. */
class LazyTest {

  private static final class Mapper extends JsFunction {
    Object lastValue;
    Object lastOptions;

    Mapper() {
      super("mapper");
    }

    @Override
    public Object call(Object thisArg, Object[] args) {
      lastValue = args.length > 0 ? args[0] : null;
      lastOptions = args.length > 1 ? args[1] : null;
      return Yup.mixed();
    }
  }

  @Test
  void throwsOnANonSchemaValue() {
    Lazy bad =
        Yup.lazy(
            new JsFunction("builder") {
              @Override
              public Object call(Object thisArg, Object[] args) {
                return null;
              }
            });
    assertThrows(RuntimeException.class, () -> bad.validateSync(null, null));
  }

  @Test
  void callsTheMapperWithTheValueAndTheOptions() {
    Mapper mapper = new Mapper();
    await(Yup.lazy(mapper).validate(1.0, null));
    assertEquals(1.0, mapper.lastValue);
    assertNotEquals(null, mapper.lastOptions);

    JsObject context = optionsOf("a", 1.0);
    JsObject options = optionsOf("context", context);
    await(Yup.lazy(mapper).validate(1.0, options));
    assertSameValue(options, mapper.lastOptions, "the options");
  }

  @Test
  void callsTheMapperWithTheContextWhenNested() {
    Mapper mapper = new Mapper();
    JsObject context = optionsOf("a", 1.0);
    JsObject options = optionsOf("context", context);
    ObjectSchema schema = Yup.object(null).shape(optionsOf("lazy", Yup.lazy(mapper)), null);
    await(schema.validate(optionsOf("lazy", 1.0), options));
    assertEquals(1.0, mapper.lastValue);
    assertSameValue(options, mapper.lastOptions, "the options");
  }

  @Test
  void allowsMeta() {
    Mapper mapper = new Mapper();
    JsObject meta = optionsOf("a", 1.0);
    Lazy schema = Yup.lazy(mapper).meta(meta);
    assertSameValue(meta, schema.meta(), "the meta");
    assertNotEquals(schema.meta(optionsOf("added", Boolean.TRUE)), schema.meta());
    assertSameValue(
        optionsOf("a", 1.0, "added", Boolean.TRUE),
        schema.meta(optionsOf("added", Boolean.TRUE)).meta(),
        "the meta");
  }

  @Test
  void allowsThrowingAValidationErrorInTheBuilder() {
    Lazy schema =
        Yup.lazy(
            new JsFunction("builder") {
              @Override
              public Object call(Object thisArg, Object[] args) {
                throw (ValidationError) ValidationError.create("oops", null, null, null, null);
              }
            });
    ValidationError err = (ValidationError) TestSupport.awaitReason(schema.validate(1.0, null));
    assertTrue(String.valueOf(err).contains("oops"), String.valueOf(err));
    assertEquals(Boolean.FALSE, await(schema.isValid(1.0, null)));
    assertThrows(RuntimeException.class, () -> schema.validateSync(1.0, null));

    Lazy schema2 =
        Yup.lazy(
            new JsFunction("builder") {
              @Override
              public Object call(Object thisArg, Object[] args) {
                throw JsError.error("error");
              }
            });
    // errors that are not validation errors are thrown synchronously, to keep the old behaviour
    assertThrows(RuntimeException.class, () -> schema2.validate(1.0, null));
    assertThrows(RuntimeException.class, () -> schema2.isValid(1.0, null));
  }
}
