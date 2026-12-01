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
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.OptionalLong;

import html2text.Colour;
import html2text.Html2Text;
import html2text.Html2TextException;
import html2text.Panic;
import html2text.RenderTree;
import html2text.cli.Cli;
import html2text.config.Config;
import html2text.config.ImageRenderMode;
import html2text.dom.Dom;
import html2text.dom.DomNode;
import html2text.render.Annotation;
import html2text.render.ColourMap;
import html2text.render.PlainDecorator;
import html2text.render.RichAnnotation;
import html2text.render.RichDecorator;
import html2text.render.TaggedLine;
import html2text.render.TaggedLineElement;
import html2text.render.TaggedString;
import html2text.render.TrivialDecorator;

/**
 * The requests of the command and the responses to them.
 *
 * <p>A request is a JSON object whose members are read in the order listed for its op; the first
 * problem met is the error of the request.  Every request is answered with one response object:
 * the result of the call, or the error.
 */
final class Requests {

    private Requests() {
    }

    /**
     * Answers one request.
     *
     * @param line the request, a JSON value
     * @return the response and whether the request succeeded
     */
    static Outcome respondTo(String line) {
        try {
            return new Outcome(handle(line), true);
        } catch (Failure failure) {
            return error(failure.name, failure.getMessage());
        } catch (Html2TextException e) {
            return error(e.kind().variantName(), e.kind().message());
        } catch (JsonParser.JsonException e) {
            return error("JsonError", e.getMessage());
        } catch (Cli.FileArgument e) {
            return error("RequestError", "the cli op reads and writes no files");
        } catch (Panic panic) {
            return error("Panic", panic.getMessage());
        } catch (RuntimeException | StackOverflowError | OutOfMemoryError e) {
            // The library panics where an invariant does not hold; anything else which goes
            // wrong is reported in the same way rather than ending the run.
            return error("Panic", String.valueOf(e));
        }
    }

    /**
     * Answers each of the given requests.
     *
     * @param lines the requests; empty lines are skipped
     * @return the response to each request
     */
    static java.util.List<String> respond(String... lines) {
        java.util.List<String> result = new ArrayList<>();
        for (String line : lines) {
            if (!line.isEmpty()) {
                result.add(respondTo(line).value().toJson());
            }
        }
        return result;
    }

    /**
     * Returns whether every one of the given requests succeeds.
     *
     * @param lines the requests
     * @return true if no request is answered with an error
     */
    static boolean allSucceeded(String... lines) {
        for (String line : lines) {
            if (!line.isEmpty() && !respondTo(line).success()) {
                return false;
            }
        }
        return true;
    }

    /** Why a request failed. */
    private static final class Failure extends Exception {
        private static final long serialVersionUID = 1L;
        private final String name;

        Failure(String name, String message) {
            super(message, null, false, false);
            this.name = name;
        }
    }

    private static Failure requestError(String message) {
        return new Failure("RequestError", message);
    }

    private static Outcome error(String name, String message) {
        return new Outcome(Json.object("error",
                Json.object("name", Json.of(name), "message", Json.of(message))), false);
    }

    private static Json handle(String line)
            throws Failure, Html2TextException, JsonParser.JsonException, Cli.FileArgument {
        Json value = JsonParser.parse(line);
        Map<String, Json> request = value.asObject();
        if (request == null) {
            throw requestError("a request must be a JSON object");
        }
        Json op = request.getOrDefault("op", Json.Null.INSTANCE);
        String name = op.asString();
        if (name == null) {
            throw requestError("unknown op: " + op.toJson());
        }
        switch (name) {
            case "from_read": {
                byte[] html = html(request);
                long width = width(request);
                return text(Html2Text.fromRead(html, width));
            }
            case "from_read_with_decorator":
                return opFromReadWithDecorator(request);
            case "from_read_rich": {
                byte[] html = html(request);
                long width = width(request);
                return lines(Html2Text.fromReadRich(html, width));
            }
            case "from_read_coloured": {
                ColourMap map = colourMap(request);
                byte[] html = html(request);
                long width = width(request);
                return text(Html2Text.fromReadColoured(html, width, map));
            }
            case "config":
                return opConfig(request);
            case "parse":
                return opParse(request);
            case "parsed_style": {
                byte[] html = html(request);
                DomNode document = Config.plain().parseHtml(html);
                return text(Html2Text.domToParsedStyle(document));
            }
            case "cli":
                return opCli(request);
            default:
                throw requestError("unknown op: " + op.toJson());
        }
    }

