package org.html2text;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;

import org.html2text.cli.CliProgram;
import org.html2text.cli.ColourMaps;
import org.html2text.render.PlainDecorator;
import org.html2text.render.RichAnnotation;
import org.html2text.render.RichDecorator;
import org.html2text.render.TaggedLine;
import org.html2text.render.TaggedLineElement;
import org.html2text.render.TaggedString;
import org.html2text.render.TrivialDecorator;
import org.html2text.render.Unit;
import org.html2text.util.Json;
import org.html2text.util.Json.Value;

/**
 * The html2text command: it reads one JSON request per line on standard input
 * and writes one JSON response per line on standard output.
 */
public final class Main {
    private static final String USAGE =
            "usage: html2text < requests.jsonl\n"
            + "\n"
            + "Reads one JSON request per line on standard input and writes one JSON"
            + " response per line.\n"
            + "Requests: {\"op\":\"from_read\",...},"
            + " {\"op\":\"from_read_with_decorator\",...},"
            + " {\"op\":\"from_read_rich\",...},\n"
            + "          {\"op\":\"from_read_coloured\",...}, {\"op\":\"config\",...},"
            + " {\"op\":\"parse\",...},\n"
            + "          {\"op\":\"parsed_style\",...}, {\"op\":\"cli\",...}\n";

    private Main() {
    }

    /** A request which does not follow the protocol. */
    private static final class RequestException extends Exception {
        RequestException(String message) {
            super(message, null, false, false);
        }
    }

    /** The colour map a request chooses by name. */
    private enum ColourMapName {
        /** The colour map of the library's tests. */
        TEST,
        /** The colour map of the command line program. */
        TERMINAL
    }

    /** Read all of standard input, decoded as UTF-8. */
    private static String readInput() {
        ByteArrayOutputStream raw = new ByteArrayOutputStream();
        try (InputStream in = System.in) {
            byte[] buf = new byte[8192];
            int n;
            while ((n = in.read(buf)) >= 0) {
                raw.write(buf, 0, n);
            }
        } catch (IOException e) {
            return null;
        }
        return decodeUtf8(raw.toByteArray());
    }

    /** Decode bytes as UTF-8, with U+FFFD for each ill-formed sequence. */
    private static String decodeUtf8(byte[] bytes) {
        // A String from the standard UTF-8 decoder replaces each malformed
        // sequence with the replacement character, as from_utf8_lossy does.
        return new String(bytes, StandardCharsets.UTF_8);
    }

    /** The colour map a request asks for. */
    private static ColourMapName colourMap(Map<String, Value> req) throws RequestException {
        Value value = req.get("colour_map");
        String name = value == null ? null : value.asString();
        if ("test".equals(name)) {
            return ColourMapName.TEST;
        }
        if ("terminal".equals(name)) {
            return ColourMapName.TERMINAL;
        }
        throw new RequestException("colour_map must be \"test\" or \"terminal\"");
    }

    /** Apply a colour map to a span of text and its annotations. */
    private static String applyColourMap(ColourMapName map, List<RichAnnotation> annotations,
            String s) {
        return switch (map) {
            case TEST -> ColourMaps.testColourMap(annotations, s);
            case TERMINAL -> ColourMaps.defaultColourMap(annotations, s, true, false);
        };
    }

    /** How an annotation appears in the lines of a response. */
    private static Value annotationJson(RichAnnotation ann) {
        if (ann instanceof RichAnnotation.Link link) {
            return object("Link", link.url());
        }
        if (ann instanceof RichAnnotation.Image image) {
            return object("Image", image.src());
        }
        if (ann instanceof RichAnnotation.Preformat preformat) {
            return object("Preformat", Value.of(preformat.continuation()));
        }
        if (ann instanceof RichAnnotation.Colour c) {
            return object("Colour", Value.of(c.colour().toString()));
        }
        if (ann instanceof RichAnnotation.BgColour c) {
            return object("BgColour", Value.of(c.colour().toString()));
        }
        if (ann instanceof RichAnnotation.Default) {
            return Value.of("Default");
        }
        if (ann instanceof RichAnnotation.Emphasis) {
            return Value.of("Emphasis");
        }
        if (ann instanceof RichAnnotation.Strong) {
            return Value.of("Strong");
        }
        if (ann instanceof RichAnnotation.Strikeout) {
            return Value.of("Strikeout");
        }
        if (ann instanceof RichAnnotation.Code) {
            return Value.of("Code");
        }
        return Value.of("Unknown");
    }

