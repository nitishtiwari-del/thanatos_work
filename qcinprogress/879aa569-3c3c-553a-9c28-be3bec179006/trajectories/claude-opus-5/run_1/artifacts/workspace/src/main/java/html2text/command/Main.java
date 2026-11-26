// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.command;

import java.io.BufferedOutputStream;
import java.io.FileDescriptor;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.OutputStream;
import java.io.PrintStream;
import java.nio.charset.StandardCharsets;

import html2text.dom.Dom;

/**
 * The html2text command: a JSON lines front end to the library.
 *
 * <p>The command takes no arguments.  It reads all of standard input, decodes it as UTF-8 (each
 * ill-formed sequence becomes U+FFFD) and splits it at every newline; every line which is not
 * empty is one request, a JSON value.  For each request, in order, it writes exactly one line to
 * standard output: the response object.  The exit status is 0 when every request succeeded and 1
 * when at least one response was an error.
 */
public final class Main {

    private static final String USAGE = """
            usage: html2text < requests.jsonl

            Reads one JSON request per line on standard input and writes one JSON response per line.
            Requests: {"op":"from_read",...}, {"op":"from_read_with_decorator",...}, \
            {"op":"from_read_rich",...},
                      {"op":"from_read_coloured",...}, {"op":"config",...}, {"op":"parse",...},
                      {"op":"parsed_style",...}, {"op":"cli",...}
            """;

    /** The size of the stack the requests are processed on. */
    private static final long STACK_SIZE = 512L << 20;

    private Main() {
    }

    /**
     * Runs the command.
     *
     * @param args the command line arguments, which must be empty
     * @throws InterruptedException if the worker thread is interrupted
     */
    public static void main(String[] args) throws InterruptedException {
        if (args.length > 0) {
            System.err.print(USAGE);
            System.exit(2);
        }
        int[] status = {1};
        // The library walks documents iteratively, but the requests are still processed on a
        // thread with a large stack so that deeply nested documents cannot exhaust it.
        Thread worker = new Thread(null, () -> status[0] = run(), "html2text", STACK_SIZE);
        worker.start();
        worker.join();
        System.exit(status[0]);
    }

    private static int run() {
        byte[] raw;
        try {
            raw = System.in.readAllBytes();
        } catch (IOException e) {
            return 1;
        }
        String input = Dom.decodeUtf8Lossy(raw);
        boolean ok = true;
        OutputStream rawOut = new BufferedOutputStream(new FileOutputStream(FileDescriptor.out));
        PrintStream out = new PrintStream(rawOut, false, StandardCharsets.UTF_8);
        for (String line : input.split("\n", -1)) {
            if (line.isEmpty()) {
                continue;
            }
            Outcome outcome = Requests.respondTo(line);
            ok &= outcome.success();
            out.print(outcome.value().toJson());
            out.print('\n');
            if (out.checkError()) {
                return 1;
            }
        }
        out.flush();
        if (out.checkError()) {
            return 1;
        }
        return ok ? 0 : 1;
    }
}
