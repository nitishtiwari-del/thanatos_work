import io.github.harmonica.Point;
import io.github.harmonica.Projectile;
import io.github.harmonica.Spring;
import io.github.harmonica.Vector;

import java.io.OutputStream;
import java.math.BigDecimal;
import java.math.RoundingMode;
import java.nio.charset.StandardCharsets;
import java.util.HashSet;
import java.util.Set;

/**
 * A Bubble Tea style particle animation: a projectile accelerating under
 * gravity, rendered at 60 frames per second, ported from the original Go
 * example.
 *
 * <p>The program waits half a second, then simulates one animation frame per
 * tick, printing the particle's position. It quits by itself once the particle
 * falls past the bottom of the screen, and any key press quits it at once.
 */
public class Main {

    private static final int FPS = 60;
    private static final int MAX_HEIGHT = 100;
    private static final long FRAME = 1_000_000_000L / FPS;

    private static final String CLEAR_LINE = "\u001b[2K";
    private static final String CURSOR_UP = "\u001b[1A";
    private static final String CURSOR_DOWN = "\u001b[1B";
    private static final String HIDE_CURSOR = "\u001b[?25l";
    private static final String SHOW_CURSOR = "\u001b[?25h";
    private static final String DISABLE_MOUSE_CELL_MOTION = "\u001b[?1002l";
    private static final String DISABLE_MOUSE_ALL_MOTION = "\u001b[?1003l";

    private static final OutputStream OUT = System.out;

    // The renderer, as the original's Bubble Tea runtime renders: a frame
    // buffer flushed on a ticker, diffed against the previous frame.
    private static String buffer;
    private static String lastRender = "";
    private static int linesRendered;
    private static int width;
    private static final Set<Integer> SKIP_LINES = new HashSet<>();

    // The model.
    private static Projectile projectile;
    private static Point pos = new Point(0, 0, 0);
    private static volatile boolean running = true;

    public static void main(String[] args) throws Exception {
        String savedTerminal = stty("-g").trim();
        setRawMode();
        width = terminalWidth();

        projectile = new Projectile(Spring.fps(FPS), new Point(0, 0, 0),
                new Vector(5, 0, 0), Projectile.TERMINAL_GRAVITY);

        write(HIDE_CURSOR);

        Thread renderer = new Thread(Main::renderLoop, "renderer");
        renderer.setDaemon(true);
        renderer.start();

        Thread input = new Thread(Main::inputLoop, "input");
        input.setDaemon(true);
        input.start();

        // Render the initial view, then wait half a second before animating.
        writeView();
        sleepNanos(1_000_000_000L / 2);
        while (running) {
            pos = projectile.update();
            writeView();
            if (pos.y > MAX_HEIGHT) {
                running = false;
                break;
            }
            sleepNanos(FRAME);
        }

        // Shutdown: render the final frame, then restore the terminal.
        flush();
        write(CLEAR_LINE);
        write(DISABLE_MOUSE_CELL_MOTION);
        write(DISABLE_MOUSE_ALL_MOTION);
        write(SHOW_CURSOR);
        stty(savedTerminal);
        System.exit(0);
    }

    private static void renderLoop() {
        while (running) {
            sleepNanos(FRAME);
            flush();
        }
    }

    private static void inputLoop() {
        try {
            while (System.in.read() != -1) {
                running = false;
                return;
            }
        } catch (Exception e) {
            running = false;
        }
    }

    /** The model's view: the particle's position on the plane. */
    private static void writeView() {
        StringBuilder out = new StringBuilder();
        for (int y = 0; y < (int) pos.y; y++) {
            out.append('\n');
        }
        for (int x = 0; x < (int) pos.x; x++) {
            out.append(' ');
        }
        out.append('(').append(format(pos.x)).append(", ").append(format(pos.y)).append(')');
        synchronized (Main.class) {
            buffer = out.toString();
        }
    }

