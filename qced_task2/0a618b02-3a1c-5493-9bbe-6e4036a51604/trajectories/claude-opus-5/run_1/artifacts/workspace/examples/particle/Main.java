import io.github.harmonica.Point;
import io.github.harmonica.Projectile;
import io.github.harmonica.Spring;
import io.github.harmonica.Vector;
import java.io.IOException;
import java.io.InputStream;
import java.io.PrintStream;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Locale;
import java.util.Set;
import java.util.concurrent.ArrayBlockingQueue;
import java.util.concurrent.BlockingQueue;
import java.util.concurrent.Executors;
import java.util.concurrent.ScheduledExecutorService;
import java.util.concurrent.TimeUnit;

/**
 * A particle flying across the terminal, animated with a harmonica projectile.
 *
 * <p>Run it from the repository root with the library on the class path:
 *
 * <pre>{@code
 * java -cp target/classes examples/particle/Main.java
 * }</pre>
 *
 * <p>The program draws a new frame sixty times a second, quits when the particle falls past the
 * bottom of its flight or when a key is pressed, and leaves the terminal as it found it. The frame
 * loop, the inline renderer and the terminal handling are a port of what the Bubble Tea runtime
 * does for the Go original.
 */
public final class Main {

    private static final int FPS = 60;
    private static final int MAX_HEIGHT = 100;

    /** The frame length of the animation, and of the renderer, in nanoseconds. */
    private static final long FRAME_NANOS = TimeUnit.SECONDS.toNanos(1) / FPS;

    /** The original waits half a second before it starts the animation. */
    private static final long START_DELAY_NANOS = TimeUnit.SECONDS.toNanos(1) / 2;

    private final Projectile projectile = new Projectile(
            Spring.fps(FPS), new Point(0, 0, 0), new Vector(5, 0, 0), Projectile.TERMINAL_GRAVITY);

    private Point pos = new Point(0, 0, 0);

    /** Steps the particle forward one frame and reports whether it has flown out of view. */
    private boolean step() {
        pos = projectile.update();
        return pos.y > MAX_HEIGHT;
    }

    /** Renders the particle at its position, as many lines down and columns across as it has. */
    private String view() {
        StringBuilder out = new StringBuilder();
        for (int y = 0; y < (int) pos.y; y++) {
            out.append("\n");
        }
        for (int x = 0; x < (int) pos.x; x++) {
            out.append(" ");
        }
        return out.append(String.format(Locale.ROOT, "(%.2f, %.2f)", pos.x, pos.y)).toString();
    }

    public static void main(String[] args) throws InterruptedException {
        Main model = new Main();
        Terminal terminal = new Terminal();
        Renderer renderer = new Renderer(System.out, terminal.width());
        BlockingQueue<Message> messages = new ArrayBlockingQueue<>(16);
        ScheduledExecutorService timers = Executors.newScheduledThreadPool(2, runnable -> {
            Thread thread = new Thread(runnable, "harmonica-timer");
            thread.setDaemon(true);
            return thread;
        });

        terminal.makeRaw();
        try {
            renderer.hideCursor();
            readKeys(System.in, messages);
            timers.scheduleAtFixedRate(renderer::flush, FRAME_NANOS, FRAME_NANOS, TimeUnit.NANOSECONDS);
            renderer.write(model.view());
            timers.schedule(
                    () -> messages.offer(Message.FRAME),
                    START_DELAY_NANOS + FRAME_NANOS,
                    TimeUnit.NANOSECONDS);

            while (true) {
                Message message = messages.take();
                if (message == Message.KEY) {
                    break;
                }
                boolean done = model.step();
                renderer.write(model.view());
                if (done) {
                    break;
                }
                timers.schedule(() -> messages.offer(Message.FRAME), FRAME_NANOS, TimeUnit.NANOSECONDS);
            }
        } finally {
            timers.shutdownNow();
            renderer.stop();
            renderer.showCursor();
            terminal.restore();
        }
    }

    /** The messages the frame loop waits for: a key press or the next animation frame. */
    private enum Message {
        KEY,
        FRAME
    }

    /** Reports a key press as soon as it arrives, without waiting for a newline. */
    private static void readKeys(InputStream in, BlockingQueue<Message> messages) {
        Thread reader = new Thread(() -> {
            try {
                while (in.read() != -1) {
                    messages.offer(Message.KEY);
                }
            } catch (IOException ignored) {
                // Nothing left to read from; the animation keeps running until it is done.
            }
        }, "harmonica-input");
        reader.setDaemon(true);
        reader.start();
    }

    /**
     * The terminal the program runs in. A Bubble Tea program puts the terminal in raw mode so that
     * key presses arrive one by one, unechoed, and restores the mode it found on the way out.
     */
    private static final class Terminal {

        private String savedMode;

