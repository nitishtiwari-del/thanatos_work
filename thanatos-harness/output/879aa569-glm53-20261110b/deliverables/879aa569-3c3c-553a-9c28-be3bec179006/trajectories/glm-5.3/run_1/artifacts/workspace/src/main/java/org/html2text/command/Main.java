// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.command;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.nio.charset.StandardCharsets;
import java.util.List;

import org.html2text.RustPanic;
import org.html2text.json.Json;

/**
 * The {@code html2text} command: reads one JSON request per line on standard
 * input and writes one JSON response per line on standard output.
 *
 * <p>Any argument is a usage error: the usage text on standard error, nothing
 * on standard output and exit status 2.
 */
public final class Main {
    private static final String USAGE = "usage: html2text < requests.jsonl\n"
            + "\n"
            + "Reads one JSON request per line on standard input and writes one JSON "
            + "response per line.\n"
            + "Requests: {\"op\":\"from_read\",...}, "
            + "{\"op\":\"from_read_with_decorator\",...}, "
            + "{\"op\":\"from_read_rich\",...},\n"
            + "          {\"op\":\"from_read_coloured\",...}, {\"op\":\"config\",...}, "
            + "{\"op\":\"parse\",...},\n"
            + "          {\"op\":\"parsed_style\",...}, {\"op\":\"cli\",...}\n";

    private Main() {
    }

    /** The command's entry point. */
    public static void main(String[] args) throws Exception {
        if (args.length > 0) {
            System.err.print(USAGE);
            System.exit(2);
        }
        // The requests are processed on a thread with a large stack, as the
        // reference does, so that deeply nested documents still render.
        Runnable runnable = () -> {
            int status;
            try {
                status = run();
            } catch (IOException e) {
                status = 1;
            }
            System.exit(status);
        };
        Thread worker = new Thread(null, runnable, "html2text", 512L << 20);
        worker.start();
        worker.join();
    }

    /** Read the requests and write the responses; the exit status. */
    static int run() throws IOException {
        byte[] raw = readAll(System.in);
        String input = new String(raw, StandardCharsets.UTF_8);
        boolean ok = true;
        StringBuilder out = new StringBuilder();
        for (String line : input.split("\n", -1)) {
            if (line.isEmpty()) {
                continue;
            }
            Response response = respond(line);
            if (!response.success()) {
                ok = false;
            }
            out.append(response.json().toString()).append('\n');
        }
        byte[] bytes = out.toString().getBytes(StandardCharsets.UTF_8);
        OutputStream stdout = new OutputStream() {
            @Override
            public void write(int b) throws IOException {
                System.out.write(b);
            }

            @Override
            public void write(byte[] b, int off, int len) throws IOException {
                System.out.write(b, off, len);
            }

            @Override
            public void flush() throws IOException {
                System.out.flush();
            }
        };
        stdout.write(bytes);
        stdout.flush();
        return ok ? 0 : 1;
    }

    /** One response: its JSON object, and whether the request succeeded. */
    record Response(Json json, boolean success) {
    }

    /** Answer one request line, catching the library's panics. */
    static Response respond(String line) {
        try {
            return new Response(Requests.handle(line), true);
        } catch (Json.ParseError e) {
            return error("JsonError", e.getMessage());
        } catch (Requests.RequestError e) {
            return error("RequestError", e.getMessage());
        } catch (org.html2text.Html2TextError e) {
            return error(e.kind.errorName(), e.kind.message());
        } catch (RustPanic e) {
            return error("Panic", e.getMessage());
        } catch (StackOverflowError e) {
            return error("Panic", "stack overflow");
        } catch (RuntimeException e) {
            return error("Panic", "Box<dyn Any>");
        }
    }

    private static Response error(String name, String message) {
        return new Response(Json.newObject(List.of("error"), List.of(
                Json.newObject(List.of("name", "message"),
                        List.of(Json.of(name), Json.of(message))))), false);
    }

    private static byte[] readAll(InputStream in) throws IOException {
        ByteArrayOutputStream out = new ByteArrayOutputStream();
        byte[] buf = new byte[8192];
        int n;
        while ((n = in.read(buf)) > 0) {
            out.write(buf, 0, n);
        }
        return out.toByteArray();
    }
}
