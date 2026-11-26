// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.util.ArrayDeque;
import java.util.Deque;

/** The promise job queue: first in, first out, run to completion. */
public final class Microtasks {
  private static final Deque<Runnable> QUEUE = new ArrayDeque<>();

  private Microtasks() {}

  public static void enqueue(Runnable job) {
    QUEUE.addLast(job);
  }

  public static boolean isEmpty() {
    return QUEUE.isEmpty();
  }

  /** Runs every job, including those the jobs themselves enqueue. */
  public static void drain() {
    while (!QUEUE.isEmpty()) {
      QUEUE.pollFirst().run();
    }
  }
}
