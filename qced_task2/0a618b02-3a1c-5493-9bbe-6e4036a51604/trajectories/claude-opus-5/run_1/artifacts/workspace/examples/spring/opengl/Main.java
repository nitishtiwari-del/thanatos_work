import io.github.harmonica.Spring;
import java.awt.Color;
import java.awt.Dimension;
import java.awt.Font;
import java.awt.FontFormatException;
import java.awt.FontMetrics;
import java.awt.Graphics;
import java.awt.Graphics2D;
import java.awt.RenderingHints;
import java.awt.event.KeyAdapter;
import java.awt.event.KeyEvent;
import java.awt.event.MouseAdapter;
import java.awt.event.MouseEvent;
import java.awt.geom.Ellipse2D;
import java.io.File;
import java.io.IOException;
import java.util.Locale;
import java.util.Random;
import javax.swing.JFrame;
import javax.swing.JPanel;
import javax.swing.SwingUtilities;
import javax.swing.Timer;

/**
 * A sprite springing after the mouse in a desktop window, animated with a harmonica spring.
 *
 * <p>Run it from this directory, so that the font file next to it is found:
 *
 * <pre>{@code
 * java -cp ../../../target/classes Main.java
 * }</pre>
 *
 * <p>Click to place the sprite and to send it after the mouse. The left and right arrow keys adjust
 * the angular frequency, the up and down arrow keys the damping ratio, holding shift makes those
 * steps ten times as large, and space hides the help. The sprite shrinks away when the window has
 * been idle for a few seconds.
 */
public final class Main extends JPanel {

    private static final int WIDTH = 1024;
    private static final int HEIGHT = 768;
    private static final Color BACKGROUND_COLOR = new Color(0x57, 0x5B, 0xD8);
    private static final Color TEXT_COLOR = new Color(0x82, 0x7E, 0xFF);
    private static final Color SPRITE_COLOR = new Color(0xFF, 0xFD, 0xF5);
    private static final String FONT_FILE = "JetBrainsMono-Regular.ttf";
    private static final long IDLE_TIMEOUT_NANOS = 4_000_000_000L;

    /** The window redraws at most this often, which also paces the simulation. */
    private static final int FRAME_MILLIS = 1000 / 60;

    private final Random random = new Random();
    private final Font font;

    private double frequency = 10.0;
    private double damping = 0.2;
    private boolean showHelp = true;
    private boolean shift;
    private boolean dirty;

    /** The length of the frame just gone, which is what the sprite springs over. */
    private double deltaTime;

    private long lastFrame = System.nanoTime();
    private long lastClick = System.nanoTime() - IDLE_TIMEOUT_NANOS;
    private boolean clicked;

    private double mouseX = WIDTH / 2.0;
    private double mouseY = HEIGHT / 2.0;

    private Sprite sprite;

    private Main(Font font) {
        this.font = font;
        setPreferredSize(new Dimension(WIDTH, HEIGHT));
        setBackground(BACKGROUND_COLOR);
        setFocusable(true);
    }

    public static void main(String[] args) throws FontFormatException, IOException {
        Font font = Font.createFont(Font.TRUETYPE_FONT, new File(FONT_FILE)).deriveFont(24f);

        SwingUtilities.invokeLater(() -> {
            Main game = new Main(font);
            JFrame window = new JFrame("Harmonica Example");
            window.setDefaultCloseOperation(JFrame.EXIT_ON_CLOSE);
            window.setResizable(false);
            window.add(game);
            window.pack();
            window.setLocationRelativeTo(null);
            window.setVisible(true);
            game.requestFocusInWindow();
            game.listen();
            new Timer(FRAME_MILLIS, event -> game.frame()).start();
        });
    }

    /** Listens for the mouse and the key presses that drive the game. */
    private void listen() {
        MouseAdapter mouse = new MouseAdapter() {
            @Override
            public void mouseReleased(MouseEvent event) {
                remember(event);
                if (event.getButton() == MouseEvent.BUTTON1) {
                    clicked = true;
                }
            }

            @Override
            public void mouseMoved(MouseEvent event) {
                remember(event);
            }

            @Override
            public void mouseDragged(MouseEvent event) {
                remember(event);
            }

            private void remember(MouseEvent event) {
                mouseX = event.getX();
                mouseY = event.getY();
            }
        };
        addMouseListener(mouse);
        addMouseMotionListener(mouse);
        addKeyListener(new KeyAdapter() {
            @Override
            public void keyPressed(KeyEvent event) {
                if (event.getKeyCode() == KeyEvent.VK_SHIFT) {
                    shift = true;
                }
            }

            @Override
            public void keyReleased(KeyEvent event) {
                released(event.getKeyCode());
            }
        });
    }

    /** Handles a released key, adjusting the spring parameters or toggling the help. */
    private void released(int keyCode) {
        double adjustFrequency = 0.0;
        double adjustDamping = 0.0;
        switch (keyCode) {
            case KeyEvent.VK_SHIFT -> shift = false;
            case KeyEvent.VK_LEFT -> adjustFrequency = -0.1;
            case KeyEvent.VK_RIGHT -> adjustFrequency = 0.1;
            case KeyEvent.VK_UP -> adjustDamping = 0.01;
            case KeyEvent.VK_DOWN -> adjustDamping = -0.01;
            case KeyEvent.VK_SPACE -> showHelp = !showHelp;
            default -> {
                return;
            }
        }

        if (shift) {
            adjustFrequency *= 10;
            adjustDamping *= 10;
        }
        if (adjustFrequency != 0 || adjustDamping != 0) {
            frequency = Math.max(0, frequency + adjustFrequency);
            damping = Math.max(0, damping + adjustDamping);
            dirty = true;
        }
    }