    /** Flushes the frame buffer, like the original's renderer. */
    private static void flush() {
        String view;
        int lines;
        synchronized (Main.class) {
            if (buffer == null || buffer.equals(lastRender)) {
                return;
            }
            view = buffer;
            buffer = null;
        }

        String[] newLines = split(view);
        String[] oldLines = split(lastRender);
        SKIP_LINES.clear();

        StringBuilder out = new StringBuilder();
        // Clear any lines we painted in the last render, moving up to the
        // first line, skipping lines that are unchanged.
        if (linesRendered > 0) {
            for (int i = linesRendered - 1; i > 0; i--) {
                if (newLines.length <= oldLines.length && newLines.length > i && oldLines.length > i
                        && newLines[i].equals(oldLines[i])) {
                    SKIP_LINES.add(i);
                } else {
                    out.append(CLEAR_LINE);
                }
                out.append(CURSOR_UP);
            }
            // Return to the start of the first line and erase it.
            out.append("\u001b[").append(width).append('D');
            out.append(CLEAR_LINE);
        }

        lines = 0;
        for (int i = 0; i < newLines.length; i++) {
            if (SKIP_LINES.contains(lines)) {
                if (i < newLines.length - 1) {
                    out.append(CURSOR_DOWN);
                }
            } else {
                String line = newLines[i];
                if (width > 0) {
                    line = truncate(line, width);
                }
                out.append(line);
                if (i < newLines.length - 1) {
                    out.append("\r\n");
                }
            }
            lines++;
        }

        // Leave the cursor at the start of the last line.
        out.append("\u001b[").append(width).append('D');

        write(out.toString());
        synchronized (Main.class) {
            lastRender = view;
            linesRendered = lines;
        }
    }

    private static String[] split(String view) {
        int count = 1;
        for (int i = 0; i < view.length(); i++) {
            if (view.charAt(i) == '\n') {
                count++;
            }
        }
        String[] lines = new String[count];
        int line = 0;
        int start = 0;
        for (int i = 0; i < view.length(); i++) {
            if (view.charAt(i) == '\n') {
                lines[line++] = view.substring(start, i);
                start = i + 1;
            }
        }
        lines[line] = view.substring(start);
        return lines;
    }

    /** Truncates a line to the terminal width, ignoring ANSI escapes. */
    private static String truncate(String line, int width) {
        StringBuilder out = new StringBuilder();
        int cells = 0;
        for (int i = 0; i < line.length(); i++) {
            char c = line.charAt(i);
            if (c == '\u001b') {
                int end = line.indexOf('m', i);
                if (end > 0) {
                    out.append(line, i, end + 1);
                    i = end;
                    continue;
                }
                return out.toString();
            }
            if (cells >= width) {
                return out.toString();
            }
            out.append(c);
            cells++;
        }
        return out.toString();
    }

    private static void write(String s) {
        try {
            OUT.write(s.getBytes(StandardCharsets.US_ASCII));
            OUT.flush();
        } catch (Exception e) {
            running = false;
        }
    }

    private static void sleepNanos(long nanos) {
        long end = System.nanoTime() + nanos;
        long left = nanos;
        while (left > 0) {
            try {
                Thread.sleep(left / 1_000_000, (int) (left % 1_000_000));
            } catch (InterruptedException e) {
                Thread.currentThread().interrupt();
                return;
            }
            left = end - System.nanoTime();
        }
    }

    /**
     * Formats like Go's {@code fmt.Sprintf("%.2f")}: the exact binary value
     * rounded to two decimals, ties to even.
     */
    private static String format(double value) {
        BigDecimal rounded = new BigDecimal(value).setScale(2, RoundingMode.HALF_EVEN);
        String s = rounded.toPlainString();
        if (!s.contains(".")) {
            s += ".00";
        } else if (s.indexOf('.') == s.length() - 2) {
            s += "0";
        }
        return s;
    }

    /** Runs stty on the terminal and returns its output. */
    private static String stty(String... arguments) throws Exception {
        ProcessBuilder pb = new ProcessBuilder(sttyCommand(arguments));
        pb.redirectInput(ProcessBuilder.Redirect.INHERIT);
        Process process = pb.start();
        String output = new String(process.getInputStream().readAllBytes(), StandardCharsets.UTF_8);
        process.waitFor();
        return output;
    }

    private static String[] sttyCommand(String[] arguments) {
        String[] command = new String[arguments.length + 1];
        command[0] = "stty";
        System.arraycopy(arguments, 0, command, 1, arguments.length);
        return command;
    }

    /** Puts the terminal in raw mode, like the original's Bubble Tea runtime. */
    private static void setRawMode() throws Exception {
        stty("-ignbrk", "-brkint", "-parmrk", "-istrip", "-inlcr", "-igncr", "-icrnl", "-ixon",
                "-echo", "-echonl", "-isig", "-icanon", "-iexten", "cs8", "-parenb",
                "min", "1", "time", "0");
    }

    private static int terminalWidth() throws Exception {
        try {
            String size = stty("size").trim();
            String[] parts = size.split(" ");
            return Integer.parseInt(parts[1]);
        } catch (Exception e) {
            return 80;
        }
    }
}
