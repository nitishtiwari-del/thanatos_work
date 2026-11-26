/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.cli;

import java.io.IOException;
import java.io.InputStream;
import java.io.PrintStream;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import org.yup.js.JSError;
import org.yup.js.JSPromise;
import org.yup.js.Json;

/** The {@code yup} command: one JSON request per line in, one JSON response per line out. */
public final class Main {
  private static final String USAGE =
      "usage: yup < requests.jsonl\n"
          + "\n"
          + "Reads one JSON request per line on standard input and writes one JSON response per"
          + " line.\n"
          + "Requests: {\"op\":\"cast\"|\"validate\"|\"validateSync\"|\"isValid\"|\"isValidSync\","
          + "\"schema\":S,\"value\":V,\"options\":O},\n"
          + "          {\"op\":\"validateAt\"|\"validateSyncAt\",\"schema\":S,\"path\":P,"
          + "\"value\":V,\"options\":O},\n"
          + "          {\"op\":\"isType\",\"schema\":S,\"value\":V}, {\"op\":\"describe\"|"
          + "\"resolve\"|\"getDefault\",\"schema\":S,\"options\":O},\n"
          + "          {\"op\":\"default\"|\"meta\",\"schema\":S}, {\"op\":\"reach\"|\"getIn\","
          + "\"schema\":S,\"path\":P,\"value\":V,\"context\":C},\n"
          + "          {\"op\":\"printValue\",\"value\":V,\"quoteStrings\":Q}, {\"op\":"
          + "\"isSchema\"|\"isError\",\"value\":V},\n"
          + "          {\"op\":\"validationError\",\"errors\":X,\"value\":V,\"path\":P,"
          + "\"type\":T,\"disableStack\":D},\n"
          + "          {\"op\":\"formatError\",\"message\":M,\"params\":A}, {\"op\":"
          + "\"standardValidate\",\"schema\":S,\"value\":V},\n"
          + "          {\"op\":\"locale\"}, {\"op\":\"ref\",\"key\":K,\"map\":F,\"value\":V,"
          + "\"parent\":A,\"context\":C}\n"
          + "with optional \"functions\", \"defs\", \"locale\" and \"methods\".\n";

  /** A request whose result can never settle ends the command with nothing written. */
  private static final class NeverSettles extends RuntimeException {
    private static final long serialVersionUID = 1L;
  }

  private Main() {}

  public static void main(String[] args) throws InterruptedException {
    if (args.length > 0) {
      PrintStream err = new PrintStream(System.err, true, StandardCharsets.UTF_8);
      err.print(USAGE);
      err.flush();
      System.exit(2);
    }
    int[] status = {0};
    // Deeply nested schemas and long backtracking runs need more stack than the default.
    Thread worker = new Thread(null, () -> status[0] = run(), "yup", 512L * 1024 * 1024);
    worker.start();
    worker.join();
    System.exit(status[0]);
  }

  private static int run() {
    String input = Utf8.decode(readStandardInput());
    boolean[] failed = {false};
    List<String> output = new ArrayList<>();
    for (String line : splitLines(input)) {
      if (line.isEmpty()) continue;
      String response;
      try {
        response = responseFor(line, failed);
      } catch (NeverSettles never) {
        // The runtime would run out of work and leave, with nothing written at all.
        return 0;
      }
      output.add(response);
    }
    StringBuilder text = new StringBuilder();
    for (String line : output) text.append(line).append('\n');
    PrintStream out = new PrintStream(System.out, false, StandardCharsets.UTF_8);
    out.print(text);
    out.flush();
    return failed[0] ? 1 : 0;
  }

  /** The text of the response to one request; {@code failed} records an error response. */
  static String responseFor(String line, boolean[] failed) {
    Object response;
    try {
      response = settle(Requests.respond(line));
    } catch (NeverSettles never) {
      throw never;
    } catch (JSError error) {
      failed[0] = true;
      response = Requests.errorResponse(error);
    } catch (StackOverflowError overflow) {
      failed[0] = true;
      response = Requests.errorResponse(JSError.rangeError("Maximum call stack size exceeded"));
    } catch (RuntimeException unexpected) {
      // A failure of the port itself is reported as the error of one request, so that the
      // responses of the other requests are still written.
      failed[0] = true;
      response = Requests.errorResponse(
          JSError.typeError(String.valueOf(unexpected.getMessage())));
    }
    return Json.stringify(response);
  }

  /** The response of a request, waiting for the promise of an asynchronous operation. */
  private static Object settle(Object result) {
    if (!(result instanceof JSPromise)) return result;
    JSPromise promise = (JSPromise) result;
    if (promise.state() == JSPromise.PENDING) throw new NeverSettles();
    if (promise.state() == JSPromise.REJECTED) {
      Object reason = promise.value();
      if (reason instanceof RuntimeException) throw (RuntimeException) reason;
      throw JSError.error(org.yup.js.JS.toStr(reason));
    }
    return promise.value();
  }

  /** The lines of the input, which are separated by a line feed. */
  private static List<String> splitLines(String input) {
    List<String> lines = new ArrayList<>();
    int from = 0;
    while (true) {
      int at = input.indexOf('\n', from);
      if (at < 0) break;
      lines.add(input.substring(from, at));
      from = at + 1;
    }
    lines.add(input.substring(from));
    return lines;
  }

  private static byte[] readStandardInput() {
    try (InputStream in = System.in) {
      return in.readAllBytes();
    } catch (IOException error) {
      throw JSError.error(error.getMessage());
    }
  }
}
