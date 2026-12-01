// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.command;

import java.util.ArrayList;
import java.util.List;
import java.util.function.BiFunction;

import org.html2text.Html2Text;
import org.html2text.Html2TextError;
import org.html2text.RenderTree;
import org.html2text.config.Config;
import org.html2text.config.ImageRenderMode;
import org.html2text.css.StyleData;
import org.html2text.dom.DomNode;
import org.html2text.dom.DomParser;
import org.html2text.json.Json;
import org.html2text.render.PlainDecorator;
import org.html2text.render.RichAnnotation;
import org.html2text.render.RichDecorator;
import org.html2text.render.TaggedLine;
import org.html2text.render.TextDecorator;
import org.html2text.render.TrivialDecorator;

/**
 * The request handlers: one method per op of the protocol, reading the
 * request's members in the order the reference does and reporting the first
 * problem as the error of the request.
 */
final class Requests {
    private static final String CONFIG_NAMES =
            "config must be \"plain\", \"plain_no_decorate\", \"rich\" or \"trivial\"";

    private Requests() {
    }

    /** A request which does not follow the protocol. */
    static final class RequestError extends RuntimeException {
        RequestError(String message) {
            super(message);
        }
    }

    /** The call of the config op, or the rendering of the parse op. */
    private enum Call {
        STRING_FROM_READ,
        LINES_FROM_READ,
        COLOURED,
        RENDER_TO_STRING,
        RENDER_TO_LINES,
        RENDER_COLOURED
    }

    /** Handle one request line and return the response object. */
    static Json handle(String line) throws Html2TextError {
        Json value = Json.parse(line);
        if (value.kind != Json.Kind.OBJECT) {
            throw new RequestError("a request must be a JSON object");
        }
        Json op = value.get("op");
        String opName = op != null && op.kind == Json.Kind.STRING ? op.asString() : null;
        if (opName == null) {
            throw new RequestError("unknown op: " + display(op));
        }
        switch (opName) {
            case "from_read": {
                byte[] h = html(value);
                long w = width(value);
                return textResponse(Html2Text.fromRead(h, w));
            }
            case "from_read_with_decorator":
                return opFromReadWithDecorator(value);
            case "from_read_rich": {
                byte[] h = html(value);
                long w = width(value);
                return linesResponse(Html2Text.fromReadRich(h, w));
            }
            case "from_read_coloured": {
                ColourMap map = colourMap(value);
                byte[] h = html(value);
                long w = width(value);
                return textResponse(Html2Text.fromReadColoured(h, w, map::apply));
            }
            case "config":
                return opConfig(value);
            case "parse":
                return opParse(value);
            case "parsed_style": {
                byte[] h = html(value);
                Config<Void> config = Config.plain();
                DomNode dom = DomParser.parse(h);
                return textResponse(Html2Text.domToParsedStyle(dom));
            }
            case "cli":
                return opCli(value);
            default:
                throw new RequestError("unknown op: " + display(op));
        }
    }

    private static Json opFromReadWithDecorator(Json req) throws Html2TextError {
        Json decorator = req.get("decorator");
        String name = decorator != null && decorator.kind == Json.Kind.STRING
                ? decorator.asString() : null;
        byte[] h;
        long w;
        String text;
        switch (name == null ? "" : name) {
            case "plain":
                h = html(req);
                w = width(req);
                text = Html2Text.fromReadWithDecorator(h, w, new PlainDecorator());
                break;
            case "trivial":
                h = html(req);
                w = width(req);
                text = Html2Text.fromReadWithDecorator(h, w, new TrivialDecorator());
                break;
            case "rich":
                h = html(req);
                w = width(req);
                text = Html2Text.fromReadWithDecorator(h, w, new RichDecorator());
                break;
            default:
                throw new RequestError("decorator must be \"plain\", \"trivial\" or \"rich\"");
        }
        return textResponse(text);
    }

    /** The config or parse request once its Config is built. */
    private record Job(Call call, ColourMap map, byte[] html, long width) {
    }

    private static Json opConfig(Json req) throws Html2TextError {
        Json config = req.get("config");
        String name = config != null && config.kind == Json.Kind.STRING ? config.asString() : null;
        if ("plain".equals(name)) {
            return finish(Config.plain(), req, false, null, null);
        }
        if ("plain_no_decorate".equals(name)) {
            return finish(Config.plainNoDecorate(), req, false, null, null);
        }
        if ("rich".equals(name)) {
            return finish(Config.rich(), req, true, null, null);
        }
        if ("trivial".equals(name)) {
            return finish(Config.withDecorator(new TrivialDecorator()), req, false, null, null);
        }
        throw new RequestError(CONFIG_NAMES);
    }

