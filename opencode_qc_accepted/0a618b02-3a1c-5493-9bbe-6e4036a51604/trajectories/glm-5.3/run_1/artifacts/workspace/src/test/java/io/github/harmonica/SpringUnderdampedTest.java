package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

/**
 * Tests the motion of an under-damped spring (damping ratio below
 * {@code 1 - epsilon}), including zero damping, against the original's
 * results: the new position and the new velocity, each as they depend on the
 * offset from the target and on the start velocity.
 */
class SpringUnderdampedTest {

    @Test
    void testMotionAgainstTheOriginal() {
        int checked = 0;
        for (long[] row : SpringCases.mainTable()) {
            if (SpringCheck.isUnderdamped(row)) {
                SpringCheck.assertCase(row);
                checked++;
            }
        }
        assertTrue(checked > 300, "expected a broad grid of under-damped cases, got " + checked);
    }

    @Test
    void testZeroDampingGridAgainstTheOriginal() {
        // Zero damping must give the original's results across the grid of
        // offsets, velocities and targets.
        double dt = Math.sqrt(2);
        int checked = 0;
        for (long[] row : SpringCases.mainTable()) {
            if (SpringCases.d(row[2]) == 0.0 && SpringCases.d(row[0]) == dt
                    && SpringCases.d(row[1]) == 6.0) {
                SpringCheck.assertCase(row);
                checked++;
            }
        }
        assertTrue(checked >= 45, "expected the zero damping grid in the table, got " + checked);
    }

    @Test
    void testNegativeDampingClampsToZero() {
        // A negative damping ratio clamps to zero, exactly like the original's
        // Max(0, dampingRatio), so it behaves like zero damping.
        double dt = Math.sqrt(2);
        double af = 6;
        for (double dr : new double[] {-0.5, -1, -100, Double.NEGATIVE_INFINITY}) {
            Spring withNegative = new Spring(dt, af, dr);
            Spring withZero = new Spring(dt, af, 0);
            for (double pos : new double[] {0, 5, -5, 100, -100}) {
                for (double vel : new double[] {0, 3, -3, 10}) {
                    for (double eq : new double[] {0, 10, -10}) {
                        double[] a = withNegative.update(pos, vel, eq);
                        double[] b = withZero.update(pos, vel, eq);
                        assertEquals(b[0], a[0], "position with damping " + dr);
                        assertEquals(b[1], a[1], "velocity with damping " + dr);
                    }
                }
            }
        }
    }

    @Test
    void testOscillationDependsOnOffsetAndVelocity() {
        // The under-damped spring overshoots the target and oscillates around
        // it: the direction of the first step follows the offset and velocity.
        Spring spring = new Spring(Spring.fps(60), 6, 0.15);

        // Positive offset and zero velocity: moves towards the target.
        double[] moved = spring.update(20, 0, 10);
        assertTrue(moved[0] < 20 && moved[0] > 10, "expected a step towards the target, got "
                + moved[0]);

        // Negative offset and zero velocity: moves towards the target.
        moved = spring.update(0, 0, 10);
        assertTrue(moved[0] > 0 && moved[0] < 10, "expected a step towards the target, got "
                + moved[0]);

        // Zero offset with positive velocity: overshoots past the target.
        moved = spring.update(10, 40, 10);
        assertTrue(moved[0] > 10, "expected an overshoot, got " + moved[0]);

        // Zero offset with negative velocity: undershoots below the target.
        moved = spring.update(10, -40, 10);
        assertTrue(moved[0] < 10, "expected an undershoot, got " + moved[0]);

        // Zero offset and zero velocity: stays at the target.
        moved = spring.update(10, 0, 10);
        assertEquals(10.0, moved[0], 0.0);
        assertEquals(0.0, moved[1], 0.0);
    }

    @Test
    void testRepeatedCallsArePure() {
        // update must be a pure function of its arguments.
        double dt = Math.sqrt(2);
        for (double dr : new double[] {0, 0.15, 0.5, 0.99}) {
            Spring spring = new Spring(dt, 6, dr);
            double[] first = spring.update(5, 3, 10);
            double[] second = spring.update(5, 3, 10);
            assertEquals(first[0], second[0], "newPos changed between equal calls");
            assertEquals(first[1], second[1], "newVel changed between equal calls");
        }
    }
}
