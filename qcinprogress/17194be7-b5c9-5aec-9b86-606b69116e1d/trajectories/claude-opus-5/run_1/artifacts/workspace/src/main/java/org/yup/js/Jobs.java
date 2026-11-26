/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js;

import java.util.ArrayDeque;

/** The job queue of the JavaScript event loop, over which promises settle. */
public final class Jobs {
  private static final ArrayDeque<Runnable> jobs = new ArrayDeque<>();

  private Jobs() {}

  /** Queues a promise job. */
  public static void microtask(Runnable job) {
    jobs.add(job);
  }

  /** Runs the queued jobs, and the jobs they queue, until none is left. */
  public static void run() {
    while (!jobs.isEmpty()) jobs.poll().run();
  }

  /** Forgets every queued job. */
  public static void reset() {
    jobs.clear();
  }
}