    private static Json opParse(Json req) throws Html2TextError {
        Json config = req.get("config");
        String name = config != null && config.kind == Json.Kind.STRING ? config.asString() : null;
        if ("plain".equals(name)) {
            return finish(Config.plain(), req, false, null, Requests::readParseTree);
        }
        if ("plain_no_decorate".equals(name)) {
            return finish(Config.plainNoDecorate(), req, false, null, Requests::readParseTree);
        }
        if ("rich".equals(name)) {
            return finish(Config.rich(), req, true, null, Requests::readParseTree);
        }
        if ("trivial".equals(name)) {
            return finish(Config.withDecorator(new TrivialDecorator()), req, false, null,
                    Requests::readParseTree);
        }
        throw new RequestError(CONFIG_NAMES);
    }

    /** The tree of the parse op: html2text::parse, with the default configuration. */
    private static RenderTree readParseTree(Job job) throws Html2TextError {
        return Html2Text.parse(job.html());
    }

    /** A parse or config request once its Config is known. */
    private static <A> Json finish(Config<A> conf, Json req, boolean rich,
            RenderTree tree, ParseTree parseTree) throws Html2TextError {
        conf = buildConfig(conf, req);
        Call call = readCall(req, parseTree != null);
        Job job = readJob(req, call, rich);
        if (parseTree != null) {
            tree = parseTree.apply(job);
        }
        switch (call) {
            case STRING_FROM_READ:
                return textResponse(conf.stringFromRead(job.html(), job.width()));
            case LINES_FROM_READ:
                return linesResponse(conf.linesFromRead(job.html(), job.width()));
            case RENDER_TO_STRING:
                return textResponse(conf.renderToString(jobTree(conf, job, tree), job.width()));
            case RENDER_TO_LINES:
                return linesResponse(conf.renderToLines(jobTree(conf, job, tree), job.width()));
            case COLOURED:
            case RENDER_COLOURED:
            default:
                if (!rich) {
                    throw new RequestError("coloured output needs the \"rich\" config");
                }
                Config<org.html2text.render.RichAnnotation> richConf =
                        asRichConfig(conf);
                org.html2text.config.Config.ColourMapFn<org.html2text.render.RichAnnotation> map =
                        (anns, text) -> job.map().apply(anns, text);
                if (call == Call.COLOURED) {
                    return textResponse(richConf.coloured(job.html(), job.width(), map));
                }
                return textResponse(richConf.renderColoured(
                        jobTree(richConf, job, tree), job.width(), map));
        }
    }

    /** The config of a coloured job: the rich decorator's config. */
    @SuppressWarnings("unchecked")
    private static Config<org.html2text.render.RichAnnotation> asRichConfig(Config<?> conf) {
        return (Config<org.html2text.render.RichAnnotation>) conf;
    }

    /** Read the call of the request: "call" for the config op, "output" for parse. */
    private static Call readCall(Json req, boolean parseOp) {
        Json call = req.get(parseOp ? "output" : "call");
        String name = call != null && call.kind == Json.Kind.STRING ? call.asString() : null;
        if (!parseOp) {
            switch (name == null ? "" : name) {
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
                    throw new RequestError("call must be \"string_from_read\", "
                            + "\"lines_from_read\", \"coloured\", \"render_to_string\", "
                            + "\"render_to_lines\" or \"render_coloured\"");
            }
        }
        switch (name == null ? "" : name) {
            case "string":
                return Call.RENDER_TO_STRING;
            case "lines":
                return Call.RENDER_TO_LINES;
            case "coloured":
                return Call.RENDER_COLOURED;
            default:
                throw new RequestError("output must be \"string\", \"lines\" or "
                        + "\"coloured\"");
        }
    }

    /** The tree of a parse or config request: the one given, or the config's own. */
    private static RenderTree jobTree(Config<?> conf, Job job, RenderTree tree)
            throws Html2TextError {
        if (tree != null) {
            return tree;
        }
        return conf.domToRenderTree(DomParser.parse(job.html()));
    }

    /** Read the job's members: the colour map first, then the document. */
    private static Job readJob(Json req, Call call, boolean rich) throws Html2TextError {
        ColourMap map = null;
        if (call == Call.COLOURED || call == Call.RENDER_COLOURED) {
            if (!rich) {
                throw new RequestError("coloured output needs the \"rich\" config");
            }
            map = colourMap(req);
        }
        byte[] html = html(req);
        long width = width(req);
        return new Job(call, map, html, width);
    }

