package realworld;

import java.io.IOException;
import java.io.PrintStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Command line front door for the Spring Boot 2.6 API replayer.
 *
 * It reads a request stream (one JSON request object per non-blank line),
 * replays each against a single shared store through the controller layer, and
 * prints one response line per request followed by a final persisted-and-
 * rollback summary line. The response line is the status, a space, and the
 * compact-JSON body; a 405 also carries its Allow set.
 *
 * Exit contract:
 *     0  the stream replayed (individual requests may carry 4xx responses)
 *     2  usage error (unknown flag, unknown subcommand, bad --limit)
 *     3  a request line is not a JSON object; stderr names the one-based line
 *     4  input path could not be read
 */
public final class Cli {
    private Cli() {
    }

    // Protected routes require an auth token; the method sets per route in the
    // fixed order the Allow header lists them.
    private static final Map<String, String[]> ROUTES = new LinkedHashMap<>();
    private static final java.util.Set<String> PROTECTED = new java.util.HashSet<>();

    static {
        ROUTES.put("/articles", new String[] {"GET", "POST"});
        ROUTES.put("/articles/count", new String[] {"GET"});
        PROTECTED.add("POST /articles");
    }

    private static final class Options {
        String token = "";
        String format = "line";
        long clock = 1735689600000L; // 2025-01-01T00:00:00.000Z
        String command = "";
        List<String> paths = new ArrayList<>();
    }

    private static final class Malformed extends RuntimeException {
        final int lineNumber;

        Malformed(int lineNumber, String reason) {
            super(reason);
            this.lineNumber = lineNumber;
        }
    }

    private static final class Usage extends RuntimeException {
    }

    private static final class Unreadable extends RuntimeException {
        final String path;

        Unreadable(String path) {
            this.path = path;
        }
    }

    private static final class Response {
        final int status;
        final Object body;
        final String allow;

        Response(int status, Object body, String allow) {
            this.status = status;
            this.body = body;
            this.allow = allow;
        }

        Response(int status, Object body) {
            this(status, body, null);
        }
    }

    private static Map<String, List<String>> singleError(String field, String message) {
        LinkedHashMap<String, List<String>> errors = new LinkedHashMap<>();
        List<String> msgs = new ArrayList<>();
        msgs.add(message);
        errors.put(field, msgs);
        return errors;
    }

    private static Map<String, Object> envelope(Map<String, List<String>> errors) {
        LinkedHashMap<String, Object> out = new LinkedHashMap<>();
        out.put("errors", errors);
        return out;
    }

    private static Options parseArgs(String[] argv) {
        Options opts = new Options();
        int index = 0;
        while (index < argv.length) {
            String token = argv[index];
            if (token.equals("--token")) {
                index++;
                if (index >= argv.length) {
                    throw new Usage();
                }
                opts.token = argv[index];
            } else if (token.equals("--format")) {
                index++;
                if (index >= argv.length || (!argv[index].equals("line") && !argv[index].equals("json"))) {
                    throw new Usage();
                }
                opts.format = argv[index];
            } else if (token.equals("--clock")) {
                index++;
                if (index >= argv.length) {
                    throw new Usage();
                }
                try {
                    opts.clock = Long.parseLong(argv[index]);
                } catch (NumberFormatException e) {
                    throw new Usage();
                }
            } else if (token.startsWith("-")) {
                throw new Usage();
            } else if (opts.command.isEmpty()) {
                opts.command = token;
            } else {
                opts.paths.add(token);
            }
            index++;
        }
        if (!opts.command.equals("replay") && !opts.command.equals("routes")) {
            throw new Usage();
        }
        return opts;
    }

    private static String readInput(Options opts) {
        if (!opts.paths.isEmpty()) {
            StringBuilder chunks = new StringBuilder();
            for (String path : opts.paths) {
                try {
                    chunks.append(new String(Files.readAllBytes(Path.of(path)), StandardCharsets.UTF_8));
                } catch (IOException e) {
                    throw new Unreadable(path);
                }
            }
            return chunks.toString();
        }
        return readStdin();
    }

    private static String readStdin() {
        try {
            return new String(System.in.readAllBytes(), StandardCharsets.UTF_8);
        } catch (IOException e) {
            return "";
        }
    }

    @SuppressWarnings("unchecked")
    private static List<Map<String, Object>> parseRequests(String payload) {
        List<Map<String, Object>> requests = new ArrayList<>();
        String[] lines = payload.split("\n", -1);
        for (int offset = 0; offset < lines.length; offset++) {
            int lineNumber = offset + 1;
            String raw = lines[offset];
            if (raw.strip().isEmpty()) {
                continue;
            }
            Object decoded;
            try {
                decoded = Json.parse(raw);
            } catch (Json.MalformedException e) {
                throw new Malformed(lineNumber, "request line is not valid json");
            }
            if (!(decoded instanceof Map)) {
                throw new Malformed(lineNumber, "request line is not an object");
            }
            requests.add((Map<String, Object>) decoded);
        }
        return requests;
    }

