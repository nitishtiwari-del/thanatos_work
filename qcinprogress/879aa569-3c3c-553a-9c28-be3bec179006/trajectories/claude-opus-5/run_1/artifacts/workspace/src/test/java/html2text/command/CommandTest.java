// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.command;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.util.List;

import org.junit.jupiter.api.Test;

/** Tests of the command's protocol: its requests, responses and errors. */
class CommandTest {

    /** Runs one request and returns the response line. */
    private static String respond(String request) {
        List<String> responses = Requests.respond(request);
        assertEquals(1, responses.size());
        return responses.get(0);
    }

    @Test
    void fromRead() {
        assertEquals("{\"text\":\"Hello **world**\\n\"}",
                respond("{\"op\":\"from_read\",\"html\":\"<p>Hello <b>world</b></p>\","
                        + "\"width\":20}"));
    }

    @Test
    void fromReadWithDecorator() {
        assertEquals("{\"text\":\"Hello world\\n\"}",
                respond("{\"op\":\"from_read_with_decorator\",\"decorator\":\"trivial\","
                        + "\"html\":\"<p>Hello <b>world</b></p>\",\"width\":20}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"decorator must be \\\"plain\\\", \\\"trivial\\\" or \\\"rich\\\"\"}}",
                respond("{\"op\":\"from_read_with_decorator\",\"html\":\"x\",\"width\":5}"));
    }

    @Test
    void fromReadRich() {
        assertEquals("{\"lines\":[[{\"text\":\"bold\",\"tag\":[\"Strong\"]}]]}",
                respond("{\"op\":\"from_read_rich\",\"html\":\"<strong>bold</strong>\","
                        + "\"width\":20}"));
    }

    @Test
    void plainLinesHaveNullAnnotations() {
        assertEquals("{\"lines\":[[{\"text\":\"bold\",\"tag\":[null]}]]}",
                respond("{\"op\":\"config\",\"config\":\"plain_no_decorate\","
                        + "\"call\":\"lines_from_read\",\"html\":\"<b>bold</b>\",\"width\":20}"));
    }

    @Test
    void fromReadColoured() {
        // The document's own styles are only used when the configuration asks for them.
        assertEquals("{\"text\":\"Test red\\n\"}",
                respond("{\"op\":\"from_read_coloured\",\"colour_map\":\"test\","
                        + "\"html\":\"<p>Test <span style=\\\"color:#f00\\\">red</span></p>\","
                        + "\"width\":20}"));
        assertEquals("{\"text\":\"Test <R>red</R>\\n\"}",
                respond("{\"op\":\"config\",\"config\":\"rich\",\"steps\":[[\"use_doc_css\"]],"
                        + "\"call\":\"coloured\",\"colour_map\":\"test\","
                        + "\"html\":\"<p>Test <span style=\\\"color:#f00\\\">red</span></p>\","
                        + "\"width\":20}"));
        assertEquals("{\"text\":\"\\u001b[38;5;11mbold\\u001b[39m\\n\"}",
                respond("{\"op\":\"from_read_coloured\",\"colour_map\":\"terminal\","
                        + "\"html\":\"<b>bold</b>\",\"width\":20}"));
    }

    @Test
    void configSteps() {
        assertEquals("{\"text\":\"hi        \\n\"}",
                respond("{\"op\":\"config\",\"config\":\"plain\",\"steps\":"
                        + "[[\"pad_block_width\"]],\"call\":\"string_from_read\","
                        + "\"html\":\"<p>hi</p>\",\"width\":10}"));
        assertEquals("{\"text\":\"[world]\\n\"}",
                respond("{\"op\":\"config\",\"config\":\"plain\",\"steps\":"
                        + "[[\"empty_img_mode\",{\"Replace\":\"world\"}],"
                        + "[\"link_footnotes\",false]],\"call\":\"string_from_read\","
                        + "\"html\":\"<img src=x>\",\"width\":10}"));
    }

    @Test
    void parseOp() {
        assertEquals("{\"text\":\"one two\\nthree\\n\"}",
                respond("{\"op\":\"parse\",\"config\":\"plain\",\"output\":\"string\","
                        + "\"html\":\"<p>one two three</p>\",\"width\":8}"));
    }

    @Test
    void parsedStyle() {
        assertEquals("{\"text\":\"Author rules:\\n  p {\\n    color: #ff0000\\n  }\\n\"}",
                respond("{\"op\":\"parsed_style\",\"html\":"
                        + "\"<style>p { color: red }</style>\"}"));
    }

    @Test
    void htmlBytes() {
        assertEquals("{\"text\":\"A\\u00ef\\u00bf\\u00bdB\\n\"}".replace("\\u00ef\\u00bf\\u00bd",
                        "\uFFFD"),
                respond("{\"op\":\"from_read\",\"html_bytes\":[65,255,66],\"width\":20}"));
    }

    @Test
    void jsonErrors() {
        assertEquals("{\"error\":{\"name\":\"JsonError\",\"message\":"
                        + "\"expected value at line 1 column 1\"}}", respond("x"));
        assertEquals("{\"error\":{\"name\":\"JsonError\",\"message\":"
                        + "\"EOF while parsing an object at line 1 column 1\"}}", respond("{"));
        assertEquals("{\"error\":{\"name\":\"JsonError\",\"message\":"
                        + "\"EOF while parsing a list at line 1 column 1\"}}", respond("["));
        assertEquals("{\"error\":{\"name\":\"JsonError\",\"message\":"
                        + "\"key must be a string at line 1 column 2\"}}", respond("{1:2}"));
        assertEquals("{\"error\":{\"name\":\"JsonError\",\"message\":"
                        + "\"expected `:` at line 1 column 6\"}}", respond("{\"a\" 1}"));
        assertEquals("{\"error\":{\"name\":\"JsonError\",\"message\":"
                        + "\"trailing comma at line 1 column 4\"}}", respond("[1,]"));
        assertEquals("{\"error\":{\"name\":\"JsonError\",\"message\":"
                        + "\"expected `,` or `]` at line 1 column 4\"}}", respond("[1 2]"));
        assertEquals("{\"error\":{\"name\":\"JsonError\",\"message\":"
                        + "\"expected ident at line 1 column 9\"}}", respond("{\"a\":tru}"));
        assertEquals("{\"error\":{\"name\":\"JsonError\",\"message\":"
                        + "\"trailing characters at line 1 column 9\"}}", respond("{\"a\":1} x"));
        assertEquals("{\"error\":{\"name\":\"JsonError\",\"message\":"
                        + "\"invalid number at line 1 column 7\"}}", respond("{\"a\":01}"));
        assertEquals("{\"error\":{\"name\":\"JsonError\",\"message\":"
                        + "\"control character (\\\\u0000-\\\\u001F) found while parsing a string"
                        + " at line 1 column 7\"}}", respond("{\"a\":\"\u0001\"}"));
        assertEquals("{\"error\":{\"name\":\"JsonError\",\"message\":"
                        + "\"unexpected end of hex escape at line 1 column 13\"}}",
                respond("{\"a\":\"\\ud800\"}"));
        assertEquals("{\"error\":{\"name\":\"JsonError\",\"message\":"
                        + "\"invalid escape at line 1 column 8\"}}", respond("{\"a\":\"\\x\"}"));
        assertEquals("{\"error\":{\"name\":\"JsonError\",\"message\":"
                        + "\"EOF while parsing a string at line 1 column 8\"}}",
                respond("{\"a\":\"xy"));
    }

    @Test
    void requestErrors() {
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"a request must be a JSON object\"}}", respond("[]"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"unknown op: null\"}}", respond("{}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"unknown op: \\\"nope\\\"\"}}", respond("{\"op\":\"nope\"}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"html must be a string\"}}",
                respond("{\"op\":\"from_read\",\"width\":5}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"width must be a non-negative integer\"}}",
                respond("{\"op\":\"from_read\",\"html\":\"x\",\"width\":-1}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"html_bytes must be an array of integers from 0 to 255\"}}",
                respond("{\"op\":\"from_read\",\"html_bytes\":[256],\"width\":5}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"colour_map must be \\\"test\\\" or \\\"terminal\\\"\"}}",
                respond("{\"op\":\"from_read_coloured\",\"html\":\"x\",\"width\":5}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"coloured output needs the \\\"rich\\\" config\"}}",
                respond("{\"op\":\"config\",\"config\":\"plain\",\"call\":\"coloured\","
                        + "\"html\":\"x\",\"width\":5}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"steps must be an array\"}}",
                respond("{\"op\":\"config\",\"config\":\"plain\",\"steps\":{},"
                        + "\"call\":\"string_from_read\",\"html\":\"x\",\"width\":5}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"a step must be an array starting with a method name\"}}",
                respond("{\"op\":\"config\",\"config\":\"plain\",\"steps\":[\"x\"],"
                        + "\"call\":\"string_from_read\",\"html\":\"x\",\"width\":5}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"unknown step: \\\"nope\\\"\"}}",
                respond("{\"op\":\"config\",\"config\":\"plain\",\"steps\":[[\"nope\"]],"
                        + "\"call\":\"string_from_read\",\"html\":\"x\",\"width\":5}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"raw_mode takes a boolean\"}}",
                respond("{\"op\":\"config\",\"config\":\"plain\",\"steps\":[[\"raw_mode\",1]],"
                        + "\"call\":\"string_from_read\",\"html\":\"x\",\"width\":5}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"add_css takes a string\"}}",
                respond("{\"op\":\"config\",\"config\":\"plain\",\"steps\":[[\"add_css\"]],"
                        + "\"call\":\"string_from_read\",\"html\":\"x\",\"width\":5}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"max_wrap_width must be a non-negative integer\"}}",
                respond("{\"op\":\"config\",\"config\":\"plain\","
                        + "\"steps\":[[\"max_wrap_width\",-1]],"
                        + "\"call\":\"string_from_read\",\"html\":\"x\",\"width\":5}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"empty_img_mode takes \\\"IgnoreEmpty\\\", \\\"ShowAlways\\\","
                        + " \\\"Filename\\\" or {\\\"Replace\\\":S}\"}}",
                respond("{\"op\":\"config\",\"config\":\"plain\","
                        + "\"steps\":[[\"empty_img_mode\",\"nope\"]],"
                        + "\"call\":\"string_from_read\",\"html\":\"x\",\"width\":5}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"config must be \\\"plain\\\", \\\"plain_no_decorate\\\","
                        + " \\\"rich\\\" or \\\"trivial\\\"\"}}",
                respond("{\"op\":\"config\",\"config\":\"nope\"}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"output must be \\\"string\\\", \\\"lines\\\" or \\\"coloured\\\"\"}}",
                respond("{\"op\":\"parse\",\"config\":\"plain\",\"html\":\"x\",\"width\":5}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"args must be an array of strings\"}}", respond("{\"op\":\"cli\"}"));
        assertEquals("{\"error\":{\"name\":\"RequestError\",\"message\":"
                        + "\"the cli op reads and writes no files\"}}",
                respond("{\"op\":\"cli\",\"args\":[\"file.html\"]}"));
    }

    @Test
    void libraryErrors() {
        assertEquals("{\"error\":{\"name\":\"TooNarrow\",\"message\":"
                        + "\"Output width not wide enough.\"}}",
                respond("{\"op\":\"from_read\",\"html\":\"x\",\"width\":0}"));
    }

    @Test
    void panicsAreReported() {
        String response = respond("{\"op\":\"cli\",\"args\":[\"-w\",\"0\"],"
                + "\"stdin\":\"<p>hi</p>\"}");
        assertEquals("{\"error\":{\"name\":\"Panic\",\"message\":"
                + "\"called `Result::unwrap()` on an `Err` value: TooNarrow\"}}", response);
    }

    @Test
    void emptyLinesAreSkipped() {
        assertEquals(List.of("{\"text\":\"a\\n\"}", "{\"text\":\"b\\n\"}"),
                Requests.respond("{\"op\":\"from_read\",\"html\":\"a\",\"width\":5}", "",
                        "{\"op\":\"from_read\",\"html\":\"b\",\"width\":5}"));
    }

    @Test
    void successIsReported() {
        assertTrue(Requests.allSucceeded("{\"op\":\"from_read\",\"html\":\"a\",\"width\":5}"));
        assertTrue(!Requests.allSucceeded("{}"));
    }
}