    /** A one-member object with a string value. */
    private static Value object(String name, String value) {
        return new Json.ObjectBuilder().put(name, value).build();
    }

    /** A one-member object. */
    private static Value object(String name, Value value) {
        return new Json.ObjectBuilder().put(name, value).build();
    }

    /** The response for some rendered lines with rich annotations. */
    private static Value linesResponse(List<TaggedLine<List<RichAnnotation>>> lines) {
        return linesResponseRich(lines, Main::annotationJson);
    }

    /** The response for some rendered lines with plain annotations. */
    private static Value linesResponsePlain(List<TaggedLine<List<Unit>>> lines) {
        return linesResponseRich(lines, ann -> Value.nullValue());
    }

    /** Build the lines member of a response, mapping each annotation. */
    private static <A> Value linesResponseRich(List<TaggedLine<List<A>>> lines,
            java.util.function.Function<A, Value> toJson) {
        List<Value> out = new ArrayList<>();
        for (TaggedLine<List<A>> line : lines) {
            List<Value> elements = new ArrayList<>();
            for (TaggedLineElement<List<A>> element : line.elements()) {
                if (element instanceof TaggedLineElement.Str<List<A>> ts) {
                    List<Value> tag = new ArrayList<>();
                    for (A ann : ts.tagged().tag()) {
                        tag.add(toJson.apply(ann));
                    }
                    Json.ObjectBuilder builder = new Json.ObjectBuilder();
                    builder.put("text", ts.tagged().s());
                    builder.put("tag", Value.of(tag));
                    elements.add(builder.build());
                } else if (element instanceof TaggedLineElement.FragmentStart<List<A>> frag) {
                    elements.add(object("fragment", frag.name()));
                } else {
                    throw new IllegalStateException(element.getClass().getName());
                }
            }
            out.add(Value.of(elements));
        }
        return new Json.ObjectBuilder().put("lines", Value.of(out)).build();
    }

    /** The response for some rendered text. */
    private static Value textResponse(String s) {
        return new Json.ObjectBuilder().put("text", s).build();
    }

    /** The error response for a failure. */
    private static Value errorResponse(String name, String message) {
        Json.ObjectBuilder error = new Json.ObjectBuilder();
        error.put("name", name);
        error.put("message", message);
        return new Json.ObjectBuilder().put("error", error.build()).build();
    }

    /** The bytes of a document member: NAME_bytes when present, else NAME. */
    private static byte[] inputBytes(Map<String, Value> req, String name, boolean optional)
            throws RequestException {
        String bytesName = name + "_bytes";
        Value bytes = req.get(bytesName);
        if (bytes != null) {
            String message = bytesName + " must be an array of integers from 0 to 255";
            List<Value> items = bytes.asArray();
            if (items == null) {
                throw new RequestException(message);
            }
            byte[] out = new byte[items.size()];
            for (int i = 0; i < items.size(); i++) {
                Long b = items.get(i).asU64();
                if (b == null || b > 255) {
                    throw new RequestException(message);
                }
                out[i] = (byte) (int) (long) b;
            }
            return out;
        }
        Value value = req.get(name);
        if (value != null && value.asString() != null) {
            return value.asString().getBytes(StandardCharsets.UTF_8);
        }
        if (value == null && optional) {
            return new byte[0];
        }
        throw new RequestException(name + " must be a string");
    }

    /** The HTML of a request, as bytes; the library decodes them itself. */
    private static byte[] html(Map<String, Value> req) throws RequestException {
        return inputBytes(req, "html", false);
    }

