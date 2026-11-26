package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

/**
 * Tests the constructor's parameter rules against the original's
 * {@code NewSpring}: clamping of a negative frequency and damping ratio, the
 * machine-epsilon frequency threshold (below, at and above it), damping ratios
 * at and next to {@code 1 ± epsilon}, NaN and infinite parameters, zero and
 * negative time steps, the no-motion spring, and {@code update} working
 * relative to the target and returning {@code {position, velocity}}.
 */
class SpringRulesTest {

    private static final double EPSILON = Math.nextUp(1.0) - 1.0;

    /** True for a table row that expects the spring to stay at rest. */
    private static boolean expectsIdentity(long[] row) {
        return SpringCases.d(row[6]) == SpringCases.d(row[3])
                && SpringCases.d(row[7]) == SpringCases.d(row[4]);
    }

    @Test
    void testNegativeFrequencyIsIdentity() {
        // A negative angular frequency clamps to zero, which is below the
        // machine epsilon threshold, so the spring never moves.
        double[][] inputs = {{0, 0}, {5, 3}, {-5, -3}, {100, -100}};
        for (double af : new double[] {-1, -100, -1e6, Double.NEGATIVE_INFINITY}) {
            for (double[] p : inputs) {
                Spring spring = new Spring(Math.sqrt(2), af, 0.5);
                double[] got = spring.update(p[0], p[1], 10);
                assertEquals(p[0], got[0], "position moved with frequency " + af);
                assertEquals(p[1], got[1], "velocity moved with frequency " + af);
            }
        }
    }

    @Test
    void testFrequencyBelowEpsilonIsIdentity() {
        // Any frequency below the machine epsilon threshold keeps the spring at
        // rest: the original returns identity coefficients.
        for (double af : new double[] {0, EPSILON / 4, EPSILON / 2, EPSILON * 3 / 4, 1e-20, 1e-300}) {
            for (double dr : new double[] {0, 0.5, 1, 2}) {
                Spring spring = new Spring(Math.sqrt(2), af, dr);
                double[] got = spring.update(5, 3, 10);
                assertEquals(5.0, got[0], "position moved with frequency " + af);
                assertEquals(3.0, got[1], "velocity moved with frequency " + af);
            }
        }
    }

    @Test
    void testFrequencyAtAndAboveEpsilonMoves() {
        // At the machine epsilon threshold and above, the original does not
        // return identity: the spring moves away from its position.
        for (double af : new double[] {EPSILON, 2 * EPSILON, 4 * EPSILON, 8 * EPSILON,
                1e-12, 1e-9, 1e-6, 1e-3}) {
            Spring underdamped = new Spring(Math.sqrt(2), af, 0.5);
            double[] got = underdamped.update(5, 3, 10);
            assertTrue(Math.abs(got[0] - 5) > 0.1,
                    "expected motion at frequency " + af + ", got " + got[0]);

            Spring overdamped = new Spring(Math.sqrt(2), af, 2);
            got = overdamped.update(5, 3, 10);
            assertTrue(Math.abs(got[0] - 5) > 0.1,
                    "expected motion at frequency " + af + ", got " + got[0]);

            Spring critical = new Spring(Math.sqrt(2), af, 1);
            got = critical.update(5, 3, 10);
            assertTrue(Math.abs(got[0] - 5) > 0.1,
                    "expected motion at frequency " + af + ", got " + got[0]);
        }
    }

