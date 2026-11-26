// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.util.ArrayList;
import java.util.List;
import java.util.function.Consumer;
import java.util.function.Function;

/**
 * A JavaScript promise: a settled state and the promise-reaction jobs of then. Resolving adopts thenables by
 * reading their "then" member, so a request can return a thenable that decides when the response is ready, and
 * a thenable that never settles leaves the run without work, exactly as Node.js exits then.
 */
public final class JsPromise {
  private final EventLoop loop;
  private boolean fulfilled;
  private boolean settled;
  private Object value;
  private final List<Consumer<JsPromise>> reactions = new ArrayList<>();

  public JsPromise(EventLoop loop) {
    this.loop = loop;
  }

  /** A promise that is already fulfilled with the value. */
  public static JsPromise resolved(EventLoop loop, Object value) {
    JsPromise p = new JsPromise(loop);
    p.doFulfill(value);
    return p;
  }

  /** A promise that is already rejected with the reason. */
  public static JsPromise rejected(EventLoop loop, Object reason) {
    JsPromise p = new JsPromise(loop);
    p.doReject(reason);
    return p;
  }

  /** The Promise constructor with an executor that runs synchronously and may throw. */
  public static JsPromise create(EventLoop loop, Consumer<JsPromise> executor) {
    JsPromise p = new JsPromise(loop);
    try {
      executor.accept(p);
    } catch (RuntimeException e) {
      if (!p.settled) {
        p.doReject(JsThrow.of(e).value());
      }
    }
    return p;
  }

  /** The resolve function of a promise executor: adopts thenables, fulfills other values. */
  public void resolve(Object value) {
    if (settled) {
      return;
    }
    if (value instanceof JsPromise target) {
      // A promise is a thenable: the resolution job calls then, which queues the reaction job.
      loop.enqueueMicrotask(() -> target.then(v -> {
        resolve(v);
        return Undefined.VALUE;
      }, v -> {
        reject(v);
        return Undefined.VALUE;
      }));
      return;
    }
    Object then = thenMember(value);
    if (then != null) {
      JsFunction thenFn = (JsFunction) then;
      loop.enqueueMicrotask(() -> {
        if (settled) {
          return;
        }
        List<Object> callbacks = List.of(
            (Consumer<Object>) this::resolve,
            (Consumer<Object>) this::reject);
        try {
          thenFn.call(value, callbacks);
        } catch (RuntimeException e) {
          reject(JsThrow.of(e).value());
        }
      });
      return;
    }
    doFulfill(value);
  }

  /** The reject function of a promise executor. */
  public void reject(Object reason) {
    if (settled) {
      return;
    }
    doReject(reason);
  }

  private void doFulfill(Object value) {
    fulfilled = true;
    doSettle(value);
  }

  private void doReject(Object reason) {
    fulfilled = false;
    doSettle(reason);
  }

  private void doSettle(Object v) {
    settled = true;
    value = v;
    for (Consumer<JsPromise> reaction : new ArrayList<>(reactions)) {
      loop.enqueueMicrotask(() -> reaction.accept(this));
    }
    reactions.clear();
  }

  /** The callable "then" member of a value, or null. */
  static Object thenMember(Object v) {
    if (v instanceof HasOwnKeys has) {
      if (Js.hasOwn(has, "then")) {
        Object then = has.own("then");
        return then instanceof JsFunction ? then : null;
      }
    }
    return null;
  }

  /** True when the value is a thenable, in Promise.resolve's sense. */
  public static boolean isThenable(Object v) {
    return v instanceof JsPromise || thenMember(v) != null;
  }

  void addReaction(Consumer<JsPromise> reaction) {
    if (settled) {
      loop.enqueueMicrotask(() -> reaction.accept(this));
    } else {
      reactions.add(reaction);
    }
  }

  /**
   * Promise.prototype.then: the handler runs as a job with the settled value; its result resolves the returned
   * promise (adopting thenables) and anything it throws rejects it.
   */
  public JsPromise then(Function<Object, Object> onFulfilled, Function<Object, Object> onRejected) {
    JsPromise next = new JsPromise(loop);
    addReaction(p -> {
      Function<Object, Object> handler = p.fulfilled ? onFulfilled : onRejected;
      if (handler == null) {
        if (p.fulfilled) {
          next.resolve(p.value);
        } else {
          next.reject(p.value);
        }
        return;
      }
      try {
        next.resolve(handler.apply(p.value));
      } catch (RuntimeException e) {
        next.reject(JsThrow.of(e).value());
      }
    });
    return next;
  }

  /** then with both handlers observing the settled value, without building a promise. */
  public void onSettled(Consumer<Object> onFulfilled, Consumer<Object> onRejected) {
    addReaction(p -> {
      Consumer<Object> handler = p.fulfilled ? onFulfilled : onRejected;
      if (handler != null) {
        handler.accept(p.value);
      }
    });
  }

  /**
   * The await of a value: one job for a plain value or a promise, an extra job for a thenable that is not a
   * promise, then the continuation with the value or the reason.
   */
  public static void await(EventLoop loop, Object value, Consumer<Object> onFulfilled,
      Consumer<Object> onRejected) {
    JsPromise p = new JsPromise(loop);
    p.resolve(value);
    p.onSettled(onFulfilled, onRejected);
  }

  public boolean isSettled() {
    return settled;
  }

  public boolean isFulfilled() {
    return fulfilled;
  }

  public Object settledValue() {
    return value;
  }
}
