package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

/**
 * Tests the projectile simulation against the original: on each axis the
 * position moves by the old velocity times the time step and then the velocity
 * by the acceleration times the time step, with each axis independent and the
 * time step kept as a double; {@code update} returns the new position;
 * {@code position} and {@code velocity} report the current state.
 */
class ProjectileBehaviorTest {

    @Test
    void testMotionAgainstTheOriginal() {
        for (long[] row : ProjectileCases.TABLE) {
            double dt = ProjectileCases.d(row[0]);
            Projectile p = new Projectile(dt,
                    new Point(ProjectileCases.d(row[1]), ProjectileCases.d(row[2]),
                            ProjectileCases.d(row[3])),
                    new Vector(ProjectileCases.d(row[4]), ProjectileCases.d(row[5]),
                            ProjectileCases.d(row[6])),
                    new Vector(ProjectileCases.d(row[7]), ProjectileCases.d(row[8]),
                            ProjectileCases.d(row[9])));
            int steps = (int) row[10];
            Point last = null;
            for (int i = 0; i < steps; i++) {
                last = p.update();
            }
            String ctx = "dt=" + dt;
            assertClose(ProjectileCases.d(row[11]), last.x, ctx + " posX");
            assertClose(ProjectileCases.d(row[12]), last.y, ctx + " posY");
            assertClose(ProjectileCases.d(row[13]), last.z, ctx + " posZ");
            assertClose(ProjectileCases.d(row[14]), p.velocity().x, ctx + " velX");
            assertClose(ProjectileCases.d(row[15]), p.velocity().y, ctx + " velY");
            assertClose(ProjectileCases.d(row[16]), p.velocity().z, ctx + " velZ");
        }
    }

    @Test
    void testEachAxisMovesByTheOldVelocityThenTheAcceleration() {
        // Each axis uses its own values, so axis mix-ups show up, and the
        // position must move by the *old* velocity before the velocity itself
        // is updated by the acceleration.
        double dt = 0.5;
        Projectile p = new Projectile(dt,
                new Point(1, 2, 3), new Vector(4, 5, 6), new Vector(7, 8, 9));
        Point pos = p.update();
        Vector vel = p.velocity();

        assertEquals(1 + 4 * dt, pos.x, 1e-13, "x position must use the old velocity");
        assertEquals(2 + 5 * dt, pos.y, 1e-13, "y position must use the old velocity");
        assertEquals(3 + 6 * dt, pos.z, 1e-13, "z position must use the old velocity");
        assertEquals(4 + 7 * dt, vel.x, 1e-13, "x velocity must move by the acceleration");
        assertEquals(5 + 8 * dt, vel.y, 1e-13, "y velocity must move by the acceleration");
        assertEquals(6 + 9 * dt, vel.z, 1e-13, "z velocity must move by the acceleration");
    }

    @Test
    void testPositionUsesOldVelocityNotNew() {
        // The position must not use the updated velocity.
        double dt = 0.5;
        Projectile p = new Projectile(dt, new Point(0, 0, 0),
                new Vector(10, 0, 0), new Vector(100, 0, 0));
        Point pos = p.update();
        assertEquals(10 * dt, pos.x, 1e-13, "position moved by the new velocity");
        assertEquals(10 + 100 * dt, p.velocity().x, 1e-13);
    }

    @Test
    void testTimeStepIsADouble() {
        // The time step is kept as a double: 1/30 is not representable, so a
        // float time step or a truncated one changes the result.
        double dt = Spring.fps(30);
        Projectile p = new Projectile(dt, new Point(0, 0, 0),
                new Vector(1, 1, 1), new Vector(0, 0, 0));
        for (int i = 0; i < 30; i++) {
            p.update();
        }
        assertEquals(30 * (double) (1_000_000_000L / 30) / 1.0e9, p.position().x, 1e-13);
        assertEquals(30 * (double) (1_000_000_000L / 30) / 1.0e9, p.position().y, 1e-13);
        assertEquals(30 * (double) (1_000_000_000L / 30) / 1.0e9, p.position().z, 1e-13);
    }

