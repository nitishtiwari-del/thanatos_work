package numfmt;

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
 * Command line front door for numfmt, ported onto the terminal Java 17 link.
 *
 * Behaviour, terminal state, rendering and exit contract are pinned to the source
 * version-chain contract.
 *
 * Exit contract:
 *     0  the stream replayed
 *     2  usage error
 *     3  a record line is not a JSON object; stderr names the one-based line
 *     4  input path could not be read
 *     5  a migration step named with --apply is out of chain order
 */
public final class Cli {
    private Cli() {
    }

    private static final String[] REQUIRED_FIELDS = {"key", "digits"};

    private static final class Options {
        String format = "line";
        List<String> apply = new ArrayList<>();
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

    private static final class OutOfOrder extends RuntimeException {
        final String link;

        OutOfOrder(String link) {
            this.link = link;
        }
    }

    private static Options parseArgs(String[] argv) {
        Options opts = new Options();
        int index = 0;
        while (index < argv.length) {
            String token = argv[index];
            if (token.equals("--apply")) {
                index++;
                if (index >= argv.length) {
                    throw new Usage();
                }
                opts.apply.add(argv[index]);
            } else if (token.equals("--format")) {
                index++;
                if (index >= argv.length || (!argv[index].equals("line") && !argv[index].equals("json"))) {
                    throw new Usage();
                }
                opts.format = argv[index];
            } else if (token.startsWith("-")) {
                throw new Usage();
            } else if (opts.command.isEmpty()) {
                opts.command = token;
            } else {
                opts.paths.add(token);
            }
            index++;
        }
        if (!opts.command.equals("format") && !opts.command.equals("links")) {
            throw new Usage();
        }
        return opts;
    }

    private static void checkOrder(List<String> applied) {
        int seen = -1;
        for (String link : applied) {
            int position = Chain.indexOf(link);
            if (position < 0 || position <= seen) {
                throw new OutOfOrder(link);
            }
            seen = position;
        }
    }

    @SuppressWarnings("unchecked")
    private static List<Chain.Record> readRecords(Options opts) {
        String payload;
        if (!opts.paths.isEmpty()) {
            StringBuilder chunks = new StringBuilder();
            for (String path : opts.paths) {
                try {
                    chunks.append(Files.readString(Path.of(path), StandardCharsets.UTF_8));
                } catch (IOException e) {
                    throw new Unreadable(path);
                }
            }
            payload = chunks.toString();
        } else {
            payload = readStdin();
        }

        List<Chain.Record> records = new ArrayList<>();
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
            } catch (RuntimeException e) {
                throw new Malformed(lineNumber, "record line is not valid json");
            }
            if (!(decoded instanceof Map)) {
                throw new Malformed(lineNumber, "record line is not an object");
            }
            Map<String, Object> object = (Map<String, Object>) decoded;
            for (String field : REQUIRED_FIELDS) {
                if (!object.containsKey(field)) {
                    throw new Malformed(lineNumber, "missing field " + field);
                }
            }
            String key = String.valueOf(object.get("key"));
            String digits = String.valueOf(object.get("digits"));
            long weight = object.containsKey("weight") ? asLong(object.get("weight")) : 1L;
            Map<String, Long> over = asOverrides(object.get("over"));
            records.add(new Chain.Record(key, digits, weight, over));
        }
        return records;
    }

    private static long asLong(Object value) {
        if (value instanceof Long) {
            return (Long) value;
        }
        if (value instanceof Double) {
            return (long) ((Double) value).doubleValue();
        }
        try {
            return Long.parseLong(String.valueOf(value));
        } catch (NumberFormatException e) {
            return 0L;
        }
    }

    @SuppressWarnings("unchecked")
    private static Map<String, Long> asOverrides(Object value) {
        LinkedHashMap<String, Long> out = new LinkedHashMap<>();
        if (value instanceof Map) {
            Map<String, Object> object = (Map<String, Object>) value;
            for (Map.Entry<String, Object> entry : object.entrySet()) {
                out.put(entry.getKey(), asLong(entry.getValue()));
            }
        }
        return out;
    }

    private static String readStdin() {
        try {
            return new String(System.in.readAllBytes(), StandardCharsets.UTF_8);
        } catch (IOException e) {
            return "";
        }
    }

    private static String renderCell(Chain.Cell cell) {
        return "{\"value\":" + cell.value + ",\"lane\":" + cell.lane + "}";
    }

    private static String renderLine(Chain.State state) {
        StringBuilder sb = new StringBuilder();
        for (String key : state.order) {
            sb.append(key).append(' ').append(renderCell(state.terminal.get(key))).append('\n');
        }
        sb.append("overrides=").append(renderOverrides(state.overrides)).append('\n');
        sb.append("fold=").append(state.fold);
        return sb.toString();
    }

    private static String renderOverrides(Map<String, String> overrides) {
        StringBuilder sb = new StringBuilder();
        sb.append('{');
        boolean first = true;
        for (Map.Entry<String, String> entry : overrides.entrySet()) {
            if (!first) {
                sb.append(',');
            }
            first = false;
            sb.append(Json.quote(entry.getKey())).append(':').append(Json.quote(entry.getValue()));
        }
        sb.append('}');
        return sb.toString();
    }

    private static String renderJson(Chain.State state) {
        StringBuilder sb = new StringBuilder();
        sb.append("{\"terminal\":{");
        boolean first = true;
        for (String key : state.order) {
            if (!first) {
                sb.append(',');
            }
            first = false;
            sb.append(Json.quote(key)).append(':').append(renderCell(state.terminal.get(key)));
        }
        sb.append("},\"overrides\":").append(renderOverrides(state.overrides));
        sb.append(",\"fold\":").append(state.fold).append('}');
        return sb.toString();
    }

    public static int run(String[] argv, PrintStream out, PrintStream err) {
        Options opts;
        try {
            opts = parseArgs(argv);
        } catch (Usage e) {
            return 2;
        }

        if (opts.command.equals("links")) {
            StringBuilder sb = new StringBuilder();
            for (int i = 0; i < Chain.CHAIN.length; i++) {
                if (i > 0) {
                    sb.append('\n');
                }
                sb.append(Chain.CHAIN[i]);
            }
            out.println(sb);
            return 0;
        }

        try {
            checkOrder(opts.apply);
        } catch (OutOfOrder e) {
            err.println("numfmt: migration step out of order at link " + e.link);
            return 5;
        }

        List<Chain.Record> records;
        try {
            records = readRecords(opts);
        } catch (Malformed e) {
            err.println("numfmt: malformed record at line " + e.lineNumber + ": " + e.getMessage());
            return 3;
        } catch (Unreadable e) {
            err.println("numfmt: cannot read " + e.path);
            return 4;
        }

        Chain.State state = Chain.replay(records);
        String text = opts.format.equals("json") ? renderJson(state) : renderLine(state);
        out.println(text);
        return 0;
    }

    public static void main(String[] argv) {
        System.exit(run(argv, System.out, System.err));
    }
}