    @Test
    void testNegativeDampingClampsToZero() {
        // A negative damping ratio clamps to zero, like the original's
        // Max(0, dampingRatio), so it behaves exactly like zero damping.
        double dt = Math.sqrt(2);
        for (double dr : new double[] {-0.5, -1, -100, Double.NEGATIVE_INFINITY}) {
            Spring withNegative = new Spring(dt, 6, dr);
            Spring withZero = new Spring(dt, 6, 0);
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
    void testIdentityCasesAgainstTheOriginal() {
        // Every table row whose frequency is below the threshold stays at rest,
        // with the position and velocity exactly unchanged.
        int checked = 0;
        for (long[] row : SpringCases.mainTable()) {
            if (SpringCheck.isIdentity(row)) {
                SpringCheck.assertCase(row);
                checked++;
            }
        }
        assertTrue(checked > 20, "expected the identity cases in the table, got " + checked);
    }

    @Test
    void testZeroAndNegativeTimeSteps() {
        // With a zero time step the spring does not move: the position is
        // exactly unchanged for every damping regime, and the velocity is
        // unchanged as well. Negative time steps step the spring backwards.
        for (double dr : new double[] {0, 0.5, 1, 2}) {
            Spring spring = new Spring(0, 6, dr);
            double[] got = spring.update(5, 3, 10);
            assertEquals(5.0, got[0], "position moved with a zero time step");
            assertEquals(3.0, got[1], 1e-9, "velocity moved with a zero time step");

            Spring negativeZero = new Spring(-0.0, 6, dr);
            got = negativeZero.update(5, 3, 10);
            assertEquals(5.0, got[0], "position moved with a negative zero time step");
            assertEquals(3.0, got[1], 1e-9, "velocity moved with a negative zero time step");
        }
        int checked = 0;
        for (long[] row : SpringCases.mainTable()) {
            double dt = SpringCases.d(row[0]);
            if (dt <= 0.0 && SpringCases.d(row[1]) == 6.0) {
                SpringCheck.assertCase(row);
                checked++;
            }
        }
        assertTrue(checked >= 8, "expected the negative time step cases in the table, got "
                + checked);
    }

    @Test
    void testNaNAngularFrequencyPropagates() {
        // A NaN frequency does not clamp to zero: NaN stays NaN through the
        // original's Max, so the results are NaN.
        for (double dr : new double[] {0, 0.5, 1, 2}) {
            Spring spring = new Spring(Math.sqrt(2), Double.NaN, dr);
            double[] got = spring.update(5, 3, 10);
            assertTrue(Double.isNaN(got[0]), "newPos is not NaN with a NaN frequency");
            assertTrue(Double.isNaN(got[1]), "newVel is not NaN with a NaN frequency");
        }
    }

    @Test
    void testNaNParametersAgainstTheOriginal() {
        // NaN time steps and NaN frequencies give the original's NaN results.
        int checked = 0;
        for (long[] row : SpringCases.mainTable()) {
            if (Double.isNaN(SpringCases.d(row[0])) || Double.isNaN(SpringCases.d(row[1]))) {
                SpringCheck.assertCase(row);
                checked++;
            }
        }
        assertTrue(checked >= 6, "expected NaN parameter cases in the table, got " + checked);
    }

    @Test
    void testInfiniteParametersAgainstTheOriginal() {
        // Infinite time steps and frequencies give the original's results.
        int checked = 0;
        for (long[] row : SpringCases.mainTable()) {
            double dt = SpringCases.d(row[0]);
            double af = SpringCases.d(row[1]);
            if (Double.isInfinite(dt) || Double.isInfinite(af)) {
                SpringCheck.assertCase(row);
                checked++;
            }
        }
        assertTrue(checked >= 12, "expected infinite parameter cases in the table, got "
                + checked);
    }

    @Test
    void testNaNInputsToPropagation() {
        // NaN position, velocity or target inputs propagate to the results.
        double nan = Double.NaN;
        double[][] rows = {
            {nan, 0, 0}, {0, nan, 0}, {0, 0, nan},
            {Double.POSITIVE_INFINITY, 0, 0}, {0, Double.NEGATIVE_INFINITY, 0},
            {0, Double.POSITIVE_INFINITY, 0},
        };
        for (double dr : new double[] {0.5, 1, 2}) {
            Spring spring = new Spring(Math.sqrt(2), 6, dr);
            for (double[] r : rows) {
                double[] got = spring.update(r[0], r[1], r[2]);
                assertTrue(Double.isNaN(got[0]) || Double.isNaN(got[1])
                                || Double.isInfinite(got[0]) || Double.isInfinite(got[1]),
                        "expected NaN or infinity propagation through " + r[0] + "," + r[1]
                                + "," + r[2] + " but got " + got[0] + "," + got[1]);
            }
        }
    }

    @Test
    void testUpdateWorksRelativeToTheTarget() {
        // The spring simulates in equilibrium-relative space: the result
        // depends on the offset from the target, not on the absolute position.
        double dt = Spring.fps(60);
        Spring spring = new Spring(dt, 6, 0.5);
        double[] a = spring.update(15, 3, 10);
        double[] b = spring.update(100015, 3, 100010);
        assertEquals(a[0] - 10, b[0] - 100010, 1e-9, "offset from the target changed the motion");
        assertEquals(a[1], b[1], 1e-9, "velocity changed with the absolute position");
    }

    @Test
    void testUpdateReturnsPositionAndVelocity() {
        // The first element is the new position, the second the new velocity.
        Spring spring = new Spring(Spring.fps(60), 6, 0.5);
        double[] got = spring.update(0, 5, 0);
        assertEquals(2, got.length, "update must return two values");
        assertTrue(Math.abs(got[0]) < 1.0 && got[0] > 0,
                "newPos should be a small step, got " + got[0]);
        assertTrue(got[1] < 5.0 && got[1] > 0.0,
                "newVel should have decayed a little, got " + got[1]);
        assertTrue(Math.abs(got[0] - got[1]) > 1e-3,
                "newPos and newVel must be distinguishable in the result");
    }

    @Test
    void testFpsThrowsOnZero() {
        assertThrows(ArithmeticException.class, () -> Spring.fps(0));
    }
}