    /** Reads the tree of the parse op from its job. */
    @FunctionalInterface
    private interface ParseTree {
        /** Build the render tree of the document. */
        RenderTree apply(Job job) throws Html2TextError;
    }

    private static String configName(Json req) {
        Json config = req.get("config");
        if (config != null && config.kind == Json.Kind.STRING) {
            String name = config.asString();
            if ("plain".equals(name) || "plain_no_decorate".equals(name)
                    || "rich".equals(name) || "trivial".equals(name)) {
                return name;
            }
        }
        throw new RequestError(CONFIG_NAMES);
    }

    private static <A> Config<A> buildConfig(Config<A> conf, Json req)
            throws Html2TextError {
        Json steps = req.get("steps");
        if (steps == null) {
            return conf;
        }
        if (steps.kind != Json.Kind.ARRAY) {
            throw new RequestError("steps must be an array");
        }
        for (Json step : steps.asArray()) {
            conf = applyStep(conf, step);
        }
        return conf;
    }

    private static <A> Config<A> applyStep(Config<A> conf, Json step)
            throws Html2TextError {
        if (step == null || step.kind != Json.Kind.ARRAY) {
            throw new RequestError("a step must be an array starting with a method name");
        }
        List<Json> items = step.asArray();
        if (items.isEmpty() || items.get(0) == null || items.get(0).kind != Json.Kind.STRING) {
            throw new RequestError("a step must be an array starting with a method name");
        }
        String name = items.get(0).asString();
        Json arg = items.size() > 1 ? items.get(1) : null;
        switch (name) {
            case "add_css":
                return conf.addCss(string(name, arg));
            case "add_agent_css":
                return conf.addAgentCss(string(name, arg));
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
                return conf.rawMode(booleanArg(name, arg));
            case "unicode_strikeout":
                return conf.unicodeStrikeout(booleanArg(name, arg));
            case "link_footnotes":
                return conf.linkFootnotes(booleanArg(name, arg));
            case "empty_img_mode":
                return conf.emptyImgMode(imageRenderMode(arg));
            default:
                throw new RequestError("unknown step: " + display(items.get(0)));
        }
    }

    private static ImageRenderMode imageRenderMode(Json arg) {
        if (arg != null && arg.kind == Json.Kind.STRING) {
            switch (arg.asString()) {
                case "IgnoreEmpty":
                    return ImageRenderMode.IGNORE_EMPTY;
                case "ShowAlways":
                    return ImageRenderMode.SHOW_ALWAYS;
                case "Filename":
                    return ImageRenderMode.FILENAME;
                default:
                    break;
            }
        }
        if (arg != null && arg.kind == Json.Kind.OBJECT && arg.memberNames().size() == 1
                && "Replace".equals(arg.memberNames().get(0))
                && arg.get("Replace").kind == Json.Kind.STRING) {
            return ImageRenderMode.replace(arg.get("Replace").asString());
        }
        throw new RequestError("empty_img_mode takes \"IgnoreEmpty\", \"ShowAlways\", "
                + "\"Filename\" or {\"Replace\":S}");
    }

    private static boolean booleanArg(String what, Json arg) {
        Boolean b = arg == null ? null : arg.asBool();
        if (b == null) {
            throw new RequestError(what + " takes a boolean");
        }
        return b;
    }

    private static String string(String what, Json arg) {
        if (arg == null || arg.kind != Json.Kind.STRING) {
            throw new RequestError(what + " takes a string");
        }
        return arg.asString();
    }

    private static long uint(Json v, String what) {
        Long n = v == null ? null : v.asU64();
        if (n == null) {
            throw new RequestError(what + " must be a non-negative integer");
        }
        return n;
    }

    /** The bytes of a document member: html_bytes if present, else html. */
    private static byte[] inputBytes(Json req, String name, boolean optional) {
        String bytesName = name + "_bytes";
        Json v = req.get(bytesName);
        if (v != null) {
            String message = bytesName + " must be an array of integers from 0 to 255";
            if (v.kind != Json.Kind.ARRAY) {
                throw new RequestError(message);
            }
            byte[] out = new byte[v.asArray().size()];
            int i = 0;
            for (Json item : v.asArray()) {
                Long b = item == null ? null : item.asU64();
                if (b == null || b < 0 || b > 255) {
                    throw new RequestError(message);
                }
                out[i++] = b.byteValue();
            }
            return out;
        }
        Json s = req.get(name);
        if (s != null && s.kind == Json.Kind.STRING) {
            return s.asString().getBytes(java.nio.charset.StandardCharsets.UTF_8);
        }
        if (s == null && optional) {
            return new byte[0];
        }
        throw new RequestError(name + " must be a string");
    }

