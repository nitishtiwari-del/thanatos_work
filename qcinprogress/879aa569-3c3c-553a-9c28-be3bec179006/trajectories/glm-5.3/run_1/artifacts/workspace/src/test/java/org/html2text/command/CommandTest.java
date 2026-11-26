// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.command;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.nio.charset.StandardCharsets;
import java.util.List;

import org.junit.jupiter.api.Test;

/**
 * Tests of the {@code html2text} command's request protocol: the JSON requests
 * it accepts, the responses it writes and the errors it reports, and of the
 * html2text-cli program the {@code cli} op runs.
 */
class CommandTest {
    /** The response the command writes for one request line. */
    private static String respond(String line) {
        return Main.respond(line).json().toString();
    }

    /** A request object built from member names and JSON fragments. */
    private static String request(String... members) {
        StringBuilder out = new StringBuilder("{");
        for (int i = 0; i < members.length; i += 2) {
            if (i > 0) {
                out.append(',');
            }
            out.append('"').append(members[i]).append("\":").append(members[i + 1]);
        }
        return out.append('}').toString();
    }

    @Test
    void fromRead() {
        assertEquals("{\"text\":\"Hello\\n\"}",
                respond(request("op", "\"from_read\"", "html", "\"<p>Hello</p>\"",
                        "width", "80")));
        assertEquals("{\"text\":\"Hello\\n\"}",
                respond(request("op", "\"from_read\"", "html_bytes",
                        "[60,112,62,72,101,108,108,111,60,47,112,62]", "width", "80")));
    }

    @Test
    void fromReadWithDecorator() {
        assertEquals("{\"text\":\"Hello\\n\"}",
                respond(request("op", "\"from_read_with_decorator\"",
                        "decorator", "\"plain\"", "html", "\"<p>Hello</p>\"",
                        "width", "80")));
        assertEquals("{\"text\":\"Hello\\n\"}",
                respond(request("op", "\"from_read_with_decorator\"",
                        "decorator", "\"trivial\"", "html", "\"<p>Hello</p>\"",
                        "width", "80")));
        assertEquals("{\"text\":\"Hello\\n\"}",
                respond(request("op", "\"from_read_with_decorator\"",
                        "decorator", "\"rich\"", "html", "\"<p>Hello</p>\"",
                        "width", "80")));
        assertEquals(
                "{\"error\":{\"name\":\"RequestError\",\"message\":\"decorator must be \\\"plain\\\", \\\"trivial\\\" or \\\"rich\\\"\"}}",
                respond(request("op", "\"from_read_with_decorator\"",
                        "decorator", "\"bogus\"", "html", "\"<p>Hello</p>\"",
                        "width", "80")));
    }

    @Test
    void fromReadRich() {
        assertEquals("{\"lines\":[[{\"text\":\"Hello\",\"tag\":[]}]]}",
                respond(request("op", "\"from_read_rich\"", "html", "\"<p>Hello</p>\"",
                        "width", "80")));
        assertEquals(
                "{\"lines\":[[{\"text\":\"Hello\",\"tag\":[\"Strong\"]}]]}",
                respond(request("op", "\"from_read_rich\"", "html",
                        "\"<p><strong>Hello</strong></p>\"", "width", "80")));
    }

    @Test
    void fromReadColoured() {
        assertEquals("{\"text\":\"hi\\n\"}",
                respond(request("op", "\"from_read_coloured\"", "colour_map", "\"test\"",
                        "html", "\"<em>hi</em>\"", "width", "80")));
        assertEquals(
                "{\"text\":\"\\u001b[1mhi\\u001b[m\\n\"}",
                respond(request("op", "\"from_read_coloured\"", "colour_map", "\"terminal\"",
                        "html", "\"<em>hi</em>\"", "width", "80")));
    }