    // ------------------------------------------------------------- the inputs

    /** The bytes of a document member: the bytes member when present, else the string member. */
    private static byte[] inputBytes(Map<String, Json> request, String name, boolean optional)
            throws Failure {
        String bytesName = name + "_bytes";
        Json bytes = request.get(bytesName);
        if (bytes != null) {
            String message = bytesName + " must be an array of integers from 0 to 255";
            List<Json> items = bytes.asArray();
            if (items == null) {
                throw requestError(message);
            }
            byte[] result = new byte[items.size()];
            for (int i = 0; i < items.size(); i++) {
                OptionalLong item = items.get(i).asU64();
                if (item.isEmpty() || Long.compareUnsigned(item.getAsLong(), 255) > 0) {
                    throw requestError(message);
                }
                result[i] = (byte) item.getAsLong();
            }
            return result;
        }
        Json value = request.get(name);
        if (value != null && value.isString()) {
            return value.asString().getBytes(StandardCharsets.UTF_8);
        }
        if (value == null && optional) {
            return new byte[0];
        }
        throw requestError(name + " must be a string");
    }

    private static byte[] html(Map<String, Json> request) throws Failure {
        return inputBytes(request, "html", false);
    }

    private static long uint(Json value, String what) throws Failure {
        if (value != null) {
            OptionalLong result = value.asU64();
            if (result.isPresent()) {
                return result.getAsLong();
            }
        }
        throw requestError(what + " must be a non-negative integer");
    }

    private static long width(Map<String, Json> request) throws Failure {
        return uint(request.get("width"), "width");
    }

    // -------------------------------------------------------- the colour maps

    private static ColourMap colourMap(Map<String, Json> request) throws Failure {
        Json value = request.get("colour_map");
        String name = value == null ? null : value.asString();
        if ("test".equals(name)) {
            return Requests::testColourMap;
        }
        if ("terminal".equals(name)) {
            return (annotations, text) -> Cli.defaultColourMap(annotations, text, true, false);
        }
        throw requestError("colour_map must be \"test\" or \"terminal\"");
    }

    /** The colour map of the library's own tests. */
    private static String testColourMap(List<Annotation> annotations, String text) {
        String[] tags = {"", ""};
        String[] bgTags = {"", ""};
        for (Annotation annotation : annotations) {
            if (annotation instanceof RichAnnotation.Fg foreground) {
                Colour colour = foreground.colour();
                if (colour.equals(new Colour(0xFF, 0, 0))) {
                    tags = new String[] {"<R>", "</R>"};
                } else if (colour.equals(new Colour(0xFF, 0xFF, 0xFF))) {
                    tags = new String[] {"<W>", "</W>"};
                } else if (colour.equals(new Colour(0, 0xFF, 0))) {
                    tags = new String[] {"<G>", "</G>"};
                } else if (colour.equals(new Colour(0, 0, 0xFF))) {
                    tags = new String[] {"<B>", "</B>"};
                } else {
                    tags = new String[] {"<?>", "</?>"};
                }
            } else if (annotation instanceof RichAnnotation.Bg background) {
                Colour colour = background.colour();
                if (colour.equals(new Colour(0xFF, 0, 0))) {
                    bgTags = new String[] {"<r>", "</r>"};
                } else if (colour.equals(new Colour(0, 0xFF, 0))) {
                    bgTags = new String[] {"<g>", "</g>"};
                } else {
                    bgTags = new String[] {"<.>", "</.>"};
                }
            }
        }
        return bgTags[0] + tags[0] + text + tags[1] + bgTags[1];
    }

    // ------------------------------------------------------------ the results