    /** A non-negative integer member of a request. */
    private static int uint(Value value, String what) throws RequestException {
        Long n = value == null ? null : value.asU64();
        if (n == null) {
            throw new RequestException(what + " must be a non-negative integer");
        }
        return Html2Text.renderWidth(n);
    }

    /** The width member of a request, as a render width. */
    private static int width(Map<String, Value> req) throws RequestException {
        return uint(req.get("width"), "width");
    }

    /** A builder step applied to a configuration. */
    private static <A> Config<A> applyStep(Config<A> conf, Value step) throws RequestException {
        List<Value> items = step.asArray();
        if (items == null || items.isEmpty() || items.get(0).asString() == null) {
            throw new RequestException("a step must be an array starting with a method name");
        }
        String name = items.get(0).asString();
        Value arg = items.size() > 1 ? items.get(1) : null;
        switch (name) {
            case "add_css":
                return conf.addCss(stringArg(arg, name));
            case "add_agent_css":
                return conf.addAgentCss(stringArg(arg, name));
            case "use_doc_css":
                return conf.useDocCss();
            case "pad_block_width":
                return conf.padBlockWidth();
            case "allow_width_overflow":
                return conf.allowWidthOverflow();
            case "no_table_borders":
                return conf.noTableBorders();
            case "fence_tables":
                return conf.fenceTables();
            case "no_link_wrapping":
                return conf.noLinkWrapping();
            case "do_decorate":
                return conf.doDecorate();
            case "max_wrap_width":
                return conf.maxWrapWidth(uint(arg, "max_wrap_width"));
            case "min_wrap_width":
                return conf.minWrapWidth(uint(arg, "min_wrap_width"));
            case "raw_mode":
                return conf.rawMode(booleanArg(arg, name));
            case "unicode_strikeout":
                return conf.unicodeStrikeout(booleanArg(arg, name));
            case "link_footnotes":
                return conf.linkFootnotes(booleanArg(arg, name));
            case "empty_img_mode":
                return conf.emptyImgMode(imgModeArg(arg));
            default:
                throw new RequestException("unknown step: " + Value.of(name));
        }
    }

    /** The string argument of a step. */
    private static String stringArg(Value arg, String name) throws RequestException {
        if (arg == null || arg.asString() == null) {
            throw new RequestException(name + " takes a string");
        }
        return arg.asString();
    }

    /** The boolean argument of a step. */
    private static boolean booleanArg(Value arg, String name) throws RequestException {
        if (arg == null || arg.asBool() == null) {
            throw new RequestException(name + " takes a boolean");
        }
        return arg.asBool();
    }

    /** The image mode argument of a step. */
    private static ImageRenderMode imgModeArg(Value arg) throws RequestException {
        if (arg != null && arg.asString() != null) {
            switch (arg.asString()) {
                case "IgnoreEmpty":
                    return new ImageRenderMode.IgnoreEmpty();
                case "ShowAlways":
                    return new ImageRenderMode.ShowAlways();
                case "Filename":
                    return new ImageRenderMode.Filename();
                default:
                    break;
            }
        }
        Map<String, Value> obj = arg == null ? null : arg.asObject();
        if (obj != null && obj.size() == 1 && obj.get("Replace") != null
                && obj.get("Replace").asString() != null) {
            return new ImageRenderMode.Replace(obj.get("Replace").asString());
        }
        throw new RequestException(
                "empty_img_mode takes \"IgnoreEmpty\", \"ShowAlways\", \"Filename\""
                        + " or {\"Replace\":S}");
    }

    /** Apply all the steps of a request to a configuration. */
    private static <A> Config<A> buildConfig(Config<A> conf, Map<String, Value> req)
            throws RequestException {
        Value steps = req.get("steps");
        if (steps == null) {
            return conf;
        }
        List<Value> items = steps.asArray();
        if (items == null) {
            throw new RequestException("steps must be an array");
        }
        for (Value step : items) {
            conf = applyStep(conf, step);
        }
        return conf;
    }