    /** Advances the simulation by the length of the frame just gone and repaints the window. */
    private void frame() {
        long now = System.nanoTime();
        deltaTime = (now - lastFrame) / 1e9;
        lastFrame = now;

        update();
        repaint();
    }

    private void update() {
        if (System.nanoTime() - lastClick > IDLE_TIMEOUT_NANOS && sprite != null) {
            sprite.hide();
        }

        if (clicked) {
            clicked = false;
            if (sprite == null) {
                sprite = new Sprite();
            } else {
                sprite.targetX = mouseX;
                sprite.targetY = mouseY;
                if (sprite.state() == State.HIDING || sprite.state() == State.GONE) {
                    sprite.show();
                }
            }
            lastClick = System.nanoTime();
        }

        if (sprite != null) {
            sprite.update();
        }

        dirty = false;
    }

    @Override
    protected void paintComponent(Graphics graphics) {
        super.paintComponent(graphics);
        Graphics2D canvas = (Graphics2D) graphics;
        canvas.setRenderingHint(RenderingHints.KEY_ANTIALIASING, RenderingHints.VALUE_ANTIALIAS_ON);
        canvas.setRenderingHint(
                RenderingHints.KEY_TEXT_ANTIALIASING, RenderingHints.VALUE_TEXT_ANTIALIAS_ON);

        double width = getWidth();
        double height = getHeight();

        canvas.setColor(BACKGROUND_COLOR);
        canvas.fillRect(0, 0, (int) width, (int) height);

        if (showHelp) {
            canvas.setColor(TEXT_COLOR);
            canvas.setFont(font);
            drawStringAnchored(canvas, "Click!", width / 2, height / 2, 0.5);
            String status = String.format(
                    Locale.ROOT,
                    "Frequency: %.1f (\u2190/\u2192: adjust) \u2022 Damping: %.2f (\u2191/\u2193: adjust)",
                    frequency,
                    damping);
            drawStringAnchored(canvas, status, width / 2, height - 34, 0.0);
        }

        if (sprite != null) {
            sprite.draw(canvas);
        }
    }

    /** Draws text centred on x, with {@code anchorY} of its height above the given line. */
    private static void drawStringAnchored(
            Graphics2D canvas, String text, double x, double y, double anchorY) {
        FontMetrics metrics = canvas.getFontMetrics();
        double left = x - metrics.stringWidth(text) / 2.0;
        double baseline = y + metrics.getAscent() - anchorY * metrics.getHeight();
        canvas.drawString(text, (float) left, (float) baseline);
    }

    /** What the sprite is up to, which decides whether a click brings it back. */
    private enum State {
        MOVING,
        STOPPED,
        HIDING,
        GONE
    }

    /** The circle that springs after the mouse, with a spring per axis and one for its radius. */
    private final class Sprite {

        private double targetX;
        private double targetY;
        private double targetRadius;
        private double x;
        private double xVelocity;
        private double y;
        private double yVelocity;
        private double radius = 0.1;
        private double radiusVelocity;
        private Spring spring;

        private Sprite() {
            x = mouseX;
            y = mouseY;
            targetX = x;
            targetY = y;
            computeSpring();
            randomRadius();
        }

        private void update() {
            if (state() == State.GONE) {
                return;
            }
            if (dirty) {
                // Recompute spring coefficients since our frequency or damping has changed.
                computeSpring();
            }

            double[] horizontal = spring.update(x, xVelocity, targetX);
            x = horizontal[0];
            xVelocity = horizontal[1];

            double[] vertical = spring.update(y, yVelocity, targetY);
            y = vertical[0];
            yVelocity = vertical[1];

            double[] growth = spring.update(radius, radiusVelocity, targetRadius);
            radius = growth[0];
            radiusVelocity = growth[1];
        }

        private void draw(Graphics2D canvas) {
            if (state() == State.GONE) {
                return;
            }
            canvas.setColor(SPRITE_COLOR);
            canvas.fill(new Ellipse2D.Double(x - radius, y - radius, radius * 2, radius * 2));
        }

        private State state() {
            if (round(radius, 2) == 0.0) {
                return State.GONE;
            }
            if (targetRadius == 0) {
                return State.HIDING;
            }
            if (round(x, 2) == round(targetX, 2)
                    && round(y, 2) == round(targetY, 2)
                    && round(radius, 2) == round(targetRadius, 2)) {
                return State.STOPPED;
            }
            return State.MOVING;
        }

        private void computeSpring() {
            spring = new Spring(deltaTime, frequency, damping);
        }

        private void randomRadius() {
            targetRadius = random.nextDouble() * 100.0 + 100.0;
        }

        private void show() {
            if (state() == State.GONE) {
                x = mouseX;
                y = mouseY;
            }
            if (radius < 0.1) {
                radius = 0.1;
            }
            computeSpring();
            randomRadius();
        }

        private void hide() {
            // Fixed frequency and damping when hiding.
            spring = new Spring(deltaTime, 32.0, 1.0);
            targetRadius = 0;
        }

        private double round(double input, int decimalPlaces) {
            double power = Math.pow(10, decimalPlaces);
            return Math.round(power * input) / power;
        }
    }
}