    private static Json text(String value) {
        return Json.object("text", Json.of(value));
    }

    private static Json lines(List<TaggedLine<List<Annotation>>> lines) {
        List<Json> out = new ArrayList<>();
        for (TaggedLine<List<Annotation>> line : lines) {
            List<Json> elements = new ArrayList<>();
            for (TaggedLineElement<List<Annotation>> element : line.elements()) {
                if (element instanceof TaggedLineElement.Str<List<Annotation>> str) {
                    TaggedString<List<Annotation>> taggedString = str.value();
                    List<Json> tag = new ArrayList<>();
                    for (Annotation annotation : taggedString.tag()) {
                        tag.add(annotationJson(annotation));
                    }
                    elements.add(Json.object("text", Json.of(taggedString.text()),
                            "tag", Json.array(tag)));
                } else {
                    TaggedLineElement.FragmentStart<List<Annotation>> fragment =
                            (TaggedLineElement.FragmentStart<List<Annotation>>) element;
                    elements.add(Json.object("fragment", Json.of(fragment.name())));
                }
            }
            out.add(Json.array(elements));
        }
        return Json.object("lines", Json.array(out));
    }

    private static Json annotationJson(Annotation annotation) {
        if (annotation instanceof RichAnnotation.Default) {
            return Json.of("Default");
        }
        if (annotation instanceof RichAnnotation.Link link) {
            return Json.object("Link", Json.of(link.url()));
        }
        if (annotation instanceof RichAnnotation.Image image) {
            return Json.object("Image", Json.of(image.src()));
        }
        if (annotation instanceof RichAnnotation.Emphasis) {
            return Json.of("Emphasis");
        }
        if (annotation instanceof RichAnnotation.Strong) {
            return Json.of("Strong");
        }
        if (annotation instanceof RichAnnotation.Strikeout) {
            return Json.of("Strikeout");
        }
        if (annotation instanceof RichAnnotation.Code) {
            return Json.of("Code");
        }
        if (annotation instanceof RichAnnotation.Preformat preformat) {
            return Json.object("Preformat", new Json.Bool(preformat.continuation()));
        }
        if (annotation instanceof RichAnnotation.Fg colour) {
            return Json.object("Colour", Json.of(colour.colour().toString()));
        }
        if (annotation instanceof RichAnnotation.Bg colour) {
            return Json.object("BgColour", Json.of(colour.colour().toString()));
        }
        // The annotation of the plain and trivial decorators.
        return Json.Null.INSTANCE;
    }

    // --------------------------------------------------------------- the ops

    private static Json opFromReadWithDecorator(Map<String, Json> request)
            throws Failure, Html2TextException {
        Json value = request.get("decorator");
        String decorator = value == null ? null : value.asString();
        if ("plain".equals(decorator)) {
            byte[] html = html(request);
            long width = width(request);
            return text(Html2Text.fromReadWithDecorator(html, width, new PlainDecorator()));
        }
        if ("trivial".equals(decorator)) {
            byte[] html = html(request);
            long width = width(request);
            return text(Html2Text.fromReadWithDecorator(html, width, new TrivialDecorator()));
        }
        if ("rich".equals(decorator)) {
            byte[] html = html(request);
            long width = width(request);
            return text(Html2Text.fromReadWithDecorator(html, width, new RichDecorator()));
        }
        throw requestError("decorator must be \"plain\", \"trivial\" or \"rich\"");
    }

    /** The call of the config op, or the rendering of the parse op. */
    private enum Call {
        STRING_FROM_READ,
        LINES_FROM_READ,
        COLOURED,
        RENDER_TO_STRING,
        RENDER_TO_LINES,
        RENDER_COLOURED,
    }

    /** What a config or parse request needs once its configuration is built. */
    private record Job(Call call, ColourMap map, byte[] html, long width) {
    }

    private static final String CONFIG_NAMES =
            "config must be \"plain\", \"plain_no_decorate\", \"rich\" or \"trivial\"";