    @Test
    void configOp() {
        assertEquals("{\"text\":\"Hello\\n\"}",
                respond(request("op", "\"config\"", "config", "\"plain\"",
                        "steps", "[]", "call", "\"string_from_read\"",
                        "html", "\"<p>Hello</p>\"", "width", "80")));
        assertEquals("{\"lines\":[[{\"text\":\"Hello\",\"tag\":[]}]]}",
                respond(request("op", "\"config\"", "config", "\"plain_no_decorate\"",
                        "call", "\"render_to_lines\"", "html", "\"<p>Hello</p>\"",
                        "width", "80")));
        assertEquals("{\"text\":\"Hello\\nworld\\n\"}",
                respond(request("op", "\"config\"", "config", "\"rich\"",
                        "steps", "[[\"max_wrap_width\",5]]", "call", "\"render_to_string\"",
                        "html", "\"<p>Hello world</p>\"", "width", "80")));
        assertEquals(
                "{\"error\":{\"name\":\"RequestError\",\"message\":\"call must be \\\"string_from_read\\\", \\\"lines_from_read\\\", \\\"coloured\\\", \\\"render_to_string\\\", \\\"render_to_lines\\\" or \\\"render_coloured\\\"\"}}",
                respond(request("op", "\"config\"", "config", "\"plain\"",
                        "call", "\"bogus\"", "html", "\"<p>Hello</p>\"", "width", "80")));
    }

    @Test
    void configSteps() {
        assertEquals(
                "{\"text\":\"Hello" + " ".repeat(75) + "\\n\"}",
                respond(request("op", "\"config\"", "config", "\"plain\"",
                        "steps", "[[\"raw_mode\",true],[\"unicode_strikeout\",false],"
                                + "[\"link_footnotes\",true],[\"empty_img_mode\",\"Filename\"],"
                                + "[\"use_doc_css\"],[\"pad_block_width\"],"
                                + "[\"allow_width_overflow\"],[\"no_table_borders\"],"
                                + "[\"fence_tables\"],[\"no_link_wrapping\"],[\"do_decorate\"]]",
                        "call", "\"string_from_read\"", "html", "\"<p>Hello</p>\"",
                        "width", "80")));
        assertEquals(
                "{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown step: \\\"bogus\\\"\"}}",
                respond(request("op", "\"config\"", "config", "\"plain\"",
                        "steps", "[[\"bogus\"]]", "call", "\"string_from_read\"",
                        "html", "\"<p>Hello</p>\"", "width", "80")));
    }

    @Test
    void colouredNeedsRich() {
        assertEquals(
                "{\"error\":{\"name\":\"RequestError\",\"message\":\"coloured output needs the \\\"rich\\\" config\"}}",
                respond(request("op", "\"config\"", "config", "\"plain\"",
                        "call", "\"render_coloured\"", "colour_map", "\"test\"",
                        "html", "\"<p>x</p>\"", "width", "80")));
        assertEquals(
                "{\"error\":{\"name\":\"RequestError\",\"message\":\"coloured output needs the \\\"rich\\\" config\"}}",
                respond(request("op", "\"parse\"", "config", "\"plain\"",
                        "output", "\"coloured\"", "colour_map", "\"test\"",
                        "html", "\"<p>x</p>\"", "width", "80")));
    }

    @Test
    void parseOp() {
        assertEquals("{\"text\":\"Hello\\n\"}",
                respond(request("op", "\"parse\"", "config", "\"plain\"",
                        "output", "\"string\"", "html", "\"<p>Hello</p>\"",
                        "width", "80")));
        assertEquals("{\"lines\":[[{\"text\":\"Hello\",\"tag\":[]}]]}",
                respond(request("op", "\"parse\"", "config", "\"plain\"",
                        "output", "\"lines\"", "html", "\"<p>Hello</p>\"",
                        "width", "80")));
        assertEquals(
                "{\"error\":{\"name\":\"RequestError\",\"message\":\"output must be \\\"string\\\", \\\"lines\\\" or \\\"coloured\\\"\"}}",
                respond(request("op", "\"parse\"", "config", "\"plain\"",
                        "html", "\"<p>Hello</p>\"", "width", "80")));
    }

    @Test
    void parsedStyle() {
        assertEquals("{\"text\":\"\"}",
                respond(request("op", "\"parsed_style\"", "html", "\"<p>Hello</p>\"")));
    }

    @Test
    void jsonErrors() {
        assertEquals(
                "{\"error\":{\"name\":\"JsonError\",\"message\":\"expected ident at line 1 column 2\"}}",
                respond("not json"));
    }

