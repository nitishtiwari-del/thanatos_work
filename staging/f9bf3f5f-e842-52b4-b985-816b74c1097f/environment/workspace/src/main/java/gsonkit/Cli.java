package gsonkit;

import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;

/**
 * Command line front door for gsonkit.
 *
 * Exit contract:
 *     0  success
 *     2  usage error (unknown flag, unknown subcommand, bad --limit)
 *     3  malformed record; stderr names the one-based line number
 *     4  input path could not be read
 */
public final class Cli {
    private static final String[] REQUIRED_FIELDS = {"key", "weight", "score", "ts"};

    private Cli() {
    }

    private static final class Malformed extends RuntimeException {
        final int line;

        Malformed(int line, String reason) {
            super(reason);
            this.line = line;
        }
    }

    private static final class Options {
        String since = "";
        String format = "json";
        String nulls = "drop";
        int limit = 3;
        String command = "";
        List<String> paths = new ArrayList<>();
    }

    private static Options parseArgs(String[] argv) {
        Options opts = new Options();
        int i = 0;
        while (i < argv.length) {
            String token = argv[i];
            if (token.equals("--since")) {
                i++;
                if (i >= argv.length) {
                    throw new UsageError();
                }
                opts.since = argv[i];
            } else if (token.equals("--format")) {
                i++;
                if (i >= argv.length || (!argv[i].equals("json") && !argv[i].equals("text"))) {
                    throw new UsageError();
                }
                opts.format = argv[i];
            } else if (token.equals("--nulls")) {
                i++;
                if (i >= argv.length || (!argv[i].equals("drop") && !argv[i].equals("keep"))) {
                    throw new UsageError();
                }
                opts.nulls = argv[i];
            } else if (token.equals("--limit")) {
                i++;
                if (i >= argv.length) {
                    throw new UsageError();
                }
                try {
                    opts.limit = Integer.parseInt(argv[i]);
                } catch (NumberFormatException ex) {
                    throw new UsageError();
                }
            } else if (token.startsWith("-")) {
                throw new UsageError();
            } else if (opts.command.isEmpty()) {
                opts.command = token;
            } else {
                opts.paths.add(token);
            }
            i++;
        }
        if (!opts.command.equals("serialise") && !opts.command.equals("rank")
                && !opts.command.equals("verify")) {
            throw new UsageError();
        }
        return opts;
    }

    private static final class UsageError extends RuntimeException {
    }

    private static List<Aggregate.Record> readRecords(Options opts) throws IOException {
        String payload;
        if (!opts.paths.isEmpty()) {
            StringBuilder chunks = new StringBuilder();
            for (String path : opts.paths) {
                try {
                    chunks.append(new String(Files.readAllBytes(Path.of(path)), StandardCharsets.UTF_8));
                } catch (IOException ex) {
                    System.err.println("gsonkit: cannot read " + path);
                    throw new UnreadableError();
                }
            }
            payload = chunks.toString();
        } else {
            payload = readStdin();
        }

        List<Aggregate.Record> records = new ArrayList<>();
        String[] lines = payload.split("\n", -1);
        for (int offset = 0; offset < lines.length; offset++) {
            int lineNumber = offset + 1;
            String raw = lines[offset];
            if (raw.trim().isEmpty()) {
                continue;
            }
            Object parsed;
            try {
                parsed = Json.parse(raw);
            } catch (Json.MalformedException ex) {
                throw new Malformed(lineNumber, "not valid json");
            }
            if (!(parsed instanceof Map)) {
                throw new Malformed(lineNumber, "record is not an object");
            }
            @SuppressWarnings("unchecked")
            Map<String, Object> object = (Map<String, Object>) parsed;
            for (String field : REQUIRED_FIELDS) {
                if (!object.containsKey(field)) {
                    throw new Malformed(lineNumber, "missing field " + field);
                }
            }
            String ts = String.valueOf(object.get("ts"));
            if (!opts.since.isEmpty() && ts.compareTo(opts.since) < 0) {
                continue;
            }
            long weight = ((Double) object.get("weight")).longValue();
            double score = (Double) object.get("score");
            String key = (String) object.get("key");
            boolean hasNote = object.containsKey("note") && object.get("note") != null;
            records.add(new Aggregate.Record(key, weight, score, hasNote, ts));
        }
        return records;
    }