    private static Job readJob(Map<String, Json> request, Call call, boolean rich)
            throws Failure {
        ColourMap map = null;
        if (call == Call.COLOURED || call == Call.RENDER_COLOURED) {
            if (!rich) {
                throw requestError("coloured output needs the \"rich\" config");
            }
            map = colourMap(request);
        }
        byte[] html = html(request);
        long width = width(request);
        return new Job(call, map, html, width);
    }

    private static Config buildConfig(Config config, Map<String, Json> request)
            throws Failure, Html2TextException {
        Json steps = request.get("steps");
        if (steps == null) {
            return config;
        }
        List<Json> items = steps.asArray();
        if (items == null) {
            throw requestError("steps must be an array");
        }
        Config result = config;
        for (Json step : items) {
            result = applyStep(result, step);
        }
        return result;
    }

    private static Config applyStep(Config config, Json step)
            throws Failure, Html2TextException {
        List<Json> items = step.asArray();
        String message = "a step must be an array starting with a method name";
        if (items == null || items.isEmpty()) {
            throw requestError(message);
        }
        String name = items.get(0).asString();
        if (name == null) {
            throw requestError(message);
        }
        Json argument = items.size() > 1 ? items.get(1) : null;
        switch (name) {
            case "add_css":
                return config.addCss(stepString(argument, name));
            case "add_agent_css":
                return config.addAgentCss(stepString(argument, name));
            case "use_doc_css":
                return config.useDocCss();
            case "pad_block_width":
                return config.padBlockWidth();
            case "allow_width_overflow":
                return config.allowWidthOverflow();
            case "no_table_borders":
                return config.noTableBorders();
            case "fence_tables":
                return config.fenceTables();
            case "no_link_wrapping":
                return config.noLinkWrapping();
            case "do_decorate":
                return config.doDecorate();
            case "max_wrap_width":
                return config.maxWrapWidth(uint(argument, "max_wrap_width"));
            case "min_wrap_width":
                return config.minWrapWidth(uint(argument, "min_wrap_width"));
            case "raw_mode":
                return config.rawMode(stepBoolean(argument, name));
            case "unicode_strikeout":
                return config.unicodeStrikeout(stepBoolean(argument, name));
            case "link_footnotes":
                return config.linkFootnotes(stepBoolean(argument, name));
            case "empty_img_mode":
                return config.emptyImgMode(imageMode(argument));
            default:
                throw requestError("unknown step: " + Json.of(name).toJson());
        }
    }

    private static String stepString(Json argument, String what) throws Failure {
        String value = argument == null ? null : argument.asString();
        if (value == null) {
            throw requestError(what + " takes a string");
        }
        return value;
    }

    private static boolean stepBoolean(Json argument, String what) throws Failure {
        Boolean value = argument == null ? null : argument.asBool();
        if (value == null) {
            throw requestError(what + " takes a boolean");
        }
        return value;
    }

    private static ImageRenderMode imageMode(Json argument) throws Failure {
        String name = argument == null ? null : argument.asString();
        if ("IgnoreEmpty".equals(name)) {
            return ImageRenderMode.ignoreEmpty();
        }
        if ("ShowAlways".equals(name)) {
            return ImageRenderMode.showAlways();
        }
        if ("Filename".equals(name)) {
            return ImageRenderMode.filename();
        }
        Map<String, Json> members = argument == null ? null : argument.asObject();
        if (members != null && members.size() == 1) {
            Json replacement = members.get("Replace");
            if (replacement != null && replacement.isString()) {
                return ImageRenderMode.replace(replacement.asString());
            }
        }
        throw requestError(
                "empty_img_mode takes \"IgnoreEmpty\", \"ShowAlways\", \"Filename\" or"
                        + " {\"Replace\":S}");
    }

