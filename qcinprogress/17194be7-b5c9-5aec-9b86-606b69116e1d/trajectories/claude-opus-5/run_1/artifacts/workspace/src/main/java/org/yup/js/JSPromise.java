/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js;

import java.util.ArrayList;
import java.util.List;

/** A JavaScript promise: the same settling order, over the job queue of {@link Jobs}. */
public final class JSPromise implements JSMembers {
  public static final int PENDING = 0;
  public static final int FULFILLED = 1;
  public static final int REJECTED = 2;

  /** What a {@code then} handler does with a settled value. */
  public interface Handler {
    Object apply(Object value);
  }

  private int state = PENDING;
  private Object value;
  private final List<Runnable> reactions = new ArrayList<>();
  /** Set once resolve or reject has been called: later calls are ignored. */
  private boolean handled;

  public static JSPromise pending() {
    return new JSPromise();
  }

  /** {@code Promise.resolve(value)}. */
  public static JSPromise resolved(Object value) {
    if (value instanceof JSPromise) return (JSPromise) value;
    JSPromise promise = new JSPromise();
    promise.resolve(value);
    return promise;
  }

  /** {@code Promise.reject(value)}. */
  public static JSPromise rejected(Object value) {
    JSPromise promise = new JSPromise();
    promise.reject(value);
    return promise;
  }

  public int state() {
    return state;
  }

  public Object value() {
    return value;
  }

  /** Resolves the promise, following a promise or a thenable. */
  public void resolve(Object result) {
    if (handled) return;
    handled = true;
    if (result instanceof JSPromise) {
      JSPromise inner = (JSPromise) result;
      Jobs.microtask(() -> {
        inner.then(v -> {
          settle(FULFILLED, v);
          return JSUndefined.VALUE;
        }, e -> {
          settle(REJECTED, e);
          return JSUndefined.VALUE;
        });
      });
      return;
    }
    Object then = thenOf(result);
    if (then instanceof JSFunction) {
      JSFunction thenFn = (JSFunction) then;
      Jobs.microtask(() -> {
        JSFunction onFulfilled = JSFunction.of("", (self, args) -> {
          settle(FULFILLED, JSFunction.arg(args, 0));
          return JSUndefined.VALUE;
        });
        JSFunction onRejected = JSFunction.of("", (self, args) -> {
          settle(REJECTED, JSFunction.arg(args, 0));
          return JSUndefined.VALUE;
        });
        try {
          thenFn.call(result, onFulfilled, onRejected);
        } catch (JSError error) {
          settle(REJECTED, error);
        }
      });
      return;
    }
    settle(FULFILLED, result);
  }

  public void reject(Object reason) {
    if (handled) return;
    handled = true;
    settle(REJECTED, reason);
  }

  private void settle(int newState, Object newValue) {
    if (state != PENDING) return;
    state = newState;
    value = newValue;
    for (Runnable reaction : reactions) Jobs.microtask(reaction);
    reactions.clear();
  }

  /** The {@code then} property of a value, when reading it is possible. */
  private static Object thenOf(Object value) {
    if (JS.isObjectValue(value) || value instanceof JSFunction) return JS.get(value, "then");
    return JSUndefined.VALUE;
  }

  /** {@code promise.then(onFulfilled, onRejected)}. */
  public JSPromise then(Handler onFulfilled, Handler onRejected) {
    JSPromise derived = new JSPromise();
    Runnable reaction = () -> {
      Handler handler = state == FULFILLED ? onFulfilled : onRejected;
      if (handler == null) {
        if (state == FULFILLED) {
          derived.resolve(value);
        } else {
          derived.reject(value);
        }
        return;
      }
      try {
        derived.resolve(handler.apply(value));
      } catch (JSError error) {
        derived.reject(error);
      }
    };
    if (state == PENDING) {
      reactions.add(reaction);
    } else {
      Jobs.microtask(reaction);
    }
    return derived;
  }

  public JSPromise then(Handler onFulfilled) {
    return then(onFulfilled, null);
  }

  /** {@code promise.then}, which is what makes a promise a thenable to the library. */
  @Override
  public Object getMember(String key) {
    if (!key.equals("then")) return JSUndefined.VALUE;
    return JSFunction.of("then", (self, args) -> {
      Object onFulfilled = JSFunction.arg(args, 0);
      Object onRejected = JSFunction.arg(args, 1);
      return then(
          onFulfilled instanceof JSFunction
              ? value -> ((JSFunction) onFulfilled).call(JSUndefined.VALUE, value) : null,
          onRejected instanceof JSFunction
              ? reason -> ((JSFunction) onRejected).call(JSUndefined.VALUE, reason) : null);
    });
  }
}