    private static String readStdin() throws IOException {
        InputStream in = System.in;
        byte[] buf = in.readAllBytes();
        return new String(buf, StandardCharsets.UTF_8);
    }

    private static final class UnreadableError extends RuntimeException {
    }

    /**
     * py-float rendering: Double.toString writes a whole value as "1.0" and a
     * fractional value with its shortest round-trip. A Rust format drops the
     * trailing ".0" on a whole value.
     */
    private static String renderFloat(double v) {
        return Double.toString(v);
    }

    private static String marshalPlan(Aggregate.Plan plan, boolean keepNulls) {
        StringBuilder buf = new StringBuilder();
        buf.append('{');
        boolean first = true;
        for (String key : plan.order) {
            Aggregate.Body body = plan.body.get(key);
            if (!first) {
                buf.append(',');
            }
            first = false;
            buf.append(quote(key)).append(":{");
            buf.append("\"count\":").append(body.count);
            buf.append(",\"bucket\":").append(body.bucket);
            buf.append(",\"mean\":").append(renderFloat(body.mean));
            buf.append(",\"lanes\":[");
            for (int j = 0; j < body.lanes.size(); j++) {
                if (j > 0) {
                    buf.append(',');
                }
                buf.append(body.lanes.get(j));
            }
            buf.append(']');
            if (body.noteNull) {
                if (keepNulls) {
                    buf.append(",\"note\":null");
                }
            } else {
                buf.append(",\"note\":\"set\"");
            }
            buf.append('}');
        }
        buf.append('}');
        return buf.toString();
    }

    private static String marshalRank(Aggregate.Plan plan, int limit) {
        List<Aggregate.RankRow> rows = Aggregate.rank(plan, limit);
        StringBuilder buf = new StringBuilder();
        buf.append('[');
        for (int i = 0; i < rows.size(); i++) {
            if (i > 0) {
                buf.append(',');
            }
            Aggregate.RankRow row = rows.get(i);
            buf.append("{\"key\":").append(quote(row.key));
            buf.append(",\"bucket\":").append(row.bucket).append('}');
        }
        buf.append(']');
        return buf.toString();
    }

    private static String renderText(Aggregate.Plan plan) {
        StringBuilder buf = new StringBuilder();
        boolean first = true;
        for (String key : plan.order) {
            Aggregate.Body body = plan.body.get(key);
            if (!first) {
                buf.append('\n');
            }
            first = false;
            StringBuilder lanes = new StringBuilder();
            for (int j = 0; j < body.lanes.size(); j++) {
                if (j > 0) {
                    lanes.append(',');
                }
                lanes.append(body.lanes.get(j));
            }
            buf.append(key)
                .append(" count=").append(body.count)
                .append(" bucket=").append(body.bucket)
                .append(" mean=").append(String.format("%.1f", body.mean))
                .append(" lanes=").append(lanes);
        }
        return buf.toString();
    }

    private static String quote(String s) {
        StringBuilder sb = new StringBuilder();
        sb.append('"');
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            if (c == '"' || c == '\\') {
                sb.append('\\').append(c);
            } else {
                sb.append(c);
            }
        }
        sb.append('"');
        return sb.toString();
    }

    public static void main(String[] args) {
        System.exit(run(args));
    }

    private static int run(String[] args) {
        Options opts;
        try {
            opts = parseArgs(args);
        } catch (UsageError ex) {
            return 2;
        }

        List<Aggregate.Record> records;
        try {
            records = readRecords(opts);
        } catch (UnreadableError ex) {
            return 4;
        } catch (Malformed ex) {
            System.err.println("gsonkit: malformed record at line " + ex.line + ": " + ex.getMessage());
            return 3;
        } catch (IOException ex) {
            return 4;
        }

        Aggregate.Plan plan = Aggregate.summarise(records);

        if (opts.command.equals("verify")) {
            System.out.println(records.size());
            return 0;
        }

        if (opts.command.equals("rank")) {
            System.out.println(marshalRank(plan, opts.limit));
            return 0;
        }

        if (opts.format.equals("text")) {
            String text = renderText(plan);
            if (!text.isEmpty()) {
                System.out.println(text);
            }
            return 0;
        }

        System.out.println(marshalPlan(plan, opts.nulls.equals("keep")));
        return 0;
    }
}