    /**
     * Canonicalise the request path under the Spring Boot 2.6 ANT matcher, whose
     * trailing-slash matching is ON: a path with a trailing slash matches the
     * same mapping as the slashless form. Spring Boot 3's PathPatternParser
     * defaults trailing-slash matching OFF, so a naive port 404s on "/articles/".
     */
    private static String canonicalPath(String path) {
        if (ROUTES.containsKey(path)) {
            return path;
        }
        if (path.endsWith("/") && path.length() > 1) {
            String trimmed = path.substring(0, path.length() - 1);
            if (ROUTES.containsKey(trimmed)) {
                return trimmed;
            }
        }
        return path;
    }

    @SuppressWarnings("unchecked")
    private static Response dispatch(Store store, Options opts, Map<String, Object> request) {
        String method = request.containsKey("method") ? String.valueOf(request.get("method")) : "GET";
        String rawPath = request.containsKey("path") ? String.valueOf(request.get("path")) : "/";
        String path = canonicalPath(rawPath);

        if (!ROUTES.containsKey(path)) {
            return new Response(404, envelope(singleError("body", "not found")));
        }

        String[] allowed = ROUTES.get(path);
        boolean methodOk = false;
        for (String m : allowed) {
            if (m.equals(method)) {
                methodOk = true;
                break;
            }
        }
        if (!methodOk) {
            return new Response(405, envelope(singleError("body", "method not allowed")),
                String.join(", ", allowed));
        }

        if (PROTECTED.contains(method + " " + path) && opts.token.isEmpty()) {
            return new Response(401, envelope(singleError("body", "missing authentication")));
        }

        if (path.equals("/articles/count")) {
            LinkedHashMap<String, Object> body = new LinkedHashMap<>();
            body.put("articlesCount", store.count());
            return new Response(200, body);
        }

        if (method.equals("GET")) {
            LinkedHashMap<String, Object> body = new LinkedHashMap<>();
            body.put("articles", store.list());
            return new Response(200, body);
        }

        // POST /articles
        Object rawBody = request.get("article");
        if (!(rawBody instanceof Map)) {
            return new Response(422, envelope(singleError("body", "can't be blank")));
        }
        Map<String, Object> article = (Map<String, Object>) rawBody;

        Map<String, Object> cleaned;
        try {
            cleaned = Validation.validateCreate(article);
        } catch (Validation.ValidationError err) {
            return new Response(422, envelope(err.errors));
        }

        try {
            Map<String, Object> row = store.create(cleaned, View.instant(opts.clock));
            LinkedHashMap<String, Object> body = new LinkedHashMap<>();
            body.put("article", View.represent(row));
            return new Response(201, body);
        } catch (Store.DuplicateKeyException err) {
            return new Response(422, envelope(singleError("slug", "has already been taken")));
        }
    }

    private static String render(Response response, String fmt) {
        String body = Json.write(response.body);
        if (fmt.equals("json")) {
            LinkedHashMap<String, Object> env = new LinkedHashMap<>();
            env.put("status", response.status);
            env.put("body", response.body);
            if (response.allow != null) {
                env.put("allow", response.allow);
            }
            return Json.write(env);
        }
        String line = response.status + " " + body;
        if (response.allow != null) {
            line += " allow=" + response.allow;
        }
        return line;
    }

    public static int run(String[] argv, PrintStream out, PrintStream err) {
        Options opts;
        try {
            opts = parseArgs(argv);
        } catch (Usage e) {
            return 2;
        }

        if (opts.command.equals("routes")) {
            List<String> names = new ArrayList<>(ROUTES.keySet());
            names.sort(null);
            if (!names.isEmpty()) {
                out.println(String.join("\n", names));
            }
            return 0;
        }

        String payload;
        List<Map<String, Object>> requests;
        try {
            payload = readInput(opts);
            requests = parseRequests(payload);
        } catch (Unreadable e) {
            err.println("apireplay: cannot read " + e.path);
            return 4;
        } catch (Malformed e) {
            err.println("apireplay: malformed request at line " + e.lineNumber + ": " + e.getMessage());
            return 3;
        }

        Store store = new Store();
        List<String> outLines = new ArrayList<>();
        for (Map<String, Object> request : requests) {
            outLines.add(render(dispatch(store, opts, request), opts.format));
        }
        outLines.add("persisted=" + store.count() + " rolledback=" + store.rollbacks());
        if (!outLines.isEmpty()) {
            out.println(String.join("\n", outLines));
        }
        return 0;
    }

    public static void main(String[] argv) {
        System.exit(run(argv, System.out, System.err));
    }
}
