package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

/** The port of the original Go {@code projectile_test.go}. */
class ProjectileTest {

    private static final int FPS = 60;

    /** Floating point comparison threshold the original test uses. */
    private static final double EQUALITY_THRESHOLD = 1e-2;

    /** Floating point comparison that tests for equality under {@link #EQUALITY_THRESHOLD}. */
    private static boolean equal(double a, double b) {
        return Math.abs(a - b) <= EQUALITY_THRESHOLD;
    }

    @Test
    void testNew() {
        int x = 8;
        int y = 20;
        int z = 0;

        Projectile projectile = new Projectile(
                Spring.fps(60), new Point(x, y, z), new Vector(1, 1, 0), new Vector(0, 9.81, 0));
        Point pos = projectile.update();

        assertEquals(x, (int) pos.x, "x coordinate unexpected");
        assertEquals(y, (int) pos.y, "y coordinate unexpected");
    }

    @Test
    void testUpdate() {
        Projectile projectile =
                new Projectile(Spring.fps(FPS), new Point(0, 0, 0), new Vector(5, 5, 0), new Vector(0, 0, 0));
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
            Point pos = null;
            for (int i = 0; i < FPS; i++) {
                pos = projectile.update();
            }

            Vector pvel = projectile.velocity();
            assertTrue(
                    equal(pvel.x, 5) && equal(pvel.y, 5) && equal(pvel.z, 0),
                    () -> String.format(
                            "velocity unexpected%nWant: (%.2f, %.2f, %.2f)%nGot:  (%.2f, %.2f, %.2f)",
                            5.0, 5.0, 0.0, pvel.x, pvel.y, pvel.z));

            Point got = pos;
            assertTrue(
                    equal(got.x, c.x) && equal(got.y, c.y),
                    () -> String.format(
                            "coordinate unexpected%nWant: (%.2f, %.2f)%nGot:  (%.2f, %.2f)",
                            c.x, c.y, got.x, got.y));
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
            Point pos = null;
            for (int f = 0; f < fps; f++) {
                pos = projectile.update();
            }

            double yacc = projectile.acceleration().y;
            assertTrue(
                    equal(yacc, Projectile.TERMINAL_GRAVITY.y),
                    () -> String.format(
                            "Y acceleration unexpected%nWant: %.2f%nGot:  %.2f",
                            Projectile.TERMINAL_GRAVITY.y, yacc));

            Point got = pos;
            assertTrue(
                    equal(got.x, c.x) && equal(got.y, c.y),
                    () -> String.format(
                            "coordinate unexpected%nWant: (%.2f, %.2f)%nGot:  (%.2f, %.2f)",
                            c.x, c.y, got.x, got.y));
        }
    }
}
