package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

/**
 * Ported from the original {@code projectile_test.go}, keeping the original
 * inputs, expected values and the {@code 1e-2} equality threshold.
 */
class ProjectileTest {

    private static final int FPS = 60;

    private static final double EQUALITY_THRESHOLD = 1e-2;

    /** Floating point comparison that tests for equality under the threshold. */
    private static boolean equal(double a, double b) {
        return Math.abs(a - b) <= EQUALITY_THRESHOLD;
    }

    @Test
    void testNew() {
        int x = 8;
        int y = 20;
        int z = 0;

        Projectile projectile = new Projectile(
                Spring.fps(60),
                new Point(x, y, z),
                new Vector(1, 1, 0),
                new Vector(0, 9.81, 0));
        Point pos = projectile.update();
        assertEquals(x, (int) pos.x, "x coordinate unexpected");
        assertEquals(y, (int) pos.y, "y coordinate unexpected");
    }

    @Test
    void testUpdate() {
        Projectile projectile = new Projectile(
                Spring.fps(FPS), new Point(0, 0, 0), new Vector(5, 5, 0), new Vector(0, 0, 0));
        Point[] coordinates = {
            new Point(5.0, 5.0, 0),
            new Point(10.0, 10.0, 0),
            new Point(15.0, 15.0, 0),
            new Point(20.0, 20.0, 0),
            new Point(25.0, 25.0, 0),
            new Point(30.0, 30.0, 0),
            new Point(35.0, 35.0, 0),
        };

        for (Point c : coordinates) {
            Point pos = new Point(0, 0, 0);
            for (int i = 0; i < FPS; i++) {
                pos = projectile.update();
            }

            Vector pvel = projectile.velocity();
            assertTrue(equal(pvel.x, 5) && equal(pvel.y, 5) && equal(pvel.z, 0),
                    "velocity unexpected: want (5.00, 5.00, 0.00), got (" + pvel.x + ", "
                            + pvel.y + ", " + pvel.z + ")");

            assertTrue(equal(pos.x, c.x) && equal(pos.y, c.y),
                    "coordinate unexpected: want (" + c.x + ", " + c.y + "), got (" + pos.x
                            + ", " + pos.y + ")");
        }
    }

    @Test
    void testUpdateGravity() {
        int fps = 60;
        Projectile projectile = new Projectile(
                Spring.fps(fps), new Point(0, 0, 0), new Vector(5, 5, 0), Projectile.TERMINAL_GRAVITY);

        Point[] coordinates = {
            new Point(5.0, 9.82, 0),
            new Point(10.0, 29.46, 0),
            new Point(15.0, 58.90, 0),
            new Point(20.0, 98.15, 0),
            new Point(25.0, 147.22, 0),
            new Point(30.0, 206.09, 0),
            new Point(35.0, 274.77, 0),
        };

        for (Point c : coordinates) {
            Point pos = new Point(0, 0, 0);
            for (int f = 0; f < fps; f++) {
                pos = projectile.update();
            }

            double yacc = projectile.acceleration().y;
            assertTrue(equal(yacc, Projectile.TERMINAL_GRAVITY.y),
                    "Y acceleration unexpected: want " + Projectile.TERMINAL_GRAVITY.y
                            + ", got " + yacc);

            assertTrue(equal(pos.x, c.x) && equal(pos.y, c.y),
                    "coordinate unexpected: want (" + c.x + ", " + c.y + "), got (" + pos.x
                            + ", " + pos.y + ")");
        }
    }
}