    /** The call of a config request, or the output of a parse request. */
    private enum Call {
        /** Render to a string. */
        STRING_FROM_READ,
        /** Render to annotated lines. */
        LINES_FROM_READ,
        /** Render with a colour map. */
        COLOURED,
        /** Render an existing tree to a string. */
        RENDER_TO_STRING,
        /** Render an existing tree to lines. */
        RENDER_TO_LINES,
        /** Render an existing tree with a colour map. */
        RENDER_COLOURED
    }

    /** Everything a request needs once its configuration is built. */
    private record Job(Call call, ColourMapName map, byte[] html, int width) {
    }

    /** Read the members of a config or parse request, in order. */
    private static Job readJob(Map<String, Value> req, Call call, boolean rich)
            throws RequestException {
        ColourMapName map = null;
        if (call == Call.COLOURED || call == Call.RENDER_COLOURED) {
            if (!rich) {
                throw new RequestException("coloured output needs the \"rich\" config");
            }
            map = colourMap(req);
        }
        byte[] html = html(req);
        int width = width(req);
        return new Job(call, map, html, width);
    }

    /** The HTML of a job, as a string. */
    private static String htmlString(Job job) {
        return new String(job.html(), StandardCharsets.UTF_8);
    }

    private static final String CONFIG_NAMES =
            "config must be \"plain\", \"plain_no_decorate\", \"rich\" or \"trivial\"";

    /** Make the configuration a request asks for, with its steps applied. */
    private static Object makeConfig(Map<String, Value> req) throws RequestException {
        Value value = req.get("config");
        String name = value == null ? null : value.asString();
        if (name == null) {
            throw new RequestException(CONFIG_NAMES);
        }
        switch (name) {
            case "plain":
                return buildConfig(Config.plain(), req);
            case "plain_no_decorate":
                return buildConfig(Config.plainNoDecorate(), req);
            case "rich":
                return buildConfig(Config.rich(), req);
            case "trivial":
                return buildConfig(Config.withDecorator(new TrivialDecorator()), req);
            default:
                throw new RequestException(CONFIG_NAMES);
        }
    }

    /** The call member of a config request. */
    private static final String CALL_NAMES =
            "call must be \"string_from_read\", \"lines_from_read\", \"coloured\","
                    + " \"render_to_string\", \"render_to_lines\" or \"render_coloured\"";

    /** Read the call member of a config request. */
    private static Call readCall(Map<String, Value> req) throws RequestException {
        Value value = req.get("call");
        String name = value == null ? null : value.asString();
        if (name != null) {
            switch (name) {
                case "string_from_read":
                    return Call.STRING_FROM_READ;
                case "lines_from_read":
                    return Call.LINES_FROM_READ;
                case "coloured":
                    return Call.COLOURED;
                case "render_to_string":
                    return Call.RENDER_TO_STRING;
                case "render_to_lines":
                    return Call.RENDER_TO_LINES;
                case "render_coloured":
                    return Call.RENDER_COLOURED;
                default:
                    break;
            }
        }
        throw new RequestException(CALL_NAMES);
    }

    /** Read the output member of a parse request. */
    private static Call readOutput(Map<String, Value> req) throws RequestException {
        Value value = req.get("output");
        String name = value == null ? null : value.asString();
        if (name != null) {
            switch (name) {
                case "string":
                    return Call.RENDER_TO_STRING;
                case "lines":
                    return Call.RENDER_TO_LINES;
                case "coloured":
                    return Call.RENDER_COLOURED;
                default:
                    break;
            }
        }
        throw new RequestException("output must be \"string\", \"lines\" or \"coloured\"");
    }

    /** The render tree of a job: the one given, or the configuration's own. */
    private static RenderTree jobTree(Config<?> conf, Job job, RenderTree tree)
            throws HtmlError {
        if (tree != null) {
            return tree;
        }
        return conf.domToRenderTree(conf.parseHtml(htmlString(job)));
    }