    private static byte[] html(Json req) {
        return inputBytes(req, "html", false);
    }

    private static long width(Json req) {
        return uint(req.get("width"), "width");
    }

    private static String str(Json v) {
        return v != null && v.kind == Json.Kind.STRING ? v.asString() : null;
    }

    private static ColourMap colourMap(Json req) {
        String name = str(req.get("colour_map"));
        if ("test".equals(name)) {
            return ColourMap.TEST;
        }
        if ("terminal".equals(name)) {
            return ColourMap.TERMINAL;
        }
        throw new RequestError("colour_map must be \"test\" or \"terminal\"");
    }

    private static Json opCli(Json req) throws Html2TextError {
        Json args = req.get("args");
        if (args == null || args.kind != Json.Kind.ARRAY) {
            throw new RequestError("args must be an array of strings");
        }
        List<String> argv = new ArrayList<>();
        argv.add("html2text");
        for (Json item : args.asArray()) {
            if (item == null || item.kind != Json.Kind.STRING) {
                throw new RequestError("args must be an array of strings");
            }
            argv.add(item.asString());
        }
        byte[] input = inputBytes(req, "stdin", true);
        CliProgram.Result result = CliProgram.run(argv, input);
        return Json.newObject(List.of("status", "stdout", "stderr"), List.of(
                Json.ofSigned(result.status()),
                Json.of(result.stdout()),
                Json.of(result.stderr())));
    }

    private static Json textResponse(String text) {
        return Json.newObject(List.of("text"), List.of(Json.of(text)));
    }

    private static <A> Json linesResponse(List<TaggedLine<List<A>>> lines) {
        return Json.newObject(List.of("lines"), List.of(linesJson(lines)));
    }

    private interface AnnotationJson<A> {
        Json toJson(A annotation);
    }

    private static final AnnotationJson<RichAnnotation> RICH_ANNOTATION =
            Requests::annotationJson;

    @SuppressWarnings("unchecked")
    private static final AnnotationJson<Void> PLAIN_ANNOTATION = a -> Json.nullValue();

    /** How the rendered lines appear in a lines response. */
    private static <A> Json linesJson(List<TaggedLine<List<A>>> lines) {
        List<Json> out = new ArrayList<>();
        for (TaggedLine<List<A>> line : lines) {
            List<Json> elements = new ArrayList<>();
            for (TaggedLine.Element<List<A>> element : line.elements()) {
                if (element.isFragment()) {
                    elements.add(Json.newObject(List.of("fragment"),
                            List.of(Json.of(element.fragment))));
                } else {
                    List<Json> tag = new ArrayList<>();
                    for (A ann : element.str.tag) {
                        tag.add(annotationOf(ann).toJson(ann));
                    }
                    elements.add(Json.newObject(List.of("text", "tag"),
                            List.of(Json.of(element.str.s), Json.newArray(tag))));
                }
            }
            out.add(Json.newArray(elements));
        }
        return Json.newArray(out);
    }

    @SuppressWarnings({"unchecked", "rawtypes"})
    private static <A> AnnotationJson<A> annotationOf(A annotation) {
        if (annotation instanceof RichAnnotation) {
            return (AnnotationJson<A>) RICH_ANNOTATION;
        }
        return (AnnotationJson<A>) (AnnotationJson) PLAIN_ANNOTATION;
    }

    private static Json annotationJson(RichAnnotation ann) {
        if (ann.isDefault()) {
            return Json.of("Default");
        }
        if (ann.isLink()) {
            return Json.newObject(List.of("Link"), List.of(Json.of(ann.link())));
        }
        if (ann.isImage()) {
            return Json.newObject(List.of("Image"), List.of(Json.of(ann.image())));
        }
        if (ann.isEmphasis()) {
            return Json.of("Emphasis");
        }
        if (ann.isStrong()) {
            return Json.of("Strong");
        }
        if (ann.isStrikeout()) {
            return Json.of("Strikeout");
        }
        if (ann.isCode()) {
            return Json.of("Code");
        }
        if (ann.isPreformat()) {
            return Json.newObject(List.of("Preformat"),
                    List.of(Json.of(ann.preformatContinuation())));
        }
        if (ann.isBgColour()) {
            return Json.newObject(List.of("BgColour"),
                    List.of(Json.of(ann.bgColour().toString())));
        }
        if (ann.colour() != null) {
            return Json.newObject(List.of("Colour"), List.of(Json.of(ann.colour().toString())));
        }
        return Json.of("Unknown");
    }

    /** The JSON text of a value, as serde_json's Display for a Value. */
    private static String display(Json value) {
        return value == null ? "null" : value.toString();
    }
}