    @Test
    void requestErrors() {
        assertEquals(
                "{\"error\":{\"name\":\"RequestError\",\"message\":\"a request must be a JSON object\"}}",
                respond("42"));
        assertEquals(
                "{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown op: \\\"bogus\\\"\"}}",
                respond(request("op", "\"bogus\"")));
        assertEquals(
                "{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown op: null\"}}",
                respond(request("html", "\"x\"")));
        assertEquals(
                "{\"error\":{\"name\":\"RequestError\",\"message\":\"unknown op: 42\"}}",
                respond(request("op", "42")));
        assertEquals(
                "{\"error\":{\"name\":\"RequestError\",\"message\":\"html must be a string\"}}",
                respond(request("op", "\"from_read\"", "html", "42", "width", "80")));
        assertEquals(
                "{\"error\":{\"name\":\"RequestError\",\"message\":\"width must be a non-negative integer\"}}",
                respond(request("op", "\"from_read\"", "html", "\"x\"", "width", "-1")));
        assertEquals(
                "{\"error\":{\"name\":\"RequestError\",\"message\":\"width must be a non-negative integer\"}}",
                respond(request("op", "\"from_read\"", "html", "\"x\"", "width", "1.5")));
        assertEquals(
                "{\"error\":{\"name\":\"RequestError\",\"message\":\"html must be a string\"}}",
                respond(request("op", "\"from_read\"", "width", "80")));
    }

    @Test
    void libraryErrors() {
        assertEquals(
                "{\"error\":{\"name\":\"TooNarrow\",\"message\":\"Output width not wide enough.\"}}",
                respond(request("op", "\"from_read\"", "html", "\"<ul><li>x</li></ul>\"",
                        "width", "1")));
        // add_css is lenient: the parser stops at the first rule, as the
        // original's nom parser does, so no CSS error is reported here.
        assertEquals("{\"text\":\"x\\n\"}",
                respond(request("op", "\"config\"", "config", "\"plain\"",
                        "steps", "[[\"add_css\",\"x {\"]]", "call", "\"string_from_read\"",
                        "html", "\"<p>x</p>\"", "width", "80")));
    }

    @Test
    void cliOp() {
        String result = respond(request("op", "\"cli\"", "args", "[\"--help\"]",
                "stdin", "\"\""));
        assertTrue(result.startsWith("{\"status\":0,\"stdout\":\"Usage:\\n"
                        + "  html2text [OPTIONS] [INFILE]\\n\\n\\nPositional arguments:\\n"
                        + "  infile                Input HTML file (default is standard input)\\n\\n"
                        + "Optional arguments:\\n  -h,--help             Show this help message and exit\\n"
                        + "  -w,--width WIDTH      Column width to format to (default is 80)\\n"),
                "help text: " + result);
        assertEquals("{\"status\":0,\"stdout\":\"Hello\\n\",\"stderr\":\"\"}",
                respond(request("op", "\"cli\"", "args", "[]", "stdin", "\"<p>Hello</p>\"")));
        assertEquals(
                "{\"error\":{\"name\":\"RequestError\",\"message\":\"the cli op reads and writes no files\"}}",
                respond(request("op", "\"cli\"", "args", "[\"-o\",\"out.txt\"]",
                        "stdin", "\"\"")));
        assertEquals(
                "{\"error\":{\"name\":\"RequestError\",\"message\":\"the cli op reads and writes no files\"}}",
                respond(request("op", "\"cli\"", "args", "[\"in.html\"]", "stdin", "\"\"")));
    }

    @Test
    void cliProgram() {
        CliProgram.Result result = CliProgram.run(List.of("html2text"),
                "<p>Hello</p>".getBytes(StandardCharsets.UTF_8));
        assertEquals(0, result.status());
        assertEquals("Hello\n", result.stdout());
        assertEquals("", result.stderr());

        result = CliProgram.run(List.of("html2text", "-w", "10"),
                "<p>Hello world</p>".getBytes(StandardCharsets.UTF_8));
        assertEquals("Hello\nworld\n", result.stdout());

        result = CliProgram.run(List.of("html2text", "--bogus"), new byte[0]);
        assertEquals(2, result.status());
        assertEquals("Usage:\n  html2text [OPTIONS] [INFILE]\n"
                + "html2text: Unknown option --bogus\n", result.stderr());
    }
}