    @Test
    void testUpdateReturnsTheNewPosition() {
        Projectile p = new Projectile(1, new Point(1, 2, 3),
                new Vector(1, 1, 1), new Vector(1, 1, 1));
        Point returned = p.update();
        Point after = p.position();
        assertEquals(after.x, returned.x, "returned position is not the new position");
        assertEquals(after.y, returned.y, "returned position is not the new position");
        assertEquals(after.z, returned.z, "returned position is not the new position");
        assertTrue(returned != after, "update must return a new value");

        // Before any update, position and velocity report the initial state.
        Projectile q = new Projectile(1, new Point(6, 7, 8),
                new Vector(1, 2, 3), new Vector(4, 5, 6));
        assertEquals(6, q.position().x, 0.0);
        assertEquals(7, q.position().y, 0.0);
        assertEquals(8, q.position().z, 0.0);
        assertEquals(1, q.velocity().x, 0.0);
        assertEquals(2, q.velocity().y, 0.0);
        assertEquals(3, q.velocity().z, 0.0);
        assertEquals(4, q.acceleration().x, 0.0);
        assertEquals(5, q.acceleration().y, 0.0);
        assertEquals(6, q.acceleration().z, 0.0);
    }

    @Test
    void testAccelerationNeverChanges() {
        Projectile p = new Projectile(0.5, new Point(0, 0, 0),
                new Vector(1, 2, 3), new Vector(4, 5, 6));
        for (int i = 0; i < 10; i++) {
            p.update();
        }
        Vector acc = p.acceleration();
        assertEquals(4, acc.x, 0.0);
        assertEquals(5, acc.y, 0.0);
        assertEquals(6, acc.z, 0.0);
    }

    @Test
    void testGravityConstants() {
        assertEquals(0.0, Projectile.GRAVITY.x, 0.0);
        assertEquals(-9.81, Projectile.GRAVITY.y, 0.0);
        assertEquals(0.0, Projectile.GRAVITY.z, 0.0);

        assertEquals(0.0, Projectile.TERMINAL_GRAVITY.x, 0.0);
        assertEquals(9.81, Projectile.TERMINAL_GRAVITY.y, 0.0);
        assertEquals(0.0, Projectile.TERMINAL_GRAVITY.z, 0.0);

        // Gravity accelerates downwards in the classic plane and upwards in
        // the terminal (top-left origin) plane.
        assertTrue(Projectile.GRAVITY.y < 0, "gravity must point down");
        assertTrue(Projectile.TERMINAL_GRAVITY.y > 0, "terminal gravity must point down");
        assertEquals(0.0, Projectile.GRAVITY.x, 0.0);
        assertEquals(0.0, Projectile.GRAVITY.z, 0.0);
    }

    @Test
    void testZeroAccelerationKeepsVelocity() {
        double dt = Spring.fps(60);
        Projectile p = new Projectile(dt, new Point(0, 0, 0),
                new Vector(5, 5, 5), new Vector(0, 0, 0));
        for (int i = 0; i < 60; i++) {
            p.update();
        }
        Vector vel = p.velocity();
        assertEquals(5.0, vel.x, 0.0, "velocity must be unchanged");
        assertEquals(5.0, vel.y, 0.0, "velocity must be unchanged");
        assertEquals(5.0, vel.z, 0.0, "velocity must be unchanged");
        assertEquals(60 * 5 * dt, p.position().x, 1e-9);
    }

    private static void assertClose(double want, double got, String context) {
        if (Double.isNaN(want)) {
            assertTrue(Double.isNaN(got), () -> context + ": want NaN, got " + got);
            return;
        }
        if (Double.isNaN(got)) {
            throw new AssertionError(context + ": want " + want + ", got NaN");
        }
        if (want == got) {
            return;
        }
        if (Double.isInfinite(want) || Double.isInfinite(got)) {
            throw new AssertionError(context + ": want " + want + ", got " + got);
        }
        double tolerance = 1e-12 * Math.max(Math.abs(want), Math.abs(got)) + 1e-13;
        if (Math.abs(want - got) > tolerance) {
            throw new AssertionError(context + ": want " + want + ", got " + got);
        }
    }
}