        void makeRaw() {
            savedMode = stty("-g");
            if (savedMode != null) {
                stty("raw", "-echo");
            }
        }

        void restore() {
            if (savedMode != null) {
                stty(savedMode);
                savedMode = null;
            }
        }

        /** The width of the terminal, or zero when it cannot be told; the original uses it too. */
        int width() {
            String size = stty("size");
            if (size == null) {
                return 0;
            }
            String[] rowsAndColumns = size.trim().split("\\s+");
            return rowsAndColumns.length == 2 ? Integer.parseInt(rowsAndColumns[1]) : 0;
        }

        /** Runs stty on this program's terminal, returning its output or null if it failed. */
        private static String stty(String... arguments) {
            List<String> command = new ArrayList<>(List.of("stty"));
            command.addAll(List.of(arguments));
            try {
                ProcessBuilder builder = new ProcessBuilder(command)
                        .redirectInput(ProcessBuilder.Redirect.INHERIT)
                        .redirectError(ProcessBuilder.Redirect.DISCARD);
                Process process = builder.start();
                String output = new String(process.getInputStream().readAllBytes());
                return process.waitFor() == 0 ? output.trim() : null;
            } catch (IOException | InterruptedException e) {
                return null;
            }
        }
    }

    /**
     * The inline renderer, a port of the one the Bubble Tea runtime uses. It repaints at most once
     * per frame: it walks back up over the lines of the previous frame, erasing the ones that
     * changed, and writes the new ones in their place.
     */
    private static final class Renderer {

        private static final String CSI = "\u001b[";
        private static final String ERASE_LINE = CSI + "2K";
        private static final String CURSOR_UP = CSI + "1A";
        private static final String CURSOR_DOWN = CSI + "1B";
        private static final String HIDE_CURSOR = CSI + "?25l";
        private static final String SHOW_CURSOR = CSI + "?25h";

        private final PrintStream out;
        private final int width;

        private String frame = "";
        private String lastRender = "";
        private int linesRendered;

        Renderer(PrintStream out, int width) {
            this.out = out;
            this.width = width;
        }

        synchronized void hideCursor() {
            out.print(HIDE_CURSOR);
            out.flush();
        }

        synchronized void showCursor() {
            out.print(SHOW_CURSOR);
            out.flush();
        }

        /** Hands the renderer the frame to paint on its next tick. */
        synchronized void write(String view) {
            // An empty view would leave the previous frame where it is, so paint a space instead.
            frame = view.isEmpty() ? " " : view;
        }

        /** Paints the pending frame, if there is one and it differs from what is on screen. */
        synchronized void flush() {
            if (frame.isEmpty() || frame.equals(lastRender)) {
                return;
            }

            StringBuilder painted = new StringBuilder();
            String[] newLines = frame.split("\n", -1);
            String[] oldLines = lastRender.split("\n", -1);
            Set<Integer> skipped = new HashSet<>();

            // Erase the lines of the previous frame, skipping the ones that have not changed.
            if (linesRendered > 0) {
                for (int i = linesRendered - 1; i > 0; i--) {
                    if (newLines.length <= oldLines.length
                            && newLines.length > i
                            && oldLines.length > i
                            && newLines[i].equals(oldLines[i])) {
                        skipped.add(i);
                    } else {
                        painted.append(ERASE_LINE);
                    }
                    painted.append(CURSOR_UP);
                }
                painted.append(cursorBack()).append(ERASE_LINE);
            }

            linesRendered = 0;
            for (int i = 0; i < newLines.length; i++) {
                if (skipped.contains(linesRendered)) {
                    if (i < newLines.length - 1) {
                        painted.append(CURSOR_DOWN);
                    }
                } else {
                    painted.append(truncate(newLines[i]));
                    if (i < newLines.length - 1) {
                        painted.append("\r\n");
                    }
                }
                linesRendered++;
            }

            // Leave the cursor at the start of the last line, where the next frame starts from.
            painted.append(cursorBack());

            out.print(painted);
            out.flush();
            lastRender = frame;
            frame = "";
        }

        /** Paints the last frame and erases the line the cursor ends up on, as the original does. */
        synchronized void stop() {
            flush();
            out.print(ERASE_LINE);
            out.flush();
        }

        private String cursorBack() {
            return CSI + width + "D";
        }

        /** Cuts a line to the width of the terminal so that it does not wrap. */
        private String truncate(String line) {
            if (width <= 0) {
                return line;
            }
            StringBuilder kept = new StringBuilder();
            int columns = 0;
            for (int i = 0; i < line.length(); i++) {
                char character = line.charAt(i);
                if (character == '\u001b') {
                    int end = line.indexOf('m', i);
                    if (end < 0) {
                        break;
                    }
                    kept.append(line, i, end + 1);
                    i = end;
                } else if (columns < width) {
                    kept.append(character);
                    columns++;
                }
            }
            return kept.toString();
        }
    }
}