    /** Apply the configuration to the job, or to the given tree. */
    @SuppressWarnings("unchecked")
    private static Value finish(Object confObj, boolean rich, Call call, Job job,
            RenderTree tree) throws HtmlError {
        if (rich) {
            Config<RichAnnotation> conf = (Config<RichAnnotation>) confObj;
            ColourMapName map = job.map() == null ? ColourMapName.TEST : job.map();
            switch (call) {
                case STRING_FROM_READ:
                    return textResponse(conf.stringFromRead(htmlString(job), job.width()));
                case LINES_FROM_READ:
                    return linesResponseRich(conf.linesFromRead(htmlString(job), job.width()),
                            Main::annotationJson);
                case COLOURED:
                    return textResponse(Html2Text.coloured(conf, htmlString(job), job.width(),
                            (anns, s) -> applyColourMap(map, anns, s)));
                case RENDER_TO_STRING:
                    return textResponse(conf.renderToString(jobTree(conf, job, tree),
                            job.width()));
                case RENDER_TO_LINES:
                    return linesResponseRich(conf.renderToLines(jobTree(conf, job, tree),
                            job.width()), Main::annotationJson);
                case RENDER_COLOURED:
                    return textResponse(Html2Text.renderColoured(conf, jobTree(conf, job, tree),
                            job.width(), (anns, s) -> applyColourMap(map, anns, s)));
                default:
                    throw new IllegalStateException(call.name());
            }
        }
        Config<Unit> conf = (Config<Unit>) confObj;
        switch (call) {
            case STRING_FROM_READ:
                return textResponse(conf.stringFromRead(htmlString(job), job.width()));
            case LINES_FROM_READ:
                return linesResponsePlain(conf.linesFromRead(htmlString(job), job.width()));
            case RENDER_TO_STRING:
                return textResponse(conf.renderToString(jobTree(conf, job, tree),
                        job.width()));
            case RENDER_TO_LINES:
                return linesResponsePlain(conf.renderToLines(jobTree(conf, job, tree),
                        job.width()));
            default:
                throw new IllegalStateException(call.name());
        }
    }

    /** The config op. */
    private static Value opConfig(Map<String, Value> req) throws RequestException, HtmlError {
        Object confObj = makeConfig(req);
        boolean isRich = "rich".equals(req.get("config").asString());
        Call call = readCall(req);
        Job job = readJob(req, call, isRich);
        return finish(confObj, isRich, call, job, null);
    }

    /** The parse op. */
    private static Value opParse(Map<String, Value> req) throws RequestException, HtmlError {
        Object confObj = makeConfig(req);
        boolean isRich = "rich".equals(req.get("config").asString());
        Call call = readOutput(req);
        Job job = readJob(req, call, isRich);
        RenderTree tree = Html2Text.parse(htmlString(job));
        return finish(confObj, isRich, call, job, tree);
    }

    /** The from_read_with_decorator op. */
    private static Value opFromReadWithDecorator(Map<String, Value> req)
            throws RequestException, HtmlError {
        Value value = req.get("decorator");
        String name = value == null ? null : value.asString();
        byte[] h = html(req);
        int w = width(req);
        String html = new String(h, StandardCharsets.UTF_8);
        switch (name == null ? "" : name) {
            case "plain":
                return textResponse(Html2Text.fromReadWithDecorator(html, w,
                        new PlainDecorator()));
            case "trivial":
                return textResponse(Html2Text.fromReadWithDecorator(html, w,
                        new TrivialDecorator()));
            case "rich":
                return textResponse(Html2Text.fromReadWithDecorator(html, w,
                        new RichDecorator()));
            default:
                throw new RequestException(
                        "decorator must be \"plain\", \"trivial\" or \"rich\"");
        }
    }