    private static Json opConfig(Map<String, Json> request)
            throws Failure, Html2TextException {
        Json value = request.get("config");
        String name = value == null ? null : value.asString();
        if (name == null) {
            throw requestError(CONFIG_NAMES);
        }
        Config config = configFor(name);
        boolean rich = name.equals("rich");
        Config built = buildConfig(config, request);
        Json callValue = request.get("call");
        String callName = callValue == null ? null : callValue.asString();
        Call call = switch (callName == null ? "" : callName) {
            case "string_from_read" -> Call.STRING_FROM_READ;
            case "lines_from_read" -> Call.LINES_FROM_READ;
            case "coloured" -> Call.COLOURED;
            case "render_to_string" -> Call.RENDER_TO_STRING;
            case "render_to_lines" -> Call.RENDER_TO_LINES;
            case "render_coloured" -> Call.RENDER_COLOURED;
            default -> null;
        };
        if (call == null) {
            throw requestError("call must be \"string_from_read\", \"lines_from_read\","
                    + " \"coloured\", \"render_to_string\", \"render_to_lines\" or"
                    + " \"render_coloured\"");
        }
        Job job = readJob(request, call, rich);
        return finish(built, job, null);
    }

    private static Json opParse(Map<String, Json> request)
            throws Failure, Html2TextException {
        Json value = request.get("config");
        String name = value == null ? null : value.asString();
        if (name == null) {
            throw requestError(CONFIG_NAMES);
        }
        Config config = configFor(name);
        boolean rich = name.equals("rich");
        Config built = buildConfig(config, request);
        Json outputValue = request.get("output");
        String output = outputValue == null ? null : outputValue.asString();
        Call call = switch (output == null ? "" : output) {
            case "string" -> Call.RENDER_TO_STRING;
            case "lines" -> Call.RENDER_TO_LINES;
            case "coloured" -> Call.RENDER_COLOURED;
            default -> null;
        };
        if (call == null) {
            throw requestError("output must be \"string\", \"lines\" or \"coloured\"");
        }
        Job job = readJob(request, call, rich);
        RenderTree tree = Html2Text.parse(job.html());
        return finish(built, job, tree);
    }

    private static Config configFor(String name) throws Failure {
        return switch (name) {
            case "plain" -> Config.plain();
            case "plain_no_decorate" -> Config.plainNoDecorate();
            case "rich" -> Config.rich();
            case "trivial" -> Config.withDecorator(new TrivialDecorator());
            default -> throw requestError(CONFIG_NAMES);
        };
    }

    private static Json finish(Config config, Job job, RenderTree tree)
            throws Failure, Html2TextException {
        switch (job.call()) {
            case STRING_FROM_READ:
                return text(config.stringFromRead(job.html(), job.width()));
            case LINES_FROM_READ:
                return lines(config.linesFromRead(job.html(), job.width()));
            case RENDER_TO_STRING:
                return text(config.renderToString(jobTree(config, job, tree), job.width()));
            case RENDER_TO_LINES:
                return lines(config.renderToLines(jobTree(config, job, tree), job.width()));
            case COLOURED:
                return text(config.coloured(job.html(), job.width(), job.map()));
            case RENDER_COLOURED:
                return text(config.renderColoured(jobTree(config, job, tree), job.width(),
                        job.map()));
            default:
                throw requestError("coloured output needs the \"rich\" config");
        }
    }

    /** The render tree of a job: the one given (parse op) or the configuration's own. */
    private static RenderTree jobTree(Config config, Job job, RenderTree tree)
            throws Html2TextException {
        if (tree != null) {
            return tree;
        }
        return config.domToRenderTree(config.parseHtml(job.html()));
    }

    private static Json opCli(Map<String, Json> request) throws Failure, Cli.FileArgument {
        String message = "args must be an array of strings";
        Json value = request.get("args");
        List<Json> items = value == null ? null : value.asArray();
        if (items == null) {
            throw requestError(message);
        }
        List<String> args = new ArrayList<>();
        args.add("html2text");
        for (Json item : items) {
            String arg = item.asString();
            if (arg == null) {
                throw requestError(message);
            }
            args.add(arg);
        }
        byte[] input = inputBytes(request, "stdin", true);
        Cli.Outcome outcome = Cli.run(args, input);
        return Json.object("status", Json.of(outcome.status()),
                "stdout", Json.of(outcome.stdout()),
                "stderr", Json.of(outcome.stderr()));
    }
}
