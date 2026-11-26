// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's test/lazy.ts: the lazy schema's builder, the arguments it is called with, and the
// errors it lets the builder throw.
package com.jquense.yup;

import static com.jquense.yup.TestValues.assertValue;
import static com.jquense.yup.TestValues.num;
import static com.jquense.yup.TestValues.obj;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Undefined;
import java.util.ArrayList;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The tests of the lazy schema: the builder's calls, its meta, and the errors it can throw. */
class LazySchemaTest {
  /**
   * The original's jest.fn(() => mixed()): a function that records the arguments it is called with and
   * answers a new mixed schema, as the tests read the calls the lazy schema makes.
   */
  private static final class RecordingMapper {
    final List<List<Object>> calls = new ArrayList<>();

    JsFunction fn() {
      return (self, args) -> {
        calls.add(new ArrayList<>(args));
        return new MixedSchema(Undefined.VALUE);
      };
    }

    /** The mapper was last called with the given arguments. */
    void calledWith(Object... expected) {
      assertEquals(1, calls.size(), "the mapper was called " + calls.size() + " times");
      List<Object> last = calls.get(calls.size() - 1);
      assertEquals(expected.length, last.size(), "with " + last);
      for (int i = 0; i < expected.length; i++) {
        final int index = i;
        assertTrue(Js.strictEquals(expected[i], last.get(i)),
            () -> "argument " + index + " was " + TestValues.describe(last.get(index)));
      }
    }
  }

  @Test
  void throwsOnANonSchemaValue() {
    LazySchema schema = new LazySchema((JsFunction) (self, args) -> Undefined.VALUE);
    assertThrows(RuntimeException.class,
        () -> schema.validateSync(Undefined.VALUE, new Types.InternalOptions()));
  }

  @Test
  void callsTheMapperWithTheValue() {
    RecordingMapper mapper = new RecordingMapper();
    TestValues.await(new LazySchema(mapper.fn()).validate(num(1), new Types.InternalOptions()));
    assertEquals(num(1), mapper.calls.get(mapper.calls.size() - 1).get(0));
  }

  @Test
  void callsTheMapperWithTheContext() {
    RecordingMapper mapper = new RecordingMapper();
    Types.InternalOptions options = new Types.InternalOptions();
    options.context = obj("a", num(1));
    TestValues.await(new LazySchema(mapper.fn()).validate(num(1), options));
    // the mapper is called with the value and the options the validation runs with
    mapper.calledWith(num(1), options);
  }

  @Test
  void callsTheMapperWithTheContextWhenNested() {
    RecordingMapper mapper = new RecordingMapper();
    Types.InternalOptions options = new Types.InternalOptions();
    options.context = obj("a", num(1));
    Object value = obj("lazy", num(1));
    // a nested lazy schema is resolved for the field's value, with the same options the parent runs with
    TestValues.await(new ObjectSchema(obj("lazy", new LazySchema(mapper.fn())))
        .validate(value, options.copy()));
    Object innerOptions = mapper.calls.get(mapper.calls.size() - 1).get(1);
    assertValue(obj("a", num(1)),
        com.jquense.yup.js.Js.getMember(innerOptions, "context"));
  }

  @Test
  void allowsMeta() {
    Object meta = obj("a", num(1));
    LazySchema schema = new LazySchema(new RecordingMapper().fn()).meta(meta);
    assertValue(meta, schema.meta());
    // the meta call merges into the meta the clone shares, as the original's Object.assign does
    LazySchema changed = schema.meta(obj("added", Boolean.TRUE));
    JsObject expected = new JsObject();
    expected.set("a", num(1));
    expected.set("added", Boolean.TRUE);
    assertValue(expected, changed.meta());
  }

  @Test
  void allowsThrowingAValidationErrorInTheBuilder() {
    LazySchema schema = new LazySchema((JsFunction) (self, args) -> {
      throw JsThrow.of(new ValidationError("oops", null, null, null, null));
    });
    // the promise the validate wraps rejects with the error the builder threw
    assertThrows(RuntimeException.class, () -> TestValues.await(
        schema.validate(num(1), new Types.InternalOptions())));
    assertEquals(Boolean.FALSE, TestValues.await(schema.isValid(num(1), new Types.InternalOptions())));
    assertThrows(RuntimeException.class,
        () -> schema.validateSync(num(1), new Types.InternalOptions()));
  }

  @Test
  void throwsNonValidationErrorsSynchronously() {
    // none validation errors are thrown sync to maintain back compat
    LazySchema schema2 = new LazySchema((JsFunction) (self, args) -> {
      throw JsThrow.of(com.jquense.yup.js.JsError.plain("error"));
    });
    assertThrows(RuntimeException.class,
        () -> schema2.validate(num(1), new Types.InternalOptions()));
    assertThrows(RuntimeException.class,
        () -> schema2.isValid(num(1), new Types.InternalOptions()));
  }
}