    /** The cli op. */
    private static Value opCli(Map<String, Value> req) throws RequestException {
        String message = "args must be an array of strings";
        Value value = req.get("args");
        List<Value> items = value == null ? null : value.asArray();
        if (items == null) {
            throw new RequestException(message);
        }
        List<String> args = new ArrayList<>();
        args.add("html2text");
        for (Value item : items) {
            String s = item.asString();
            if (s == null) {
                throw new RequestException(message);
            }
            args.add(s);
        }
        byte[] input = inputBytes(req, "stdin", true);
        CliProgram.Result result;
        try {
            result = CliProgram.run(args, new String(input, StandardCharsets.UTF_8));
        } catch (CliProgram.UsesFilesError e) {
            throw new RequestException("the cli op reads and writes no files");
        }
        Json.ObjectBuilder out = new Json.ObjectBuilder();
        out.put("status", result.status());
        out.put("stdout", result.stdout());
        out.put("stderr", result.stderr());
        return out.build();
    }

    /** Handle one request. */
    private static Value handle(Json.Value value) throws RequestException, HtmlError {
        Map<String, Value> req = value.asObject();
        if (req == null) {
            throw new RequestException("a request must be a JSON object");
        }
        Value opValue = req.get("op");
        String op = opValue == null ? null : opValue.asString();
        if (op == null) {
            throw new RequestException("unknown op: " + opValue);
        }
        switch (op) {
            case "from_read": {
                byte[] h = html(req);
                int w = width(req);
                return textResponse(Html2Text.fromRead(new String(h, StandardCharsets.UTF_8), w));
            }
            case "from_read_with_decorator":
                return opFromReadWithDecorator(req);
            case "from_read_rich": {
                byte[] h = html(req);
                int w = width(req);
                return linesResponse(Html2Text.fromReadRich(new String(h,
                        StandardCharsets.UTF_8), w));
            }
            case "from_read_coloured": {
                ColourMapName map = colourMap(req);
                byte[] h = html(req);
                int w = width(req);
                String text = Html2Text.fromReadColoured(new String(h, StandardCharsets.UTF_8),
                        w, (anns, s) -> applyColourMap(map, anns, s));
                return textResponse(text);
            }
            case "config":
                return opConfig(req);
            case "parse":
                return opParse(req);
            case "parsed_style": {
                byte[] h = html(req);
                Config<Unit> conf = Config.plain();
                return textResponse(Html2Text.domToParsedStyle(
                        conf.parseHtml(new String(h, StandardCharsets.UTF_8))));
            }
            case "cli":
                return opCli(req);
            default:
                throw new RequestException("unknown op: " + opValue);
        }
    }

    /** The response for one line: either the result or an error. */
    private static Response response(String line) {
        try {
            return new Response(handle(Json.parse(line)), true);
        } catch (Json.JsonException e) {
            return new Response(errorResponse("JsonError", e.serdeMessage()), false);
        } catch (RequestException e) {
            return new Response(errorResponse("RequestError", e.getMessage()), false);
        } catch (HtmlError e) {
            return new Response(errorResponse(e.kind().errorName(), e.getMessage()), false);
        } catch (RustPanic e) {
            return new Response(errorResponse("Panic", e.getMessage()), false);
        } catch (RuntimeException | StackOverflowError e) {
            return new Response(errorResponse("Panic", "Box<dyn Any>"), false);
        }
    }

    /** One response line, and whether the request succeeded. */
    private record Response(Value value, boolean ok) {
    }

    /** Run the command: read the requests, write the responses. */
    static int run(String input) {
        boolean ok = true;
        StringBuilder out = new StringBuilder();
        int start = 0;
        for (int i = 0; i <= input.length(); i++) {
            if (i == input.length() || input.charAt(i) == '\n') {
                String line = input.substring(start, i);
                start = i + 1;
                if (line.isEmpty()) {
                    continue;
                }
                Response response = response(line);
                ok &= response.ok();
                out.append(Json.write(response.value())).append('\n');
            }
        }
        System.out.print(out);
        return ok ? 0 : 1;
    }

    /** The entry point of the command. */
    public static void main(String[] args) {
        if (args.length > 0) {
            System.err.print(USAGE);
            System.exit(2);
        }
        String input = readInput();
        if (input == null) {
            System.exit(1);
        }
        System.exit(run(input));
    }
}
